// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {Ownable, Ownable2Step} from "@openzeppelin/contracts/access/Ownable2Step.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {MemberRegistry} from "./MemberRegistry.sol";

/// @title Each pharmacy's expected level, and how far above it the pharmacy is
/// @notice The rule, applied once per period:
///   target = doses dispensed last period + 15% headroom
///   level  = target, moved at most 10% from the old level,
///            and kept within 50%-150% of the volume approved at admission
///   expected level = level * facility multiplier (e.g. hospice, cancer center)
/// Only doses dispensed against a signed order raise the level, and the ceiling
/// means a pharmacy cannot grow without limit unless governance approves more.
/// Doses a prescriber orders above its own approved volume do not count.
contract VolumePolicy is Ownable2Step {
    uint256 private constant BPS = 10_000;
    uint256 public constant HEADROOM_BPS = 1_500;
    uint256 public constant STEP_BPS = 1_000;
    uint256 public constant FLOOR_BPS = 5_000;
    uint256 public constant CEILING_BPS = 15_000;
    /// From the ceiling to the floor takes 11 steps, so 12 settles any gap.
    uint256 private constant MAX_CATCH_UP = 12;

    struct Volume {
        bool started;
        uint64 period;
        uint64 level;
        uint64 received; // this period
        uint64 receivedPrev; // last period
        uint64 dispensed; // this period, on orders within the prescriber's approved volume
    }

    struct Prescribed {
        uint64 period;
        uint64 doses;
    }

    MemberRegistry public immutable registry;
    uint64 public immutable periodLength;
    address public supplyChain;

    mapping(MemberRegistry.Facility => uint256) public facilityMultiplierBps;
    mapping(uint32 => Volume) private _volumes;
    mapping(uint32 => Prescribed) private _prescribed;

    event SupplyChainSet(address supplyChain);
    event FacilityMultiplierSet(MemberRegistry.Facility indexed facility, uint256 bps);
    event LevelChanged(uint32 indexed pharmacyId, uint64 period, uint64 level);

    error NotSupplyChain();
    error AlreadySet();
    error InvalidParameter();
    error CannotRenounce();

    modifier onlySupplyChain() {
        if (msg.sender != supplyChain) revert NotSupplyChain();
        _;
    }

    constructor(address governance, MemberRegistry registry_, uint64 periodLength_) Ownable(governance) {
        if (periodLength_ == 0) revert InvalidParameter();
        registry = registry_;
        periodLength = periodLength_;
        _setMultiplier(MemberRegistry.Facility.Retail, 10_000);
        _setMultiplier(MemberRegistry.Facility.Hospital, 15_000);
        _setMultiplier(MemberRegistry.Facility.Hospice, 30_000);
        _setMultiplier(MemberRegistry.Facility.CancerCenter, 30_000);
    }

    function setSupplyChain(address supplyChain_) external onlyOwner {
        if (supplyChain != address(0)) revert AlreadySet();
        if (supplyChain_ == address(0)) revert InvalidParameter();
        supplyChain = supplyChain_;
        emit SupplyChainSet(supplyChain_);
    }

    /// @notice Multiplier between 1x and 10x.
    function setFacilityMultiplier(MemberRegistry.Facility facility, uint256 bps) external onlyOwner {
        _setMultiplier(facility, bps);
    }

    function renounceOwnership() public view override onlyOwner {
        revert CannotRenounce();
    }

    /// @notice Record doses a pharmacy signed for.
    /// @return excess how many of these doses are above the expected level
    /// @return usage doses received over the sliding period, including these
    /// @return expected the pharmacy's expected level
    /// @return period the period the doses count in, needed to undo them on return
    function recordReceipt(uint32 pharmacyId, uint32 doses)
        external
        onlySupplyChain
        returns (uint256 excess, uint256 usage, uint256 expected, uint64 period)
    {
        Volume storage v = _roll(pharmacyId);
        v.received += doses;
        usage = _usage(v);
        expected = _expected(pharmacyId, v.level);
        excess = usage > expected ? Math.min(usage - expected, doses) : 0;
        period = v.period;
    }

    /// @notice Take back doses the pharmacy received in `period` and has returned.
    /// Receipts older than the last period no longer count, so nothing changes.
    function recordReturn(uint32 pharmacyId, uint32 doses, uint64 period) external onlySupplyChain {
        Volume storage v = _roll(pharmacyId);
        if (period == v.period) v.received -= doses;
        else if (period + 1 == v.period) v.receivedPrev -= doses;
    }

    /// @notice Only doses within the prescriber's approved volume raise the level.
    function recordDispense(uint32 pharmacyId, uint32 prescriberOrg, uint32 doses) external onlySupplyChain {
        (uint64 before, uint64 approved) = prescriberStatus(prescriberOrg);
        _prescribed[prescriberOrg] = Prescribed(uint64(block.timestamp) / periodLength, before + doses);
        uint256 room = approved > before ? approved - before : 0;
        _roll(pharmacyId).dispensed += uint64(Math.min(doses, room));
    }

    /// @notice Doses dispensed on a prescriber's orders this period, and its approved volume.
    function prescriberStatus(uint32 prescriberOrg) public view returns (uint64 prescribed, uint64 approved) {
        Prescribed storage p = _prescribed[prescriberOrg];
        prescribed = p.period == uint64(block.timestamp) / periodLength ? p.doses : 0;
        approved = registry.monthlyDosesOf(prescriberOrg);
    }

    /// @notice Current standing of a pharmacy.
    function status(uint32 pharmacyId) external view returns (uint256 usage, uint256 expected, uint64 dispensed) {
        Volume memory v = _current(pharmacyId);
        return (_usage(v), _expected(pharmacyId, v.level), v.dispensed);
    }

    function _setMultiplier(MemberRegistry.Facility facility, uint256 bps) private {
        if (facility == MemberRegistry.Facility.None || bps < BPS || bps > 10 * BPS) revert InvalidParameter();
        facilityMultiplierBps[facility] = bps;
        emit FacilityMultiplierSet(facility, bps);
    }

    function _roll(uint32 pharmacyId) private returns (Volume storage v) {
        v = _volumes[pharmacyId];
        Volume memory next = _current(pharmacyId);
        if (next.level != v.level) emit LevelChanged(pharmacyId, next.period, next.level);
        _volumes[pharmacyId] = next;
    }

    /// @dev Stored volume brought forward to the present period.
    function _current(uint32 pharmacyId) private view returns (Volume memory v) {
        v = _volumes[pharmacyId];
        uint64 baseline = registry.monthlyDosesOf(pharmacyId);
        uint64 nowPeriod = uint64(block.timestamp) / periodLength;
        if (!v.started) {
            v.started = true;
            v.period = nowPeriod;
            v.level = baseline;
            return v;
        }
        uint256 gap = nowPeriod - v.period;
        if (gap > 0) {
            for (uint256 i = 0; i < gap && i < MAX_CATCH_UP; ++i) {
                v.level = _nextLevel(v.level, v.dispensed, baseline);
                v.dispensed = 0;
            }
            v.receivedPrev = gap == 1 ? v.received : 0;
            v.received = 0;
            v.period = nowPeriod;
        }
        // Governance may have changed the approved volume since.
        v.level = uint64(_clamp(v.level, baseline * FLOOR_BPS / BPS, baseline * CEILING_BPS / BPS));
    }

    function _nextLevel(uint256 level, uint256 dispensed, uint256 baseline) private pure returns (uint64) {
        uint256 target = dispensed * (BPS + HEADROOM_BPS) / BPS;
        target = _clamp(target, level * (BPS - STEP_BPS) / BPS, level * (BPS + STEP_BPS) / BPS);
        return uint64(_clamp(target, baseline * FLOOR_BPS / BPS, baseline * CEILING_BPS / BPS));
    }

    /// @dev Sliding window: all of this period plus the part of the last one that
    /// is still less than a full period old. Stops a pharmacy doubling up across
    /// a period boundary.
    function _usage(Volume memory v) private view returns (uint256) {
        uint256 remaining = periodLength - (block.timestamp % periodLength);
        return v.received + uint256(v.receivedPrev) * remaining / periodLength;
    }

    function _expected(uint32 pharmacyId, uint256 level) private view returns (uint256) {
        return level * facilityMultiplierBps[registry.facilityOf(pharmacyId)] / BPS;
    }

    function _clamp(uint256 x, uint256 lo, uint256 hi) private pure returns (uint256) {
        return Math.min(Math.max(x, lo), hi);
    }
}
