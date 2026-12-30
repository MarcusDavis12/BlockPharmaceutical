// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {Ownable, Ownable2Step} from "@openzeppelin/contracts/access/Ownable2Step.sol";
import {BondVault} from "./BondVault.sol";
import {MemberRegistry} from "./MemberRegistry.sol";
import {Prescriptions} from "./Prescriptions.sol";
import {VolumePolicy} from "./VolumePolicy.sol";

/// @title Units of product, signed handoffs and the bond locked behind each one
contract SupplyChain is Ownable2Step {
    enum Status { None, InStock, InTransit, RetirementRequested, Dispensed, Retired, Condemned }

    struct Unit {
        Status status;
        bool disputed; // frozen while a claim is open
        uint32 custodian; // last company that signed for the unit
        uint32 recipient; // set while in transit
        uint32 doses;
        uint32 dispensed;
        bytes32 productId;
        uint256 maxSurcharge; // largest surcharge the sender agreed to
    }

    struct Handler {
        uint32 orgId;
        uint256 locked;
    }

    uint256 public constant MAX_BATCH = 100;
    uint256 public constant MAX_HANDLERS = 8;
    uint256 public constant MAX_LOCK_PER_DOSE = 1e24;

    MemberRegistry public immutable registry;
    BondVault public immutable vault;
    VolumePolicy public immutable policy;
    Prescriptions public immutable prescriptions;
    address public reports;

    /// Bond locked per dose by everyone who handles a unit.
    uint256 public lockPerDose;
    /// Extra lock per excess dose = lockPerDose * excessMultiplier * usage / expected.
    uint256 public excessMultiplier;

    mapping(bytes32 => Unit) private _units;
    mapping(bytes32 => Handler[]) private _handlers;

    event ReportsSet(address reports);
    event LockRatesSet(uint256 lockPerDose, uint256 excessMultiplier);
    event UnitCommissioned(bytes32 indexed unitId, uint32 indexed orgId, address indexed worker, bytes32 productId, uint32 doses);
    event SignedOut(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker);
    event SignedIn(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker, uint256 excessDoses, uint256 surcharge);
    event HandoffEnded(bytes32 indexed unitId, uint32 indexed byOrg, address worker);
    event UnitDispensed(bytes32 indexed unitId, uint32 indexed pharmacyId, bytes32 indexed orderId, address worker, uint32 doses, uint32 remaining);
    event RetirementRequested(bytes32 indexed unitId, uint32 indexed orgId, address worker, bytes32 reasonHash);
    event RetirementCancelled(bytes32 indexed unitId, uint32 indexed orgId, address worker);
    event UnitRetired(bytes32 indexed unitId, uint32 indexed labId, address worker, bytes32 evidenceHash);
    event UnitFrozen(bytes32 indexed unitId, bool frozen);
    event UnitCondemned(bytes32 indexed unitId, uint32 indexed atFaultOrg);

    error NotReports();
    error AlreadySet();
    error InvalidParameter();
    error BadBatch();
    error UnitExists(bytes32 unitId);
    error WrongStatus(bytes32 unitId, Status status);
    error UnitIsFrozen(bytes32 unitId);
    error NotCustodian(bytes32 unitId, uint32 custodian);
    error NotRecipient(bytes32 unitId, uint32 recipient);
    error NotOperational(uint32 orgId);
    error WrongRole(uint32 orgId);
    error RouteNotAllowed(MemberRegistry.Role from, MemberRegistry.Role to);
    error UnitOpened(bytes32 unitId);
    error SurchargeAboveLimit(bytes32 unitId, uint256 surcharge, uint256 limit);
    error TooManyHandlers(bytes32 unitId);
    error NotEnoughDoses(bytes32 unitId, uint32 remaining);
    error CannotRenounce();

    modifier onlyReports() {
        if (msg.sender != reports) revert NotReports();
        _;
    }

    constructor(
        address governance,
        MemberRegistry registry_,
        BondVault vault_,
        VolumePolicy policy_,
        Prescriptions prescriptions_,
        uint256 lockPerDose_,
        uint256 excessMultiplier_
    ) Ownable(governance) {
        registry = registry_;
        vault = vault_;
        policy = policy_;
        prescriptions = prescriptions_;
        _setLockRates(lockPerDose_, excessMultiplier_);
    }

    // --- governance ---

    function setReports(address reports_) external onlyOwner {
        if (reports != address(0)) revert AlreadySet();
        if (reports_ == address(0)) revert InvalidParameter();
        reports = reports_;
        emit ReportsSet(reports_);
    }

    /// @notice Applies to later handoffs; existing locks are unchanged.
    function setLockRates(uint256 lockPerDose_, uint256 excessMultiplier_) external onlyOwner {
        _setLockRates(lockPerDose_, excessMultiplier_);
    }

    function renounceOwnership() public view override onlyOwner {
        revert CannotRenounce();
    }

    // --- handoffs ---

    /// @notice Unit IDs include the manufacturer, so no one can take another's serial.
    function unitIdOf(uint32 manufacturerId, bytes32 serialHash) public pure returns (bytes32) {
        return keccak256(abi.encode(manufacturerId, serialHash));
    }

    function commission(bytes32 productId, uint32 doses, bytes32[] calldata serialHashes) external {
        _checkBatch(serialHashes.length);
        if (productId == 0 || doses == 0) revert InvalidParameter();
        uint32 orgId = _operationalOrg();
        if (registry.roleOf(orgId) != MemberRegistry.Role.Manufacturer) revert WrongRole(orgId);
        for (uint256 i = 0; i < serialHashes.length; ++i) {
            bytes32 id = unitIdOf(orgId, serialHashes[i]);
            Unit storage u = _units[id];
            if (u.status != Status.None) revert UnitExists(id);
            u.status = Status.InStock;
            u.custodian = orgId;
            u.doses = doses;
            u.productId = productId;
            _raiseLock(id, orgId, lockPerDose * doses);
            emit UnitCommissioned(id, orgId, msg.sender, productId, doses);
        }
    }

    /// @notice Sender's signature. The sender stays liable until the recipient signs.
    /// @param maxSurcharge largest extra lock per unit the sender accepts if the
    /// pharmacy is above its expected level when it signs
    function signOut(bytes32[] calldata unitIds, uint32 toOrg, uint256 maxSurcharge) external {
        _checkBatch(unitIds.length);
        uint32 orgId = _operationalOrg();
        _requireOperational(toOrg);
        _checkRoute(registry.roleOf(orgId), registry.roleOf(toOrg), orgId == toOrg);
        for (uint256 i = 0; i < unitIds.length; ++i) {
            Unit storage u = _held(unitIds[i], orgId, Status.InStock);
            if (u.dispensed != 0) revert UnitOpened(unitIds[i]);
            u.status = Status.InTransit;
            u.recipient = toOrg;
            u.maxSurcharge = maxSurcharge;
            emit SignedOut(unitIds[i], orgId, toOrg, msg.sender);
        }
    }

    /// @notice Recipient's signature. From here a problem falls on the recipient,
    /// so check the package first.
    function signIn(bytes32[] calldata unitIds) external {
        _checkBatch(unitIds.length);
        uint32 orgId = _operationalOrg();
        bool pharmacy = registry.roleOf(orgId) == MemberRegistry.Role.Pharmacy;
        for (uint256 i = 0; i < unitIds.length; ++i) {
            bytes32 id = unitIds[i];
            Unit storage u = _incoming(id, orgId);
            uint32 from = u.custodian;
            uint256 base = lockPerDose * u.doses;
            uint256 excess;
            uint256 surcharge;
            if (pharmacy) {
                uint256 usage;
                uint256 expected;
                (excess, usage, expected) = policy.recordReceipt(orgId, u.doses);
                if (excess > 0) surcharge = _surcharge(excess, usage, expected);
                if (surcharge > u.maxSurcharge) revert SurchargeAboveLimit(id, surcharge, u.maxSurcharge);
                if (surcharge > 0) _raiseLock(id, from, base + surcharge);
            }
            _raiseLock(id, orgId, base + surcharge);
            u.status = Status.InStock;
            u.custodian = orgId;
            u.recipient = 0;
            u.maxSurcharge = 0;
            emit SignedIn(id, from, orgId, msg.sender, excess, surcharge);
        }
    }

    /// @notice Sender recalls, or recipient refuses, a shipment not yet signed for.
    function endHandoff(bytes32[] calldata unitIds) external {
        _checkBatch(unitIds.length);
        uint32 orgId = registry.orgOfWorker(msg.sender);
        for (uint256 i = 0; i < unitIds.length; ++i) {
            Unit storage u = _units[unitIds[i]];
            _requireStatus(unitIds[i], u, Status.InTransit);
            if (u.custodian != orgId && u.recipient != orgId) revert NotRecipient(unitIds[i], u.recipient);
            u.status = Status.InStock;
            u.recipient = 0;
            u.maxSurcharge = 0;
            emit HandoffEnded(unitIds[i], orgId, msg.sender);
        }
    }

    /// @notice Dispense against a signed order. When the last dose leaves, every
    /// handler's bond for the unit unlocks.
    /// @dev A pharmacy short on bond may still serve patients; a suspended one may not.
    function dispense(bytes32 unitId, uint32 doses, Prescriptions.Order calldata order, bytes calldata signature)
        external
    {
        uint32 orgId = registry.orgOfWorker(msg.sender);
        if (!registry.isActive(orgId)) revert NotOperational(orgId);
        if (registry.roleOf(orgId) != MemberRegistry.Role.Pharmacy) revert WrongRole(orgId);
        Unit storage u = _held(unitId, orgId, Status.InStock);
        uint32 remaining = u.doses - u.dispensed;
        if (doses == 0 || doses > remaining) revert NotEnoughDoses(unitId, remaining);
        bytes32 orderId = prescriptions.consume(order, signature, orgId, u.productId, doses);
        policy.recordDispense(orgId, doses);
        u.dispensed += doses;
        remaining -= doses;
        emit UnitDispensed(unitId, orgId, orderId, msg.sender, doses, remaining);
        if (remaining == 0) {
            u.status = Status.Dispensed;
            _releaseAll(unitId);
        }
    }

    // --- expired, recalled or destroyed units ---

    function requestRetirement(bytes32 unitId, bytes32 reasonHash) external {
        uint32 orgId = registry.orgOfWorker(msg.sender);
        _held(unitId, orgId, Status.InStock).status = Status.RetirementRequested;
        emit RetirementRequested(unitId, orgId, msg.sender, reasonHash);
    }

    function cancelRetirement(bytes32 unitId) external {
        uint32 orgId = registry.orgOfWorker(msg.sender);
        _held(unitId, orgId, Status.RetirementRequested).status = Status.InStock;
        emit RetirementCancelled(unitId, orgId, msg.sender);
    }

    /// @notice An independent lab or inspector confirms the unit is out of use.
    function confirmRetirement(bytes32 unitId, bytes32 evidenceHash) external {
        uint32 labId = registry.orgOfWorker(msg.sender);
        if (!registry.isActive(labId)) revert NotOperational(labId);
        if (registry.roleOf(labId) != MemberRegistry.Role.Lab) revert WrongRole(labId);
        Unit storage u = _units[unitId];
        _requireStatus(unitId, u, Status.RetirementRequested);
        u.status = Status.Retired;
        _releaseAll(unitId);
        emit UnitRetired(unitId, labId, msg.sender, evidenceHash);
    }

    // --- claims ---

    /// @notice Freeze a live unit and return who is liable by default.
    function freeze(bytes32 unitId) external onlyReports returns (uint32 custodian) {
        Unit storage u = _units[unitId];
        if (u.disputed) revert UnitIsFrozen(unitId);
        if (u.status != Status.InStock && u.status != Status.InTransit && u.status != Status.RetirementRequested) {
            revert WrongStatus(unitId, u.status);
        }
        u.disputed = true;
        emit UnitFrozen(unitId, true);
        return u.custodian;
    }

    function unfreeze(bytes32 unitId) external onlyReports {
        _units[unitId].disputed = false;
        emit UnitFrozen(unitId, false);
    }

    /// @notice Take a unit out of circulation after an upheld claim.
    /// @return faultLock what the party at fault had locked on it
    function condemn(bytes32 unitId, uint32 atFaultOrg) external onlyReports returns (uint256 faultLock) {
        Unit storage u = _units[unitId];
        faultLock = lockOf(unitId, atFaultOrg);
        u.status = Status.Condemned;
        u.disputed = false;
        u.recipient = 0;
        _releaseAll(unitId);
        emit UnitCondemned(unitId, atFaultOrg);
    }

    // --- views ---

    function getUnit(bytes32 unitId) external view returns (Unit memory) {
        return _units[unitId];
    }

    /// @notice Everyone who handled the unit and what each has locked on it now.
    function handlersOf(bytes32 unitId) external view returns (Handler[] memory) {
        return _handlers[unitId];
    }

    function hasHandled(bytes32 unitId, uint32 orgId) external view returns (bool) {
        Handler[] storage hs = _handlers[unitId];
        for (uint256 i = 0; i < hs.length; ++i) {
            if (hs[i].orgId == orgId) return true;
        }
        return false;
    }

    function lockOf(bytes32 unitId, uint32 orgId) public view returns (uint256) {
        Handler[] storage hs = _handlers[unitId];
        for (uint256 i = 0; i < hs.length; ++i) {
            if (hs[i].orgId == orgId) return hs[i].locked;
        }
        return 0;
    }

    // --- internals ---

    function _setLockRates(uint256 lockPerDose_, uint256 excessMultiplier_) private {
        if (lockPerDose_ == 0 || lockPerDose_ > MAX_LOCK_PER_DOSE || excessMultiplier_ == 0 || excessMultiplier_ > 100)
        {
            revert InvalidParameter();
        }
        lockPerDose = lockPerDose_;
        excessMultiplier = excessMultiplier_;
        emit LockRatesSet(lockPerDose_, excessMultiplier_);
    }

    function _surcharge(uint256 excess, uint256 usage, uint256 expected) private view returns (uint256) {
        return lockPerDose * excess * excessMultiplier * usage / (expected == 0 ? 1 : expected);
    }

    function _checkBatch(uint256 n) private pure {
        if (n == 0 || n > MAX_BATCH) revert BadBatch();
    }

    function _operationalOrg() private view returns (uint32 orgId) {
        orgId = registry.orgOfWorker(msg.sender);
        _requireOperational(orgId);
    }

    function _requireOperational(uint32 orgId) private view {
        if (!registry.isActive(orgId) || !vault.isBonded(orgId)) revert NotOperational(orgId);
    }

    /// @dev Product flows down the chain; unopened units may go back one step.
    function _checkRoute(MemberRegistry.Role from, MemberRegistry.Role to, bool same) private pure {
        MemberRegistry.Role m = MemberRegistry.Role.Manufacturer;
        MemberRegistry.Role d = MemberRegistry.Role.Distributor;
        MemberRegistry.Role p = MemberRegistry.Role.Pharmacy;
        bool ok = !same
            && ((from == m && (to == d || to == p)) || (from == d && (to == d || to == p || to == m))
                || (from == p && to == d));
        if (!ok) revert RouteNotAllowed(from, to);
    }

    function _requireStatus(bytes32 id, Unit storage u, Status expected) private view {
        if (u.status != expected) revert WrongStatus(id, u.status);
        if (u.disputed) revert UnitIsFrozen(id);
    }

    function _held(bytes32 id, uint32 orgId, Status expected) private view returns (Unit storage u) {
        u = _units[id];
        _requireStatus(id, u, expected);
        if (u.custodian != orgId) revert NotCustodian(id, u.custodian);
    }

    function _incoming(bytes32 id, uint32 orgId) private view returns (Unit storage u) {
        u = _units[id];
        _requireStatus(id, u, Status.InTransit);
        if (u.recipient != orgId) revert NotRecipient(id, u.recipient);
    }

    /// @dev Bring a handler's lock on a unit up to `amount`. Never lowers it.
    function _raiseLock(bytes32 id, uint32 orgId, uint256 amount) private {
        Handler[] storage hs = _handlers[id];
        for (uint256 i = 0; i < hs.length; ++i) {
            if (hs[i].orgId != orgId) continue;
            if (hs[i].locked < amount) {
                vault.lock(orgId, amount - hs[i].locked);
                hs[i].locked = amount;
            }
            return;
        }
        if (hs.length == MAX_HANDLERS) revert TooManyHandlers(id);
        hs.push(Handler(orgId, amount));
        vault.lock(orgId, amount);
    }

    /// @dev Handlers stay on record with nothing locked.
    function _releaseAll(bytes32 id) private {
        Handler[] storage hs = _handlers[id];
        for (uint256 i = 0; i < hs.length; ++i) {
            uint256 amount = hs[i].locked;
            hs[i].locked = 0;
            vault.unlock(hs[i].orgId, amount);
        }
    }
}
