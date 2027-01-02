// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {Ownable, Ownable2Step} from "@openzeppelin/contracts/access/Ownable2Step.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {BondVault} from "./BondVault.sol";
import {LabDraw} from "./LabDraw.sol";
import {MemberRegistry} from "./MemberRegistry.sol";
import {SupplyChain} from "./SupplyChain.sol";

/// @title Staked reports and independent rulings
/// @notice A member stakes part of its bond on a claim. If the accused does not
/// contest it in time, the claim holds. If it is contested, a lab drawn from the
/// pool every member accepted decides. The loser pays, including the lab's fee,
/// which is the same whatever the lab finds.
contract Reports is Ownable2Step {
    enum Kind { Tampering, MissingUnit, AbnormalVolume }
    enum Status { None, Open, Contested, Upheld, Rejected, Voided }

    struct Case {
        Kind kind;
        Status status;
        uint8 labAttempts;
        uint32 reporter;
        uint32 accused;
        uint32 lab; // 0 until drawn
        uint32 lastLab; // missed its deadline
        uint32 retirementLab; // confirmed the unit's retirement, so it cannot judge it
        uint32 atFault;
        uint64 deadline; // to contest while Open; for the lab once drawn
        uint64 drawBlock; // its hash decides the lab; 0 when no draw is pending
        bytes32 unitId; // zero for AbnormalVolume
        bytes32 evidenceHash;
        bytes32 rulingHash;
        uint256 stake;
        uint256 labFee;
        uint256 penalty; // actually taken
    }

    struct Params {
        uint256 stake; // what a false claim costs
        uint256 minPenalty;
        uint256 unitPenaltyMultiplier; // penalty = lock on the unit * this
        uint256 volumePenaltyBps; // share of the whole bond for abnormal volume
        uint256 rewardBps; // reporter's fixed share of the penalty
        uint256 labFee; // paid to the lab that rules; also what a missed deadline costs it
        uint64 responseWindow;
        uint64 rulingWindow;
    }

    uint8 public constant MAX_LAB_ATTEMPTS = 3;

    MemberRegistry public immutable registry;
    BondVault public immutable vault;
    SupplyChain public immutable supplyChain;

    Params private _params;
    uint256 public caseCount;
    mapping(uint256 => Case) private _cases;
    mapping(uint32 => uint256) public openVolumeCase;

    event ParamsSet(Params params);
    event Reported(uint256 indexed caseId, Kind kind, uint32 indexed reporter, uint32 indexed accused, bytes32 unitId, address worker, bytes32 evidenceHash, uint256 stake, uint64 respondBy);
    event Contested(uint256 indexed caseId, address by);
    event DrawRequested(uint256 indexed caseId, uint64 drawBlock);
    event LabAssigned(uint256 indexed caseId, uint32 indexed lab, uint8 attempt, uint64 ruleBy);
    event Closed(uint256 indexed caseId, Status status, uint32 indexed atFault, uint256 penalty, bytes32 rulingHash);

    error InvalidParameter();
    error NotOperational(uint32 orgId);
    error CannotAccuse(uint32 orgId);
    error CaseAlreadyOpen(uint256 caseId);
    error WrongStatus(Status status);
    error WindowClosed(uint64 deadline);
    error WindowOpen(uint64 deadline);
    error NotAccused();
    error NotAssignedLab();
    error NoDrawPending();
    error DrawPending(uint64 drawBlock);
    error EvidenceRequired();
    error CannotRenounce();

    constructor(
        address governance,
        MemberRegistry registry_,
        BondVault vault_,
        SupplyChain supplyChain_,
        Params memory params_
    ) Ownable(governance) {
        registry = registry_;
        vault = vault_;
        supplyChain = supplyChain_;
        _setParams(params_);
    }

    /// @notice Open cases keep their stake; penalties use the rates at closing.
    function setParams(Params calldata params_) external onlyOwner {
        _setParams(params_);
    }

    function renounceOwnership() public view override onlyOwner {
        revert CannotRenounce();
    }

    // --- filing ---

    /// @notice Report tampering or a missing unit.
    /// @param accused 0 for the default: the last company that signed for the unit.
    /// Naming another handler sends the case straight to a lab, because only the
    /// default party carries the burden of answering.
    function reportUnit(Kind kind, bytes32 unitId, uint32 accused, bytes32 evidenceHash)
        external
        returns (uint256 caseId)
    {
        if (kind == Kind.AbnormalVolume) revert InvalidParameter();
        uint32 reporter = _reporter();
        (uint32 custodian, uint32 retirementLab) = supplyChain.freeze(unitId);
        if (accused == 0) accused = custodian;
        if (!supplyChain.hasHandled(unitId, accused)) revert CannotAccuse(accused);
        caseId = _file(kind, reporter, accused, unitId, evidenceHash);
        _cases[caseId].retirementLab = retirementLab;
        if (accused != custodian) _requestDraw(caseId);
    }

    /// @notice Report a company for shipping, receiving or prescribing abnormal volume.
    function reportVolume(uint32 accused, bytes32 evidenceHash) external returns (uint256 caseId) {
        uint32 reporter = _reporter();
        MemberRegistry.Role role = registry.roleOf(accused);
        if (
            role != MemberRegistry.Role.Manufacturer && role != MemberRegistry.Role.Distributor
                && role != MemberRegistry.Role.Pharmacy && role != MemberRegistry.Role.Prescriber
        ) revert CannotAccuse(accused);
        if (openVolumeCase[accused] != 0) revert CaseAlreadyOpen(openVolumeCase[accused]);
        caseId = _file(Kind.AbnormalVolume, reporter, accused, 0, evidenceHash);
        openVolumeCase[accused] = caseId;
    }

    // --- answering ---

    function contest(uint256 caseId) external {
        Case storage c = _inStatus(caseId, Status.Open);
        _requireAccused(c);
        if (block.timestamp >= c.deadline) revert WindowClosed(c.deadline);
        emit Contested(caseId, msg.sender);
        _requestDraw(caseId);
    }

    /// @notice The accused accepts the claim without waiting. Admin only: it costs bond.
    function concede(uint256 caseId) external {
        Case storage c = _cases[caseId];
        if (c.status != Status.Open && c.status != Status.Contested) revert WrongStatus(c.status);
        if (registry.adminOf(c.accused) != msg.sender) revert NotAccused();
        _uphold(caseId, c.accused, 0);
    }

    /// @notice Anyone can close a claim nobody contested in time.
    function closeUncontested(uint256 caseId) external {
        Case storage c = _inStatus(caseId, Status.Open);
        if (block.timestamp < c.deadline) revert WindowOpen(c.deadline);
        _uphold(caseId, c.accused, 0);
    }

    // --- rulings ---

    /// @notice Anyone can settle a pending draw. If its block is too old to read, a
    /// new draw starts: either side can settle one in time, so neither can stall.
    /// With no eligible lab the case waits; reassignLab tries again later.
    function drawLab(uint256 caseId) external {
        Case storage c = _inStatus(caseId, Status.Contested);
        if (c.drawBlock == 0) revert NoDrawPending();
        bytes32 hash = LabDraw.outcome(c.drawBlock);
        if (hash == 0) {
            c.drawBlock = LabDraw.request();
            emit DrawRequested(caseId, c.drawBlock);
            return;
        }
        ++c.labAttempts;
        uint256 seed = uint256(keccak256(abi.encode(hash, caseId, c.labAttempts)));
        c.lab = LabDraw.pick(registry, vault, seed, c.reporter, c.retirementLab, c.lastLab);
        c.drawBlock = 0;
        c.deadline = uint64(block.timestamp) + _params.rulingWindow;
        if (c.lab != 0) vault.addHold(c.lab);
        emit LabAssigned(caseId, c.lab, c.labAttempts, c.deadline);
    }

    /// @param atFault who is responsible if the claim holds. A lab may find
    /// another handler of the unit at fault, including the reporter.
    function rule(uint256 caseId, bool upheld, uint32 atFault, bytes32 rulingHash) external {
        Case storage c = _inStatus(caseId, Status.Contested);
        if (c.lab == 0 || registry.orgOfWorker(msg.sender) != c.lab || !registry.isActive(c.lab)) {
            revert NotAssignedLab();
        }
        if (rulingHash == 0) revert EvidenceRequired();
        if (upheld) {
            bool allowed = c.unitId == 0 ? atFault == c.accused : supplyChain.hasHandled(c.unitId, atFault);
            if (!allowed) revert CannotAccuse(atFault);
            _uphold(caseId, atFault, rulingHash);
            // The unit was not properly retired after all.
            if (c.retirementLab != 0) vault.slash(c.retirementLab, _params.minPenalty, 0, 0, 0, 0);
        } else {
            _reject(caseId, rulingHash);
        }
    }

    /// @notice Anyone can move a case on when the lab misses its deadline, which costs
    /// the lab its fee. After the last attempt the case is void and the stake is returned.
    function reassignLab(uint256 caseId) external {
        Case storage c = _inStatus(caseId, Status.Contested);
        if (c.drawBlock != 0) revert DrawPending(c.drawBlock);
        if (block.timestamp < c.deadline) revert WindowOpen(c.deadline);
        if (c.lab != 0) vault.slash(c.lab, c.labFee, 0, 0, 0, 0);
        if (c.labAttempts < MAX_LAB_ATTEMPTS) {
            if (c.lab != 0) vault.removeHold(c.lab);
            _requestDraw(caseId);
            return;
        }
        _close(caseId, Status.Voided, 0, 0);
        vault.unlock(c.reporter, c.stake);
        if (c.unitId != 0) supplyChain.unfreeze(c.unitId);
        emit Closed(caseId, Status.Voided, 0, 0, 0);
    }

    // --- views ---

    function getCase(uint256 caseId) external view returns (Case memory) {
        return _cases[caseId];
    }

    function params() external view returns (Params memory) {
        return _params;
    }

    // --- internals ---

    function _setParams(Params memory p) private {
        if (
            p.stake == 0 || p.minPenalty == 0 || p.unitPenaltyMultiplier == 0 || p.volumePenaltyBps == 0
                || p.volumePenaltyBps > 10_000 || p.rewardBps == 0 || p.rewardBps > 5_000 || p.labFee == 0
                || p.labFee > p.stake || p.labFee > p.minPenalty / 2 || p.responseWindow == 0 || p.rulingWindow == 0
        ) revert InvalidParameter();
        _params = p;
        emit ParamsSet(p);
    }

    function _reporter() private view returns (uint32 orgId) {
        orgId = registry.orgOfWorker(msg.sender);
        if (!registry.isActive(orgId)) revert NotOperational(orgId);
    }

    function _file(Kind kind, uint32 reporter, uint32 accused, bytes32 unitId, bytes32 evidenceHash)
        private
        returns (uint256 caseId)
    {
        if (evidenceHash == 0) revert EvidenceRequired();
        if (reporter == accused) revert CannotAccuse(accused);
        uint256 stake = _params.stake;
        vault.lock(reporter, stake);
        vault.addHold(accused);
        caseId = ++caseCount;
        Case storage c = _cases[caseId];
        c.kind = kind;
        c.status = Status.Open;
        c.reporter = reporter;
        c.accused = accused;
        c.unitId = unitId;
        c.evidenceHash = evidenceHash;
        c.stake = stake;
        c.labFee = _params.labFee;
        c.deadline = uint64(block.timestamp) + _params.responseWindow;
        emit Reported(caseId, kind, reporter, accused, unitId, msg.sender, evidenceHash, stake, c.deadline);
    }

    function _requestDraw(uint256 caseId) private {
        Case storage c = _cases[caseId];
        c.status = Status.Contested;
        c.lastLab = c.lab;
        c.lab = 0;
        c.drawBlock = LabDraw.request();
        emit DrawRequested(caseId, c.drawBlock);
    }

    function _uphold(uint256 caseId, uint32 atFault, bytes32 rulingHash) private {
        Case storage c = _cases[caseId];
        Params storage p = _params;
        _close(caseId, Status.Upheld, atFault, rulingHash);
        vault.unlock(c.reporter, c.stake);

        uint256 penalty;
        if (c.unitId != 0) {
            penalty = supplyChain.condemn(c.unitId, atFault) * p.unitPenaltyMultiplier;
        } else {
            penalty = vault.account(atFault).total * p.volumePenaltyBps / 10_000;
        }
        penalty = Math.max(penalty, p.minPenalty);
        // A reporter found at fault earns nothing and loses its stake as well.
        bool selfInflicted = atFault == c.reporter;
        if (selfInflicted) penalty += c.stake;
        c.penalty = vault.slash(atFault, penalty, selfInflicted ? 0 : c.reporter, p.rewardBps, c.lab, c.labFee);
        emit Closed(caseId, Status.Upheld, atFault, c.penalty, rulingHash);
    }

    function _reject(uint256 caseId, bytes32 rulingHash) private {
        Case storage c = _cases[caseId];
        _close(caseId, Status.Rejected, 0, rulingHash);
        vault.unlock(c.reporter, c.stake);
        c.penalty = vault.slash(c.reporter, c.stake, 0, 0, c.lab, c.labFee);
        if (c.unitId != 0) supplyChain.unfreeze(c.unitId);
        emit Closed(caseId, Status.Rejected, 0, c.penalty, rulingHash);
    }

    function _close(uint256 caseId, Status status, uint32 atFault, bytes32 rulingHash) private {
        Case storage c = _cases[caseId];
        c.status = status;
        c.atFault = atFault;
        c.rulingHash = rulingHash;
        vault.removeHold(c.accused);
        if (c.lab != 0) vault.removeHold(c.lab);
        if (c.unitId == 0) openVolumeCase[c.accused] = 0;
    }

    function _inStatus(uint256 caseId, Status expected) private view returns (Case storage c) {
        c = _cases[caseId];
        if (c.status != expected) revert WrongStatus(c.status);
    }

    function _requireAccused(Case storage c) private view {
        if (registry.adminOf(c.accused) == msg.sender) return;
        MemberRegistry.Worker memory w = registry.getWorker(msg.sender);
        if (!w.active || w.orgId != c.accused) revert NotAccused();
    }
}
