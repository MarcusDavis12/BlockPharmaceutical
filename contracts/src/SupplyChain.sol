// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {Ownable, Ownable2Step} from "@openzeppelin/contracts/access/Ownable2Step.sol";
import {BondVault} from "./BondVault.sol";
import {LabDraw} from "./LabDraw.sol";
import {MemberRegistry} from "./MemberRegistry.sol";
import {Prescriptions} from "./Prescriptions.sol";
import {VolumePolicy} from "./VolumePolicy.sol";

/// @title Units of product, signed handoffs and the bond locked behind each one
contract SupplyChain is Ownable2Step {
    enum Status { None, InStock, InTransit, RetirementRequested, Dispensed, Retired, Condemned, RetirementConfirmed }
    enum RetirementStatus { None, Drawing, Assigned, Confirmed, Rejected }

    struct Unit {
        Status status;
        bool disputed; // frozen while a claim is open
        uint32 custodian; // last company that signed for the unit
        uint32 recipient; // set while in transit
        uint32 doses;
        uint32 dispensed;
        uint32 receivedPeriod; // volume period the holding pharmacy's receipt counts in
        uint32 retirementId; // request the unit is part of
        uint32 retirementLab; // drawn for this unit; kept for later requests
        bytes32 productId;
        uint256 maxSurcharge; // largest surcharge the sender agreed to
    }

    struct Retirement {
        RetirementStatus status;
        uint32 orgId; // who asked and pays the fee
        uint32 lab;
        uint32 lastLab; // missed its deadline
        uint64 drawBlock; // its hash decides the lab
        uint64 deadline; // for the lab while Assigned; end of the challenge window once Confirmed
        uint256 fee;
        bytes32[] unitIds;
    }

    struct RetirementRules {
        uint256 fee; // per request, paid to the lab
        uint64 rulingWindow;
        uint64 challengeWindow; // at most the vault's withdrawal delay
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

    RetirementRules private _retirementRules;
    uint32 public retirementCount;
    mapping(uint32 => Retirement) private _retirements;

    event ReportsSet(address reports);
    event LockRatesSet(uint256 lockPerDose, uint256 excessMultiplier);
    event UnitCommissioned(bytes32 indexed unitId, uint32 indexed orgId, address indexed worker, bytes32 productId, uint32 doses);
    event SignedOut(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker);
    event SignedIn(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker, uint256 excessDoses, uint256 surcharge);
    event HandoffEnded(bytes32 indexed unitId, uint32 indexed byOrg, address worker);
    event UnitDispensed(bytes32 indexed unitId, uint32 indexed pharmacyId, bytes32 indexed orderId, address worker, uint32 doses, uint32 remaining);
    event RetirementRequested(bytes32 indexed unitId, uint32 indexed retirementId, uint32 orgId, address worker, bytes32 reasonHash);
    event RetirementDrawRequested(uint32 indexed retirementId, uint64 drawBlock);
    event RetirementLabAssigned(uint32 indexed retirementId, uint32 indexed lab, uint64 ruleBy);
    event RetirementRuled(bytes32 indexed unitId, uint32 indexed retirementId, uint32 lab, address worker, bool confirmed, bytes32 evidenceHash);
    event UnitRetired(bytes32 indexed unitId, uint32 indexed retirementId);
    event RetirementRulesSet(RetirementRules rules);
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
    error DifferentLabs(bytes32 unitId);
    error WrongRetirementStatus(uint32 retirementId, RetirementStatus status);
    error DrawLapsed(uint32 retirementId);
    error DrawNotLapsed(uint32 retirementId);
    error NotAssignedLab();
    error TooEarly(uint64 notBefore);
    error NothingToFinalize(uint32 retirementId);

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
        uint256 excessMultiplier_,
        RetirementRules memory retirementRules_
    ) Ownable(governance) {
        registry = registry_;
        vault = vault_;
        policy = policy_;
        prescriptions = prescriptions_;
        _setLockRates(lockPerDose_, excessMultiplier_);
        _setRetirementRules(retirementRules_);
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

    /// @notice Applies to later requests and rulings; locked fees are unchanged.
    function setRetirementRules(RetirementRules calldata rules) external onlyOwner {
        _setRetirementRules(rules);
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
                uint64 period;
                (excess, usage, expected, period) = policy.recordReceipt(orgId, u.doses);
                u.receivedPeriod = uint32(period);
                if (excess > 0) surcharge = _surcharge(excess, usage, expected);
                if (surcharge > u.maxSurcharge) revert SurchargeAboveLimit(id, surcharge, u.maxSurcharge);
                if (surcharge > 0) _raiseLock(id, from, base + surcharge);
            } else if (u.receivedPeriod != 0) {
                policy.recordReturn(from, u.doses, u.receivedPeriod);
                u.receivedPeriod = 0;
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
        (bytes32 orderId, uint32 prescriberOrg) = prescriptions.consume(order, signature, orgId, u.productId, doses);
        policy.recordDispense(orgId, prescriberOrg, doses);
        u.dispensed += doses;
        remaining -= doses;
        emit UnitDispensed(unitId, orgId, orderId, msg.sender, doses, remaining);
        if (remaining == 0) {
            u.status = Status.Dispensed;
            _releaseAll(unitId);
        }
    }

    // --- expired, recalled or destroyed units ---

    /// @notice Ask for units to be retired. A randomly drawn lab inspects them for a
    /// fee, which is locked now and paid whatever it finds.
    /// @dev A unit keeps its lab for later requests, so a holder cannot ask again in
    /// the hope of an easier one. Units with different labs need separate requests.
    function requestRetirement(bytes32[] calldata unitIds, bytes32 reasonHash) external returns (uint32 id) {
        _checkBatch(unitIds.length);
        uint32 orgId = registry.orgOfWorker(msg.sender);
        id = ++retirementCount;
        uint32 lab = _units[unitIds[0]].retirementLab;
        for (uint256 i = 0; i < unitIds.length; ++i) {
            Unit storage u = _held(unitIds[i], orgId, Status.InStock);
            if (u.retirementLab != lab) revert DifferentLabs(unitIds[i]);
            u.status = Status.RetirementRequested;
            u.retirementId = id;
            emit RetirementRequested(unitIds[i], id, orgId, msg.sender, reasonHash);
        }
        Retirement storage r = _retirements[id];
        r.orgId = orgId;
        r.unitIds = unitIds;
        r.fee = _retirementRules.fee;
        vault.lock(orgId, r.fee);
        if (LabDraw.eligible(registry, vault, lab)) _assignLab(id, lab);
        else _requestDraw(id);
    }

    /// @notice Anyone can settle a pending draw. Left for 256 blocks it lapses, and
    /// only governance can assign a lab: a holder who dislikes the outcome cannot
    /// wait for another.
    function drawRetirementLab(uint32 id) external {
        Retirement storage r = _inRetirement(id, RetirementStatus.Drawing);
        bytes32 hash = LabDraw.outcome(r.drawBlock);
        if (hash == 0) revert DrawLapsed(id);
        uint32 lab = LabDraw.pick(registry, vault, uint256(keccak256(abi.encode(hash, id))), 0, 0, r.lastLab);
        if (lab == 0) _requestDraw(id); // none available yet
        else _assignLab(id, lab);
    }

    function assignLapsedRetirement(uint32 id, uint32 lab) external onlyOwner {
        Retirement storage r = _inRetirement(id, RetirementStatus.Drawing);
        if (LabDraw.outcome(r.drawBlock) != 0) revert DrawNotLapsed(id);
        if (registry.roleOf(lab) != MemberRegistry.Role.Lab) revert WrongRole(lab);
        if (!LabDraw.eligible(registry, vault, lab)) revert NotOperational(lab);
        _assignLab(id, lab);
    }

    /// @notice Anyone can replace a lab that missed its deadline, which costs the lab the fee.
    function reassignRetirementLab(uint32 id) external {
        Retirement storage r = _inRetirement(id, RetirementStatus.Assigned);
        if (block.timestamp < r.deadline) revert TooEarly(r.deadline);
        vault.removeHold(r.lab);
        vault.slash(r.lab, r.fee, 0, 0, 0, 0);
        r.lastLab = r.lab;
        r.lab = 0;
        _requestDraw(id);
    }

    /// @notice The assigned lab says whether the units are out of use. If so, the bonds
    /// stay locked, and the units can still be reported, for the challenge window.
    /// @dev Confirming needs a full bond. With a withdrawal delay at least as long as
    /// the window, that bond is still there if the finding is overturned.
    function ruleRetirement(uint32 id, bool confirmed, bytes32 evidenceHash) external {
        Retirement storage r = _inRetirement(id, RetirementStatus.Assigned);
        uint32 lab = r.lab;
        if (registry.orgOfWorker(msg.sender) != lab || !registry.isActive(lab)) revert NotAssignedLab();
        if (confirmed && !vault.isBonded(lab)) revert NotOperational(lab);
        r.status = confirmed ? RetirementStatus.Confirmed : RetirementStatus.Rejected;
        r.deadline = uint64(block.timestamp) + _retirementRules.challengeWindow;
        bytes32[] memory ids = r.unitIds;
        for (uint256 i = 0; i < ids.length; ++i) {
            Unit storage u = _units[ids[i]];
            if (u.retirementId != id) continue; // reported meanwhile
            if (confirmed) {
                u.status = Status.RetirementConfirmed;
            } else {
                u.status = Status.InStock;
                u.retirementId = 0;
            }
            emit RetirementRuled(ids[i], id, lab, msg.sender, confirmed, evidenceHash);
        }
        vault.removeHold(lab);
        vault.payLockedFee(r.orgId, lab, r.fee);
    }

    /// @notice Anyone can release the bonds once the challenge window is over. Units
    /// under a claim are skipped and can be finalized after it closes.
    function finalizeRetirement(uint32 id) external {
        Retirement storage r = _inRetirement(id, RetirementStatus.Confirmed);
        if (block.timestamp < r.deadline) revert TooEarly(r.deadline);
        bytes32[] memory ids = r.unitIds;
        bool any;
        for (uint256 i = 0; i < ids.length; ++i) {
            Unit storage u = _units[ids[i]];
            if (u.status != Status.RetirementConfirmed || u.disputed) continue;
            any = true;
            u.status = Status.Retired;
            _releaseAll(ids[i]);
            emit UnitRetired(ids[i], id);
        }
        if (!any) revert NothingToFinalize(id);
    }

    // --- claims ---

    /// @notice Freeze a live unit. One waiting for a retirement ruling leaves its request.
    /// @return custodian who is liable by default
    /// @return retirementLab the lab that confirmed its retirement, or 0
    function freeze(bytes32 unitId) external onlyReports returns (uint32 custodian, uint32 retirementLab) {
        Unit storage u = _units[unitId];
        if (u.disputed) revert UnitIsFrozen(unitId);
        if (u.status == Status.RetirementRequested) {
            u.status = Status.InStock;
            u.retirementId = 0;
        } else if (u.status == Status.RetirementConfirmed) {
            retirementLab = u.retirementLab;
        } else if (u.status != Status.InStock && u.status != Status.InTransit) {
            revert WrongStatus(unitId, u.status);
        }
        u.disputed = true;
        emit UnitFrozen(unitId, true);
        return (u.custodian, retirementLab);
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

    function getRetirement(uint32 id) external view returns (Retirement memory) {
        return _retirements[id];
    }

    function retirementRules() external view returns (RetirementRules memory) {
        return _retirementRules;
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

    function _setRetirementRules(RetirementRules memory rules) private {
        if (
            rules.fee == 0 || rules.rulingWindow == 0 || rules.challengeWindow == 0
                || rules.challengeWindow > vault.withdrawalDelay()
        ) revert InvalidParameter();
        _retirementRules = rules;
        emit RetirementRulesSet(rules);
    }

    function _inRetirement(uint32 id, RetirementStatus expected) private view returns (Retirement storage r) {
        r = _retirements[id];
        if (r.status != expected) revert WrongRetirementStatus(id, r.status);
    }

    function _requestDraw(uint32 id) private {
        Retirement storage r = _retirements[id];
        r.status = RetirementStatus.Drawing;
        r.drawBlock = LabDraw.request();
        emit RetirementDrawRequested(id, r.drawBlock);
    }

    function _assignLab(uint32 id, uint32 lab) private {
        Retirement storage r = _retirements[id];
        r.status = RetirementStatus.Assigned;
        r.lab = lab;
        r.deadline = uint64(block.timestamp) + _retirementRules.rulingWindow;
        bytes32[] memory ids = r.unitIds;
        for (uint256 i = 0; i < ids.length; ++i) {
            Unit storage u = _units[ids[i]];
            if (u.retirementId == id) u.retirementLab = lab;
        }
        vault.addHold(lab);
        emit RetirementLabAssigned(id, lab, r.deadline);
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
