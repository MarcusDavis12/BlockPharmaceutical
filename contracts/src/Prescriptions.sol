// SPDX-License-Identifier: Apache-2.0
pragma solidity ^0.8.28;

import {ECDSA} from "@openzeppelin/contracts/utils/cryptography/ECDSA.sol";
import {EIP712} from "@openzeppelin/contracts/utils/cryptography/EIP712.sol";
import {BondVault} from "./BondVault.sol";
import {MemberRegistry} from "./MemberRegistry.sol";

/// @title Link between prescribers and pharmacies
/// @notice A prescriber signs an order off-chain (EIP-712) and gives it to the
/// pharmacy privately. The pharmacy presents it when dispensing. Patient details
/// stay off-chain: the order carries only a salted commitment to them.
contract Prescriptions is EIP712 {
    enum Kind { Prescription, HospitalOrder }

    struct Order {
        Kind kind;
        address prescriber;
        uint32 pharmacyId;
        bytes32 productId;
        uint32 doses;
        uint64 validFrom;
        uint64 expiresAt;
        bytes32 patientCommitment;
    }

    bytes32 private constant ORDER_TYPEHASH = keccak256(
        "Order(uint8 kind,address prescriber,uint32 pharmacyId,bytes32 productId,uint32 doses,uint64 validFrom,uint64 expiresAt,bytes32 patientCommitment)"
    );
    uint64 public constant MAX_VALIDITY = 180 days;

    MemberRegistry public immutable registry;
    BondVault public immutable vault;
    address private immutable _deployer;
    address public supplyChain;

    mapping(bytes32 => uint32) public dispensedOf;
    mapping(bytes32 => bool) public revoked;

    event SupplyChainSet(address supplyChain);
    event OrderFilled(bytes32 indexed orderId, uint32 indexed pharmacyId, uint32 doses, uint32 totalDispensed);
    event OrderRevoked(bytes32 indexed orderId, address indexed prescriber);

    error NotSupplyChain();
    error AlreadySet();
    error NotDeployer();
    error BadSignature();
    error NotAPrescriber(address signer);
    error PrescriberNotBonded(uint32 orgId);
    error WrongPharmacy(uint32 expected);
    error WrongProduct(bytes32 expected);
    error NotValidNow(uint64 validFrom, uint64 expiresAt);
    error ValidityTooLong();
    error NotAHospital();
    error IsRevoked();
    error ExceedsOrder(uint32 remaining);

    constructor(MemberRegistry registry_, BondVault vault_) EIP712("BlockPharmaceutical Orders", "1") {
        registry = registry_;
        vault = vault_;
        _deployer = msg.sender;
    }

    function setSupplyChain(address supplyChain_) external {
        if (msg.sender != _deployer) revert NotDeployer();
        if (supplyChain != address(0)) revert AlreadySet();
        supplyChain = supplyChain_;
        emit SupplyChainSet(supplyChain_);
    }

    function orderId(Order calldata o) public view returns (bytes32) {
        return _hashTypedDataV4(
            keccak256(
                abi.encode(
                    ORDER_TYPEHASH, o.kind, o.prescriber, o.pharmacyId, o.productId, o.doses, o.validFrom,
                    o.expiresAt, o.patientCommitment
                )
            )
        );
    }

    /// @notice Doses still available, or a revert that says what is wrong.
    function verify(Order calldata o, bytes calldata signature) public view returns (bytes32 id, uint32 remaining) {
        id = orderId(o);
        (address signer, ECDSA.RecoverError err,) = ECDSA.tryRecover(id, signature);
        if (err != ECDSA.RecoverError.NoError || signer != o.prescriber) revert BadSignature();
        MemberRegistry.Worker memory w = registry.getWorker(signer);
        if (!w.active || !registry.isActive(w.orgId) || registry.roleOf(w.orgId) != MemberRegistry.Role.Prescriber) {
            revert NotAPrescriber(signer);
        }
        if (!vault.canPrescribe(w.orgId)) revert PrescriberNotBonded(w.orgId);
        if (revoked[id]) revert IsRevoked();
        if (block.timestamp < o.validFrom || block.timestamp >= o.expiresAt) {
            revert NotValidNow(o.validFrom, o.expiresAt);
        }
        if (o.expiresAt - o.validFrom > MAX_VALIDITY) revert ValidityTooLong();
        if (o.kind == Kind.HospitalOrder && registry.facilityOf(o.pharmacyId) != MemberRegistry.Facility.Hospital) {
            revert NotAHospital();
        }
        remaining = o.doses - dispensedOf[id];
    }

    function consume(Order calldata o, bytes calldata signature, uint32 pharmacyId, bytes32 productId, uint32 doses)
        external
        returns (bytes32 id, uint32 prescriberOrg)
    {
        if (msg.sender != supplyChain) revert NotSupplyChain();
        uint32 remaining;
        (id, remaining) = verify(o, signature);
        if (o.pharmacyId != pharmacyId) revert WrongPharmacy(o.pharmacyId);
        if (o.productId != productId) revert WrongProduct(o.productId);
        if (doses > remaining) revert ExceedsOrder(remaining);
        uint32 total = dispensedOf[id] + doses;
        dispensedOf[id] = total;
        prescriberOrg = registry.getWorker(o.prescriber).orgId;
        emit OrderFilled(id, pharmacyId, doses, total);
    }

    function revoke(Order calldata o) external {
        if (msg.sender != o.prescriber) revert NotAPrescriber(msg.sender);
        bytes32 id = orderId(o);
        revoked[id] = true;
        emit OrderRevoked(id, msg.sender);
    }
}
