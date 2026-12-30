// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {Ownable, Ownable2Step} from "@openzeppelin/contracts/access/Ownable2Step.sol";

/// @title Companies and the workers who sign for them
/// @notice Holds IDs, roles and salted commitments only. Names, licences and
/// patient records must never be written here: chain data cannot be deleted.
contract MemberRegistry is Ownable2Step {
    enum Role { None, Manufacturer, Distributor, Pharmacy, Prescriber, Lab }
    enum Facility { None, Retail, Hospital, Hospice, CancerCenter }

    struct Org {
        Role role;
        Facility facility;
        bool suspended;
        address admin;
        address pendingAdmin;
        uint64 monthlyDoses; // approved volume; sets the join bond and a pharmacy's baseline
        bytes32 credentialCommitment; // salted hash of the off-chain licence record
        bytes32 acceptedTerms; // hash of the terms (incl. lab rulings) accepted on joining
    }

    struct Worker {
        uint32 orgId;
        bool active;
    }

    uint256 public constant MAX_LABS = 64;

    bytes32 public termsHash;
    uint32 public orgCount;
    uint32[] private _labs;
    mapping(uint32 => Org) private _orgs;
    mapping(address => Worker) private _workers;
    mapping(uint32 => mapping(address => bool)) public invited;

    event TermsUpdated(bytes32 termsHash);
    event OrgAdmitted(uint32 indexed orgId, Role role, Facility facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment);
    event OrgJoined(uint32 indexed orgId, bytes32 termsHash);
    event OrgSuspended(uint32 indexed orgId, bool suspended);
    event OrgVolumeSet(uint32 indexed orgId, uint64 monthlyDoses);
    event OrgCredentialSet(uint32 indexed orgId, bytes32 credentialCommitment);
    event OrgAdminProposed(uint32 indexed orgId, address admin);
    event OrgAdminChanged(uint32 indexed orgId, address admin);
    event WorkerInvited(uint32 indexed orgId, address indexed worker);
    event WorkerInviteCancelled(uint32 indexed orgId, address indexed worker);
    event WorkerJoined(uint32 indexed orgId, address indexed worker);
    event WorkerRemoved(uint32 indexed orgId, address indexed worker);

    error UnknownOrg(uint32 orgId);
    error NotOrgAdmin(uint32 orgId, address caller);
    error NotInvited(uint32 orgId, address caller);
    error WorkerElsewhere(address worker, uint32 orgId);
    error NotAWorker(address worker);
    error TermsMismatch(bytes32 expected);
    error AlreadyJoined(uint32 orgId);
    error InvalidOrg();
    error TooManyLabs();
    error CannotRenounce();

    modifier onlyAdmin(uint32 orgId) {
        if (_orgs[orgId].admin != msg.sender) revert NotOrgAdmin(orgId, msg.sender);
        _;
    }

    constructor(address governance, bytes32 terms) Ownable(governance) {
        if (terms == 0) revert InvalidOrg();
        termsHash = terms;
        emit TermsUpdated(terms);
    }

    // --- governance ---

    /// @notice Terms bind companies that join from now on. Existing members keep
    /// the version they accepted, which stays on record.
    function setTerms(bytes32 terms) external onlyOwner {
        if (terms == 0) revert InvalidOrg();
        termsHash = terms;
        emit TermsUpdated(terms);
    }

    function admitOrg(Role role, Facility facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment)
        external
        onlyOwner
        returns (uint32 orgId)
    {
        bool bonded = role == Role.Manufacturer || role == Role.Distributor || role == Role.Pharmacy;
        if (
            role == Role.None || admin == address(0) || credentialCommitment == 0
                || (role == Role.Pharmacy) != (facility != Facility.None) || bonded != (monthlyDoses > 0)
        ) revert InvalidOrg();
        orgId = ++orgCount;
        Org storage o = _orgs[orgId];
        o.role = role;
        o.facility = facility;
        o.admin = admin;
        o.monthlyDoses = monthlyDoses;
        o.credentialCommitment = credentialCommitment;
        if (role == Role.Lab) {
            if (_labs.length == MAX_LABS) revert TooManyLabs();
            _labs.push(orgId);
        }
        emit OrgAdmitted(orgId, role, facility, admin, monthlyDoses, credentialCommitment);
    }

    function setSuspended(uint32 orgId, bool suspended) external onlyOwner {
        _known(orgId).suspended = suspended;
        emit OrgSuspended(orgId, suspended);
    }

    function setMonthlyDoses(uint32 orgId, uint64 monthlyDoses) external onlyOwner {
        Org storage o = _known(orgId);
        if (o.monthlyDoses == 0 || monthlyDoses == 0) revert InvalidOrg();
        o.monthlyDoses = monthlyDoses;
        emit OrgVolumeSet(orgId, monthlyDoses);
    }

    function setCredential(uint32 orgId, bytes32 credentialCommitment) external onlyOwner {
        if (credentialCommitment == 0) revert InvalidOrg();
        _known(orgId).credentialCommitment = credentialCommitment;
        emit OrgCredentialSet(orgId, credentialCommitment);
    }

    /// @notice Recovery path for a company that lost its admin key.
    function resetAdmin(uint32 orgId, address admin) external onlyOwner {
        if (admin == address(0)) revert InvalidOrg();
        Org storage o = _known(orgId);
        o.admin = admin;
        o.pendingAdmin = address(0);
        emit OrgAdminChanged(orgId, admin);
    }

    /// @dev Losing governance would leave nobody able to admit or suspend.
    function renounceOwnership() public view override onlyOwner {
        revert CannotRenounce();
    }

    // --- companies ---

    /// @notice Accept the shared terms, including being bound by lab rulings.
    function joinNetwork(uint32 orgId, bytes32 terms) external onlyAdmin(orgId) {
        if (terms != termsHash) revert TermsMismatch(termsHash);
        Org storage o = _orgs[orgId];
        if (o.acceptedTerms != 0) revert AlreadyJoined(orgId);
        o.acceptedTerms = terms;
        emit OrgJoined(orgId, terms);
    }

    function proposeAdmin(uint32 orgId, address admin) external onlyAdmin(orgId) {
        _orgs[orgId].pendingAdmin = admin;
        emit OrgAdminProposed(orgId, admin);
    }

    function acceptAdmin(uint32 orgId) external {
        Org storage o = _known(orgId);
        if (o.pendingAdmin != msg.sender) revert NotOrgAdmin(orgId, msg.sender);
        o.admin = msg.sender;
        o.pendingAdmin = address(0);
        emit OrgAdminChanged(orgId, msg.sender);
    }

    function inviteWorker(uint32 orgId, address worker) external onlyAdmin(orgId) {
        invited[orgId][worker] = true;
        emit WorkerInvited(orgId, worker);
    }

    function cancelInvite(uint32 orgId, address worker) external onlyAdmin(orgId) {
        invited[orgId][worker] = false;
        emit WorkerInviteCancelled(orgId, worker);
    }

    /// @notice The worker's own key must accept, so nobody can claim another
    /// person's address. An ID belongs to one company for good, which keeps old
    /// signatures attributable.
    function acceptInvite(uint32 orgId) external {
        if (!invited[orgId][msg.sender]) revert NotInvited(orgId, msg.sender);
        Worker storage w = _workers[msg.sender];
        if (w.orgId != 0 && w.orgId != orgId) revert WorkerElsewhere(msg.sender, w.orgId);
        invited[orgId][msg.sender] = false;
        w.orgId = orgId;
        w.active = true;
        emit WorkerJoined(orgId, msg.sender);
    }

    function removeWorker(address worker) external {
        uint32 orgId = _workers[worker].orgId;
        if (orgId == 0) revert NotAWorker(worker);
        if (_orgs[orgId].admin != msg.sender) revert NotOrgAdmin(orgId, msg.sender);
        _workers[worker].active = false;
        invited[orgId][worker] = false;
        emit WorkerRemoved(orgId, worker);
    }

    // --- views ---

    function getOrg(uint32 orgId) external view returns (Org memory) {
        return _orgs[orgId];
    }

    function getWorker(address worker) external view returns (Worker memory) {
        return _workers[worker];
    }

    function roleOf(uint32 orgId) external view returns (Role) {
        return _orgs[orgId].role;
    }

    function facilityOf(uint32 orgId) external view returns (Facility) {
        return _orgs[orgId].facility;
    }

    function monthlyDosesOf(uint32 orgId) external view returns (uint64) {
        return _orgs[orgId].monthlyDoses;
    }

    function adminOf(uint32 orgId) external view returns (address) {
        return _orgs[orgId].admin;
    }

    /// @notice Joined and not suspended.
    function isActive(uint32 orgId) public view returns (bool) {
        Org storage o = _orgs[orgId];
        return o.acceptedTerms != 0 && !o.suspended;
    }

    /// @notice Company of an active worker. Reverts for anyone else.
    function orgOfWorker(address worker) external view returns (uint32) {
        Worker storage w = _workers[worker];
        if (!w.active) revert NotAWorker(worker);
        return w.orgId;
    }

    function labs() external view returns (uint32[] memory) {
        return _labs;
    }

    /// @notice An active lab other than `except`, each equally likely given `seed`.
    /// Returns `except` only if it is the sole active lab, and 0 if there is none.
    /// @dev Always scans every lab, so the gas used does not depend on the seed and
    /// a wallet's estimate stays valid in a later block.
    function pickLab(uint256 seed, uint32 except) external view returns (uint32) {
        uint256 n = _labs.length;
        uint32[] memory eligible = new uint32[](n);
        uint256 count;
        bool exceptActive;
        for (uint256 i = 0; i < n; ++i) {
            uint32 id = _labs[i];
            if (!isActive(id)) continue;
            if (id == except) exceptActive = true;
            else eligible[count++] = id;
        }
        if (count > 0) return eligible[seed % count];
        return exceptActive ? except : 0;
    }

    function _known(uint32 orgId) private view returns (Org storage o) {
        o = _orgs[orgId];
        if (o.role == Role.None) revert UnknownOrg(orgId);
    }
}
