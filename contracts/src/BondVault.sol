// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {Ownable, Ownable2Step} from "@openzeppelin/contracts/access/Ownable2Step.sol";
import {IERC20} from "@openzeppelin/contracts/token/ERC20/IERC20.sol";
import {SafeERC20} from "@openzeppelin/contracts/token/ERC20/utils/SafeERC20.sol";
import {Math} from "@openzeppelin/contracts/utils/math/Math.sol";
import {ReentrancyGuard} from "@openzeppelin/contracts/utils/ReentrancyGuard.sol";
import {MemberRegistry} from "./MemberRegistry.sol";

/// @title Company bonds, held in a dollar-pegged ERC-20
/// @notice Invariant: token balance >= sum of account totals + treatmentBalance.
contract BondVault is Ownable2Step, ReentrancyGuard {
    using SafeERC20 for IERC20;

    struct Account {
        uint256 total; // everything the company has posted and not lost
        uint256 locked; // held against units it handled and its own open reports
        uint256 withdrawing; // requested, waiting out the delay
        uint64 withdrawableAt;
        uint32 holds; // open claims against the company, or work assigned to a lab
    }

    IERC20 public immutable token;
    MemberRegistry public immutable registry;
    uint64 public immutable withdrawalDelay;

    /// Join bond = max(roleFloor, bondPerMonthlyDose * monthly doses).
    mapping(MemberRegistry.Role => uint256) public roleFloor;
    uint256 public bondPerMonthlyDose;

    address public treatmentFund;
    uint256 public treatmentBalance;

    address public supplyChain;
    address public reports;

    mapping(uint32 => Account) private _accounts;

    event ModulesSet(address supplyChain, address reports);
    event BondRatesSet(
        uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 prescriber, uint256 lab, uint256 perMonthlyDose
    );
    event TreatmentFundSet(address fund);
    event Deposited(uint32 indexed orgId, address indexed from, uint256 amount);
    event WithdrawalRequested(uint32 indexed orgId, uint256 amount, uint64 withdrawableAt);
    event WithdrawalCancelled(uint32 indexed orgId);
    event Withdrawn(uint32 indexed orgId, address indexed to, uint256 amount);
    event Locked(uint32 indexed orgId, uint256 amount);
    event Unlocked(uint32 indexed orgId, uint256 amount);
    event Slashed(uint32 indexed orgId, uint256 amount, uint32 indexed rewardedOrg, uint256 reward);
    event FeePaid(uint32 indexed orgId, uint32 indexed lab, uint256 amount);
    event TreatmentPaid(address indexed fund, uint256 amount);

    error NotModule();
    error ModulesAlreadySet();
    error ZeroAddress();
    error ZeroAmount();
    error NotOrgAdmin();
    error NotBondedRole();
    error InsufficientBond(uint32 orgId, uint256 available, uint256 needed);
    error WithdrawalNotReady(uint64 withdrawableAt);
    error ClaimsOpen(uint32 holds);
    error CannotRenounce();

    modifier onlyModule() {
        if (msg.sender != supplyChain && msg.sender != reports) revert NotModule();
        _;
    }

    modifier onlyAdmin(uint32 orgId) {
        if (registry.adminOf(orgId) != msg.sender) revert NotOrgAdmin();
        _;
    }

    constructor(address governance, MemberRegistry registry_, IERC20 token_, address fund, uint64 delay)
        Ownable(governance)
    {
        if (address(token_) == address(0) || fund == address(0)) revert ZeroAddress();
        registry = registry_;
        token = token_;
        treatmentFund = fund;
        withdrawalDelay = delay;
        emit TreatmentFundSet(fund);
    }

    // --- governance ---

    /// @notice One-time wiring. No later change can redirect bonds.
    function setModules(address supplyChain_, address reports_) external onlyOwner {
        if (supplyChain != address(0)) revert ModulesAlreadySet();
        if (supplyChain_ == address(0) || reports_ == address(0)) revert ZeroAddress();
        supplyChain = supplyChain_;
        reports = reports_;
        emit ModulesSet(supplyChain_, reports_);
    }

    function setBondRates(
        uint256 manufacturer,
        uint256 distributor,
        uint256 pharmacy,
        uint256 prescriber,
        uint256 lab,
        uint256 perMonthlyDose
    ) external onlyOwner {
        roleFloor[MemberRegistry.Role.Manufacturer] = manufacturer;
        roleFloor[MemberRegistry.Role.Distributor] = distributor;
        roleFloor[MemberRegistry.Role.Pharmacy] = pharmacy;
        roleFloor[MemberRegistry.Role.Prescriber] = prescriber;
        roleFloor[MemberRegistry.Role.Lab] = lab;
        bondPerMonthlyDose = perMonthlyDose;
        emit BondRatesSet(manufacturer, distributor, pharmacy, prescriber, lab, perMonthlyDose);
    }

    function setTreatmentFund(address fund) external onlyOwner {
        if (fund == address(0)) revert ZeroAddress();
        treatmentFund = fund;
        emit TreatmentFundSet(fund);
    }

    function renounceOwnership() public view override onlyOwner {
        revert CannotRenounce();
    }

    // --- companies ---

    function deposit(uint32 orgId, uint256 amount) external nonReentrant {
        if (registry.roleOf(orgId) == MemberRegistry.Role.None) revert NotBondedRole();
        uint256 before = token.balanceOf(address(this));
        token.safeTransferFrom(msg.sender, address(this), amount);
        uint256 received = token.balanceOf(address(this)) - before;
        if (received == 0) revert ZeroAmount();
        _accounts[orgId].total += received;
        emit Deposited(orgId, msg.sender, received);
    }

    /// @notice Start the withdrawal delay. The amount stops counting towards the
    /// bond at once but can still be lost to a ruling until it is paid out.
    function requestWithdrawal(uint32 orgId, uint256 amount) external onlyAdmin(orgId) {
        if (amount == 0) revert ZeroAmount();
        Account storage a = _accounts[orgId];
        a.withdrawing = 0; // a new request replaces the old one and restarts the delay
        _requireFree(orgId, amount);
        a.withdrawing = amount;
        a.withdrawableAt = uint64(block.timestamp) + withdrawalDelay;
        emit WithdrawalRequested(orgId, amount, a.withdrawableAt);
    }

    function cancelWithdrawal(uint32 orgId) external onlyAdmin(orgId) {
        _accounts[orgId].withdrawing = 0;
        emit WithdrawalCancelled(orgId);
    }

    function withdraw(uint32 orgId, address to) external nonReentrant onlyAdmin(orgId) {
        if (to == address(0)) revert ZeroAddress();
        Account storage a = _accounts[orgId];
        if (a.holds != 0) revert ClaimsOpen(a.holds);
        uint256 amount = a.withdrawing;
        if (amount == 0) revert ZeroAmount();
        if (block.timestamp < a.withdrawableAt) revert WithdrawalNotReady(a.withdrawableAt);
        // A slash may have eaten into the account since the request.
        uint256 unlocked = a.total > a.locked ? a.total - a.locked : 0;
        if (amount > unlocked) revert InsufficientBond(orgId, unlocked, amount);
        a.withdrawing = 0;
        a.total -= amount;
        token.safeTransfer(to, amount);
        emit Withdrawn(orgId, to, amount);
    }

    /// @notice Anyone can push the accrued penalties to the treatment fund.
    function payTreatmentFund() external nonReentrant {
        uint256 amount = treatmentBalance;
        if (amount == 0) revert ZeroAmount();
        treatmentBalance = 0;
        token.safeTransfer(treatmentFund, amount);
        emit TreatmentPaid(treatmentFund, amount);
    }

    // --- modules ---

    function lock(uint32 orgId, uint256 amount) external onlyModule {
        if (amount == 0) return;
        _requireFree(orgId, amount);
        _accounts[orgId].locked += amount;
        emit Locked(orgId, amount);
    }

    function unlock(uint32 orgId, uint256 amount) external onlyModule {
        if (amount == 0) return;
        _accounts[orgId].locked -= amount;
        emit Unlocked(orgId, amount);
    }

    function addHold(uint32 orgId) external onlyModule {
        ++_accounts[orgId].holds;
    }

    function removeHold(uint32 orgId) external onlyModule {
        --_accounts[orgId].holds;
    }

    /// @notice Take up to `amount` from a company. `rewardBps` of it goes to
    /// `rewardedOrg`'s bond (0 for none), up to `fee` of what is left to the lab that
    /// ruled (0 for none), and the rest to addiction treatment.
    /// @dev The total may fall below `locked`. The company then has no free bond
    /// and cannot take on new units until it tops up.
    function slash(uint32 orgId, uint256 amount, uint32 rewardedOrg, uint256 rewardBps, uint32 lab, uint256 fee)
        external
        onlyModule
        returns (uint256 taken)
    {
        Account storage a = _accounts[orgId];
        taken = Math.min(amount, a.total);
        a.total -= taken;
        if (a.withdrawing > a.total) a.withdrawing = a.total;
        uint256 reward = rewardedOrg == 0 ? 0 : taken * rewardBps / 10_000;
        if (reward > 0) _accounts[rewardedOrg].total += reward;
        uint256 paid = lab == 0 ? 0 : Math.min(fee, taken - reward);
        if (paid > 0) {
            _accounts[lab].total += paid;
            emit FeePaid(orgId, lab, paid);
        }
        treatmentBalance += taken - reward - paid;
        emit Slashed(orgId, taken, rewardedOrg, reward);
    }

    /// @notice Move a fee, locked earlier, from a company to the lab that did the work.
    function payLockedFee(uint32 orgId, uint32 lab, uint256 amount) external onlyModule {
        Account storage a = _accounts[orgId];
        a.locked -= amount;
        emit Unlocked(orgId, amount);
        uint256 paid = Math.min(amount, a.total); // a slash may have emptied the account
        a.total -= paid;
        if (a.withdrawing > a.total) a.withdrawing = a.total;
        _accounts[lab].total += paid;
        emit FeePaid(orgId, lab, paid);
    }

    // --- views ---

    function account(uint32 orgId) external view returns (Account memory) {
        return _accounts[orgId];
    }

    function freeBond(uint32 orgId) public view returns (uint256) {
        Account storage a = _accounts[orgId];
        uint256 used = a.locked + a.withdrawing;
        return a.total > used ? a.total - used : 0;
    }

    function minimumBond(uint32 orgId) public view returns (uint256) {
        MemberRegistry.Role role = registry.roleOf(orgId);
        return Math.max(roleFloor[role], bondPerMonthlyDose * registry.monthlyDosesOf(orgId));
    }

    function isBonded(uint32 orgId) public view returns (bool) {
        Account storage a = _accounts[orgId];
        return a.total - a.withdrawing >= minimumBond(orgId);
    }

    /// @notice Enough bond for a prescriber's orders to be filled. Half the minimum, so
    /// that one penalty does not cut its patients off.
    function canPrescribe(uint32 orgId) external view returns (bool) {
        Account storage a = _accounts[orgId];
        return (a.total - a.withdrawing) * 2 >= minimumBond(orgId);
    }

    function _requireFree(uint32 orgId, uint256 amount) private view {
        uint256 free = freeBond(orgId);
        if (free < amount) revert InsufficientBond(orgId, free, amount);
    }
}
