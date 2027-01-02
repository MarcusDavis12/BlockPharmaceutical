// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// BondVaultAccount is an auto generated low-level Go binding around an user-defined struct.
type BondVaultAccount struct {
	Total          *big.Int
	Locked         *big.Int
	Withdrawing    *big.Int
	WithdrawableAt uint64
	Holds          uint32
}

// MemberRegistryOrg is an auto generated low-level Go binding around an user-defined struct.
type MemberRegistryOrg struct {
	Role                 uint8
	Facility             uint8
	Suspended            bool
	Admin                common.Address
	PendingAdmin         common.Address
	MonthlyDoses         uint64
	CredentialCommitment [32]byte
	AcceptedTerms        [32]byte
}

// MemberRegistryWorker is an auto generated low-level Go binding around an user-defined struct.
type MemberRegistryWorker struct {
	OrgId  uint32
	Active bool
}

// PrescriptionsOrder is an auto generated low-level Go binding around an user-defined struct.
type PrescriptionsOrder struct {
	Kind              uint8
	Prescriber        common.Address
	PharmacyId        uint32
	ProductId         [32]byte
	Doses             uint32
	ValidFrom         uint64
	ExpiresAt         uint64
	PatientCommitment [32]byte
}

// ReportsCase is an auto generated low-level Go binding around an user-defined struct.
type ReportsCase struct {
	Kind          uint8
	Status        uint8
	LabAttempts   uint8
	Reporter      uint32
	Accused       uint32
	Lab           uint32
	LastLab       uint32
	RetirementLab uint32
	AtFault       uint32
	Deadline      uint64
	DrawBlock     uint64
	UnitId        [32]byte
	EvidenceHash  [32]byte
	RulingHash    [32]byte
	Stake         *big.Int
	LabFee        *big.Int
	Penalty       *big.Int
}

// ReportsParams is an auto generated low-level Go binding around an user-defined struct.
type ReportsParams struct {
	Stake                 *big.Int
	MinPenalty            *big.Int
	UnitPenaltyMultiplier *big.Int
	VolumePenaltyBps      *big.Int
	RewardBps             *big.Int
	LabFee                *big.Int
	ResponseWindow        uint64
	RulingWindow          uint64
}

// SupplyChainHandler is an auto generated low-level Go binding around an user-defined struct.
type SupplyChainHandler struct {
	OrgId  uint32
	Locked *big.Int
}

// SupplyChainRetirement is an auto generated low-level Go binding around an user-defined struct.
type SupplyChainRetirement struct {
	Status    uint8
	OrgId     uint32
	Lab       uint32
	LastLab   uint32
	DrawBlock uint64
	Deadline  uint64
	Fee       *big.Int
	UnitIds   [][32]byte
}

// SupplyChainRetirementRules is an auto generated low-level Go binding around an user-defined struct.
type SupplyChainRetirementRules struct {
	Fee             *big.Int
	RulingWindow    uint64
	ChallengeWindow uint64
}

// SupplyChainUnit is an auto generated low-level Go binding around an user-defined struct.
type SupplyChainUnit struct {
	Status         uint8
	Disputed       bool
	Custodian      uint32
	Recipient      uint32
	Doses          uint32
	Dispensed      uint32
	ReceivedPeriod uint32
	RetirementId   uint32
	RetirementLab  uint32
	ProductId      [32]byte
	MaxSurcharge   *big.Int
}

// BondVaultMetaData contains all meta data concerning the BondVault contract.
var BondVaultMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"token_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"delay\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"holds\",\"type\":\"uint32\"}],\"name\":\"ClaimsOpen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"InsufficientBond\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ModulesAlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotBondedRole\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotModule\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"withdrawableAt\",\"type\":\"uint64\"}],\"name\":\"WithdrawalNotReady\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"manufacturer\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"distributor\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"pharmacy\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"prescriber\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lab\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"perMonthlyDose\",\"type\":\"uint256\"}],\"name\":\"BondRatesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Deposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"FeePaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Locked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"supplyChain\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"reports\",\"type\":\"address\"}],\"name\":\"ModulesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"rewardedOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reward\",\"type\":\"uint256\"}],\"name\":\"Slashed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"}],\"name\":\"TreatmentFundSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TreatmentPaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Unlocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"WithdrawalCancelled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"withdrawableAt\",\"type\":\"uint64\"}],\"name\":\"WithdrawalRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Withdrawn\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"account\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"total\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"locked\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"withdrawing\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableAt\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"holds\",\"type\":\"uint32\"}],\"internalType\":\"structBondVault.Account\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"addHold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bondPerMonthlyDose\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"canPrescribe\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"cancelWithdrawal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"freeBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"isBonded\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"lock\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"minimumBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"payLockedFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"payTreatmentFund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"removeHold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reports\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"requestWithdrawal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"\",\"type\":\"uint8\"}],\"name\":\"roleFloor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"manufacturer\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"distributor\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"pharmacy\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"prescriber\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lab\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"perMonthlyDose\",\"type\":\"uint256\"}],\"name\":\"setBondRates\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"supplyChain_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"reports_\",\"type\":\"address\"}],\"name\":\"setModules\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"}],\"name\":\"setTreatmentFund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"rewardedOrg\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"slash\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"taken\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"treatmentBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"treatmentFund\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unlock\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawalDelay\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60e060405234801561000f575f5ffd5b506040516122a33803806122a383398101604081905261002e916101b8565b846001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b61006581610139565b5060017f9b779b17422d0df92223018b32b4d1fa46e071723d6817e2486d003becc55f00556001600160a01b03831615806100a757506001600160a01b038216155b156100c55760405163d92e233d60e01b815260040160405180910390fd5b6001600160a01b0384811660a052838116608052600480546001600160a01b03191691841691821790556001600160401b03821660c0526040519081527f500107da8ca2fb64d3a7aa2fbb02825d20c91223cac87031ce676f55b35ffe1d9060200160405180910390a15050505050610234565b600180546001600160a01b031916905561015281610155565b50565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b0381168114610152575f5ffd5b5f5f5f5f5f60a086880312156101cc575f5ffd5b85516101d7816101a4565b60208701519095506101e8816101a4565b60408701519094506101f9816101a4565b606087015190935061020a816101a4565b60808701519092506001600160401b0381168114610226575f5ffd5b809150509295509295909350565b60805160a05160c051611ff16102b25f395f81816103c801526109bf01525f8181610259015281816108dd01528181610ac001528181610f620152818161105a015281816118bc015261198401525f81816104e90152818161083201528181610cc0015281816111110152818161119101526111da0152611ff15ff3fe608060405234801561000f575f5ffd5b50600436106101f2575f3560e01c8063a2012a5811610114578063d6b6224f116100a9578063e30c397811610079578063e30c3978146104ad578063ea55de8b146104be578063f2fde38b146104d1578063fc0c546a146104e4578063fd8d0ede1461050b575f5ffd5b8063d6b6224f14610461578063d74a5d0014610474578063d80e130514610487578063dab8baf11461049a575f5ffd5b8063b1794115116100e4578063b179411514610429578063be64791914610432578063ce0b86fc14610445578063d16a834514610458575f5ffd5b8063a2012a58146103b0578063a7ab6961146103c3578063aa5b548b14610403578063aaf1039814610416575f5ffd5b806382c3f9851161018a5780638da5cb5b1161015a5780638da5cb5b14610316578063995cb061146103265780639f3280f514610339578063a1ea34ef1461039d575f5ffd5b806382c3f985146102ae5780638316e5ae146102d157806384216814146102e457806388d84b6614610303575f5ffd5b806379ba5097116101c557806379ba50971461024c5780637b103999146102545780637e32b39314610293578063817937d81461029b575f5ffd5b8063049fcf7b146101f657806320d907f81461021c5780634a7ace9514610231578063715018a614610244575b5f5ffd5b610209610204366004611cac565b61051e565b6040519081526020015b60405180910390f35b61022f61022a366004611cc5565b61056e565b005b61022f61023f366004611cff565b6106d0565b61022f610787565b61022f6107a8565b61027b7f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610213565b61022f6107f1565b61022f6102a9366004611cff565b6108b6565b6102c16102bc366004611cac565b610a4f565b6040519015158152602001610213565b61022f6102df366004611d3b565b610a91565b6102096102f2366004611d7c565b60026020525f908152604090205481565b60065461027b906001600160a01b031681565b5f546001600160a01b031661027b565b60045461027b906001600160a01b031681565b61034c610347366004611cac565b610d4b565b60405161021391905f60a08201905082518252602083015160208301526040830151604083015267ffffffffffffffff606084015116606083015263ffffffff608084015116608083015292915050565b61022f6103ab366004611cac565b610dee565b61022f6103be366004611cff565b610e83565b6103ea7f000000000000000000000000000000000000000000000000000000000000000081565b60405167ffffffffffffffff9091168152602001610213565b61022f610411366004611cac565b610f3b565b61022f610424366004611cff565b611036565b61020960035481565b61022f610440366004611d97565b6112ed565b61022f610453366004611db2565b611370565b61020960055481565b6102c161046f366004611cac565b611497565b61022f610482366004611df1565b6114c5565b610209610495366004611e0d565b6115a0565b61022f6104a8366004611cac565b6117b1565b6001546001600160a01b031661027b565b60075461027b906001600160a01b031681565b61022f6104df366004611d97565b611825565b61027b7f000000000000000000000000000000000000000000000000000000000000000081565b610209610519366004611cac565b611895565b63ffffffff81165f90815260086020526040812060028101546001820154839161054791611e7e565b905080825f015411610559575f610566565b8154610566908290611e91565b949350505050565b6006546001600160a01b0316331480159061059457506007546001600160a01b03163314155b156105b257604051634dd0641d60e11b815260040160405180910390fd5b63ffffffff83165f908152600860205260408120600181018054919284926105db908490611e91565b909155505060405182815263ffffffff8516907f412956963b9530b1bac5b19286f725506ac3434aa6fb010b1715dfa237fd19aa9060200160405180910390a25f61062983835f0154611a1a565b905080825f015f82825461063d9190611e91565b909155505081546002830154111561065757815460028301555b63ffffffff84165f908152600860205260408120805483929061067b908490611e7e565b925050819055508363ffffffff168563ffffffff167f2f91cf4e18319f1c40cf5c14b13343d1e5f6f84e275149e29bf7a2b34ed7ced3836040516106c191815260200190565b60405180910390a35050505050565b6006546001600160a01b031633148015906106f657506007546001600160a01b03163314155b1561071457604051634dd0641d60e11b815260040160405180910390fd5b80156107835763ffffffff82165f9081526008602052604081206001018054839290610741908490611e91565b909155505060405181815263ffffffff8316907f412956963b9530b1bac5b19286f725506ac3434aa6fb010b1715dfa237fd19aa906020015b60405180910390a25b5050565b61078f611a2e565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b031681146107e55760405163118cdaa760e01b81526001600160a01b03821660048201526024015b60405180910390fd5b6107ee81611a5a565b50565b6107f9611a73565b6005545f81900361081d57604051631f2a200560e01b815260040160405180910390fd5b5f60055560045461085b906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000008116911683611a8e565b6004546040518281526001600160a01b03909116907f9cac0bdfd145d834b50ae313c9570252e7e068e88990ef9fa3b909d6ad8494369060200160405180910390a2506108b460015f516020611fc55f395f51905f5255565b565b604051630dc26ad160e01b815263ffffffff83166004820152829033906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015610922573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906109469190611ea4565b6001600160a01b03161461096d576040516302655e8760e21b815260040160405180910390fd5b815f0361098d57604051631f2a200560e01b815260040160405180910390fd5b63ffffffff83165f90815260086020526040812060028101919091556109b38484611ac8565b600281018390556109e47f000000000000000000000000000000000000000000000000000000000000000042611ebf565b60038201805467ffffffffffffffff191667ffffffffffffffff92909216918217905560408051858152602081019290925263ffffffff8616917f35af8d269090ff26ad9ecdc5821b18c838db5f7f1118c8635caa4f2783f18fad910160405180910390a250505050565b63ffffffff81165f908152600860205260408120610a6c83611895565b60028201548254610a7d9190611e91565b610a88906002611edf565b10159392505050565b610a99611a73565b604051630dc26ad160e01b815263ffffffff83166004820152829033906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015610b05573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610b299190611ea4565b6001600160a01b031614610b50576040516302655e8760e21b815260040160405180910390fd5b6001600160a01b038216610b775760405163d92e233d60e01b815260040160405180910390fd5b63ffffffff8084165f90815260086020526040902060038101549091600160401b9091041615610bce57600381015460405163536777e360e01b8152600160401b90910463ffffffff1660048201526024016107dc565b60028101545f819003610bf457604051631f2a200560e01b815260040160405180910390fd5b600382015467ffffffffffffffff16421015610c355760038201546040516316870e8960e31b815267ffffffffffffffff90911660048201526024016107dc565b5f8260010154835f015411610c4a575f610c5b565b60018301548354610c5b9190611e91565b905080821115610c9457604051633a2a31cf60e01b815263ffffffff8716600482015260248101829052604481018390526064016107dc565b5f60028401819055835483918591610cad908490611e91565b90915550610ce790506001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000168684611a8e565b846001600160a01b03168663ffffffff167f646b493a0f5ee1f45d5144be6a81c91ac2a1f98ecbff3e5489c8d9a4fe96e8d884604051610d2991815260200190565b60405180910390a35050505061078360015f516020611fc55f395f51905f5255565b610d886040518060a001604052805f81526020015f81526020015f81526020015f67ffffffffffffffff1681526020015f63ffffffff1681525090565b5063ffffffff9081165f90815260086020908152604091829020825160a0810184528154815260018201549281019290925260028101549282019290925260039091015467ffffffffffffffff81166060830152600160401b9004909116608082015290565b6006546001600160a01b03163314801590610e1457506007546001600160a01b03163314155b15610e3257604051634dd0641d60e11b815260040160405180910390fd5b63ffffffff8082165f90815260086020819052604090912060030180549092610e6291600160401b900416611ef6565b91906101000a81548163ffffffff021916908363ffffffff16021790555050565b6006546001600160a01b03163314801590610ea957506007546001600160a01b03163314155b15610ec757604051634dd0641d60e11b815260040160405180910390fd5b801561078357610ed78282611ac8565b63ffffffff82165f9081526008602052604081206001018054839290610efe908490611e7e565b909155505060405181815263ffffffff8316907fff59af4ceeef644b6ec8a887d66bcb7b014ad75e47784e8c4d226b008f91cc259060200161077a565b604051630dc26ad160e01b815263ffffffff82166004820152819033906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015610fa7573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610fcb9190611ea4565b6001600160a01b031614610ff2576040516302655e8760e21b815260040160405180910390fd5b63ffffffff82165f81815260086020526040808220600201829055517f2377c5309ef8d90f07870c2e054cedb29d40713b548d97ccee32eb986d9fcc239190a25050565b61103e611a73565b5f60405163c160b51560e01b815263ffffffff841660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa1580156110a7573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906110cb9190611f28565b60058111156110dc576110dc611f14565b036110fa57604051630d17f24560e41b815260040160405180910390fd5b6040516370a0823160e01b81523060048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906370a0823190602401602060405180830381865afa15801561115e573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906111829190611f43565b90506111b96001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016333085611b0b565b6040516370a0823160e01b81523060048201525f9082906001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016906370a0823190602401602060405180830381865afa15801561121f573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906112439190611f43565b61124d9190611e91565b9050805f0361126f57604051631f2a200560e01b815260040160405180910390fd5b63ffffffff84165f9081526008602052604081208054839290611293908490611e7e565b9091555050604051818152339063ffffffff8616907f859c040312f1aeba09bffbd6bdfe88d54785ff87ef02aef28548b5e68c32f9599060200160405180910390a3505061078360015f516020611fc55f395f51905f5255565b6112f5611a2e565b6001600160a01b03811661131c5760405163d92e233d60e01b815260040160405180910390fd5b600480546001600160a01b0319166001600160a01b0383169081179091556040519081527f500107da8ca2fb64d3a7aa2fbb02825d20c91223cac87031ce676f55b35ffe1d9060200160405180910390a150565b611378611a2e565b600260209081527fe90b7bceb6e7df5418fb78d8ee546e97c83a08bbccc01a0644d599ccd2a7c2e08790557f679795a0195a1b76cdebb7c51d74e058aee92919b8c3389af86ef24535e8a28c8690557f88601476d11616a71c5be67555bd1dff4b1cbf21533d2669b768b61518cfe1c38590557fee60d0579bcffd98e668647d59fec1ff86a7fb340ce572e844f234ae73a6918f84905560055f527fb98b78633099fa36ed8b8680c4f8092689e1e04080eb9cbb077ca38a14d7e384839055600382905560408051888152918201879052818101869052606082018590526080820184905260a08201839052517f51904e15abb83def432432c0f094b523e06dba6ec3b6fa119453135c05bf3cc49181900360c00190a1505050505050565b63ffffffff81165f9081526008602052604081206114b483611895565b60028201548254610a889190611e91565b6114cd611a2e565b6006546001600160a01b0316156114f757604051633f8bff8760e01b815260040160405180910390fd5b6001600160a01b038216158061151457506001600160a01b038116155b156115325760405163d92e233d60e01b815260040160405180910390fd5b600680546001600160a01b038481166001600160a01b03199283168117909355600780549185169190921681179091556040805192835260208301919091527fe7836f4c1585572e73ac1ebd237c17348e5b453da767958b34b22bd170f6e52f910160405180910390a15050565b6006545f906001600160a01b031633148015906115c857506007546001600160a01b03163314155b156115e657604051634dd0641d60e11b815260040160405180910390fd5b63ffffffff87165f9081526008602052604090208054611607908890611a1a565b915081815f015f82825461161b9190611e91565b909155505080546002820154111561163557805460028201555b5f63ffffffff87161561165e5761271061164f8785611edf565b6116599190611f5a565b611660565b5f5b905080156116925763ffffffff87165f908152600860205260408120805483929061168c908490611e7e565b90915550505b5f63ffffffff8616156116b7576116b2856116ad8487611e91565b611a1a565b6116b9565b5f5b905080156117345763ffffffff86165f90815260086020526040812080548392906116e5908490611e7e565b925050819055508563ffffffff168a63ffffffff167f2f91cf4e18319f1c40cf5c14b13343d1e5f6f84e275149e29bf7a2b34ed7ced38360405161172b91815260200190565b60405180910390a35b8061173f8386611e91565b6117499190611e91565b60055f8282546117599190611e7e565b9091555050604080518581526020810184905263ffffffff808b1692908d16917f669f8a4bc5868c0d604c5466d389e9ea35a9f2c6f6ba0bc6ededa5e89aaf98e6910160405180910390a35050509695505050505050565b6006546001600160a01b031633148015906117d757506007546001600160a01b03163314155b156117f557604051634dd0641d60e11b815260040160405180910390fd5b63ffffffff8082165f90815260086020819052604090912060030180549092610e6291600160401b900416611f79565b61182d611a2e565b600180546001600160a01b0383166001600160a01b0319909116811790915561185d5f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b60405163c160b51560e01b815263ffffffff821660048201525f9081906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063c160b51590602401602060405180830381865afa158015611901573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906119259190611f28565b9050611a1360025f83600581111561193f5761193f611f14565b600581111561195057611950611f14565b8152602081019190915260409081015f205490516304a2e02760e11b815263ffffffff861660048201526001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630945c04e90602401602060405180830381865afa1580156119c9573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906119ed9190611f9d565b67ffffffffffffffff16600354611a049190611edf565b5f828218828411028218611a25565b9392505050565b5f8282188284100282185b90505b92915050565b5f546001600160a01b031633146108b45760405163118cdaa760e01b81523360048201526024016107dc565b600180546001600160a01b03191690556107ee81611b47565b611a7b611b96565b60025f516020611fc55f395f51905f5255565b611a9b8383836001611bc5565b611ac357604051635274afe760e01b81526001600160a01b03841660048201526024016107dc565b505050565b5f611ad28361051e565b905081811015611ac357604051633a2a31cf60e01b815263ffffffff8416600482015260248101829052604481018390526064016107dc565b611b19848484846001611c27565b611b4157604051635274afe760e01b81526001600160a01b03851660048201526024016107dc565b50505050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f516020611fc55f395f51905f52546002036108b457604051633ee5aeb560e01b815260040160405180910390fd5b60405163a9059cbb60e01b5f8181526001600160a01b038616600452602485905291602083604481808b5af1925060015f51148316611c1b578383151615611c0f573d5f823e3d81fd5b5f873b113d1516831692505b60405250949350505050565b6040516323b872dd60e01b5f8181526001600160a01b038781166004528616602452604485905291602083606481808c5af1925060015f51148316611c83578383151615611c77573d5f823e3d81fd5b5f883b113d1516831692505b604052505f60605295945050505050565b803563ffffffff81168114611ca7575f5ffd5b919050565b5f60208284031215611cbc575f5ffd5b611a2582611c94565b5f5f5f60608486031215611cd7575f5ffd5b611ce084611c94565b9250611cee60208501611c94565b929592945050506040919091013590565b5f5f60408385031215611d10575f5ffd5b611d1983611c94565b946020939093013593505050565b6001600160a01b03811681146107ee575f5ffd5b5f5f60408385031215611d4c575f5ffd5b611d5583611c94565b91506020830135611d6581611d27565b809150509250929050565b600681106107ee575f5ffd5b5f60208284031215611d8c575f5ffd5b8135611a1381611d70565b5f60208284031215611da7575f5ffd5b8135611a1381611d27565b5f5f5f5f5f5f60c08789031215611dc7575f5ffd5b505084359660208601359650604086013595606081013595506080810135945060a0013592509050565b5f5f60408385031215611e02575f5ffd5b8235611d5581611d27565b5f5f5f5f5f5f60c08789031215611e22575f5ffd5b611e2b87611c94565b955060208701359450611e4060408801611c94565b935060608701359250611e5560808801611c94565b9598949750929591949360a090920135925050565b634e487b7160e01b5f52601160045260245ffd5b80820180821115611a2857611a28611e6a565b81810381811115611a2857611a28611e6a565b5f60208284031215611eb4575f5ffd5b8151611a1381611d27565b67ffffffffffffffff8181168382160190811115611a2857611a28611e6a565b8082028115828204841417611a2857611a28611e6a565b5f63ffffffff821680611f0b57611f0b611e6a565b5f190192915050565b634e487b7160e01b5f52602160045260245ffd5b5f60208284031215611f38575f5ffd5b8151611a1381611d70565b5f60208284031215611f53575f5ffd5b5051919050565b5f82611f7457634e487b7160e01b5f52601260045260245ffd5b500490565b5f63ffffffff821663ffffffff8103611f9457611f94611e6a565b60010192915050565b5f60208284031215611fad575f5ffd5b815167ffffffffffffffff81168114611a13575f5ffdfe9b779b17422d0df92223018b32b4d1fa46e071723d6817e2486d003becc55f00a164736f6c6343000827000a",
}

// BondVaultABI is the input ABI used to generate the binding from.
// Deprecated: Use BondVaultMetaData.ABI instead.
var BondVaultABI = BondVaultMetaData.ABI

// BondVaultBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use BondVaultMetaData.Bin instead.
var BondVaultBin = BondVaultMetaData.Bin

// DeployBondVault deploys a new Ethereum contract, binding an instance of BondVault to it.
func DeployBondVault(auth *bind.TransactOpts, backend bind.ContractBackend, governance common.Address, registry_ common.Address, token_ common.Address, fund common.Address, delay uint64) (common.Address, *types.Transaction, *BondVault, error) {
	parsed, err := BondVaultMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(BondVaultBin), backend, governance, registry_, token_, fund, delay)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &BondVault{BondVaultCaller: BondVaultCaller{contract: contract}, BondVaultTransactor: BondVaultTransactor{contract: contract}, BondVaultFilterer: BondVaultFilterer{contract: contract}}, nil
}

// BondVault is an auto generated Go binding around an Ethereum contract.
type BondVault struct {
	BondVaultCaller     // Read-only binding to the contract
	BondVaultTransactor // Write-only binding to the contract
	BondVaultFilterer   // Log filterer for contract events
}

// BondVaultCaller is an auto generated read-only Go binding around an Ethereum contract.
type BondVaultCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BondVaultTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BondVaultTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BondVaultFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BondVaultFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BondVaultSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BondVaultSession struct {
	Contract     *BondVault        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BondVaultCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BondVaultCallerSession struct {
	Contract *BondVaultCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// BondVaultTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BondVaultTransactorSession struct {
	Contract     *BondVaultTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// BondVaultRaw is an auto generated low-level Go binding around an Ethereum contract.
type BondVaultRaw struct {
	Contract *BondVault // Generic contract binding to access the raw methods on
}

// BondVaultCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BondVaultCallerRaw struct {
	Contract *BondVaultCaller // Generic read-only contract binding to access the raw methods on
}

// BondVaultTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BondVaultTransactorRaw struct {
	Contract *BondVaultTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBondVault creates a new instance of BondVault, bound to a specific deployed contract.
func NewBondVault(address common.Address, backend bind.ContractBackend) (*BondVault, error) {
	contract, err := bindBondVault(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BondVault{BondVaultCaller: BondVaultCaller{contract: contract}, BondVaultTransactor: BondVaultTransactor{contract: contract}, BondVaultFilterer: BondVaultFilterer{contract: contract}}, nil
}

// NewBondVaultCaller creates a new read-only instance of BondVault, bound to a specific deployed contract.
func NewBondVaultCaller(address common.Address, caller bind.ContractCaller) (*BondVaultCaller, error) {
	contract, err := bindBondVault(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BondVaultCaller{contract: contract}, nil
}

// NewBondVaultTransactor creates a new write-only instance of BondVault, bound to a specific deployed contract.
func NewBondVaultTransactor(address common.Address, transactor bind.ContractTransactor) (*BondVaultTransactor, error) {
	contract, err := bindBondVault(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BondVaultTransactor{contract: contract}, nil
}

// NewBondVaultFilterer creates a new log filterer instance of BondVault, bound to a specific deployed contract.
func NewBondVaultFilterer(address common.Address, filterer bind.ContractFilterer) (*BondVaultFilterer, error) {
	contract, err := bindBondVault(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BondVaultFilterer{contract: contract}, nil
}

// bindBondVault binds a generic wrapper to an already deployed contract.
func bindBondVault(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BondVaultMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BondVault *BondVaultRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BondVault.Contract.BondVaultCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BondVault *BondVaultRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BondVault.Contract.BondVaultTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BondVault *BondVaultRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BondVault.Contract.BondVaultTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BondVault *BondVaultCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BondVault.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BondVault *BondVaultTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BondVault.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BondVault *BondVaultTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BondVault.Contract.contract.Transact(opts, method, params...)
}

// Account is a free data retrieval call binding the contract method 0x9f3280f5.
//
// Solidity: function account(uint32 orgId) view returns((uint256,uint256,uint256,uint64,uint32))
func (_BondVault *BondVaultCaller) Account(opts *bind.CallOpts, orgId uint32) (BondVaultAccount, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "account", orgId)

	if err != nil {
		return *new(BondVaultAccount), err
	}

	out0 := *abi.ConvertType(out[0], new(BondVaultAccount)).(*BondVaultAccount)

	return out0, err

}

// Account is a free data retrieval call binding the contract method 0x9f3280f5.
//
// Solidity: function account(uint32 orgId) view returns((uint256,uint256,uint256,uint64,uint32))
func (_BondVault *BondVaultSession) Account(orgId uint32) (BondVaultAccount, error) {
	return _BondVault.Contract.Account(&_BondVault.CallOpts, orgId)
}

// Account is a free data retrieval call binding the contract method 0x9f3280f5.
//
// Solidity: function account(uint32 orgId) view returns((uint256,uint256,uint256,uint64,uint32))
func (_BondVault *BondVaultCallerSession) Account(orgId uint32) (BondVaultAccount, error) {
	return _BondVault.Contract.Account(&_BondVault.CallOpts, orgId)
}

// BondPerMonthlyDose is a free data retrieval call binding the contract method 0xb1794115.
//
// Solidity: function bondPerMonthlyDose() view returns(uint256)
func (_BondVault *BondVaultCaller) BondPerMonthlyDose(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "bondPerMonthlyDose")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BondPerMonthlyDose is a free data retrieval call binding the contract method 0xb1794115.
//
// Solidity: function bondPerMonthlyDose() view returns(uint256)
func (_BondVault *BondVaultSession) BondPerMonthlyDose() (*big.Int, error) {
	return _BondVault.Contract.BondPerMonthlyDose(&_BondVault.CallOpts)
}

// BondPerMonthlyDose is a free data retrieval call binding the contract method 0xb1794115.
//
// Solidity: function bondPerMonthlyDose() view returns(uint256)
func (_BondVault *BondVaultCallerSession) BondPerMonthlyDose() (*big.Int, error) {
	return _BondVault.Contract.BondPerMonthlyDose(&_BondVault.CallOpts)
}

// CanPrescribe is a free data retrieval call binding the contract method 0x82c3f985.
//
// Solidity: function canPrescribe(uint32 orgId) view returns(bool)
func (_BondVault *BondVaultCaller) CanPrescribe(opts *bind.CallOpts, orgId uint32) (bool, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "canPrescribe", orgId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanPrescribe is a free data retrieval call binding the contract method 0x82c3f985.
//
// Solidity: function canPrescribe(uint32 orgId) view returns(bool)
func (_BondVault *BondVaultSession) CanPrescribe(orgId uint32) (bool, error) {
	return _BondVault.Contract.CanPrescribe(&_BondVault.CallOpts, orgId)
}

// CanPrescribe is a free data retrieval call binding the contract method 0x82c3f985.
//
// Solidity: function canPrescribe(uint32 orgId) view returns(bool)
func (_BondVault *BondVaultCallerSession) CanPrescribe(orgId uint32) (bool, error) {
	return _BondVault.Contract.CanPrescribe(&_BondVault.CallOpts, orgId)
}

// FreeBond is a free data retrieval call binding the contract method 0x049fcf7b.
//
// Solidity: function freeBond(uint32 orgId) view returns(uint256)
func (_BondVault *BondVaultCaller) FreeBond(opts *bind.CallOpts, orgId uint32) (*big.Int, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "freeBond", orgId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FreeBond is a free data retrieval call binding the contract method 0x049fcf7b.
//
// Solidity: function freeBond(uint32 orgId) view returns(uint256)
func (_BondVault *BondVaultSession) FreeBond(orgId uint32) (*big.Int, error) {
	return _BondVault.Contract.FreeBond(&_BondVault.CallOpts, orgId)
}

// FreeBond is a free data retrieval call binding the contract method 0x049fcf7b.
//
// Solidity: function freeBond(uint32 orgId) view returns(uint256)
func (_BondVault *BondVaultCallerSession) FreeBond(orgId uint32) (*big.Int, error) {
	return _BondVault.Contract.FreeBond(&_BondVault.CallOpts, orgId)
}

// IsBonded is a free data retrieval call binding the contract method 0xd6b6224f.
//
// Solidity: function isBonded(uint32 orgId) view returns(bool)
func (_BondVault *BondVaultCaller) IsBonded(opts *bind.CallOpts, orgId uint32) (bool, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "isBonded", orgId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsBonded is a free data retrieval call binding the contract method 0xd6b6224f.
//
// Solidity: function isBonded(uint32 orgId) view returns(bool)
func (_BondVault *BondVaultSession) IsBonded(orgId uint32) (bool, error) {
	return _BondVault.Contract.IsBonded(&_BondVault.CallOpts, orgId)
}

// IsBonded is a free data retrieval call binding the contract method 0xd6b6224f.
//
// Solidity: function isBonded(uint32 orgId) view returns(bool)
func (_BondVault *BondVaultCallerSession) IsBonded(orgId uint32) (bool, error) {
	return _BondVault.Contract.IsBonded(&_BondVault.CallOpts, orgId)
}

// MinimumBond is a free data retrieval call binding the contract method 0xfd8d0ede.
//
// Solidity: function minimumBond(uint32 orgId) view returns(uint256)
func (_BondVault *BondVaultCaller) MinimumBond(opts *bind.CallOpts, orgId uint32) (*big.Int, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "minimumBond", orgId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinimumBond is a free data retrieval call binding the contract method 0xfd8d0ede.
//
// Solidity: function minimumBond(uint32 orgId) view returns(uint256)
func (_BondVault *BondVaultSession) MinimumBond(orgId uint32) (*big.Int, error) {
	return _BondVault.Contract.MinimumBond(&_BondVault.CallOpts, orgId)
}

// MinimumBond is a free data retrieval call binding the contract method 0xfd8d0ede.
//
// Solidity: function minimumBond(uint32 orgId) view returns(uint256)
func (_BondVault *BondVaultCallerSession) MinimumBond(orgId uint32) (*big.Int, error) {
	return _BondVault.Contract.MinimumBond(&_BondVault.CallOpts, orgId)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BondVault *BondVaultCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BondVault *BondVaultSession) Owner() (common.Address, error) {
	return _BondVault.Contract.Owner(&_BondVault.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_BondVault *BondVaultCallerSession) Owner() (common.Address, error) {
	return _BondVault.Contract.Owner(&_BondVault.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_BondVault *BondVaultCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_BondVault *BondVaultSession) PendingOwner() (common.Address, error) {
	return _BondVault.Contract.PendingOwner(&_BondVault.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_BondVault *BondVaultCallerSession) PendingOwner() (common.Address, error) {
	return _BondVault.Contract.PendingOwner(&_BondVault.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_BondVault *BondVaultCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_BondVault *BondVaultSession) Registry() (common.Address, error) {
	return _BondVault.Contract.Registry(&_BondVault.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_BondVault *BondVaultCallerSession) Registry() (common.Address, error) {
	return _BondVault.Contract.Registry(&_BondVault.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_BondVault *BondVaultCaller) RenounceOwnership(opts *bind.CallOpts) error {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "renounceOwnership")

	if err != nil {
		return err
	}

	return err

}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_BondVault *BondVaultSession) RenounceOwnership() error {
	return _BondVault.Contract.RenounceOwnership(&_BondVault.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_BondVault *BondVaultCallerSession) RenounceOwnership() error {
	return _BondVault.Contract.RenounceOwnership(&_BondVault.CallOpts)
}

// Reports is a free data retrieval call binding the contract method 0xea55de8b.
//
// Solidity: function reports() view returns(address)
func (_BondVault *BondVaultCaller) Reports(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "reports")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Reports is a free data retrieval call binding the contract method 0xea55de8b.
//
// Solidity: function reports() view returns(address)
func (_BondVault *BondVaultSession) Reports() (common.Address, error) {
	return _BondVault.Contract.Reports(&_BondVault.CallOpts)
}

// Reports is a free data retrieval call binding the contract method 0xea55de8b.
//
// Solidity: function reports() view returns(address)
func (_BondVault *BondVaultCallerSession) Reports() (common.Address, error) {
	return _BondVault.Contract.Reports(&_BondVault.CallOpts)
}

// RoleFloor is a free data retrieval call binding the contract method 0x84216814.
//
// Solidity: function roleFloor(uint8 ) view returns(uint256)
func (_BondVault *BondVaultCaller) RoleFloor(opts *bind.CallOpts, arg0 uint8) (*big.Int, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "roleFloor", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RoleFloor is a free data retrieval call binding the contract method 0x84216814.
//
// Solidity: function roleFloor(uint8 ) view returns(uint256)
func (_BondVault *BondVaultSession) RoleFloor(arg0 uint8) (*big.Int, error) {
	return _BondVault.Contract.RoleFloor(&_BondVault.CallOpts, arg0)
}

// RoleFloor is a free data retrieval call binding the contract method 0x84216814.
//
// Solidity: function roleFloor(uint8 ) view returns(uint256)
func (_BondVault *BondVaultCallerSession) RoleFloor(arg0 uint8) (*big.Int, error) {
	return _BondVault.Contract.RoleFloor(&_BondVault.CallOpts, arg0)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_BondVault *BondVaultCaller) SupplyChain(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "supplyChain")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_BondVault *BondVaultSession) SupplyChain() (common.Address, error) {
	return _BondVault.Contract.SupplyChain(&_BondVault.CallOpts)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_BondVault *BondVaultCallerSession) SupplyChain() (common.Address, error) {
	return _BondVault.Contract.SupplyChain(&_BondVault.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_BondVault *BondVaultCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_BondVault *BondVaultSession) Token() (common.Address, error) {
	return _BondVault.Contract.Token(&_BondVault.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_BondVault *BondVaultCallerSession) Token() (common.Address, error) {
	return _BondVault.Contract.Token(&_BondVault.CallOpts)
}

// TreatmentBalance is a free data retrieval call binding the contract method 0xd16a8345.
//
// Solidity: function treatmentBalance() view returns(uint256)
func (_BondVault *BondVaultCaller) TreatmentBalance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "treatmentBalance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TreatmentBalance is a free data retrieval call binding the contract method 0xd16a8345.
//
// Solidity: function treatmentBalance() view returns(uint256)
func (_BondVault *BondVaultSession) TreatmentBalance() (*big.Int, error) {
	return _BondVault.Contract.TreatmentBalance(&_BondVault.CallOpts)
}

// TreatmentBalance is a free data retrieval call binding the contract method 0xd16a8345.
//
// Solidity: function treatmentBalance() view returns(uint256)
func (_BondVault *BondVaultCallerSession) TreatmentBalance() (*big.Int, error) {
	return _BondVault.Contract.TreatmentBalance(&_BondVault.CallOpts)
}

// TreatmentFund is a free data retrieval call binding the contract method 0x995cb061.
//
// Solidity: function treatmentFund() view returns(address)
func (_BondVault *BondVaultCaller) TreatmentFund(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "treatmentFund")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TreatmentFund is a free data retrieval call binding the contract method 0x995cb061.
//
// Solidity: function treatmentFund() view returns(address)
func (_BondVault *BondVaultSession) TreatmentFund() (common.Address, error) {
	return _BondVault.Contract.TreatmentFund(&_BondVault.CallOpts)
}

// TreatmentFund is a free data retrieval call binding the contract method 0x995cb061.
//
// Solidity: function treatmentFund() view returns(address)
func (_BondVault *BondVaultCallerSession) TreatmentFund() (common.Address, error) {
	return _BondVault.Contract.TreatmentFund(&_BondVault.CallOpts)
}

// WithdrawalDelay is a free data retrieval call binding the contract method 0xa7ab6961.
//
// Solidity: function withdrawalDelay() view returns(uint64)
func (_BondVault *BondVaultCaller) WithdrawalDelay(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _BondVault.contract.Call(opts, &out, "withdrawalDelay")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// WithdrawalDelay is a free data retrieval call binding the contract method 0xa7ab6961.
//
// Solidity: function withdrawalDelay() view returns(uint64)
func (_BondVault *BondVaultSession) WithdrawalDelay() (uint64, error) {
	return _BondVault.Contract.WithdrawalDelay(&_BondVault.CallOpts)
}

// WithdrawalDelay is a free data retrieval call binding the contract method 0xa7ab6961.
//
// Solidity: function withdrawalDelay() view returns(uint64)
func (_BondVault *BondVaultCallerSession) WithdrawalDelay() (uint64, error) {
	return _BondVault.Contract.WithdrawalDelay(&_BondVault.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_BondVault *BondVaultTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_BondVault *BondVaultSession) AcceptOwnership() (*types.Transaction, error) {
	return _BondVault.Contract.AcceptOwnership(&_BondVault.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_BondVault *BondVaultTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _BondVault.Contract.AcceptOwnership(&_BondVault.TransactOpts)
}

// AddHold is a paid mutator transaction binding the contract method 0xdab8baf1.
//
// Solidity: function addHold(uint32 orgId) returns()
func (_BondVault *BondVaultTransactor) AddHold(opts *bind.TransactOpts, orgId uint32) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "addHold", orgId)
}

// AddHold is a paid mutator transaction binding the contract method 0xdab8baf1.
//
// Solidity: function addHold(uint32 orgId) returns()
func (_BondVault *BondVaultSession) AddHold(orgId uint32) (*types.Transaction, error) {
	return _BondVault.Contract.AddHold(&_BondVault.TransactOpts, orgId)
}

// AddHold is a paid mutator transaction binding the contract method 0xdab8baf1.
//
// Solidity: function addHold(uint32 orgId) returns()
func (_BondVault *BondVaultTransactorSession) AddHold(orgId uint32) (*types.Transaction, error) {
	return _BondVault.Contract.AddHold(&_BondVault.TransactOpts, orgId)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0xaa5b548b.
//
// Solidity: function cancelWithdrawal(uint32 orgId) returns()
func (_BondVault *BondVaultTransactor) CancelWithdrawal(opts *bind.TransactOpts, orgId uint32) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "cancelWithdrawal", orgId)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0xaa5b548b.
//
// Solidity: function cancelWithdrawal(uint32 orgId) returns()
func (_BondVault *BondVaultSession) CancelWithdrawal(orgId uint32) (*types.Transaction, error) {
	return _BondVault.Contract.CancelWithdrawal(&_BondVault.TransactOpts, orgId)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0xaa5b548b.
//
// Solidity: function cancelWithdrawal(uint32 orgId) returns()
func (_BondVault *BondVaultTransactorSession) CancelWithdrawal(orgId uint32) (*types.Transaction, error) {
	return _BondVault.Contract.CancelWithdrawal(&_BondVault.TransactOpts, orgId)
}

// Deposit is a paid mutator transaction binding the contract method 0xaaf10398.
//
// Solidity: function deposit(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactor) Deposit(opts *bind.TransactOpts, orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "deposit", orgId, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xaaf10398.
//
// Solidity: function deposit(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultSession) Deposit(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Deposit(&_BondVault.TransactOpts, orgId, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xaaf10398.
//
// Solidity: function deposit(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactorSession) Deposit(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Deposit(&_BondVault.TransactOpts, orgId, amount)
}

// Lock is a paid mutator transaction binding the contract method 0xa2012a58.
//
// Solidity: function lock(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactor) Lock(opts *bind.TransactOpts, orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "lock", orgId, amount)
}

// Lock is a paid mutator transaction binding the contract method 0xa2012a58.
//
// Solidity: function lock(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultSession) Lock(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Lock(&_BondVault.TransactOpts, orgId, amount)
}

// Lock is a paid mutator transaction binding the contract method 0xa2012a58.
//
// Solidity: function lock(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactorSession) Lock(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Lock(&_BondVault.TransactOpts, orgId, amount)
}

// PayLockedFee is a paid mutator transaction binding the contract method 0x20d907f8.
//
// Solidity: function payLockedFee(uint32 orgId, uint32 lab, uint256 amount) returns()
func (_BondVault *BondVaultTransactor) PayLockedFee(opts *bind.TransactOpts, orgId uint32, lab uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "payLockedFee", orgId, lab, amount)
}

// PayLockedFee is a paid mutator transaction binding the contract method 0x20d907f8.
//
// Solidity: function payLockedFee(uint32 orgId, uint32 lab, uint256 amount) returns()
func (_BondVault *BondVaultSession) PayLockedFee(orgId uint32, lab uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.PayLockedFee(&_BondVault.TransactOpts, orgId, lab, amount)
}

// PayLockedFee is a paid mutator transaction binding the contract method 0x20d907f8.
//
// Solidity: function payLockedFee(uint32 orgId, uint32 lab, uint256 amount) returns()
func (_BondVault *BondVaultTransactorSession) PayLockedFee(orgId uint32, lab uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.PayLockedFee(&_BondVault.TransactOpts, orgId, lab, amount)
}

// PayTreatmentFund is a paid mutator transaction binding the contract method 0x7e32b393.
//
// Solidity: function payTreatmentFund() returns()
func (_BondVault *BondVaultTransactor) PayTreatmentFund(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "payTreatmentFund")
}

// PayTreatmentFund is a paid mutator transaction binding the contract method 0x7e32b393.
//
// Solidity: function payTreatmentFund() returns()
func (_BondVault *BondVaultSession) PayTreatmentFund() (*types.Transaction, error) {
	return _BondVault.Contract.PayTreatmentFund(&_BondVault.TransactOpts)
}

// PayTreatmentFund is a paid mutator transaction binding the contract method 0x7e32b393.
//
// Solidity: function payTreatmentFund() returns()
func (_BondVault *BondVaultTransactorSession) PayTreatmentFund() (*types.Transaction, error) {
	return _BondVault.Contract.PayTreatmentFund(&_BondVault.TransactOpts)
}

// RemoveHold is a paid mutator transaction binding the contract method 0xa1ea34ef.
//
// Solidity: function removeHold(uint32 orgId) returns()
func (_BondVault *BondVaultTransactor) RemoveHold(opts *bind.TransactOpts, orgId uint32) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "removeHold", orgId)
}

// RemoveHold is a paid mutator transaction binding the contract method 0xa1ea34ef.
//
// Solidity: function removeHold(uint32 orgId) returns()
func (_BondVault *BondVaultSession) RemoveHold(orgId uint32) (*types.Transaction, error) {
	return _BondVault.Contract.RemoveHold(&_BondVault.TransactOpts, orgId)
}

// RemoveHold is a paid mutator transaction binding the contract method 0xa1ea34ef.
//
// Solidity: function removeHold(uint32 orgId) returns()
func (_BondVault *BondVaultTransactorSession) RemoveHold(orgId uint32) (*types.Transaction, error) {
	return _BondVault.Contract.RemoveHold(&_BondVault.TransactOpts, orgId)
}

// RequestWithdrawal is a paid mutator transaction binding the contract method 0x817937d8.
//
// Solidity: function requestWithdrawal(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactor) RequestWithdrawal(opts *bind.TransactOpts, orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "requestWithdrawal", orgId, amount)
}

// RequestWithdrawal is a paid mutator transaction binding the contract method 0x817937d8.
//
// Solidity: function requestWithdrawal(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultSession) RequestWithdrawal(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.RequestWithdrawal(&_BondVault.TransactOpts, orgId, amount)
}

// RequestWithdrawal is a paid mutator transaction binding the contract method 0x817937d8.
//
// Solidity: function requestWithdrawal(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactorSession) RequestWithdrawal(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.RequestWithdrawal(&_BondVault.TransactOpts, orgId, amount)
}

// SetBondRates is a paid mutator transaction binding the contract method 0xce0b86fc.
//
// Solidity: function setBondRates(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 prescriber, uint256 lab, uint256 perMonthlyDose) returns()
func (_BondVault *BondVaultTransactor) SetBondRates(opts *bind.TransactOpts, manufacturer *big.Int, distributor *big.Int, pharmacy *big.Int, prescriber *big.Int, lab *big.Int, perMonthlyDose *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "setBondRates", manufacturer, distributor, pharmacy, prescriber, lab, perMonthlyDose)
}

// SetBondRates is a paid mutator transaction binding the contract method 0xce0b86fc.
//
// Solidity: function setBondRates(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 prescriber, uint256 lab, uint256 perMonthlyDose) returns()
func (_BondVault *BondVaultSession) SetBondRates(manufacturer *big.Int, distributor *big.Int, pharmacy *big.Int, prescriber *big.Int, lab *big.Int, perMonthlyDose *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.SetBondRates(&_BondVault.TransactOpts, manufacturer, distributor, pharmacy, prescriber, lab, perMonthlyDose)
}

// SetBondRates is a paid mutator transaction binding the contract method 0xce0b86fc.
//
// Solidity: function setBondRates(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 prescriber, uint256 lab, uint256 perMonthlyDose) returns()
func (_BondVault *BondVaultTransactorSession) SetBondRates(manufacturer *big.Int, distributor *big.Int, pharmacy *big.Int, prescriber *big.Int, lab *big.Int, perMonthlyDose *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.SetBondRates(&_BondVault.TransactOpts, manufacturer, distributor, pharmacy, prescriber, lab, perMonthlyDose)
}

// SetModules is a paid mutator transaction binding the contract method 0xd74a5d00.
//
// Solidity: function setModules(address supplyChain_, address reports_) returns()
func (_BondVault *BondVaultTransactor) SetModules(opts *bind.TransactOpts, supplyChain_ common.Address, reports_ common.Address) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "setModules", supplyChain_, reports_)
}

// SetModules is a paid mutator transaction binding the contract method 0xd74a5d00.
//
// Solidity: function setModules(address supplyChain_, address reports_) returns()
func (_BondVault *BondVaultSession) SetModules(supplyChain_ common.Address, reports_ common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.SetModules(&_BondVault.TransactOpts, supplyChain_, reports_)
}

// SetModules is a paid mutator transaction binding the contract method 0xd74a5d00.
//
// Solidity: function setModules(address supplyChain_, address reports_) returns()
func (_BondVault *BondVaultTransactorSession) SetModules(supplyChain_ common.Address, reports_ common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.SetModules(&_BondVault.TransactOpts, supplyChain_, reports_)
}

// SetTreatmentFund is a paid mutator transaction binding the contract method 0xbe647919.
//
// Solidity: function setTreatmentFund(address fund) returns()
func (_BondVault *BondVaultTransactor) SetTreatmentFund(opts *bind.TransactOpts, fund common.Address) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "setTreatmentFund", fund)
}

// SetTreatmentFund is a paid mutator transaction binding the contract method 0xbe647919.
//
// Solidity: function setTreatmentFund(address fund) returns()
func (_BondVault *BondVaultSession) SetTreatmentFund(fund common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.SetTreatmentFund(&_BondVault.TransactOpts, fund)
}

// SetTreatmentFund is a paid mutator transaction binding the contract method 0xbe647919.
//
// Solidity: function setTreatmentFund(address fund) returns()
func (_BondVault *BondVaultTransactorSession) SetTreatmentFund(fund common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.SetTreatmentFund(&_BondVault.TransactOpts, fund)
}

// Slash is a paid mutator transaction binding the contract method 0xd80e1305.
//
// Solidity: function slash(uint32 orgId, uint256 amount, uint32 rewardedOrg, uint256 rewardBps, uint32 lab, uint256 fee) returns(uint256 taken)
func (_BondVault *BondVaultTransactor) Slash(opts *bind.TransactOpts, orgId uint32, amount *big.Int, rewardedOrg uint32, rewardBps *big.Int, lab uint32, fee *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "slash", orgId, amount, rewardedOrg, rewardBps, lab, fee)
}

// Slash is a paid mutator transaction binding the contract method 0xd80e1305.
//
// Solidity: function slash(uint32 orgId, uint256 amount, uint32 rewardedOrg, uint256 rewardBps, uint32 lab, uint256 fee) returns(uint256 taken)
func (_BondVault *BondVaultSession) Slash(orgId uint32, amount *big.Int, rewardedOrg uint32, rewardBps *big.Int, lab uint32, fee *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Slash(&_BondVault.TransactOpts, orgId, amount, rewardedOrg, rewardBps, lab, fee)
}

// Slash is a paid mutator transaction binding the contract method 0xd80e1305.
//
// Solidity: function slash(uint32 orgId, uint256 amount, uint32 rewardedOrg, uint256 rewardBps, uint32 lab, uint256 fee) returns(uint256 taken)
func (_BondVault *BondVaultTransactorSession) Slash(orgId uint32, amount *big.Int, rewardedOrg uint32, rewardBps *big.Int, lab uint32, fee *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Slash(&_BondVault.TransactOpts, orgId, amount, rewardedOrg, rewardBps, lab, fee)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BondVault *BondVaultTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BondVault *BondVaultSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.TransferOwnership(&_BondVault.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_BondVault *BondVaultTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.TransferOwnership(&_BondVault.TransactOpts, newOwner)
}

// Unlock is a paid mutator transaction binding the contract method 0x4a7ace95.
//
// Solidity: function unlock(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactor) Unlock(opts *bind.TransactOpts, orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "unlock", orgId, amount)
}

// Unlock is a paid mutator transaction binding the contract method 0x4a7ace95.
//
// Solidity: function unlock(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultSession) Unlock(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Unlock(&_BondVault.TransactOpts, orgId, amount)
}

// Unlock is a paid mutator transaction binding the contract method 0x4a7ace95.
//
// Solidity: function unlock(uint32 orgId, uint256 amount) returns()
func (_BondVault *BondVaultTransactorSession) Unlock(orgId uint32, amount *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Unlock(&_BondVault.TransactOpts, orgId, amount)
}

// Withdraw is a paid mutator transaction binding the contract method 0x8316e5ae.
//
// Solidity: function withdraw(uint32 orgId, address to) returns()
func (_BondVault *BondVaultTransactor) Withdraw(opts *bind.TransactOpts, orgId uint32, to common.Address) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "withdraw", orgId, to)
}

// Withdraw is a paid mutator transaction binding the contract method 0x8316e5ae.
//
// Solidity: function withdraw(uint32 orgId, address to) returns()
func (_BondVault *BondVaultSession) Withdraw(orgId uint32, to common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.Withdraw(&_BondVault.TransactOpts, orgId, to)
}

// Withdraw is a paid mutator transaction binding the contract method 0x8316e5ae.
//
// Solidity: function withdraw(uint32 orgId, address to) returns()
func (_BondVault *BondVaultTransactorSession) Withdraw(orgId uint32, to common.Address) (*types.Transaction, error) {
	return _BondVault.Contract.Withdraw(&_BondVault.TransactOpts, orgId, to)
}

// BondVaultBondRatesSetIterator is returned from FilterBondRatesSet and is used to iterate over the raw logs and unpacked data for BondRatesSet events raised by the BondVault contract.
type BondVaultBondRatesSetIterator struct {
	Event *BondVaultBondRatesSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultBondRatesSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultBondRatesSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultBondRatesSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultBondRatesSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultBondRatesSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultBondRatesSet represents a BondRatesSet event raised by the BondVault contract.
type BondVaultBondRatesSet struct {
	Manufacturer   *big.Int
	Distributor    *big.Int
	Pharmacy       *big.Int
	Prescriber     *big.Int
	Lab            *big.Int
	PerMonthlyDose *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBondRatesSet is a free log retrieval operation binding the contract event 0x51904e15abb83def432432c0f094b523e06dba6ec3b6fa119453135c05bf3cc4.
//
// Solidity: event BondRatesSet(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 prescriber, uint256 lab, uint256 perMonthlyDose)
func (_BondVault *BondVaultFilterer) FilterBondRatesSet(opts *bind.FilterOpts) (*BondVaultBondRatesSetIterator, error) {

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "BondRatesSet")
	if err != nil {
		return nil, err
	}
	return &BondVaultBondRatesSetIterator{contract: _BondVault.contract, event: "BondRatesSet", logs: logs, sub: sub}, nil
}

// WatchBondRatesSet is a free log subscription operation binding the contract event 0x51904e15abb83def432432c0f094b523e06dba6ec3b6fa119453135c05bf3cc4.
//
// Solidity: event BondRatesSet(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 prescriber, uint256 lab, uint256 perMonthlyDose)
func (_BondVault *BondVaultFilterer) WatchBondRatesSet(opts *bind.WatchOpts, sink chan<- *BondVaultBondRatesSet) (event.Subscription, error) {

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "BondRatesSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultBondRatesSet)
				if err := _BondVault.contract.UnpackLog(event, "BondRatesSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBondRatesSet is a log parse operation binding the contract event 0x51904e15abb83def432432c0f094b523e06dba6ec3b6fa119453135c05bf3cc4.
//
// Solidity: event BondRatesSet(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 prescriber, uint256 lab, uint256 perMonthlyDose)
func (_BondVault *BondVaultFilterer) ParseBondRatesSet(log types.Log) (*BondVaultBondRatesSet, error) {
	event := new(BondVaultBondRatesSet)
	if err := _BondVault.contract.UnpackLog(event, "BondRatesSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultDepositedIterator is returned from FilterDeposited and is used to iterate over the raw logs and unpacked data for Deposited events raised by the BondVault contract.
type BondVaultDepositedIterator struct {
	Event *BondVaultDeposited // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultDeposited)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultDeposited)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultDeposited represents a Deposited event raised by the BondVault contract.
type BondVaultDeposited struct {
	OrgId  uint32
	From   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposited is a free log retrieval operation binding the contract event 0x859c040312f1aeba09bffbd6bdfe88d54785ff87ef02aef28548b5e68c32f959.
//
// Solidity: event Deposited(uint32 indexed orgId, address indexed from, uint256 amount)
func (_BondVault *BondVaultFilterer) FilterDeposited(opts *bind.FilterOpts, orgId []uint32, from []common.Address) (*BondVaultDepositedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "Deposited", orgIdRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultDepositedIterator{contract: _BondVault.contract, event: "Deposited", logs: logs, sub: sub}, nil
}

// WatchDeposited is a free log subscription operation binding the contract event 0x859c040312f1aeba09bffbd6bdfe88d54785ff87ef02aef28548b5e68c32f959.
//
// Solidity: event Deposited(uint32 indexed orgId, address indexed from, uint256 amount)
func (_BondVault *BondVaultFilterer) WatchDeposited(opts *bind.WatchOpts, sink chan<- *BondVaultDeposited, orgId []uint32, from []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "Deposited", orgIdRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultDeposited)
				if err := _BondVault.contract.UnpackLog(event, "Deposited", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDeposited is a log parse operation binding the contract event 0x859c040312f1aeba09bffbd6bdfe88d54785ff87ef02aef28548b5e68c32f959.
//
// Solidity: event Deposited(uint32 indexed orgId, address indexed from, uint256 amount)
func (_BondVault *BondVaultFilterer) ParseDeposited(log types.Log) (*BondVaultDeposited, error) {
	event := new(BondVaultDeposited)
	if err := _BondVault.contract.UnpackLog(event, "Deposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultFeePaidIterator is returned from FilterFeePaid and is used to iterate over the raw logs and unpacked data for FeePaid events raised by the BondVault contract.
type BondVaultFeePaidIterator struct {
	Event *BondVaultFeePaid // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultFeePaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultFeePaid)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultFeePaid)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultFeePaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultFeePaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultFeePaid represents a FeePaid event raised by the BondVault contract.
type BondVaultFeePaid struct {
	OrgId  uint32
	Lab    uint32
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFeePaid is a free log retrieval operation binding the contract event 0x2f91cf4e18319f1c40cf5c14b13343d1e5f6f84e275149e29bf7a2b34ed7ced3.
//
// Solidity: event FeePaid(uint32 indexed orgId, uint32 indexed lab, uint256 amount)
func (_BondVault *BondVaultFilterer) FilterFeePaid(opts *bind.FilterOpts, orgId []uint32, lab []uint32) (*BondVaultFeePaidIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var labRule []interface{}
	for _, labItem := range lab {
		labRule = append(labRule, labItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "FeePaid", orgIdRule, labRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultFeePaidIterator{contract: _BondVault.contract, event: "FeePaid", logs: logs, sub: sub}, nil
}

// WatchFeePaid is a free log subscription operation binding the contract event 0x2f91cf4e18319f1c40cf5c14b13343d1e5f6f84e275149e29bf7a2b34ed7ced3.
//
// Solidity: event FeePaid(uint32 indexed orgId, uint32 indexed lab, uint256 amount)
func (_BondVault *BondVaultFilterer) WatchFeePaid(opts *bind.WatchOpts, sink chan<- *BondVaultFeePaid, orgId []uint32, lab []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var labRule []interface{}
	for _, labItem := range lab {
		labRule = append(labRule, labItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "FeePaid", orgIdRule, labRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultFeePaid)
				if err := _BondVault.contract.UnpackLog(event, "FeePaid", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeePaid is a log parse operation binding the contract event 0x2f91cf4e18319f1c40cf5c14b13343d1e5f6f84e275149e29bf7a2b34ed7ced3.
//
// Solidity: event FeePaid(uint32 indexed orgId, uint32 indexed lab, uint256 amount)
func (_BondVault *BondVaultFilterer) ParseFeePaid(log types.Log) (*BondVaultFeePaid, error) {
	event := new(BondVaultFeePaid)
	if err := _BondVault.contract.UnpackLog(event, "FeePaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultLockedIterator is returned from FilterLocked and is used to iterate over the raw logs and unpacked data for Locked events raised by the BondVault contract.
type BondVaultLockedIterator struct {
	Event *BondVaultLocked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultLocked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultLocked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultLocked represents a Locked event raised by the BondVault contract.
type BondVaultLocked struct {
	OrgId  uint32
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLocked is a free log retrieval operation binding the contract event 0xff59af4ceeef644b6ec8a887d66bcb7b014ad75e47784e8c4d226b008f91cc25.
//
// Solidity: event Locked(uint32 indexed orgId, uint256 amount)
func (_BondVault *BondVaultFilterer) FilterLocked(opts *bind.FilterOpts, orgId []uint32) (*BondVaultLockedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "Locked", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultLockedIterator{contract: _BondVault.contract, event: "Locked", logs: logs, sub: sub}, nil
}

// WatchLocked is a free log subscription operation binding the contract event 0xff59af4ceeef644b6ec8a887d66bcb7b014ad75e47784e8c4d226b008f91cc25.
//
// Solidity: event Locked(uint32 indexed orgId, uint256 amount)
func (_BondVault *BondVaultFilterer) WatchLocked(opts *bind.WatchOpts, sink chan<- *BondVaultLocked, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "Locked", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultLocked)
				if err := _BondVault.contract.UnpackLog(event, "Locked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLocked is a log parse operation binding the contract event 0xff59af4ceeef644b6ec8a887d66bcb7b014ad75e47784e8c4d226b008f91cc25.
//
// Solidity: event Locked(uint32 indexed orgId, uint256 amount)
func (_BondVault *BondVaultFilterer) ParseLocked(log types.Log) (*BondVaultLocked, error) {
	event := new(BondVaultLocked)
	if err := _BondVault.contract.UnpackLog(event, "Locked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultModulesSetIterator is returned from FilterModulesSet and is used to iterate over the raw logs and unpacked data for ModulesSet events raised by the BondVault contract.
type BondVaultModulesSetIterator struct {
	Event *BondVaultModulesSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultModulesSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultModulesSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultModulesSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultModulesSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultModulesSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultModulesSet represents a ModulesSet event raised by the BondVault contract.
type BondVaultModulesSet struct {
	SupplyChain common.Address
	Reports     common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterModulesSet is a free log retrieval operation binding the contract event 0xe7836f4c1585572e73ac1ebd237c17348e5b453da767958b34b22bd170f6e52f.
//
// Solidity: event ModulesSet(address supplyChain, address reports)
func (_BondVault *BondVaultFilterer) FilterModulesSet(opts *bind.FilterOpts) (*BondVaultModulesSetIterator, error) {

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "ModulesSet")
	if err != nil {
		return nil, err
	}
	return &BondVaultModulesSetIterator{contract: _BondVault.contract, event: "ModulesSet", logs: logs, sub: sub}, nil
}

// WatchModulesSet is a free log subscription operation binding the contract event 0xe7836f4c1585572e73ac1ebd237c17348e5b453da767958b34b22bd170f6e52f.
//
// Solidity: event ModulesSet(address supplyChain, address reports)
func (_BondVault *BondVaultFilterer) WatchModulesSet(opts *bind.WatchOpts, sink chan<- *BondVaultModulesSet) (event.Subscription, error) {

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "ModulesSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultModulesSet)
				if err := _BondVault.contract.UnpackLog(event, "ModulesSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseModulesSet is a log parse operation binding the contract event 0xe7836f4c1585572e73ac1ebd237c17348e5b453da767958b34b22bd170f6e52f.
//
// Solidity: event ModulesSet(address supplyChain, address reports)
func (_BondVault *BondVaultFilterer) ParseModulesSet(log types.Log) (*BondVaultModulesSet, error) {
	event := new(BondVaultModulesSet)
	if err := _BondVault.contract.UnpackLog(event, "ModulesSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the BondVault contract.
type BondVaultOwnershipTransferStartedIterator struct {
	Event *BondVaultOwnershipTransferStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultOwnershipTransferStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultOwnershipTransferStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the BondVault contract.
type BondVaultOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_BondVault *BondVaultFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*BondVaultOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultOwnershipTransferStartedIterator{contract: _BondVault.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_BondVault *BondVaultFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *BondVaultOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultOwnershipTransferStarted)
				if err := _BondVault.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_BondVault *BondVaultFilterer) ParseOwnershipTransferStarted(log types.Log) (*BondVaultOwnershipTransferStarted, error) {
	event := new(BondVaultOwnershipTransferStarted)
	if err := _BondVault.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the BondVault contract.
type BondVaultOwnershipTransferredIterator struct {
	Event *BondVaultOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultOwnershipTransferred represents a OwnershipTransferred event raised by the BondVault contract.
type BondVaultOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BondVault *BondVaultFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*BondVaultOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultOwnershipTransferredIterator{contract: _BondVault.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BondVault *BondVaultFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *BondVaultOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultOwnershipTransferred)
				if err := _BondVault.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_BondVault *BondVaultFilterer) ParseOwnershipTransferred(log types.Log) (*BondVaultOwnershipTransferred, error) {
	event := new(BondVaultOwnershipTransferred)
	if err := _BondVault.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultSlashedIterator is returned from FilterSlashed and is used to iterate over the raw logs and unpacked data for Slashed events raised by the BondVault contract.
type BondVaultSlashedIterator struct {
	Event *BondVaultSlashed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultSlashedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultSlashed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultSlashed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultSlashedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultSlashedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultSlashed represents a Slashed event raised by the BondVault contract.
type BondVaultSlashed struct {
	OrgId       uint32
	Amount      *big.Int
	RewardedOrg uint32
	Reward      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSlashed is a free log retrieval operation binding the contract event 0x669f8a4bc5868c0d604c5466d389e9ea35a9f2c6f6ba0bc6ededa5e89aaf98e6.
//
// Solidity: event Slashed(uint32 indexed orgId, uint256 amount, uint32 indexed rewardedOrg, uint256 reward)
func (_BondVault *BondVaultFilterer) FilterSlashed(opts *bind.FilterOpts, orgId []uint32, rewardedOrg []uint32) (*BondVaultSlashedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var rewardedOrgRule []interface{}
	for _, rewardedOrgItem := range rewardedOrg {
		rewardedOrgRule = append(rewardedOrgRule, rewardedOrgItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "Slashed", orgIdRule, rewardedOrgRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultSlashedIterator{contract: _BondVault.contract, event: "Slashed", logs: logs, sub: sub}, nil
}

// WatchSlashed is a free log subscription operation binding the contract event 0x669f8a4bc5868c0d604c5466d389e9ea35a9f2c6f6ba0bc6ededa5e89aaf98e6.
//
// Solidity: event Slashed(uint32 indexed orgId, uint256 amount, uint32 indexed rewardedOrg, uint256 reward)
func (_BondVault *BondVaultFilterer) WatchSlashed(opts *bind.WatchOpts, sink chan<- *BondVaultSlashed, orgId []uint32, rewardedOrg []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var rewardedOrgRule []interface{}
	for _, rewardedOrgItem := range rewardedOrg {
		rewardedOrgRule = append(rewardedOrgRule, rewardedOrgItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "Slashed", orgIdRule, rewardedOrgRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultSlashed)
				if err := _BondVault.contract.UnpackLog(event, "Slashed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSlashed is a log parse operation binding the contract event 0x669f8a4bc5868c0d604c5466d389e9ea35a9f2c6f6ba0bc6ededa5e89aaf98e6.
//
// Solidity: event Slashed(uint32 indexed orgId, uint256 amount, uint32 indexed rewardedOrg, uint256 reward)
func (_BondVault *BondVaultFilterer) ParseSlashed(log types.Log) (*BondVaultSlashed, error) {
	event := new(BondVaultSlashed)
	if err := _BondVault.contract.UnpackLog(event, "Slashed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultTreatmentFundSetIterator is returned from FilterTreatmentFundSet and is used to iterate over the raw logs and unpacked data for TreatmentFundSet events raised by the BondVault contract.
type BondVaultTreatmentFundSetIterator struct {
	Event *BondVaultTreatmentFundSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultTreatmentFundSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultTreatmentFundSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultTreatmentFundSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultTreatmentFundSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultTreatmentFundSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultTreatmentFundSet represents a TreatmentFundSet event raised by the BondVault contract.
type BondVaultTreatmentFundSet struct {
	Fund common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterTreatmentFundSet is a free log retrieval operation binding the contract event 0x500107da8ca2fb64d3a7aa2fbb02825d20c91223cac87031ce676f55b35ffe1d.
//
// Solidity: event TreatmentFundSet(address fund)
func (_BondVault *BondVaultFilterer) FilterTreatmentFundSet(opts *bind.FilterOpts) (*BondVaultTreatmentFundSetIterator, error) {

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "TreatmentFundSet")
	if err != nil {
		return nil, err
	}
	return &BondVaultTreatmentFundSetIterator{contract: _BondVault.contract, event: "TreatmentFundSet", logs: logs, sub: sub}, nil
}

// WatchTreatmentFundSet is a free log subscription operation binding the contract event 0x500107da8ca2fb64d3a7aa2fbb02825d20c91223cac87031ce676f55b35ffe1d.
//
// Solidity: event TreatmentFundSet(address fund)
func (_BondVault *BondVaultFilterer) WatchTreatmentFundSet(opts *bind.WatchOpts, sink chan<- *BondVaultTreatmentFundSet) (event.Subscription, error) {

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "TreatmentFundSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultTreatmentFundSet)
				if err := _BondVault.contract.UnpackLog(event, "TreatmentFundSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTreatmentFundSet is a log parse operation binding the contract event 0x500107da8ca2fb64d3a7aa2fbb02825d20c91223cac87031ce676f55b35ffe1d.
//
// Solidity: event TreatmentFundSet(address fund)
func (_BondVault *BondVaultFilterer) ParseTreatmentFundSet(log types.Log) (*BondVaultTreatmentFundSet, error) {
	event := new(BondVaultTreatmentFundSet)
	if err := _BondVault.contract.UnpackLog(event, "TreatmentFundSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultTreatmentPaidIterator is returned from FilterTreatmentPaid and is used to iterate over the raw logs and unpacked data for TreatmentPaid events raised by the BondVault contract.
type BondVaultTreatmentPaidIterator struct {
	Event *BondVaultTreatmentPaid // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultTreatmentPaidIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultTreatmentPaid)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultTreatmentPaid)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultTreatmentPaidIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultTreatmentPaidIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultTreatmentPaid represents a TreatmentPaid event raised by the BondVault contract.
type BondVaultTreatmentPaid struct {
	Fund   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTreatmentPaid is a free log retrieval operation binding the contract event 0x9cac0bdfd145d834b50ae313c9570252e7e068e88990ef9fa3b909d6ad849436.
//
// Solidity: event TreatmentPaid(address indexed fund, uint256 amount)
func (_BondVault *BondVaultFilterer) FilterTreatmentPaid(opts *bind.FilterOpts, fund []common.Address) (*BondVaultTreatmentPaidIterator, error) {

	var fundRule []interface{}
	for _, fundItem := range fund {
		fundRule = append(fundRule, fundItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "TreatmentPaid", fundRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultTreatmentPaidIterator{contract: _BondVault.contract, event: "TreatmentPaid", logs: logs, sub: sub}, nil
}

// WatchTreatmentPaid is a free log subscription operation binding the contract event 0x9cac0bdfd145d834b50ae313c9570252e7e068e88990ef9fa3b909d6ad849436.
//
// Solidity: event TreatmentPaid(address indexed fund, uint256 amount)
func (_BondVault *BondVaultFilterer) WatchTreatmentPaid(opts *bind.WatchOpts, sink chan<- *BondVaultTreatmentPaid, fund []common.Address) (event.Subscription, error) {

	var fundRule []interface{}
	for _, fundItem := range fund {
		fundRule = append(fundRule, fundItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "TreatmentPaid", fundRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultTreatmentPaid)
				if err := _BondVault.contract.UnpackLog(event, "TreatmentPaid", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTreatmentPaid is a log parse operation binding the contract event 0x9cac0bdfd145d834b50ae313c9570252e7e068e88990ef9fa3b909d6ad849436.
//
// Solidity: event TreatmentPaid(address indexed fund, uint256 amount)
func (_BondVault *BondVaultFilterer) ParseTreatmentPaid(log types.Log) (*BondVaultTreatmentPaid, error) {
	event := new(BondVaultTreatmentPaid)
	if err := _BondVault.contract.UnpackLog(event, "TreatmentPaid", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultUnlockedIterator is returned from FilterUnlocked and is used to iterate over the raw logs and unpacked data for Unlocked events raised by the BondVault contract.
type BondVaultUnlockedIterator struct {
	Event *BondVaultUnlocked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultUnlockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultUnlocked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultUnlocked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultUnlockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultUnlockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultUnlocked represents a Unlocked event raised by the BondVault contract.
type BondVaultUnlocked struct {
	OrgId  uint32
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterUnlocked is a free log retrieval operation binding the contract event 0x412956963b9530b1bac5b19286f725506ac3434aa6fb010b1715dfa237fd19aa.
//
// Solidity: event Unlocked(uint32 indexed orgId, uint256 amount)
func (_BondVault *BondVaultFilterer) FilterUnlocked(opts *bind.FilterOpts, orgId []uint32) (*BondVaultUnlockedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "Unlocked", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultUnlockedIterator{contract: _BondVault.contract, event: "Unlocked", logs: logs, sub: sub}, nil
}

// WatchUnlocked is a free log subscription operation binding the contract event 0x412956963b9530b1bac5b19286f725506ac3434aa6fb010b1715dfa237fd19aa.
//
// Solidity: event Unlocked(uint32 indexed orgId, uint256 amount)
func (_BondVault *BondVaultFilterer) WatchUnlocked(opts *bind.WatchOpts, sink chan<- *BondVaultUnlocked, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "Unlocked", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultUnlocked)
				if err := _BondVault.contract.UnpackLog(event, "Unlocked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnlocked is a log parse operation binding the contract event 0x412956963b9530b1bac5b19286f725506ac3434aa6fb010b1715dfa237fd19aa.
//
// Solidity: event Unlocked(uint32 indexed orgId, uint256 amount)
func (_BondVault *BondVaultFilterer) ParseUnlocked(log types.Log) (*BondVaultUnlocked, error) {
	event := new(BondVaultUnlocked)
	if err := _BondVault.contract.UnpackLog(event, "Unlocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultWithdrawalCancelledIterator is returned from FilterWithdrawalCancelled and is used to iterate over the raw logs and unpacked data for WithdrawalCancelled events raised by the BondVault contract.
type BondVaultWithdrawalCancelledIterator struct {
	Event *BondVaultWithdrawalCancelled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultWithdrawalCancelledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultWithdrawalCancelled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultWithdrawalCancelled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultWithdrawalCancelledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultWithdrawalCancelledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultWithdrawalCancelled represents a WithdrawalCancelled event raised by the BondVault contract.
type BondVaultWithdrawalCancelled struct {
	OrgId uint32
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterWithdrawalCancelled is a free log retrieval operation binding the contract event 0x2377c5309ef8d90f07870c2e054cedb29d40713b548d97ccee32eb986d9fcc23.
//
// Solidity: event WithdrawalCancelled(uint32 indexed orgId)
func (_BondVault *BondVaultFilterer) FilterWithdrawalCancelled(opts *bind.FilterOpts, orgId []uint32) (*BondVaultWithdrawalCancelledIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "WithdrawalCancelled", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultWithdrawalCancelledIterator{contract: _BondVault.contract, event: "WithdrawalCancelled", logs: logs, sub: sub}, nil
}

// WatchWithdrawalCancelled is a free log subscription operation binding the contract event 0x2377c5309ef8d90f07870c2e054cedb29d40713b548d97ccee32eb986d9fcc23.
//
// Solidity: event WithdrawalCancelled(uint32 indexed orgId)
func (_BondVault *BondVaultFilterer) WatchWithdrawalCancelled(opts *bind.WatchOpts, sink chan<- *BondVaultWithdrawalCancelled, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "WithdrawalCancelled", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultWithdrawalCancelled)
				if err := _BondVault.contract.UnpackLog(event, "WithdrawalCancelled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdrawalCancelled is a log parse operation binding the contract event 0x2377c5309ef8d90f07870c2e054cedb29d40713b548d97ccee32eb986d9fcc23.
//
// Solidity: event WithdrawalCancelled(uint32 indexed orgId)
func (_BondVault *BondVaultFilterer) ParseWithdrawalCancelled(log types.Log) (*BondVaultWithdrawalCancelled, error) {
	event := new(BondVaultWithdrawalCancelled)
	if err := _BondVault.contract.UnpackLog(event, "WithdrawalCancelled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultWithdrawalRequestedIterator is returned from FilterWithdrawalRequested and is used to iterate over the raw logs and unpacked data for WithdrawalRequested events raised by the BondVault contract.
type BondVaultWithdrawalRequestedIterator struct {
	Event *BondVaultWithdrawalRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultWithdrawalRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultWithdrawalRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultWithdrawalRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultWithdrawalRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultWithdrawalRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultWithdrawalRequested represents a WithdrawalRequested event raised by the BondVault contract.
type BondVaultWithdrawalRequested struct {
	OrgId          uint32
	Amount         *big.Int
	WithdrawableAt uint64
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterWithdrawalRequested is a free log retrieval operation binding the contract event 0x35af8d269090ff26ad9ecdc5821b18c838db5f7f1118c8635caa4f2783f18fad.
//
// Solidity: event WithdrawalRequested(uint32 indexed orgId, uint256 amount, uint64 withdrawableAt)
func (_BondVault *BondVaultFilterer) FilterWithdrawalRequested(opts *bind.FilterOpts, orgId []uint32) (*BondVaultWithdrawalRequestedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "WithdrawalRequested", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultWithdrawalRequestedIterator{contract: _BondVault.contract, event: "WithdrawalRequested", logs: logs, sub: sub}, nil
}

// WatchWithdrawalRequested is a free log subscription operation binding the contract event 0x35af8d269090ff26ad9ecdc5821b18c838db5f7f1118c8635caa4f2783f18fad.
//
// Solidity: event WithdrawalRequested(uint32 indexed orgId, uint256 amount, uint64 withdrawableAt)
func (_BondVault *BondVaultFilterer) WatchWithdrawalRequested(opts *bind.WatchOpts, sink chan<- *BondVaultWithdrawalRequested, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "WithdrawalRequested", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultWithdrawalRequested)
				if err := _BondVault.contract.UnpackLog(event, "WithdrawalRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdrawalRequested is a log parse operation binding the contract event 0x35af8d269090ff26ad9ecdc5821b18c838db5f7f1118c8635caa4f2783f18fad.
//
// Solidity: event WithdrawalRequested(uint32 indexed orgId, uint256 amount, uint64 withdrawableAt)
func (_BondVault *BondVaultFilterer) ParseWithdrawalRequested(log types.Log) (*BondVaultWithdrawalRequested, error) {
	event := new(BondVaultWithdrawalRequested)
	if err := _BondVault.contract.UnpackLog(event, "WithdrawalRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BondVaultWithdrawnIterator is returned from FilterWithdrawn and is used to iterate over the raw logs and unpacked data for Withdrawn events raised by the BondVault contract.
type BondVaultWithdrawnIterator struct {
	Event *BondVaultWithdrawn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *BondVaultWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BondVaultWithdrawn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(BondVaultWithdrawn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *BondVaultWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BondVaultWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BondVaultWithdrawn represents a Withdrawn event raised by the BondVault contract.
type BondVaultWithdrawn struct {
	OrgId  uint32
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWithdrawn is a free log retrieval operation binding the contract event 0x646b493a0f5ee1f45d5144be6a81c91ac2a1f98ecbff3e5489c8d9a4fe96e8d8.
//
// Solidity: event Withdrawn(uint32 indexed orgId, address indexed to, uint256 amount)
func (_BondVault *BondVaultFilterer) FilterWithdrawn(opts *bind.FilterOpts, orgId []uint32, to []common.Address) (*BondVaultWithdrawnIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "Withdrawn", orgIdRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BondVaultWithdrawnIterator{contract: _BondVault.contract, event: "Withdrawn", logs: logs, sub: sub}, nil
}

// WatchWithdrawn is a free log subscription operation binding the contract event 0x646b493a0f5ee1f45d5144be6a81c91ac2a1f98ecbff3e5489c8d9a4fe96e8d8.
//
// Solidity: event Withdrawn(uint32 indexed orgId, address indexed to, uint256 amount)
func (_BondVault *BondVaultFilterer) WatchWithdrawn(opts *bind.WatchOpts, sink chan<- *BondVaultWithdrawn, orgId []uint32, to []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BondVault.contract.WatchLogs(opts, "Withdrawn", orgIdRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BondVaultWithdrawn)
				if err := _BondVault.contract.UnpackLog(event, "Withdrawn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdrawn is a log parse operation binding the contract event 0x646b493a0f5ee1f45d5144be6a81c91ac2a1f98ecbff3e5489c8d9a4fe96e8d8.
//
// Solidity: event Withdrawn(uint32 indexed orgId, address indexed to, uint256 amount)
func (_BondVault *BondVaultFilterer) ParseWithdrawn(log types.Log) (*BondVaultWithdrawn, error) {
	event := new(BondVaultWithdrawn)
	if err := _BondVault.contract.UnpackLog(event, "Withdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DevUSDMetaData contains all meta data concerning the DevUSD contract.
var DevUSDMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561000f575f5ffd5b50604051610b25380380610b2583398101604081905261002e91610131565b806040518060400160405280601a81526020017f446576656c6f706d656e742055534420286e6f2076616c7565290000000000008152506040518060400160405280600681526020016519195d9554d160d21b81525081600390816100939190610201565b5060046100a08282610201565b5050506001600160a01b0381166100d057604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b6100d9816100e0565b50506102bf565b600580546001600160a01b038381166001600160a01b0319831681179093556040519116919082907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0905f90a35050565b5f60208284031215610141575f5ffd5b81516001600160a01b0381168114610157575f5ffd5b9392505050565b634e487b7160e01b5f52604160045260245ffd5b600181811c9082168061018657607f821691505b6020821081036101a457634e487b7160e01b5f52602260045260245ffd5b50919050565b601f8211156101fc57828211156101fc57805f5260205f20601f840160051c60208510156101d557505f5b90810190601f840160051c035f5b818110156101f8575f838201556001016101e3565b5050505b505050565b81516001600160401b0381111561021a5761021a61015e565b61022e816102288454610172565b846101aa565b6020601f821160018114610260575f83156102495750848201515b5f19600385901b1c1916600184901b1784556102b8565b5f84815260208120601f198516915b8281101561028f578785015182556020948501946001909201910161026f565b50848210156102ac57868401515f19600387901b60f8161c191681555b505060018360011b0184555b5050505050565b610859806102cc5f395ff3fe608060405234801561000f575f5ffd5b50600436106100cb575f3560e01c806370a082311161008857806395d89b411161006357806395d89b41146101a4578063a9059cbb146101ac578063dd62ed3e146101bf578063f2fde38b146101f7575f5ffd5b806370a0823114610159578063715018a6146101815780638da5cb5b14610189575f5ffd5b806306fdde03146100cf578063095ea7b3146100ed57806318160ddd1461011057806323b872dd14610122578063313ce5671461013557806340c10f1914610144575b5f5ffd5b6100d761020a565b6040516100e491906106f2565b60405180910390f35b6101006100fb366004610742565b61029a565b60405190151581526020016100e4565b6002545b6040519081526020016100e4565b61010061013036600461076a565b6102b3565b604051600681526020016100e4565b610157610152366004610742565b6102d6565b005b6101146101673660046107a4565b6001600160a01b03165f9081526020819052604090205490565b6101576102ec565b6005546040516001600160a01b0390911681526020016100e4565b6100d76102ff565b6101006101ba366004610742565b61030e565b6101146101cd3660046107c4565b6001600160a01b039182165f90815260016020908152604080832093909416825291909152205490565b6101576102053660046107a4565b61031b565b606060038054610219906107f5565b80601f0160208091040260200160405190810160405280929190818152602001828054610245906107f5565b80156102905780601f1061026757610100808354040283529160200191610290565b820191905f5260205f20905b81548152906001019060200180831161027357829003601f168201915b5050505050905090565b5f336102a781858561035d565b60019150505b92915050565b5f336102c085828561036f565b6102cb8585856103eb565b506001949350505050565b6102de610448565b6102e88282610475565b5050565b6102f4610448565b6102fd5f6104a9565b565b606060048054610219906107f5565b5f336102a78185856103eb565b610323610448565b6001600160a01b03811661035157604051631e4fbdf760e01b81525f60048201526024015b60405180910390fd5b61035a816104a9565b50565b61036a83838360016104fa565b505050565b6001600160a01b038381165f908152600160209081526040808320938616835292905220545f198110156103e557818110156103d757604051637dc7a0d960e11b81526001600160a01b03841660048201526024810182905260448101839052606401610348565b6103e584848484035f6104fa565b50505050565b6001600160a01b03831661041457604051634b637e8f60e11b81525f6004820152602401610348565b6001600160a01b03821661043d5760405163ec442f0560e01b81525f6004820152602401610348565b61036a8383836105cc565b6005546001600160a01b031633146102fd5760405163118cdaa760e01b8152336004820152602401610348565b6001600160a01b03821661049e5760405163ec442f0560e01b81525f6004820152602401610348565b6102e85f83836105cc565b600580546001600160a01b038381166001600160a01b0319831681179093556040519116919082907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0905f90a35050565b6001600160a01b0384166105235760405163e602df0560e01b81525f6004820152602401610348565b6001600160a01b03831661054c57604051634a1406b160e11b81525f6004820152602401610348565b6001600160a01b038085165f90815260016020908152604080832093871683529290522082905580156103e557826001600160a01b0316846001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925846040516105be91815260200190565b60405180910390a350505050565b6001600160a01b0383166105f6578060025f8282546105eb919061082d565b909155506106669050565b6001600160a01b0383165f90815260208190526040902054818110156106485760405163391434e360e21b81526001600160a01b03851660048201526024810182905260448101839052606401610348565b6001600160a01b0384165f9081526020819052604090209082900390555b6001600160a01b038216610682576002805482900390556106a0565b6001600160a01b0382165f9081526020819052604090208054820190555b816001600160a01b0316836001600160a01b03167fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef836040516106e591815260200190565b60405180910390a3505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b80356001600160a01b038116811461073d575f5ffd5b919050565b5f5f60408385031215610753575f5ffd5b61075c83610727565b946020939093013593505050565b5f5f5f6060848603121561077c575f5ffd5b61078584610727565b925061079360208501610727565b929592945050506040919091013590565b5f602082840312156107b4575f5ffd5b6107bd82610727565b9392505050565b5f5f604083850312156107d5575f5ffd5b6107de83610727565b91506107ec60208401610727565b90509250929050565b600181811c9082168061080957607f821691505b60208210810361082757634e487b7160e01b5f52602260045260245ffd5b50919050565b808201808211156102ad57634e487b7160e01b5f52601160045260245ffdfea164736f6c6343000827000a",
}

// DevUSDABI is the input ABI used to generate the binding from.
// Deprecated: Use DevUSDMetaData.ABI instead.
var DevUSDABI = DevUSDMetaData.ABI

// DevUSDBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use DevUSDMetaData.Bin instead.
var DevUSDBin = DevUSDMetaData.Bin

// DeployDevUSD deploys a new Ethereum contract, binding an instance of DevUSD to it.
func DeployDevUSD(auth *bind.TransactOpts, backend bind.ContractBackend, owner common.Address) (common.Address, *types.Transaction, *DevUSD, error) {
	parsed, err := DevUSDMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(DevUSDBin), backend, owner)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &DevUSD{DevUSDCaller: DevUSDCaller{contract: contract}, DevUSDTransactor: DevUSDTransactor{contract: contract}, DevUSDFilterer: DevUSDFilterer{contract: contract}}, nil
}

// DevUSD is an auto generated Go binding around an Ethereum contract.
type DevUSD struct {
	DevUSDCaller     // Read-only binding to the contract
	DevUSDTransactor // Write-only binding to the contract
	DevUSDFilterer   // Log filterer for contract events
}

// DevUSDCaller is an auto generated read-only Go binding around an Ethereum contract.
type DevUSDCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DevUSDTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DevUSDTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DevUSDFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DevUSDFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DevUSDSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DevUSDSession struct {
	Contract     *DevUSD           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DevUSDCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DevUSDCallerSession struct {
	Contract *DevUSDCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// DevUSDTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DevUSDTransactorSession struct {
	Contract     *DevUSDTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DevUSDRaw is an auto generated low-level Go binding around an Ethereum contract.
type DevUSDRaw struct {
	Contract *DevUSD // Generic contract binding to access the raw methods on
}

// DevUSDCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DevUSDCallerRaw struct {
	Contract *DevUSDCaller // Generic read-only contract binding to access the raw methods on
}

// DevUSDTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DevUSDTransactorRaw struct {
	Contract *DevUSDTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDevUSD creates a new instance of DevUSD, bound to a specific deployed contract.
func NewDevUSD(address common.Address, backend bind.ContractBackend) (*DevUSD, error) {
	contract, err := bindDevUSD(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DevUSD{DevUSDCaller: DevUSDCaller{contract: contract}, DevUSDTransactor: DevUSDTransactor{contract: contract}, DevUSDFilterer: DevUSDFilterer{contract: contract}}, nil
}

// NewDevUSDCaller creates a new read-only instance of DevUSD, bound to a specific deployed contract.
func NewDevUSDCaller(address common.Address, caller bind.ContractCaller) (*DevUSDCaller, error) {
	contract, err := bindDevUSD(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DevUSDCaller{contract: contract}, nil
}

// NewDevUSDTransactor creates a new write-only instance of DevUSD, bound to a specific deployed contract.
func NewDevUSDTransactor(address common.Address, transactor bind.ContractTransactor) (*DevUSDTransactor, error) {
	contract, err := bindDevUSD(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DevUSDTransactor{contract: contract}, nil
}

// NewDevUSDFilterer creates a new log filterer instance of DevUSD, bound to a specific deployed contract.
func NewDevUSDFilterer(address common.Address, filterer bind.ContractFilterer) (*DevUSDFilterer, error) {
	contract, err := bindDevUSD(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DevUSDFilterer{contract: contract}, nil
}

// bindDevUSD binds a generic wrapper to an already deployed contract.
func bindDevUSD(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DevUSDMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DevUSD *DevUSDRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DevUSD.Contract.DevUSDCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DevUSD *DevUSDRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DevUSD.Contract.DevUSDTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DevUSD *DevUSDRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DevUSD.Contract.DevUSDTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DevUSD *DevUSDCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DevUSD.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DevUSD *DevUSDTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DevUSD.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DevUSD *DevUSDTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DevUSD.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_DevUSD *DevUSDCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DevUSD.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_DevUSD *DevUSDSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _DevUSD.Contract.Allowance(&_DevUSD.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_DevUSD *DevUSDCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _DevUSD.Contract.Allowance(&_DevUSD.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_DevUSD *DevUSDCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _DevUSD.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_DevUSD *DevUSDSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _DevUSD.Contract.BalanceOf(&_DevUSD.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_DevUSD *DevUSDCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _DevUSD.Contract.BalanceOf(&_DevUSD.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_DevUSD *DevUSDCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _DevUSD.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_DevUSD *DevUSDSession) Decimals() (uint8, error) {
	return _DevUSD.Contract.Decimals(&_DevUSD.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_DevUSD *DevUSDCallerSession) Decimals() (uint8, error) {
	return _DevUSD.Contract.Decimals(&_DevUSD.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_DevUSD *DevUSDCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _DevUSD.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_DevUSD *DevUSDSession) Name() (string, error) {
	return _DevUSD.Contract.Name(&_DevUSD.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_DevUSD *DevUSDCallerSession) Name() (string, error) {
	return _DevUSD.Contract.Name(&_DevUSD.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_DevUSD *DevUSDCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DevUSD.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_DevUSD *DevUSDSession) Owner() (common.Address, error) {
	return _DevUSD.Contract.Owner(&_DevUSD.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_DevUSD *DevUSDCallerSession) Owner() (common.Address, error) {
	return _DevUSD.Contract.Owner(&_DevUSD.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_DevUSD *DevUSDCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _DevUSD.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_DevUSD *DevUSDSession) Symbol() (string, error) {
	return _DevUSD.Contract.Symbol(&_DevUSD.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_DevUSD *DevUSDCallerSession) Symbol() (string, error) {
	return _DevUSD.Contract.Symbol(&_DevUSD.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_DevUSD *DevUSDCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _DevUSD.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_DevUSD *DevUSDSession) TotalSupply() (*big.Int, error) {
	return _DevUSD.Contract.TotalSupply(&_DevUSD.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_DevUSD *DevUSDCallerSession) TotalSupply() (*big.Int, error) {
	return _DevUSD.Contract.TotalSupply(&_DevUSD.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_DevUSD *DevUSDTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_DevUSD *DevUSDSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.Approve(&_DevUSD.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_DevUSD *DevUSDTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.Approve(&_DevUSD.TransactOpts, spender, value)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns()
func (_DevUSD *DevUSDTransactor) Mint(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DevUSD.contract.Transact(opts, "mint", to, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns()
func (_DevUSD *DevUSDSession) Mint(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.Mint(&_DevUSD.TransactOpts, to, amount)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 amount) returns()
func (_DevUSD *DevUSDTransactorSession) Mint(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.Mint(&_DevUSD.TransactOpts, to, amount)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_DevUSD *DevUSDTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DevUSD.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_DevUSD *DevUSDSession) RenounceOwnership() (*types.Transaction, error) {
	return _DevUSD.Contract.RenounceOwnership(&_DevUSD.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_DevUSD *DevUSDTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _DevUSD.Contract.RenounceOwnership(&_DevUSD.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_DevUSD *DevUSDTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_DevUSD *DevUSDSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.Transfer(&_DevUSD.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_DevUSD *DevUSDTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.Transfer(&_DevUSD.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_DevUSD *DevUSDTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_DevUSD *DevUSDSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.TransferFrom(&_DevUSD.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_DevUSD *DevUSDTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _DevUSD.Contract.TransferFrom(&_DevUSD.TransactOpts, from, to, value)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DevUSD *DevUSDTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _DevUSD.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DevUSD *DevUSDSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DevUSD.Contract.TransferOwnership(&_DevUSD.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_DevUSD *DevUSDTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _DevUSD.Contract.TransferOwnership(&_DevUSD.TransactOpts, newOwner)
}

// DevUSDApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the DevUSD contract.
type DevUSDApprovalIterator struct {
	Event *DevUSDApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DevUSDApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DevUSDApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DevUSDApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DevUSDApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DevUSDApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DevUSDApproval represents a Approval event raised by the DevUSD contract.
type DevUSDApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_DevUSD *DevUSDFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*DevUSDApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _DevUSD.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &DevUSDApprovalIterator{contract: _DevUSD.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_DevUSD *DevUSDFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *DevUSDApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _DevUSD.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DevUSDApproval)
				if err := _DevUSD.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_DevUSD *DevUSDFilterer) ParseApproval(log types.Log) (*DevUSDApproval, error) {
	event := new(DevUSDApproval)
	if err := _DevUSD.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DevUSDOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the DevUSD contract.
type DevUSDOwnershipTransferredIterator struct {
	Event *DevUSDOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DevUSDOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DevUSDOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DevUSDOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DevUSDOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DevUSDOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DevUSDOwnershipTransferred represents a OwnershipTransferred event raised by the DevUSD contract.
type DevUSDOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DevUSD *DevUSDFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*DevUSDOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DevUSD.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &DevUSDOwnershipTransferredIterator{contract: _DevUSD.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DevUSD *DevUSDFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *DevUSDOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _DevUSD.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DevUSDOwnershipTransferred)
				if err := _DevUSD.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_DevUSD *DevUSDFilterer) ParseOwnershipTransferred(log types.Log) (*DevUSDOwnershipTransferred, error) {
	event := new(DevUSDOwnershipTransferred)
	if err := _DevUSD.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DevUSDTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the DevUSD contract.
type DevUSDTransferIterator struct {
	Event *DevUSDTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *DevUSDTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DevUSDTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(DevUSDTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *DevUSDTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DevUSDTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DevUSDTransfer represents a Transfer event raised by the DevUSD contract.
type DevUSDTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_DevUSD *DevUSDFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*DevUSDTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _DevUSD.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &DevUSDTransferIterator{contract: _DevUSD.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_DevUSD *DevUSDFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *DevUSDTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _DevUSD.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DevUSDTransfer)
				if err := _DevUSD.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_DevUSD *DevUSDFilterer) ParseTransfer(log types.Log) (*DevUSDTransfer, error) {
	event := new(DevUSDTransfer)
	if err := _DevUSD.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IERC20MetadataMetaData contains all meta data concerning the IERC20Metadata contract.
var IERC20MetadataMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IERC20MetadataABI is the input ABI used to generate the binding from.
// Deprecated: Use IERC20MetadataMetaData.ABI instead.
var IERC20MetadataABI = IERC20MetadataMetaData.ABI

// IERC20Metadata is an auto generated Go binding around an Ethereum contract.
type IERC20Metadata struct {
	IERC20MetadataCaller     // Read-only binding to the contract
	IERC20MetadataTransactor // Write-only binding to the contract
	IERC20MetadataFilterer   // Log filterer for contract events
}

// IERC20MetadataCaller is an auto generated read-only Go binding around an Ethereum contract.
type IERC20MetadataCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC20MetadataTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IERC20MetadataTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC20MetadataFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IERC20MetadataFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC20MetadataSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IERC20MetadataSession struct {
	Contract     *IERC20Metadata   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IERC20MetadataCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IERC20MetadataCallerSession struct {
	Contract *IERC20MetadataCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// IERC20MetadataTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IERC20MetadataTransactorSession struct {
	Contract     *IERC20MetadataTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// IERC20MetadataRaw is an auto generated low-level Go binding around an Ethereum contract.
type IERC20MetadataRaw struct {
	Contract *IERC20Metadata // Generic contract binding to access the raw methods on
}

// IERC20MetadataCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IERC20MetadataCallerRaw struct {
	Contract *IERC20MetadataCaller // Generic read-only contract binding to access the raw methods on
}

// IERC20MetadataTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IERC20MetadataTransactorRaw struct {
	Contract *IERC20MetadataTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIERC20Metadata creates a new instance of IERC20Metadata, bound to a specific deployed contract.
func NewIERC20Metadata(address common.Address, backend bind.ContractBackend) (*IERC20Metadata, error) {
	contract, err := bindIERC20Metadata(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IERC20Metadata{IERC20MetadataCaller: IERC20MetadataCaller{contract: contract}, IERC20MetadataTransactor: IERC20MetadataTransactor{contract: contract}, IERC20MetadataFilterer: IERC20MetadataFilterer{contract: contract}}, nil
}

// NewIERC20MetadataCaller creates a new read-only instance of IERC20Metadata, bound to a specific deployed contract.
func NewIERC20MetadataCaller(address common.Address, caller bind.ContractCaller) (*IERC20MetadataCaller, error) {
	contract, err := bindIERC20Metadata(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IERC20MetadataCaller{contract: contract}, nil
}

// NewIERC20MetadataTransactor creates a new write-only instance of IERC20Metadata, bound to a specific deployed contract.
func NewIERC20MetadataTransactor(address common.Address, transactor bind.ContractTransactor) (*IERC20MetadataTransactor, error) {
	contract, err := bindIERC20Metadata(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IERC20MetadataTransactor{contract: contract}, nil
}

// NewIERC20MetadataFilterer creates a new log filterer instance of IERC20Metadata, bound to a specific deployed contract.
func NewIERC20MetadataFilterer(address common.Address, filterer bind.ContractFilterer) (*IERC20MetadataFilterer, error) {
	contract, err := bindIERC20Metadata(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IERC20MetadataFilterer{contract: contract}, nil
}

// bindIERC20Metadata binds a generic wrapper to an already deployed contract.
func bindIERC20Metadata(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IERC20MetadataMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IERC20Metadata *IERC20MetadataRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IERC20Metadata.Contract.IERC20MetadataCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IERC20Metadata *IERC20MetadataRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.IERC20MetadataTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IERC20Metadata *IERC20MetadataRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.IERC20MetadataTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IERC20Metadata *IERC20MetadataCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IERC20Metadata.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IERC20Metadata *IERC20MetadataTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IERC20Metadata *IERC20MetadataTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_IERC20Metadata *IERC20MetadataCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IERC20Metadata.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_IERC20Metadata *IERC20MetadataSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _IERC20Metadata.Contract.Allowance(&_IERC20Metadata.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_IERC20Metadata *IERC20MetadataCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _IERC20Metadata.Contract.Allowance(&_IERC20Metadata.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_IERC20Metadata *IERC20MetadataCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IERC20Metadata.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_IERC20Metadata *IERC20MetadataSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _IERC20Metadata.Contract.BalanceOf(&_IERC20Metadata.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_IERC20Metadata *IERC20MetadataCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _IERC20Metadata.Contract.BalanceOf(&_IERC20Metadata.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_IERC20Metadata *IERC20MetadataCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _IERC20Metadata.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_IERC20Metadata *IERC20MetadataSession) Decimals() (uint8, error) {
	return _IERC20Metadata.Contract.Decimals(&_IERC20Metadata.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_IERC20Metadata *IERC20MetadataCallerSession) Decimals() (uint8, error) {
	return _IERC20Metadata.Contract.Decimals(&_IERC20Metadata.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_IERC20Metadata *IERC20MetadataCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _IERC20Metadata.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_IERC20Metadata *IERC20MetadataSession) Name() (string, error) {
	return _IERC20Metadata.Contract.Name(&_IERC20Metadata.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_IERC20Metadata *IERC20MetadataCallerSession) Name() (string, error) {
	return _IERC20Metadata.Contract.Name(&_IERC20Metadata.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_IERC20Metadata *IERC20MetadataCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _IERC20Metadata.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_IERC20Metadata *IERC20MetadataSession) Symbol() (string, error) {
	return _IERC20Metadata.Contract.Symbol(&_IERC20Metadata.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_IERC20Metadata *IERC20MetadataCallerSession) Symbol() (string, error) {
	return _IERC20Metadata.Contract.Symbol(&_IERC20Metadata.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_IERC20Metadata *IERC20MetadataCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IERC20Metadata.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_IERC20Metadata *IERC20MetadataSession) TotalSupply() (*big.Int, error) {
	return _IERC20Metadata.Contract.TotalSupply(&_IERC20Metadata.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_IERC20Metadata *IERC20MetadataCallerSession) TotalSupply() (*big.Int, error) {
	return _IERC20Metadata.Contract.TotalSupply(&_IERC20Metadata.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.Approve(&_IERC20Metadata.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.Approve(&_IERC20Metadata.TransactOpts, spender, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.Transfer(&_IERC20Metadata.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.Transfer(&_IERC20Metadata.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.TransferFrom(&_IERC20Metadata.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_IERC20Metadata *IERC20MetadataTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _IERC20Metadata.Contract.TransferFrom(&_IERC20Metadata.TransactOpts, from, to, value)
}

// IERC20MetadataApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the IERC20Metadata contract.
type IERC20MetadataApprovalIterator struct {
	Event *IERC20MetadataApproval // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *IERC20MetadataApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IERC20MetadataApproval)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(IERC20MetadataApproval)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *IERC20MetadataApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IERC20MetadataApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IERC20MetadataApproval represents a Approval event raised by the IERC20Metadata contract.
type IERC20MetadataApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_IERC20Metadata *IERC20MetadataFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*IERC20MetadataApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _IERC20Metadata.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &IERC20MetadataApprovalIterator{contract: _IERC20Metadata.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_IERC20Metadata *IERC20MetadataFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *IERC20MetadataApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _IERC20Metadata.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IERC20MetadataApproval)
				if err := _IERC20Metadata.contract.UnpackLog(event, "Approval", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_IERC20Metadata *IERC20MetadataFilterer) ParseApproval(log types.Log) (*IERC20MetadataApproval, error) {
	event := new(IERC20MetadataApproval)
	if err := _IERC20Metadata.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IERC20MetadataTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the IERC20Metadata contract.
type IERC20MetadataTransferIterator struct {
	Event *IERC20MetadataTransfer // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *IERC20MetadataTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IERC20MetadataTransfer)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(IERC20MetadataTransfer)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *IERC20MetadataTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IERC20MetadataTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IERC20MetadataTransfer represents a Transfer event raised by the IERC20Metadata contract.
type IERC20MetadataTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_IERC20Metadata *IERC20MetadataFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*IERC20MetadataTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _IERC20Metadata.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &IERC20MetadataTransferIterator{contract: _IERC20Metadata.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_IERC20Metadata *IERC20MetadataFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *IERC20MetadataTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _IERC20Metadata.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IERC20MetadataTransfer)
				if err := _IERC20Metadata.contract.UnpackLog(event, "Transfer", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_IERC20Metadata *IERC20MetadataFilterer) ParseTransfer(log types.Log) (*IERC20MetadataTransfer, error) {
	event := new(IERC20MetadataTransfer)
	if err := _IERC20Metadata.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LabDrawMetaData contains all meta data concerning the LabDraw contract.
var LabDrawMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"drawBlock\",\"type\":\"uint256\"}],\"name\":\"DrawNotReady\",\"type\":\"error\"}]",
	Bin: "0x602c6032600b8282823980515f1a607314602657634e487b7160e01b5f525f60045260245ffd5b305f52607381538281f3fe730000000000000000000000000000000000000000301460806040525f5ffdfea164736f6c6343000827000a",
}

// LabDrawABI is the input ABI used to generate the binding from.
// Deprecated: Use LabDrawMetaData.ABI instead.
var LabDrawABI = LabDrawMetaData.ABI

// LabDrawBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use LabDrawMetaData.Bin instead.
var LabDrawBin = LabDrawMetaData.Bin

// DeployLabDraw deploys a new Ethereum contract, binding an instance of LabDraw to it.
func DeployLabDraw(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *LabDraw, error) {
	parsed, err := LabDrawMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(LabDrawBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &LabDraw{LabDrawCaller: LabDrawCaller{contract: contract}, LabDrawTransactor: LabDrawTransactor{contract: contract}, LabDrawFilterer: LabDrawFilterer{contract: contract}}, nil
}

// LabDraw is an auto generated Go binding around an Ethereum contract.
type LabDraw struct {
	LabDrawCaller     // Read-only binding to the contract
	LabDrawTransactor // Write-only binding to the contract
	LabDrawFilterer   // Log filterer for contract events
}

// LabDrawCaller is an auto generated read-only Go binding around an Ethereum contract.
type LabDrawCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LabDrawTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LabDrawTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LabDrawFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LabDrawFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LabDrawSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LabDrawSession struct {
	Contract     *LabDraw          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LabDrawCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LabDrawCallerSession struct {
	Contract *LabDrawCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// LabDrawTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LabDrawTransactorSession struct {
	Contract     *LabDrawTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// LabDrawRaw is an auto generated low-level Go binding around an Ethereum contract.
type LabDrawRaw struct {
	Contract *LabDraw // Generic contract binding to access the raw methods on
}

// LabDrawCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LabDrawCallerRaw struct {
	Contract *LabDrawCaller // Generic read-only contract binding to access the raw methods on
}

// LabDrawTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LabDrawTransactorRaw struct {
	Contract *LabDrawTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLabDraw creates a new instance of LabDraw, bound to a specific deployed contract.
func NewLabDraw(address common.Address, backend bind.ContractBackend) (*LabDraw, error) {
	contract, err := bindLabDraw(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &LabDraw{LabDrawCaller: LabDrawCaller{contract: contract}, LabDrawTransactor: LabDrawTransactor{contract: contract}, LabDrawFilterer: LabDrawFilterer{contract: contract}}, nil
}

// NewLabDrawCaller creates a new read-only instance of LabDraw, bound to a specific deployed contract.
func NewLabDrawCaller(address common.Address, caller bind.ContractCaller) (*LabDrawCaller, error) {
	contract, err := bindLabDraw(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LabDrawCaller{contract: contract}, nil
}

// NewLabDrawTransactor creates a new write-only instance of LabDraw, bound to a specific deployed contract.
func NewLabDrawTransactor(address common.Address, transactor bind.ContractTransactor) (*LabDrawTransactor, error) {
	contract, err := bindLabDraw(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LabDrawTransactor{contract: contract}, nil
}

// NewLabDrawFilterer creates a new log filterer instance of LabDraw, bound to a specific deployed contract.
func NewLabDrawFilterer(address common.Address, filterer bind.ContractFilterer) (*LabDrawFilterer, error) {
	contract, err := bindLabDraw(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LabDrawFilterer{contract: contract}, nil
}

// bindLabDraw binds a generic wrapper to an already deployed contract.
func bindLabDraw(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LabDrawMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LabDraw *LabDrawRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LabDraw.Contract.LabDrawCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LabDraw *LabDrawRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LabDraw.Contract.LabDrawTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LabDraw *LabDrawRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LabDraw.Contract.LabDrawTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LabDraw *LabDrawCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LabDraw.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LabDraw *LabDrawTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LabDraw.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LabDraw *LabDrawTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LabDraw.Contract.contract.Transact(opts, method, params...)
}

// MemberRegistryMetaData contains all meta data concerning the MemberRegistry contract.
var MemberRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"terms\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"AlreadyJoined\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOrg\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"NotAWorker\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotInvited\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"expected\",\"type\":\"bytes32\"}],\"name\":\"TermsMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TooManyLabs\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"UnknownOrg\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"WorkerElsewhere\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"OrgAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"OrgAdminProposed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"role\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"OrgAdmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"OrgCredentialSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"termsHash\",\"type\":\"bytes32\"}],\"name\":\"OrgJoined\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"}],\"name\":\"OrgSuspended\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"}],\"name\":\"OrgVolumeSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"termsHash\",\"type\":\"bytes32\"}],\"name\":\"TermsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerInviteCancelled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerInvited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerJoined\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerRemoved\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_LABS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"acceptAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"acceptInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"adminOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"role\",\"type\":\"uint8\"},{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"admitOrg\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"cancelInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"facilityOf\",\"outputs\":[{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"getOrg\",\"outputs\":[{\"components\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"role\",\"type\":\"uint8\"},{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pendingAdmin\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"acceptedTerms\",\"type\":\"bytes32\"}],\"internalType\":\"structMemberRegistry.Org\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"getWorker\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"internalType\":\"structMemberRegistry.Worker\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"inviteWorker\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"invited\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"isActive\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"terms\",\"type\":\"bytes32\"}],\"name\":\"joinNetwork\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"labs\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"monthlyDosesOf\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"orgCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"orgOfWorker\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"proposeAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"removeWorker\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"resetAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"roleOf\",\"outputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"setCredential\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"}],\"name\":\"setMonthlyDoses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"}],\"name\":\"setSuspended\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"terms\",\"type\":\"bytes32\"}],\"name\":\"setTerms\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"termsHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561000f575f5ffd5b5060405161196238038061196283398101604081905261002e91610131565b816001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b610065816100c6565b505f8190036100875760405163140b901b60e01b815260040160405180910390fd5b60028190556040518181527feeb9923900baee623fabb2ce3d390bcd26e33f69b0d82f5ee3a733c0d0ce62159060200160405180910390a15050610168565b600180546001600160a01b03191690556100df816100e2565b50565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f5f60408385031215610142575f5ffd5b82516001600160a01b0381168114610158575f5ffd5b6020939093015192949293505050565b6117ed806101755f395ff3fe608060405234801561000f575f5ffd5b50600436106101dc575f3560e01c80638cbca6fb11610109578063c160b5151161009e578063df601ab81161006e578063df601ab814610547578063e30c39781461055a578063f2fde38b1461056b578063fe0ff2a91461057e575f5ffd5b8063c160b515146104dc578063c4e2509b14610511578063c4f987a514610524578063d810669014610537575f5ffd5b80639e27129e116100d95780639e27129e1461040e578063af2ab14f1461043b578063b311d9fd1461044e578063c011b1c314610457575f5ffd5b80638cbca6fb146103c55780638da5cb5b146103d85780638f5aa660146103e857806399533bd6146103fb575f5ffd5b80635da54d741161017f578063715018a61161014f578063715018a61461036557806379ba50971461036d578063819e001a146103755780638964ac3f146103af575f5ffd5b80635da54d74146102fc5780635e19b3051461031c5780635f600d611461033f5780635fd31c9a14610352575f5ffd5b8063109a5ec5116101ba578063109a5ec5146102ac5780631c698b04146102c157806333b2cee0146102d457806340f14135146102e9575f5ffd5b806305b08a98146101e05780630945c04e1461020d5780630dc26ad11461025f575b5f5ffd5b6101f36101ee36600461148a565b610591565b60405163ffffffff90911681526020015b60405180910390f35b61024661021b3660046114b6565b63ffffffff165f90815260056020526040902060010154600160a01b900467ffffffffffffffff1690565b60405167ffffffffffffffff9091168152602001610204565b61029461026d3660046114b6565b63ffffffff165f90815260056020526040902054630100000090046001600160a01b031690565b6040516001600160a01b039091168152602001610204565b6102bf6102ba3660046114e6565b6105ef565b005b6102bf6102cf366004611517565b6106bb565b6102dc610768565b604051610204919061153f565b6102bf6102f73660046114b6565b6107e9565b61030f61030a3660046114b6565b610896565b60405161020491906115bf565b61032f61032a3660046114b6565b6109c6565b6040519015158152602001610204565b6102bf61034d36600461164b565b6109fc565b6101f3610360366004611673565b610af5565b6102bf610d75565b6102bf610d96565b6103a26103833660046114b6565b63ffffffff165f90815260056020526040902054610100900460ff1690565b60405161020491906116d5565b6103b7604081565b604051908152602001610204565b6102bf6103d33660046114b6565b610dda565b5f546001600160a01b0316610294565b6102bf6103f63660046116e9565b610ee3565b6102bf61040936600461164b565b610f47565b61032f61041c366004611517565b600760209081525f928352604080842090915290825290205460ff1681565b6102bf610449366004611700565b610fb6565b6103b760025481565b6104b961046536600461148a565b604080518082019091525f8082526020820152506001600160a01b03165f9081526006602090815260409182902082518084019093525463ffffffff81168352640100000000900460ff1615159082015290565b60408051825163ffffffff16815260209283015115159281019290925201610204565b6105046104ea3660046114b6565b63ffffffff165f9081526005602052604090205460ff1690565b6040516102049190611739565b6102bf61051f366004611517565b61101a565b6102bf61053236600461148a565b6110c8565b6003546101f39063ffffffff1681565b6102bf610555366004611517565b6111cc565b6001546001600160a01b0316610294565b6102bf61057936600461148a565b611276565b6102bf61058c366004611517565b6112e6565b6001600160a01b0381165f9081526006602052604081208054640100000000900460ff166105e257604051639059e05560e01b81526001600160a01b03841660048201526024015b60405180910390fd5b5463ffffffff1692915050565b6105f761138d565b5f610601836113bb565b6001810154909150600160a01b900467ffffffffffffffff16158061062e575067ffffffffffffffff8216155b1561064c5760405163140b901b60e01b815260040160405180910390fd5b60018101805467ffffffffffffffff60a01b1916600160a01b67ffffffffffffffff85169081029190911790915560405190815263ffffffff8416907f5e058a460ee747b623e010cafd3cd11d43c021000a7db512ba1854f675f409ce906020015b60405180910390a2505050565b6106c361138d565b6001600160a01b0381166106ea5760405163140b901b60e01b815260040160405180910390fd5b5f6106f4836113bb565b80546301000000600160b81b03191663010000006001600160a01b0385169081029190911782556001820180546001600160a01b031916905560405190815290915063ffffffff8416907f15b2ae2f8d0f03424641507facec8ee23c7c44cd5325d321072f9a109541fe96906020016106ae565b606060048054806020026020016040519081016040528092919081815260200182805480156107df57602002820191905f5260205f20905f905b82829054906101000a900463ffffffff1663ffffffff16815260200190600401906020826003010492830192600103820291508084116107a25790505b5050505050905090565b5f6107f3826113bb565b60018101549091506001600160a01b0316331461082757813360405163621ad61d60e01b81526004016105d9929190611747565b80546301000000600160b81b03191633630100000081029190911782556001820180546001600160a01b031916905560405190815263ffffffff8316907f15b2ae2f8d0f03424641507facec8ee23c7c44cd5325d321072f9a109541fe96906020015b60405180910390a25050565b6108dc604080516101008101909152805f81526020015f81525f6020820181905260408201819052606082018190526080820181905260a0820181905260c09091015290565b63ffffffff82165f908152600560208190526040918290208251610100810190935280549091839160ff169081111561091757610917611587565b600581111561092857610928611587565b81528154602090910190610100900460ff16600481111561094b5761094b611587565b600481111561095c5761095c611587565b8152815462010000810460ff1615156020830152630100000090046001600160a01b03908116604083015260018301549081166060830152600160a01b900467ffffffffffffffff166080820152600282015460a082015260039091015460c09091015292915050565b63ffffffff81165f9081526005602052604081206003810154158015906109f55750805462010000900460ff16155b9392505050565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b03163314610a4657803360405163621ad61d60e01b81526004016105d9929190611747565b6002548214610a6e57600254604051630ca6808b60e31b81526004016105d991815260200190565b63ffffffff83165f908152600560205260409020600381015415610aad5760405163418820b160e01b815263ffffffff851660048201526024016105d9565b6003810183905560405183815263ffffffff8516907f14200fa47df6b827e8323f10a8778f0b8142fd1549927afffa2f1d68db4ebdb49060200160405180910390a250505050565b5f610afe61138d565b5f6005876005811115610b1357610b13611587565b141590505f876005811115610b2a57610b2a611587565b1480610b3d57506001600160a01b038516155b80610b46575082155b80610b7957505f866004811115610b5f57610b5f611587565b14156003886005811115610b7557610b75611587565b1414155b80610b92575080151567ffffffffffffffff8516151514155b15610bb05760405163140b901b60e01b815260040160405180910390fd5b600380545f90610bc59063ffffffff16611766565b825463ffffffff8083166101009490940a848102910219909116179092555f9081526005602081905260409091208054929450918991839160ff1916906001908490811115610c1657610c16611587565b021790555080548790829061ff001916610100836004811115610c3b57610c3b611587565b021790555080546301000000600160b81b03191663010000006001600160a01b0388160217815560018101805467ffffffffffffffff60a01b1916600160a01b67ffffffffffffffff881602179055600281018490556005886005811115610ca557610ca5611587565b03610d2457600454603f1901610cce576040516307d673a760e41b815260040160405180910390fd5b600480546001810182555f8290527f8a35acfbc15ff81a39ae7d344fd709f28e8600b4aa8c65c6b64bfe7fe36bd19b6008820401805460079092169092026101000a63ffffffff81810219909216918616021790555b8263ffffffff167f74c4ccee3b750d9d2083d9d0d4a9a3a0d4a0b3fe91d6dda841fc5770940f76418989898989604051610d62959493929190611796565b60405180910390a2505095945050505050565b610d7d61138d565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b03168114610dce5760405163118cdaa760e01b81526001600160a01b03821660048201526024016105d9565b610dd781611411565b50565b63ffffffff81165f90815260076020908152604080832033845290915290205460ff16610e1e578033604051630ab270e760e11b81526004016105d9929190611747565b335f908152600660205260409020805463ffffffff1615801590610e4c5750805463ffffffff838116911614155b15610e7b57805460405163c9a4ec4d60e01b815233600482015263ffffffff90911660248201526044016105d9565b63ffffffff82165f818152600760209081526040808320338085529252808320805460ff19169055845464ffffffffff19168417640100000000178555519092917f7f28e03a8935c9481e3dbb7dc7ce99db15c2dc3c722175283ce509de9c68c61091a35050565b610eeb61138d565b5f819003610f0c5760405163140b901b60e01b815260040160405180910390fd5b60028190556040518181527feeb9923900baee623fabb2ce3d390bcd26e33f69b0d82f5ee3a733c0d0ce62159060200160405180910390a150565b610f4f61138d565b5f819003610f705760405163140b901b60e01b815260040160405180910390fd5b80610f7a836113bb565b6002015560405181815263ffffffff8316907f5ed08cc21e1ab9461f19b14288903bbdce74f9074e132d754dc57632fa1e529e9060200161088a565b610fbe61138d565b80610fc8836113bb565b8054911515620100000262ff000019909216919091179055604051811515815263ffffffff8316907f89c3d037657b5762013749e82b57a496758e6d42f4131d3a39bfe7da8ec6935a9060200161088a565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b0316331461106457803360405163621ad61d60e01b81526004016105d9929190611747565b63ffffffff83165f8181526005602090815260409182902060010180546001600160a01b0319166001600160a01b03871690811790915591519182527f9bd38ce563877d74223d0522bbe9e6be39b9899f3996d16e1258b28a68b1fe6991016106ae565b6001600160a01b0381165f9081526006602052604081205463ffffffff169081900361111257604051639059e05560e01b81526001600160a01b03831660048201526024016105d9565b63ffffffff81165f90815260056020526040902054630100000090046001600160a01b0316331461115a57803360405163621ad61d60e01b81526004016105d9929190611747565b6001600160a01b0382165f818152600660209081526040808320805464ff000000001916905563ffffffff851680845260078352818420858552909252808320805460ff191690555190917f9b6e5e2508ec1d0385da792e9f7cbbe58240c68ab92eacb23efee15de0f1e89591a35050565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b0316331461121657803360405163621ad61d60e01b81526004016105d9929190611747565b63ffffffff83165f8181526007602090815260408083206001600160a01b0387168085529252808320805460ff19166001179055519092917f259080047062cfa8965d298e5c4e548031004f9df0e0db7d1aab5f63b05ebf8191a3505050565b61127e61138d565b600180546001600160a01b0383166001600160a01b031990911681179091556112ae5f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b0316331461133057803360405163621ad61d60e01b81526004016105d9929190611747565b63ffffffff83165f8181526007602090815260408083206001600160a01b0387168085529252808320805460ff19169055519092917f454ac154ba7e56ec5781e7eb251718f831bfad5d7e93c583ce934006343e5dc991a3505050565b5f546001600160a01b031633146113b95760405163118cdaa760e01b81523360048201526024016105d9565b565b63ffffffff81165f90815260056020526040812090815460ff1660058111156113e6576113e6611587565b0361140c57604051633d579d0560e01b815263ffffffff831660048201526024016105d9565b919050565b600180546001600160a01b0319169055610dd7815f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b80356001600160a01b038116811461140c575f5ffd5b5f6020828403121561149a575f5ffd5b6109f582611474565b803563ffffffff8116811461140c575f5ffd5b5f602082840312156114c6575f5ffd5b6109f5826114a3565b803567ffffffffffffffff8116811461140c575f5ffd5b5f5f604083850312156114f7575f5ffd5b611500836114a3565b915061150e602084016114cf565b90509250929050565b5f5f60408385031215611528575f5ffd5b611531836114a3565b915061150e60208401611474565b602080825282518282018190525f918401906040840190835b8181101561157c57835163ffffffff16835260209384019390920191600101611558565b509095945050505050565b634e487b7160e01b5f52602160045260245ffd5b600681106115ab576115ab611587565b9052565b600581106115ab576115ab611587565b5f610100820190506115d282845161159b565b60208301516115e460208401826115af565b5060408301511515604083015260018060a01b03606084015116606083015260018060a01b03608084015116608083015260a083015161163060a084018267ffffffffffffffff169052565b5060c083015160c083015260e083015160e083015292915050565b5f5f6040838503121561165c575f5ffd5b611665836114a3565b946020939093013593505050565b5f5f5f5f5f60a08688031215611687575f5ffd5b853560068110611695575f5ffd5b94506020860135600581106116a8575f5ffd5b93506116b660408701611474565b92506116c4606087016114cf565b949793965091946080013592915050565b602081016116e382846115af565b92915050565b5f602082840312156116f9575f5ffd5b5035919050565b5f5f60408385031215611711575f5ffd5b61171a836114a3565b91506020830135801515811461172e575f5ffd5b809150509250929050565b602081016116e3828461159b565b63ffffffff9290921682526001600160a01b0316602082015260400190565b5f63ffffffff821663ffffffff810361178d57634e487b7160e01b5f52601160045260245ffd5b60010192915050565b60a081016117a4828861159b565b6117b160208301876115af565b6001600160a01b0394909416604082015267ffffffffffffffff9290921660608301526080909101529291505056fea164736f6c6343000827000a",
}

// MemberRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use MemberRegistryMetaData.ABI instead.
var MemberRegistryABI = MemberRegistryMetaData.ABI

// MemberRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use MemberRegistryMetaData.Bin instead.
var MemberRegistryBin = MemberRegistryMetaData.Bin

// DeployMemberRegistry deploys a new Ethereum contract, binding an instance of MemberRegistry to it.
func DeployMemberRegistry(auth *bind.TransactOpts, backend bind.ContractBackend, governance common.Address, terms [32]byte) (common.Address, *types.Transaction, *MemberRegistry, error) {
	parsed, err := MemberRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(MemberRegistryBin), backend, governance, terms)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &MemberRegistry{MemberRegistryCaller: MemberRegistryCaller{contract: contract}, MemberRegistryTransactor: MemberRegistryTransactor{contract: contract}, MemberRegistryFilterer: MemberRegistryFilterer{contract: contract}}, nil
}

// MemberRegistry is an auto generated Go binding around an Ethereum contract.
type MemberRegistry struct {
	MemberRegistryCaller     // Read-only binding to the contract
	MemberRegistryTransactor // Write-only binding to the contract
	MemberRegistryFilterer   // Log filterer for contract events
}

// MemberRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type MemberRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MemberRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MemberRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MemberRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MemberRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MemberRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MemberRegistrySession struct {
	Contract     *MemberRegistry   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MemberRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MemberRegistryCallerSession struct {
	Contract *MemberRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// MemberRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MemberRegistryTransactorSession struct {
	Contract     *MemberRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// MemberRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type MemberRegistryRaw struct {
	Contract *MemberRegistry // Generic contract binding to access the raw methods on
}

// MemberRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MemberRegistryCallerRaw struct {
	Contract *MemberRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// MemberRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MemberRegistryTransactorRaw struct {
	Contract *MemberRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMemberRegistry creates a new instance of MemberRegistry, bound to a specific deployed contract.
func NewMemberRegistry(address common.Address, backend bind.ContractBackend) (*MemberRegistry, error) {
	contract, err := bindMemberRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MemberRegistry{MemberRegistryCaller: MemberRegistryCaller{contract: contract}, MemberRegistryTransactor: MemberRegistryTransactor{contract: contract}, MemberRegistryFilterer: MemberRegistryFilterer{contract: contract}}, nil
}

// NewMemberRegistryCaller creates a new read-only instance of MemberRegistry, bound to a specific deployed contract.
func NewMemberRegistryCaller(address common.Address, caller bind.ContractCaller) (*MemberRegistryCaller, error) {
	contract, err := bindMemberRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryCaller{contract: contract}, nil
}

// NewMemberRegistryTransactor creates a new write-only instance of MemberRegistry, bound to a specific deployed contract.
func NewMemberRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*MemberRegistryTransactor, error) {
	contract, err := bindMemberRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryTransactor{contract: contract}, nil
}

// NewMemberRegistryFilterer creates a new log filterer instance of MemberRegistry, bound to a specific deployed contract.
func NewMemberRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*MemberRegistryFilterer, error) {
	contract, err := bindMemberRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryFilterer{contract: contract}, nil
}

// bindMemberRegistry binds a generic wrapper to an already deployed contract.
func bindMemberRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MemberRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MemberRegistry *MemberRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MemberRegistry.Contract.MemberRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MemberRegistry *MemberRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MemberRegistry.Contract.MemberRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MemberRegistry *MemberRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MemberRegistry.Contract.MemberRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MemberRegistry *MemberRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MemberRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MemberRegistry *MemberRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MemberRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MemberRegistry *MemberRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MemberRegistry.Contract.contract.Transact(opts, method, params...)
}

// MAXLABS is a free data retrieval call binding the contract method 0x8964ac3f.
//
// Solidity: function MAX_LABS() view returns(uint256)
func (_MemberRegistry *MemberRegistryCaller) MAXLABS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "MAX_LABS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXLABS is a free data retrieval call binding the contract method 0x8964ac3f.
//
// Solidity: function MAX_LABS() view returns(uint256)
func (_MemberRegistry *MemberRegistrySession) MAXLABS() (*big.Int, error) {
	return _MemberRegistry.Contract.MAXLABS(&_MemberRegistry.CallOpts)
}

// MAXLABS is a free data retrieval call binding the contract method 0x8964ac3f.
//
// Solidity: function MAX_LABS() view returns(uint256)
func (_MemberRegistry *MemberRegistryCallerSession) MAXLABS() (*big.Int, error) {
	return _MemberRegistry.Contract.MAXLABS(&_MemberRegistry.CallOpts)
}

// AdminOf is a free data retrieval call binding the contract method 0x0dc26ad1.
//
// Solidity: function adminOf(uint32 orgId) view returns(address)
func (_MemberRegistry *MemberRegistryCaller) AdminOf(opts *bind.CallOpts, orgId uint32) (common.Address, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "adminOf", orgId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AdminOf is a free data retrieval call binding the contract method 0x0dc26ad1.
//
// Solidity: function adminOf(uint32 orgId) view returns(address)
func (_MemberRegistry *MemberRegistrySession) AdminOf(orgId uint32) (common.Address, error) {
	return _MemberRegistry.Contract.AdminOf(&_MemberRegistry.CallOpts, orgId)
}

// AdminOf is a free data retrieval call binding the contract method 0x0dc26ad1.
//
// Solidity: function adminOf(uint32 orgId) view returns(address)
func (_MemberRegistry *MemberRegistryCallerSession) AdminOf(orgId uint32) (common.Address, error) {
	return _MemberRegistry.Contract.AdminOf(&_MemberRegistry.CallOpts, orgId)
}

// FacilityOf is a free data retrieval call binding the contract method 0x819e001a.
//
// Solidity: function facilityOf(uint32 orgId) view returns(uint8)
func (_MemberRegistry *MemberRegistryCaller) FacilityOf(opts *bind.CallOpts, orgId uint32) (uint8, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "facilityOf", orgId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// FacilityOf is a free data retrieval call binding the contract method 0x819e001a.
//
// Solidity: function facilityOf(uint32 orgId) view returns(uint8)
func (_MemberRegistry *MemberRegistrySession) FacilityOf(orgId uint32) (uint8, error) {
	return _MemberRegistry.Contract.FacilityOf(&_MemberRegistry.CallOpts, orgId)
}

// FacilityOf is a free data retrieval call binding the contract method 0x819e001a.
//
// Solidity: function facilityOf(uint32 orgId) view returns(uint8)
func (_MemberRegistry *MemberRegistryCallerSession) FacilityOf(orgId uint32) (uint8, error) {
	return _MemberRegistry.Contract.FacilityOf(&_MemberRegistry.CallOpts, orgId)
}

// GetOrg is a free data retrieval call binding the contract method 0x5da54d74.
//
// Solidity: function getOrg(uint32 orgId) view returns((uint8,uint8,bool,address,address,uint64,bytes32,bytes32))
func (_MemberRegistry *MemberRegistryCaller) GetOrg(opts *bind.CallOpts, orgId uint32) (MemberRegistryOrg, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "getOrg", orgId)

	if err != nil {
		return *new(MemberRegistryOrg), err
	}

	out0 := *abi.ConvertType(out[0], new(MemberRegistryOrg)).(*MemberRegistryOrg)

	return out0, err

}

// GetOrg is a free data retrieval call binding the contract method 0x5da54d74.
//
// Solidity: function getOrg(uint32 orgId) view returns((uint8,uint8,bool,address,address,uint64,bytes32,bytes32))
func (_MemberRegistry *MemberRegistrySession) GetOrg(orgId uint32) (MemberRegistryOrg, error) {
	return _MemberRegistry.Contract.GetOrg(&_MemberRegistry.CallOpts, orgId)
}

// GetOrg is a free data retrieval call binding the contract method 0x5da54d74.
//
// Solidity: function getOrg(uint32 orgId) view returns((uint8,uint8,bool,address,address,uint64,bytes32,bytes32))
func (_MemberRegistry *MemberRegistryCallerSession) GetOrg(orgId uint32) (MemberRegistryOrg, error) {
	return _MemberRegistry.Contract.GetOrg(&_MemberRegistry.CallOpts, orgId)
}

// GetWorker is a free data retrieval call binding the contract method 0xc011b1c3.
//
// Solidity: function getWorker(address worker) view returns((uint32,bool))
func (_MemberRegistry *MemberRegistryCaller) GetWorker(opts *bind.CallOpts, worker common.Address) (MemberRegistryWorker, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "getWorker", worker)

	if err != nil {
		return *new(MemberRegistryWorker), err
	}

	out0 := *abi.ConvertType(out[0], new(MemberRegistryWorker)).(*MemberRegistryWorker)

	return out0, err

}

// GetWorker is a free data retrieval call binding the contract method 0xc011b1c3.
//
// Solidity: function getWorker(address worker) view returns((uint32,bool))
func (_MemberRegistry *MemberRegistrySession) GetWorker(worker common.Address) (MemberRegistryWorker, error) {
	return _MemberRegistry.Contract.GetWorker(&_MemberRegistry.CallOpts, worker)
}

// GetWorker is a free data retrieval call binding the contract method 0xc011b1c3.
//
// Solidity: function getWorker(address worker) view returns((uint32,bool))
func (_MemberRegistry *MemberRegistryCallerSession) GetWorker(worker common.Address) (MemberRegistryWorker, error) {
	return _MemberRegistry.Contract.GetWorker(&_MemberRegistry.CallOpts, worker)
}

// Invited is a free data retrieval call binding the contract method 0x9e27129e.
//
// Solidity: function invited(uint32 , address ) view returns(bool)
func (_MemberRegistry *MemberRegistryCaller) Invited(opts *bind.CallOpts, arg0 uint32, arg1 common.Address) (bool, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "invited", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Invited is a free data retrieval call binding the contract method 0x9e27129e.
//
// Solidity: function invited(uint32 , address ) view returns(bool)
func (_MemberRegistry *MemberRegistrySession) Invited(arg0 uint32, arg1 common.Address) (bool, error) {
	return _MemberRegistry.Contract.Invited(&_MemberRegistry.CallOpts, arg0, arg1)
}

// Invited is a free data retrieval call binding the contract method 0x9e27129e.
//
// Solidity: function invited(uint32 , address ) view returns(bool)
func (_MemberRegistry *MemberRegistryCallerSession) Invited(arg0 uint32, arg1 common.Address) (bool, error) {
	return _MemberRegistry.Contract.Invited(&_MemberRegistry.CallOpts, arg0, arg1)
}

// IsActive is a free data retrieval call binding the contract method 0x5e19b305.
//
// Solidity: function isActive(uint32 orgId) view returns(bool)
func (_MemberRegistry *MemberRegistryCaller) IsActive(opts *bind.CallOpts, orgId uint32) (bool, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "isActive", orgId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsActive is a free data retrieval call binding the contract method 0x5e19b305.
//
// Solidity: function isActive(uint32 orgId) view returns(bool)
func (_MemberRegistry *MemberRegistrySession) IsActive(orgId uint32) (bool, error) {
	return _MemberRegistry.Contract.IsActive(&_MemberRegistry.CallOpts, orgId)
}

// IsActive is a free data retrieval call binding the contract method 0x5e19b305.
//
// Solidity: function isActive(uint32 orgId) view returns(bool)
func (_MemberRegistry *MemberRegistryCallerSession) IsActive(orgId uint32) (bool, error) {
	return _MemberRegistry.Contract.IsActive(&_MemberRegistry.CallOpts, orgId)
}

// Labs is a free data retrieval call binding the contract method 0x33b2cee0.
//
// Solidity: function labs() view returns(uint32[])
func (_MemberRegistry *MemberRegistryCaller) Labs(opts *bind.CallOpts) ([]uint32, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "labs")

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// Labs is a free data retrieval call binding the contract method 0x33b2cee0.
//
// Solidity: function labs() view returns(uint32[])
func (_MemberRegistry *MemberRegistrySession) Labs() ([]uint32, error) {
	return _MemberRegistry.Contract.Labs(&_MemberRegistry.CallOpts)
}

// Labs is a free data retrieval call binding the contract method 0x33b2cee0.
//
// Solidity: function labs() view returns(uint32[])
func (_MemberRegistry *MemberRegistryCallerSession) Labs() ([]uint32, error) {
	return _MemberRegistry.Contract.Labs(&_MemberRegistry.CallOpts)
}

// MonthlyDosesOf is a free data retrieval call binding the contract method 0x0945c04e.
//
// Solidity: function monthlyDosesOf(uint32 orgId) view returns(uint64)
func (_MemberRegistry *MemberRegistryCaller) MonthlyDosesOf(opts *bind.CallOpts, orgId uint32) (uint64, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "monthlyDosesOf", orgId)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// MonthlyDosesOf is a free data retrieval call binding the contract method 0x0945c04e.
//
// Solidity: function monthlyDosesOf(uint32 orgId) view returns(uint64)
func (_MemberRegistry *MemberRegistrySession) MonthlyDosesOf(orgId uint32) (uint64, error) {
	return _MemberRegistry.Contract.MonthlyDosesOf(&_MemberRegistry.CallOpts, orgId)
}

// MonthlyDosesOf is a free data retrieval call binding the contract method 0x0945c04e.
//
// Solidity: function monthlyDosesOf(uint32 orgId) view returns(uint64)
func (_MemberRegistry *MemberRegistryCallerSession) MonthlyDosesOf(orgId uint32) (uint64, error) {
	return _MemberRegistry.Contract.MonthlyDosesOf(&_MemberRegistry.CallOpts, orgId)
}

// OrgCount is a free data retrieval call binding the contract method 0xd8106690.
//
// Solidity: function orgCount() view returns(uint32)
func (_MemberRegistry *MemberRegistryCaller) OrgCount(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "orgCount")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// OrgCount is a free data retrieval call binding the contract method 0xd8106690.
//
// Solidity: function orgCount() view returns(uint32)
func (_MemberRegistry *MemberRegistrySession) OrgCount() (uint32, error) {
	return _MemberRegistry.Contract.OrgCount(&_MemberRegistry.CallOpts)
}

// OrgCount is a free data retrieval call binding the contract method 0xd8106690.
//
// Solidity: function orgCount() view returns(uint32)
func (_MemberRegistry *MemberRegistryCallerSession) OrgCount() (uint32, error) {
	return _MemberRegistry.Contract.OrgCount(&_MemberRegistry.CallOpts)
}

// OrgOfWorker is a free data retrieval call binding the contract method 0x05b08a98.
//
// Solidity: function orgOfWorker(address worker) view returns(uint32)
func (_MemberRegistry *MemberRegistryCaller) OrgOfWorker(opts *bind.CallOpts, worker common.Address) (uint32, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "orgOfWorker", worker)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// OrgOfWorker is a free data retrieval call binding the contract method 0x05b08a98.
//
// Solidity: function orgOfWorker(address worker) view returns(uint32)
func (_MemberRegistry *MemberRegistrySession) OrgOfWorker(worker common.Address) (uint32, error) {
	return _MemberRegistry.Contract.OrgOfWorker(&_MemberRegistry.CallOpts, worker)
}

// OrgOfWorker is a free data retrieval call binding the contract method 0x05b08a98.
//
// Solidity: function orgOfWorker(address worker) view returns(uint32)
func (_MemberRegistry *MemberRegistryCallerSession) OrgOfWorker(worker common.Address) (uint32, error) {
	return _MemberRegistry.Contract.OrgOfWorker(&_MemberRegistry.CallOpts, worker)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MemberRegistry *MemberRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MemberRegistry *MemberRegistrySession) Owner() (common.Address, error) {
	return _MemberRegistry.Contract.Owner(&_MemberRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MemberRegistry *MemberRegistryCallerSession) Owner() (common.Address, error) {
	return _MemberRegistry.Contract.Owner(&_MemberRegistry.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_MemberRegistry *MemberRegistryCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_MemberRegistry *MemberRegistrySession) PendingOwner() (common.Address, error) {
	return _MemberRegistry.Contract.PendingOwner(&_MemberRegistry.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_MemberRegistry *MemberRegistryCallerSession) PendingOwner() (common.Address, error) {
	return _MemberRegistry.Contract.PendingOwner(&_MemberRegistry.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_MemberRegistry *MemberRegistryCaller) RenounceOwnership(opts *bind.CallOpts) error {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "renounceOwnership")

	if err != nil {
		return err
	}

	return err

}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_MemberRegistry *MemberRegistrySession) RenounceOwnership() error {
	return _MemberRegistry.Contract.RenounceOwnership(&_MemberRegistry.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_MemberRegistry *MemberRegistryCallerSession) RenounceOwnership() error {
	return _MemberRegistry.Contract.RenounceOwnership(&_MemberRegistry.CallOpts)
}

// RoleOf is a free data retrieval call binding the contract method 0xc160b515.
//
// Solidity: function roleOf(uint32 orgId) view returns(uint8)
func (_MemberRegistry *MemberRegistryCaller) RoleOf(opts *bind.CallOpts, orgId uint32) (uint8, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "roleOf", orgId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// RoleOf is a free data retrieval call binding the contract method 0xc160b515.
//
// Solidity: function roleOf(uint32 orgId) view returns(uint8)
func (_MemberRegistry *MemberRegistrySession) RoleOf(orgId uint32) (uint8, error) {
	return _MemberRegistry.Contract.RoleOf(&_MemberRegistry.CallOpts, orgId)
}

// RoleOf is a free data retrieval call binding the contract method 0xc160b515.
//
// Solidity: function roleOf(uint32 orgId) view returns(uint8)
func (_MemberRegistry *MemberRegistryCallerSession) RoleOf(orgId uint32) (uint8, error) {
	return _MemberRegistry.Contract.RoleOf(&_MemberRegistry.CallOpts, orgId)
}

// TermsHash is a free data retrieval call binding the contract method 0xb311d9fd.
//
// Solidity: function termsHash() view returns(bytes32)
func (_MemberRegistry *MemberRegistryCaller) TermsHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "termsHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// TermsHash is a free data retrieval call binding the contract method 0xb311d9fd.
//
// Solidity: function termsHash() view returns(bytes32)
func (_MemberRegistry *MemberRegistrySession) TermsHash() ([32]byte, error) {
	return _MemberRegistry.Contract.TermsHash(&_MemberRegistry.CallOpts)
}

// TermsHash is a free data retrieval call binding the contract method 0xb311d9fd.
//
// Solidity: function termsHash() view returns(bytes32)
func (_MemberRegistry *MemberRegistryCallerSession) TermsHash() ([32]byte, error) {
	return _MemberRegistry.Contract.TermsHash(&_MemberRegistry.CallOpts)
}

// AcceptAdmin is a paid mutator transaction binding the contract method 0x40f14135.
//
// Solidity: function acceptAdmin(uint32 orgId) returns()
func (_MemberRegistry *MemberRegistryTransactor) AcceptAdmin(opts *bind.TransactOpts, orgId uint32) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "acceptAdmin", orgId)
}

// AcceptAdmin is a paid mutator transaction binding the contract method 0x40f14135.
//
// Solidity: function acceptAdmin(uint32 orgId) returns()
func (_MemberRegistry *MemberRegistrySession) AcceptAdmin(orgId uint32) (*types.Transaction, error) {
	return _MemberRegistry.Contract.AcceptAdmin(&_MemberRegistry.TransactOpts, orgId)
}

// AcceptAdmin is a paid mutator transaction binding the contract method 0x40f14135.
//
// Solidity: function acceptAdmin(uint32 orgId) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) AcceptAdmin(orgId uint32) (*types.Transaction, error) {
	return _MemberRegistry.Contract.AcceptAdmin(&_MemberRegistry.TransactOpts, orgId)
}

// AcceptInvite is a paid mutator transaction binding the contract method 0x8cbca6fb.
//
// Solidity: function acceptInvite(uint32 orgId) returns()
func (_MemberRegistry *MemberRegistryTransactor) AcceptInvite(opts *bind.TransactOpts, orgId uint32) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "acceptInvite", orgId)
}

// AcceptInvite is a paid mutator transaction binding the contract method 0x8cbca6fb.
//
// Solidity: function acceptInvite(uint32 orgId) returns()
func (_MemberRegistry *MemberRegistrySession) AcceptInvite(orgId uint32) (*types.Transaction, error) {
	return _MemberRegistry.Contract.AcceptInvite(&_MemberRegistry.TransactOpts, orgId)
}

// AcceptInvite is a paid mutator transaction binding the contract method 0x8cbca6fb.
//
// Solidity: function acceptInvite(uint32 orgId) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) AcceptInvite(orgId uint32) (*types.Transaction, error) {
	return _MemberRegistry.Contract.AcceptInvite(&_MemberRegistry.TransactOpts, orgId)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_MemberRegistry *MemberRegistryTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_MemberRegistry *MemberRegistrySession) AcceptOwnership() (*types.Transaction, error) {
	return _MemberRegistry.Contract.AcceptOwnership(&_MemberRegistry.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_MemberRegistry *MemberRegistryTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _MemberRegistry.Contract.AcceptOwnership(&_MemberRegistry.TransactOpts)
}

// AdmitOrg is a paid mutator transaction binding the contract method 0x5fd31c9a.
//
// Solidity: function admitOrg(uint8 role, uint8 facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment) returns(uint32 orgId)
func (_MemberRegistry *MemberRegistryTransactor) AdmitOrg(opts *bind.TransactOpts, role uint8, facility uint8, admin common.Address, monthlyDoses uint64, credentialCommitment [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "admitOrg", role, facility, admin, monthlyDoses, credentialCommitment)
}

// AdmitOrg is a paid mutator transaction binding the contract method 0x5fd31c9a.
//
// Solidity: function admitOrg(uint8 role, uint8 facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment) returns(uint32 orgId)
func (_MemberRegistry *MemberRegistrySession) AdmitOrg(role uint8, facility uint8, admin common.Address, monthlyDoses uint64, credentialCommitment [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.AdmitOrg(&_MemberRegistry.TransactOpts, role, facility, admin, monthlyDoses, credentialCommitment)
}

// AdmitOrg is a paid mutator transaction binding the contract method 0x5fd31c9a.
//
// Solidity: function admitOrg(uint8 role, uint8 facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment) returns(uint32 orgId)
func (_MemberRegistry *MemberRegistryTransactorSession) AdmitOrg(role uint8, facility uint8, admin common.Address, monthlyDoses uint64, credentialCommitment [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.AdmitOrg(&_MemberRegistry.TransactOpts, role, facility, admin, monthlyDoses, credentialCommitment)
}

// CancelInvite is a paid mutator transaction binding the contract method 0xfe0ff2a9.
//
// Solidity: function cancelInvite(uint32 orgId, address worker) returns()
func (_MemberRegistry *MemberRegistryTransactor) CancelInvite(opts *bind.TransactOpts, orgId uint32, worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "cancelInvite", orgId, worker)
}

// CancelInvite is a paid mutator transaction binding the contract method 0xfe0ff2a9.
//
// Solidity: function cancelInvite(uint32 orgId, address worker) returns()
func (_MemberRegistry *MemberRegistrySession) CancelInvite(orgId uint32, worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.CancelInvite(&_MemberRegistry.TransactOpts, orgId, worker)
}

// CancelInvite is a paid mutator transaction binding the contract method 0xfe0ff2a9.
//
// Solidity: function cancelInvite(uint32 orgId, address worker) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) CancelInvite(orgId uint32, worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.CancelInvite(&_MemberRegistry.TransactOpts, orgId, worker)
}

// InviteWorker is a paid mutator transaction binding the contract method 0xdf601ab8.
//
// Solidity: function inviteWorker(uint32 orgId, address worker) returns()
func (_MemberRegistry *MemberRegistryTransactor) InviteWorker(opts *bind.TransactOpts, orgId uint32, worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "inviteWorker", orgId, worker)
}

// InviteWorker is a paid mutator transaction binding the contract method 0xdf601ab8.
//
// Solidity: function inviteWorker(uint32 orgId, address worker) returns()
func (_MemberRegistry *MemberRegistrySession) InviteWorker(orgId uint32, worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.InviteWorker(&_MemberRegistry.TransactOpts, orgId, worker)
}

// InviteWorker is a paid mutator transaction binding the contract method 0xdf601ab8.
//
// Solidity: function inviteWorker(uint32 orgId, address worker) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) InviteWorker(orgId uint32, worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.InviteWorker(&_MemberRegistry.TransactOpts, orgId, worker)
}

// JoinNetwork is a paid mutator transaction binding the contract method 0x5f600d61.
//
// Solidity: function joinNetwork(uint32 orgId, bytes32 terms) returns()
func (_MemberRegistry *MemberRegistryTransactor) JoinNetwork(opts *bind.TransactOpts, orgId uint32, terms [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "joinNetwork", orgId, terms)
}

// JoinNetwork is a paid mutator transaction binding the contract method 0x5f600d61.
//
// Solidity: function joinNetwork(uint32 orgId, bytes32 terms) returns()
func (_MemberRegistry *MemberRegistrySession) JoinNetwork(orgId uint32, terms [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.JoinNetwork(&_MemberRegistry.TransactOpts, orgId, terms)
}

// JoinNetwork is a paid mutator transaction binding the contract method 0x5f600d61.
//
// Solidity: function joinNetwork(uint32 orgId, bytes32 terms) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) JoinNetwork(orgId uint32, terms [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.JoinNetwork(&_MemberRegistry.TransactOpts, orgId, terms)
}

// ProposeAdmin is a paid mutator transaction binding the contract method 0xc4e2509b.
//
// Solidity: function proposeAdmin(uint32 orgId, address admin) returns()
func (_MemberRegistry *MemberRegistryTransactor) ProposeAdmin(opts *bind.TransactOpts, orgId uint32, admin common.Address) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "proposeAdmin", orgId, admin)
}

// ProposeAdmin is a paid mutator transaction binding the contract method 0xc4e2509b.
//
// Solidity: function proposeAdmin(uint32 orgId, address admin) returns()
func (_MemberRegistry *MemberRegistrySession) ProposeAdmin(orgId uint32, admin common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.ProposeAdmin(&_MemberRegistry.TransactOpts, orgId, admin)
}

// ProposeAdmin is a paid mutator transaction binding the contract method 0xc4e2509b.
//
// Solidity: function proposeAdmin(uint32 orgId, address admin) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) ProposeAdmin(orgId uint32, admin common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.ProposeAdmin(&_MemberRegistry.TransactOpts, orgId, admin)
}

// RemoveWorker is a paid mutator transaction binding the contract method 0xc4f987a5.
//
// Solidity: function removeWorker(address worker) returns()
func (_MemberRegistry *MemberRegistryTransactor) RemoveWorker(opts *bind.TransactOpts, worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "removeWorker", worker)
}

// RemoveWorker is a paid mutator transaction binding the contract method 0xc4f987a5.
//
// Solidity: function removeWorker(address worker) returns()
func (_MemberRegistry *MemberRegistrySession) RemoveWorker(worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.RemoveWorker(&_MemberRegistry.TransactOpts, worker)
}

// RemoveWorker is a paid mutator transaction binding the contract method 0xc4f987a5.
//
// Solidity: function removeWorker(address worker) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) RemoveWorker(worker common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.RemoveWorker(&_MemberRegistry.TransactOpts, worker)
}

// ResetAdmin is a paid mutator transaction binding the contract method 0x1c698b04.
//
// Solidity: function resetAdmin(uint32 orgId, address admin) returns()
func (_MemberRegistry *MemberRegistryTransactor) ResetAdmin(opts *bind.TransactOpts, orgId uint32, admin common.Address) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "resetAdmin", orgId, admin)
}

// ResetAdmin is a paid mutator transaction binding the contract method 0x1c698b04.
//
// Solidity: function resetAdmin(uint32 orgId, address admin) returns()
func (_MemberRegistry *MemberRegistrySession) ResetAdmin(orgId uint32, admin common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.ResetAdmin(&_MemberRegistry.TransactOpts, orgId, admin)
}

// ResetAdmin is a paid mutator transaction binding the contract method 0x1c698b04.
//
// Solidity: function resetAdmin(uint32 orgId, address admin) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) ResetAdmin(orgId uint32, admin common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.ResetAdmin(&_MemberRegistry.TransactOpts, orgId, admin)
}

// SetCredential is a paid mutator transaction binding the contract method 0x99533bd6.
//
// Solidity: function setCredential(uint32 orgId, bytes32 credentialCommitment) returns()
func (_MemberRegistry *MemberRegistryTransactor) SetCredential(opts *bind.TransactOpts, orgId uint32, credentialCommitment [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "setCredential", orgId, credentialCommitment)
}

// SetCredential is a paid mutator transaction binding the contract method 0x99533bd6.
//
// Solidity: function setCredential(uint32 orgId, bytes32 credentialCommitment) returns()
func (_MemberRegistry *MemberRegistrySession) SetCredential(orgId uint32, credentialCommitment [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetCredential(&_MemberRegistry.TransactOpts, orgId, credentialCommitment)
}

// SetCredential is a paid mutator transaction binding the contract method 0x99533bd6.
//
// Solidity: function setCredential(uint32 orgId, bytes32 credentialCommitment) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) SetCredential(orgId uint32, credentialCommitment [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetCredential(&_MemberRegistry.TransactOpts, orgId, credentialCommitment)
}

// SetMonthlyDoses is a paid mutator transaction binding the contract method 0x109a5ec5.
//
// Solidity: function setMonthlyDoses(uint32 orgId, uint64 monthlyDoses) returns()
func (_MemberRegistry *MemberRegistryTransactor) SetMonthlyDoses(opts *bind.TransactOpts, orgId uint32, monthlyDoses uint64) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "setMonthlyDoses", orgId, monthlyDoses)
}

// SetMonthlyDoses is a paid mutator transaction binding the contract method 0x109a5ec5.
//
// Solidity: function setMonthlyDoses(uint32 orgId, uint64 monthlyDoses) returns()
func (_MemberRegistry *MemberRegistrySession) SetMonthlyDoses(orgId uint32, monthlyDoses uint64) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetMonthlyDoses(&_MemberRegistry.TransactOpts, orgId, monthlyDoses)
}

// SetMonthlyDoses is a paid mutator transaction binding the contract method 0x109a5ec5.
//
// Solidity: function setMonthlyDoses(uint32 orgId, uint64 monthlyDoses) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) SetMonthlyDoses(orgId uint32, monthlyDoses uint64) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetMonthlyDoses(&_MemberRegistry.TransactOpts, orgId, monthlyDoses)
}

// SetSuspended is a paid mutator transaction binding the contract method 0xaf2ab14f.
//
// Solidity: function setSuspended(uint32 orgId, bool suspended) returns()
func (_MemberRegistry *MemberRegistryTransactor) SetSuspended(opts *bind.TransactOpts, orgId uint32, suspended bool) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "setSuspended", orgId, suspended)
}

// SetSuspended is a paid mutator transaction binding the contract method 0xaf2ab14f.
//
// Solidity: function setSuspended(uint32 orgId, bool suspended) returns()
func (_MemberRegistry *MemberRegistrySession) SetSuspended(orgId uint32, suspended bool) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetSuspended(&_MemberRegistry.TransactOpts, orgId, suspended)
}

// SetSuspended is a paid mutator transaction binding the contract method 0xaf2ab14f.
//
// Solidity: function setSuspended(uint32 orgId, bool suspended) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) SetSuspended(orgId uint32, suspended bool) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetSuspended(&_MemberRegistry.TransactOpts, orgId, suspended)
}

// SetTerms is a paid mutator transaction binding the contract method 0x8f5aa660.
//
// Solidity: function setTerms(bytes32 terms) returns()
func (_MemberRegistry *MemberRegistryTransactor) SetTerms(opts *bind.TransactOpts, terms [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "setTerms", terms)
}

// SetTerms is a paid mutator transaction binding the contract method 0x8f5aa660.
//
// Solidity: function setTerms(bytes32 terms) returns()
func (_MemberRegistry *MemberRegistrySession) SetTerms(terms [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetTerms(&_MemberRegistry.TransactOpts, terms)
}

// SetTerms is a paid mutator transaction binding the contract method 0x8f5aa660.
//
// Solidity: function setTerms(bytes32 terms) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) SetTerms(terms [32]byte) (*types.Transaction, error) {
	return _MemberRegistry.Contract.SetTerms(&_MemberRegistry.TransactOpts, terms)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MemberRegistry *MemberRegistryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _MemberRegistry.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MemberRegistry *MemberRegistrySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.TransferOwnership(&_MemberRegistry.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MemberRegistry *MemberRegistryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MemberRegistry.Contract.TransferOwnership(&_MemberRegistry.TransactOpts, newOwner)
}

// MemberRegistryOrgAdminChangedIterator is returned from FilterOrgAdminChanged and is used to iterate over the raw logs and unpacked data for OrgAdminChanged events raised by the MemberRegistry contract.
type MemberRegistryOrgAdminChangedIterator struct {
	Event *MemberRegistryOrgAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOrgAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOrgAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOrgAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOrgAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOrgAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOrgAdminChanged represents a OrgAdminChanged event raised by the MemberRegistry contract.
type MemberRegistryOrgAdminChanged struct {
	OrgId uint32
	Admin common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterOrgAdminChanged is a free log retrieval operation binding the contract event 0x15b2ae2f8d0f03424641507facec8ee23c7c44cd5325d321072f9a109541fe96.
//
// Solidity: event OrgAdminChanged(uint32 indexed orgId, address admin)
func (_MemberRegistry *MemberRegistryFilterer) FilterOrgAdminChanged(opts *bind.FilterOpts, orgId []uint32) (*MemberRegistryOrgAdminChangedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OrgAdminChanged", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOrgAdminChangedIterator{contract: _MemberRegistry.contract, event: "OrgAdminChanged", logs: logs, sub: sub}, nil
}

// WatchOrgAdminChanged is a free log subscription operation binding the contract event 0x15b2ae2f8d0f03424641507facec8ee23c7c44cd5325d321072f9a109541fe96.
//
// Solidity: event OrgAdminChanged(uint32 indexed orgId, address admin)
func (_MemberRegistry *MemberRegistryFilterer) WatchOrgAdminChanged(opts *bind.WatchOpts, sink chan<- *MemberRegistryOrgAdminChanged, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OrgAdminChanged", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOrgAdminChanged)
				if err := _MemberRegistry.contract.UnpackLog(event, "OrgAdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgAdminChanged is a log parse operation binding the contract event 0x15b2ae2f8d0f03424641507facec8ee23c7c44cd5325d321072f9a109541fe96.
//
// Solidity: event OrgAdminChanged(uint32 indexed orgId, address admin)
func (_MemberRegistry *MemberRegistryFilterer) ParseOrgAdminChanged(log types.Log) (*MemberRegistryOrgAdminChanged, error) {
	event := new(MemberRegistryOrgAdminChanged)
	if err := _MemberRegistry.contract.UnpackLog(event, "OrgAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOrgAdminProposedIterator is returned from FilterOrgAdminProposed and is used to iterate over the raw logs and unpacked data for OrgAdminProposed events raised by the MemberRegistry contract.
type MemberRegistryOrgAdminProposedIterator struct {
	Event *MemberRegistryOrgAdminProposed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOrgAdminProposedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOrgAdminProposed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOrgAdminProposed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOrgAdminProposedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOrgAdminProposedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOrgAdminProposed represents a OrgAdminProposed event raised by the MemberRegistry contract.
type MemberRegistryOrgAdminProposed struct {
	OrgId uint32
	Admin common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterOrgAdminProposed is a free log retrieval operation binding the contract event 0x9bd38ce563877d74223d0522bbe9e6be39b9899f3996d16e1258b28a68b1fe69.
//
// Solidity: event OrgAdminProposed(uint32 indexed orgId, address admin)
func (_MemberRegistry *MemberRegistryFilterer) FilterOrgAdminProposed(opts *bind.FilterOpts, orgId []uint32) (*MemberRegistryOrgAdminProposedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OrgAdminProposed", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOrgAdminProposedIterator{contract: _MemberRegistry.contract, event: "OrgAdminProposed", logs: logs, sub: sub}, nil
}

// WatchOrgAdminProposed is a free log subscription operation binding the contract event 0x9bd38ce563877d74223d0522bbe9e6be39b9899f3996d16e1258b28a68b1fe69.
//
// Solidity: event OrgAdminProposed(uint32 indexed orgId, address admin)
func (_MemberRegistry *MemberRegistryFilterer) WatchOrgAdminProposed(opts *bind.WatchOpts, sink chan<- *MemberRegistryOrgAdminProposed, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OrgAdminProposed", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOrgAdminProposed)
				if err := _MemberRegistry.contract.UnpackLog(event, "OrgAdminProposed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgAdminProposed is a log parse operation binding the contract event 0x9bd38ce563877d74223d0522bbe9e6be39b9899f3996d16e1258b28a68b1fe69.
//
// Solidity: event OrgAdminProposed(uint32 indexed orgId, address admin)
func (_MemberRegistry *MemberRegistryFilterer) ParseOrgAdminProposed(log types.Log) (*MemberRegistryOrgAdminProposed, error) {
	event := new(MemberRegistryOrgAdminProposed)
	if err := _MemberRegistry.contract.UnpackLog(event, "OrgAdminProposed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOrgAdmittedIterator is returned from FilterOrgAdmitted and is used to iterate over the raw logs and unpacked data for OrgAdmitted events raised by the MemberRegistry contract.
type MemberRegistryOrgAdmittedIterator struct {
	Event *MemberRegistryOrgAdmitted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOrgAdmittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOrgAdmitted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOrgAdmitted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOrgAdmittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOrgAdmittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOrgAdmitted represents a OrgAdmitted event raised by the MemberRegistry contract.
type MemberRegistryOrgAdmitted struct {
	OrgId                uint32
	Role                 uint8
	Facility             uint8
	Admin                common.Address
	MonthlyDoses         uint64
	CredentialCommitment [32]byte
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterOrgAdmitted is a free log retrieval operation binding the contract event 0x74c4ccee3b750d9d2083d9d0d4a9a3a0d4a0b3fe91d6dda841fc5770940f7641.
//
// Solidity: event OrgAdmitted(uint32 indexed orgId, uint8 role, uint8 facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment)
func (_MemberRegistry *MemberRegistryFilterer) FilterOrgAdmitted(opts *bind.FilterOpts, orgId []uint32) (*MemberRegistryOrgAdmittedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OrgAdmitted", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOrgAdmittedIterator{contract: _MemberRegistry.contract, event: "OrgAdmitted", logs: logs, sub: sub}, nil
}

// WatchOrgAdmitted is a free log subscription operation binding the contract event 0x74c4ccee3b750d9d2083d9d0d4a9a3a0d4a0b3fe91d6dda841fc5770940f7641.
//
// Solidity: event OrgAdmitted(uint32 indexed orgId, uint8 role, uint8 facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment)
func (_MemberRegistry *MemberRegistryFilterer) WatchOrgAdmitted(opts *bind.WatchOpts, sink chan<- *MemberRegistryOrgAdmitted, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OrgAdmitted", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOrgAdmitted)
				if err := _MemberRegistry.contract.UnpackLog(event, "OrgAdmitted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgAdmitted is a log parse operation binding the contract event 0x74c4ccee3b750d9d2083d9d0d4a9a3a0d4a0b3fe91d6dda841fc5770940f7641.
//
// Solidity: event OrgAdmitted(uint32 indexed orgId, uint8 role, uint8 facility, address admin, uint64 monthlyDoses, bytes32 credentialCommitment)
func (_MemberRegistry *MemberRegistryFilterer) ParseOrgAdmitted(log types.Log) (*MemberRegistryOrgAdmitted, error) {
	event := new(MemberRegistryOrgAdmitted)
	if err := _MemberRegistry.contract.UnpackLog(event, "OrgAdmitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOrgCredentialSetIterator is returned from FilterOrgCredentialSet and is used to iterate over the raw logs and unpacked data for OrgCredentialSet events raised by the MemberRegistry contract.
type MemberRegistryOrgCredentialSetIterator struct {
	Event *MemberRegistryOrgCredentialSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOrgCredentialSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOrgCredentialSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOrgCredentialSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOrgCredentialSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOrgCredentialSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOrgCredentialSet represents a OrgCredentialSet event raised by the MemberRegistry contract.
type MemberRegistryOrgCredentialSet struct {
	OrgId                uint32
	CredentialCommitment [32]byte
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterOrgCredentialSet is a free log retrieval operation binding the contract event 0x5ed08cc21e1ab9461f19b14288903bbdce74f9074e132d754dc57632fa1e529e.
//
// Solidity: event OrgCredentialSet(uint32 indexed orgId, bytes32 credentialCommitment)
func (_MemberRegistry *MemberRegistryFilterer) FilterOrgCredentialSet(opts *bind.FilterOpts, orgId []uint32) (*MemberRegistryOrgCredentialSetIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OrgCredentialSet", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOrgCredentialSetIterator{contract: _MemberRegistry.contract, event: "OrgCredentialSet", logs: logs, sub: sub}, nil
}

// WatchOrgCredentialSet is a free log subscription operation binding the contract event 0x5ed08cc21e1ab9461f19b14288903bbdce74f9074e132d754dc57632fa1e529e.
//
// Solidity: event OrgCredentialSet(uint32 indexed orgId, bytes32 credentialCommitment)
func (_MemberRegistry *MemberRegistryFilterer) WatchOrgCredentialSet(opts *bind.WatchOpts, sink chan<- *MemberRegistryOrgCredentialSet, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OrgCredentialSet", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOrgCredentialSet)
				if err := _MemberRegistry.contract.UnpackLog(event, "OrgCredentialSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgCredentialSet is a log parse operation binding the contract event 0x5ed08cc21e1ab9461f19b14288903bbdce74f9074e132d754dc57632fa1e529e.
//
// Solidity: event OrgCredentialSet(uint32 indexed orgId, bytes32 credentialCommitment)
func (_MemberRegistry *MemberRegistryFilterer) ParseOrgCredentialSet(log types.Log) (*MemberRegistryOrgCredentialSet, error) {
	event := new(MemberRegistryOrgCredentialSet)
	if err := _MemberRegistry.contract.UnpackLog(event, "OrgCredentialSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOrgJoinedIterator is returned from FilterOrgJoined and is used to iterate over the raw logs and unpacked data for OrgJoined events raised by the MemberRegistry contract.
type MemberRegistryOrgJoinedIterator struct {
	Event *MemberRegistryOrgJoined // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOrgJoinedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOrgJoined)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOrgJoined)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOrgJoinedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOrgJoinedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOrgJoined represents a OrgJoined event raised by the MemberRegistry contract.
type MemberRegistryOrgJoined struct {
	OrgId     uint32
	TermsHash [32]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOrgJoined is a free log retrieval operation binding the contract event 0x14200fa47df6b827e8323f10a8778f0b8142fd1549927afffa2f1d68db4ebdb4.
//
// Solidity: event OrgJoined(uint32 indexed orgId, bytes32 termsHash)
func (_MemberRegistry *MemberRegistryFilterer) FilterOrgJoined(opts *bind.FilterOpts, orgId []uint32) (*MemberRegistryOrgJoinedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OrgJoined", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOrgJoinedIterator{contract: _MemberRegistry.contract, event: "OrgJoined", logs: logs, sub: sub}, nil
}

// WatchOrgJoined is a free log subscription operation binding the contract event 0x14200fa47df6b827e8323f10a8778f0b8142fd1549927afffa2f1d68db4ebdb4.
//
// Solidity: event OrgJoined(uint32 indexed orgId, bytes32 termsHash)
func (_MemberRegistry *MemberRegistryFilterer) WatchOrgJoined(opts *bind.WatchOpts, sink chan<- *MemberRegistryOrgJoined, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OrgJoined", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOrgJoined)
				if err := _MemberRegistry.contract.UnpackLog(event, "OrgJoined", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgJoined is a log parse operation binding the contract event 0x14200fa47df6b827e8323f10a8778f0b8142fd1549927afffa2f1d68db4ebdb4.
//
// Solidity: event OrgJoined(uint32 indexed orgId, bytes32 termsHash)
func (_MemberRegistry *MemberRegistryFilterer) ParseOrgJoined(log types.Log) (*MemberRegistryOrgJoined, error) {
	event := new(MemberRegistryOrgJoined)
	if err := _MemberRegistry.contract.UnpackLog(event, "OrgJoined", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOrgSuspendedIterator is returned from FilterOrgSuspended and is used to iterate over the raw logs and unpacked data for OrgSuspended events raised by the MemberRegistry contract.
type MemberRegistryOrgSuspendedIterator struct {
	Event *MemberRegistryOrgSuspended // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOrgSuspendedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOrgSuspended)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOrgSuspended)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOrgSuspendedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOrgSuspendedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOrgSuspended represents a OrgSuspended event raised by the MemberRegistry contract.
type MemberRegistryOrgSuspended struct {
	OrgId     uint32
	Suspended bool
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOrgSuspended is a free log retrieval operation binding the contract event 0x89c3d037657b5762013749e82b57a496758e6d42f4131d3a39bfe7da8ec6935a.
//
// Solidity: event OrgSuspended(uint32 indexed orgId, bool suspended)
func (_MemberRegistry *MemberRegistryFilterer) FilterOrgSuspended(opts *bind.FilterOpts, orgId []uint32) (*MemberRegistryOrgSuspendedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OrgSuspended", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOrgSuspendedIterator{contract: _MemberRegistry.contract, event: "OrgSuspended", logs: logs, sub: sub}, nil
}

// WatchOrgSuspended is a free log subscription operation binding the contract event 0x89c3d037657b5762013749e82b57a496758e6d42f4131d3a39bfe7da8ec6935a.
//
// Solidity: event OrgSuspended(uint32 indexed orgId, bool suspended)
func (_MemberRegistry *MemberRegistryFilterer) WatchOrgSuspended(opts *bind.WatchOpts, sink chan<- *MemberRegistryOrgSuspended, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OrgSuspended", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOrgSuspended)
				if err := _MemberRegistry.contract.UnpackLog(event, "OrgSuspended", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgSuspended is a log parse operation binding the contract event 0x89c3d037657b5762013749e82b57a496758e6d42f4131d3a39bfe7da8ec6935a.
//
// Solidity: event OrgSuspended(uint32 indexed orgId, bool suspended)
func (_MemberRegistry *MemberRegistryFilterer) ParseOrgSuspended(log types.Log) (*MemberRegistryOrgSuspended, error) {
	event := new(MemberRegistryOrgSuspended)
	if err := _MemberRegistry.contract.UnpackLog(event, "OrgSuspended", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOrgVolumeSetIterator is returned from FilterOrgVolumeSet and is used to iterate over the raw logs and unpacked data for OrgVolumeSet events raised by the MemberRegistry contract.
type MemberRegistryOrgVolumeSetIterator struct {
	Event *MemberRegistryOrgVolumeSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOrgVolumeSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOrgVolumeSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOrgVolumeSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOrgVolumeSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOrgVolumeSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOrgVolumeSet represents a OrgVolumeSet event raised by the MemberRegistry contract.
type MemberRegistryOrgVolumeSet struct {
	OrgId        uint32
	MonthlyDoses uint64
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOrgVolumeSet is a free log retrieval operation binding the contract event 0x5e058a460ee747b623e010cafd3cd11d43c021000a7db512ba1854f675f409ce.
//
// Solidity: event OrgVolumeSet(uint32 indexed orgId, uint64 monthlyDoses)
func (_MemberRegistry *MemberRegistryFilterer) FilterOrgVolumeSet(opts *bind.FilterOpts, orgId []uint32) (*MemberRegistryOrgVolumeSetIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OrgVolumeSet", orgIdRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOrgVolumeSetIterator{contract: _MemberRegistry.contract, event: "OrgVolumeSet", logs: logs, sub: sub}, nil
}

// WatchOrgVolumeSet is a free log subscription operation binding the contract event 0x5e058a460ee747b623e010cafd3cd11d43c021000a7db512ba1854f675f409ce.
//
// Solidity: event OrgVolumeSet(uint32 indexed orgId, uint64 monthlyDoses)
func (_MemberRegistry *MemberRegistryFilterer) WatchOrgVolumeSet(opts *bind.WatchOpts, sink chan<- *MemberRegistryOrgVolumeSet, orgId []uint32) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OrgVolumeSet", orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOrgVolumeSet)
				if err := _MemberRegistry.contract.UnpackLog(event, "OrgVolumeSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgVolumeSet is a log parse operation binding the contract event 0x5e058a460ee747b623e010cafd3cd11d43c021000a7db512ba1854f675f409ce.
//
// Solidity: event OrgVolumeSet(uint32 indexed orgId, uint64 monthlyDoses)
func (_MemberRegistry *MemberRegistryFilterer) ParseOrgVolumeSet(log types.Log) (*MemberRegistryOrgVolumeSet, error) {
	event := new(MemberRegistryOrgVolumeSet)
	if err := _MemberRegistry.contract.UnpackLog(event, "OrgVolumeSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the MemberRegistry contract.
type MemberRegistryOwnershipTransferStartedIterator struct {
	Event *MemberRegistryOwnershipTransferStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOwnershipTransferStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOwnershipTransferStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the MemberRegistry contract.
type MemberRegistryOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_MemberRegistry *MemberRegistryFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MemberRegistryOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOwnershipTransferStartedIterator{contract: _MemberRegistry.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_MemberRegistry *MemberRegistryFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *MemberRegistryOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOwnershipTransferStarted)
				if err := _MemberRegistry.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_MemberRegistry *MemberRegistryFilterer) ParseOwnershipTransferStarted(log types.Log) (*MemberRegistryOwnershipTransferStarted, error) {
	event := new(MemberRegistryOwnershipTransferStarted)
	if err := _MemberRegistry.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the MemberRegistry contract.
type MemberRegistryOwnershipTransferredIterator struct {
	Event *MemberRegistryOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryOwnershipTransferred represents a OwnershipTransferred event raised by the MemberRegistry contract.
type MemberRegistryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MemberRegistry *MemberRegistryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MemberRegistryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryOwnershipTransferredIterator{contract: _MemberRegistry.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MemberRegistry *MemberRegistryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *MemberRegistryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryOwnershipTransferred)
				if err := _MemberRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MemberRegistry *MemberRegistryFilterer) ParseOwnershipTransferred(log types.Log) (*MemberRegistryOwnershipTransferred, error) {
	event := new(MemberRegistryOwnershipTransferred)
	if err := _MemberRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryTermsUpdatedIterator is returned from FilterTermsUpdated and is used to iterate over the raw logs and unpacked data for TermsUpdated events raised by the MemberRegistry contract.
type MemberRegistryTermsUpdatedIterator struct {
	Event *MemberRegistryTermsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryTermsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryTermsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryTermsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryTermsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryTermsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryTermsUpdated represents a TermsUpdated event raised by the MemberRegistry contract.
type MemberRegistryTermsUpdated struct {
	TermsHash [32]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterTermsUpdated is a free log retrieval operation binding the contract event 0xeeb9923900baee623fabb2ce3d390bcd26e33f69b0d82f5ee3a733c0d0ce6215.
//
// Solidity: event TermsUpdated(bytes32 termsHash)
func (_MemberRegistry *MemberRegistryFilterer) FilterTermsUpdated(opts *bind.FilterOpts) (*MemberRegistryTermsUpdatedIterator, error) {

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "TermsUpdated")
	if err != nil {
		return nil, err
	}
	return &MemberRegistryTermsUpdatedIterator{contract: _MemberRegistry.contract, event: "TermsUpdated", logs: logs, sub: sub}, nil
}

// WatchTermsUpdated is a free log subscription operation binding the contract event 0xeeb9923900baee623fabb2ce3d390bcd26e33f69b0d82f5ee3a733c0d0ce6215.
//
// Solidity: event TermsUpdated(bytes32 termsHash)
func (_MemberRegistry *MemberRegistryFilterer) WatchTermsUpdated(opts *bind.WatchOpts, sink chan<- *MemberRegistryTermsUpdated) (event.Subscription, error) {

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "TermsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryTermsUpdated)
				if err := _MemberRegistry.contract.UnpackLog(event, "TermsUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTermsUpdated is a log parse operation binding the contract event 0xeeb9923900baee623fabb2ce3d390bcd26e33f69b0d82f5ee3a733c0d0ce6215.
//
// Solidity: event TermsUpdated(bytes32 termsHash)
func (_MemberRegistry *MemberRegistryFilterer) ParseTermsUpdated(log types.Log) (*MemberRegistryTermsUpdated, error) {
	event := new(MemberRegistryTermsUpdated)
	if err := _MemberRegistry.contract.UnpackLog(event, "TermsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryWorkerInviteCancelledIterator is returned from FilterWorkerInviteCancelled and is used to iterate over the raw logs and unpacked data for WorkerInviteCancelled events raised by the MemberRegistry contract.
type MemberRegistryWorkerInviteCancelledIterator struct {
	Event *MemberRegistryWorkerInviteCancelled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryWorkerInviteCancelledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryWorkerInviteCancelled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryWorkerInviteCancelled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryWorkerInviteCancelledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryWorkerInviteCancelledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryWorkerInviteCancelled represents a WorkerInviteCancelled event raised by the MemberRegistry contract.
type MemberRegistryWorkerInviteCancelled struct {
	OrgId  uint32
	Worker common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWorkerInviteCancelled is a free log retrieval operation binding the contract event 0x454ac154ba7e56ec5781e7eb251718f831bfad5d7e93c583ce934006343e5dc9.
//
// Solidity: event WorkerInviteCancelled(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) FilterWorkerInviteCancelled(opts *bind.FilterOpts, orgId []uint32, worker []common.Address) (*MemberRegistryWorkerInviteCancelledIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "WorkerInviteCancelled", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryWorkerInviteCancelledIterator{contract: _MemberRegistry.contract, event: "WorkerInviteCancelled", logs: logs, sub: sub}, nil
}

// WatchWorkerInviteCancelled is a free log subscription operation binding the contract event 0x454ac154ba7e56ec5781e7eb251718f831bfad5d7e93c583ce934006343e5dc9.
//
// Solidity: event WorkerInviteCancelled(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) WatchWorkerInviteCancelled(opts *bind.WatchOpts, sink chan<- *MemberRegistryWorkerInviteCancelled, orgId []uint32, worker []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "WorkerInviteCancelled", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryWorkerInviteCancelled)
				if err := _MemberRegistry.contract.UnpackLog(event, "WorkerInviteCancelled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWorkerInviteCancelled is a log parse operation binding the contract event 0x454ac154ba7e56ec5781e7eb251718f831bfad5d7e93c583ce934006343e5dc9.
//
// Solidity: event WorkerInviteCancelled(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) ParseWorkerInviteCancelled(log types.Log) (*MemberRegistryWorkerInviteCancelled, error) {
	event := new(MemberRegistryWorkerInviteCancelled)
	if err := _MemberRegistry.contract.UnpackLog(event, "WorkerInviteCancelled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryWorkerInvitedIterator is returned from FilterWorkerInvited and is used to iterate over the raw logs and unpacked data for WorkerInvited events raised by the MemberRegistry contract.
type MemberRegistryWorkerInvitedIterator struct {
	Event *MemberRegistryWorkerInvited // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryWorkerInvitedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryWorkerInvited)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryWorkerInvited)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryWorkerInvitedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryWorkerInvitedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryWorkerInvited represents a WorkerInvited event raised by the MemberRegistry contract.
type MemberRegistryWorkerInvited struct {
	OrgId  uint32
	Worker common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWorkerInvited is a free log retrieval operation binding the contract event 0x259080047062cfa8965d298e5c4e548031004f9df0e0db7d1aab5f63b05ebf81.
//
// Solidity: event WorkerInvited(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) FilterWorkerInvited(opts *bind.FilterOpts, orgId []uint32, worker []common.Address) (*MemberRegistryWorkerInvitedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "WorkerInvited", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryWorkerInvitedIterator{contract: _MemberRegistry.contract, event: "WorkerInvited", logs: logs, sub: sub}, nil
}

// WatchWorkerInvited is a free log subscription operation binding the contract event 0x259080047062cfa8965d298e5c4e548031004f9df0e0db7d1aab5f63b05ebf81.
//
// Solidity: event WorkerInvited(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) WatchWorkerInvited(opts *bind.WatchOpts, sink chan<- *MemberRegistryWorkerInvited, orgId []uint32, worker []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "WorkerInvited", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryWorkerInvited)
				if err := _MemberRegistry.contract.UnpackLog(event, "WorkerInvited", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWorkerInvited is a log parse operation binding the contract event 0x259080047062cfa8965d298e5c4e548031004f9df0e0db7d1aab5f63b05ebf81.
//
// Solidity: event WorkerInvited(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) ParseWorkerInvited(log types.Log) (*MemberRegistryWorkerInvited, error) {
	event := new(MemberRegistryWorkerInvited)
	if err := _MemberRegistry.contract.UnpackLog(event, "WorkerInvited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryWorkerJoinedIterator is returned from FilterWorkerJoined and is used to iterate over the raw logs and unpacked data for WorkerJoined events raised by the MemberRegistry contract.
type MemberRegistryWorkerJoinedIterator struct {
	Event *MemberRegistryWorkerJoined // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryWorkerJoinedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryWorkerJoined)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryWorkerJoined)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryWorkerJoinedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryWorkerJoinedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryWorkerJoined represents a WorkerJoined event raised by the MemberRegistry contract.
type MemberRegistryWorkerJoined struct {
	OrgId  uint32
	Worker common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWorkerJoined is a free log retrieval operation binding the contract event 0x7f28e03a8935c9481e3dbb7dc7ce99db15c2dc3c722175283ce509de9c68c610.
//
// Solidity: event WorkerJoined(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) FilterWorkerJoined(opts *bind.FilterOpts, orgId []uint32, worker []common.Address) (*MemberRegistryWorkerJoinedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "WorkerJoined", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryWorkerJoinedIterator{contract: _MemberRegistry.contract, event: "WorkerJoined", logs: logs, sub: sub}, nil
}

// WatchWorkerJoined is a free log subscription operation binding the contract event 0x7f28e03a8935c9481e3dbb7dc7ce99db15c2dc3c722175283ce509de9c68c610.
//
// Solidity: event WorkerJoined(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) WatchWorkerJoined(opts *bind.WatchOpts, sink chan<- *MemberRegistryWorkerJoined, orgId []uint32, worker []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "WorkerJoined", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryWorkerJoined)
				if err := _MemberRegistry.contract.UnpackLog(event, "WorkerJoined", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWorkerJoined is a log parse operation binding the contract event 0x7f28e03a8935c9481e3dbb7dc7ce99db15c2dc3c722175283ce509de9c68c610.
//
// Solidity: event WorkerJoined(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) ParseWorkerJoined(log types.Log) (*MemberRegistryWorkerJoined, error) {
	event := new(MemberRegistryWorkerJoined)
	if err := _MemberRegistry.contract.UnpackLog(event, "WorkerJoined", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MemberRegistryWorkerRemovedIterator is returned from FilterWorkerRemoved and is used to iterate over the raw logs and unpacked data for WorkerRemoved events raised by the MemberRegistry contract.
type MemberRegistryWorkerRemovedIterator struct {
	Event *MemberRegistryWorkerRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *MemberRegistryWorkerRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MemberRegistryWorkerRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(MemberRegistryWorkerRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *MemberRegistryWorkerRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MemberRegistryWorkerRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MemberRegistryWorkerRemoved represents a WorkerRemoved event raised by the MemberRegistry contract.
type MemberRegistryWorkerRemoved struct {
	OrgId  uint32
	Worker common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWorkerRemoved is a free log retrieval operation binding the contract event 0x9b6e5e2508ec1d0385da792e9f7cbbe58240c68ab92eacb23efee15de0f1e895.
//
// Solidity: event WorkerRemoved(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) FilterWorkerRemoved(opts *bind.FilterOpts, orgId []uint32, worker []common.Address) (*MemberRegistryWorkerRemovedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.FilterLogs(opts, "WorkerRemoved", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return &MemberRegistryWorkerRemovedIterator{contract: _MemberRegistry.contract, event: "WorkerRemoved", logs: logs, sub: sub}, nil
}

// WatchWorkerRemoved is a free log subscription operation binding the contract event 0x9b6e5e2508ec1d0385da792e9f7cbbe58240c68ab92eacb23efee15de0f1e895.
//
// Solidity: event WorkerRemoved(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) WatchWorkerRemoved(opts *bind.WatchOpts, sink chan<- *MemberRegistryWorkerRemoved, orgId []uint32, worker []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _MemberRegistry.contract.WatchLogs(opts, "WorkerRemoved", orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MemberRegistryWorkerRemoved)
				if err := _MemberRegistry.contract.UnpackLog(event, "WorkerRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWorkerRemoved is a log parse operation binding the contract event 0x9b6e5e2508ec1d0385da792e9f7cbbe58240c68ab92eacb23efee15de0f1e895.
//
// Solidity: event WorkerRemoved(uint32 indexed orgId, address indexed worker)
func (_MemberRegistry *MemberRegistryFilterer) ParseWorkerRemoved(log types.Log) (*MemberRegistryWorkerRemoved, error) {
	event := new(MemberRegistryWorkerRemoved)
	if err := _MemberRegistry.contract.UnpackLog(event, "WorkerRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrescriptionsMetaData contains all meta data concerning the Prescriptions contract.
var PrescriptionsMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"contractBondVault\",\"name\":\"vault_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BadSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"name\":\"ExceedsOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IsRevoked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAHospital\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"NotAPrescriber\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotDeployer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSupplyChain\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"}],\"name\":\"NotValidNow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"PrescriberNotBonded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ValidityTooLong\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"expected\",\"type\":\"uint32\"}],\"name\":\"WrongPharmacy\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"expected\",\"type\":\"bytes32\"}],\"name\":\"WrongProduct\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"orderId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"totalDispensed\",\"type\":\"uint32\"}],\"name\":\"OrderFilled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"orderId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"}],\"name\":\"OrderRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"supplyChain\",\"type\":\"address\"}],\"name\":\"SupplyChainSet\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_VALIDITY\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"consume\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"prescriberOrg\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"dispensedOf\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"}],\"name\":\"orderId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"}],\"name\":\"revoke\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"revoked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"supplyChain_\",\"type\":\"address\"}],\"name\":\"setSupplyChain\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractBondVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"verify\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6101c0604052348015610010575f5ffd5b5060405161175f38038061175f83398101604081905261002f916101ab565b6040518060400160405280601a81526020017f426c6f636b506861726d61636575746963616c204f7264657273000000000000815250604051806040016040528060018152602001603160f81b81525061008e8261014e60201b60201c565b6101205261009b8161014e565b61014052815160208084019190912060e052815190820120610100524660a05261012760e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c0526001600160a01b03918216610160521661018052336101a05261023e565b5f5f829050601f81511115610181578260405163305a27a960e01b815260040161017891906101e3565b60405180910390fd5b805161018c82610218565b179392505050565b6001600160a01b03811681146101a8575f5ffd5b50565b5f5f604083850312156101bc575f5ffd5b82516101c781610194565b60208401519092506101d881610194565b809150509250929050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b80516020808301519190811015610238575f198160200360031b1b821691505b50919050565b60805160a05160c05160e05161010051610120516101405161016051610180516101a0516114896102d65f395f61087201525f8181610221015261057c01525f818160f10152818161037c01528181610412015281816104ab015281816107610152610bc301525f610cf301525f610cc301525f610f6a01525f610f4201525f610e9d01525f610ec701525f610ef101526114895ff3fe608060405234801561000f575f5ffd5b50600436106100b1575f3560e01c8063ad6d31371161006e578063ad6d3137146101c0578063b1ec3650146101d5578063dd063ee4146101e8578063e6acb35e14610209578063fbfa77cf1461021c578063fda7c94d14610243575f5ffd5b8063328a93e8146100b55780637b103999146100ec578063848755141461012b57806384b0196e1461016557806388d84b661461018057806399cd24c214610193575b5f5ffd5b6100d76100c3366004610fe1565b60046020525f908152604090205460ff1681565b60405190151581526020015b60405180910390f35b6101137f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020016100e3565b610150610139366004610fe1565b60036020525f908152604090205463ffffffff1681565b60405163ffffffff90911681526020016100e3565b61016d610266565b6040516100e39796959493929190611026565b600254610113906001600160a01b031681565b6101a66101a1366004611118565b6102a8565b6040805192835263ffffffff9091166020830152016100e3565b6101d36101ce36600461116a565b610867565b005b6101d36101e3366004611197565b61092e565b6101fb6101f6366004611197565b6109c3565b6040519081526020016100e3565b6101a66102173660046111c6565b610a88565b6101137f000000000000000000000000000000000000000000000000000000000000000081565b61024d62ed4e0081565b60405167ffffffffffffffff90911681526020016100e3565b5f6060805f5f5f6060610277610cbc565b61027f610cec565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b5f5f6102b3856109c3565b91505f5f6102f68487878080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250610d1792505050565b5090925090505f81600381111561030f5761030f61124a565b14158061033d5750610327604088016020890161116a565b6001600160a01b0316826001600160a01b031614155b1561035b57604051635cd5d23360e01b815260040160405180910390fd5b60405163c011b1c360e01b81526001600160a01b0383811660048301525f917f00000000000000000000000000000000000000000000000000000000000000009091169063c011b1c3906024016040805180830381865afa1580156103c2573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906103e69190611272565b90508060200151158061048557508051604051635e19b30560e01b815263ffffffff90911660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa15801561045f573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061048391906112db565b155b8061053057506004815160405163c160b51560e01b815263ffffffff90911660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa1580156104f8573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061051c91906112f4565b600581111561052d5761052d61124a565b14155b1561055e5760405163b271c00960e01b81526001600160a01b03841660048201526024015b60405180910390fd5b80516040516382c3f98560e01b815263ffffffff90911660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906382c3f98590602401602060405180830381865afa1580156105c9573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906105ed91906112db565b61061557805160405163546c7b4f60e01b815263ffffffff9091166004820152602401610555565b5f8581526004602052604090205460ff1615610644576040516315bffc3f60e11b815260040160405180910390fd5b61065460c0890160a08a01611312565b67ffffffffffffffff16421080610684575061067660e0890160c08a01611312565b67ffffffffffffffff164210155b156106d65761069960c0890160a08a01611312565b6106a960e08a0160c08b01611312565b604051630d73369960e11b815267ffffffffffffffff928316600482015291166024820152604401610555565b62ed4e006106ea60c08a0160a08b01611312565b6106fa60e08b0160c08c01611312565b610704919061134d565b67ffffffffffffffff16111561072d5760405163dec1583f60e01b815260040160405180910390fd5b600161073c60208a018a61136d565b600181111561074d5761074d61124a565b14801561080e575060026001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001663819e001a61079660608c0160408d0161138b565b6040516001600160e01b031960e084901b16815263ffffffff919091166004820152602401602060405180830381865afa1580156107d6573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906107fa91906113a6565b600481111561080b5761080b61124a565b14155b1561082c576040516318f5243f60e01b815260040160405180910390fd5b5f8581526003602052604090205463ffffffff1661085060a08a0160808b0161138b565b61085a91906113c4565b9350505050935093915050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146108b057604051638b906c9760e01b815260040160405180910390fd5b6002546001600160a01b0316156108da5760405163a741a04560e01b815260040160405180910390fd5b600280546001600160a01b0319166001600160a01b0383169081179091556040519081527ffcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de7049060200160405180910390a150565b61093e604082016020830161116a565b6001600160a01b0316336001600160a01b0316146109715760405163b271c00960e01b8152336004820152602401610555565b5f61097b826109c3565b5f81815260046020526040808220805460ff1916600117905551919250339183917f70ae6c8cd22830fb544ddddcb690fb03d7229893dc966214556c1a41df263c0791a35050565b5f610a827f60cf0223014ca5b7391ea810b260fff663f2aa7c861e014f9c06592b56d955fd6109f5602085018561136d565b610a05604086016020870161116a565b610a15606087016040880161138b565b6060870135610a2a60a0890160808a0161138b565b610a3a60c08a0160a08b01611312565b610a4a60e08b0160c08c01611312565b8a60e00135604051602001610a67999897969594939291906113e0565b60405160208183030381529060405280519060200120610d60565b92915050565b6002545f9081906001600160a01b03163314610ab7576040516389206c0d60e01b815260040160405180910390fd5b5f610ac38989896102a8565b909350905063ffffffff8616610adf60608b0160408c0161138b565b63ffffffff1614610b1c57610afa60608a0160408b0161138b565b60405163205cdac960e01b815263ffffffff9091166004820152602401610555565b84896060013514610b465760405163488bf3fb60e11b815260608a01356004820152602401610555565b8063ffffffff168463ffffffff161115610b7b576040516352b4036360e11b815263ffffffff82166004820152602401610555565b5f83815260036020526040812054610b9a90869063ffffffff16611460565b5f85815260036020908152604091829020805463ffffffff191663ffffffff85161790559192507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169163c011b1c391610c0191908e01908e0161116a565b6040516001600160e01b031960e084901b1681526001600160a01b0390911660048201526024016040805180830381865afa158015610c42573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610c669190611272565b516040805163ffffffff8881168252848116602083015282519396508a169287927f559b6b5957d8663a0cbc64d7e1e895678127d9ba2da6da095b79f41f9cbc22fc928290030190a35050965096945050505050565b6060610ce77f0000000000000000000000000000000000000000000000000000000000000000610d8c565b905090565b6060610ce77f0000000000000000000000000000000000000000000000000000000000000000610d8c565b5f5f5f8351604103610d4e576020840151604085015160608601515f1a610d4088828585610dc9565b955095509550505050610d59565b505081515f91506002905b9250925092565b5f610a82610d6c610e91565b8360405161190160f01b8152600281019290925260228201526042902090565b60605f610d9883610fba565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0841115610e0257505f91506003905082610e87565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610e53573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b038116610e7e57505f925060019150829050610e87565b92505f91508190505b9450945094915050565b5f306001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016148015610ee957507f000000000000000000000000000000000000000000000000000000000000000046145b15610f1357507f000000000000000000000000000000000000000000000000000000000000000090565b610ce7604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b5f60ff8216601f811115610a8257604051632cd44ac360e21b815260040160405180910390fd5b5f60208284031215610ff1575f5ffd5b5035919050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b60ff60f81b8816815260e060208201525f61104460e0830189610ff8565b82810360408401526110568189610ff8565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b818110156110ab57835183526020938401939092019160010161108d565b50909b9a5050505050505050505050565b5f61010082840312156110cd575f5ffd5b50919050565b5f5f83601f8401126110e3575f5ffd5b50813567ffffffffffffffff8111156110fa575f5ffd5b602083019150836020828501011115611111575f5ffd5b9250929050565b5f5f5f610120848603121561112b575f5ffd5b61113585856110bc565b925061010084013567ffffffffffffffff811115611151575f5ffd5b61115d868287016110d3565b9497909650939450505050565b5f6020828403121561117a575f5ffd5b81356001600160a01b0381168114611190575f5ffd5b9392505050565b5f61010082840312156111a8575f5ffd5b61119083836110bc565b63ffffffff811681146111c3575f5ffd5b50565b5f5f5f5f5f5f61018087890312156111dc575f5ffd5b6111e688886110bc565b955061010087013567ffffffffffffffff811115611202575f5ffd5b61120e89828a016110d3565b909650945050610120870135611223816111b2565b9250610140870135915061016087013561123c816111b2565b809150509295509295509295565b634e487b7160e01b5f52602160045260245ffd5b8051801515811461126d575f5ffd5b919050565b5f6040828403128015611283575f5ffd5b506040805190810167ffffffffffffffff811182821017156112b357634e487b7160e01b5f52604160045260245ffd5b60405282516112c1816111b2565b81526112cf6020840161125e565b60208201529392505050565b5f602082840312156112eb575f5ffd5b6111908261125e565b5f60208284031215611304575f5ffd5b815160068110611190575f5ffd5b5f60208284031215611322575f5ffd5b813567ffffffffffffffff81168114611190575f5ffd5b634e487b7160e01b5f52601160045260245ffd5b67ffffffffffffffff8281168282160390811115610a8257610a82611339565b5f6020828403121561137d575f5ffd5b813560028110611190575f5ffd5b5f6020828403121561139b575f5ffd5b8135611190816111b2565b5f602082840312156113b6575f5ffd5b815160058110611190575f5ffd5b63ffffffff8281168282160390811115610a8257610a82611339565b898152610120810160028a1061140457634e487b7160e01b5f52602160045260245ffd5b60208201999099526001600160a01b0397909716604088015263ffffffff958616606088015260808701949094529190931660a085015267ffffffffffffffff92831660c085015290911660e083015261010090910152919050565b63ffffffff8181168382160190811115610a8257610a8261133956fea164736f6c6343000827000a",
}

// PrescriptionsABI is the input ABI used to generate the binding from.
// Deprecated: Use PrescriptionsMetaData.ABI instead.
var PrescriptionsABI = PrescriptionsMetaData.ABI

// PrescriptionsBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use PrescriptionsMetaData.Bin instead.
var PrescriptionsBin = PrescriptionsMetaData.Bin

// DeployPrescriptions deploys a new Ethereum contract, binding an instance of Prescriptions to it.
func DeployPrescriptions(auth *bind.TransactOpts, backend bind.ContractBackend, registry_ common.Address, vault_ common.Address) (common.Address, *types.Transaction, *Prescriptions, error) {
	parsed, err := PrescriptionsMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(PrescriptionsBin), backend, registry_, vault_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Prescriptions{PrescriptionsCaller: PrescriptionsCaller{contract: contract}, PrescriptionsTransactor: PrescriptionsTransactor{contract: contract}, PrescriptionsFilterer: PrescriptionsFilterer{contract: contract}}, nil
}

// Prescriptions is an auto generated Go binding around an Ethereum contract.
type Prescriptions struct {
	PrescriptionsCaller     // Read-only binding to the contract
	PrescriptionsTransactor // Write-only binding to the contract
	PrescriptionsFilterer   // Log filterer for contract events
}

// PrescriptionsCaller is an auto generated read-only Go binding around an Ethereum contract.
type PrescriptionsCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PrescriptionsTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PrescriptionsTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PrescriptionsFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PrescriptionsFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PrescriptionsSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PrescriptionsSession struct {
	Contract     *Prescriptions    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PrescriptionsCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PrescriptionsCallerSession struct {
	Contract *PrescriptionsCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// PrescriptionsTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PrescriptionsTransactorSession struct {
	Contract     *PrescriptionsTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// PrescriptionsRaw is an auto generated low-level Go binding around an Ethereum contract.
type PrescriptionsRaw struct {
	Contract *Prescriptions // Generic contract binding to access the raw methods on
}

// PrescriptionsCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PrescriptionsCallerRaw struct {
	Contract *PrescriptionsCaller // Generic read-only contract binding to access the raw methods on
}

// PrescriptionsTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PrescriptionsTransactorRaw struct {
	Contract *PrescriptionsTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPrescriptions creates a new instance of Prescriptions, bound to a specific deployed contract.
func NewPrescriptions(address common.Address, backend bind.ContractBackend) (*Prescriptions, error) {
	contract, err := bindPrescriptions(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Prescriptions{PrescriptionsCaller: PrescriptionsCaller{contract: contract}, PrescriptionsTransactor: PrescriptionsTransactor{contract: contract}, PrescriptionsFilterer: PrescriptionsFilterer{contract: contract}}, nil
}

// NewPrescriptionsCaller creates a new read-only instance of Prescriptions, bound to a specific deployed contract.
func NewPrescriptionsCaller(address common.Address, caller bind.ContractCaller) (*PrescriptionsCaller, error) {
	contract, err := bindPrescriptions(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PrescriptionsCaller{contract: contract}, nil
}

// NewPrescriptionsTransactor creates a new write-only instance of Prescriptions, bound to a specific deployed contract.
func NewPrescriptionsTransactor(address common.Address, transactor bind.ContractTransactor) (*PrescriptionsTransactor, error) {
	contract, err := bindPrescriptions(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PrescriptionsTransactor{contract: contract}, nil
}

// NewPrescriptionsFilterer creates a new log filterer instance of Prescriptions, bound to a specific deployed contract.
func NewPrescriptionsFilterer(address common.Address, filterer bind.ContractFilterer) (*PrescriptionsFilterer, error) {
	contract, err := bindPrescriptions(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PrescriptionsFilterer{contract: contract}, nil
}

// bindPrescriptions binds a generic wrapper to an already deployed contract.
func bindPrescriptions(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PrescriptionsMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Prescriptions *PrescriptionsRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Prescriptions.Contract.PrescriptionsCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Prescriptions *PrescriptionsRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Prescriptions.Contract.PrescriptionsTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Prescriptions *PrescriptionsRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Prescriptions.Contract.PrescriptionsTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Prescriptions *PrescriptionsCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Prescriptions.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Prescriptions *PrescriptionsTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Prescriptions.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Prescriptions *PrescriptionsTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Prescriptions.Contract.contract.Transact(opts, method, params...)
}

// MAXVALIDITY is a free data retrieval call binding the contract method 0xfda7c94d.
//
// Solidity: function MAX_VALIDITY() view returns(uint64)
func (_Prescriptions *PrescriptionsCaller) MAXVALIDITY(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "MAX_VALIDITY")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// MAXVALIDITY is a free data retrieval call binding the contract method 0xfda7c94d.
//
// Solidity: function MAX_VALIDITY() view returns(uint64)
func (_Prescriptions *PrescriptionsSession) MAXVALIDITY() (uint64, error) {
	return _Prescriptions.Contract.MAXVALIDITY(&_Prescriptions.CallOpts)
}

// MAXVALIDITY is a free data retrieval call binding the contract method 0xfda7c94d.
//
// Solidity: function MAX_VALIDITY() view returns(uint64)
func (_Prescriptions *PrescriptionsCallerSession) MAXVALIDITY() (uint64, error) {
	return _Prescriptions.Contract.MAXVALIDITY(&_Prescriptions.CallOpts)
}

// DispensedOf is a free data retrieval call binding the contract method 0x84875514.
//
// Solidity: function dispensedOf(bytes32 ) view returns(uint32)
func (_Prescriptions *PrescriptionsCaller) DispensedOf(opts *bind.CallOpts, arg0 [32]byte) (uint32, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "dispensedOf", arg0)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// DispensedOf is a free data retrieval call binding the contract method 0x84875514.
//
// Solidity: function dispensedOf(bytes32 ) view returns(uint32)
func (_Prescriptions *PrescriptionsSession) DispensedOf(arg0 [32]byte) (uint32, error) {
	return _Prescriptions.Contract.DispensedOf(&_Prescriptions.CallOpts, arg0)
}

// DispensedOf is a free data retrieval call binding the contract method 0x84875514.
//
// Solidity: function dispensedOf(bytes32 ) view returns(uint32)
func (_Prescriptions *PrescriptionsCallerSession) DispensedOf(arg0 [32]byte) (uint32, error) {
	return _Prescriptions.Contract.DispensedOf(&_Prescriptions.CallOpts, arg0)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Prescriptions *PrescriptionsCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Prescriptions *PrescriptionsSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _Prescriptions.Contract.Eip712Domain(&_Prescriptions.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_Prescriptions *PrescriptionsCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _Prescriptions.Contract.Eip712Domain(&_Prescriptions.CallOpts)
}

// OrderId is a free data retrieval call binding the contract method 0xdd063ee4.
//
// Solidity: function orderId((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o) view returns(bytes32)
func (_Prescriptions *PrescriptionsCaller) OrderId(opts *bind.CallOpts, o PrescriptionsOrder) ([32]byte, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "orderId", o)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// OrderId is a free data retrieval call binding the contract method 0xdd063ee4.
//
// Solidity: function orderId((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o) view returns(bytes32)
func (_Prescriptions *PrescriptionsSession) OrderId(o PrescriptionsOrder) ([32]byte, error) {
	return _Prescriptions.Contract.OrderId(&_Prescriptions.CallOpts, o)
}

// OrderId is a free data retrieval call binding the contract method 0xdd063ee4.
//
// Solidity: function orderId((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o) view returns(bytes32)
func (_Prescriptions *PrescriptionsCallerSession) OrderId(o PrescriptionsOrder) ([32]byte, error) {
	return _Prescriptions.Contract.OrderId(&_Prescriptions.CallOpts, o)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Prescriptions *PrescriptionsCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Prescriptions *PrescriptionsSession) Registry() (common.Address, error) {
	return _Prescriptions.Contract.Registry(&_Prescriptions.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Prescriptions *PrescriptionsCallerSession) Registry() (common.Address, error) {
	return _Prescriptions.Contract.Registry(&_Prescriptions.CallOpts)
}

// Revoked is a free data retrieval call binding the contract method 0x328a93e8.
//
// Solidity: function revoked(bytes32 ) view returns(bool)
func (_Prescriptions *PrescriptionsCaller) Revoked(opts *bind.CallOpts, arg0 [32]byte) (bool, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "revoked", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Revoked is a free data retrieval call binding the contract method 0x328a93e8.
//
// Solidity: function revoked(bytes32 ) view returns(bool)
func (_Prescriptions *PrescriptionsSession) Revoked(arg0 [32]byte) (bool, error) {
	return _Prescriptions.Contract.Revoked(&_Prescriptions.CallOpts, arg0)
}

// Revoked is a free data retrieval call binding the contract method 0x328a93e8.
//
// Solidity: function revoked(bytes32 ) view returns(bool)
func (_Prescriptions *PrescriptionsCallerSession) Revoked(arg0 [32]byte) (bool, error) {
	return _Prescriptions.Contract.Revoked(&_Prescriptions.CallOpts, arg0)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_Prescriptions *PrescriptionsCaller) SupplyChain(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "supplyChain")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_Prescriptions *PrescriptionsSession) SupplyChain() (common.Address, error) {
	return _Prescriptions.Contract.SupplyChain(&_Prescriptions.CallOpts)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_Prescriptions *PrescriptionsCallerSession) SupplyChain() (common.Address, error) {
	return _Prescriptions.Contract.SupplyChain(&_Prescriptions.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_Prescriptions *PrescriptionsCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_Prescriptions *PrescriptionsSession) Vault() (common.Address, error) {
	return _Prescriptions.Contract.Vault(&_Prescriptions.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_Prescriptions *PrescriptionsCallerSession) Vault() (common.Address, error) {
	return _Prescriptions.Contract.Vault(&_Prescriptions.CallOpts)
}

// Verify is a free data retrieval call binding the contract method 0x99cd24c2.
//
// Solidity: function verify((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature) view returns(bytes32 id, uint32 remaining)
func (_Prescriptions *PrescriptionsCaller) Verify(opts *bind.CallOpts, o PrescriptionsOrder, signature []byte) (struct {
	Id        [32]byte
	Remaining uint32
}, error) {
	var out []interface{}
	err := _Prescriptions.contract.Call(opts, &out, "verify", o, signature)

	outstruct := new(struct {
		Id        [32]byte
		Remaining uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Id = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.Remaining = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// Verify is a free data retrieval call binding the contract method 0x99cd24c2.
//
// Solidity: function verify((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature) view returns(bytes32 id, uint32 remaining)
func (_Prescriptions *PrescriptionsSession) Verify(o PrescriptionsOrder, signature []byte) (struct {
	Id        [32]byte
	Remaining uint32
}, error) {
	return _Prescriptions.Contract.Verify(&_Prescriptions.CallOpts, o, signature)
}

// Verify is a free data retrieval call binding the contract method 0x99cd24c2.
//
// Solidity: function verify((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature) view returns(bytes32 id, uint32 remaining)
func (_Prescriptions *PrescriptionsCallerSession) Verify(o PrescriptionsOrder, signature []byte) (struct {
	Id        [32]byte
	Remaining uint32
}, error) {
	return _Prescriptions.Contract.Verify(&_Prescriptions.CallOpts, o, signature)
}

// Consume is a paid mutator transaction binding the contract method 0xe6acb35e.
//
// Solidity: function consume((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature, uint32 pharmacyId, bytes32 productId, uint32 doses) returns(bytes32 id, uint32 prescriberOrg)
func (_Prescriptions *PrescriptionsTransactor) Consume(opts *bind.TransactOpts, o PrescriptionsOrder, signature []byte, pharmacyId uint32, productId [32]byte, doses uint32) (*types.Transaction, error) {
	return _Prescriptions.contract.Transact(opts, "consume", o, signature, pharmacyId, productId, doses)
}

// Consume is a paid mutator transaction binding the contract method 0xe6acb35e.
//
// Solidity: function consume((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature, uint32 pharmacyId, bytes32 productId, uint32 doses) returns(bytes32 id, uint32 prescriberOrg)
func (_Prescriptions *PrescriptionsSession) Consume(o PrescriptionsOrder, signature []byte, pharmacyId uint32, productId [32]byte, doses uint32) (*types.Transaction, error) {
	return _Prescriptions.Contract.Consume(&_Prescriptions.TransactOpts, o, signature, pharmacyId, productId, doses)
}

// Consume is a paid mutator transaction binding the contract method 0xe6acb35e.
//
// Solidity: function consume((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature, uint32 pharmacyId, bytes32 productId, uint32 doses) returns(bytes32 id, uint32 prescriberOrg)
func (_Prescriptions *PrescriptionsTransactorSession) Consume(o PrescriptionsOrder, signature []byte, pharmacyId uint32, productId [32]byte, doses uint32) (*types.Transaction, error) {
	return _Prescriptions.Contract.Consume(&_Prescriptions.TransactOpts, o, signature, pharmacyId, productId, doses)
}

// Revoke is a paid mutator transaction binding the contract method 0xb1ec3650.
//
// Solidity: function revoke((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o) returns()
func (_Prescriptions *PrescriptionsTransactor) Revoke(opts *bind.TransactOpts, o PrescriptionsOrder) (*types.Transaction, error) {
	return _Prescriptions.contract.Transact(opts, "revoke", o)
}

// Revoke is a paid mutator transaction binding the contract method 0xb1ec3650.
//
// Solidity: function revoke((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o) returns()
func (_Prescriptions *PrescriptionsSession) Revoke(o PrescriptionsOrder) (*types.Transaction, error) {
	return _Prescriptions.Contract.Revoke(&_Prescriptions.TransactOpts, o)
}

// Revoke is a paid mutator transaction binding the contract method 0xb1ec3650.
//
// Solidity: function revoke((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o) returns()
func (_Prescriptions *PrescriptionsTransactorSession) Revoke(o PrescriptionsOrder) (*types.Transaction, error) {
	return _Prescriptions.Contract.Revoke(&_Prescriptions.TransactOpts, o)
}

// SetSupplyChain is a paid mutator transaction binding the contract method 0xad6d3137.
//
// Solidity: function setSupplyChain(address supplyChain_) returns()
func (_Prescriptions *PrescriptionsTransactor) SetSupplyChain(opts *bind.TransactOpts, supplyChain_ common.Address) (*types.Transaction, error) {
	return _Prescriptions.contract.Transact(opts, "setSupplyChain", supplyChain_)
}

// SetSupplyChain is a paid mutator transaction binding the contract method 0xad6d3137.
//
// Solidity: function setSupplyChain(address supplyChain_) returns()
func (_Prescriptions *PrescriptionsSession) SetSupplyChain(supplyChain_ common.Address) (*types.Transaction, error) {
	return _Prescriptions.Contract.SetSupplyChain(&_Prescriptions.TransactOpts, supplyChain_)
}

// SetSupplyChain is a paid mutator transaction binding the contract method 0xad6d3137.
//
// Solidity: function setSupplyChain(address supplyChain_) returns()
func (_Prescriptions *PrescriptionsTransactorSession) SetSupplyChain(supplyChain_ common.Address) (*types.Transaction, error) {
	return _Prescriptions.Contract.SetSupplyChain(&_Prescriptions.TransactOpts, supplyChain_)
}

// PrescriptionsEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the Prescriptions contract.
type PrescriptionsEIP712DomainChangedIterator struct {
	Event *PrescriptionsEIP712DomainChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PrescriptionsEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrescriptionsEIP712DomainChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PrescriptionsEIP712DomainChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PrescriptionsEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrescriptionsEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrescriptionsEIP712DomainChanged represents a EIP712DomainChanged event raised by the Prescriptions contract.
type PrescriptionsEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Prescriptions *PrescriptionsFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*PrescriptionsEIP712DomainChangedIterator, error) {

	logs, sub, err := _Prescriptions.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &PrescriptionsEIP712DomainChangedIterator{contract: _Prescriptions.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Prescriptions *PrescriptionsFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *PrescriptionsEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _Prescriptions.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrescriptionsEIP712DomainChanged)
				if err := _Prescriptions.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_Prescriptions *PrescriptionsFilterer) ParseEIP712DomainChanged(log types.Log) (*PrescriptionsEIP712DomainChanged, error) {
	event := new(PrescriptionsEIP712DomainChanged)
	if err := _Prescriptions.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrescriptionsOrderFilledIterator is returned from FilterOrderFilled and is used to iterate over the raw logs and unpacked data for OrderFilled events raised by the Prescriptions contract.
type PrescriptionsOrderFilledIterator struct {
	Event *PrescriptionsOrderFilled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PrescriptionsOrderFilledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrescriptionsOrderFilled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PrescriptionsOrderFilled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PrescriptionsOrderFilledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrescriptionsOrderFilledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrescriptionsOrderFilled represents a OrderFilled event raised by the Prescriptions contract.
type PrescriptionsOrderFilled struct {
	OrderId        [32]byte
	PharmacyId     uint32
	Doses          uint32
	TotalDispensed uint32
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterOrderFilled is a free log retrieval operation binding the contract event 0x559b6b5957d8663a0cbc64d7e1e895678127d9ba2da6da095b79f41f9cbc22fc.
//
// Solidity: event OrderFilled(bytes32 indexed orderId, uint32 indexed pharmacyId, uint32 doses, uint32 totalDispensed)
func (_Prescriptions *PrescriptionsFilterer) FilterOrderFilled(opts *bind.FilterOpts, orderId [][32]byte, pharmacyId []uint32) (*PrescriptionsOrderFilledIterator, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}
	var pharmacyIdRule []interface{}
	for _, pharmacyIdItem := range pharmacyId {
		pharmacyIdRule = append(pharmacyIdRule, pharmacyIdItem)
	}

	logs, sub, err := _Prescriptions.contract.FilterLogs(opts, "OrderFilled", orderIdRule, pharmacyIdRule)
	if err != nil {
		return nil, err
	}
	return &PrescriptionsOrderFilledIterator{contract: _Prescriptions.contract, event: "OrderFilled", logs: logs, sub: sub}, nil
}

// WatchOrderFilled is a free log subscription operation binding the contract event 0x559b6b5957d8663a0cbc64d7e1e895678127d9ba2da6da095b79f41f9cbc22fc.
//
// Solidity: event OrderFilled(bytes32 indexed orderId, uint32 indexed pharmacyId, uint32 doses, uint32 totalDispensed)
func (_Prescriptions *PrescriptionsFilterer) WatchOrderFilled(opts *bind.WatchOpts, sink chan<- *PrescriptionsOrderFilled, orderId [][32]byte, pharmacyId []uint32) (event.Subscription, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}
	var pharmacyIdRule []interface{}
	for _, pharmacyIdItem := range pharmacyId {
		pharmacyIdRule = append(pharmacyIdRule, pharmacyIdItem)
	}

	logs, sub, err := _Prescriptions.contract.WatchLogs(opts, "OrderFilled", orderIdRule, pharmacyIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrescriptionsOrderFilled)
				if err := _Prescriptions.contract.UnpackLog(event, "OrderFilled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrderFilled is a log parse operation binding the contract event 0x559b6b5957d8663a0cbc64d7e1e895678127d9ba2da6da095b79f41f9cbc22fc.
//
// Solidity: event OrderFilled(bytes32 indexed orderId, uint32 indexed pharmacyId, uint32 doses, uint32 totalDispensed)
func (_Prescriptions *PrescriptionsFilterer) ParseOrderFilled(log types.Log) (*PrescriptionsOrderFilled, error) {
	event := new(PrescriptionsOrderFilled)
	if err := _Prescriptions.contract.UnpackLog(event, "OrderFilled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrescriptionsOrderRevokedIterator is returned from FilterOrderRevoked and is used to iterate over the raw logs and unpacked data for OrderRevoked events raised by the Prescriptions contract.
type PrescriptionsOrderRevokedIterator struct {
	Event *PrescriptionsOrderRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PrescriptionsOrderRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrescriptionsOrderRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PrescriptionsOrderRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PrescriptionsOrderRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrescriptionsOrderRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrescriptionsOrderRevoked represents a OrderRevoked event raised by the Prescriptions contract.
type PrescriptionsOrderRevoked struct {
	OrderId    [32]byte
	Prescriber common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterOrderRevoked is a free log retrieval operation binding the contract event 0x70ae6c8cd22830fb544ddddcb690fb03d7229893dc966214556c1a41df263c07.
//
// Solidity: event OrderRevoked(bytes32 indexed orderId, address indexed prescriber)
func (_Prescriptions *PrescriptionsFilterer) FilterOrderRevoked(opts *bind.FilterOpts, orderId [][32]byte, prescriber []common.Address) (*PrescriptionsOrderRevokedIterator, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}
	var prescriberRule []interface{}
	for _, prescriberItem := range prescriber {
		prescriberRule = append(prescriberRule, prescriberItem)
	}

	logs, sub, err := _Prescriptions.contract.FilterLogs(opts, "OrderRevoked", orderIdRule, prescriberRule)
	if err != nil {
		return nil, err
	}
	return &PrescriptionsOrderRevokedIterator{contract: _Prescriptions.contract, event: "OrderRevoked", logs: logs, sub: sub}, nil
}

// WatchOrderRevoked is a free log subscription operation binding the contract event 0x70ae6c8cd22830fb544ddddcb690fb03d7229893dc966214556c1a41df263c07.
//
// Solidity: event OrderRevoked(bytes32 indexed orderId, address indexed prescriber)
func (_Prescriptions *PrescriptionsFilterer) WatchOrderRevoked(opts *bind.WatchOpts, sink chan<- *PrescriptionsOrderRevoked, orderId [][32]byte, prescriber []common.Address) (event.Subscription, error) {

	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}
	var prescriberRule []interface{}
	for _, prescriberItem := range prescriber {
		prescriberRule = append(prescriberRule, prescriberItem)
	}

	logs, sub, err := _Prescriptions.contract.WatchLogs(opts, "OrderRevoked", orderIdRule, prescriberRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrescriptionsOrderRevoked)
				if err := _Prescriptions.contract.UnpackLog(event, "OrderRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrderRevoked is a log parse operation binding the contract event 0x70ae6c8cd22830fb544ddddcb690fb03d7229893dc966214556c1a41df263c07.
//
// Solidity: event OrderRevoked(bytes32 indexed orderId, address indexed prescriber)
func (_Prescriptions *PrescriptionsFilterer) ParseOrderRevoked(log types.Log) (*PrescriptionsOrderRevoked, error) {
	event := new(PrescriptionsOrderRevoked)
	if err := _Prescriptions.contract.UnpackLog(event, "OrderRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PrescriptionsSupplyChainSetIterator is returned from FilterSupplyChainSet and is used to iterate over the raw logs and unpacked data for SupplyChainSet events raised by the Prescriptions contract.
type PrescriptionsSupplyChainSetIterator struct {
	Event *PrescriptionsSupplyChainSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PrescriptionsSupplyChainSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PrescriptionsSupplyChainSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PrescriptionsSupplyChainSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PrescriptionsSupplyChainSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PrescriptionsSupplyChainSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PrescriptionsSupplyChainSet represents a SupplyChainSet event raised by the Prescriptions contract.
type PrescriptionsSupplyChainSet struct {
	SupplyChain common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSupplyChainSet is a free log retrieval operation binding the contract event 0xfcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de704.
//
// Solidity: event SupplyChainSet(address supplyChain)
func (_Prescriptions *PrescriptionsFilterer) FilterSupplyChainSet(opts *bind.FilterOpts) (*PrescriptionsSupplyChainSetIterator, error) {

	logs, sub, err := _Prescriptions.contract.FilterLogs(opts, "SupplyChainSet")
	if err != nil {
		return nil, err
	}
	return &PrescriptionsSupplyChainSetIterator{contract: _Prescriptions.contract, event: "SupplyChainSet", logs: logs, sub: sub}, nil
}

// WatchSupplyChainSet is a free log subscription operation binding the contract event 0xfcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de704.
//
// Solidity: event SupplyChainSet(address supplyChain)
func (_Prescriptions *PrescriptionsFilterer) WatchSupplyChainSet(opts *bind.WatchOpts, sink chan<- *PrescriptionsSupplyChainSet) (event.Subscription, error) {

	logs, sub, err := _Prescriptions.contract.WatchLogs(opts, "SupplyChainSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PrescriptionsSupplyChainSet)
				if err := _Prescriptions.contract.UnpackLog(event, "SupplyChainSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSupplyChainSet is a log parse operation binding the contract event 0xfcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de704.
//
// Solidity: event SupplyChainSet(address supplyChain)
func (_Prescriptions *PrescriptionsFilterer) ParseSupplyChainSet(log types.Log) (*PrescriptionsSupplyChainSet, error) {
	event := new(PrescriptionsSupplyChainSet)
	if err := _Prescriptions.contract.UnpackLog(event, "SupplyChainSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsMetaData contains all meta data concerning the Reports contract.
var ReportsMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"contractBondVault\",\"name\":\"vault_\",\"type\":\"address\"},{\"internalType\":\"contractSupplyChain\",\"name\":\"supplyChain_\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"labFee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"internalType\":\"structReports.Params\",\"name\":\"params_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"CannotAccuse\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"CaseAlreadyOpen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"drawBlock\",\"type\":\"uint256\"}],\"name\":\"DrawNotReady\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"drawBlock\",\"type\":\"uint64\"}],\"name\":\"DrawPending\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EvidenceRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidParameter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoDrawPending\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAccused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAssignedLab\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"NotOperational\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"WindowClosed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"WindowOpen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumReports.Status\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"WrongStatus\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"enumReports.Status\",\"name\":\"status\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"atFault\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"rulingHash\",\"type\":\"bytes32\"}],\"name\":\"Closed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"by\",\"type\":\"address\"}],\"name\":\"Contested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"drawBlock\",\"type\":\"uint64\"}],\"name\":\"DrawRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"attempt\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"ruleBy\",\"type\":\"uint64\"}],\"name\":\"LabAssigned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"labFee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structReports.Params\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"ParamsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"enumReports.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"reporter\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"respondBy\",\"type\":\"uint64\"}],\"name\":\"Reported\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_LAB_ATTEMPTS\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"caseCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"closeUncontested\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"concede\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"contest\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"drawLab\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"getCase\",\"outputs\":[{\"components\":[{\"internalType\":\"enumReports.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"enumReports.Status\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"labAttempts\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"reporter\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastLab\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"retirementLab\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"atFault\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"drawBlock\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"rulingHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"labFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"}],\"internalType\":\"structReports.Case\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"name\":\"openVolumeCase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"params\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"labFee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"internalType\":\"structReports.Params\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"reassignLab\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumReports.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"reportUnit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"reportVolume\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"upheld\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"atFault\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"rulingHash\",\"type\":\"bytes32\"}],\"name\":\"rule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"labFee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"internalType\":\"structReports.Params\",\"name\":\"params_\",\"type\":\"tuple\"}],\"name\":\"setParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"contractSupplyChain\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractBondVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60e060405234801561000f575f5ffd5b506040516136d03803806136d083398101604081905261002e91610308565b846001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b61006581610092565b506001600160a01b0380851660805283811660a052821660c052610088816100ae565b5050505050610433565b600180546001600160a01b03191690556100ab8161028a565b50565b805115806100be57506020810151155b806100cb57506040810151155b806100d857506060810151155b806100e857506127108160600151115b806100f557506080810151155b8061010557506113888160800151115b80610112575060a0810151155b806101215750805160a0820151115b8061013f5750600281602001516101389190610414565b8160a00151115b80610155575060c08101516001600160401b0316155b8061016b575060e08101516001600160401b0316155b1561018957604051630309cb8760e51b815260040160405180910390fd5b805160025560208101516003556040808201516004556060820151600555608082015160065560a082015160075560c08201516008805460e08501516001600160401b0390811668010000000000000000026001600160801b0319909216931692909217919091179055517fe7c1db37bc44a08715a7f85f32f2ee7038a940473ac928bd75cf660cb43ce5db9061027f908390815181526020808301519082015260408083015190820152606080830151908201526080808301519082015260a0808301519082015260c0808301516001600160401b039081169183019190915260e09283015116918101919091526101000190565b60405180910390a150565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b03811681146100ab575f5ffd5b80516001600160401b0381168114610303575f5ffd5b919050565b5f5f5f5f5f85870361018081121561031e575f5ffd5b8651610329816102d9565b602088015190965061033a816102d9565b604088015190955061034b816102d9565b606088015190945061035c816102d9565b9250610100607f1982011215610370575f5ffd5b5060405161010081016001600160401b03811182821017156103a057634e487b7160e01b5f52604160045260245ffd5b6040908152608088810151835260a0808a0151602085015260c08a01519284019290925260e0890151606084015261010089015190830152610120880151908201526103ef61014088016102ed565b60c082015261040161016088016102ed565b60e0820152809150509295509295909350565b5f8261042e57634e487b7160e01b5f52601260045260245ffd5b500490565b60805160a05160c0516131a161052f5f395f818161020201528181610bcc01528181611222015281816113f5015281816114b7015281816117af015261277801525f818161030d0152818161062b01528181610722015281816109c301528181610aa301528181610b4701528181611308015281816117170152818161185f0152818161191f0152818161210301528181612194015281816123d9015281816124510152818161263901526126b901525f81816101c3015281816103fc0152818161060901528181610ecb015281816110920152818161113601528181611e7301528181611f040152818161223701526122c601526131a15ff3fe608060405234801561000f575f5ffd5b506004361061013d575f3560e01c8063a5876f0b116100b4578063cff0ab9611610079578063cff0ab96146102c6578063da2d7e95146102db578063e30c3978146102e4578063f2fde38b146102f5578063fbfa77cf14610308578063fcdca05c1461032f575f5ffd5b8063a5876f0b1461025a578063a91a10801461026d578063ac5879d01461028d578063ad21ca7c146102a0578063c488ddae146102b3575f5ffd5b806379ba50971161010557806379ba5097146101b65780637b103999146101be57806388d84b66146101fd5780638da5cb5b146102245780639d1c0bc614610234578063a161121a14610247575f5ffd5b80630b21fe68146101415780633ba7a2ef146101565780633ee6630c146101695780635b39a58b1461019b578063715018a6146101ae575b5f5ffd5b61015461014f366004612978565b610349565b005b610154610164366004612978565b6104ab565b6101886101773660046129a0565b600b6020525f908152604090205481565b6040519081526020015b60405180910390f35b6101546101a93660046129bb565b6107ea565b61015461080c565b61015461082d565b6101e57f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610192565b6101e57f000000000000000000000000000000000000000000000000000000000000000081565b5f546001600160a01b03166101e5565b610154610242366004612978565b61086e565b610154610255366004612978565b610901565b610154610268366004612978565b610c6e565b61028061027b366004612978565b610cbc565b6040516101929190612a0d565b61018861029b366004612b62565b610e99565b6101546102ae366004612b99565b611048565b6101886102c1366004612bde565b6113b3565b6102ce6115ac565b6040516101929190612c16565b61018860095481565b6001546001600160a01b03166101e5565b610154610303366004612c94565b61165d565b6101e57f000000000000000000000000000000000000000000000000000000000000000081565b610337600381565b60405160ff9091168152602001610192565b5f818152600a6020526040902060018154610100900460ff166005811115610373576103736129d5565b1415801561039c575060028154610100900460ff166005811115610399576103996129d5565b14155b156103ce578054604051630d64047360e21b81526103c591610100900460ff1690600401612caf565b60405180910390fd5b8054604051630dc26ad160e01b8152600160381b90910463ffffffff16600482015233906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015610441573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906104659190612cbd565b6001600160a01b03161461048c57604051639524be0360e01b815260040160405180910390fd5b80546104a7908390600160381b900463ffffffff165f6116cd565b5050565b5f6104b7826002611a3c565b6001810154909150600160401b90046001600160401b03165f036104ee57604051630ffa996b60e01b815260040160405180910390fd5b60018101545f9061050e90600160401b90046001600160401b0316611aa5565b90505f81900361058c57610520611ae8565b60018301805467ffffffffffffffff60401b1916600160401b6001600160401b03938416810291909117918290556040519104909116815283907fdf614fa882a4a89ce26ba7e4dd349f67b7ad957a1cb0967ba454fa37e983e8159060200160405180910390a2505050565b815482906002906105a59062010000900460ff16612cec565b82546101009290920a60ff818102199093169183160217909155825460408051602081018590529081018690526201000090910490911660608201525f9060800160408051601f1981840301815291905280516020909101208354909150610674907f0000000000000000000000000000000000000000000000000000000000000000907f000000000000000000000000000000000000000000000000000000000000000090849063ffffffff63010000008204811691600160981b8104821691600160781b90910416611af9565b835463ffffffff91909116600160581b0263ffffffff60581b1990911617835560018301805467ffffffffffffffff60401b191690556008546106c790600160401b90046001600160401b031642612d0a565b60018401805467ffffffffffffffff19166001600160401b03929092169190911790558254600160581b900463ffffffff161561078257825460405163dab8baf160e01b8152600160581b90910463ffffffff1660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063dab8baf1906024015f604051808303815f87803b15801561076b575f5ffd5b505af115801561077d573d5f5f3e3d5ffd5b505050505b825460018401546040805162010000840460ff1681526001600160401b039092166020830152600160581b90920463ffffffff169186917f62738cfb2751c966185c50f4895fc82980e27bff0df1f8b629ccefb1d55de2e4910160405180910390a350505050565b6107f2611c7c565b61080961080436839003830183612dba565b611caa565b50565b610814611c7c565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b031681146108655760405163118cdaa760e01b81526001600160a01b03821660048201526024016103c5565b61080981611e2c565b5f61087a826001611a3c565b905061088581611e45565b60018101546001600160401b031642106108c35760018101546040516305bd3a4960e51b81526001600160401b0390911660048201526024016103c5565b60405133815282907f83da03a3557faf4aa576e925fefa7a4981c2b1b2351feb88cd9784c93f4aa1a99060200160405180910390a26104a782611fb8565b5f61090d826002611a3c565b6001810154909150600160401b90046001600160401b03161561095a576001810154604051631e386cbf60e01b8152600160401b9091046001600160401b031660048201526024016103c5565b60018101546001600160401b031642101561099957600181015460405163adc9513160e01b81526001600160401b0390911660048201526024016103c5565b8054600160581b900463ffffffff1615610a57578054600682015460405163d80e130560e01b81527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169263d80e130592610a1592600160581b90920463ffffffff16915f90819081908190600401612e36565b6020604051808303815f875af1158015610a31573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610a559190612e6e565b505b805460036201000090910460ff161015610b0c578054600160581b900463ffffffff1615610b0357805460405163a1ea34ef60e01b8152600160581b90910463ffffffff1660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a1ea34ef906024015f604051808303815f87803b158015610aec575f5ffd5b505af1158015610afe573d5f5f3e3d5ffd5b505050505b6104a782611fb8565b610b198260055f8061207d565b80546005820154604051634a7ace9560e01b8152630100000090920463ffffffff16600483015260248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690634a7ace95906044015f604051808303815f87803b158015610b90575f5ffd5b505af1158015610ba2573d5f5f3e3d5ffd5b50505050600281015415610c2c576002810154604051639957e7f160e01b815260048101919091527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690639957e7f1906024015f604051808303815f87803b158015610c15575f5ffd5b505af1158015610c27573d5f5f3e3d5ffd5b505050505b5f827f85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca660055f5f604051610c6293929190612e85565b60405180910390a35050565b5f610c7a826001611a3c565b60018101549091506001600160401b031642101561048c57600181015460405163adc9513160e01b81526001600160401b0390911660048201526024016103c5565b610d49604080516102208101909152805f81526020015f81525f6020820181905260408201819052606082018190526080820181905260a0820181905260c0820181905260e08201819052610100820181905261012082018190526101408201819052610160820181905261018082018190526101a082018190526101c082018190526101e09091015290565b5f828152600a602052604090819020815161022081019092528054829060ff166002811115610d7a57610d7a6129d5565b6002811115610d8b57610d8b6129d5565b81528154602090910190610100900460ff166005811115610dae57610dae6129d5565b6005811115610dbf57610dbf6129d5565b8152815460ff62010000820416602083015263ffffffff6301000000820481166040840152600160381b820481166060840152600160581b820481166080840152600160781b8204811660a0840152600160981b8204811660c0840152600160b81b9091041660e082015260018201546001600160401b03808216610100840152600160401b9091041661012082015260028201546101408201526003820154610160820152600482015461018082015260058201546101a082015260068201546101c08201526007909101546101e09091015292915050565b5f5f610ea3612221565b60405163c160b51560e01b815263ffffffff861660048201529091505f906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063c160b51590602401602060405180830381865afa158015610f10573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610f349190612ea4565b90506001816005811115610f4a57610f4a6129d5565b14158015610f6a57506002816005811115610f6757610f676129d5565b14155b8015610f8857506003816005811115610f8557610f856129d5565b14155b8015610fa657506004816005811115610fa357610fa36129d5565b14155b15610fcc57604051632a56172960e11b815263ffffffff861660048201526024016103c5565b63ffffffff85165f908152600b6020526040902054156110195763ffffffff85165f908152600b602052604090819020549051637b9b489d60e01b815260048101919091526024016103c5565b611027600283875f8861235f565b63ffffffff9095165f908152600b6020526040902085905550929392505050565b5f611054856002611a3c565b8054909150600160581b900463ffffffff16158061110c5750805460405162b6115360e31b8152336004820152600160581b90910463ffffffff16907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa1580156110df573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906111039190612ec2565b63ffffffff1614155b806111a957508054604051635e19b30560e01b8152600160581b90910463ffffffff1660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa158015611183573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906111a79190612edd565b155b156111c757604051630c9c471d60e31b815260040160405180910390fd5b5f8290036111e85760405163eb8bf73b60e01b815260040160405180910390fd5b83156113a25760028101545f901561129857600282015460405163a7f60f4d60e01b8152600481019190915263ffffffff851660248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a7f60f4d90604401602060405180830381865afa15801561126f573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906112939190612edd565b6112ad565b815463ffffffff858116600160381b90920416145b9050806112d557604051632a56172960e11b815263ffffffff851660048201526024016103c5565b6112e08685856116cd565b8154600160981b900463ffffffff161561139c57815460035460405163d80e130560e01b81527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169263d80e13059261135a92600160981b90920463ffffffff16915f90819081908190600401612e36565b6020604051808303815f875af1158015611376573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061139a9190612e6e565b505b506113ac565b6113ac85836125ee565b5050505050565b5f60028560028111156113c8576113c86129d5565b036113e657604051630309cb8760e51b815260040160405180910390fd5b5f6113ef612221565b90505f5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663ec13cc7b886040518263ffffffff1660e01b815260040161144191815260200190565b60408051808303815f875af115801561145c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906114809190612ef8565b915091508563ffffffff165f03611495578195505b60405163a7f60f4d60e01b81526004810188905263ffffffff871660248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a7f60f4d90604401602060405180830381865afa158015611504573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906115289190612edd565b61154d57604051632a56172960e11b815263ffffffff871660048201526024016103c5565b61155a8884888a8961235f565b5f818152600a60205260409020805463ffffffff808516600160981b0263ffffffff60981b1990921691909117909155909450868116908316146115a1576115a184611fb8565b505050949350505050565b6115fe6040518061010001604052805f81526020015f81526020015f81526020015f81526020015f81526020015f81526020015f6001600160401b031681526020015f6001600160401b031681525090565b50604080516101008101825260025481526003546020820152600454918101919091526005546060820152600654608082015260075460a08201526008546001600160401b0380821660c0840152600160401b9091041660e082015290565b611665611c7c565b600180546001600160a01b0383166001600160a01b031990911681179091556116955f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b5f838152600a6020526040902060026116e9856003868661207d565b81546005830154604051634a7ace9560e01b8152630100000090920463ffffffff16600483015260248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690634a7ace95906044015f604051808303815f87803b158015611760575f5ffd5b505af1158015611772573d5f5f3e3d5ffd5b50505060028301545f9150156118325760028281015490840154604051633291b80b60e11b8152600481019190915263ffffffff871660248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906365237016906044016020604051808303815f875af11580156117fd573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906118219190612e6e565b61182b9190612f30565b90506118e0565b6003820154604051639f3280f560e01b815263ffffffff8716600482015261271091906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690639f3280f59060240160a060405180830381865afa1580156118a4573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906118c89190612f47565b516118d39190612f30565b6118dd9190612fd7565b90505b6118ee81836001015461281f565b835490915063ffffffff86811663010000009092041614801561191d57600584015461191a9083612fea565b91505b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663d80e13058784846119675787546301000000900463ffffffff16611969565b5f5b6004888101548a5460068c015460405160e089901b6001600160e01b03191681526119a697969594600160581b90930463ffffffff169201612e36565b6020604051808303815f875af11580156119c2573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906119e69190612e6e565b6007850181905560405163ffffffff88169189917f85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca691611a2b91600391908b90612e85565b60405180910390a350505050505050565b5f828152600a60205260409020816005811115611a5b57611a5b6129d5565b8154610100900460ff166005811115611a7657611a766129d5565b14611a9f578054604051630d64047360e21b81526103c591610100900460ff1690600401612caf565b92915050565b5f816001600160401b03164311611ada5760405163635df11960e11b81526001600160401b03831660048201526024016103c5565b506001600160401b03164090565b5f611af4436001612d0a565b905090565b5f5f876001600160a01b03166333b2cee06040518163ffffffff1660e01b81526004015f60405180830381865afa158015611b36573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f19168201604052611b5d9190810190612ffd565b90505f80805b8351811015611c2b575f848281518110611b7f57611b7f6130af565b60200260200101519050611b948c8c83612831565b1580611bab57508863ffffffff168163ffffffff16145b80611bc157508763ffffffff168163ffffffff16145b15611bcc5750611c23565b8663ffffffff168163ffffffff1603611be85760019250611c21565b808585611bf4816130c3565b965081518110611c0657611c066130af565b602002602001019063ffffffff16908163ffffffff16815250505b505b600101611b63565b508115611c5f5782611c3d838a6130db565b81518110611c4d57611c4d6130af565b60200260200101519350505050611c72565b80611c6a575f611c6c565b845b93505050505b9695505050505050565b5f546001600160a01b03163314611ca85760405163118cdaa760e01b81523360048201526024016103c5565b565b80511580611cba57506020810151155b80611cc757506040810151155b80611cd457506060810151155b80611ce457506127108160600151115b80611cf157506080810151155b80611d0157506113888160800151115b80611d0e575060a0810151155b80611d1d5750805160a0820151115b80611d3b575060028160200151611d349190612fd7565b8160a00151115b80611d51575060c08101516001600160401b0316155b80611d67575060e08101516001600160401b0316155b15611d8557604051630309cb8760e51b815260040160405180910390fd5b805160025560208101516003556040808201516004556060820151600555608082015160065560a082015160075560c08201516008805460e08501516001600160401b03908116600160401b026fffffffffffffffffffffffffffffffff19909216931692909217919091179055517fe7c1db37bc44a08715a7f85f32f2ee7038a940473ac928bd75cf660cb43ce5db90611e21908390612c16565b60405180910390a150565b600180546001600160a01b031916905561080981612929565b8054604051630dc26ad160e01b8152600160381b90910463ffffffff16600482015233906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015611eb8573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611edc9190612cbd565b6001600160a01b031603611eed5750565b60405163c011b1c360e01b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c011b1c3906024016040805180830381865afa158015611f50573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611f7491906130ee565b905080602001511580611f9a57508154815163ffffffff908116600160381b9092041614155b156104a757604051639524be0360e01b815260040160405180910390fd5b5f818152600a60205260409020805472ffffffffffffffff000000000000000000ff00198116600160581b61020061ff001990931683170463ffffffff16600160781b0263ffffffff60581b191617178155612012611ae8565b60018201805467ffffffffffffffff60401b1916600160401b6001600160401b03938416810291909117918290556040519104909116815282907fdf614fa882a4a89ce26ba7e4dd349f67b7ad957a1cb0967ba454fa37e983e8159060200160405180910390a25050565b5f848152600a6020526040902080548490829061ff0019166101008360058111156120aa576120aa6129d5565b0217905550805463ffffffff848116600160b81b0263ffffffff60b81b1990921691909117808355600480840185905560405163a1ea34ef60e01b8152600160381b909204909216918101919091526001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063a1ea34ef906024015f604051808303815f87803b158015612144575f5ffd5b505af1158015612156573d5f5f3e3d5ffd5b50508254600160581b900463ffffffff161591506121f4905057805460405163a1ea34ef60e01b8152600160581b90910463ffffffff1660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a1ea34ef906024015f604051808303815f87803b1580156121dd575f5ffd5b505af11580156121ef573d5f5f3e3d5ffd5b505050505b60028101545f036113ac5754600160381b900463ffffffff165f908152600b602052604081205550505050565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa158015612284573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906122a89190612ec2565b604051635e19b30560e01b815263ffffffff821660048201529091507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa158015612313573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906123379190612edd565b61235c57604051632a0fa95960e01b815263ffffffff821660048201526024016103c5565b90565b5f8181036123805760405163eb8bf73b60e01b815260040160405180910390fd5b8363ffffffff168563ffffffff16036123b457604051632a56172960e11b815263ffffffff851660048201526024016103c5565b600254604051631440254b60e31b815263ffffffff87166004820152602481018290527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a2012a58906044015f604051808303815f87803b158015612422575f5ffd5b505af1158015612434573d5f5f3e3d5ffd5b505060405163dab8baf160e01b815263ffffffff881660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316925063dab8baf191506024015f604051808303815f87803b15801561249c575f5ffd5b505af11580156124ae573d5f5f3e3d5ffd5b5050505060095f81546124c0906130c3565b91829055505f818152600a602052604090208054919350908890829060ff191660018360028111156124f4576124f46129d5565b021790555080546affffffffffffffff00ff001916630100000063ffffffff898116919091026affffffff00000000000000191691909117600160381b91881691909102176101001781556002810185905560038101849055600581018290556007546006820155600854612572906001600160401b031642612d0a565b60018201805467ffffffffffffffff19166001600160401b0392909216918217905560405163ffffffff88811692908a169186917f1df00a22e167622b61b5d6ae29ccabfe9122ddddd76956dc81e680e0be29dcee916125db918e918c9133918d918c9161314c565b60405180910390a4505095945050505050565b5f828152600a602052604081209061260b9084906004908561207d565b80546005820154604051634a7ace9560e01b8152630100000090920463ffffffff16600483015260248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690634a7ace95906044015f604051808303815f87803b158015612682575f5ffd5b505af1158015612694573d5f5f3e3d5ffd5b505082546005840154600685015460405163d80e130560e01b81526001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016955063d80e1305945061270d9363ffffffff63010000008204811694935f938493600160581b900490921691600401612e36565b6020604051808303815f875af1158015612729573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061274d9190612e6e565b60078201556002810154156127d8576002810154604051639957e7f160e01b815260048101919091527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690639957e7f1906024015f604051808303815f87803b1580156127c1575f5ffd5b505af11580156127d3573d5f5f3e3d5ffd5b505050505b5f837f85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca6600484600701548660405161281293929190612e85565b60405180910390a3505050565b5f8282188284110282185b9392505050565b5f63ffffffff8216158015906128ae5750604051635e19b30560e01b815263ffffffff831660048201526001600160a01b03851690635e19b30590602401602060405180830381865afa15801561288a573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906128ae9190612edd565b8015612921575060405163d6b6224f60e01b815263ffffffff831660048201526001600160a01b0384169063d6b6224f90602401602060405180830381865afa1580156128fd573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906129219190612edd565b949350505050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f60208284031215612988575f5ffd5b5035919050565b63ffffffff81168114610809575f5ffd5b5f602082840312156129b0575f5ffd5b813561282a8161298f565b5f6101008284031280156129cd575f5ffd5b509092915050565b634e487b7160e01b5f52602160045260245ffd5b600381106129f9576129f96129d5565b9052565b600681106129f9576129f96129d5565b5f61022082019050612a208284516129e9565b6020830151612a3260208401826129fd565b506040830151612a47604084018260ff169052565b506060830151612a5f606084018263ffffffff169052565b506080830151612a77608084018263ffffffff169052565b5060a0830151612a8f60a084018263ffffffff169052565b5060c0830151612aa760c084018263ffffffff169052565b5060e0830151612abf60e084018263ffffffff169052565b50610100830151612ad961010084018263ffffffff169052565b50610120830151612af66101208401826001600160401b03169052565b50610140830151612b136101408401826001600160401b03169052565b506101608301516101608301526101808301516101808301526101a08301516101a08301526101c08301516101c08301526101e08301516101e083015261020083015161020083015292915050565b5f5f60408385031215612b73575f5ffd5b8235612b7e8161298f565b946020939093013593505050565b8015158114610809575f5ffd5b5f5f5f5f60808587031215612bac575f5ffd5b843593506020850135612bbe81612b8c565b92506040850135612bce8161298f565b9396929550929360600135925050565b5f5f5f5f60808587031215612bf1575f5ffd5b843560038110612bff575f5ffd5b9350602085013592506040850135612bce8161298f565b5f61010082019050825182526020830151602083015260408301516040830152606083015160608301526080830151608083015260a083015160a08301526001600160401b0360c08401511660c08301526001600160401b0360e08401511660e083015292915050565b6001600160a01b0381168114610809575f5ffd5b5f60208284031215612ca4575f5ffd5b813561282a81612c80565b60208101611a9f82846129fd565b5f60208284031215612ccd575f5ffd5b815161282a81612c80565b634e487b7160e01b5f52601160045260245ffd5b5f60ff821660ff8103612d0157612d01612cd8565b60010192915050565b6001600160401b038181168382160190811115611a9f57611a9f612cd8565b634e487b7160e01b5f52604160045260245ffd5b60405161010081016001600160401b0381118282101715612d6057612d60612d29565b60405290565b604051601f8201601f191681016001600160401b0381118282101715612d8e57612d8e612d29565b604052919050565b6001600160401b0381168114610809575f5ffd5b8035612db581612d96565b919050565b5f610100828403128015612dcc575f5ffd5b50612dd5612d3d565b823581526020808401359082015260408084013590820152606080840135908201526080808401359082015260a0808401359082015260c0830135612e1981612d96565b60c0820152612e2a60e08401612daa565b60e08201529392505050565b63ffffffff9687168152602081019590955292851660408501526060840191909152909216608082015260a081019190915260c00190565b5f60208284031215612e7e575f5ffd5b5051919050565b60608101612e9382866129fd565b602082019390935260400152919050565b5f60208284031215612eb4575f5ffd5b81516006811061282a575f5ffd5b5f60208284031215612ed2575f5ffd5b815161282a8161298f565b5f60208284031215612eed575f5ffd5b815161282a81612b8c565b5f5f60408385031215612f09575f5ffd5b8251612f148161298f565b6020840151909250612f258161298f565b809150509250929050565b8082028115828204841417611a9f57611a9f612cd8565b5f60a0828403128015612f58575f5ffd5b5060405160a081016001600160401b0381118282101715612f7b57612f7b612d29565b6040908152835182526020808501519083015283810151908201526060830151612fa481612d96565b60608201526080830151612fb78161298f565b60808201529392505050565b634e487b7160e01b5f52601260045260245ffd5b5f82612fe557612fe5612fc3565b500490565b80820180821115611a9f57611a9f612cd8565b5f6020828403121561300d575f5ffd5b81516001600160401b03811115613022575f5ffd5b8201601f81018413613032575f5ffd5b80516001600160401b0381111561304b5761304b612d29565b8060051b61305b60208201612d66565b91825260208184018101929081019087841115613076575f5ffd5b6020850194505b838510156130a457845192506130928361298f565b8282526020948501949091019061307d565b979650505050505050565b634e487b7160e01b5f52603260045260245ffd5b5f600182016130d4576130d4612cd8565b5060010190565b5f826130e9576130e9612fc3565b500690565b5f60408284031280156130ff575f5ffd5b50604080519081016001600160401b038111828210171561312257613122612d29565b60405282516131308161298f565b8152602083015161314081612b8c565b60208201529392505050565b60c0810161315a82896129e9565b60208201969096526001600160a01b03949094166040850152606084019290925260808301526001600160401b031660a09091015291905056fea164736f6c6343000827000a",
}

// ReportsABI is the input ABI used to generate the binding from.
// Deprecated: Use ReportsMetaData.ABI instead.
var ReportsABI = ReportsMetaData.ABI

// ReportsBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ReportsMetaData.Bin instead.
var ReportsBin = ReportsMetaData.Bin

// DeployReports deploys a new Ethereum contract, binding an instance of Reports to it.
func DeployReports(auth *bind.TransactOpts, backend bind.ContractBackend, governance common.Address, registry_ common.Address, vault_ common.Address, supplyChain_ common.Address, params_ ReportsParams) (common.Address, *types.Transaction, *Reports, error) {
	parsed, err := ReportsMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ReportsBin), backend, governance, registry_, vault_, supplyChain_, params_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Reports{ReportsCaller: ReportsCaller{contract: contract}, ReportsTransactor: ReportsTransactor{contract: contract}, ReportsFilterer: ReportsFilterer{contract: contract}}, nil
}

// Reports is an auto generated Go binding around an Ethereum contract.
type Reports struct {
	ReportsCaller     // Read-only binding to the contract
	ReportsTransactor // Write-only binding to the contract
	ReportsFilterer   // Log filterer for contract events
}

// ReportsCaller is an auto generated read-only Go binding around an Ethereum contract.
type ReportsCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReportsTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ReportsTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReportsFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ReportsFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ReportsSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ReportsSession struct {
	Contract     *Reports          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ReportsCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ReportsCallerSession struct {
	Contract *ReportsCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// ReportsTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ReportsTransactorSession struct {
	Contract     *ReportsTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// ReportsRaw is an auto generated low-level Go binding around an Ethereum contract.
type ReportsRaw struct {
	Contract *Reports // Generic contract binding to access the raw methods on
}

// ReportsCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ReportsCallerRaw struct {
	Contract *ReportsCaller // Generic read-only contract binding to access the raw methods on
}

// ReportsTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ReportsTransactorRaw struct {
	Contract *ReportsTransactor // Generic write-only contract binding to access the raw methods on
}

// NewReports creates a new instance of Reports, bound to a specific deployed contract.
func NewReports(address common.Address, backend bind.ContractBackend) (*Reports, error) {
	contract, err := bindReports(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Reports{ReportsCaller: ReportsCaller{contract: contract}, ReportsTransactor: ReportsTransactor{contract: contract}, ReportsFilterer: ReportsFilterer{contract: contract}}, nil
}

// NewReportsCaller creates a new read-only instance of Reports, bound to a specific deployed contract.
func NewReportsCaller(address common.Address, caller bind.ContractCaller) (*ReportsCaller, error) {
	contract, err := bindReports(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ReportsCaller{contract: contract}, nil
}

// NewReportsTransactor creates a new write-only instance of Reports, bound to a specific deployed contract.
func NewReportsTransactor(address common.Address, transactor bind.ContractTransactor) (*ReportsTransactor, error) {
	contract, err := bindReports(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ReportsTransactor{contract: contract}, nil
}

// NewReportsFilterer creates a new log filterer instance of Reports, bound to a specific deployed contract.
func NewReportsFilterer(address common.Address, filterer bind.ContractFilterer) (*ReportsFilterer, error) {
	contract, err := bindReports(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ReportsFilterer{contract: contract}, nil
}

// bindReports binds a generic wrapper to an already deployed contract.
func bindReports(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ReportsMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Reports *ReportsRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Reports.Contract.ReportsCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Reports *ReportsRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reports.Contract.ReportsTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Reports *ReportsRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Reports.Contract.ReportsTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Reports *ReportsCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Reports.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Reports *ReportsTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reports.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Reports *ReportsTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Reports.Contract.contract.Transact(opts, method, params...)
}

// MAXLABATTEMPTS is a free data retrieval call binding the contract method 0xfcdca05c.
//
// Solidity: function MAX_LAB_ATTEMPTS() view returns(uint8)
func (_Reports *ReportsCaller) MAXLABATTEMPTS(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "MAX_LAB_ATTEMPTS")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// MAXLABATTEMPTS is a free data retrieval call binding the contract method 0xfcdca05c.
//
// Solidity: function MAX_LAB_ATTEMPTS() view returns(uint8)
func (_Reports *ReportsSession) MAXLABATTEMPTS() (uint8, error) {
	return _Reports.Contract.MAXLABATTEMPTS(&_Reports.CallOpts)
}

// MAXLABATTEMPTS is a free data retrieval call binding the contract method 0xfcdca05c.
//
// Solidity: function MAX_LAB_ATTEMPTS() view returns(uint8)
func (_Reports *ReportsCallerSession) MAXLABATTEMPTS() (uint8, error) {
	return _Reports.Contract.MAXLABATTEMPTS(&_Reports.CallOpts)
}

// CaseCount is a free data retrieval call binding the contract method 0xda2d7e95.
//
// Solidity: function caseCount() view returns(uint256)
func (_Reports *ReportsCaller) CaseCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "caseCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CaseCount is a free data retrieval call binding the contract method 0xda2d7e95.
//
// Solidity: function caseCount() view returns(uint256)
func (_Reports *ReportsSession) CaseCount() (*big.Int, error) {
	return _Reports.Contract.CaseCount(&_Reports.CallOpts)
}

// CaseCount is a free data retrieval call binding the contract method 0xda2d7e95.
//
// Solidity: function caseCount() view returns(uint256)
func (_Reports *ReportsCallerSession) CaseCount() (*big.Int, error) {
	return _Reports.Contract.CaseCount(&_Reports.CallOpts)
}

// GetCase is a free data retrieval call binding the contract method 0xa91a1080.
//
// Solidity: function getCase(uint256 caseId) view returns((uint8,uint8,uint8,uint32,uint32,uint32,uint32,uint32,uint32,uint64,uint64,bytes32,bytes32,bytes32,uint256,uint256,uint256))
func (_Reports *ReportsCaller) GetCase(opts *bind.CallOpts, caseId *big.Int) (ReportsCase, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "getCase", caseId)

	if err != nil {
		return *new(ReportsCase), err
	}

	out0 := *abi.ConvertType(out[0], new(ReportsCase)).(*ReportsCase)

	return out0, err

}

// GetCase is a free data retrieval call binding the contract method 0xa91a1080.
//
// Solidity: function getCase(uint256 caseId) view returns((uint8,uint8,uint8,uint32,uint32,uint32,uint32,uint32,uint32,uint64,uint64,bytes32,bytes32,bytes32,uint256,uint256,uint256))
func (_Reports *ReportsSession) GetCase(caseId *big.Int) (ReportsCase, error) {
	return _Reports.Contract.GetCase(&_Reports.CallOpts, caseId)
}

// GetCase is a free data retrieval call binding the contract method 0xa91a1080.
//
// Solidity: function getCase(uint256 caseId) view returns((uint8,uint8,uint8,uint32,uint32,uint32,uint32,uint32,uint32,uint64,uint64,bytes32,bytes32,bytes32,uint256,uint256,uint256))
func (_Reports *ReportsCallerSession) GetCase(caseId *big.Int) (ReportsCase, error) {
	return _Reports.Contract.GetCase(&_Reports.CallOpts, caseId)
}

// OpenVolumeCase is a free data retrieval call binding the contract method 0x3ee6630c.
//
// Solidity: function openVolumeCase(uint32 ) view returns(uint256)
func (_Reports *ReportsCaller) OpenVolumeCase(opts *bind.CallOpts, arg0 uint32) (*big.Int, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "openVolumeCase", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OpenVolumeCase is a free data retrieval call binding the contract method 0x3ee6630c.
//
// Solidity: function openVolumeCase(uint32 ) view returns(uint256)
func (_Reports *ReportsSession) OpenVolumeCase(arg0 uint32) (*big.Int, error) {
	return _Reports.Contract.OpenVolumeCase(&_Reports.CallOpts, arg0)
}

// OpenVolumeCase is a free data retrieval call binding the contract method 0x3ee6630c.
//
// Solidity: function openVolumeCase(uint32 ) view returns(uint256)
func (_Reports *ReportsCallerSession) OpenVolumeCase(arg0 uint32) (*big.Int, error) {
	return _Reports.Contract.OpenVolumeCase(&_Reports.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Reports *ReportsCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Reports *ReportsSession) Owner() (common.Address, error) {
	return _Reports.Contract.Owner(&_Reports.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Reports *ReportsCallerSession) Owner() (common.Address, error) {
	return _Reports.Contract.Owner(&_Reports.CallOpts)
}

// Params is a free data retrieval call binding the contract method 0xcff0ab96.
//
// Solidity: function params() view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64))
func (_Reports *ReportsCaller) Params(opts *bind.CallOpts) (ReportsParams, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "params")

	if err != nil {
		return *new(ReportsParams), err
	}

	out0 := *abi.ConvertType(out[0], new(ReportsParams)).(*ReportsParams)

	return out0, err

}

// Params is a free data retrieval call binding the contract method 0xcff0ab96.
//
// Solidity: function params() view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64))
func (_Reports *ReportsSession) Params() (ReportsParams, error) {
	return _Reports.Contract.Params(&_Reports.CallOpts)
}

// Params is a free data retrieval call binding the contract method 0xcff0ab96.
//
// Solidity: function params() view returns((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64))
func (_Reports *ReportsCallerSession) Params() (ReportsParams, error) {
	return _Reports.Contract.Params(&_Reports.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_Reports *ReportsCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_Reports *ReportsSession) PendingOwner() (common.Address, error) {
	return _Reports.Contract.PendingOwner(&_Reports.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_Reports *ReportsCallerSession) PendingOwner() (common.Address, error) {
	return _Reports.Contract.PendingOwner(&_Reports.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Reports *ReportsCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Reports *ReportsSession) Registry() (common.Address, error) {
	return _Reports.Contract.Registry(&_Reports.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_Reports *ReportsCallerSession) Registry() (common.Address, error) {
	return _Reports.Contract.Registry(&_Reports.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_Reports *ReportsCaller) RenounceOwnership(opts *bind.CallOpts) error {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "renounceOwnership")

	if err != nil {
		return err
	}

	return err

}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_Reports *ReportsSession) RenounceOwnership() error {
	return _Reports.Contract.RenounceOwnership(&_Reports.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_Reports *ReportsCallerSession) RenounceOwnership() error {
	return _Reports.Contract.RenounceOwnership(&_Reports.CallOpts)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_Reports *ReportsCaller) SupplyChain(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "supplyChain")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_Reports *ReportsSession) SupplyChain() (common.Address, error) {
	return _Reports.Contract.SupplyChain(&_Reports.CallOpts)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_Reports *ReportsCallerSession) SupplyChain() (common.Address, error) {
	return _Reports.Contract.SupplyChain(&_Reports.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_Reports *ReportsCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Reports.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_Reports *ReportsSession) Vault() (common.Address, error) {
	return _Reports.Contract.Vault(&_Reports.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_Reports *ReportsCallerSession) Vault() (common.Address, error) {
	return _Reports.Contract.Vault(&_Reports.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_Reports *ReportsTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_Reports *ReportsSession) AcceptOwnership() (*types.Transaction, error) {
	return _Reports.Contract.AcceptOwnership(&_Reports.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_Reports *ReportsTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _Reports.Contract.AcceptOwnership(&_Reports.TransactOpts)
}

// CloseUncontested is a paid mutator transaction binding the contract method 0xa5876f0b.
//
// Solidity: function closeUncontested(uint256 caseId) returns()
func (_Reports *ReportsTransactor) CloseUncontested(opts *bind.TransactOpts, caseId *big.Int) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "closeUncontested", caseId)
}

// CloseUncontested is a paid mutator transaction binding the contract method 0xa5876f0b.
//
// Solidity: function closeUncontested(uint256 caseId) returns()
func (_Reports *ReportsSession) CloseUncontested(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.CloseUncontested(&_Reports.TransactOpts, caseId)
}

// CloseUncontested is a paid mutator transaction binding the contract method 0xa5876f0b.
//
// Solidity: function closeUncontested(uint256 caseId) returns()
func (_Reports *ReportsTransactorSession) CloseUncontested(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.CloseUncontested(&_Reports.TransactOpts, caseId)
}

// Concede is a paid mutator transaction binding the contract method 0x0b21fe68.
//
// Solidity: function concede(uint256 caseId) returns()
func (_Reports *ReportsTransactor) Concede(opts *bind.TransactOpts, caseId *big.Int) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "concede", caseId)
}

// Concede is a paid mutator transaction binding the contract method 0x0b21fe68.
//
// Solidity: function concede(uint256 caseId) returns()
func (_Reports *ReportsSession) Concede(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.Concede(&_Reports.TransactOpts, caseId)
}

// Concede is a paid mutator transaction binding the contract method 0x0b21fe68.
//
// Solidity: function concede(uint256 caseId) returns()
func (_Reports *ReportsTransactorSession) Concede(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.Concede(&_Reports.TransactOpts, caseId)
}

// Contest is a paid mutator transaction binding the contract method 0x9d1c0bc6.
//
// Solidity: function contest(uint256 caseId) returns()
func (_Reports *ReportsTransactor) Contest(opts *bind.TransactOpts, caseId *big.Int) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "contest", caseId)
}

// Contest is a paid mutator transaction binding the contract method 0x9d1c0bc6.
//
// Solidity: function contest(uint256 caseId) returns()
func (_Reports *ReportsSession) Contest(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.Contest(&_Reports.TransactOpts, caseId)
}

// Contest is a paid mutator transaction binding the contract method 0x9d1c0bc6.
//
// Solidity: function contest(uint256 caseId) returns()
func (_Reports *ReportsTransactorSession) Contest(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.Contest(&_Reports.TransactOpts, caseId)
}

// DrawLab is a paid mutator transaction binding the contract method 0x3ba7a2ef.
//
// Solidity: function drawLab(uint256 caseId) returns()
func (_Reports *ReportsTransactor) DrawLab(opts *bind.TransactOpts, caseId *big.Int) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "drawLab", caseId)
}

// DrawLab is a paid mutator transaction binding the contract method 0x3ba7a2ef.
//
// Solidity: function drawLab(uint256 caseId) returns()
func (_Reports *ReportsSession) DrawLab(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.DrawLab(&_Reports.TransactOpts, caseId)
}

// DrawLab is a paid mutator transaction binding the contract method 0x3ba7a2ef.
//
// Solidity: function drawLab(uint256 caseId) returns()
func (_Reports *ReportsTransactorSession) DrawLab(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.DrawLab(&_Reports.TransactOpts, caseId)
}

// ReassignLab is a paid mutator transaction binding the contract method 0xa161121a.
//
// Solidity: function reassignLab(uint256 caseId) returns()
func (_Reports *ReportsTransactor) ReassignLab(opts *bind.TransactOpts, caseId *big.Int) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "reassignLab", caseId)
}

// ReassignLab is a paid mutator transaction binding the contract method 0xa161121a.
//
// Solidity: function reassignLab(uint256 caseId) returns()
func (_Reports *ReportsSession) ReassignLab(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.ReassignLab(&_Reports.TransactOpts, caseId)
}

// ReassignLab is a paid mutator transaction binding the contract method 0xa161121a.
//
// Solidity: function reassignLab(uint256 caseId) returns()
func (_Reports *ReportsTransactorSession) ReassignLab(caseId *big.Int) (*types.Transaction, error) {
	return _Reports.Contract.ReassignLab(&_Reports.TransactOpts, caseId)
}

// ReportUnit is a paid mutator transaction binding the contract method 0xc488ddae.
//
// Solidity: function reportUnit(uint8 kind, bytes32 unitId, uint32 accused, bytes32 evidenceHash) returns(uint256 caseId)
func (_Reports *ReportsTransactor) ReportUnit(opts *bind.TransactOpts, kind uint8, unitId [32]byte, accused uint32, evidenceHash [32]byte) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "reportUnit", kind, unitId, accused, evidenceHash)
}

// ReportUnit is a paid mutator transaction binding the contract method 0xc488ddae.
//
// Solidity: function reportUnit(uint8 kind, bytes32 unitId, uint32 accused, bytes32 evidenceHash) returns(uint256 caseId)
func (_Reports *ReportsSession) ReportUnit(kind uint8, unitId [32]byte, accused uint32, evidenceHash [32]byte) (*types.Transaction, error) {
	return _Reports.Contract.ReportUnit(&_Reports.TransactOpts, kind, unitId, accused, evidenceHash)
}

// ReportUnit is a paid mutator transaction binding the contract method 0xc488ddae.
//
// Solidity: function reportUnit(uint8 kind, bytes32 unitId, uint32 accused, bytes32 evidenceHash) returns(uint256 caseId)
func (_Reports *ReportsTransactorSession) ReportUnit(kind uint8, unitId [32]byte, accused uint32, evidenceHash [32]byte) (*types.Transaction, error) {
	return _Reports.Contract.ReportUnit(&_Reports.TransactOpts, kind, unitId, accused, evidenceHash)
}

// ReportVolume is a paid mutator transaction binding the contract method 0xac5879d0.
//
// Solidity: function reportVolume(uint32 accused, bytes32 evidenceHash) returns(uint256 caseId)
func (_Reports *ReportsTransactor) ReportVolume(opts *bind.TransactOpts, accused uint32, evidenceHash [32]byte) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "reportVolume", accused, evidenceHash)
}

// ReportVolume is a paid mutator transaction binding the contract method 0xac5879d0.
//
// Solidity: function reportVolume(uint32 accused, bytes32 evidenceHash) returns(uint256 caseId)
func (_Reports *ReportsSession) ReportVolume(accused uint32, evidenceHash [32]byte) (*types.Transaction, error) {
	return _Reports.Contract.ReportVolume(&_Reports.TransactOpts, accused, evidenceHash)
}

// ReportVolume is a paid mutator transaction binding the contract method 0xac5879d0.
//
// Solidity: function reportVolume(uint32 accused, bytes32 evidenceHash) returns(uint256 caseId)
func (_Reports *ReportsTransactorSession) ReportVolume(accused uint32, evidenceHash [32]byte) (*types.Transaction, error) {
	return _Reports.Contract.ReportVolume(&_Reports.TransactOpts, accused, evidenceHash)
}

// Rule is a paid mutator transaction binding the contract method 0xad21ca7c.
//
// Solidity: function rule(uint256 caseId, bool upheld, uint32 atFault, bytes32 rulingHash) returns()
func (_Reports *ReportsTransactor) Rule(opts *bind.TransactOpts, caseId *big.Int, upheld bool, atFault uint32, rulingHash [32]byte) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "rule", caseId, upheld, atFault, rulingHash)
}

// Rule is a paid mutator transaction binding the contract method 0xad21ca7c.
//
// Solidity: function rule(uint256 caseId, bool upheld, uint32 atFault, bytes32 rulingHash) returns()
func (_Reports *ReportsSession) Rule(caseId *big.Int, upheld bool, atFault uint32, rulingHash [32]byte) (*types.Transaction, error) {
	return _Reports.Contract.Rule(&_Reports.TransactOpts, caseId, upheld, atFault, rulingHash)
}

// Rule is a paid mutator transaction binding the contract method 0xad21ca7c.
//
// Solidity: function rule(uint256 caseId, bool upheld, uint32 atFault, bytes32 rulingHash) returns()
func (_Reports *ReportsTransactorSession) Rule(caseId *big.Int, upheld bool, atFault uint32, rulingHash [32]byte) (*types.Transaction, error) {
	return _Reports.Contract.Rule(&_Reports.TransactOpts, caseId, upheld, atFault, rulingHash)
}

// SetParams is a paid mutator transaction binding the contract method 0x5b39a58b.
//
// Solidity: function setParams((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64) params_) returns()
func (_Reports *ReportsTransactor) SetParams(opts *bind.TransactOpts, params_ ReportsParams) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "setParams", params_)
}

// SetParams is a paid mutator transaction binding the contract method 0x5b39a58b.
//
// Solidity: function setParams((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64) params_) returns()
func (_Reports *ReportsSession) SetParams(params_ ReportsParams) (*types.Transaction, error) {
	return _Reports.Contract.SetParams(&_Reports.TransactOpts, params_)
}

// SetParams is a paid mutator transaction binding the contract method 0x5b39a58b.
//
// Solidity: function setParams((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64) params_) returns()
func (_Reports *ReportsTransactorSession) SetParams(params_ ReportsParams) (*types.Transaction, error) {
	return _Reports.Contract.SetParams(&_Reports.TransactOpts, params_)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Reports *ReportsTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Reports *ReportsSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Reports.Contract.TransferOwnership(&_Reports.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Reports *ReportsTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Reports.Contract.TransferOwnership(&_Reports.TransactOpts, newOwner)
}

// ReportsClosedIterator is returned from FilterClosed and is used to iterate over the raw logs and unpacked data for Closed events raised by the Reports contract.
type ReportsClosedIterator struct {
	Event *ReportsClosed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsClosedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsClosed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsClosed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsClosedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsClosedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsClosed represents a Closed event raised by the Reports contract.
type ReportsClosed struct {
	CaseId     *big.Int
	Status     uint8
	AtFault    uint32
	Penalty    *big.Int
	RulingHash [32]byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterClosed is a free log retrieval operation binding the contract event 0x85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca6.
//
// Solidity: event Closed(uint256 indexed caseId, uint8 status, uint32 indexed atFault, uint256 penalty, bytes32 rulingHash)
func (_Reports *ReportsFilterer) FilterClosed(opts *bind.FilterOpts, caseId []*big.Int, atFault []uint32) (*ReportsClosedIterator, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	var atFaultRule []interface{}
	for _, atFaultItem := range atFault {
		atFaultRule = append(atFaultRule, atFaultItem)
	}

	logs, sub, err := _Reports.contract.FilterLogs(opts, "Closed", caseIdRule, atFaultRule)
	if err != nil {
		return nil, err
	}
	return &ReportsClosedIterator{contract: _Reports.contract, event: "Closed", logs: logs, sub: sub}, nil
}

// WatchClosed is a free log subscription operation binding the contract event 0x85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca6.
//
// Solidity: event Closed(uint256 indexed caseId, uint8 status, uint32 indexed atFault, uint256 penalty, bytes32 rulingHash)
func (_Reports *ReportsFilterer) WatchClosed(opts *bind.WatchOpts, sink chan<- *ReportsClosed, caseId []*big.Int, atFault []uint32) (event.Subscription, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	var atFaultRule []interface{}
	for _, atFaultItem := range atFault {
		atFaultRule = append(atFaultRule, atFaultItem)
	}

	logs, sub, err := _Reports.contract.WatchLogs(opts, "Closed", caseIdRule, atFaultRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsClosed)
				if err := _Reports.contract.UnpackLog(event, "Closed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseClosed is a log parse operation binding the contract event 0x85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca6.
//
// Solidity: event Closed(uint256 indexed caseId, uint8 status, uint32 indexed atFault, uint256 penalty, bytes32 rulingHash)
func (_Reports *ReportsFilterer) ParseClosed(log types.Log) (*ReportsClosed, error) {
	event := new(ReportsClosed)
	if err := _Reports.contract.UnpackLog(event, "Closed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsContestedIterator is returned from FilterContested and is used to iterate over the raw logs and unpacked data for Contested events raised by the Reports contract.
type ReportsContestedIterator struct {
	Event *ReportsContested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsContestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsContested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsContested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsContestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsContestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsContested represents a Contested event raised by the Reports contract.
type ReportsContested struct {
	CaseId *big.Int
	By     common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterContested is a free log retrieval operation binding the contract event 0x83da03a3557faf4aa576e925fefa7a4981c2b1b2351feb88cd9784c93f4aa1a9.
//
// Solidity: event Contested(uint256 indexed caseId, address by)
func (_Reports *ReportsFilterer) FilterContested(opts *bind.FilterOpts, caseId []*big.Int) (*ReportsContestedIterator, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	logs, sub, err := _Reports.contract.FilterLogs(opts, "Contested", caseIdRule)
	if err != nil {
		return nil, err
	}
	return &ReportsContestedIterator{contract: _Reports.contract, event: "Contested", logs: logs, sub: sub}, nil
}

// WatchContested is a free log subscription operation binding the contract event 0x83da03a3557faf4aa576e925fefa7a4981c2b1b2351feb88cd9784c93f4aa1a9.
//
// Solidity: event Contested(uint256 indexed caseId, address by)
func (_Reports *ReportsFilterer) WatchContested(opts *bind.WatchOpts, sink chan<- *ReportsContested, caseId []*big.Int) (event.Subscription, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	logs, sub, err := _Reports.contract.WatchLogs(opts, "Contested", caseIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsContested)
				if err := _Reports.contract.UnpackLog(event, "Contested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseContested is a log parse operation binding the contract event 0x83da03a3557faf4aa576e925fefa7a4981c2b1b2351feb88cd9784c93f4aa1a9.
//
// Solidity: event Contested(uint256 indexed caseId, address by)
func (_Reports *ReportsFilterer) ParseContested(log types.Log) (*ReportsContested, error) {
	event := new(ReportsContested)
	if err := _Reports.contract.UnpackLog(event, "Contested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsDrawRequestedIterator is returned from FilterDrawRequested and is used to iterate over the raw logs and unpacked data for DrawRequested events raised by the Reports contract.
type ReportsDrawRequestedIterator struct {
	Event *ReportsDrawRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsDrawRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsDrawRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsDrawRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsDrawRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsDrawRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsDrawRequested represents a DrawRequested event raised by the Reports contract.
type ReportsDrawRequested struct {
	CaseId    *big.Int
	DrawBlock uint64
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDrawRequested is a free log retrieval operation binding the contract event 0xdf614fa882a4a89ce26ba7e4dd349f67b7ad957a1cb0967ba454fa37e983e815.
//
// Solidity: event DrawRequested(uint256 indexed caseId, uint64 drawBlock)
func (_Reports *ReportsFilterer) FilterDrawRequested(opts *bind.FilterOpts, caseId []*big.Int) (*ReportsDrawRequestedIterator, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	logs, sub, err := _Reports.contract.FilterLogs(opts, "DrawRequested", caseIdRule)
	if err != nil {
		return nil, err
	}
	return &ReportsDrawRequestedIterator{contract: _Reports.contract, event: "DrawRequested", logs: logs, sub: sub}, nil
}

// WatchDrawRequested is a free log subscription operation binding the contract event 0xdf614fa882a4a89ce26ba7e4dd349f67b7ad957a1cb0967ba454fa37e983e815.
//
// Solidity: event DrawRequested(uint256 indexed caseId, uint64 drawBlock)
func (_Reports *ReportsFilterer) WatchDrawRequested(opts *bind.WatchOpts, sink chan<- *ReportsDrawRequested, caseId []*big.Int) (event.Subscription, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	logs, sub, err := _Reports.contract.WatchLogs(opts, "DrawRequested", caseIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsDrawRequested)
				if err := _Reports.contract.UnpackLog(event, "DrawRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDrawRequested is a log parse operation binding the contract event 0xdf614fa882a4a89ce26ba7e4dd349f67b7ad957a1cb0967ba454fa37e983e815.
//
// Solidity: event DrawRequested(uint256 indexed caseId, uint64 drawBlock)
func (_Reports *ReportsFilterer) ParseDrawRequested(log types.Log) (*ReportsDrawRequested, error) {
	event := new(ReportsDrawRequested)
	if err := _Reports.contract.UnpackLog(event, "DrawRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsLabAssignedIterator is returned from FilterLabAssigned and is used to iterate over the raw logs and unpacked data for LabAssigned events raised by the Reports contract.
type ReportsLabAssignedIterator struct {
	Event *ReportsLabAssigned // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsLabAssignedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsLabAssigned)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsLabAssigned)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsLabAssignedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsLabAssignedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsLabAssigned represents a LabAssigned event raised by the Reports contract.
type ReportsLabAssigned struct {
	CaseId  *big.Int
	Lab     uint32
	Attempt uint8
	RuleBy  uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLabAssigned is a free log retrieval operation binding the contract event 0x62738cfb2751c966185c50f4895fc82980e27bff0df1f8b629ccefb1d55de2e4.
//
// Solidity: event LabAssigned(uint256 indexed caseId, uint32 indexed lab, uint8 attempt, uint64 ruleBy)
func (_Reports *ReportsFilterer) FilterLabAssigned(opts *bind.FilterOpts, caseId []*big.Int, lab []uint32) (*ReportsLabAssignedIterator, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}
	var labRule []interface{}
	for _, labItem := range lab {
		labRule = append(labRule, labItem)
	}

	logs, sub, err := _Reports.contract.FilterLogs(opts, "LabAssigned", caseIdRule, labRule)
	if err != nil {
		return nil, err
	}
	return &ReportsLabAssignedIterator{contract: _Reports.contract, event: "LabAssigned", logs: logs, sub: sub}, nil
}

// WatchLabAssigned is a free log subscription operation binding the contract event 0x62738cfb2751c966185c50f4895fc82980e27bff0df1f8b629ccefb1d55de2e4.
//
// Solidity: event LabAssigned(uint256 indexed caseId, uint32 indexed lab, uint8 attempt, uint64 ruleBy)
func (_Reports *ReportsFilterer) WatchLabAssigned(opts *bind.WatchOpts, sink chan<- *ReportsLabAssigned, caseId []*big.Int, lab []uint32) (event.Subscription, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}
	var labRule []interface{}
	for _, labItem := range lab {
		labRule = append(labRule, labItem)
	}

	logs, sub, err := _Reports.contract.WatchLogs(opts, "LabAssigned", caseIdRule, labRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsLabAssigned)
				if err := _Reports.contract.UnpackLog(event, "LabAssigned", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLabAssigned is a log parse operation binding the contract event 0x62738cfb2751c966185c50f4895fc82980e27bff0df1f8b629ccefb1d55de2e4.
//
// Solidity: event LabAssigned(uint256 indexed caseId, uint32 indexed lab, uint8 attempt, uint64 ruleBy)
func (_Reports *ReportsFilterer) ParseLabAssigned(log types.Log) (*ReportsLabAssigned, error) {
	event := new(ReportsLabAssigned)
	if err := _Reports.contract.UnpackLog(event, "LabAssigned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the Reports contract.
type ReportsOwnershipTransferStartedIterator struct {
	Event *ReportsOwnershipTransferStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsOwnershipTransferStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsOwnershipTransferStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the Reports contract.
type ReportsOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_Reports *ReportsFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ReportsOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Reports.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ReportsOwnershipTransferStartedIterator{contract: _Reports.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_Reports *ReportsFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *ReportsOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Reports.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsOwnershipTransferStarted)
				if err := _Reports.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_Reports *ReportsFilterer) ParseOwnershipTransferStarted(log types.Log) (*ReportsOwnershipTransferStarted, error) {
	event := new(ReportsOwnershipTransferStarted)
	if err := _Reports.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Reports contract.
type ReportsOwnershipTransferredIterator struct {
	Event *ReportsOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsOwnershipTransferred represents a OwnershipTransferred event raised by the Reports contract.
type ReportsOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Reports *ReportsFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ReportsOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Reports.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ReportsOwnershipTransferredIterator{contract: _Reports.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Reports *ReportsFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ReportsOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Reports.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsOwnershipTransferred)
				if err := _Reports.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Reports *ReportsFilterer) ParseOwnershipTransferred(log types.Log) (*ReportsOwnershipTransferred, error) {
	event := new(ReportsOwnershipTransferred)
	if err := _Reports.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsParamsSetIterator is returned from FilterParamsSet and is used to iterate over the raw logs and unpacked data for ParamsSet events raised by the Reports contract.
type ReportsParamsSetIterator struct {
	Event *ReportsParamsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsParamsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsParamsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsParamsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsParamsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsParamsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsParamsSet represents a ParamsSet event raised by the Reports contract.
type ReportsParamsSet struct {
	Params ReportsParams
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterParamsSet is a free log retrieval operation binding the contract event 0xe7c1db37bc44a08715a7f85f32f2ee7038a940473ac928bd75cf660cb43ce5db.
//
// Solidity: event ParamsSet((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64) params)
func (_Reports *ReportsFilterer) FilterParamsSet(opts *bind.FilterOpts) (*ReportsParamsSetIterator, error) {

	logs, sub, err := _Reports.contract.FilterLogs(opts, "ParamsSet")
	if err != nil {
		return nil, err
	}
	return &ReportsParamsSetIterator{contract: _Reports.contract, event: "ParamsSet", logs: logs, sub: sub}, nil
}

// WatchParamsSet is a free log subscription operation binding the contract event 0xe7c1db37bc44a08715a7f85f32f2ee7038a940473ac928bd75cf660cb43ce5db.
//
// Solidity: event ParamsSet((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64) params)
func (_Reports *ReportsFilterer) WatchParamsSet(opts *bind.WatchOpts, sink chan<- *ReportsParamsSet) (event.Subscription, error) {

	logs, sub, err := _Reports.contract.WatchLogs(opts, "ParamsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsParamsSet)
				if err := _Reports.contract.UnpackLog(event, "ParamsSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseParamsSet is a log parse operation binding the contract event 0xe7c1db37bc44a08715a7f85f32f2ee7038a940473ac928bd75cf660cb43ce5db.
//
// Solidity: event ParamsSet((uint256,uint256,uint256,uint256,uint256,uint256,uint64,uint64) params)
func (_Reports *ReportsFilterer) ParseParamsSet(log types.Log) (*ReportsParamsSet, error) {
	event := new(ReportsParamsSet)
	if err := _Reports.contract.UnpackLog(event, "ParamsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ReportsReportedIterator is returned from FilterReported and is used to iterate over the raw logs and unpacked data for Reported events raised by the Reports contract.
type ReportsReportedIterator struct {
	Event *ReportsReported // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ReportsReportedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ReportsReported)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ReportsReported)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ReportsReportedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ReportsReportedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ReportsReported represents a Reported event raised by the Reports contract.
type ReportsReported struct {
	CaseId       *big.Int
	Kind         uint8
	Reporter     uint32
	Accused      uint32
	UnitId       [32]byte
	Worker       common.Address
	EvidenceHash [32]byte
	Stake        *big.Int
	RespondBy    uint64
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterReported is a free log retrieval operation binding the contract event 0x1df00a22e167622b61b5d6ae29ccabfe9122ddddd76956dc81e680e0be29dcee.
//
// Solidity: event Reported(uint256 indexed caseId, uint8 kind, uint32 indexed reporter, uint32 indexed accused, bytes32 unitId, address worker, bytes32 evidenceHash, uint256 stake, uint64 respondBy)
func (_Reports *ReportsFilterer) FilterReported(opts *bind.FilterOpts, caseId []*big.Int, reporter []uint32, accused []uint32) (*ReportsReportedIterator, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	var reporterRule []interface{}
	for _, reporterItem := range reporter {
		reporterRule = append(reporterRule, reporterItem)
	}
	var accusedRule []interface{}
	for _, accusedItem := range accused {
		accusedRule = append(accusedRule, accusedItem)
	}

	logs, sub, err := _Reports.contract.FilterLogs(opts, "Reported", caseIdRule, reporterRule, accusedRule)
	if err != nil {
		return nil, err
	}
	return &ReportsReportedIterator{contract: _Reports.contract, event: "Reported", logs: logs, sub: sub}, nil
}

// WatchReported is a free log subscription operation binding the contract event 0x1df00a22e167622b61b5d6ae29ccabfe9122ddddd76956dc81e680e0be29dcee.
//
// Solidity: event Reported(uint256 indexed caseId, uint8 kind, uint32 indexed reporter, uint32 indexed accused, bytes32 unitId, address worker, bytes32 evidenceHash, uint256 stake, uint64 respondBy)
func (_Reports *ReportsFilterer) WatchReported(opts *bind.WatchOpts, sink chan<- *ReportsReported, caseId []*big.Int, reporter []uint32, accused []uint32) (event.Subscription, error) {

	var caseIdRule []interface{}
	for _, caseIdItem := range caseId {
		caseIdRule = append(caseIdRule, caseIdItem)
	}

	var reporterRule []interface{}
	for _, reporterItem := range reporter {
		reporterRule = append(reporterRule, reporterItem)
	}
	var accusedRule []interface{}
	for _, accusedItem := range accused {
		accusedRule = append(accusedRule, accusedItem)
	}

	logs, sub, err := _Reports.contract.WatchLogs(opts, "Reported", caseIdRule, reporterRule, accusedRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ReportsReported)
				if err := _Reports.contract.UnpackLog(event, "Reported", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseReported is a log parse operation binding the contract event 0x1df00a22e167622b61b5d6ae29ccabfe9122ddddd76956dc81e680e0be29dcee.
//
// Solidity: event Reported(uint256 indexed caseId, uint8 kind, uint32 indexed reporter, uint32 indexed accused, bytes32 unitId, address worker, bytes32 evidenceHash, uint256 stake, uint64 respondBy)
func (_Reports *ReportsFilterer) ParseReported(log types.Log) (*ReportsReported, error) {
	event := new(ReportsReported)
	if err := _Reports.contract.UnpackLog(event, "Reported", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainMetaData contains all meta data concerning the SupplyChain contract.
var SupplyChainMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"contractBondVault\",\"name\":\"vault_\",\"type\":\"address\"},{\"internalType\":\"contractVolumePolicy\",\"name\":\"policy_\",\"type\":\"address\"},{\"internalType\":\"contractPrescriptions\",\"name\":\"prescriptions_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lockPerDose_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"excessMultiplier_\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"challengeWindow\",\"type\":\"uint64\"}],\"internalType\":\"structSupplyChain.RetirementRules\",\"name\":\"retirementRules_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BadBatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"DifferentLabs\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"}],\"name\":\"DrawLapsed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"}],\"name\":\"DrawNotLapsed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"drawBlock\",\"type\":\"uint256\"}],\"name\":\"DrawNotReady\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidParameter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAssignedLab\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"custodian\",\"type\":\"uint32\"}],\"name\":\"NotCustodian\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"name\":\"NotEnoughDoses\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"NotOperational\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"recipient\",\"type\":\"uint32\"}],\"name\":\"NotRecipient\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotReports\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"}],\"name\":\"NothingToFinalize\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"from\",\"type\":\"uint8\"},{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"to\",\"type\":\"uint8\"}],\"name\":\"RouteNotAllowed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"surcharge\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"SurchargeAboveLimit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"notBefore\",\"type\":\"uint64\"}],\"name\":\"TooEarly\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"TooManyHandlers\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"UnitExists\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"UnitIsFrozen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"UnitOpened\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"},{\"internalType\":\"enumSupplyChain.RetirementStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"WrongRetirementStatus\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"WrongRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"enumSupplyChain.Status\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"WrongStatus\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"byOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"HandoffEnded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lockPerDose\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"excessMultiplier\",\"type\":\"uint256\"}],\"name\":\"LockRatesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"reports\",\"type\":\"address\"}],\"name\":\"ReportsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"drawBlock\",\"type\":\"uint64\"}],\"name\":\"RetirementDrawRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"ruleBy\",\"type\":\"uint64\"}],\"name\":\"RetirementLabAssigned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"reasonHash\",\"type\":\"bytes32\"}],\"name\":\"RetirementRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"confirmed\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"RetirementRuled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"challengeWindow\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structSupplyChain.RetirementRules\",\"name\":\"rules\",\"type\":\"tuple\"}],\"name\":\"RetirementRulesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"fromOrg\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"toOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"excessDoses\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"surcharge\",\"type\":\"uint256\"}],\"name\":\"SignedIn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"fromOrg\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"toOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"SignedOut\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"UnitCommissioned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"atFaultOrg\",\"type\":\"uint32\"}],\"name\":\"UnitCondemned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"orderId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"name\":\"UnitDispensed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"frozen\",\"type\":\"bool\"}],\"name\":\"UnitFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"}],\"name\":\"UnitRetired\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_BATCH\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_HANDLERS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LOCK_PER_DOSE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"id\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"}],\"name\":\"assignLapsedRetirement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"bytes32[]\",\"name\":\"serialHashes\",\"type\":\"bytes32[]\"}],\"name\":\"commission\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"atFaultOrg\",\"type\":\"uint32\"}],\"name\":\"condemn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"faultLock\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"dispense\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"id\",\"type\":\"uint32\"}],\"name\":\"drawRetirementLab\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"}],\"name\":\"endHandoff\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"excessMultiplier\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"id\",\"type\":\"uint32\"}],\"name\":\"finalizeRetirement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"freeze\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"custodian\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"retirementLab\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"id\",\"type\":\"uint32\"}],\"name\":\"getRetirement\",\"outputs\":[{\"components\":[{\"internalType\":\"enumSupplyChain.RetirementStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastLab\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"drawBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"}],\"internalType\":\"structSupplyChain.Retirement\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"getUnit\",\"outputs\":[{\"components\":[{\"internalType\":\"enumSupplyChain.Status\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"disputed\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"custodian\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"recipient\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"dispensed\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"receivedPeriod\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"retirementId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"retirementLab\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"maxSurcharge\",\"type\":\"uint256\"}],\"internalType\":\"structSupplyChain.Unit\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"handlersOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"locked\",\"type\":\"uint256\"}],\"internalType\":\"structSupplyChain.Handler[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"hasHandled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"lockOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lockPerDose\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"policy\",\"outputs\":[{\"internalType\":\"contractVolumePolicy\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"prescriptions\",\"outputs\":[{\"internalType\":\"contractPrescriptions\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"id\",\"type\":\"uint32\"}],\"name\":\"reassignRetirementLab\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reports\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"},{\"internalType\":\"bytes32\",\"name\":\"reasonHash\",\"type\":\"bytes32\"}],\"name\":\"requestRetirement\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"id\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"retirementCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"retirementRules\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"challengeWindow\",\"type\":\"uint64\"}],\"internalType\":\"structSupplyChain.RetirementRules\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"id\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"confirmed\",\"type\":\"bool\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"ruleRetirement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"lockPerDose_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"excessMultiplier_\",\"type\":\"uint256\"}],\"name\":\"setLockRates\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reports_\",\"type\":\"address\"}],\"name\":\"setReports\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"challengeWindow\",\"type\":\"uint64\"}],\"internalType\":\"structSupplyChain.RetirementRules\",\"name\":\"rules\",\"type\":\"tuple\"}],\"name\":\"setRetirementRules\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"}],\"name\":\"signIn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"},{\"internalType\":\"uint32\",\"name\":\"toOrg\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"maxSurcharge\",\"type\":\"uint256\"}],\"name\":\"signOut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"unfreeze\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"manufacturerId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"serialHash\",\"type\":\"bytes32\"}],\"name\":\"unitIdOf\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractBondVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x610100604052348015610010575f5ffd5b50604051614eb8380380614eb883398101604081905261002f9161032c565b876001600160a01b03811661005d57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b610066816100a6565b506001600160a01b0380881660805286811660a05285811660c052841660e05261009083836100c2565b61009981610150565b5050505050505050610444565b600180546001600160a01b03191690556100bf816102ae565b50565b8115806100d8575069d3c21bcecceda100000082115b806100e1575080155b806100ec5750606481115b1561010a57604051630309cb8760e51b815260040160405180910390fd5b6003829055600481905560408051838152602081018390527e1ae2476f9251d0b20351d22af87de70c9849fffe473e3750fddf721ec43e09910160405180910390a15050565b80511580610169575060208101516001600160401b0316155b8061017f575060408101516001600160401b0316155b80610200575060a0516001600160a01b031663a7ab69616040518163ffffffff1660e01b8152600401602060405180830381865afa1580156101c3573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906101e79190610424565b6001600160401b031681604001516001600160401b0316115b1561021e57604051630309cb8760e51b815260040160405180910390fd5b805160078190556020808301805160088054604080880180516001600160401b0390811668010000000000000000026001600160801b0319909416958116959095179290921790925581519586529251821693850193909352905116908201527f7ae3a2be0e18819d3973fc4110de24ff7f7950df5911c807bb6eb73406794a059060600160405180910390a150565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b03811681146100bf575f5ffd5b80516001600160401b0381168114610327575f5ffd5b919050565b5f5f5f5f5f5f5f5f888a03610140811215610345575f5ffd5b8951610350816102fd565b60208b0151909950610361816102fd565b60408b0151909850610372816102fd565b60608b0151909750610383816102fd565b60808b0151909650610394816102fd565b60a08b015160c08c015191965094509250606060df19820112156103b6575f5ffd5b50604051606081016001600160401b03811182821017156103e557634e487b7160e01b5f52604160045260245ffd5b60405260e08a015181526103fc6101008b01610311565b602082015261040e6101208b01610311565b6040820152809150509295985092959890939650565b5f60208284031215610434575f5ffd5b61043d82610311565b9392505050565b60805160a05160c05160e0516149456105735f395f818161065e015261232f01525f818161025d015281816112fd0152818161145701526123f601525f8181610637015281816109eb01528181610c7801528181610d0a015281816110f2015281816116b501528181611f6101528181611fe601528181612af501528181612b9b01528181612d2e015281816131a4015281816132bf015281816135fa015281816137760152613a0d01525f81816104870152818161089d01528181610937015281816110d1015281816111de015281816115e7015281816116940152818161172d01528181611aba01528181611b4601528181611cf801528181611fc5015281816120c00152818161214f015281816122020152818161280d01528181613458015261397a01526149455ff3fe608060405234801561000f575f5ffd5b506004361061023f575f3560e01c80637b10399911610135578063ea530552116100b4578063f2fde38b11610079578063f2fde38b146105f9578063f3ee77881461060c578063fb2f56451461061f578063fbfa77cf14610632578063fe08cdd314610659575f5ffd5b8063ea53055214610549578063ea55de8b14610590578063ec13cc7b146105a3578063eeea79bd146105d3578063efb947c5146105e6575f5ffd5b8063950bff9f116100fa578063950bff9f146104e75780639957e7f1146104ef5780639b8f4b5a14610502578063a7f60f4d14610515578063e30c397814610538575f5ffd5b80637b1039991461048257806381a6fb79146104a95780638933b12b146104bc5780638da5cb5b146104cf57806390604cd4146104df575f5ffd5b80632fb758c2116101c157806365237016116101865780636523701614610443578063655494d514610456578063715018a61461045f578063761b7c7b1461046757806379ba50971461047a575f5ffd5b80632fb758c2146103ee5780633f1d56ef14610401578063404115ae14610414578063498928341461042757806361caba1814610430575f5ffd5b806320bfdfeb1161020757806320bfdfeb146102f357806323fa6b0c1461031357806324a9586c1461033357806325a51f8b146103535780632a93d63314610366575f5ffd5b8063012a072a146102435780630505c8c9146102585780630a0042f71461029c57806316dd24be146102c15780631cb60689146102d4575b5f5ffd5b610256610251366004613dd5565b610680565b005b61027f7f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020015b60405180910390f35b6009546102ac9063ffffffff1681565b60405163ffffffff9091168152602001610293565b6102566102cf366004613dfd565b610868565b6102e569d3c21bcecceda100000081565b604051908152602001610293565b610306610301366004613e3b565b610d73565b6040516102939190613e52565b610326610321366004613e3b565b610df4565b6040516102939190613ece565b610346610341366004613dd5565b610f28565b6040516102939190614007565b610256610361366004613dd5565b611074565b6103bb604080516060810182525f8082526020820181905291810191909152506040805160608101825260075481526008546001600160401b038082166020840152600160401b909104169181019190915290565b60408051825181526020808401516001600160401b03908116918301919091529282015190921690820152606001610293565b6102566103fc3660046140a8565b61118a565b61025661040f366004614108565b6111ac565b610256610422366004614146565b611572565b6102e560045481565b61025661043e366004614108565b61170e565b6102e561045136600461417d565b6118f5565b6102e560035481565b610256611991565b6102e561047536600461417d565b6119b2565b610256611a3d565b61027f7f000000000000000000000000000000000000000000000000000000000000000081565b6102566104b73660046141a0565b611a7e565b6102ac6104ca3660046141f8565b611cd8565b5f546001600160a01b031661027f565b6102e5600881565b6102e5606481565b6102566104fd366004613e3b565b612032565b61025661051036600461423f565b6120aa565b61052861052336600461417d565b612514565b6040519015158152602001610293565b6001546001600160a01b031661027f565b6102e56105573660046142e2565b6040805163ffffffff841660208201529081018290525f9060600160405160208183030381529060405280519060200120905092915050565b60025461027f906001600160a01b031681565b6105b66105b1366004613e3b565b612573565b6040805163ffffffff938416815292909116602083015201610293565b6102566105e1366004614322565b6126ff565b6102566105f436600461433b565b6127ad565b610256610607366004614322565b612a0c565b61025661061a366004613dd5565b612a7c565b61025661062d366004614392565b612c53565b61027f7f000000000000000000000000000000000000000000000000000000000000000081565b61027f7f000000000000000000000000000000000000000000000000000000000000000081565b5f61068c826003612c65565b8054909150600160a81b90046001600160401b03164210156106da57805460405163d606d83f60e01b8152600160a81b9091046001600160401b031660048201526024015b60405180910390fd5b5f8160020180548060200260200160405190810160405280929190818152602001828054801561072757602002820191905f5260205f20905b815481526020019060010190808311610713575b505050505090505f5f5f90505b825181101561083b575f60055f858481518110610753576107536143b2565b602002602001015181526020019081526020015f20905060078081111561077c5761077c613ea6565b815460ff16600781111561079257610792613ea6565b1415806107a557508054610100900460ff165b156107b05750610833565b805460ff191660051781558351600193506107e4908590849081106107d7576107d76143b2565b6020026020010151612cc9565b8563ffffffff168483815181106107fd576107fd6143b2565b60200260200101517f5a0f135012d6ae7412012811365bc20e011631e4709fa9547828c1896220965860405160405180910390a3505b600101610734565b50806108625760405163b06c7b3b60e01b815263ffffffff851660048201526024016106d1565b50505050565b5f610874846002612c65565b805460405162b6115360e31b8152336004820152919250600160281b900463ffffffff169081907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa1580156108ea573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061090e91906143c6565b63ffffffff161415806109aa5750604051635e19b30560e01b815263ffffffff821660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa158015610984573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906109a891906143e1565b155b156109c857604051630c9c471d60e31b815260040160405180910390fd5b838015610a5e575060405163d6b6224f60e01b815263ffffffff821660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063d6b6224f90602401602060405180830381865afa158015610a38573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610a5c91906143e1565b155b15610a8457604051632a0fa95960e01b815263ffffffff821660048201526024016106d1565b83610a90576004610a93565b60035b8254839060ff19166001836004811115610aaf57610aaf613ea6565b0217905550600854610ad190600160401b90046001600160401b031642614410565b82546001600160401b0391909116600160a81b0267ffffffffffffffff60a81b19909116178255600282018054604080516020808402820181019092528281525f9390929091830182828015610b4457602002820191905f5260205f20905b815481526020019060010190808311610b30575b509394505f93505050505b8151811015610c5c575f60055f848481518110610b6e57610b6e6143b2565b602002602001015181526020019081526020015f2090508763ffffffff16815f0160169054906101000a900463ffffffff1663ffffffff1614610bb15750610c54565b8615610bc757805460ff19166007178155610bdc565b805460ff63ffffffff60b01b01191660011781555b8763ffffffff16838381518110610bf557610bf56143b2565b6020908102919091018101516040805163ffffffff8916815233938101939093528a15159083015260608201899052907f783a852a81e27e24a8bfbc9fe56d958fa5e5dfd38a17ddc0f9bd14cee94d1eb89060800160405180910390a3505b600101610b4f565b5060405163a1ea34ef60e01b815263ffffffff831660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a1ea34ef906024015f604051808303815f87803b158015610cc1575f5ffd5b505af1158015610cd3573d5f5f3e3d5ffd5b50508454600186015460405163041b20ff60e31b815261010090920463ffffffff90811660048401528616602483015260448201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031692506320d907f891506064015f604051808303815f87803b158015610d55575f5ffd5b505af1158015610d67573d5f5f3e3d5ffd5b50505050505050505050565b606060065f8381526020019081526020015f20805480602002602001604051908101604052809291908181526020015f905b82821015610de9575f8481526020908190206040805180820190915260028502909101805463ffffffff168252600190810154828401529083529092019101610da5565b505050509050919050565b60408051610160810182525f80825260208201819052918101829052606081018290526080810182905260a0810182905260c0810182905260e08101829052610100810182905261012081018290526101408101919091525f8281526005602052604090819020815161016081019092528054829060ff166007811115610e7d57610e7d613ea6565b6007811115610e8e57610e8e613ea6565b8152815461010080820460ff161515602084015262010000820463ffffffff9081166040850152600160301b830481166060850152600160501b830481166080850152600160701b8304811660a0850152600160901b8304811660c0850152600160b01b8304811660e0850152600160d01b9092049091169082015260018201546101208201526002909101546101409091015292915050565b6040805161010080820183525f808352602080840182905283850182905260608085018390526080850183905260a0850183905260c0850183905260e085015263ffffffff86168252600a90528390208351918201909352825491929091829060ff166004811115610f9c57610f9c613ea6565b6004811115610fad57610fad613ea6565b8152815463ffffffff61010082048116602080850191909152600160281b83048216604080860191909152600160481b840490921660608501526001600160401b03600160681b840481166080860152600160a81b90930490921660a0840152600184015460c084015260028401805482518185028101850190935280835260e090940193919290919083018282801561106457602002820191905f5260205f20905b815481526020019060010190808311611050575b5050505050815250509050919050565b5f611080826001612c65565b80549091505f906110a090600160681b90046001600160401b0316612de1565b90505f8190036110cb576040516325dce1e560e11b815263ffffffff841660048201526024016106d1565b5f6111637f00000000000000000000000000000000000000000000000000000000000000007f0000000000000000000000000000000000000000000000000000000000000000848760405160200161113392919091825263ffffffff16602082015260400190565b60408051808303601f19018152919052805160209091012086545f908190600160481b900463ffffffff16612e24565b90508063ffffffff165f036111805761117b84612fa7565b610862565b610862848261303b565b61119261325a565b6111a96111a436839003830183614492565b613288565b50565b6111b581613417565b5f6111be613442565b90505f600360405163c160b51560e01b815263ffffffff841660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa15801561122b573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061124f91906144fa565b600581111561126057611260613ea6565b1490505f5b8381101561156b575f858583818110611280576112806143b2565b9050602002013590505f61129482866134d7565b805460035491925063ffffffff6201000082048116925f926112bf92600160501b9091041690614518565b90505f5f8715611407578454604051631a4212f360e11b815263ffffffff8b81166004830152600160501b90920490911660248201525f90819081907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063348425e6906044016080604051808303815f875af115801561134b573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061136f919061452f565b8b5463ffffffff60901b1916600160901b63ffffffff831602178c559297509094509250905084156113a9576113a6858484613539565b93505b87600201548411156113e5576002880154604051633eca7abb60e11b8152600481018b90526024810186905260448101919091526064016106d1565b83156113ff576113ff89886113fa878a61456f565b613583565b5050506114c5565b8454600160901b900463ffffffff16156114c5578454604051635c02a15f60e11b815263ffffffff8087166004830152600160501b830481166024830152600160901b90920490911660448201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063b80542be906064015f604051808303815f87803b1580156114a0575f5ffd5b505af11580156114b2573d5f5f3e3d5ffd5b5050865463ffffffff60901b1916875550505b6114d4868a6113fa848761456f565b845469ffffffff0000000000001963ffffffff8b81166201000081029290921669ffffffffffffffff00ff199093169290921760011787555f60028801556040805133815260208101869052908101849052909186169088907f34e58ef541652f3d42a647e44f81b1eb4cc3f75dd87b8051ad17ba64e909508d9060600160405180910390a4505050505050806001019050611265565b5050505050565b61157a61325a565b5f611586836001612c65565b80549091506115a490600160681b90046001600160401b0316612de1565b156115ca5760405163931df61760e01b815263ffffffff841660048201526024016106d1565b600560405163c160b51560e01b815263ffffffff841660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa158015611634573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061165891906144fa565b600581111561166957611669613ea6565b1461168f57604051632b0b8f4360e11b815263ffffffff831660048201526024016106d1565b6116da7f00000000000000000000000000000000000000000000000000000000000000007f0000000000000000000000000000000000000000000000000000000000000000846137db565b6116ff57604051632a0fa95960e01b815263ffffffff831660048201526024016106d1565b611709838361303b565b505050565b61171781613417565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa15801561177a573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061179e91906143c6565b90505f5b82811015610862575f60055f8686858181106117c0576117c06143b2565b9050602002013581526020019081526020015f2090506117fa8585848181106117eb576117eb6143b2565b905060200201358260026138cb565b805463ffffffff84811662010000909204161480159061182b5750805463ffffffff848116600160301b9092041614155b1561187c57848483818110611842576118426143b2565b835460405163e0eb8a6f60e01b8152602092909202909301356004820152600160301b90920463ffffffff166024830152506044016106d1565b805469ffffffff0000000000ff191660011781555f600282015563ffffffff83168585848181106118af576118af6143b2565b60405133815260209182029390930135927f072beea9bdefe20bf096cd8513f69e411b89c01f6afb9356d00d8178f0c1191c92500160405180910390a3506001016117a2565b6002545f906001600160a01b031633146119225760405163050dc5dd60e11b815260040160405180910390fd5b5f83815260056020526040902061193984846119b2565b815469ffffffff00000000ffff19166006178255915061195884612cc9565b60405163ffffffff84169085907f1e598d54189c3549526645eb2cc0a7aee868527f4ed968d69733b40233e7d646905f90a35092915050565b61199961325a565b6040516318bfd51360e31b815260040160405180910390fd5b5f828152600660205260408120815b8154811015611a31578363ffffffff168282815481106119e3576119e36143b2565b5f91825260209091206002909102015463ffffffff1603611a2957818181548110611a1057611a106143b2565b905f5260205f2090600202016001015492505050611a37565b6001016119c1565b505f9150505b92915050565b60015433906001600160a01b03168114611a755760405163118cdaa760e01b81526001600160a01b03821660048201526024016106d1565b6111a981613946565b611a8783613417565b5f611a90613442565b9050611a9b8361395f565b60405163c160b51560e01b815263ffffffff82166004820152611bcb907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa158015611b07573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611b2b91906144fa565b60405163c160b51560e01b815263ffffffff861660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa158015611b93573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611bb791906144fa565b8563ffffffff168463ffffffff1614613aa6565b5f5b84811015611cd0575f611bfa878784818110611beb57611beb6143b2565b90506020020135846001613c67565b8054909150600160701b900463ffffffff1615611c4657868683818110611c2357611c236143b2565b9050602002013560405163038befc360e41b81526004016106d191815260200190565b805469ffffffff0000000000ff1916600160301b63ffffffff87811691820292909217600290811784558301869055908416888885818110611c8a57611c8a6143b2565b60405133815260209182029390930135927fa09b207339881b4701dc86747feaf11c60d7e09a7c0463d46e1df8e93479decb92500160405180910390a450600101611bcd565b505050505050565b5f611ce283613417565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa158015611d45573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611d6991906143c6565b60098054919250905f90611d829063ffffffff16614582565b91906101000a81548163ffffffff021916908363ffffffff160217905591505f60055f87875f818110611db757611db76143b2565b602090810292909201358352508101919091526040015f90812054600160d01b900463ffffffff1691505b85811015611ef5575f611e0f888884818110611e0057611e006143b2565b90506020020135856001613c67565b805490915063ffffffff848116600160d01b9092041614611e5f57878783818110611e3c57611e3c6143b2565b90506020020135604051630c16314960e31b81526004016106d191815260200190565b805463ffffffff8616600160b01b810260ff63ffffffff60b01b0119909216919091176003178255888884818110611e9957611e996143b2565b6040805163ffffffff8a168152336020828101919091529181018c905291029290920135917f68ace1ab11405d3529f5ec12124a810e7b2996de42ace0fdd13c9de62b584aff915060600160405180910390a350600101611de2565b5063ffffffff8084165f908152600a6020526040902080549184166101000264ffffffff001990921691909117815560028101611f338789836145a6565b5060075460018201819055604051631440254b60e31b815263ffffffff8516600482015260248101919091527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a2012a58906044015f604051808303815f87803b158015611faa575f5ffd5b505af1158015611fbc573d5f5f3e3d5ffd5b5050505061200b7f00000000000000000000000000000000000000000000000000000000000000007f0000000000000000000000000000000000000000000000000000000000000000846137db565b1561201f5761201a848361303b565b612028565b61202884612fa7565b5050509392505050565b6002546001600160a01b0316331461205d5760405163050dc5dd60e11b815260040160405180910390fd5b5f818152600560209081526040808320805461ff00191690555191825282917f86ff0360a106050ba1bf141def234fe082c38afc8ce7abc44bac0c70fbb75847910160405180910390a250565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa15801561210d573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061213191906143c6565b604051635e19b30560e01b815263ffffffff821660048201529091507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa15801561219c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906121c091906143e1565b6121e557604051632a0fa95960e01b815263ffffffff821660048201526024016106d1565b600360405163c160b51560e01b815263ffffffff831660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa15801561224f573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061227391906144fa565b600581111561228457612284613ea6565b146122aa57604051632b0b8f4360e11b815263ffffffff821660048201526024016106d1565b5f6122b787836001613c67565b80549091505f906122de9063ffffffff600160701b8204811691600160501b90041661462d565b905063ffffffff871615806122fe57508063ffffffff168763ffffffff16115b1561232b57604051638bd65cc760e01b81526004810189905263ffffffff821660248201526044016106d1565b5f5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663e6acb35e8989898989600101548f6040518763ffffffff1660e01b815260040161238796959493929190614671565b60408051808303815f875af11580156123a2573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906123c69190614762565b60405163737bf36b60e11b815263ffffffff808916600483015280831660248301528c16604482015291935091507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063e6f7e6d6906064015f604051808303815f87803b15801561243f575f5ffd5b505af1158015612451573d5f5f3e3d5ffd5b505085548b9250869150600e90612476908490600160701b900463ffffffff16614785565b92506101000a81548163ffffffff021916908363ffffffff16021790555088836124a0919061462d565b6040805133815263ffffffff8c811660208301528381168284015291519295508492918816918d917f48bbcd24efdc3d189bb9b92e72971f9173e39440027e252e2fb74dd96a14ca59919081900360600190a48263ffffffff165f03610d6757835460ff19166004178455610d678a612cc9565b5f828152600660205260408120815b8154811015611a31578363ffffffff16828281548110612545576125456143b2565b5f91825260209091206002909102015463ffffffff160361256b57600192505050611a37565b600101612523565b6002545f9081906001600160a01b031633146125a25760405163050dc5dd60e11b815260040160405180910390fd5b5f8381526005602052604090208054610100900460ff16156125da57604051631961794f60e31b8152600481018590526024016106d1565b6003815460ff1660078111156125f2576125f2613ea6565b0361261057805460ff63ffffffff60b01b01191660011781556126a7565b6007815460ff16600781111561262857612628613ea6565b03612643578054600160d01b900463ffffffff1691506126a7565b6001815460ff16600781111561265b5761265b613ea6565b1415801561267f57506002815460ff16600781111561267c5761267c613ea6565b14155b156126a757805460405163276065d160e21b81526106d191869160ff909116906004016147a1565b805461ff0019166101001781556040516001815284907f86ff0360a106050ba1bf141def234fe082c38afc8ce7abc44bac0c70fbb758479060200160405180910390a25463ffffffff62010000909104169150915091565b61270761325a565b6002546001600160a01b0316156127315760405163a741a04560e01b815260040160405180910390fd5b6001600160a01b03811661275857604051630309cb8760e51b815260040160405180910390fd5b600280546001600160a01b0319166001600160a01b0383169081179091556040519081527ffabdce0fac8fbe57931df2af5d9cf018fab93e0038ec6000f1630814ba3c1ce0906020015b60405180910390a150565b6127b681613417565b8315806127c7575063ffffffff8316155b156127e557604051630309cb8760e51b815260040160405180910390fd5b5f6127ee613442565b9050600160405163c160b51560e01b815263ffffffff831660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa15801561285a573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061287e91906144fa565b600581111561288f5761288f613ea6565b146128b557604051632b0b8f4360e11b815263ffffffff821660048201526024016106d1565b5f5b82811015611cd0575f612916838686858181106128d6576128d66143b2565b905060200201356040805163ffffffff841660208201529081018290525f9060600160405160208183030381529060405280519060200120905092915050565b5f818152600560205260408120919250815460ff16600781111561293c5761293c613ea6565b1461295d5760405163a6c6a9c360e01b8152600481018390526024016106d1565b805463ffffffff888116600160501b810263ffffffff60501b199288166201000002929092166dffffffff00000000ffffffff00ff1990931692909217176001908117835582018990556003546129bb91849187916113fa91614518565b6040805189815263ffffffff898116602083015233929087169185917f8b18c48cb4e279f1a6a1dd278ab084c621d4d8246016c9e84ef029da44754654910160405180910390a450506001016128b7565b612a1461325a565b600180546001600160a01b0383166001600160a01b03199091168117909155612a445f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b5f612a88826002612c65565b8054909150600160a81b90046001600160401b0316421015612ad157805460405163d606d83f60e01b8152600160a81b9091046001600160401b031660048201526024016106d1565b805460405163a1ea34ef60e01b8152600160281b90910463ffffffff1660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a1ea34ef906024015f604051808303815f87803b158015612b3e575f5ffd5b505af1158015612b50573d5f5f3e3d5ffd5b50508254600184015460405163d80e130560e01b8152600160281b90920463ffffffff16600483015260248201525f60448201819052606482018190526084820181905260a48201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316925063d80e1305915060c4016020604051808303815f875af1158015612beb573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190612c0f91906147b5565b50805468ffffffff000000000019600160481b63ffffffff600160281b84041602166cffffffffffffffff000000000019909116178155612c4f82612fa7565b5050565b612c5b61325a565b612c4f8282613cc6565b63ffffffff82165f908152600a60205260409020816004811115612c8b57612c8b613ea6565b815460ff166004811115612ca157612ca1613ea6565b14611a3757805460405163e33202a360e01b81526106d191859160ff909116906004016147cc565b5f818152600660205260408120905b8154811015611709575f828281548110612cf457612cf46143b2565b905f5260205f2090600202016001015490505f838381548110612d1957612d196143b2565b905f5260205f209060020201600101819055507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316634a7ace95848481548110612d6d57612d6d6143b2565b5f91825260209091206002909102015460405160e083901b6001600160e01b031916815263ffffffff9091166004820152602481018490526044015f604051808303815f87803b158015612dbf575f5ffd5b505af1158015612dd1573d5f5f3e3d5ffd5b5050505050806001019050612cd8565b5f816001600160401b03164311612e165760405163635df11960e11b81526001600160401b03831660048201526024016106d1565b506001600160401b03164090565b5f5f876001600160a01b03166333b2cee06040518163ffffffff1660e01b81526004015f60405180830381865afa158015612e61573d5f5f3e3d5ffd5b505050506040513d5f823e601f3d908101601f19168201604052612e8891908101906147e6565b90505f80805b8351811015612f56575f848281518110612eaa57612eaa6143b2565b60200260200101519050612ebf8c8c836137db565b1580612ed657508863ffffffff168163ffffffff16145b80612eec57508763ffffffff168163ffffffff16145b15612ef75750612f4e565b8663ffffffff168163ffffffff1603612f135760019250612f4c565b808585612f1f8161488d565b965081518110612f3157612f316143b2565b602002602001019063ffffffff16908163ffffffff16815250505b505b600101612e8e565b508115612f8a5782612f68838a6148b9565b81518110612f7857612f786143b2565b60200260200101519350505050612f9d565b80612f95575f612f97565b845b93505050505b9695505050505050565b63ffffffff81165f908152600a60205260409020805460ff19166001178155612fce613d54565b815467ffffffffffffffff60681b1916600160681b6001600160401b03928316810291909117808455604051919004909116815263ffffffff8316907f9747a3af1a7a3fbd84a4d58c535070ccc6470590a2fe5cb67d709ff362cc161b9060200160405180910390a25050565b63ffffffff8281165f908152600a602052604090208054918316600160281b0268ffffffff00000000ff19909216919091176002178155600854613088906001600160401b031642614410565b81546001600160401b0391909116600160a81b0267ffffffffffffffff60a81b19909116178155600281018054604080516020808402820181019092528281525f93909290918301828280156130fb57602002820191905f5260205f20905b8154815260200190600101908083116130e7575b509394505f93505050505b8151811015613188575f60055f848481518110613125576131256143b2565b602002602001015181526020019081526020015f2090508563ffffffff16815f0160169054906101000a900463ffffffff1663ffffffff160361317f57805463ffffffff60d01b1916600160d01b63ffffffff8716021781555b50600101613106565b5060405163dab8baf160e01b815263ffffffff841660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063dab8baf1906024015f604051808303815f87803b1580156131ed575f5ffd5b505af11580156131ff573d5f5f3e3d5ffd5b50508354604051600160a81b9091046001600160401b0316815263ffffffff8681169350871691507fa84334bb4a8fb8cae5a40d1467ea5f2586f4b799ef23f0f9a88f746cc0d827429060200160405180910390a350505050565b5f546001600160a01b031633146132865760405163118cdaa760e01b81523360048201526024016106d1565b565b805115806132a1575060208101516001600160401b0316155b806132b7575060408101516001600160401b0316155b8061335657507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a7ab69616040518163ffffffff1660e01b8152600401602060405180830381865afa158015613319573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061333d91906148cc565b6001600160401b031681604001516001600160401b0316115b1561337457604051630309cb8760e51b815260040160405180910390fd5b80516007556020810151600880546040808501516001600160401b03908116600160401b026fffffffffffffffffffffffffffffffff19909316941693909317179055517f7ae3a2be0e18819d3973fc4110de24ff7f7950df5911c807bb6eb73406794a05906127a29083905f606082019050825182526001600160401b0360208401511660208301526001600160401b03604084015116604083015292915050565b8015806134245750606481115b156111a9576040516321af709760e21b815260040160405180910390fd5b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa1580156134a5573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906134c991906143c6565b90506134d48161395f565b90565b5f8281526005602052604090206134f0838260026138cb565b805463ffffffff838116600160301b9092041614611a3757805460405163e0eb8a6f60e01b815260048101859052600160301b90910463ffffffff1660248201526044016106d1565b5f81156135465781613549565b60015b836004548660035461355b9190614518565b6135659190614518565b61356f9190614518565b61357991906148e7565b90505b9392505050565b5f838152600660205260408120905b81548110156136e1578363ffffffff168282815481106135b4576135b46143b2565b5f91825260209091206002909102015463ffffffff16036136d957828282815481106135e2576135e26143b2565b905f5260205f20906002020160010154101561156b577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a2012a588584848154811061363a5761363a6143b2565b905f5260205f209060020201600101548661365591906148fa565b6040516001600160e01b031960e085901b16815263ffffffff92909216600483015260248201526044015f604051808303815f87803b158015613696575f5ffd5b505af11580156136a8573d5f5f3e3d5ffd5b50505050828282815481106136bf576136bf6143b2565b905f5260205f209060020201600101819055505050505050565b600101613592565b5080546007190161370857604051635c7408a160e11b8152600481018590526024016106d1565b60408051808201825263ffffffff85811680835260208084018781528654600180820189555f8981529390932095516002909102909501805463ffffffff191695909416949094178355925191909201559051631440254b60e31b81526004810191909152602481018390527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a2012a58906044015f604051808303815f87803b1580156137bf575f5ffd5b505af11580156137d1573d5f5f3e3d5ffd5b5050505050505050565b5f63ffffffff8216158015906138585750604051635e19b30560e01b815263ffffffff831660048201526001600160a01b03851690635e19b30590602401602060405180830381865afa158015613834573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061385891906143e1565b8015613579575060405163d6b6224f60e01b815263ffffffff831660048201526001600160a01b0384169063d6b6224f90602401602060405180830381865afa1580156138a7573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061357991906143e1565b8060078111156138dd576138dd613ea6565b825460ff1660078111156138f3576138f3613ea6565b1461391b57815460405163276065d160e21b81526106d191859160ff909116906004016147a1565b8154610100900460ff161561170957604051631961794f60e31b8152600481018490526024016106d1565b600180546001600160a01b03191690556111a981613d65565b604051635e19b30560e01b815263ffffffff821660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa1580156139c7573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906139eb91906143e1565b1580613a80575060405163d6b6224f60e01b815263ffffffff821660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063d6b6224f90602401602060405180830381865afa158015613a5a573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190613a7e91906143e1565b155b156111a957604051632a0fa95960e01b815263ffffffff821660048201526024016106d1565b6001600260035f84158015613c3a5750836005811115613ac857613ac8613ea6565b876005811115613ada57613ada613ea6565b148015613b335750826005811115613af457613af4613ea6565b866005811115613b0657613b06613ea6565b1480613b335750816005811115613b1f57613b1f613ea6565b866005811115613b3157613b31613ea6565b145b80613be25750826005811115613b4b57613b4b613ea6565b876005811115613b5d57613b5d613ea6565b148015613be25750826005811115613b7757613b77613ea6565b866005811115613b8957613b89613ea6565b1480613bb65750816005811115613ba257613ba2613ea6565b866005811115613bb457613bb4613ea6565b145b80613be25750836005811115613bce57613bce613ea6565b866005811115613be057613be0613ea6565b145b80613c3a5750816005811115613bfa57613bfa613ea6565b876005811115613c0c57613c0c613ea6565b148015613c3a5750826005811115613c2657613c26613ea6565b866005811115613c3857613c38613ea6565b145b905080613c5e578686604051630ff379c760e21b81526004016106d192919061491d565b50505050505050565b5f838152600560205260409020613c7f8482846138cb565b805463ffffffff84811662010000909204161461357c57805460405163c2ade71b60e01b8152600481018690526201000090910463ffffffff1660248201526044016106d1565b811580613cdc575069d3c21bcecceda100000082115b80613ce5575080155b80613cf05750606481115b15613d0e57604051630309cb8760e51b815260040160405180910390fd5b6003829055600481905560408051838152602081018390527e1ae2476f9251d0b20351d22af87de70c9849fffe473e3750fddf721ec43e09910160405180910390a15050565b5f613d60436001614410565b905090565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b63ffffffff811681146111a9575f5ffd5b8035613dd081613db4565b919050565b5f60208284031215613de5575f5ffd5b813561357c81613db4565b80151581146111a9575f5ffd5b5f5f5f60608486031215613e0f575f5ffd5b8335613e1a81613db4565b92506020840135613e2a81613df0565b929592945050506040919091013590565b5f60208284031215613e4b575f5ffd5b5035919050565b602080825282518282018190525f918401906040840190835b81811015613e9b578351805163ffffffff1684526020908101518185015290930192604090920191600101613e6b565b509095945050505050565b634e487b7160e01b5f52602160045260245ffd5b60088110613eca57613eca613ea6565b9052565b5f61016082019050613ee1828451613eba565b6020830151613ef4602084018215159052565b506040830151613f0c604084018263ffffffff169052565b506060830151613f24606084018263ffffffff169052565b506080830151613f3c608084018263ffffffff169052565b5060a0830151613f5460a084018263ffffffff169052565b5060c0830151613f6c60c084018263ffffffff169052565b5060e0830151613f8460e084018263ffffffff169052565b50610100830151613f9e61010084018263ffffffff169052565b5061012083015161012083015261014083015161014083015292915050565b60058110613eca57613eca613ea6565b5f8151808452602084019350602083015f5b82811015613ffd578151865260209586019590910190600101613fdf565b5093949350505050565b60208152614019602082018351613fbd565b63ffffffff602083015116604082015263ffffffff60408301511660608201525f6060830151614051608084018263ffffffff169052565b5060808301516001600160401b03811660a08401525060a08301516001600160401b03811660c08401525060c083015160e083015260e0830151610100808401526140a0610120840182613fcd565b949350505050565b5f60608284031280156140b9575f5ffd5b509092915050565b5f5f83601f8401126140d1575f5ffd5b5081356001600160401b038111156140e7575f5ffd5b6020830191508360208260051b8501011115614101575f5ffd5b9250929050565b5f5f60208385031215614119575f5ffd5b82356001600160401b0381111561412e575f5ffd5b61413a858286016140c1565b90969095509350505050565b5f5f60408385031215614157575f5ffd5b823561416281613db4565b9150602083013561417281613db4565b809150509250929050565b5f5f6040838503121561418e575f5ffd5b82359150602083013561417281613db4565b5f5f5f5f606085870312156141b3575f5ffd5b84356001600160401b038111156141c8575f5ffd5b6141d4878288016140c1565b90955093505060208501356141e881613db4565b9396929550929360400135925050565b5f5f5f6040848603121561420a575f5ffd5b83356001600160401b0381111561421f575f5ffd5b61422b868287016140c1565b909790965060209590950135949350505050565b5f5f5f5f5f858703610160811215614255575f5ffd5b86359550602087013561426781613db4565b9450610100603f198201121561427b575f5ffd5b506040860192506101408601356001600160401b0381111561429b575f5ffd5b8601601f810188136142ab575f5ffd5b80356001600160401b038111156142c0575f5ffd5b8860208284010111156142d1575f5ffd5b959894975092955050506020019190565b5f5f604083850312156142f3575f5ffd5b82356142fe81613db4565b946020939093013593505050565b80356001600160a01b0381168114613dd0575f5ffd5b5f60208284031215614332575f5ffd5b61357c8261430c565b5f5f5f5f6060858703121561434e575f5ffd5b84359350602085013561436081613db4565b925060408501356001600160401b0381111561437a575f5ffd5b614386878288016140c1565b95989497509550505050565b5f5f604083850312156143a3575f5ffd5b50508035926020909101359150565b634e487b7160e01b5f52603260045260245ffd5b5f602082840312156143d6575f5ffd5b815161357c81613db4565b5f602082840312156143f1575f5ffd5b815161357c81613df0565b634e487b7160e01b5f52601160045260245ffd5b6001600160401b038181168382160190811115611a3757611a376143fc565b634e487b7160e01b5f52604160045260245ffd5b604051601f8201601f191681016001600160401b038111828210171561446b5761446b61442f565b604052919050565b6001600160401b03811681146111a9575f5ffd5b8035613dd081614473565b5f60608284031280156144a3575f5ffd5b50604051606081016001600160401b03811182821017156144c6576144c661442f565b6040528235815260208301356144db81614473565b602082015260408301356144ee81614473565b60408201529392505050565b5f6020828403121561450a575f5ffd5b81516006811061357c575f5ffd5b8082028115828204841417611a3757611a376143fc565b5f5f5f5f60808587031215614542575f5ffd5b8451602086015160408701516060880151929650909450925061456481614473565b939692955090935050565b80820180821115611a3757611a376143fc565b5f63ffffffff821663ffffffff810361459d5761459d6143fc565b60010192915050565b6001600160401b038311156145bd576145bd61442f565b600160401b8311156145d1576145d161442f565b80548382558084101561460557815f528360205f20018482035f5b81811015614601575f838201556001016145ec565b5050505b505f8181526020812083915b85811015611cd057823582820155602090920191600101614611565b63ffffffff8281168282160390811115611a3757611a376143fc565b81835281816020850137505f828201602090810191909152601f909101601f19169091010190565b5f873560028110158015614683575f5ffd5b5082526146926020890161430c565b6001600160a01b031660208301526146ac60408901613dc5565b63ffffffff166040830152606088810135908301526146cd60808901613dc5565b63ffffffff1660808301526146e460a08901614487565b6001600160401b031660a08301526146fe60c08901614487565b6001600160401b031660c083015260e08881013590830152610180610100830181905261472e9083018789614649565b63ffffffff861661012084015290508361014083015261475761016083018463ffffffff169052565b979650505050505050565b5f5f60408385031215614773575f5ffd5b82519150602083015161417281613db4565b63ffffffff8181168382160190811115611a3757611a376143fc565b8281526040810161357c6020830184613eba565b5f602082840312156147c5575f5ffd5b5051919050565b63ffffffff831681526040810161357c6020830184613fbd565b5f602082840312156147f6575f5ffd5b81516001600160401b0381111561480b575f5ffd5b8201601f8101841361481b575f5ffd5b80516001600160401b038111156148345761483461442f565b8060051b61484460208201614443565b9182526020818401810192908101908784111561485f575f5ffd5b6020850194505b83851015614757578451925061487b83613db4565b82825260209485019490910190614866565b5f6001820161489e5761489e6143fc565b5060010190565b634e487b7160e01b5f52601260045260245ffd5b5f826148c7576148c76148a5565b500690565b5f602082840312156148dc575f5ffd5b815161357c81614473565b5f826148f5576148f56148a5565b500490565b81810381811115611a3757611a376143fc565b60068110613eca57613eca613ea6565b6040810161492b828561490d565b61357c602083018461490d56fea164736f6c6343000827000a",
}

// SupplyChainABI is the input ABI used to generate the binding from.
// Deprecated: Use SupplyChainMetaData.ABI instead.
var SupplyChainABI = SupplyChainMetaData.ABI

// SupplyChainBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use SupplyChainMetaData.Bin instead.
var SupplyChainBin = SupplyChainMetaData.Bin

// DeploySupplyChain deploys a new Ethereum contract, binding an instance of SupplyChain to it.
func DeploySupplyChain(auth *bind.TransactOpts, backend bind.ContractBackend, governance common.Address, registry_ common.Address, vault_ common.Address, policy_ common.Address, prescriptions_ common.Address, lockPerDose_ *big.Int, excessMultiplier_ *big.Int, retirementRules_ SupplyChainRetirementRules) (common.Address, *types.Transaction, *SupplyChain, error) {
	parsed, err := SupplyChainMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(SupplyChainBin), backend, governance, registry_, vault_, policy_, prescriptions_, lockPerDose_, excessMultiplier_, retirementRules_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &SupplyChain{SupplyChainCaller: SupplyChainCaller{contract: contract}, SupplyChainTransactor: SupplyChainTransactor{contract: contract}, SupplyChainFilterer: SupplyChainFilterer{contract: contract}}, nil
}

// SupplyChain is an auto generated Go binding around an Ethereum contract.
type SupplyChain struct {
	SupplyChainCaller     // Read-only binding to the contract
	SupplyChainTransactor // Write-only binding to the contract
	SupplyChainFilterer   // Log filterer for contract events
}

// SupplyChainCaller is an auto generated read-only Go binding around an Ethereum contract.
type SupplyChainCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SupplyChainTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SupplyChainTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SupplyChainFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SupplyChainFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SupplyChainSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SupplyChainSession struct {
	Contract     *SupplyChain      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SupplyChainCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SupplyChainCallerSession struct {
	Contract *SupplyChainCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// SupplyChainTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SupplyChainTransactorSession struct {
	Contract     *SupplyChainTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// SupplyChainRaw is an auto generated low-level Go binding around an Ethereum contract.
type SupplyChainRaw struct {
	Contract *SupplyChain // Generic contract binding to access the raw methods on
}

// SupplyChainCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SupplyChainCallerRaw struct {
	Contract *SupplyChainCaller // Generic read-only contract binding to access the raw methods on
}

// SupplyChainTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SupplyChainTransactorRaw struct {
	Contract *SupplyChainTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSupplyChain creates a new instance of SupplyChain, bound to a specific deployed contract.
func NewSupplyChain(address common.Address, backend bind.ContractBackend) (*SupplyChain, error) {
	contract, err := bindSupplyChain(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SupplyChain{SupplyChainCaller: SupplyChainCaller{contract: contract}, SupplyChainTransactor: SupplyChainTransactor{contract: contract}, SupplyChainFilterer: SupplyChainFilterer{contract: contract}}, nil
}

// NewSupplyChainCaller creates a new read-only instance of SupplyChain, bound to a specific deployed contract.
func NewSupplyChainCaller(address common.Address, caller bind.ContractCaller) (*SupplyChainCaller, error) {
	contract, err := bindSupplyChain(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SupplyChainCaller{contract: contract}, nil
}

// NewSupplyChainTransactor creates a new write-only instance of SupplyChain, bound to a specific deployed contract.
func NewSupplyChainTransactor(address common.Address, transactor bind.ContractTransactor) (*SupplyChainTransactor, error) {
	contract, err := bindSupplyChain(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SupplyChainTransactor{contract: contract}, nil
}

// NewSupplyChainFilterer creates a new log filterer instance of SupplyChain, bound to a specific deployed contract.
func NewSupplyChainFilterer(address common.Address, filterer bind.ContractFilterer) (*SupplyChainFilterer, error) {
	contract, err := bindSupplyChain(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SupplyChainFilterer{contract: contract}, nil
}

// bindSupplyChain binds a generic wrapper to an already deployed contract.
func bindSupplyChain(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SupplyChainMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SupplyChain *SupplyChainRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SupplyChain.Contract.SupplyChainCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SupplyChain *SupplyChainRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SupplyChain.Contract.SupplyChainTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SupplyChain *SupplyChainRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SupplyChain.Contract.SupplyChainTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SupplyChain *SupplyChainCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SupplyChain.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SupplyChain *SupplyChainTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SupplyChain.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SupplyChain *SupplyChainTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SupplyChain.Contract.contract.Transact(opts, method, params...)
}

// MAXBATCH is a free data retrieval call binding the contract method 0x950bff9f.
//
// Solidity: function MAX_BATCH() view returns(uint256)
func (_SupplyChain *SupplyChainCaller) MAXBATCH(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "MAX_BATCH")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXBATCH is a free data retrieval call binding the contract method 0x950bff9f.
//
// Solidity: function MAX_BATCH() view returns(uint256)
func (_SupplyChain *SupplyChainSession) MAXBATCH() (*big.Int, error) {
	return _SupplyChain.Contract.MAXBATCH(&_SupplyChain.CallOpts)
}

// MAXBATCH is a free data retrieval call binding the contract method 0x950bff9f.
//
// Solidity: function MAX_BATCH() view returns(uint256)
func (_SupplyChain *SupplyChainCallerSession) MAXBATCH() (*big.Int, error) {
	return _SupplyChain.Contract.MAXBATCH(&_SupplyChain.CallOpts)
}

// MAXHANDLERS is a free data retrieval call binding the contract method 0x90604cd4.
//
// Solidity: function MAX_HANDLERS() view returns(uint256)
func (_SupplyChain *SupplyChainCaller) MAXHANDLERS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "MAX_HANDLERS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXHANDLERS is a free data retrieval call binding the contract method 0x90604cd4.
//
// Solidity: function MAX_HANDLERS() view returns(uint256)
func (_SupplyChain *SupplyChainSession) MAXHANDLERS() (*big.Int, error) {
	return _SupplyChain.Contract.MAXHANDLERS(&_SupplyChain.CallOpts)
}

// MAXHANDLERS is a free data retrieval call binding the contract method 0x90604cd4.
//
// Solidity: function MAX_HANDLERS() view returns(uint256)
func (_SupplyChain *SupplyChainCallerSession) MAXHANDLERS() (*big.Int, error) {
	return _SupplyChain.Contract.MAXHANDLERS(&_SupplyChain.CallOpts)
}

// MAXLOCKPERDOSE is a free data retrieval call binding the contract method 0x1cb60689.
//
// Solidity: function MAX_LOCK_PER_DOSE() view returns(uint256)
func (_SupplyChain *SupplyChainCaller) MAXLOCKPERDOSE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "MAX_LOCK_PER_DOSE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXLOCKPERDOSE is a free data retrieval call binding the contract method 0x1cb60689.
//
// Solidity: function MAX_LOCK_PER_DOSE() view returns(uint256)
func (_SupplyChain *SupplyChainSession) MAXLOCKPERDOSE() (*big.Int, error) {
	return _SupplyChain.Contract.MAXLOCKPERDOSE(&_SupplyChain.CallOpts)
}

// MAXLOCKPERDOSE is a free data retrieval call binding the contract method 0x1cb60689.
//
// Solidity: function MAX_LOCK_PER_DOSE() view returns(uint256)
func (_SupplyChain *SupplyChainCallerSession) MAXLOCKPERDOSE() (*big.Int, error) {
	return _SupplyChain.Contract.MAXLOCKPERDOSE(&_SupplyChain.CallOpts)
}

// ExcessMultiplier is a free data retrieval call binding the contract method 0x49892834.
//
// Solidity: function excessMultiplier() view returns(uint256)
func (_SupplyChain *SupplyChainCaller) ExcessMultiplier(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "excessMultiplier")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ExcessMultiplier is a free data retrieval call binding the contract method 0x49892834.
//
// Solidity: function excessMultiplier() view returns(uint256)
func (_SupplyChain *SupplyChainSession) ExcessMultiplier() (*big.Int, error) {
	return _SupplyChain.Contract.ExcessMultiplier(&_SupplyChain.CallOpts)
}

// ExcessMultiplier is a free data retrieval call binding the contract method 0x49892834.
//
// Solidity: function excessMultiplier() view returns(uint256)
func (_SupplyChain *SupplyChainCallerSession) ExcessMultiplier() (*big.Int, error) {
	return _SupplyChain.Contract.ExcessMultiplier(&_SupplyChain.CallOpts)
}

// GetRetirement is a free data retrieval call binding the contract method 0x24a9586c.
//
// Solidity: function getRetirement(uint32 id) view returns((uint8,uint32,uint32,uint32,uint64,uint64,uint256,bytes32[]))
func (_SupplyChain *SupplyChainCaller) GetRetirement(opts *bind.CallOpts, id uint32) (SupplyChainRetirement, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "getRetirement", id)

	if err != nil {
		return *new(SupplyChainRetirement), err
	}

	out0 := *abi.ConvertType(out[0], new(SupplyChainRetirement)).(*SupplyChainRetirement)

	return out0, err

}

// GetRetirement is a free data retrieval call binding the contract method 0x24a9586c.
//
// Solidity: function getRetirement(uint32 id) view returns((uint8,uint32,uint32,uint32,uint64,uint64,uint256,bytes32[]))
func (_SupplyChain *SupplyChainSession) GetRetirement(id uint32) (SupplyChainRetirement, error) {
	return _SupplyChain.Contract.GetRetirement(&_SupplyChain.CallOpts, id)
}

// GetRetirement is a free data retrieval call binding the contract method 0x24a9586c.
//
// Solidity: function getRetirement(uint32 id) view returns((uint8,uint32,uint32,uint32,uint64,uint64,uint256,bytes32[]))
func (_SupplyChain *SupplyChainCallerSession) GetRetirement(id uint32) (SupplyChainRetirement, error) {
	return _SupplyChain.Contract.GetRetirement(&_SupplyChain.CallOpts, id)
}

// GetUnit is a free data retrieval call binding the contract method 0x23fa6b0c.
//
// Solidity: function getUnit(bytes32 unitId) view returns((uint8,bool,uint32,uint32,uint32,uint32,uint32,uint32,uint32,bytes32,uint256))
func (_SupplyChain *SupplyChainCaller) GetUnit(opts *bind.CallOpts, unitId [32]byte) (SupplyChainUnit, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "getUnit", unitId)

	if err != nil {
		return *new(SupplyChainUnit), err
	}

	out0 := *abi.ConvertType(out[0], new(SupplyChainUnit)).(*SupplyChainUnit)

	return out0, err

}

// GetUnit is a free data retrieval call binding the contract method 0x23fa6b0c.
//
// Solidity: function getUnit(bytes32 unitId) view returns((uint8,bool,uint32,uint32,uint32,uint32,uint32,uint32,uint32,bytes32,uint256))
func (_SupplyChain *SupplyChainSession) GetUnit(unitId [32]byte) (SupplyChainUnit, error) {
	return _SupplyChain.Contract.GetUnit(&_SupplyChain.CallOpts, unitId)
}

// GetUnit is a free data retrieval call binding the contract method 0x23fa6b0c.
//
// Solidity: function getUnit(bytes32 unitId) view returns((uint8,bool,uint32,uint32,uint32,uint32,uint32,uint32,uint32,bytes32,uint256))
func (_SupplyChain *SupplyChainCallerSession) GetUnit(unitId [32]byte) (SupplyChainUnit, error) {
	return _SupplyChain.Contract.GetUnit(&_SupplyChain.CallOpts, unitId)
}

// HandlersOf is a free data retrieval call binding the contract method 0x20bfdfeb.
//
// Solidity: function handlersOf(bytes32 unitId) view returns((uint32,uint256)[])
func (_SupplyChain *SupplyChainCaller) HandlersOf(opts *bind.CallOpts, unitId [32]byte) ([]SupplyChainHandler, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "handlersOf", unitId)

	if err != nil {
		return *new([]SupplyChainHandler), err
	}

	out0 := *abi.ConvertType(out[0], new([]SupplyChainHandler)).(*[]SupplyChainHandler)

	return out0, err

}

// HandlersOf is a free data retrieval call binding the contract method 0x20bfdfeb.
//
// Solidity: function handlersOf(bytes32 unitId) view returns((uint32,uint256)[])
func (_SupplyChain *SupplyChainSession) HandlersOf(unitId [32]byte) ([]SupplyChainHandler, error) {
	return _SupplyChain.Contract.HandlersOf(&_SupplyChain.CallOpts, unitId)
}

// HandlersOf is a free data retrieval call binding the contract method 0x20bfdfeb.
//
// Solidity: function handlersOf(bytes32 unitId) view returns((uint32,uint256)[])
func (_SupplyChain *SupplyChainCallerSession) HandlersOf(unitId [32]byte) ([]SupplyChainHandler, error) {
	return _SupplyChain.Contract.HandlersOf(&_SupplyChain.CallOpts, unitId)
}

// HasHandled is a free data retrieval call binding the contract method 0xa7f60f4d.
//
// Solidity: function hasHandled(bytes32 unitId, uint32 orgId) view returns(bool)
func (_SupplyChain *SupplyChainCaller) HasHandled(opts *bind.CallOpts, unitId [32]byte, orgId uint32) (bool, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "hasHandled", unitId, orgId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasHandled is a free data retrieval call binding the contract method 0xa7f60f4d.
//
// Solidity: function hasHandled(bytes32 unitId, uint32 orgId) view returns(bool)
func (_SupplyChain *SupplyChainSession) HasHandled(unitId [32]byte, orgId uint32) (bool, error) {
	return _SupplyChain.Contract.HasHandled(&_SupplyChain.CallOpts, unitId, orgId)
}

// HasHandled is a free data retrieval call binding the contract method 0xa7f60f4d.
//
// Solidity: function hasHandled(bytes32 unitId, uint32 orgId) view returns(bool)
func (_SupplyChain *SupplyChainCallerSession) HasHandled(unitId [32]byte, orgId uint32) (bool, error) {
	return _SupplyChain.Contract.HasHandled(&_SupplyChain.CallOpts, unitId, orgId)
}

// LockOf is a free data retrieval call binding the contract method 0x761b7c7b.
//
// Solidity: function lockOf(bytes32 unitId, uint32 orgId) view returns(uint256)
func (_SupplyChain *SupplyChainCaller) LockOf(opts *bind.CallOpts, unitId [32]byte, orgId uint32) (*big.Int, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "lockOf", unitId, orgId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LockOf is a free data retrieval call binding the contract method 0x761b7c7b.
//
// Solidity: function lockOf(bytes32 unitId, uint32 orgId) view returns(uint256)
func (_SupplyChain *SupplyChainSession) LockOf(unitId [32]byte, orgId uint32) (*big.Int, error) {
	return _SupplyChain.Contract.LockOf(&_SupplyChain.CallOpts, unitId, orgId)
}

// LockOf is a free data retrieval call binding the contract method 0x761b7c7b.
//
// Solidity: function lockOf(bytes32 unitId, uint32 orgId) view returns(uint256)
func (_SupplyChain *SupplyChainCallerSession) LockOf(unitId [32]byte, orgId uint32) (*big.Int, error) {
	return _SupplyChain.Contract.LockOf(&_SupplyChain.CallOpts, unitId, orgId)
}

// LockPerDose is a free data retrieval call binding the contract method 0x655494d5.
//
// Solidity: function lockPerDose() view returns(uint256)
func (_SupplyChain *SupplyChainCaller) LockPerDose(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "lockPerDose")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LockPerDose is a free data retrieval call binding the contract method 0x655494d5.
//
// Solidity: function lockPerDose() view returns(uint256)
func (_SupplyChain *SupplyChainSession) LockPerDose() (*big.Int, error) {
	return _SupplyChain.Contract.LockPerDose(&_SupplyChain.CallOpts)
}

// LockPerDose is a free data retrieval call binding the contract method 0x655494d5.
//
// Solidity: function lockPerDose() view returns(uint256)
func (_SupplyChain *SupplyChainCallerSession) LockPerDose() (*big.Int, error) {
	return _SupplyChain.Contract.LockPerDose(&_SupplyChain.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SupplyChain *SupplyChainCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SupplyChain *SupplyChainSession) Owner() (common.Address, error) {
	return _SupplyChain.Contract.Owner(&_SupplyChain.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SupplyChain *SupplyChainCallerSession) Owner() (common.Address, error) {
	return _SupplyChain.Contract.Owner(&_SupplyChain.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_SupplyChain *SupplyChainCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_SupplyChain *SupplyChainSession) PendingOwner() (common.Address, error) {
	return _SupplyChain.Contract.PendingOwner(&_SupplyChain.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_SupplyChain *SupplyChainCallerSession) PendingOwner() (common.Address, error) {
	return _SupplyChain.Contract.PendingOwner(&_SupplyChain.CallOpts)
}

// Policy is a free data retrieval call binding the contract method 0x0505c8c9.
//
// Solidity: function policy() view returns(address)
func (_SupplyChain *SupplyChainCaller) Policy(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "policy")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Policy is a free data retrieval call binding the contract method 0x0505c8c9.
//
// Solidity: function policy() view returns(address)
func (_SupplyChain *SupplyChainSession) Policy() (common.Address, error) {
	return _SupplyChain.Contract.Policy(&_SupplyChain.CallOpts)
}

// Policy is a free data retrieval call binding the contract method 0x0505c8c9.
//
// Solidity: function policy() view returns(address)
func (_SupplyChain *SupplyChainCallerSession) Policy() (common.Address, error) {
	return _SupplyChain.Contract.Policy(&_SupplyChain.CallOpts)
}

// Prescriptions is a free data retrieval call binding the contract method 0xfe08cdd3.
//
// Solidity: function prescriptions() view returns(address)
func (_SupplyChain *SupplyChainCaller) Prescriptions(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "prescriptions")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Prescriptions is a free data retrieval call binding the contract method 0xfe08cdd3.
//
// Solidity: function prescriptions() view returns(address)
func (_SupplyChain *SupplyChainSession) Prescriptions() (common.Address, error) {
	return _SupplyChain.Contract.Prescriptions(&_SupplyChain.CallOpts)
}

// Prescriptions is a free data retrieval call binding the contract method 0xfe08cdd3.
//
// Solidity: function prescriptions() view returns(address)
func (_SupplyChain *SupplyChainCallerSession) Prescriptions() (common.Address, error) {
	return _SupplyChain.Contract.Prescriptions(&_SupplyChain.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_SupplyChain *SupplyChainCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_SupplyChain *SupplyChainSession) Registry() (common.Address, error) {
	return _SupplyChain.Contract.Registry(&_SupplyChain.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_SupplyChain *SupplyChainCallerSession) Registry() (common.Address, error) {
	return _SupplyChain.Contract.Registry(&_SupplyChain.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_SupplyChain *SupplyChainCaller) RenounceOwnership(opts *bind.CallOpts) error {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "renounceOwnership")

	if err != nil {
		return err
	}

	return err

}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_SupplyChain *SupplyChainSession) RenounceOwnership() error {
	return _SupplyChain.Contract.RenounceOwnership(&_SupplyChain.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_SupplyChain *SupplyChainCallerSession) RenounceOwnership() error {
	return _SupplyChain.Contract.RenounceOwnership(&_SupplyChain.CallOpts)
}

// Reports is a free data retrieval call binding the contract method 0xea55de8b.
//
// Solidity: function reports() view returns(address)
func (_SupplyChain *SupplyChainCaller) Reports(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "reports")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Reports is a free data retrieval call binding the contract method 0xea55de8b.
//
// Solidity: function reports() view returns(address)
func (_SupplyChain *SupplyChainSession) Reports() (common.Address, error) {
	return _SupplyChain.Contract.Reports(&_SupplyChain.CallOpts)
}

// Reports is a free data retrieval call binding the contract method 0xea55de8b.
//
// Solidity: function reports() view returns(address)
func (_SupplyChain *SupplyChainCallerSession) Reports() (common.Address, error) {
	return _SupplyChain.Contract.Reports(&_SupplyChain.CallOpts)
}

// RetirementCount is a free data retrieval call binding the contract method 0x0a0042f7.
//
// Solidity: function retirementCount() view returns(uint32)
func (_SupplyChain *SupplyChainCaller) RetirementCount(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "retirementCount")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// RetirementCount is a free data retrieval call binding the contract method 0x0a0042f7.
//
// Solidity: function retirementCount() view returns(uint32)
func (_SupplyChain *SupplyChainSession) RetirementCount() (uint32, error) {
	return _SupplyChain.Contract.RetirementCount(&_SupplyChain.CallOpts)
}

// RetirementCount is a free data retrieval call binding the contract method 0x0a0042f7.
//
// Solidity: function retirementCount() view returns(uint32)
func (_SupplyChain *SupplyChainCallerSession) RetirementCount() (uint32, error) {
	return _SupplyChain.Contract.RetirementCount(&_SupplyChain.CallOpts)
}

// RetirementRules is a free data retrieval call binding the contract method 0x2a93d633.
//
// Solidity: function retirementRules() view returns((uint256,uint64,uint64))
func (_SupplyChain *SupplyChainCaller) RetirementRules(opts *bind.CallOpts) (SupplyChainRetirementRules, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "retirementRules")

	if err != nil {
		return *new(SupplyChainRetirementRules), err
	}

	out0 := *abi.ConvertType(out[0], new(SupplyChainRetirementRules)).(*SupplyChainRetirementRules)

	return out0, err

}

// RetirementRules is a free data retrieval call binding the contract method 0x2a93d633.
//
// Solidity: function retirementRules() view returns((uint256,uint64,uint64))
func (_SupplyChain *SupplyChainSession) RetirementRules() (SupplyChainRetirementRules, error) {
	return _SupplyChain.Contract.RetirementRules(&_SupplyChain.CallOpts)
}

// RetirementRules is a free data retrieval call binding the contract method 0x2a93d633.
//
// Solidity: function retirementRules() view returns((uint256,uint64,uint64))
func (_SupplyChain *SupplyChainCallerSession) RetirementRules() (SupplyChainRetirementRules, error) {
	return _SupplyChain.Contract.RetirementRules(&_SupplyChain.CallOpts)
}

// UnitIdOf is a free data retrieval call binding the contract method 0xea530552.
//
// Solidity: function unitIdOf(uint32 manufacturerId, bytes32 serialHash) pure returns(bytes32)
func (_SupplyChain *SupplyChainCaller) UnitIdOf(opts *bind.CallOpts, manufacturerId uint32, serialHash [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "unitIdOf", manufacturerId, serialHash)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UnitIdOf is a free data retrieval call binding the contract method 0xea530552.
//
// Solidity: function unitIdOf(uint32 manufacturerId, bytes32 serialHash) pure returns(bytes32)
func (_SupplyChain *SupplyChainSession) UnitIdOf(manufacturerId uint32, serialHash [32]byte) ([32]byte, error) {
	return _SupplyChain.Contract.UnitIdOf(&_SupplyChain.CallOpts, manufacturerId, serialHash)
}

// UnitIdOf is a free data retrieval call binding the contract method 0xea530552.
//
// Solidity: function unitIdOf(uint32 manufacturerId, bytes32 serialHash) pure returns(bytes32)
func (_SupplyChain *SupplyChainCallerSession) UnitIdOf(manufacturerId uint32, serialHash [32]byte) ([32]byte, error) {
	return _SupplyChain.Contract.UnitIdOf(&_SupplyChain.CallOpts, manufacturerId, serialHash)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SupplyChain *SupplyChainCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SupplyChain.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SupplyChain *SupplyChainSession) Vault() (common.Address, error) {
	return _SupplyChain.Contract.Vault(&_SupplyChain.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_SupplyChain *SupplyChainCallerSession) Vault() (common.Address, error) {
	return _SupplyChain.Contract.Vault(&_SupplyChain.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SupplyChain *SupplyChainTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SupplyChain *SupplyChainSession) AcceptOwnership() (*types.Transaction, error) {
	return _SupplyChain.Contract.AcceptOwnership(&_SupplyChain.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_SupplyChain *SupplyChainTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _SupplyChain.Contract.AcceptOwnership(&_SupplyChain.TransactOpts)
}

// AssignLapsedRetirement is a paid mutator transaction binding the contract method 0x404115ae.
//
// Solidity: function assignLapsedRetirement(uint32 id, uint32 lab) returns()
func (_SupplyChain *SupplyChainTransactor) AssignLapsedRetirement(opts *bind.TransactOpts, id uint32, lab uint32) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "assignLapsedRetirement", id, lab)
}

// AssignLapsedRetirement is a paid mutator transaction binding the contract method 0x404115ae.
//
// Solidity: function assignLapsedRetirement(uint32 id, uint32 lab) returns()
func (_SupplyChain *SupplyChainSession) AssignLapsedRetirement(id uint32, lab uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.AssignLapsedRetirement(&_SupplyChain.TransactOpts, id, lab)
}

// AssignLapsedRetirement is a paid mutator transaction binding the contract method 0x404115ae.
//
// Solidity: function assignLapsedRetirement(uint32 id, uint32 lab) returns()
func (_SupplyChain *SupplyChainTransactorSession) AssignLapsedRetirement(id uint32, lab uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.AssignLapsedRetirement(&_SupplyChain.TransactOpts, id, lab)
}

// Commission is a paid mutator transaction binding the contract method 0xefb947c5.
//
// Solidity: function commission(bytes32 productId, uint32 doses, bytes32[] serialHashes) returns()
func (_SupplyChain *SupplyChainTransactor) Commission(opts *bind.TransactOpts, productId [32]byte, doses uint32, serialHashes [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "commission", productId, doses, serialHashes)
}

// Commission is a paid mutator transaction binding the contract method 0xefb947c5.
//
// Solidity: function commission(bytes32 productId, uint32 doses, bytes32[] serialHashes) returns()
func (_SupplyChain *SupplyChainSession) Commission(productId [32]byte, doses uint32, serialHashes [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Commission(&_SupplyChain.TransactOpts, productId, doses, serialHashes)
}

// Commission is a paid mutator transaction binding the contract method 0xefb947c5.
//
// Solidity: function commission(bytes32 productId, uint32 doses, bytes32[] serialHashes) returns()
func (_SupplyChain *SupplyChainTransactorSession) Commission(productId [32]byte, doses uint32, serialHashes [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Commission(&_SupplyChain.TransactOpts, productId, doses, serialHashes)
}

// Condemn is a paid mutator transaction binding the contract method 0x65237016.
//
// Solidity: function condemn(bytes32 unitId, uint32 atFaultOrg) returns(uint256 faultLock)
func (_SupplyChain *SupplyChainTransactor) Condemn(opts *bind.TransactOpts, unitId [32]byte, atFaultOrg uint32) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "condemn", unitId, atFaultOrg)
}

// Condemn is a paid mutator transaction binding the contract method 0x65237016.
//
// Solidity: function condemn(bytes32 unitId, uint32 atFaultOrg) returns(uint256 faultLock)
func (_SupplyChain *SupplyChainSession) Condemn(unitId [32]byte, atFaultOrg uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.Condemn(&_SupplyChain.TransactOpts, unitId, atFaultOrg)
}

// Condemn is a paid mutator transaction binding the contract method 0x65237016.
//
// Solidity: function condemn(bytes32 unitId, uint32 atFaultOrg) returns(uint256 faultLock)
func (_SupplyChain *SupplyChainTransactorSession) Condemn(unitId [32]byte, atFaultOrg uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.Condemn(&_SupplyChain.TransactOpts, unitId, atFaultOrg)
}

// Dispense is a paid mutator transaction binding the contract method 0x9b8f4b5a.
//
// Solidity: function dispense(bytes32 unitId, uint32 doses, (uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) order, bytes signature) returns()
func (_SupplyChain *SupplyChainTransactor) Dispense(opts *bind.TransactOpts, unitId [32]byte, doses uint32, order PrescriptionsOrder, signature []byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "dispense", unitId, doses, order, signature)
}

// Dispense is a paid mutator transaction binding the contract method 0x9b8f4b5a.
//
// Solidity: function dispense(bytes32 unitId, uint32 doses, (uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) order, bytes signature) returns()
func (_SupplyChain *SupplyChainSession) Dispense(unitId [32]byte, doses uint32, order PrescriptionsOrder, signature []byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Dispense(&_SupplyChain.TransactOpts, unitId, doses, order, signature)
}

// Dispense is a paid mutator transaction binding the contract method 0x9b8f4b5a.
//
// Solidity: function dispense(bytes32 unitId, uint32 doses, (uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) order, bytes signature) returns()
func (_SupplyChain *SupplyChainTransactorSession) Dispense(unitId [32]byte, doses uint32, order PrescriptionsOrder, signature []byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Dispense(&_SupplyChain.TransactOpts, unitId, doses, order, signature)
}

// DrawRetirementLab is a paid mutator transaction binding the contract method 0x25a51f8b.
//
// Solidity: function drawRetirementLab(uint32 id) returns()
func (_SupplyChain *SupplyChainTransactor) DrawRetirementLab(opts *bind.TransactOpts, id uint32) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "drawRetirementLab", id)
}

// DrawRetirementLab is a paid mutator transaction binding the contract method 0x25a51f8b.
//
// Solidity: function drawRetirementLab(uint32 id) returns()
func (_SupplyChain *SupplyChainSession) DrawRetirementLab(id uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.DrawRetirementLab(&_SupplyChain.TransactOpts, id)
}

// DrawRetirementLab is a paid mutator transaction binding the contract method 0x25a51f8b.
//
// Solidity: function drawRetirementLab(uint32 id) returns()
func (_SupplyChain *SupplyChainTransactorSession) DrawRetirementLab(id uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.DrawRetirementLab(&_SupplyChain.TransactOpts, id)
}

// EndHandoff is a paid mutator transaction binding the contract method 0x61caba18.
//
// Solidity: function endHandoff(bytes32[] unitIds) returns()
func (_SupplyChain *SupplyChainTransactor) EndHandoff(opts *bind.TransactOpts, unitIds [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "endHandoff", unitIds)
}

// EndHandoff is a paid mutator transaction binding the contract method 0x61caba18.
//
// Solidity: function endHandoff(bytes32[] unitIds) returns()
func (_SupplyChain *SupplyChainSession) EndHandoff(unitIds [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.EndHandoff(&_SupplyChain.TransactOpts, unitIds)
}

// EndHandoff is a paid mutator transaction binding the contract method 0x61caba18.
//
// Solidity: function endHandoff(bytes32[] unitIds) returns()
func (_SupplyChain *SupplyChainTransactorSession) EndHandoff(unitIds [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.EndHandoff(&_SupplyChain.TransactOpts, unitIds)
}

// FinalizeRetirement is a paid mutator transaction binding the contract method 0x012a072a.
//
// Solidity: function finalizeRetirement(uint32 id) returns()
func (_SupplyChain *SupplyChainTransactor) FinalizeRetirement(opts *bind.TransactOpts, id uint32) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "finalizeRetirement", id)
}

// FinalizeRetirement is a paid mutator transaction binding the contract method 0x012a072a.
//
// Solidity: function finalizeRetirement(uint32 id) returns()
func (_SupplyChain *SupplyChainSession) FinalizeRetirement(id uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.FinalizeRetirement(&_SupplyChain.TransactOpts, id)
}

// FinalizeRetirement is a paid mutator transaction binding the contract method 0x012a072a.
//
// Solidity: function finalizeRetirement(uint32 id) returns()
func (_SupplyChain *SupplyChainTransactorSession) FinalizeRetirement(id uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.FinalizeRetirement(&_SupplyChain.TransactOpts, id)
}

// Freeze is a paid mutator transaction binding the contract method 0xec13cc7b.
//
// Solidity: function freeze(bytes32 unitId) returns(uint32 custodian, uint32 retirementLab)
func (_SupplyChain *SupplyChainTransactor) Freeze(opts *bind.TransactOpts, unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "freeze", unitId)
}

// Freeze is a paid mutator transaction binding the contract method 0xec13cc7b.
//
// Solidity: function freeze(bytes32 unitId) returns(uint32 custodian, uint32 retirementLab)
func (_SupplyChain *SupplyChainSession) Freeze(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Freeze(&_SupplyChain.TransactOpts, unitId)
}

// Freeze is a paid mutator transaction binding the contract method 0xec13cc7b.
//
// Solidity: function freeze(bytes32 unitId) returns(uint32 custodian, uint32 retirementLab)
func (_SupplyChain *SupplyChainTransactorSession) Freeze(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Freeze(&_SupplyChain.TransactOpts, unitId)
}

// ReassignRetirementLab is a paid mutator transaction binding the contract method 0xf3ee7788.
//
// Solidity: function reassignRetirementLab(uint32 id) returns()
func (_SupplyChain *SupplyChainTransactor) ReassignRetirementLab(opts *bind.TransactOpts, id uint32) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "reassignRetirementLab", id)
}

// ReassignRetirementLab is a paid mutator transaction binding the contract method 0xf3ee7788.
//
// Solidity: function reassignRetirementLab(uint32 id) returns()
func (_SupplyChain *SupplyChainSession) ReassignRetirementLab(id uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.ReassignRetirementLab(&_SupplyChain.TransactOpts, id)
}

// ReassignRetirementLab is a paid mutator transaction binding the contract method 0xf3ee7788.
//
// Solidity: function reassignRetirementLab(uint32 id) returns()
func (_SupplyChain *SupplyChainTransactorSession) ReassignRetirementLab(id uint32) (*types.Transaction, error) {
	return _SupplyChain.Contract.ReassignRetirementLab(&_SupplyChain.TransactOpts, id)
}

// RequestRetirement is a paid mutator transaction binding the contract method 0x8933b12b.
//
// Solidity: function requestRetirement(bytes32[] unitIds, bytes32 reasonHash) returns(uint32 id)
func (_SupplyChain *SupplyChainTransactor) RequestRetirement(opts *bind.TransactOpts, unitIds [][32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "requestRetirement", unitIds, reasonHash)
}

// RequestRetirement is a paid mutator transaction binding the contract method 0x8933b12b.
//
// Solidity: function requestRetirement(bytes32[] unitIds, bytes32 reasonHash) returns(uint32 id)
func (_SupplyChain *SupplyChainSession) RequestRetirement(unitIds [][32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.RequestRetirement(&_SupplyChain.TransactOpts, unitIds, reasonHash)
}

// RequestRetirement is a paid mutator transaction binding the contract method 0x8933b12b.
//
// Solidity: function requestRetirement(bytes32[] unitIds, bytes32 reasonHash) returns(uint32 id)
func (_SupplyChain *SupplyChainTransactorSession) RequestRetirement(unitIds [][32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.RequestRetirement(&_SupplyChain.TransactOpts, unitIds, reasonHash)
}

// RuleRetirement is a paid mutator transaction binding the contract method 0x16dd24be.
//
// Solidity: function ruleRetirement(uint32 id, bool confirmed, bytes32 evidenceHash) returns()
func (_SupplyChain *SupplyChainTransactor) RuleRetirement(opts *bind.TransactOpts, id uint32, confirmed bool, evidenceHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "ruleRetirement", id, confirmed, evidenceHash)
}

// RuleRetirement is a paid mutator transaction binding the contract method 0x16dd24be.
//
// Solidity: function ruleRetirement(uint32 id, bool confirmed, bytes32 evidenceHash) returns()
func (_SupplyChain *SupplyChainSession) RuleRetirement(id uint32, confirmed bool, evidenceHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.RuleRetirement(&_SupplyChain.TransactOpts, id, confirmed, evidenceHash)
}

// RuleRetirement is a paid mutator transaction binding the contract method 0x16dd24be.
//
// Solidity: function ruleRetirement(uint32 id, bool confirmed, bytes32 evidenceHash) returns()
func (_SupplyChain *SupplyChainTransactorSession) RuleRetirement(id uint32, confirmed bool, evidenceHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.RuleRetirement(&_SupplyChain.TransactOpts, id, confirmed, evidenceHash)
}

// SetLockRates is a paid mutator transaction binding the contract method 0xfb2f5645.
//
// Solidity: function setLockRates(uint256 lockPerDose_, uint256 excessMultiplier_) returns()
func (_SupplyChain *SupplyChainTransactor) SetLockRates(opts *bind.TransactOpts, lockPerDose_ *big.Int, excessMultiplier_ *big.Int) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "setLockRates", lockPerDose_, excessMultiplier_)
}

// SetLockRates is a paid mutator transaction binding the contract method 0xfb2f5645.
//
// Solidity: function setLockRates(uint256 lockPerDose_, uint256 excessMultiplier_) returns()
func (_SupplyChain *SupplyChainSession) SetLockRates(lockPerDose_ *big.Int, excessMultiplier_ *big.Int) (*types.Transaction, error) {
	return _SupplyChain.Contract.SetLockRates(&_SupplyChain.TransactOpts, lockPerDose_, excessMultiplier_)
}

// SetLockRates is a paid mutator transaction binding the contract method 0xfb2f5645.
//
// Solidity: function setLockRates(uint256 lockPerDose_, uint256 excessMultiplier_) returns()
func (_SupplyChain *SupplyChainTransactorSession) SetLockRates(lockPerDose_ *big.Int, excessMultiplier_ *big.Int) (*types.Transaction, error) {
	return _SupplyChain.Contract.SetLockRates(&_SupplyChain.TransactOpts, lockPerDose_, excessMultiplier_)
}

// SetReports is a paid mutator transaction binding the contract method 0xeeea79bd.
//
// Solidity: function setReports(address reports_) returns()
func (_SupplyChain *SupplyChainTransactor) SetReports(opts *bind.TransactOpts, reports_ common.Address) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "setReports", reports_)
}

// SetReports is a paid mutator transaction binding the contract method 0xeeea79bd.
//
// Solidity: function setReports(address reports_) returns()
func (_SupplyChain *SupplyChainSession) SetReports(reports_ common.Address) (*types.Transaction, error) {
	return _SupplyChain.Contract.SetReports(&_SupplyChain.TransactOpts, reports_)
}

// SetReports is a paid mutator transaction binding the contract method 0xeeea79bd.
//
// Solidity: function setReports(address reports_) returns()
func (_SupplyChain *SupplyChainTransactorSession) SetReports(reports_ common.Address) (*types.Transaction, error) {
	return _SupplyChain.Contract.SetReports(&_SupplyChain.TransactOpts, reports_)
}

// SetRetirementRules is a paid mutator transaction binding the contract method 0x2fb758c2.
//
// Solidity: function setRetirementRules((uint256,uint64,uint64) rules) returns()
func (_SupplyChain *SupplyChainTransactor) SetRetirementRules(opts *bind.TransactOpts, rules SupplyChainRetirementRules) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "setRetirementRules", rules)
}

// SetRetirementRules is a paid mutator transaction binding the contract method 0x2fb758c2.
//
// Solidity: function setRetirementRules((uint256,uint64,uint64) rules) returns()
func (_SupplyChain *SupplyChainSession) SetRetirementRules(rules SupplyChainRetirementRules) (*types.Transaction, error) {
	return _SupplyChain.Contract.SetRetirementRules(&_SupplyChain.TransactOpts, rules)
}

// SetRetirementRules is a paid mutator transaction binding the contract method 0x2fb758c2.
//
// Solidity: function setRetirementRules((uint256,uint64,uint64) rules) returns()
func (_SupplyChain *SupplyChainTransactorSession) SetRetirementRules(rules SupplyChainRetirementRules) (*types.Transaction, error) {
	return _SupplyChain.Contract.SetRetirementRules(&_SupplyChain.TransactOpts, rules)
}

// SignIn is a paid mutator transaction binding the contract method 0x3f1d56ef.
//
// Solidity: function signIn(bytes32[] unitIds) returns()
func (_SupplyChain *SupplyChainTransactor) SignIn(opts *bind.TransactOpts, unitIds [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "signIn", unitIds)
}

// SignIn is a paid mutator transaction binding the contract method 0x3f1d56ef.
//
// Solidity: function signIn(bytes32[] unitIds) returns()
func (_SupplyChain *SupplyChainSession) SignIn(unitIds [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.SignIn(&_SupplyChain.TransactOpts, unitIds)
}

// SignIn is a paid mutator transaction binding the contract method 0x3f1d56ef.
//
// Solidity: function signIn(bytes32[] unitIds) returns()
func (_SupplyChain *SupplyChainTransactorSession) SignIn(unitIds [][32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.SignIn(&_SupplyChain.TransactOpts, unitIds)
}

// SignOut is a paid mutator transaction binding the contract method 0x81a6fb79.
//
// Solidity: function signOut(bytes32[] unitIds, uint32 toOrg, uint256 maxSurcharge) returns()
func (_SupplyChain *SupplyChainTransactor) SignOut(opts *bind.TransactOpts, unitIds [][32]byte, toOrg uint32, maxSurcharge *big.Int) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "signOut", unitIds, toOrg, maxSurcharge)
}

// SignOut is a paid mutator transaction binding the contract method 0x81a6fb79.
//
// Solidity: function signOut(bytes32[] unitIds, uint32 toOrg, uint256 maxSurcharge) returns()
func (_SupplyChain *SupplyChainSession) SignOut(unitIds [][32]byte, toOrg uint32, maxSurcharge *big.Int) (*types.Transaction, error) {
	return _SupplyChain.Contract.SignOut(&_SupplyChain.TransactOpts, unitIds, toOrg, maxSurcharge)
}

// SignOut is a paid mutator transaction binding the contract method 0x81a6fb79.
//
// Solidity: function signOut(bytes32[] unitIds, uint32 toOrg, uint256 maxSurcharge) returns()
func (_SupplyChain *SupplyChainTransactorSession) SignOut(unitIds [][32]byte, toOrg uint32, maxSurcharge *big.Int) (*types.Transaction, error) {
	return _SupplyChain.Contract.SignOut(&_SupplyChain.TransactOpts, unitIds, toOrg, maxSurcharge)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SupplyChain *SupplyChainTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SupplyChain *SupplyChainSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SupplyChain.Contract.TransferOwnership(&_SupplyChain.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SupplyChain *SupplyChainTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SupplyChain.Contract.TransferOwnership(&_SupplyChain.TransactOpts, newOwner)
}

// Unfreeze is a paid mutator transaction binding the contract method 0x9957e7f1.
//
// Solidity: function unfreeze(bytes32 unitId) returns()
func (_SupplyChain *SupplyChainTransactor) Unfreeze(opts *bind.TransactOpts, unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "unfreeze", unitId)
}

// Unfreeze is a paid mutator transaction binding the contract method 0x9957e7f1.
//
// Solidity: function unfreeze(bytes32 unitId) returns()
func (_SupplyChain *SupplyChainSession) Unfreeze(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Unfreeze(&_SupplyChain.TransactOpts, unitId)
}

// Unfreeze is a paid mutator transaction binding the contract method 0x9957e7f1.
//
// Solidity: function unfreeze(bytes32 unitId) returns()
func (_SupplyChain *SupplyChainTransactorSession) Unfreeze(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Unfreeze(&_SupplyChain.TransactOpts, unitId)
}

// SupplyChainHandoffEndedIterator is returned from FilterHandoffEnded and is used to iterate over the raw logs and unpacked data for HandoffEnded events raised by the SupplyChain contract.
type SupplyChainHandoffEndedIterator struct {
	Event *SupplyChainHandoffEnded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainHandoffEndedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainHandoffEnded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainHandoffEnded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainHandoffEndedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainHandoffEndedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainHandoffEnded represents a HandoffEnded event raised by the SupplyChain contract.
type SupplyChainHandoffEnded struct {
	UnitId [32]byte
	ByOrg  uint32
	Worker common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterHandoffEnded is a free log retrieval operation binding the contract event 0x072beea9bdefe20bf096cd8513f69e411b89c01f6afb9356d00d8178f0c1191c.
//
// Solidity: event HandoffEnded(bytes32 indexed unitId, uint32 indexed byOrg, address worker)
func (_SupplyChain *SupplyChainFilterer) FilterHandoffEnded(opts *bind.FilterOpts, unitId [][32]byte, byOrg []uint32) (*SupplyChainHandoffEndedIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var byOrgRule []interface{}
	for _, byOrgItem := range byOrg {
		byOrgRule = append(byOrgRule, byOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "HandoffEnded", unitIdRule, byOrgRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainHandoffEndedIterator{contract: _SupplyChain.contract, event: "HandoffEnded", logs: logs, sub: sub}, nil
}

// WatchHandoffEnded is a free log subscription operation binding the contract event 0x072beea9bdefe20bf096cd8513f69e411b89c01f6afb9356d00d8178f0c1191c.
//
// Solidity: event HandoffEnded(bytes32 indexed unitId, uint32 indexed byOrg, address worker)
func (_SupplyChain *SupplyChainFilterer) WatchHandoffEnded(opts *bind.WatchOpts, sink chan<- *SupplyChainHandoffEnded, unitId [][32]byte, byOrg []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var byOrgRule []interface{}
	for _, byOrgItem := range byOrg {
		byOrgRule = append(byOrgRule, byOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "HandoffEnded", unitIdRule, byOrgRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainHandoffEnded)
				if err := _SupplyChain.contract.UnpackLog(event, "HandoffEnded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseHandoffEnded is a log parse operation binding the contract event 0x072beea9bdefe20bf096cd8513f69e411b89c01f6afb9356d00d8178f0c1191c.
//
// Solidity: event HandoffEnded(bytes32 indexed unitId, uint32 indexed byOrg, address worker)
func (_SupplyChain *SupplyChainFilterer) ParseHandoffEnded(log types.Log) (*SupplyChainHandoffEnded, error) {
	event := new(SupplyChainHandoffEnded)
	if err := _SupplyChain.contract.UnpackLog(event, "HandoffEnded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainLockRatesSetIterator is returned from FilterLockRatesSet and is used to iterate over the raw logs and unpacked data for LockRatesSet events raised by the SupplyChain contract.
type SupplyChainLockRatesSetIterator struct {
	Event *SupplyChainLockRatesSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainLockRatesSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainLockRatesSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainLockRatesSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainLockRatesSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainLockRatesSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainLockRatesSet represents a LockRatesSet event raised by the SupplyChain contract.
type SupplyChainLockRatesSet struct {
	LockPerDose      *big.Int
	ExcessMultiplier *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterLockRatesSet is a free log retrieval operation binding the contract event 0x001ae2476f9251d0b20351d22af87de70c9849fffe473e3750fddf721ec43e09.
//
// Solidity: event LockRatesSet(uint256 lockPerDose, uint256 excessMultiplier)
func (_SupplyChain *SupplyChainFilterer) FilterLockRatesSet(opts *bind.FilterOpts) (*SupplyChainLockRatesSetIterator, error) {

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "LockRatesSet")
	if err != nil {
		return nil, err
	}
	return &SupplyChainLockRatesSetIterator{contract: _SupplyChain.contract, event: "LockRatesSet", logs: logs, sub: sub}, nil
}

// WatchLockRatesSet is a free log subscription operation binding the contract event 0x001ae2476f9251d0b20351d22af87de70c9849fffe473e3750fddf721ec43e09.
//
// Solidity: event LockRatesSet(uint256 lockPerDose, uint256 excessMultiplier)
func (_SupplyChain *SupplyChainFilterer) WatchLockRatesSet(opts *bind.WatchOpts, sink chan<- *SupplyChainLockRatesSet) (event.Subscription, error) {

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "LockRatesSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainLockRatesSet)
				if err := _SupplyChain.contract.UnpackLog(event, "LockRatesSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLockRatesSet is a log parse operation binding the contract event 0x001ae2476f9251d0b20351d22af87de70c9849fffe473e3750fddf721ec43e09.
//
// Solidity: event LockRatesSet(uint256 lockPerDose, uint256 excessMultiplier)
func (_SupplyChain *SupplyChainFilterer) ParseLockRatesSet(log types.Log) (*SupplyChainLockRatesSet, error) {
	event := new(SupplyChainLockRatesSet)
	if err := _SupplyChain.contract.UnpackLog(event, "LockRatesSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the SupplyChain contract.
type SupplyChainOwnershipTransferStartedIterator struct {
	Event *SupplyChainOwnershipTransferStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainOwnershipTransferStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainOwnershipTransferStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the SupplyChain contract.
type SupplyChainOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_SupplyChain *SupplyChainFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*SupplyChainOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainOwnershipTransferStartedIterator{contract: _SupplyChain.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_SupplyChain *SupplyChainFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *SupplyChainOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainOwnershipTransferStarted)
				if err := _SupplyChain.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_SupplyChain *SupplyChainFilterer) ParseOwnershipTransferStarted(log types.Log) (*SupplyChainOwnershipTransferStarted, error) {
	event := new(SupplyChainOwnershipTransferStarted)
	if err := _SupplyChain.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the SupplyChain contract.
type SupplyChainOwnershipTransferredIterator struct {
	Event *SupplyChainOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainOwnershipTransferred represents a OwnershipTransferred event raised by the SupplyChain contract.
type SupplyChainOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SupplyChain *SupplyChainFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*SupplyChainOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainOwnershipTransferredIterator{contract: _SupplyChain.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SupplyChain *SupplyChainFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *SupplyChainOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainOwnershipTransferred)
				if err := _SupplyChain.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SupplyChain *SupplyChainFilterer) ParseOwnershipTransferred(log types.Log) (*SupplyChainOwnershipTransferred, error) {
	event := new(SupplyChainOwnershipTransferred)
	if err := _SupplyChain.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainReportsSetIterator is returned from FilterReportsSet and is used to iterate over the raw logs and unpacked data for ReportsSet events raised by the SupplyChain contract.
type SupplyChainReportsSetIterator struct {
	Event *SupplyChainReportsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainReportsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainReportsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainReportsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainReportsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainReportsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainReportsSet represents a ReportsSet event raised by the SupplyChain contract.
type SupplyChainReportsSet struct {
	Reports common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterReportsSet is a free log retrieval operation binding the contract event 0xfabdce0fac8fbe57931df2af5d9cf018fab93e0038ec6000f1630814ba3c1ce0.
//
// Solidity: event ReportsSet(address reports)
func (_SupplyChain *SupplyChainFilterer) FilterReportsSet(opts *bind.FilterOpts) (*SupplyChainReportsSetIterator, error) {

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "ReportsSet")
	if err != nil {
		return nil, err
	}
	return &SupplyChainReportsSetIterator{contract: _SupplyChain.contract, event: "ReportsSet", logs: logs, sub: sub}, nil
}

// WatchReportsSet is a free log subscription operation binding the contract event 0xfabdce0fac8fbe57931df2af5d9cf018fab93e0038ec6000f1630814ba3c1ce0.
//
// Solidity: event ReportsSet(address reports)
func (_SupplyChain *SupplyChainFilterer) WatchReportsSet(opts *bind.WatchOpts, sink chan<- *SupplyChainReportsSet) (event.Subscription, error) {

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "ReportsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainReportsSet)
				if err := _SupplyChain.contract.UnpackLog(event, "ReportsSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseReportsSet is a log parse operation binding the contract event 0xfabdce0fac8fbe57931df2af5d9cf018fab93e0038ec6000f1630814ba3c1ce0.
//
// Solidity: event ReportsSet(address reports)
func (_SupplyChain *SupplyChainFilterer) ParseReportsSet(log types.Log) (*SupplyChainReportsSet, error) {
	event := new(SupplyChainReportsSet)
	if err := _SupplyChain.contract.UnpackLog(event, "ReportsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainRetirementDrawRequestedIterator is returned from FilterRetirementDrawRequested and is used to iterate over the raw logs and unpacked data for RetirementDrawRequested events raised by the SupplyChain contract.
type SupplyChainRetirementDrawRequestedIterator struct {
	Event *SupplyChainRetirementDrawRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainRetirementDrawRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainRetirementDrawRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainRetirementDrawRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainRetirementDrawRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainRetirementDrawRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainRetirementDrawRequested represents a RetirementDrawRequested event raised by the SupplyChain contract.
type SupplyChainRetirementDrawRequested struct {
	RetirementId uint32
	DrawBlock    uint64
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRetirementDrawRequested is a free log retrieval operation binding the contract event 0x9747a3af1a7a3fbd84a4d58c535070ccc6470590a2fe5cb67d709ff362cc161b.
//
// Solidity: event RetirementDrawRequested(uint32 indexed retirementId, uint64 drawBlock)
func (_SupplyChain *SupplyChainFilterer) FilterRetirementDrawRequested(opts *bind.FilterOpts, retirementId []uint32) (*SupplyChainRetirementDrawRequestedIterator, error) {

	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "RetirementDrawRequested", retirementIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainRetirementDrawRequestedIterator{contract: _SupplyChain.contract, event: "RetirementDrawRequested", logs: logs, sub: sub}, nil
}

// WatchRetirementDrawRequested is a free log subscription operation binding the contract event 0x9747a3af1a7a3fbd84a4d58c535070ccc6470590a2fe5cb67d709ff362cc161b.
//
// Solidity: event RetirementDrawRequested(uint32 indexed retirementId, uint64 drawBlock)
func (_SupplyChain *SupplyChainFilterer) WatchRetirementDrawRequested(opts *bind.WatchOpts, sink chan<- *SupplyChainRetirementDrawRequested, retirementId []uint32) (event.Subscription, error) {

	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "RetirementDrawRequested", retirementIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainRetirementDrawRequested)
				if err := _SupplyChain.contract.UnpackLog(event, "RetirementDrawRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRetirementDrawRequested is a log parse operation binding the contract event 0x9747a3af1a7a3fbd84a4d58c535070ccc6470590a2fe5cb67d709ff362cc161b.
//
// Solidity: event RetirementDrawRequested(uint32 indexed retirementId, uint64 drawBlock)
func (_SupplyChain *SupplyChainFilterer) ParseRetirementDrawRequested(log types.Log) (*SupplyChainRetirementDrawRequested, error) {
	event := new(SupplyChainRetirementDrawRequested)
	if err := _SupplyChain.contract.UnpackLog(event, "RetirementDrawRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainRetirementLabAssignedIterator is returned from FilterRetirementLabAssigned and is used to iterate over the raw logs and unpacked data for RetirementLabAssigned events raised by the SupplyChain contract.
type SupplyChainRetirementLabAssignedIterator struct {
	Event *SupplyChainRetirementLabAssigned // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainRetirementLabAssignedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainRetirementLabAssigned)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainRetirementLabAssigned)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainRetirementLabAssignedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainRetirementLabAssignedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainRetirementLabAssigned represents a RetirementLabAssigned event raised by the SupplyChain contract.
type SupplyChainRetirementLabAssigned struct {
	RetirementId uint32
	Lab          uint32
	RuleBy       uint64
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRetirementLabAssigned is a free log retrieval operation binding the contract event 0xa84334bb4a8fb8cae5a40d1467ea5f2586f4b799ef23f0f9a88f746cc0d82742.
//
// Solidity: event RetirementLabAssigned(uint32 indexed retirementId, uint32 indexed lab, uint64 ruleBy)
func (_SupplyChain *SupplyChainFilterer) FilterRetirementLabAssigned(opts *bind.FilterOpts, retirementId []uint32, lab []uint32) (*SupplyChainRetirementLabAssignedIterator, error) {

	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}
	var labRule []interface{}
	for _, labItem := range lab {
		labRule = append(labRule, labItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "RetirementLabAssigned", retirementIdRule, labRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainRetirementLabAssignedIterator{contract: _SupplyChain.contract, event: "RetirementLabAssigned", logs: logs, sub: sub}, nil
}

// WatchRetirementLabAssigned is a free log subscription operation binding the contract event 0xa84334bb4a8fb8cae5a40d1467ea5f2586f4b799ef23f0f9a88f746cc0d82742.
//
// Solidity: event RetirementLabAssigned(uint32 indexed retirementId, uint32 indexed lab, uint64 ruleBy)
func (_SupplyChain *SupplyChainFilterer) WatchRetirementLabAssigned(opts *bind.WatchOpts, sink chan<- *SupplyChainRetirementLabAssigned, retirementId []uint32, lab []uint32) (event.Subscription, error) {

	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}
	var labRule []interface{}
	for _, labItem := range lab {
		labRule = append(labRule, labItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "RetirementLabAssigned", retirementIdRule, labRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainRetirementLabAssigned)
				if err := _SupplyChain.contract.UnpackLog(event, "RetirementLabAssigned", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRetirementLabAssigned is a log parse operation binding the contract event 0xa84334bb4a8fb8cae5a40d1467ea5f2586f4b799ef23f0f9a88f746cc0d82742.
//
// Solidity: event RetirementLabAssigned(uint32 indexed retirementId, uint32 indexed lab, uint64 ruleBy)
func (_SupplyChain *SupplyChainFilterer) ParseRetirementLabAssigned(log types.Log) (*SupplyChainRetirementLabAssigned, error) {
	event := new(SupplyChainRetirementLabAssigned)
	if err := _SupplyChain.contract.UnpackLog(event, "RetirementLabAssigned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainRetirementRequestedIterator is returned from FilterRetirementRequested and is used to iterate over the raw logs and unpacked data for RetirementRequested events raised by the SupplyChain contract.
type SupplyChainRetirementRequestedIterator struct {
	Event *SupplyChainRetirementRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainRetirementRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainRetirementRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainRetirementRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainRetirementRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainRetirementRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainRetirementRequested represents a RetirementRequested event raised by the SupplyChain contract.
type SupplyChainRetirementRequested struct {
	UnitId       [32]byte
	RetirementId uint32
	OrgId        uint32
	Worker       common.Address
	ReasonHash   [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRetirementRequested is a free log retrieval operation binding the contract event 0x68ace1ab11405d3529f5ec12124a810e7b2996de42ace0fdd13c9de62b584aff.
//
// Solidity: event RetirementRequested(bytes32 indexed unitId, uint32 indexed retirementId, uint32 orgId, address worker, bytes32 reasonHash)
func (_SupplyChain *SupplyChainFilterer) FilterRetirementRequested(opts *bind.FilterOpts, unitId [][32]byte, retirementId []uint32) (*SupplyChainRetirementRequestedIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "RetirementRequested", unitIdRule, retirementIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainRetirementRequestedIterator{contract: _SupplyChain.contract, event: "RetirementRequested", logs: logs, sub: sub}, nil
}

// WatchRetirementRequested is a free log subscription operation binding the contract event 0x68ace1ab11405d3529f5ec12124a810e7b2996de42ace0fdd13c9de62b584aff.
//
// Solidity: event RetirementRequested(bytes32 indexed unitId, uint32 indexed retirementId, uint32 orgId, address worker, bytes32 reasonHash)
func (_SupplyChain *SupplyChainFilterer) WatchRetirementRequested(opts *bind.WatchOpts, sink chan<- *SupplyChainRetirementRequested, unitId [][32]byte, retirementId []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "RetirementRequested", unitIdRule, retirementIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainRetirementRequested)
				if err := _SupplyChain.contract.UnpackLog(event, "RetirementRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRetirementRequested is a log parse operation binding the contract event 0x68ace1ab11405d3529f5ec12124a810e7b2996de42ace0fdd13c9de62b584aff.
//
// Solidity: event RetirementRequested(bytes32 indexed unitId, uint32 indexed retirementId, uint32 orgId, address worker, bytes32 reasonHash)
func (_SupplyChain *SupplyChainFilterer) ParseRetirementRequested(log types.Log) (*SupplyChainRetirementRequested, error) {
	event := new(SupplyChainRetirementRequested)
	if err := _SupplyChain.contract.UnpackLog(event, "RetirementRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainRetirementRuledIterator is returned from FilterRetirementRuled and is used to iterate over the raw logs and unpacked data for RetirementRuled events raised by the SupplyChain contract.
type SupplyChainRetirementRuledIterator struct {
	Event *SupplyChainRetirementRuled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainRetirementRuledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainRetirementRuled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainRetirementRuled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainRetirementRuledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainRetirementRuledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainRetirementRuled represents a RetirementRuled event raised by the SupplyChain contract.
type SupplyChainRetirementRuled struct {
	UnitId       [32]byte
	RetirementId uint32
	Lab          uint32
	Worker       common.Address
	Confirmed    bool
	EvidenceHash [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRetirementRuled is a free log retrieval operation binding the contract event 0x783a852a81e27e24a8bfbc9fe56d958fa5e5dfd38a17ddc0f9bd14cee94d1eb8.
//
// Solidity: event RetirementRuled(bytes32 indexed unitId, uint32 indexed retirementId, uint32 lab, address worker, bool confirmed, bytes32 evidenceHash)
func (_SupplyChain *SupplyChainFilterer) FilterRetirementRuled(opts *bind.FilterOpts, unitId [][32]byte, retirementId []uint32) (*SupplyChainRetirementRuledIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "RetirementRuled", unitIdRule, retirementIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainRetirementRuledIterator{contract: _SupplyChain.contract, event: "RetirementRuled", logs: logs, sub: sub}, nil
}

// WatchRetirementRuled is a free log subscription operation binding the contract event 0x783a852a81e27e24a8bfbc9fe56d958fa5e5dfd38a17ddc0f9bd14cee94d1eb8.
//
// Solidity: event RetirementRuled(bytes32 indexed unitId, uint32 indexed retirementId, uint32 lab, address worker, bool confirmed, bytes32 evidenceHash)
func (_SupplyChain *SupplyChainFilterer) WatchRetirementRuled(opts *bind.WatchOpts, sink chan<- *SupplyChainRetirementRuled, unitId [][32]byte, retirementId []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "RetirementRuled", unitIdRule, retirementIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainRetirementRuled)
				if err := _SupplyChain.contract.UnpackLog(event, "RetirementRuled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRetirementRuled is a log parse operation binding the contract event 0x783a852a81e27e24a8bfbc9fe56d958fa5e5dfd38a17ddc0f9bd14cee94d1eb8.
//
// Solidity: event RetirementRuled(bytes32 indexed unitId, uint32 indexed retirementId, uint32 lab, address worker, bool confirmed, bytes32 evidenceHash)
func (_SupplyChain *SupplyChainFilterer) ParseRetirementRuled(log types.Log) (*SupplyChainRetirementRuled, error) {
	event := new(SupplyChainRetirementRuled)
	if err := _SupplyChain.contract.UnpackLog(event, "RetirementRuled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainRetirementRulesSetIterator is returned from FilterRetirementRulesSet and is used to iterate over the raw logs and unpacked data for RetirementRulesSet events raised by the SupplyChain contract.
type SupplyChainRetirementRulesSetIterator struct {
	Event *SupplyChainRetirementRulesSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainRetirementRulesSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainRetirementRulesSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainRetirementRulesSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainRetirementRulesSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainRetirementRulesSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainRetirementRulesSet represents a RetirementRulesSet event raised by the SupplyChain contract.
type SupplyChainRetirementRulesSet struct {
	Rules SupplyChainRetirementRules
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterRetirementRulesSet is a free log retrieval operation binding the contract event 0x7ae3a2be0e18819d3973fc4110de24ff7f7950df5911c807bb6eb73406794a05.
//
// Solidity: event RetirementRulesSet((uint256,uint64,uint64) rules)
func (_SupplyChain *SupplyChainFilterer) FilterRetirementRulesSet(opts *bind.FilterOpts) (*SupplyChainRetirementRulesSetIterator, error) {

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "RetirementRulesSet")
	if err != nil {
		return nil, err
	}
	return &SupplyChainRetirementRulesSetIterator{contract: _SupplyChain.contract, event: "RetirementRulesSet", logs: logs, sub: sub}, nil
}

// WatchRetirementRulesSet is a free log subscription operation binding the contract event 0x7ae3a2be0e18819d3973fc4110de24ff7f7950df5911c807bb6eb73406794a05.
//
// Solidity: event RetirementRulesSet((uint256,uint64,uint64) rules)
func (_SupplyChain *SupplyChainFilterer) WatchRetirementRulesSet(opts *bind.WatchOpts, sink chan<- *SupplyChainRetirementRulesSet) (event.Subscription, error) {

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "RetirementRulesSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainRetirementRulesSet)
				if err := _SupplyChain.contract.UnpackLog(event, "RetirementRulesSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRetirementRulesSet is a log parse operation binding the contract event 0x7ae3a2be0e18819d3973fc4110de24ff7f7950df5911c807bb6eb73406794a05.
//
// Solidity: event RetirementRulesSet((uint256,uint64,uint64) rules)
func (_SupplyChain *SupplyChainFilterer) ParseRetirementRulesSet(log types.Log) (*SupplyChainRetirementRulesSet, error) {
	event := new(SupplyChainRetirementRulesSet)
	if err := _SupplyChain.contract.UnpackLog(event, "RetirementRulesSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainSignedInIterator is returned from FilterSignedIn and is used to iterate over the raw logs and unpacked data for SignedIn events raised by the SupplyChain contract.
type SupplyChainSignedInIterator struct {
	Event *SupplyChainSignedIn // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainSignedInIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainSignedIn)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainSignedIn)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainSignedInIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainSignedInIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainSignedIn represents a SignedIn event raised by the SupplyChain contract.
type SupplyChainSignedIn struct {
	UnitId      [32]byte
	FromOrg     uint32
	ToOrg       uint32
	Worker      common.Address
	ExcessDoses *big.Int
	Surcharge   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSignedIn is a free log retrieval operation binding the contract event 0x34e58ef541652f3d42a647e44f81b1eb4cc3f75dd87b8051ad17ba64e909508d.
//
// Solidity: event SignedIn(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker, uint256 excessDoses, uint256 surcharge)
func (_SupplyChain *SupplyChainFilterer) FilterSignedIn(opts *bind.FilterOpts, unitId [][32]byte, fromOrg []uint32, toOrg []uint32) (*SupplyChainSignedInIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var fromOrgRule []interface{}
	for _, fromOrgItem := range fromOrg {
		fromOrgRule = append(fromOrgRule, fromOrgItem)
	}
	var toOrgRule []interface{}
	for _, toOrgItem := range toOrg {
		toOrgRule = append(toOrgRule, toOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "SignedIn", unitIdRule, fromOrgRule, toOrgRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainSignedInIterator{contract: _SupplyChain.contract, event: "SignedIn", logs: logs, sub: sub}, nil
}

// WatchSignedIn is a free log subscription operation binding the contract event 0x34e58ef541652f3d42a647e44f81b1eb4cc3f75dd87b8051ad17ba64e909508d.
//
// Solidity: event SignedIn(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker, uint256 excessDoses, uint256 surcharge)
func (_SupplyChain *SupplyChainFilterer) WatchSignedIn(opts *bind.WatchOpts, sink chan<- *SupplyChainSignedIn, unitId [][32]byte, fromOrg []uint32, toOrg []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var fromOrgRule []interface{}
	for _, fromOrgItem := range fromOrg {
		fromOrgRule = append(fromOrgRule, fromOrgItem)
	}
	var toOrgRule []interface{}
	for _, toOrgItem := range toOrg {
		toOrgRule = append(toOrgRule, toOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "SignedIn", unitIdRule, fromOrgRule, toOrgRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainSignedIn)
				if err := _SupplyChain.contract.UnpackLog(event, "SignedIn", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSignedIn is a log parse operation binding the contract event 0x34e58ef541652f3d42a647e44f81b1eb4cc3f75dd87b8051ad17ba64e909508d.
//
// Solidity: event SignedIn(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker, uint256 excessDoses, uint256 surcharge)
func (_SupplyChain *SupplyChainFilterer) ParseSignedIn(log types.Log) (*SupplyChainSignedIn, error) {
	event := new(SupplyChainSignedIn)
	if err := _SupplyChain.contract.UnpackLog(event, "SignedIn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainSignedOutIterator is returned from FilterSignedOut and is used to iterate over the raw logs and unpacked data for SignedOut events raised by the SupplyChain contract.
type SupplyChainSignedOutIterator struct {
	Event *SupplyChainSignedOut // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainSignedOutIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainSignedOut)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainSignedOut)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainSignedOutIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainSignedOutIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainSignedOut represents a SignedOut event raised by the SupplyChain contract.
type SupplyChainSignedOut struct {
	UnitId  [32]byte
	FromOrg uint32
	ToOrg   uint32
	Worker  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSignedOut is a free log retrieval operation binding the contract event 0xa09b207339881b4701dc86747feaf11c60d7e09a7c0463d46e1df8e93479decb.
//
// Solidity: event SignedOut(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker)
func (_SupplyChain *SupplyChainFilterer) FilterSignedOut(opts *bind.FilterOpts, unitId [][32]byte, fromOrg []uint32, toOrg []uint32) (*SupplyChainSignedOutIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var fromOrgRule []interface{}
	for _, fromOrgItem := range fromOrg {
		fromOrgRule = append(fromOrgRule, fromOrgItem)
	}
	var toOrgRule []interface{}
	for _, toOrgItem := range toOrg {
		toOrgRule = append(toOrgRule, toOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "SignedOut", unitIdRule, fromOrgRule, toOrgRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainSignedOutIterator{contract: _SupplyChain.contract, event: "SignedOut", logs: logs, sub: sub}, nil
}

// WatchSignedOut is a free log subscription operation binding the contract event 0xa09b207339881b4701dc86747feaf11c60d7e09a7c0463d46e1df8e93479decb.
//
// Solidity: event SignedOut(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker)
func (_SupplyChain *SupplyChainFilterer) WatchSignedOut(opts *bind.WatchOpts, sink chan<- *SupplyChainSignedOut, unitId [][32]byte, fromOrg []uint32, toOrg []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var fromOrgRule []interface{}
	for _, fromOrgItem := range fromOrg {
		fromOrgRule = append(fromOrgRule, fromOrgItem)
	}
	var toOrgRule []interface{}
	for _, toOrgItem := range toOrg {
		toOrgRule = append(toOrgRule, toOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "SignedOut", unitIdRule, fromOrgRule, toOrgRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainSignedOut)
				if err := _SupplyChain.contract.UnpackLog(event, "SignedOut", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSignedOut is a log parse operation binding the contract event 0xa09b207339881b4701dc86747feaf11c60d7e09a7c0463d46e1df8e93479decb.
//
// Solidity: event SignedOut(bytes32 indexed unitId, uint32 indexed fromOrg, uint32 indexed toOrg, address worker)
func (_SupplyChain *SupplyChainFilterer) ParseSignedOut(log types.Log) (*SupplyChainSignedOut, error) {
	event := new(SupplyChainSignedOut)
	if err := _SupplyChain.contract.UnpackLog(event, "SignedOut", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainUnitCommissionedIterator is returned from FilterUnitCommissioned and is used to iterate over the raw logs and unpacked data for UnitCommissioned events raised by the SupplyChain contract.
type SupplyChainUnitCommissionedIterator struct {
	Event *SupplyChainUnitCommissioned // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainUnitCommissionedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainUnitCommissioned)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainUnitCommissioned)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainUnitCommissionedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainUnitCommissionedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainUnitCommissioned represents a UnitCommissioned event raised by the SupplyChain contract.
type SupplyChainUnitCommissioned struct {
	UnitId    [32]byte
	OrgId     uint32
	Worker    common.Address
	ProductId [32]byte
	Doses     uint32
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterUnitCommissioned is a free log retrieval operation binding the contract event 0x8b18c48cb4e279f1a6a1dd278ab084c621d4d8246016c9e84ef029da44754654.
//
// Solidity: event UnitCommissioned(bytes32 indexed unitId, uint32 indexed orgId, address indexed worker, bytes32 productId, uint32 doses)
func (_SupplyChain *SupplyChainFilterer) FilterUnitCommissioned(opts *bind.FilterOpts, unitId [][32]byte, orgId []uint32, worker []common.Address) (*SupplyChainUnitCommissionedIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "UnitCommissioned", unitIdRule, orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainUnitCommissionedIterator{contract: _SupplyChain.contract, event: "UnitCommissioned", logs: logs, sub: sub}, nil
}

// WatchUnitCommissioned is a free log subscription operation binding the contract event 0x8b18c48cb4e279f1a6a1dd278ab084c621d4d8246016c9e84ef029da44754654.
//
// Solidity: event UnitCommissioned(bytes32 indexed unitId, uint32 indexed orgId, address indexed worker, bytes32 productId, uint32 doses)
func (_SupplyChain *SupplyChainFilterer) WatchUnitCommissioned(opts *bind.WatchOpts, sink chan<- *SupplyChainUnitCommissioned, unitId [][32]byte, orgId []uint32, worker []common.Address) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var workerRule []interface{}
	for _, workerItem := range worker {
		workerRule = append(workerRule, workerItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "UnitCommissioned", unitIdRule, orgIdRule, workerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainUnitCommissioned)
				if err := _SupplyChain.contract.UnpackLog(event, "UnitCommissioned", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnitCommissioned is a log parse operation binding the contract event 0x8b18c48cb4e279f1a6a1dd278ab084c621d4d8246016c9e84ef029da44754654.
//
// Solidity: event UnitCommissioned(bytes32 indexed unitId, uint32 indexed orgId, address indexed worker, bytes32 productId, uint32 doses)
func (_SupplyChain *SupplyChainFilterer) ParseUnitCommissioned(log types.Log) (*SupplyChainUnitCommissioned, error) {
	event := new(SupplyChainUnitCommissioned)
	if err := _SupplyChain.contract.UnpackLog(event, "UnitCommissioned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainUnitCondemnedIterator is returned from FilterUnitCondemned and is used to iterate over the raw logs and unpacked data for UnitCondemned events raised by the SupplyChain contract.
type SupplyChainUnitCondemnedIterator struct {
	Event *SupplyChainUnitCondemned // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainUnitCondemnedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainUnitCondemned)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainUnitCondemned)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainUnitCondemnedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainUnitCondemnedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainUnitCondemned represents a UnitCondemned event raised by the SupplyChain contract.
type SupplyChainUnitCondemned struct {
	UnitId     [32]byte
	AtFaultOrg uint32
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterUnitCondemned is a free log retrieval operation binding the contract event 0x1e598d54189c3549526645eb2cc0a7aee868527f4ed968d69733b40233e7d646.
//
// Solidity: event UnitCondemned(bytes32 indexed unitId, uint32 indexed atFaultOrg)
func (_SupplyChain *SupplyChainFilterer) FilterUnitCondemned(opts *bind.FilterOpts, unitId [][32]byte, atFaultOrg []uint32) (*SupplyChainUnitCondemnedIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var atFaultOrgRule []interface{}
	for _, atFaultOrgItem := range atFaultOrg {
		atFaultOrgRule = append(atFaultOrgRule, atFaultOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "UnitCondemned", unitIdRule, atFaultOrgRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainUnitCondemnedIterator{contract: _SupplyChain.contract, event: "UnitCondemned", logs: logs, sub: sub}, nil
}

// WatchUnitCondemned is a free log subscription operation binding the contract event 0x1e598d54189c3549526645eb2cc0a7aee868527f4ed968d69733b40233e7d646.
//
// Solidity: event UnitCondemned(bytes32 indexed unitId, uint32 indexed atFaultOrg)
func (_SupplyChain *SupplyChainFilterer) WatchUnitCondemned(opts *bind.WatchOpts, sink chan<- *SupplyChainUnitCondemned, unitId [][32]byte, atFaultOrg []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var atFaultOrgRule []interface{}
	for _, atFaultOrgItem := range atFaultOrg {
		atFaultOrgRule = append(atFaultOrgRule, atFaultOrgItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "UnitCondemned", unitIdRule, atFaultOrgRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainUnitCondemned)
				if err := _SupplyChain.contract.UnpackLog(event, "UnitCondemned", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnitCondemned is a log parse operation binding the contract event 0x1e598d54189c3549526645eb2cc0a7aee868527f4ed968d69733b40233e7d646.
//
// Solidity: event UnitCondemned(bytes32 indexed unitId, uint32 indexed atFaultOrg)
func (_SupplyChain *SupplyChainFilterer) ParseUnitCondemned(log types.Log) (*SupplyChainUnitCondemned, error) {
	event := new(SupplyChainUnitCondemned)
	if err := _SupplyChain.contract.UnpackLog(event, "UnitCondemned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainUnitDispensedIterator is returned from FilterUnitDispensed and is used to iterate over the raw logs and unpacked data for UnitDispensed events raised by the SupplyChain contract.
type SupplyChainUnitDispensedIterator struct {
	Event *SupplyChainUnitDispensed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainUnitDispensedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainUnitDispensed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainUnitDispensed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainUnitDispensedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainUnitDispensedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainUnitDispensed represents a UnitDispensed event raised by the SupplyChain contract.
type SupplyChainUnitDispensed struct {
	UnitId     [32]byte
	PharmacyId uint32
	OrderId    [32]byte
	Worker     common.Address
	Doses      uint32
	Remaining  uint32
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterUnitDispensed is a free log retrieval operation binding the contract event 0x48bbcd24efdc3d189bb9b92e72971f9173e39440027e252e2fb74dd96a14ca59.
//
// Solidity: event UnitDispensed(bytes32 indexed unitId, uint32 indexed pharmacyId, bytes32 indexed orderId, address worker, uint32 doses, uint32 remaining)
func (_SupplyChain *SupplyChainFilterer) FilterUnitDispensed(opts *bind.FilterOpts, unitId [][32]byte, pharmacyId []uint32, orderId [][32]byte) (*SupplyChainUnitDispensedIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var pharmacyIdRule []interface{}
	for _, pharmacyIdItem := range pharmacyId {
		pharmacyIdRule = append(pharmacyIdRule, pharmacyIdItem)
	}
	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "UnitDispensed", unitIdRule, pharmacyIdRule, orderIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainUnitDispensedIterator{contract: _SupplyChain.contract, event: "UnitDispensed", logs: logs, sub: sub}, nil
}

// WatchUnitDispensed is a free log subscription operation binding the contract event 0x48bbcd24efdc3d189bb9b92e72971f9173e39440027e252e2fb74dd96a14ca59.
//
// Solidity: event UnitDispensed(bytes32 indexed unitId, uint32 indexed pharmacyId, bytes32 indexed orderId, address worker, uint32 doses, uint32 remaining)
func (_SupplyChain *SupplyChainFilterer) WatchUnitDispensed(opts *bind.WatchOpts, sink chan<- *SupplyChainUnitDispensed, unitId [][32]byte, pharmacyId []uint32, orderId [][32]byte) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var pharmacyIdRule []interface{}
	for _, pharmacyIdItem := range pharmacyId {
		pharmacyIdRule = append(pharmacyIdRule, pharmacyIdItem)
	}
	var orderIdRule []interface{}
	for _, orderIdItem := range orderId {
		orderIdRule = append(orderIdRule, orderIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "UnitDispensed", unitIdRule, pharmacyIdRule, orderIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainUnitDispensed)
				if err := _SupplyChain.contract.UnpackLog(event, "UnitDispensed", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnitDispensed is a log parse operation binding the contract event 0x48bbcd24efdc3d189bb9b92e72971f9173e39440027e252e2fb74dd96a14ca59.
//
// Solidity: event UnitDispensed(bytes32 indexed unitId, uint32 indexed pharmacyId, bytes32 indexed orderId, address worker, uint32 doses, uint32 remaining)
func (_SupplyChain *SupplyChainFilterer) ParseUnitDispensed(log types.Log) (*SupplyChainUnitDispensed, error) {
	event := new(SupplyChainUnitDispensed)
	if err := _SupplyChain.contract.UnpackLog(event, "UnitDispensed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainUnitFrozenIterator is returned from FilterUnitFrozen and is used to iterate over the raw logs and unpacked data for UnitFrozen events raised by the SupplyChain contract.
type SupplyChainUnitFrozenIterator struct {
	Event *SupplyChainUnitFrozen // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainUnitFrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainUnitFrozen)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainUnitFrozen)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainUnitFrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainUnitFrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainUnitFrozen represents a UnitFrozen event raised by the SupplyChain contract.
type SupplyChainUnitFrozen struct {
	UnitId [32]byte
	Frozen bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterUnitFrozen is a free log retrieval operation binding the contract event 0x86ff0360a106050ba1bf141def234fe082c38afc8ce7abc44bac0c70fbb75847.
//
// Solidity: event UnitFrozen(bytes32 indexed unitId, bool frozen)
func (_SupplyChain *SupplyChainFilterer) FilterUnitFrozen(opts *bind.FilterOpts, unitId [][32]byte) (*SupplyChainUnitFrozenIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "UnitFrozen", unitIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainUnitFrozenIterator{contract: _SupplyChain.contract, event: "UnitFrozen", logs: logs, sub: sub}, nil
}

// WatchUnitFrozen is a free log subscription operation binding the contract event 0x86ff0360a106050ba1bf141def234fe082c38afc8ce7abc44bac0c70fbb75847.
//
// Solidity: event UnitFrozen(bytes32 indexed unitId, bool frozen)
func (_SupplyChain *SupplyChainFilterer) WatchUnitFrozen(opts *bind.WatchOpts, sink chan<- *SupplyChainUnitFrozen, unitId [][32]byte) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "UnitFrozen", unitIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainUnitFrozen)
				if err := _SupplyChain.contract.UnpackLog(event, "UnitFrozen", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnitFrozen is a log parse operation binding the contract event 0x86ff0360a106050ba1bf141def234fe082c38afc8ce7abc44bac0c70fbb75847.
//
// Solidity: event UnitFrozen(bytes32 indexed unitId, bool frozen)
func (_SupplyChain *SupplyChainFilterer) ParseUnitFrozen(log types.Log) (*SupplyChainUnitFrozen, error) {
	event := new(SupplyChainUnitFrozen)
	if err := _SupplyChain.contract.UnpackLog(event, "UnitFrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SupplyChainUnitRetiredIterator is returned from FilterUnitRetired and is used to iterate over the raw logs and unpacked data for UnitRetired events raised by the SupplyChain contract.
type SupplyChainUnitRetiredIterator struct {
	Event *SupplyChainUnitRetired // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *SupplyChainUnitRetiredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainUnitRetired)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(SupplyChainUnitRetired)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *SupplyChainUnitRetiredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainUnitRetiredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainUnitRetired represents a UnitRetired event raised by the SupplyChain contract.
type SupplyChainUnitRetired struct {
	UnitId       [32]byte
	RetirementId uint32
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUnitRetired is a free log retrieval operation binding the contract event 0x5a0f135012d6ae7412012811365bc20e011631e4709fa9547828c18962209658.
//
// Solidity: event UnitRetired(bytes32 indexed unitId, uint32 indexed retirementId)
func (_SupplyChain *SupplyChainFilterer) FilterUnitRetired(opts *bind.FilterOpts, unitId [][32]byte, retirementId []uint32) (*SupplyChainUnitRetiredIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "UnitRetired", unitIdRule, retirementIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainUnitRetiredIterator{contract: _SupplyChain.contract, event: "UnitRetired", logs: logs, sub: sub}, nil
}

// WatchUnitRetired is a free log subscription operation binding the contract event 0x5a0f135012d6ae7412012811365bc20e011631e4709fa9547828c18962209658.
//
// Solidity: event UnitRetired(bytes32 indexed unitId, uint32 indexed retirementId)
func (_SupplyChain *SupplyChainFilterer) WatchUnitRetired(opts *bind.WatchOpts, sink chan<- *SupplyChainUnitRetired, unitId [][32]byte, retirementId []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var retirementIdRule []interface{}
	for _, retirementIdItem := range retirementId {
		retirementIdRule = append(retirementIdRule, retirementIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "UnitRetired", unitIdRule, retirementIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainUnitRetired)
				if err := _SupplyChain.contract.UnpackLog(event, "UnitRetired", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnitRetired is a log parse operation binding the contract event 0x5a0f135012d6ae7412012811365bc20e011631e4709fa9547828c18962209658.
//
// Solidity: event UnitRetired(bytes32 indexed unitId, uint32 indexed retirementId)
func (_SupplyChain *SupplyChainFilterer) ParseUnitRetired(log types.Log) (*SupplyChainUnitRetired, error) {
	event := new(SupplyChainUnitRetired)
	if err := _SupplyChain.contract.UnpackLog(event, "UnitRetired", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VolumePolicyMetaData contains all meta data concerning the VolumePolicy contract.
var VolumePolicyMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"periodLength_\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidParameter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSupplyChain\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"bps\",\"type\":\"uint256\"}],\"name\":\"FacilityMultiplierSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"period\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"level\",\"type\":\"uint64\"}],\"name\":\"LevelChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"supplyChain\",\"type\":\"address\"}],\"name\":\"SupplyChainSet\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"CEILING_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"FLOOR_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"HEADROOM_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"STEP_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"\",\"type\":\"uint8\"}],\"name\":\"facilityMultiplierBps\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"periodLength\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"prescriberOrg\",\"type\":\"uint32\"}],\"name\":\"prescriberStatus\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"prescribed\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"approved\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"prescriberOrg\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"recordDispense\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"recordReceipt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"excess\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"usage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"period\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"period\",\"type\":\"uint64\"}],\"name\":\"recordReturn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"bps\",\"type\":\"uint256\"}],\"name\":\"setFacilityMultiplier\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"supplyChain_\",\"type\":\"address\"}],\"name\":\"setSupplyChain\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"}],\"name\":\"status\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"usage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"dispensed\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60c060405234801561000f575f5ffd5b5060405161183438038061183483398101604081905261002e91610238565b826001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b610065816100e5565b50806001600160401b03165f0361008f57604051630309cb8760e51b815260040160405180910390fd5b6001600160a01b0382166080526001600160401b03811660a0526100b66001612710610101565b6100c36002613a98610101565b6100d06003617530610101565b6100dd6004617530610101565b5050506102ca565b600180546001600160a01b03191690556100fe816101d5565b50565b5f8260048111156101145761011461028d565b1480610121575061271081105b806101375750610134612710600a6102a1565b81115b1561015557604051630309cb8760e51b815260040160405180910390fd5b8060035f84600481111561016b5761016b61028d565b600481111561017c5761017c61028d565b815260208101919091526040015f205581600481111561019e5761019e61028d565b6040518281527f021651556e971ce64ded6db82575aa56c4dc604da6bfc8dc93776d7aa9cabefa9060200160405180910390a25050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b03811681146100fe575f5ffd5b5f5f5f6060848603121561024a575f5ffd5b835161025581610224565b602085015190935061026681610224565b60408501519092506001600160401b0381168114610282575f5ffd5b809150509250925092565b634e487b7160e01b5f52602160045260245ffd5b80820281158282048414176102c457634e487b7160e01b5f52601160045260245ffd5b92915050565b60805160a05161150a61032a5f395f81816102a6015281816107700152818161092001528181610b9201528181610bc601528181610bef0152610f9f01525f81816101b60152818161099001528181610c870152610f26015261150a5ff3fe608060405234801561000f575f5ffd5b5060043610610127575f3560e01c80638f75a0ee116100a9578063d2ca21151161006e578063d2ca2115146102a1578063e30c3978146102e0578063e6f7e6d6146102f1578063f2fde38b14610304578063fbcdd54814610317575f5ffd5b80638f75a0ee1461024a578063ad6d313714610269578063b80542be1461027c578063b9f30afd1461028f578063c46f226e14610298575f5ffd5b806379ba5097116100ef57806379ba5097146101a95780637b103999146101b15780638174263b146101f057806388d84b66146102275780638da5cb5b1461023a575f5ffd5b806304871fe21461012b578063348425e6146101475780634c15fd7c14610183578063555ab26d1461018c578063715018a6146101a1575b5f5ffd5b610134613a9881565b6040519081526020015b60405180910390f35b61015a61015536600461124c565b61034a565b604080519485526020850193909352918301526001600160401b0316606082015260800161013e565b6101346105dc81565b61019f61019a366004611289565b61049d565b005b61019f6104b3565b61019f6104d4565b6101d87f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b03909116815260200161013e565b6102036101fe3660046112b3565b61051d565b6040805193845260208401929092526001600160401b03169082015260600161013e565b6002546101d8906001600160a01b031681565b5f546001600160a01b03166101d8565b6101346102583660046112cc565b60036020525f908152604090205481565b61019f6102773660046112e7565b61055e565b61019f61028a366004611321565b61060b565b61013461138881565b6101346103e881565b6102c87f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160401b03909116815260200161013e565b6001546001600160a01b03166101d8565b61019f6102ff366004611365565b610729565b61019f6103123660046112e7565b610895565b61032a6103253660046112b3565b610905565b604080516001600160401b0393841681529290911660208301520161013e565b6002545f908190819081906001600160a01b0316331461037d576040516389206c0d60e01b815260040160405180910390fd5b5f61038787610a09565b805490915063ffffffff87169082906011906103b4908490600160881b90046001600160401b03166113b9565b82546001600160401b0391821661010093840a90810290830219909116179092556040805160c081018252855460ff81161515825292830484166020820152600160481b8304841691810191909152600160881b9091048216606082015260018401548083166080830152600160401b900490911660a08201526104389150610b83565b8154909450610458908890600160481b90046001600160401b0316610c59565b9250828411610467575f610480565b61048061047484866113d8565b8763ffffffff16610d3e565b905490979396509194505061010090046001600160401b03169150565b6104a5610d4d565b6104af8282610d7b565b5050565b6104bb610d4d565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b031681146105115760405163118cdaa760e01b81526001600160a01b03821660048201526024015b60405180910390fd5b61051a81610e4f565b50565b5f5f5f5f61052a85610e68565b905061053581610b83565b61054c8683604001516001600160401b0316610c59565b60a09092015190969195509350915050565b610566610d4d565b6002546001600160a01b0316156105905760405163a741a04560e01b815260040160405180910390fd5b6001600160a01b0381166105b757604051630309cb8760e51b815260040160405180910390fd5b600280546001600160a01b0319166001600160a01b0383169081179091556040519081527ffcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de7049060200160405180910390a150565b6002546001600160a01b03163314610636576040516389206c0d60e01b815260040160405180910390fd5b5f61064084610a09565b80549091506001600160401b036101009091048116908316036106b057805463ffffffff8416908290601190610687908490600160881b90046001600160401b03166113eb565b92506101000a8154816001600160401b0302191690836001600160401b03160217905550610723565b805461010090046001600160401b03166106cb8360016113b9565b6001600160401b0316036107235760018101805463ffffffff851691905f906106fe9084906001600160401b03166113eb565b92506101000a8154816001600160401b0302191690836001600160401b031602179055505b50505050565b6002546001600160a01b03163314610754576040516389206c0d60e01b815260040160405180910390fd5b5f5f61075f84610905565b9150915060405180604001604052807f00000000000000000000000000000000000000000000000000000000000000004261079a919061141e565b6001600160401b031681526020016107b863ffffffff8616856113b9565b6001600160401b0390811690915263ffffffff86165f90815260056020908152604082208451815495909201518416600160401b026001600160801b0319909516918416919091179390931790925583811690831611610818575f610822565b61082283836113eb565b6001600160401b0316905061083d8463ffffffff1682610d3e565b61084687610a09565b6001018054600890610869908490600160401b90046001600160401b03166113b9565b92506101000a8154816001600160401b0302191690836001600160401b03160217905550505050505050565b61089d610d4d565b600180546001600160a01b0383166001600160a01b031990911681179091556108cd5f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b63ffffffff81165f90815260056020526040812081906109457f00000000000000000000000000000000000000000000000000000000000000004261141e565b81546001600160401b0390811691161461095f575f610972565b8054600160401b90046001600160401b03165b6040516304a2e02760e11b815263ffffffff861660048201529093507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690630945c04e90602401602060405180830381865afa1580156109dd573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610a01919061144b565b915050915091565b63ffffffff81165f90815260046020526040812090610a2783610e68565b82546040820151919250600160481b90046001600160401b03908116911614610aa8578263ffffffff167fb411bca5ba27920c5d451ccb0f440c986e97b46d9f20cf9ada69af7a84f0799f82602001518360400151604051610a9f9291906001600160401b0392831681529116602082015260400190565b60405180910390a25b63ffffffff929092165f90815260046020908152604091829020845181549286015193860151606087015168ffffffffffffffffff1990941691151568ffffffffffffffff001916919091176101006001600160401b03958616021778ffffffffffffffffffffffffffffffff0000000000000000001916600160481b9185169190910267ffffffffffffffff60881b191617600160881b9284169290920291909117815560808401516001909101805460a0909501519183166001600160801b031990951694909417600160401b91909216021790915590565b5f80610bb86001600160401b037f00000000000000000000000000000000000000000000000000000000000000001642611466565b610beb906001600160401b037f0000000000000000000000000000000000000000000000000000000000000000166113d8565b90507f00000000000000000000000000000000000000000000000000000000000000006001600160401b03168184608001516001600160401b0316610c309190611479565b610c3a9190611490565b83606001516001600160401b0316610c5291906114a3565b9392505050565b6040516340cf000d60e11b815263ffffffff831660048201525f906127109060039083906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063819e001a90602401602060405180830381865afa158015610ccc573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610cf091906114b6565b6004811115610d0157610d016114d1565b6004811115610d1257610d126114d1565b81526020019081526020015f205483610d2b9190611479565b610d359190611490565b90505b92915050565b5f828218828410028218610d35565b5f546001600160a01b03163314610d795760405163118cdaa760e01b8152336004820152602401610508565b565b5f826004811115610d8e57610d8e6114d1565b1480610d9b575061271081105b80610db15750610dae612710600a611479565b81115b15610dcf57604051630309cb8760e51b815260040160405180910390fd5b8060035f846004811115610de557610de56114d1565b6004811115610df657610df66114d1565b815260208101919091526040015f2055816004811115610e1857610e186114d1565b6040518281527f021651556e971ce64ded6db82575aa56c4dc604da6bfc8dc93776d7aa9cabefa9060200160405180910390a25050565b600180546001600160a01b031916905561051a8161111c565b6040805160c0810182525f80825260208201819052918101829052606081018290526080810182905260a08101919091525063ffffffff81165f818152600460208181526040808420815160c081018352815460ff81161515825261010081046001600160401b0390811695830195909552600160481b8104851682850152600160881b9004841660608201526001909101548084166080830152600160401b900490921660a0830152516304a2e02760e11b8152918201939093527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690630945c04e90602401602060405180830381865afa158015610f73573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610f97919061144b565b90505f610fc47f00000000000000000000000000000000000000000000000000000000000000004261141e565b8351909150610fec57600183526001600160401b039081166020840152166040820152919050565b5f836020015182610ffd91906113eb565b6001600160401b0316905080156110a9575f5b818110801561101f5750600c81105b156110765761105285604001516001600160401b03168660a001516001600160401b0316866001600160401b031661116b565b6001600160401b031660408601525f60a086015261106f816114e5565b9050611010565b5080600114611085575f61108b565b83606001515b6001600160401b0390811660808601525f6060860152821660208501525b61110584604001516001600160401b0316612710611388866001600160401b03166110d49190611479565b6110de9190611490565b6127106110f6613a986001600160401b038916611479565b6111009190611490565b611209565b6001600160401b0316604085015250919392505050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f8061271061117c6105dc826114a3565b6111869086611479565b6111909190611490565b90506111d2816127106111a56103e8826113d8565b6111af9089611479565b6111b99190611490565b6127106111c86103e8826114a3565b6110f6908a611479565b9050611200816127106111e761138887611479565b6111f19190611490565b6127106110f6613a9888611479565b95945050505050565b5f61121d6112178585611225565b83610d3e565b949350505050565b5f828218828411028218610d35565b803563ffffffff81168114611247575f5ffd5b919050565b5f5f6040838503121561125d575f5ffd5b61126683611234565b915061127460208401611234565b90509250929050565b6005811061051a575f5ffd5b5f5f6040838503121561129a575f5ffd5b82356112a58161127d565b946020939093013593505050565b5f602082840312156112c3575f5ffd5b610d3582611234565b5f602082840312156112dc575f5ffd5b8135610c528161127d565b5f602082840312156112f7575f5ffd5b81356001600160a01b0381168114610c52575f5ffd5b6001600160401b038116811461051a575f5ffd5b5f5f5f60608486031215611333575f5ffd5b61133c84611234565b925061134a60208501611234565b9150604084013561135a8161130d565b809150509250925092565b5f5f5f60608486031215611377575f5ffd5b61138084611234565b925061138e60208501611234565b915061139c60408501611234565b90509250925092565b634e487b7160e01b5f52601160045260245ffd5b6001600160401b038181168382160190811115610d3857610d386113a5565b81810381811115610d3857610d386113a5565b6001600160401b038281168282160390811115610d3857610d386113a5565b634e487b7160e01b5f52601260045260245ffd5b5f6001600160401b038316806114365761143661140a565b806001600160401b0384160491505092915050565b5f6020828403121561145b575f5ffd5b8151610c528161130d565b5f826114745761147461140a565b500690565b8082028115828204841417610d3857610d386113a5565b5f8261149e5761149e61140a565b500490565b80820180821115610d3857610d386113a5565b5f602082840312156114c6575f5ffd5b8151610c528161127d565b634e487b7160e01b5f52602160045260245ffd5b5f600182016114f6576114f66113a5565b506001019056fea164736f6c6343000827000a",
}

// VolumePolicyABI is the input ABI used to generate the binding from.
// Deprecated: Use VolumePolicyMetaData.ABI instead.
var VolumePolicyABI = VolumePolicyMetaData.ABI

// VolumePolicyBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VolumePolicyMetaData.Bin instead.
var VolumePolicyBin = VolumePolicyMetaData.Bin

// DeployVolumePolicy deploys a new Ethereum contract, binding an instance of VolumePolicy to it.
func DeployVolumePolicy(auth *bind.TransactOpts, backend bind.ContractBackend, governance common.Address, registry_ common.Address, periodLength_ uint64) (common.Address, *types.Transaction, *VolumePolicy, error) {
	parsed, err := VolumePolicyMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VolumePolicyBin), backend, governance, registry_, periodLength_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &VolumePolicy{VolumePolicyCaller: VolumePolicyCaller{contract: contract}, VolumePolicyTransactor: VolumePolicyTransactor{contract: contract}, VolumePolicyFilterer: VolumePolicyFilterer{contract: contract}}, nil
}

// VolumePolicy is an auto generated Go binding around an Ethereum contract.
type VolumePolicy struct {
	VolumePolicyCaller     // Read-only binding to the contract
	VolumePolicyTransactor // Write-only binding to the contract
	VolumePolicyFilterer   // Log filterer for contract events
}

// VolumePolicyCaller is an auto generated read-only Go binding around an Ethereum contract.
type VolumePolicyCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VolumePolicyTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VolumePolicyTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VolumePolicyFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VolumePolicyFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VolumePolicySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VolumePolicySession struct {
	Contract     *VolumePolicy     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VolumePolicyCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VolumePolicyCallerSession struct {
	Contract *VolumePolicyCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// VolumePolicyTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VolumePolicyTransactorSession struct {
	Contract     *VolumePolicyTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// VolumePolicyRaw is an auto generated low-level Go binding around an Ethereum contract.
type VolumePolicyRaw struct {
	Contract *VolumePolicy // Generic contract binding to access the raw methods on
}

// VolumePolicyCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VolumePolicyCallerRaw struct {
	Contract *VolumePolicyCaller // Generic read-only contract binding to access the raw methods on
}

// VolumePolicyTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VolumePolicyTransactorRaw struct {
	Contract *VolumePolicyTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVolumePolicy creates a new instance of VolumePolicy, bound to a specific deployed contract.
func NewVolumePolicy(address common.Address, backend bind.ContractBackend) (*VolumePolicy, error) {
	contract, err := bindVolumePolicy(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VolumePolicy{VolumePolicyCaller: VolumePolicyCaller{contract: contract}, VolumePolicyTransactor: VolumePolicyTransactor{contract: contract}, VolumePolicyFilterer: VolumePolicyFilterer{contract: contract}}, nil
}

// NewVolumePolicyCaller creates a new read-only instance of VolumePolicy, bound to a specific deployed contract.
func NewVolumePolicyCaller(address common.Address, caller bind.ContractCaller) (*VolumePolicyCaller, error) {
	contract, err := bindVolumePolicy(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VolumePolicyCaller{contract: contract}, nil
}

// NewVolumePolicyTransactor creates a new write-only instance of VolumePolicy, bound to a specific deployed contract.
func NewVolumePolicyTransactor(address common.Address, transactor bind.ContractTransactor) (*VolumePolicyTransactor, error) {
	contract, err := bindVolumePolicy(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VolumePolicyTransactor{contract: contract}, nil
}

// NewVolumePolicyFilterer creates a new log filterer instance of VolumePolicy, bound to a specific deployed contract.
func NewVolumePolicyFilterer(address common.Address, filterer bind.ContractFilterer) (*VolumePolicyFilterer, error) {
	contract, err := bindVolumePolicy(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VolumePolicyFilterer{contract: contract}, nil
}

// bindVolumePolicy binds a generic wrapper to an already deployed contract.
func bindVolumePolicy(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VolumePolicyMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VolumePolicy *VolumePolicyRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VolumePolicy.Contract.VolumePolicyCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VolumePolicy *VolumePolicyRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VolumePolicy.Contract.VolumePolicyTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VolumePolicy *VolumePolicyRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VolumePolicy.Contract.VolumePolicyTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VolumePolicy *VolumePolicyCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VolumePolicy.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VolumePolicy *VolumePolicyTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VolumePolicy.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VolumePolicy *VolumePolicyTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VolumePolicy.Contract.contract.Transact(opts, method, params...)
}

// CEILINGBPS is a free data retrieval call binding the contract method 0x04871fe2.
//
// Solidity: function CEILING_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCaller) CEILINGBPS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "CEILING_BPS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CEILINGBPS is a free data retrieval call binding the contract method 0x04871fe2.
//
// Solidity: function CEILING_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicySession) CEILINGBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.CEILINGBPS(&_VolumePolicy.CallOpts)
}

// CEILINGBPS is a free data retrieval call binding the contract method 0x04871fe2.
//
// Solidity: function CEILING_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCallerSession) CEILINGBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.CEILINGBPS(&_VolumePolicy.CallOpts)
}

// FLOORBPS is a free data retrieval call binding the contract method 0xb9f30afd.
//
// Solidity: function FLOOR_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCaller) FLOORBPS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "FLOOR_BPS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FLOORBPS is a free data retrieval call binding the contract method 0xb9f30afd.
//
// Solidity: function FLOOR_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicySession) FLOORBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.FLOORBPS(&_VolumePolicy.CallOpts)
}

// FLOORBPS is a free data retrieval call binding the contract method 0xb9f30afd.
//
// Solidity: function FLOOR_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCallerSession) FLOORBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.FLOORBPS(&_VolumePolicy.CallOpts)
}

// HEADROOMBPS is a free data retrieval call binding the contract method 0x4c15fd7c.
//
// Solidity: function HEADROOM_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCaller) HEADROOMBPS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "HEADROOM_BPS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// HEADROOMBPS is a free data retrieval call binding the contract method 0x4c15fd7c.
//
// Solidity: function HEADROOM_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicySession) HEADROOMBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.HEADROOMBPS(&_VolumePolicy.CallOpts)
}

// HEADROOMBPS is a free data retrieval call binding the contract method 0x4c15fd7c.
//
// Solidity: function HEADROOM_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCallerSession) HEADROOMBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.HEADROOMBPS(&_VolumePolicy.CallOpts)
}

// STEPBPS is a free data retrieval call binding the contract method 0xc46f226e.
//
// Solidity: function STEP_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCaller) STEPBPS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "STEP_BPS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// STEPBPS is a free data retrieval call binding the contract method 0xc46f226e.
//
// Solidity: function STEP_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicySession) STEPBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.STEPBPS(&_VolumePolicy.CallOpts)
}

// STEPBPS is a free data retrieval call binding the contract method 0xc46f226e.
//
// Solidity: function STEP_BPS() view returns(uint256)
func (_VolumePolicy *VolumePolicyCallerSession) STEPBPS() (*big.Int, error) {
	return _VolumePolicy.Contract.STEPBPS(&_VolumePolicy.CallOpts)
}

// FacilityMultiplierBps is a free data retrieval call binding the contract method 0x8f75a0ee.
//
// Solidity: function facilityMultiplierBps(uint8 ) view returns(uint256)
func (_VolumePolicy *VolumePolicyCaller) FacilityMultiplierBps(opts *bind.CallOpts, arg0 uint8) (*big.Int, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "facilityMultiplierBps", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FacilityMultiplierBps is a free data retrieval call binding the contract method 0x8f75a0ee.
//
// Solidity: function facilityMultiplierBps(uint8 ) view returns(uint256)
func (_VolumePolicy *VolumePolicySession) FacilityMultiplierBps(arg0 uint8) (*big.Int, error) {
	return _VolumePolicy.Contract.FacilityMultiplierBps(&_VolumePolicy.CallOpts, arg0)
}

// FacilityMultiplierBps is a free data retrieval call binding the contract method 0x8f75a0ee.
//
// Solidity: function facilityMultiplierBps(uint8 ) view returns(uint256)
func (_VolumePolicy *VolumePolicyCallerSession) FacilityMultiplierBps(arg0 uint8) (*big.Int, error) {
	return _VolumePolicy.Contract.FacilityMultiplierBps(&_VolumePolicy.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VolumePolicy *VolumePolicyCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VolumePolicy *VolumePolicySession) Owner() (common.Address, error) {
	return _VolumePolicy.Contract.Owner(&_VolumePolicy.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VolumePolicy *VolumePolicyCallerSession) Owner() (common.Address, error) {
	return _VolumePolicy.Contract.Owner(&_VolumePolicy.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VolumePolicy *VolumePolicyCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VolumePolicy *VolumePolicySession) PendingOwner() (common.Address, error) {
	return _VolumePolicy.Contract.PendingOwner(&_VolumePolicy.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VolumePolicy *VolumePolicyCallerSession) PendingOwner() (common.Address, error) {
	return _VolumePolicy.Contract.PendingOwner(&_VolumePolicy.CallOpts)
}

// PeriodLength is a free data retrieval call binding the contract method 0xd2ca2115.
//
// Solidity: function periodLength() view returns(uint64)
func (_VolumePolicy *VolumePolicyCaller) PeriodLength(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "periodLength")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// PeriodLength is a free data retrieval call binding the contract method 0xd2ca2115.
//
// Solidity: function periodLength() view returns(uint64)
func (_VolumePolicy *VolumePolicySession) PeriodLength() (uint64, error) {
	return _VolumePolicy.Contract.PeriodLength(&_VolumePolicy.CallOpts)
}

// PeriodLength is a free data retrieval call binding the contract method 0xd2ca2115.
//
// Solidity: function periodLength() view returns(uint64)
func (_VolumePolicy *VolumePolicyCallerSession) PeriodLength() (uint64, error) {
	return _VolumePolicy.Contract.PeriodLength(&_VolumePolicy.CallOpts)
}

// PrescriberStatus is a free data retrieval call binding the contract method 0xfbcdd548.
//
// Solidity: function prescriberStatus(uint32 prescriberOrg) view returns(uint64 prescribed, uint64 approved)
func (_VolumePolicy *VolumePolicyCaller) PrescriberStatus(opts *bind.CallOpts, prescriberOrg uint32) (struct {
	Prescribed uint64
	Approved   uint64
}, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "prescriberStatus", prescriberOrg)

	outstruct := new(struct {
		Prescribed uint64
		Approved   uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Prescribed = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.Approved = *abi.ConvertType(out[1], new(uint64)).(*uint64)

	return *outstruct, err

}

// PrescriberStatus is a free data retrieval call binding the contract method 0xfbcdd548.
//
// Solidity: function prescriberStatus(uint32 prescriberOrg) view returns(uint64 prescribed, uint64 approved)
func (_VolumePolicy *VolumePolicySession) PrescriberStatus(prescriberOrg uint32) (struct {
	Prescribed uint64
	Approved   uint64
}, error) {
	return _VolumePolicy.Contract.PrescriberStatus(&_VolumePolicy.CallOpts, prescriberOrg)
}

// PrescriberStatus is a free data retrieval call binding the contract method 0xfbcdd548.
//
// Solidity: function prescriberStatus(uint32 prescriberOrg) view returns(uint64 prescribed, uint64 approved)
func (_VolumePolicy *VolumePolicyCallerSession) PrescriberStatus(prescriberOrg uint32) (struct {
	Prescribed uint64
	Approved   uint64
}, error) {
	return _VolumePolicy.Contract.PrescriberStatus(&_VolumePolicy.CallOpts, prescriberOrg)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_VolumePolicy *VolumePolicyCaller) Registry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "registry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_VolumePolicy *VolumePolicySession) Registry() (common.Address, error) {
	return _VolumePolicy.Contract.Registry(&_VolumePolicy.CallOpts)
}

// Registry is a free data retrieval call binding the contract method 0x7b103999.
//
// Solidity: function registry() view returns(address)
func (_VolumePolicy *VolumePolicyCallerSession) Registry() (common.Address, error) {
	return _VolumePolicy.Contract.Registry(&_VolumePolicy.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_VolumePolicy *VolumePolicyCaller) RenounceOwnership(opts *bind.CallOpts) error {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "renounceOwnership")

	if err != nil {
		return err
	}

	return err

}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_VolumePolicy *VolumePolicySession) RenounceOwnership() error {
	return _VolumePolicy.Contract.RenounceOwnership(&_VolumePolicy.CallOpts)
}

// RenounceOwnership is a free data retrieval call binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() view returns()
func (_VolumePolicy *VolumePolicyCallerSession) RenounceOwnership() error {
	return _VolumePolicy.Contract.RenounceOwnership(&_VolumePolicy.CallOpts)
}

// Status is a free data retrieval call binding the contract method 0x8174263b.
//
// Solidity: function status(uint32 pharmacyId) view returns(uint256 usage, uint256 expected, uint64 dispensed)
func (_VolumePolicy *VolumePolicyCaller) Status(opts *bind.CallOpts, pharmacyId uint32) (struct {
	Usage     *big.Int
	Expected  *big.Int
	Dispensed uint64
}, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "status", pharmacyId)

	outstruct := new(struct {
		Usage     *big.Int
		Expected  *big.Int
		Dispensed uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Usage = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Expected = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Dispensed = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// Status is a free data retrieval call binding the contract method 0x8174263b.
//
// Solidity: function status(uint32 pharmacyId) view returns(uint256 usage, uint256 expected, uint64 dispensed)
func (_VolumePolicy *VolumePolicySession) Status(pharmacyId uint32) (struct {
	Usage     *big.Int
	Expected  *big.Int
	Dispensed uint64
}, error) {
	return _VolumePolicy.Contract.Status(&_VolumePolicy.CallOpts, pharmacyId)
}

// Status is a free data retrieval call binding the contract method 0x8174263b.
//
// Solidity: function status(uint32 pharmacyId) view returns(uint256 usage, uint256 expected, uint64 dispensed)
func (_VolumePolicy *VolumePolicyCallerSession) Status(pharmacyId uint32) (struct {
	Usage     *big.Int
	Expected  *big.Int
	Dispensed uint64
}, error) {
	return _VolumePolicy.Contract.Status(&_VolumePolicy.CallOpts, pharmacyId)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_VolumePolicy *VolumePolicyCaller) SupplyChain(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VolumePolicy.contract.Call(opts, &out, "supplyChain")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_VolumePolicy *VolumePolicySession) SupplyChain() (common.Address, error) {
	return _VolumePolicy.Contract.SupplyChain(&_VolumePolicy.CallOpts)
}

// SupplyChain is a free data retrieval call binding the contract method 0x88d84b66.
//
// Solidity: function supplyChain() view returns(address)
func (_VolumePolicy *VolumePolicyCallerSession) SupplyChain() (common.Address, error) {
	return _VolumePolicy.Contract.SupplyChain(&_VolumePolicy.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VolumePolicy *VolumePolicyTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VolumePolicy *VolumePolicySession) AcceptOwnership() (*types.Transaction, error) {
	return _VolumePolicy.Contract.AcceptOwnership(&_VolumePolicy.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VolumePolicy *VolumePolicyTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _VolumePolicy.Contract.AcceptOwnership(&_VolumePolicy.TransactOpts)
}

// RecordDispense is a paid mutator transaction binding the contract method 0xe6f7e6d6.
//
// Solidity: function recordDispense(uint32 pharmacyId, uint32 prescriberOrg, uint32 doses) returns()
func (_VolumePolicy *VolumePolicyTransactor) RecordDispense(opts *bind.TransactOpts, pharmacyId uint32, prescriberOrg uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "recordDispense", pharmacyId, prescriberOrg, doses)
}

// RecordDispense is a paid mutator transaction binding the contract method 0xe6f7e6d6.
//
// Solidity: function recordDispense(uint32 pharmacyId, uint32 prescriberOrg, uint32 doses) returns()
func (_VolumePolicy *VolumePolicySession) RecordDispense(pharmacyId uint32, prescriberOrg uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordDispense(&_VolumePolicy.TransactOpts, pharmacyId, prescriberOrg, doses)
}

// RecordDispense is a paid mutator transaction binding the contract method 0xe6f7e6d6.
//
// Solidity: function recordDispense(uint32 pharmacyId, uint32 prescriberOrg, uint32 doses) returns()
func (_VolumePolicy *VolumePolicyTransactorSession) RecordDispense(pharmacyId uint32, prescriberOrg uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordDispense(&_VolumePolicy.TransactOpts, pharmacyId, prescriberOrg, doses)
}

// RecordReceipt is a paid mutator transaction binding the contract method 0x348425e6.
//
// Solidity: function recordReceipt(uint32 pharmacyId, uint32 doses) returns(uint256 excess, uint256 usage, uint256 expected, uint64 period)
func (_VolumePolicy *VolumePolicyTransactor) RecordReceipt(opts *bind.TransactOpts, pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "recordReceipt", pharmacyId, doses)
}

// RecordReceipt is a paid mutator transaction binding the contract method 0x348425e6.
//
// Solidity: function recordReceipt(uint32 pharmacyId, uint32 doses) returns(uint256 excess, uint256 usage, uint256 expected, uint64 period)
func (_VolumePolicy *VolumePolicySession) RecordReceipt(pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordReceipt(&_VolumePolicy.TransactOpts, pharmacyId, doses)
}

// RecordReceipt is a paid mutator transaction binding the contract method 0x348425e6.
//
// Solidity: function recordReceipt(uint32 pharmacyId, uint32 doses) returns(uint256 excess, uint256 usage, uint256 expected, uint64 period)
func (_VolumePolicy *VolumePolicyTransactorSession) RecordReceipt(pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordReceipt(&_VolumePolicy.TransactOpts, pharmacyId, doses)
}

// RecordReturn is a paid mutator transaction binding the contract method 0xb80542be.
//
// Solidity: function recordReturn(uint32 pharmacyId, uint32 doses, uint64 period) returns()
func (_VolumePolicy *VolumePolicyTransactor) RecordReturn(opts *bind.TransactOpts, pharmacyId uint32, doses uint32, period uint64) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "recordReturn", pharmacyId, doses, period)
}

// RecordReturn is a paid mutator transaction binding the contract method 0xb80542be.
//
// Solidity: function recordReturn(uint32 pharmacyId, uint32 doses, uint64 period) returns()
func (_VolumePolicy *VolumePolicySession) RecordReturn(pharmacyId uint32, doses uint32, period uint64) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordReturn(&_VolumePolicy.TransactOpts, pharmacyId, doses, period)
}

// RecordReturn is a paid mutator transaction binding the contract method 0xb80542be.
//
// Solidity: function recordReturn(uint32 pharmacyId, uint32 doses, uint64 period) returns()
func (_VolumePolicy *VolumePolicyTransactorSession) RecordReturn(pharmacyId uint32, doses uint32, period uint64) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordReturn(&_VolumePolicy.TransactOpts, pharmacyId, doses, period)
}

// SetFacilityMultiplier is a paid mutator transaction binding the contract method 0x555ab26d.
//
// Solidity: function setFacilityMultiplier(uint8 facility, uint256 bps) returns()
func (_VolumePolicy *VolumePolicyTransactor) SetFacilityMultiplier(opts *bind.TransactOpts, facility uint8, bps *big.Int) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "setFacilityMultiplier", facility, bps)
}

// SetFacilityMultiplier is a paid mutator transaction binding the contract method 0x555ab26d.
//
// Solidity: function setFacilityMultiplier(uint8 facility, uint256 bps) returns()
func (_VolumePolicy *VolumePolicySession) SetFacilityMultiplier(facility uint8, bps *big.Int) (*types.Transaction, error) {
	return _VolumePolicy.Contract.SetFacilityMultiplier(&_VolumePolicy.TransactOpts, facility, bps)
}

// SetFacilityMultiplier is a paid mutator transaction binding the contract method 0x555ab26d.
//
// Solidity: function setFacilityMultiplier(uint8 facility, uint256 bps) returns()
func (_VolumePolicy *VolumePolicyTransactorSession) SetFacilityMultiplier(facility uint8, bps *big.Int) (*types.Transaction, error) {
	return _VolumePolicy.Contract.SetFacilityMultiplier(&_VolumePolicy.TransactOpts, facility, bps)
}

// SetSupplyChain is a paid mutator transaction binding the contract method 0xad6d3137.
//
// Solidity: function setSupplyChain(address supplyChain_) returns()
func (_VolumePolicy *VolumePolicyTransactor) SetSupplyChain(opts *bind.TransactOpts, supplyChain_ common.Address) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "setSupplyChain", supplyChain_)
}

// SetSupplyChain is a paid mutator transaction binding the contract method 0xad6d3137.
//
// Solidity: function setSupplyChain(address supplyChain_) returns()
func (_VolumePolicy *VolumePolicySession) SetSupplyChain(supplyChain_ common.Address) (*types.Transaction, error) {
	return _VolumePolicy.Contract.SetSupplyChain(&_VolumePolicy.TransactOpts, supplyChain_)
}

// SetSupplyChain is a paid mutator transaction binding the contract method 0xad6d3137.
//
// Solidity: function setSupplyChain(address supplyChain_) returns()
func (_VolumePolicy *VolumePolicyTransactorSession) SetSupplyChain(supplyChain_ common.Address) (*types.Transaction, error) {
	return _VolumePolicy.Contract.SetSupplyChain(&_VolumePolicy.TransactOpts, supplyChain_)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VolumePolicy *VolumePolicyTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VolumePolicy *VolumePolicySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VolumePolicy.Contract.TransferOwnership(&_VolumePolicy.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VolumePolicy *VolumePolicyTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VolumePolicy.Contract.TransferOwnership(&_VolumePolicy.TransactOpts, newOwner)
}

// VolumePolicyFacilityMultiplierSetIterator is returned from FilterFacilityMultiplierSet and is used to iterate over the raw logs and unpacked data for FacilityMultiplierSet events raised by the VolumePolicy contract.
type VolumePolicyFacilityMultiplierSetIterator struct {
	Event *VolumePolicyFacilityMultiplierSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VolumePolicyFacilityMultiplierSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VolumePolicyFacilityMultiplierSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VolumePolicyFacilityMultiplierSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VolumePolicyFacilityMultiplierSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VolumePolicyFacilityMultiplierSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VolumePolicyFacilityMultiplierSet represents a FacilityMultiplierSet event raised by the VolumePolicy contract.
type VolumePolicyFacilityMultiplierSet struct {
	Facility uint8
	Bps      *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFacilityMultiplierSet is a free log retrieval operation binding the contract event 0x021651556e971ce64ded6db82575aa56c4dc604da6bfc8dc93776d7aa9cabefa.
//
// Solidity: event FacilityMultiplierSet(uint8 indexed facility, uint256 bps)
func (_VolumePolicy *VolumePolicyFilterer) FilterFacilityMultiplierSet(opts *bind.FilterOpts, facility []uint8) (*VolumePolicyFacilityMultiplierSetIterator, error) {

	var facilityRule []interface{}
	for _, facilityItem := range facility {
		facilityRule = append(facilityRule, facilityItem)
	}

	logs, sub, err := _VolumePolicy.contract.FilterLogs(opts, "FacilityMultiplierSet", facilityRule)
	if err != nil {
		return nil, err
	}
	return &VolumePolicyFacilityMultiplierSetIterator{contract: _VolumePolicy.contract, event: "FacilityMultiplierSet", logs: logs, sub: sub}, nil
}

// WatchFacilityMultiplierSet is a free log subscription operation binding the contract event 0x021651556e971ce64ded6db82575aa56c4dc604da6bfc8dc93776d7aa9cabefa.
//
// Solidity: event FacilityMultiplierSet(uint8 indexed facility, uint256 bps)
func (_VolumePolicy *VolumePolicyFilterer) WatchFacilityMultiplierSet(opts *bind.WatchOpts, sink chan<- *VolumePolicyFacilityMultiplierSet, facility []uint8) (event.Subscription, error) {

	var facilityRule []interface{}
	for _, facilityItem := range facility {
		facilityRule = append(facilityRule, facilityItem)
	}

	logs, sub, err := _VolumePolicy.contract.WatchLogs(opts, "FacilityMultiplierSet", facilityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VolumePolicyFacilityMultiplierSet)
				if err := _VolumePolicy.contract.UnpackLog(event, "FacilityMultiplierSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFacilityMultiplierSet is a log parse operation binding the contract event 0x021651556e971ce64ded6db82575aa56c4dc604da6bfc8dc93776d7aa9cabefa.
//
// Solidity: event FacilityMultiplierSet(uint8 indexed facility, uint256 bps)
func (_VolumePolicy *VolumePolicyFilterer) ParseFacilityMultiplierSet(log types.Log) (*VolumePolicyFacilityMultiplierSet, error) {
	event := new(VolumePolicyFacilityMultiplierSet)
	if err := _VolumePolicy.contract.UnpackLog(event, "FacilityMultiplierSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VolumePolicyLevelChangedIterator is returned from FilterLevelChanged and is used to iterate over the raw logs and unpacked data for LevelChanged events raised by the VolumePolicy contract.
type VolumePolicyLevelChangedIterator struct {
	Event *VolumePolicyLevelChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VolumePolicyLevelChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VolumePolicyLevelChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VolumePolicyLevelChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VolumePolicyLevelChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VolumePolicyLevelChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VolumePolicyLevelChanged represents a LevelChanged event raised by the VolumePolicy contract.
type VolumePolicyLevelChanged struct {
	PharmacyId uint32
	Period     uint64
	Level      uint64
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterLevelChanged is a free log retrieval operation binding the contract event 0xb411bca5ba27920c5d451ccb0f440c986e97b46d9f20cf9ada69af7a84f0799f.
//
// Solidity: event LevelChanged(uint32 indexed pharmacyId, uint64 period, uint64 level)
func (_VolumePolicy *VolumePolicyFilterer) FilterLevelChanged(opts *bind.FilterOpts, pharmacyId []uint32) (*VolumePolicyLevelChangedIterator, error) {

	var pharmacyIdRule []interface{}
	for _, pharmacyIdItem := range pharmacyId {
		pharmacyIdRule = append(pharmacyIdRule, pharmacyIdItem)
	}

	logs, sub, err := _VolumePolicy.contract.FilterLogs(opts, "LevelChanged", pharmacyIdRule)
	if err != nil {
		return nil, err
	}
	return &VolumePolicyLevelChangedIterator{contract: _VolumePolicy.contract, event: "LevelChanged", logs: logs, sub: sub}, nil
}

// WatchLevelChanged is a free log subscription operation binding the contract event 0xb411bca5ba27920c5d451ccb0f440c986e97b46d9f20cf9ada69af7a84f0799f.
//
// Solidity: event LevelChanged(uint32 indexed pharmacyId, uint64 period, uint64 level)
func (_VolumePolicy *VolumePolicyFilterer) WatchLevelChanged(opts *bind.WatchOpts, sink chan<- *VolumePolicyLevelChanged, pharmacyId []uint32) (event.Subscription, error) {

	var pharmacyIdRule []interface{}
	for _, pharmacyIdItem := range pharmacyId {
		pharmacyIdRule = append(pharmacyIdRule, pharmacyIdItem)
	}

	logs, sub, err := _VolumePolicy.contract.WatchLogs(opts, "LevelChanged", pharmacyIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VolumePolicyLevelChanged)
				if err := _VolumePolicy.contract.UnpackLog(event, "LevelChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLevelChanged is a log parse operation binding the contract event 0xb411bca5ba27920c5d451ccb0f440c986e97b46d9f20cf9ada69af7a84f0799f.
//
// Solidity: event LevelChanged(uint32 indexed pharmacyId, uint64 period, uint64 level)
func (_VolumePolicy *VolumePolicyFilterer) ParseLevelChanged(log types.Log) (*VolumePolicyLevelChanged, error) {
	event := new(VolumePolicyLevelChanged)
	if err := _VolumePolicy.contract.UnpackLog(event, "LevelChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VolumePolicyOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the VolumePolicy contract.
type VolumePolicyOwnershipTransferStartedIterator struct {
	Event *VolumePolicyOwnershipTransferStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VolumePolicyOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VolumePolicyOwnershipTransferStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VolumePolicyOwnershipTransferStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VolumePolicyOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VolumePolicyOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VolumePolicyOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the VolumePolicy contract.
type VolumePolicyOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VolumePolicy *VolumePolicyFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VolumePolicyOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VolumePolicy.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VolumePolicyOwnershipTransferStartedIterator{contract: _VolumePolicy.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VolumePolicy *VolumePolicyFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *VolumePolicyOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VolumePolicy.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VolumePolicyOwnershipTransferStarted)
				if err := _VolumePolicy.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VolumePolicy *VolumePolicyFilterer) ParseOwnershipTransferStarted(log types.Log) (*VolumePolicyOwnershipTransferStarted, error) {
	event := new(VolumePolicyOwnershipTransferStarted)
	if err := _VolumePolicy.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VolumePolicyOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the VolumePolicy contract.
type VolumePolicyOwnershipTransferredIterator struct {
	Event *VolumePolicyOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VolumePolicyOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VolumePolicyOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VolumePolicyOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VolumePolicyOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VolumePolicyOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VolumePolicyOwnershipTransferred represents a OwnershipTransferred event raised by the VolumePolicy contract.
type VolumePolicyOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VolumePolicy *VolumePolicyFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VolumePolicyOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VolumePolicy.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VolumePolicyOwnershipTransferredIterator{contract: _VolumePolicy.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VolumePolicy *VolumePolicyFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *VolumePolicyOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VolumePolicy.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VolumePolicyOwnershipTransferred)
				if err := _VolumePolicy.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VolumePolicy *VolumePolicyFilterer) ParseOwnershipTransferred(log types.Log) (*VolumePolicyOwnershipTransferred, error) {
	event := new(VolumePolicyOwnershipTransferred)
	if err := _VolumePolicy.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VolumePolicySupplyChainSetIterator is returned from FilterSupplyChainSet and is used to iterate over the raw logs and unpacked data for SupplyChainSet events raised by the VolumePolicy contract.
type VolumePolicySupplyChainSetIterator struct {
	Event *VolumePolicySupplyChainSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VolumePolicySupplyChainSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VolumePolicySupplyChainSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VolumePolicySupplyChainSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VolumePolicySupplyChainSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VolumePolicySupplyChainSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VolumePolicySupplyChainSet represents a SupplyChainSet event raised by the VolumePolicy contract.
type VolumePolicySupplyChainSet struct {
	SupplyChain common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSupplyChainSet is a free log retrieval operation binding the contract event 0xfcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de704.
//
// Solidity: event SupplyChainSet(address supplyChain)
func (_VolumePolicy *VolumePolicyFilterer) FilterSupplyChainSet(opts *bind.FilterOpts) (*VolumePolicySupplyChainSetIterator, error) {

	logs, sub, err := _VolumePolicy.contract.FilterLogs(opts, "SupplyChainSet")
	if err != nil {
		return nil, err
	}
	return &VolumePolicySupplyChainSetIterator{contract: _VolumePolicy.contract, event: "SupplyChainSet", logs: logs, sub: sub}, nil
}

// WatchSupplyChainSet is a free log subscription operation binding the contract event 0xfcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de704.
//
// Solidity: event SupplyChainSet(address supplyChain)
func (_VolumePolicy *VolumePolicyFilterer) WatchSupplyChainSet(opts *bind.WatchOpts, sink chan<- *VolumePolicySupplyChainSet) (event.Subscription, error) {

	logs, sub, err := _VolumePolicy.contract.WatchLogs(opts, "SupplyChainSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VolumePolicySupplyChainSet)
				if err := _VolumePolicy.contract.UnpackLog(event, "SupplyChainSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSupplyChainSet is a log parse operation binding the contract event 0xfcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de704.
//
// Solidity: event SupplyChainSet(address supplyChain)
func (_VolumePolicy *VolumePolicyFilterer) ParseSupplyChainSet(log types.Log) (*VolumePolicySupplyChainSet, error) {
	event := new(VolumePolicySupplyChainSet)
	if err := _VolumePolicy.contract.UnpackLog(event, "SupplyChainSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
