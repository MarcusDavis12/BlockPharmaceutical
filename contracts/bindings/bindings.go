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
	Kind         uint8
	Status       uint8
	LabAttempts  uint8
	Reporter     uint32
	Accused      uint32
	Lab          uint32
	AtFault      uint32
	Deadline     uint64
	UnitId       [32]byte
	EvidenceHash [32]byte
	RulingHash   [32]byte
	Stake        *big.Int
	Penalty      *big.Int
}

// ReportsParams is an auto generated low-level Go binding around an user-defined struct.
type ReportsParams struct {
	Stake                 *big.Int
	MinPenalty            *big.Int
	UnitPenaltyMultiplier *big.Int
	VolumePenaltyBps      *big.Int
	RewardBps             *big.Int
	ResponseWindow        uint64
	RulingWindow          uint64
}

// SupplyChainHandler is an auto generated low-level Go binding around an user-defined struct.
type SupplyChainHandler struct {
	OrgId  uint32
	Locked *big.Int
}

// SupplyChainUnit is an auto generated low-level Go binding around an user-defined struct.
type SupplyChainUnit struct {
	Status       uint8
	Disputed     bool
	Custodian    uint32
	Recipient    uint32
	Doses        uint32
	Dispensed    uint32
	ProductId    [32]byte
	MaxSurcharge *big.Int
}

// BondVaultMetaData contains all meta data concerning the BondVault contract.
var BondVaultMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"token_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"delay\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"holds\",\"type\":\"uint32\"}],\"name\":\"ClaimsOpen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"available\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"InsufficientBond\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ModulesAlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotBondedRole\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotModule\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"withdrawableAt\",\"type\":\"uint64\"}],\"name\":\"WithdrawalNotReady\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"manufacturer\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"distributor\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"pharmacy\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"perMonthlyDose\",\"type\":\"uint256\"}],\"name\":\"BondRatesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Deposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Locked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"supplyChain\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"reports\",\"type\":\"address\"}],\"name\":\"ModulesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"rewardedOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reward\",\"type\":\"uint256\"}],\"name\":\"Slashed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"}],\"name\":\"TreatmentFundSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TreatmentPaid\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Unlocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"WithdrawalCancelled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"withdrawableAt\",\"type\":\"uint64\"}],\"name\":\"WithdrawalRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Withdrawn\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"account\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"total\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"locked\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"withdrawing\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"withdrawableAt\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"holds\",\"type\":\"uint32\"}],\"internalType\":\"structBondVault.Account\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"addHold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bondPerMonthlyDose\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"cancelWithdrawal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"freeBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"isBonded\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"lock\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"minimumBond\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"payTreatmentFund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"removeHold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reports\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"requestWithdrawal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"\",\"type\":\"uint8\"}],\"name\":\"roleFloor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"manufacturer\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"distributor\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"pharmacy\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"perMonthlyDose\",\"type\":\"uint256\"}],\"name\":\"setBondRates\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"supplyChain_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"reports_\",\"type\":\"address\"}],\"name\":\"setModules\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fund\",\"type\":\"address\"}],\"name\":\"setTreatmentFund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"rewardedOrg\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"}],\"name\":\"slash\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"taken\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"treatmentBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"treatmentFund\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unlock\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawalDelay\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60e060405234801561000f575f5ffd5b50604051611f5e380380611f5e83398101604081905261002e916101b8565b846001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b61006581610139565b5060017f9b779b17422d0df92223018b32b4d1fa46e071723d6817e2486d003becc55f00556001600160a01b03831615806100a757506001600160a01b038216155b156100c55760405163d92e233d60e01b815260040160405180910390fd5b6001600160a01b0384811660a052838116608052600480546001600160a01b03191691841691821790556001600160401b03821660c0526040519081527f500107da8ca2fb64d3a7aa2fbb02825d20c91223cac87031ce676f55b35ffe1d9060200160405180910390a15050505050610234565b600180546001600160a01b031916905561015281610155565b50565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b0381168114610152575f5ffd5b5f5f5f5f5f60a086880312156101cc575f5ffd5b85516101d7816101a4565b60208701519095506101e8816101a4565b60408701519094506101f9816101a4565b606087015190935061020a816101a4565b60808701519092506001600160401b0381168114610226575f5ffd5b809150509295509295909350565b60805160a05160c051611cac6102b25f395f81816103a20152610a5101525f81816102560152818161096f01528181610b1001528181610fb2015281816110aa015281816115dd01526116a501525f81816104ad015281816108c401528181610d1001528181611161015281816111e1015261122a0152611cac5ff3fe608060405234801561000f575f5ffd5b50600436106101dc575f3560e01c8063a1ea34ef11610109578063d6b6224f1161009e578063ea55de8b1161006e578063ea55de8b14610482578063f2fde38b14610495578063fc0c546a146104a8578063fd8d0ede146104cf575f5ffd5b8063d6b6224f14610428578063d74a5d001461044b578063dab8baf11461045e578063e30c397814610471575f5ffd5b8063aaf10398116100d9578063aaf10398146103f0578063b179411514610403578063be6479191461040c578063d16a83451461041f575f5ffd5b8063a1ea34ef14610377578063a2012a581461038a578063a7ab69611461039d578063aa5b548b146103dd575f5ffd5b80637e32b3931161017f57806388d84b661161014f57806388d84b66146102dd5780638da5cb5b146102f0578063995cb061146103005780639f3280f514610313575f5ffd5b80637e32b39314610290578063817937d8146102985780638316e5ae146102ab57806384216814146102be575f5ffd5b80634a7ace95116101ba5780634a7ace951461022e578063715018a61461024157806379ba5097146102495780637b10399914610251575f5ffd5b8063049fcf7b146101e0578063078536c61461020657806326e6139414610219575b5f5ffd5b6101f36101ee3660046119cd565b6104e2565b6040519081526020015b60405180910390f35b6101f36102143660046119e6565b610532565b61022c610227366004611a27565b610693565b005b61022c61023c366004611a56565b610762565b61022c610819565b61022c61083a565b6102787f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020016101fd565b61022c610883565b61022c6102a6366004611a56565b610948565b61022c6102b9366004611a92565b610ae1565b6101f36102cc366004611ad3565b60026020525f908152604090205481565b600654610278906001600160a01b031681565b5f546001600160a01b0316610278565b600454610278906001600160a01b031681565b6103266103213660046119cd565b610d9b565b6040516101fd91905f60a08201905082518252602083015160208301526040830151604083015267ffffffffffffffff606084015116606083015263ffffffff608084015116608083015292915050565b61022c6103853660046119cd565b610e3e565b61022c610398366004611a56565b610ed3565b6103c47f000000000000000000000000000000000000000000000000000000000000000081565b60405167ffffffffffffffff90911681526020016101fd565b61022c6103eb3660046119cd565b610f8b565b61022c6103fe366004611a56565b611086565b6101f360035481565b61022c61041a366004611aee565b61133d565b6101f360055481565b61043b6104363660046119cd565b6113c0565b60405190151581526020016101fd565b61022c610459366004611b09565b6113f7565b61022c61046c3660046119cd565b6114d2565b6001546001600160a01b0316610278565b600754610278906001600160a01b031681565b61022c6104a3366004611aee565b611546565b6102787f000000000000000000000000000000000000000000000000000000000000000081565b6101f36104dd3660046119cd565b6115b6565b63ffffffff81165f90815260086020526040812060028101546001820154839161050b91611b39565b905080825f01541161051d575f61052a565b815461052a908290611b4c565b949350505050565b6006545f906001600160a01b0316331480159061055a57506007546001600160a01b03163314155b1561057857604051634dd0641d60e11b815260040160405180910390fd5b63ffffffff85165f908152600860205260409020805461059990869061173b565b915081815f015f8282546105ad9190611b4c565b90915550508054600282015411156105c757805460028201555b5f63ffffffff8516156105f0576127106105e18585611b5f565b6105eb9190611b76565b6105f2565b5f5b905080156106245763ffffffff85165f908152600860205260408120805483929061061e908490611b39565b90915550505b61062e8184611b4c565b60055f82825461063e9190611b39565b9091555050604080518481526020810183905263ffffffff80881692908a16917f669f8a4bc5868c0d604c5466d389e9ea35a9f2c6f6ba0bc6ededa5e89aaf98e6910160405180910390a35050949350505050565b61069b61174f565b600260209081527fe90b7bceb6e7df5418fb78d8ee546e97c83a08bbccc01a0644d599ccd2a7c2e08590557f679795a0195a1b76cdebb7c51d74e058aee92919b8c3389af86ef24535e8a28c84905560035f8190527f88601476d11616a71c5be67555bd1dff4b1cbf21533d2669b768b61518cfe1c38490558290556040805186815291820185905281810184905260608201839052517fd14136ffb8f3a9bd67665b0f961bff779beba15953c72c92f4a4da016c8941bd9181900360800190a150505050565b6006546001600160a01b0316331480159061078857506007546001600160a01b03163314155b156107a657604051634dd0641d60e11b815260040160405180910390fd5b80156108155763ffffffff82165f90815260086020526040812060010180548392906107d3908490611b4c565b909155505060405181815263ffffffff8316907f412956963b9530b1bac5b19286f725506ac3434aa6fb010b1715dfa237fd19aa906020015b60405180910390a25b5050565b61082161174f565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b031681146108775760405163118cdaa760e01b81526001600160a01b03821660048201526024015b60405180910390fd5b6108808161177b565b50565b61088b611794565b6005545f8190036108af57604051631f2a200560e01b815260040160405180910390fd5b5f6005556004546108ed906001600160a01b037f000000000000000000000000000000000000000000000000000000000000000081169116836117af565b6004546040518281526001600160a01b03909116907f9cac0bdfd145d834b50ae313c9570252e7e068e88990ef9fa3b909d6ad8494369060200160405180910390a25061094660015f516020611c805f395f51905f5255565b565b604051630dc26ad160e01b815263ffffffff83166004820152829033906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa1580156109b4573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906109d89190611ba9565b6001600160a01b0316146109ff576040516302655e8760e21b815260040160405180910390fd5b815f03610a1f57604051631f2a200560e01b815260040160405180910390fd5b63ffffffff83165f9081526008602052604081206002810191909155610a4584846117e9565b60028101839055610a767f000000000000000000000000000000000000000000000000000000000000000042611bc4565b60038201805467ffffffffffffffff191667ffffffffffffffff92909216918217905560408051858152602081019290925263ffffffff8616917f35af8d269090ff26ad9ecdc5821b18c838db5f7f1118c8635caa4f2783f18fad910160405180910390a250505050565b610ae9611794565b604051630dc26ad160e01b815263ffffffff83166004820152829033906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015610b55573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610b799190611ba9565b6001600160a01b031614610ba0576040516302655e8760e21b815260040160405180910390fd5b6001600160a01b038216610bc75760405163d92e233d60e01b815260040160405180910390fd5b63ffffffff8084165f90815260086020526040902060038101549091600160401b9091041615610c1e57600381015460405163536777e360e01b8152600160401b90910463ffffffff16600482015260240161086e565b60028101545f819003610c4457604051631f2a200560e01b815260040160405180910390fd5b600382015467ffffffffffffffff16421015610c855760038201546040516316870e8960e31b815267ffffffffffffffff909116600482015260240161086e565b5f8260010154835f015411610c9a575f610cab565b60018301548354610cab9190611b4c565b905080821115610ce457604051633a2a31cf60e01b815263ffffffff87166004820152602481018290526044810183905260640161086e565b5f60028401819055835483918591610cfd908490611b4c565b90915550610d3790506001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001686846117af565b846001600160a01b03168663ffffffff167f646b493a0f5ee1f45d5144be6a81c91ac2a1f98ecbff3e5489c8d9a4fe96e8d884604051610d7991815260200190565b60405180910390a35050505061081560015f516020611c805f395f51905f5255565b610dd86040518060a001604052805f81526020015f81526020015f81526020015f67ffffffffffffffff1681526020015f63ffffffff1681525090565b5063ffffffff9081165f90815260086020908152604091829020825160a0810184528154815260018201549281019290925260028101549282019290925260039091015467ffffffffffffffff81166060830152600160401b9004909116608082015290565b6006546001600160a01b03163314801590610e6457506007546001600160a01b03163314155b15610e8257604051634dd0641d60e11b815260040160405180910390fd5b63ffffffff8082165f90815260086020819052604090912060030180549092610eb291600160401b900416611be4565b91906101000a81548163ffffffff021916908363ffffffff16021790555050565b6006546001600160a01b03163314801590610ef957506007546001600160a01b03163314155b15610f1757604051634dd0641d60e11b815260040160405180910390fd5b801561081557610f2782826117e9565b63ffffffff82165f9081526008602052604081206001018054839290610f4e908490611b39565b909155505060405181815263ffffffff8316907fff59af4ceeef644b6ec8a887d66bcb7b014ad75e47784e8c4d226b008f91cc259060200161080c565b604051630dc26ad160e01b815263ffffffff82166004820152819033906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015610ff7573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061101b9190611ba9565b6001600160a01b031614611042576040516302655e8760e21b815260040160405180910390fd5b63ffffffff82165f81815260086020526040808220600201829055517f2377c5309ef8d90f07870c2e054cedb29d40713b548d97ccee32eb986d9fcc239190a25050565b61108e611794565b5f60405163c160b51560e01b815263ffffffff841660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa1580156110f7573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061111b9190611c02565b600581111561112c5761112c611b95565b0361114a57604051630d17f24560e41b815260040160405180910390fd5b6040516370a0823160e01b81523060048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906370a0823190602401602060405180830381865afa1580156111ae573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906111d29190611c1d565b90506112096001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001633308561182c565b6040516370a0823160e01b81523060048201525f9082906001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016906370a0823190602401602060405180830381865afa15801561126f573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906112939190611c1d565b61129d9190611b4c565b9050805f036112bf57604051631f2a200560e01b815260040160405180910390fd5b63ffffffff84165f90815260086020526040812080548392906112e3908490611b39565b9091555050604051818152339063ffffffff8616907f859c040312f1aeba09bffbd6bdfe88d54785ff87ef02aef28548b5e68c32f9599060200160405180910390a3505061081560015f516020611c805f395f51905f5255565b61134561174f565b6001600160a01b03811661136c5760405163d92e233d60e01b815260040160405180910390fd5b600480546001600160a01b0319166001600160a01b0383169081179091556040519081527f500107da8ca2fb64d3a7aa2fbb02825d20c91223cac87031ce676f55b35ffe1d9060200160405180910390a150565b63ffffffff81165f9081526008602052604081206113dd836115b6565b600282015482546113ee9190611b4c565b10159392505050565b6113ff61174f565b6006546001600160a01b03161561142957604051633f8bff8760e01b815260040160405180910390fd5b6001600160a01b038216158061144657506001600160a01b038116155b156114645760405163d92e233d60e01b815260040160405180910390fd5b600680546001600160a01b038481166001600160a01b03199283168117909355600780549185169190921681179091556040805192835260208301919091527fe7836f4c1585572e73ac1ebd237c17348e5b453da767958b34b22bd170f6e52f910160405180910390a15050565b6006546001600160a01b031633148015906114f857506007546001600160a01b03163314155b1561151657604051634dd0641d60e11b815260040160405180910390fd5b63ffffffff8082165f90815260086020819052604090912060030180549092610eb291600160401b900416611c34565b61154e61174f565b600180546001600160a01b0383166001600160a01b0319909116811790915561157e5f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b60405163c160b51560e01b815263ffffffff821660048201525f9081906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063c160b51590602401602060405180830381865afa158015611622573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906116469190611c02565b905061173460025f83600581111561166057611660611b95565b600581111561167157611671611b95565b8152602081019190915260409081015f205490516304a2e02760e11b815263ffffffff861660048201526001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630945c04e90602401602060405180830381865afa1580156116ea573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061170e9190611c58565b67ffffffffffffffff166003546117259190611b5f565b5f828218828411028218611746565b9392505050565b5f8282188284100282185b90505b92915050565b5f546001600160a01b031633146109465760405163118cdaa760e01b815233600482015260240161086e565b600180546001600160a01b031916905561088081611868565b61179c6118b7565b60025f516020611c805f395f51905f5255565b6117bc83838360016118e6565b6117e457604051635274afe760e01b81526001600160a01b038416600482015260240161086e565b505050565b5f6117f3836104e2565b9050818110156117e457604051633a2a31cf60e01b815263ffffffff84166004820152602481018290526044810183905260640161086e565b61183a848484846001611948565b61186257604051635274afe760e01b81526001600160a01b038516600482015260240161086e565b50505050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f516020611c805f395f51905f525460020361094657604051633ee5aeb560e01b815260040160405180910390fd5b60405163a9059cbb60e01b5f8181526001600160a01b038616600452602485905291602083604481808b5af1925060015f5114831661193c578383151615611930573d5f823e3d81fd5b5f873b113d1516831692505b60405250949350505050565b6040516323b872dd60e01b5f8181526001600160a01b038781166004528616602452604485905291602083606481808c5af1925060015f511483166119a4578383151615611998573d5f823e3d81fd5b5f883b113d1516831692505b604052505f60605295945050505050565b803563ffffffff811681146119c8575f5ffd5b919050565b5f602082840312156119dd575f5ffd5b611746826119b5565b5f5f5f5f608085870312156119f9575f5ffd5b611a02856119b5565b935060208501359250611a17604086016119b5565b9396929550929360600135925050565b5f5f5f5f60808587031215611a3a575f5ffd5b5050823594602084013594506040840135936060013592509050565b5f5f60408385031215611a67575f5ffd5b611a70836119b5565b946020939093013593505050565b6001600160a01b0381168114610880575f5ffd5b5f5f60408385031215611aa3575f5ffd5b611aac836119b5565b91506020830135611abc81611a7e565b809150509250929050565b60068110610880575f5ffd5b5f60208284031215611ae3575f5ffd5b813561173481611ac7565b5f60208284031215611afe575f5ffd5b813561173481611a7e565b5f5f60408385031215611b1a575f5ffd5b8235611aac81611a7e565b634e487b7160e01b5f52601160045260245ffd5b8082018082111561174957611749611b25565b8181038181111561174957611749611b25565b808202811582820484141761174957611749611b25565b5f82611b9057634e487b7160e01b5f52601260045260245ffd5b500490565b634e487b7160e01b5f52602160045260245ffd5b5f60208284031215611bb9575f5ffd5b815161173481611a7e565b67ffffffffffffffff818116838216019081111561174957611749611b25565b5f63ffffffff821680611bf957611bf9611b25565b5f190192915050565b5f60208284031215611c12575f5ffd5b815161173481611ac7565b5f60208284031215611c2d575f5ffd5b5051919050565b5f63ffffffff821663ffffffff8103611c4f57611c4f611b25565b60010192915050565b5f60208284031215611c68575f5ffd5b815167ffffffffffffffff81168114611734575f5ffdfe9b779b17422d0df92223018b32b4d1fa46e071723d6817e2486d003becc55f00a164736f6c6343000827000a",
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

// SetBondRates is a paid mutator transaction binding the contract method 0x26e61394.
//
// Solidity: function setBondRates(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 perMonthlyDose) returns()
func (_BondVault *BondVaultTransactor) SetBondRates(opts *bind.TransactOpts, manufacturer *big.Int, distributor *big.Int, pharmacy *big.Int, perMonthlyDose *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "setBondRates", manufacturer, distributor, pharmacy, perMonthlyDose)
}

// SetBondRates is a paid mutator transaction binding the contract method 0x26e61394.
//
// Solidity: function setBondRates(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 perMonthlyDose) returns()
func (_BondVault *BondVaultSession) SetBondRates(manufacturer *big.Int, distributor *big.Int, pharmacy *big.Int, perMonthlyDose *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.SetBondRates(&_BondVault.TransactOpts, manufacturer, distributor, pharmacy, perMonthlyDose)
}

// SetBondRates is a paid mutator transaction binding the contract method 0x26e61394.
//
// Solidity: function setBondRates(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 perMonthlyDose) returns()
func (_BondVault *BondVaultTransactorSession) SetBondRates(manufacturer *big.Int, distributor *big.Int, pharmacy *big.Int, perMonthlyDose *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.SetBondRates(&_BondVault.TransactOpts, manufacturer, distributor, pharmacy, perMonthlyDose)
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

// Slash is a paid mutator transaction binding the contract method 0x078536c6.
//
// Solidity: function slash(uint32 orgId, uint256 amount, uint32 rewardedOrg, uint256 rewardBps) returns(uint256 taken)
func (_BondVault *BondVaultTransactor) Slash(opts *bind.TransactOpts, orgId uint32, amount *big.Int, rewardedOrg uint32, rewardBps *big.Int) (*types.Transaction, error) {
	return _BondVault.contract.Transact(opts, "slash", orgId, amount, rewardedOrg, rewardBps)
}

// Slash is a paid mutator transaction binding the contract method 0x078536c6.
//
// Solidity: function slash(uint32 orgId, uint256 amount, uint32 rewardedOrg, uint256 rewardBps) returns(uint256 taken)
func (_BondVault *BondVaultSession) Slash(orgId uint32, amount *big.Int, rewardedOrg uint32, rewardBps *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Slash(&_BondVault.TransactOpts, orgId, amount, rewardedOrg, rewardBps)
}

// Slash is a paid mutator transaction binding the contract method 0x078536c6.
//
// Solidity: function slash(uint32 orgId, uint256 amount, uint32 rewardedOrg, uint256 rewardBps) returns(uint256 taken)
func (_BondVault *BondVaultTransactorSession) Slash(orgId uint32, amount *big.Int, rewardedOrg uint32, rewardBps *big.Int) (*types.Transaction, error) {
	return _BondVault.Contract.Slash(&_BondVault.TransactOpts, orgId, amount, rewardedOrg, rewardBps)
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
	PerMonthlyDose *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBondRatesSet is a free log retrieval operation binding the contract event 0xd14136ffb8f3a9bd67665b0f961bff779beba15953c72c92f4a4da016c8941bd.
//
// Solidity: event BondRatesSet(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 perMonthlyDose)
func (_BondVault *BondVaultFilterer) FilterBondRatesSet(opts *bind.FilterOpts) (*BondVaultBondRatesSetIterator, error) {

	logs, sub, err := _BondVault.contract.FilterLogs(opts, "BondRatesSet")
	if err != nil {
		return nil, err
	}
	return &BondVaultBondRatesSetIterator{contract: _BondVault.contract, event: "BondRatesSet", logs: logs, sub: sub}, nil
}

// WatchBondRatesSet is a free log subscription operation binding the contract event 0xd14136ffb8f3a9bd67665b0f961bff779beba15953c72c92f4a4da016c8941bd.
//
// Solidity: event BondRatesSet(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 perMonthlyDose)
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

// ParseBondRatesSet is a log parse operation binding the contract event 0xd14136ffb8f3a9bd67665b0f961bff779beba15953c72c92f4a4da016c8941bd.
//
// Solidity: event BondRatesSet(uint256 manufacturer, uint256 distributor, uint256 pharmacy, uint256 perMonthlyDose)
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

// MemberRegistryMetaData contains all meta data concerning the MemberRegistry contract.
var MemberRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"terms\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"AlreadyJoined\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOrg\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"NotAWorker\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotInvited\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"expected\",\"type\":\"bytes32\"}],\"name\":\"TermsMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TooManyLabs\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"UnknownOrg\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"WorkerElsewhere\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"OrgAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"OrgAdminProposed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"role\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"OrgAdmitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"OrgCredentialSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"termsHash\",\"type\":\"bytes32\"}],\"name\":\"OrgJoined\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"}],\"name\":\"OrgSuspended\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"}],\"name\":\"OrgVolumeSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"termsHash\",\"type\":\"bytes32\"}],\"name\":\"TermsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerInviteCancelled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerInvited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerJoined\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"WorkerRemoved\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_LABS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"acceptAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"acceptInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"adminOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"role\",\"type\":\"uint8\"},{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"admitOrg\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"cancelInvite\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"facilityOf\",\"outputs\":[{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"getOrg\",\"outputs\":[{\"components\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"role\",\"type\":\"uint8\"},{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pendingAdmin\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"acceptedTerms\",\"type\":\"bytes32\"}],\"internalType\":\"structMemberRegistry.Org\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"getWorker\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"internalType\":\"structMemberRegistry.Worker\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"inviteWorker\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"invited\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"isActive\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"terms\",\"type\":\"bytes32\"}],\"name\":\"joinNetwork\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"labs\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"monthlyDosesOf\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"orgCount\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"orgOfWorker\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"seed\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"except\",\"type\":\"uint32\"}],\"name\":\"pickLab\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"proposeAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"removeWorker\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"}],\"name\":\"resetAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"roleOf\",\"outputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"credentialCommitment\",\"type\":\"bytes32\"}],\"name\":\"setCredential\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"monthlyDoses\",\"type\":\"uint64\"}],\"name\":\"setMonthlyDoses\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"suspended\",\"type\":\"bool\"}],\"name\":\"setSuspended\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"terms\",\"type\":\"bytes32\"}],\"name\":\"setTerms\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"termsHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561000f575f5ffd5b50604051611b8b380380611b8b83398101604081905261002e91610131565b816001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b610065816100c6565b505f8190036100875760405163140b901b60e01b815260040160405180910390fd5b60028190556040518181527feeb9923900baee623fabb2ce3d390bcd26e33f69b0d82f5ee3a733c0d0ce62159060200160405180910390a15050610168565b600180546001600160a01b03191690556100df816100e2565b50565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f5f60408385031215610142575f5ffd5b82516001600160a01b0381168114610158575f5ffd5b6020939093015192949293505050565b611a16806101755f395ff3fe608060405234801561000f575f5ffd5b50600436106101e7575f3560e01c80638da5cb5b11610109578063c160b5151161009e578063df601ab81161006e578063df601ab814610565578063e30c397814610578578063f2fde38b14610589578063fe0ff2a91461059c575f5ffd5b8063c160b515146104fa578063c4e2509b1461052f578063c4f987a514610542578063d810669014610555575f5ffd5b8063a519b55f116100d9578063a519b55f14610446578063af2ab14f14610459578063b311d9fd1461046c578063c011b1c314610475575f5ffd5b80638da5cb5b146103e35780638f5aa660146103f357806399533bd6146104065780639e27129e14610419575f5ffd5b80635e19b3051161017f57806379ba50971161014f57806379ba509714610378578063819e001a146103805780638964ac3f146103ba5780638cbca6fb146103d0575f5ffd5b80635e19b305146103275780635f600d611461034a5780635fd31c9a1461035d578063715018a614610370575f5ffd5b80631c698b04116101ba5780631c698b04146102cc57806333b2cee0146102df57806340f14135146102f45780635da54d7414610307575f5ffd5b806305b08a98146101eb5780630945c04e146102185780630dc26ad11461026a578063109a5ec5146102b7575b5f5ffd5b6101fe6101f9366004611631565b6105af565b60405163ffffffff90911681526020015b60405180910390f35b61025161022636600461165d565b63ffffffff165f90815260056020526040902060010154600160a01b900467ffffffffffffffff1690565b60405167ffffffffffffffff909116815260200161020f565b61029f61027836600461165d565b63ffffffff165f90815260056020526040902054630100000090046001600160a01b031690565b6040516001600160a01b03909116815260200161020f565b6102ca6102c536600461168d565b61060d565b005b6102ca6102da3660046116be565b6106d9565b6102e7610786565b60405161020f91906116e6565b6102ca61030236600461165d565b610807565b61031a61031536600461165d565b6108b4565b60405161020f9190611766565b61033a61033536600461165d565b6109e4565b604051901515815260200161020f565b6102ca6103583660046117f2565b610a1a565b6101fe61036b36600461181a565b610b13565b6102ca610dca565b6102ca610deb565b6103ad61038e36600461165d565b63ffffffff165f90815260056020526040902054610100900460ff1690565b60405161020f919061187c565b6103c2604081565b60405190815260200161020f565b6102ca6103de36600461165d565b610e2f565b5f546001600160a01b031661029f565b6102ca61040136600461188a565b610f38565b6102ca6104143660046117f2565b610f9c565b61033a6104273660046116be565b600760209081525f928352604080842090915290825290205460ff1681565b6101fe6104543660046118a1565b61100b565b6102ca6104673660046118c2565b61115d565b6103c260025481565b6104d7610483366004611631565b604080518082019091525f8082526020820152506001600160a01b03165f9081526006602090815260409182902082518084019093525463ffffffff81168352640100000000900460ff1615159082015290565b60408051825163ffffffff1681526020928301511515928101929092520161020f565b61052261050836600461165d565b63ffffffff165f9081526005602052604090205460ff1690565b60405161020f91906118fb565b6102ca61053d3660046116be565b6111c1565b6102ca610550366004611631565b61126f565b6003546101fe9063ffffffff1681565b6102ca6105733660046116be565b611373565b6001546001600160a01b031661029f565b6102ca610597366004611631565b61141d565b6102ca6105aa3660046116be565b61148d565b6001600160a01b0381165f9081526006602052604081208054640100000000900460ff1661060057604051639059e05560e01b81526001600160a01b03841660048201526024015b60405180910390fd5b5463ffffffff1692915050565b610615611534565b5f61061f83611562565b6001810154909150600160a01b900467ffffffffffffffff16158061064c575067ffffffffffffffff8216155b1561066a5760405163140b901b60e01b815260040160405180910390fd5b60018101805467ffffffffffffffff60a01b1916600160a01b67ffffffffffffffff85169081029190911790915560405190815263ffffffff8416907f5e058a460ee747b623e010cafd3cd11d43c021000a7db512ba1854f675f409ce906020015b60405180910390a2505050565b6106e1611534565b6001600160a01b0381166107085760405163140b901b60e01b815260040160405180910390fd5b5f61071283611562565b80546301000000600160b81b03191663010000006001600160a01b0385169081029190911782556001820180546001600160a01b031916905560405190815290915063ffffffff8416907f15b2ae2f8d0f03424641507facec8ee23c7c44cd5325d321072f9a109541fe96906020016106cc565b606060048054806020026020016040519081016040528092919081815260200182805480156107fd57602002820191905f5260205f20905f905b82829054906101000a900463ffffffff1663ffffffff16815260200190600401906020826003010492830192600103820291508084116107c05790505b5050505050905090565b5f61081182611562565b60018101549091506001600160a01b0316331461084557813360405163621ad61d60e01b81526004016105f7929190611909565b80546301000000600160b81b03191633630100000081029190911782556001820180546001600160a01b031916905560405190815263ffffffff8316907f15b2ae2f8d0f03424641507facec8ee23c7c44cd5325d321072f9a109541fe96906020015b60405180910390a25050565b6108fa604080516101008101909152805f81526020015f81525f6020820181905260408201819052606082018190526080820181905260a0820181905260c09091015290565b63ffffffff82165f908152600560208190526040918290208251610100810190935280549091839160ff16908111156109355761093561172e565b60058111156109465761094661172e565b81528154602090910190610100900460ff1660048111156109695761096961172e565b600481111561097a5761097a61172e565b8152815462010000810460ff1615156020830152630100000090046001600160a01b03908116604083015260018301549081166060830152600160a01b900467ffffffffffffffff166080820152600282015460a082015260039091015460c09091015292915050565b63ffffffff81165f908152600560205260408120600381015415801590610a135750805462010000900460ff16155b9392505050565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b03163314610a6457803360405163621ad61d60e01b81526004016105f7929190611909565b6002548214610a8c57600254604051630ca6808b60e31b81526004016105f791815260200190565b63ffffffff83165f908152600560205260409020600381015415610acb5760405163418820b160e01b815263ffffffff851660048201526024016105f7565b6003810183905560405183815263ffffffff8516907f14200fa47df6b827e8323f10a8778f0b8142fd1549927afffa2f1d68db4ebdb49060200160405180910390a250505050565b5f610b1c611534565b5f6001876005811115610b3157610b3161172e565b1480610b4e57506002876005811115610b4c57610b4c61172e565b145b80610b6a57506003876005811115610b6857610b6861172e565b145b90505f876005811115610b7f57610b7f61172e565b1480610b9257506001600160a01b038516155b80610b9b575082155b80610bce57505f866004811115610bb457610bb461172e565b14156003886005811115610bca57610bca61172e565b1414155b80610be7575080151567ffffffffffffffff8516151514155b15610c055760405163140b901b60e01b815260040160405180910390fd5b600380545f90610c1a9063ffffffff1661193c565b825463ffffffff8083166101009490940a848102910219909116179092555f9081526005602081905260409091208054929450918991839160ff1916906001908490811115610c6b57610c6b61172e565b021790555080548790829061ff001916610100836004811115610c9057610c9061172e565b021790555080546301000000600160b81b03191663010000006001600160a01b0388160217815560018101805467ffffffffffffffff60a01b1916600160a01b67ffffffffffffffff881602179055600281018490556005886005811115610cfa57610cfa61172e565b03610d7957600454603f1901610d23576040516307d673a760e41b815260040160405180910390fd5b600480546001810182555f8290527f8a35acfbc15ff81a39ae7d344fd709f28e8600b4aa8c65c6b64bfe7fe36bd19b6008820401805460079092169092026101000a63ffffffff81810219909216918616021790555b8263ffffffff167f74c4ccee3b750d9d2083d9d0d4a9a3a0d4a0b3fe91d6dda841fc5770940f76418989898989604051610db7959493929190611960565b60405180910390a2505095945050505050565b610dd2611534565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b03168114610e235760405163118cdaa760e01b81526001600160a01b03821660048201526024016105f7565b610e2c816115b8565b50565b63ffffffff81165f90815260076020908152604080832033845290915290205460ff16610e73578033604051630ab270e760e11b81526004016105f7929190611909565b335f908152600660205260409020805463ffffffff1615801590610ea15750805463ffffffff838116911614155b15610ed057805460405163c9a4ec4d60e01b815233600482015263ffffffff90911660248201526044016105f7565b63ffffffff82165f818152600760209081526040808320338085529252808320805460ff19169055845464ffffffffff19168417640100000000178555519092917f7f28e03a8935c9481e3dbb7dc7ce99db15c2dc3c722175283ce509de9c68c61091a35050565b610f40611534565b5f819003610f615760405163140b901b60e01b815260040160405180910390fd5b60028190556040518181527feeb9923900baee623fabb2ce3d390bcd26e33f69b0d82f5ee3a733c0d0ce62159060200160405180910390a150565b610fa4611534565b5f819003610fc55760405163140b901b60e01b815260040160405180910390fd5b80610fcf83611562565b6002015560405181815263ffffffff8316907f5ed08cc21e1ab9461f19b14288903bbdce74f9074e132d754dc57632fa1e529e906020016108a8565b6004545f90818167ffffffffffffffff81111561102a5761102a6119aa565b604051908082528060200260200182016040528015611053578160200160208202803683370190505b5090505f80805b8481101561110e575f60048281548110611076576110766119be565b905f5260205f2090600891828204019190066004029054906101000a900463ffffffff1690506110a5816109e4565b6110af5750611106565b8763ffffffff168163ffffffff16036110cb5760019250611104565b8085856110d7816119d2565b9650815181106110e9576110e96119be565b602002602001019063ffffffff16908163ffffffff16815250505b505b60010161105a565b508115611143578261112083896119ea565b81518110611130576111306119be565b6020026020010151945050505050611157565b8061114e575f611150565b855b9450505050505b92915050565b611165611534565b8061116f83611562565b8054911515620100000262ff000019909216919091179055604051811515815263ffffffff8316907f89c3d037657b5762013749e82b57a496758e6d42f4131d3a39bfe7da8ec6935a906020016108a8565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b0316331461120b57803360405163621ad61d60e01b81526004016105f7929190611909565b63ffffffff83165f8181526005602090815260409182902060010180546001600160a01b0319166001600160a01b03871690811790915591519182527f9bd38ce563877d74223d0522bbe9e6be39b9899f3996d16e1258b28a68b1fe6991016106cc565b6001600160a01b0381165f9081526006602052604081205463ffffffff16908190036112b957604051639059e05560e01b81526001600160a01b03831660048201526024016105f7565b63ffffffff81165f90815260056020526040902054630100000090046001600160a01b0316331461130157803360405163621ad61d60e01b81526004016105f7929190611909565b6001600160a01b0382165f818152600660209081526040808320805464ff000000001916905563ffffffff851680845260078352818420858552909252808320805460ff191690555190917f9b6e5e2508ec1d0385da792e9f7cbbe58240c68ab92eacb23efee15de0f1e89591a35050565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b031633146113bd57803360405163621ad61d60e01b81526004016105f7929190611909565b63ffffffff83165f8181526007602090815260408083206001600160a01b0387168085529252808320805460ff19166001179055519092917f259080047062cfa8965d298e5c4e548031004f9df0e0db7d1aab5f63b05ebf8191a3505050565b611425611534565b600180546001600160a01b0383166001600160a01b031990911681179091556114555f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b63ffffffff82165f908152600560205260409020548290630100000090046001600160a01b031633146114d757803360405163621ad61d60e01b81526004016105f7929190611909565b63ffffffff83165f8181526007602090815260408083206001600160a01b0387168085529252808320805460ff19169055519092917f454ac154ba7e56ec5781e7eb251718f831bfad5d7e93c583ce934006343e5dc991a3505050565b5f546001600160a01b031633146115605760405163118cdaa760e01b81523360048201526024016105f7565b565b63ffffffff81165f90815260056020526040812090815460ff16600581111561158d5761158d61172e565b036115b357604051633d579d0560e01b815263ffffffff831660048201526024016105f7565b919050565b600180546001600160a01b0319169055610e2c815f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b80356001600160a01b03811681146115b3575f5ffd5b5f60208284031215611641575f5ffd5b610a138261161b565b803563ffffffff811681146115b3575f5ffd5b5f6020828403121561166d575f5ffd5b610a138261164a565b803567ffffffffffffffff811681146115b3575f5ffd5b5f5f6040838503121561169e575f5ffd5b6116a78361164a565b91506116b560208401611676565b90509250929050565b5f5f604083850312156116cf575f5ffd5b6116d88361164a565b91506116b56020840161161b565b602080825282518282018190525f918401906040840190835b8181101561172357835163ffffffff168352602093840193909201916001016116ff565b509095945050505050565b634e487b7160e01b5f52602160045260245ffd5b600681106117525761175261172e565b9052565b600581106117525761175261172e565b5f61010082019050611779828451611742565b602083015161178b6020840182611756565b5060408301511515604083015260018060a01b03606084015116606083015260018060a01b03608084015116608083015260a08301516117d760a084018267ffffffffffffffff169052565b5060c083015160c083015260e083015160e083015292915050565b5f5f60408385031215611803575f5ffd5b61180c8361164a565b946020939093013593505050565b5f5f5f5f5f60a0868803121561182e575f5ffd5b85356006811061183c575f5ffd5b945060208601356005811061184f575f5ffd5b935061185d6040870161161b565b925061186b60608701611676565b949793965091946080013592915050565b602081016111578284611756565b5f6020828403121561189a575f5ffd5b5035919050565b5f5f604083850312156118b2575f5ffd5b823591506116b56020840161164a565b5f5f604083850312156118d3575f5ffd5b6118dc8361164a565b9150602083013580151581146118f0575f5ffd5b809150509250929050565b602081016111578284611742565b63ffffffff9290921682526001600160a01b0316602082015260400190565b634e487b7160e01b5f52601160045260245ffd5b5f63ffffffff821663ffffffff810361195757611957611928565b60010192915050565b60a0810161196e8288611742565b61197b6020830187611756565b6001600160a01b0394909416604082015267ffffffffffffffff92909216606083015260809091015292915050565b634e487b7160e01b5f52604160045260245ffd5b634e487b7160e01b5f52603260045260245ffd5b5f600182016119e3576119e3611928565b5060010190565b5f82611a0457634e487b7160e01b5f52601260045260245ffd5b50069056fea164736f6c6343000827000a",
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

// PickLab is a free data retrieval call binding the contract method 0xa519b55f.
//
// Solidity: function pickLab(uint256 seed, uint32 except) view returns(uint32)
func (_MemberRegistry *MemberRegistryCaller) PickLab(opts *bind.CallOpts, seed *big.Int, except uint32) (uint32, error) {
	var out []interface{}
	err := _MemberRegistry.contract.Call(opts, &out, "pickLab", seed, except)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// PickLab is a free data retrieval call binding the contract method 0xa519b55f.
//
// Solidity: function pickLab(uint256 seed, uint32 except) view returns(uint32)
func (_MemberRegistry *MemberRegistrySession) PickLab(seed *big.Int, except uint32) (uint32, error) {
	return _MemberRegistry.Contract.PickLab(&_MemberRegistry.CallOpts, seed, except)
}

// PickLab is a free data retrieval call binding the contract method 0xa519b55f.
//
// Solidity: function pickLab(uint256 seed, uint32 except) view returns(uint32)
func (_MemberRegistry *MemberRegistryCallerSession) PickLab(seed *big.Int, except uint32) (uint32, error) {
	return _MemberRegistry.Contract.PickLab(&_MemberRegistry.CallOpts, seed, except)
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
	ABI: "[{\"inputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BadSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"name\":\"ExceedsOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidShortString\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"IsRevoked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAHospital\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"}],\"name\":\"NotAPrescriber\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotDeployer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSupplyChain\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"}],\"name\":\"NotValidNow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"str\",\"type\":\"string\"}],\"name\":\"StringTooLong\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ValidityTooLong\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"expected\",\"type\":\"uint32\"}],\"name\":\"WrongPharmacy\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"expected\",\"type\":\"bytes32\"}],\"name\":\"WrongProduct\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"orderId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"totalDispensed\",\"type\":\"uint32\"}],\"name\":\"OrderFilled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"orderId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"}],\"name\":\"OrderRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"supplyChain\",\"type\":\"address\"}],\"name\":\"SupplyChainSet\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_VALIDITY\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"consume\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"dispensedOf\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"}],\"name\":\"orderId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"}],\"name\":\"revoke\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"revoked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"supplyChain_\",\"type\":\"address\"}],\"name\":\"setSupplyChain\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"o\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"verify\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x6101a0604052348015610010575f5ffd5b5060405161158438038061158483398101604081905261002f9161018d565b6040518060400160405280601a81526020017f426c6f636b506861726d61636575746963616c204f7264657273000000000000815250604051806040016040528060018152602001603160f81b81525061008e8261014760201b60201c565b6101205261009b81610147565b61014052815160208084019190912060e052815190820120610100524660a05261012760e05161010051604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201529081019290925260608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b60805250503060c0526001600160a01b0316610160523361018052610215565b5f5f829050601f8151111561017a578260405163305a27a960e01b815260040161017191906101ba565b60405180910390fd5b8051610185826101ef565b179392505050565b5f6020828403121561019d575f5ffd5b81516001600160a01b03811681146101b3575f5ffd5b9392505050565b602081525f82518060208401528060208501604085015e5f604082850101526040601f19601f83011684010191505092915050565b8051602080830151919081101561020f575f198160200360031b1b821691505b50919050565b60805160a05160c05160e05161010051610120516101405161016051610180516112ef6102955f395f61078901525f818160e60152818161034a015281816103e001528181610479015261067801525f610b5901525f610b2901525f610dd001525f610da801525f610d0301525f610d2d01525f610d5701526112ef5ff3fe608060405234801561000f575f5ffd5b50600436106100a6575f3560e01c806399cd24c21161006e57806399cd24c214610188578063ad6d3137146101b5578063b1ec3650146101ca578063dd063ee4146101dd578063e6acb35e146101fe578063fda7c94d14610211575f5ffd5b8063328a93e8146100aa5780637b103999146100e1578063848755141461012057806384b0196e1461015a57806388d84b6614610175575b5f5ffd5b6100cc6100b8366004610e47565b60046020525f908152604090205460ff1681565b60405190151581526020015b60405180910390f35b6101087f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020016100d8565b61014561012e366004610e47565b60036020525f908152604090205463ffffffff1681565b60405163ffffffff90911681526020016100d8565b610162610234565b6040516100d89796959493929190610e8c565b600254610108906001600160a01b031681565b61019b610196366004610f7e565b610276565b6040805192835263ffffffff9091166020830152016100d8565b6101c86101c3366004610fd0565b61077e565b005b6101c86101d8366004610ffd565b610845565b6101f06101eb366004610ffd565b6108da565b6040519081526020016100d8565b6101f061020c36600461102c565b61099f565b61021b62ed4e0081565b60405167ffffffffffffffff90911681526020016100d8565b5f6060805f5f5f6060610245610b22565b61024d610b52565b604080515f80825260208201909252600f60f81b9b939a50919850469750309650945092509050565b5f5f610281856108da565b91505f5f6102c48487878080601f0160208091040260200160405190810160405280939291908181526020018383808284375f92019190915250610b7d92505050565b5090925090505f8160038111156102dd576102dd6110b0565b14158061030b57506102f56040880160208901610fd0565b6001600160a01b0316826001600160a01b031614155b1561032957604051635cd5d23360e01b815260040160405180910390fd5b60405163c011b1c360e01b81526001600160a01b0383811660048301525f917f00000000000000000000000000000000000000000000000000000000000000009091169063c011b1c3906024016040805180830381865afa158015610390573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906103b491906110d8565b90508060200151158061045357508051604051635e19b30560e01b815263ffffffff90911660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa15801561042d573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906104519190611141565b155b806104fe57506004815160405163c160b51560e01b815263ffffffff90911660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa1580156104c6573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906104ea919061115a565b60058111156104fb576104fb6110b0565b14155b1561052c5760405163b271c00960e01b81526001600160a01b03841660048201526024015b60405180910390fd5b5f8581526004602052604090205460ff161561055b576040516315bffc3f60e11b815260040160405180910390fd5b61056b60c0890160a08a01611178565b67ffffffffffffffff1642108061059b575061058d60e0890160c08a01611178565b67ffffffffffffffff164210155b156105ed576105b060c0890160a08a01611178565b6105c060e08a0160c08b01611178565b604051630d73369960e11b815267ffffffffffffffff928316600482015291166024820152604401610523565b62ed4e0061060160c08a0160a08b01611178565b61061160e08b0160c08c01611178565b61061b91906111b3565b67ffffffffffffffff1611156106445760405163dec1583f60e01b815260040160405180910390fd5b600161065360208a018a6111d3565b6001811115610664576106646110b0565b148015610725575060026001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001663819e001a6106ad60608c0160408d016111f1565b6040516001600160e01b031960e084901b16815263ffffffff919091166004820152602401602060405180830381865afa1580156106ed573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610711919061120c565b6004811115610722576107226110b0565b14155b15610743576040516318f5243f60e01b815260040160405180910390fd5b5f8581526003602052604090205463ffffffff1661076760a08a0160808b016111f1565b610771919061122a565b9350505050935093915050565b336001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146107c757604051638b906c9760e01b815260040160405180910390fd5b6002546001600160a01b0316156107f15760405163a741a04560e01b815260040160405180910390fd5b600280546001600160a01b0319166001600160a01b0383169081179091556040519081527ffcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de7049060200160405180910390a150565b6108556040820160208301610fd0565b6001600160a01b0316336001600160a01b0316146108885760405163b271c00960e01b8152336004820152602401610523565b5f610892826108da565b5f81815260046020526040808220805460ff1916600117905551919250339183917f70ae6c8cd22830fb544ddddcb690fb03d7229893dc966214556c1a41df263c0791a35050565b5f6109997f60cf0223014ca5b7391ea810b260fff663f2aa7c861e014f9c06592b56d955fd61090c60208501856111d3565b61091c6040860160208701610fd0565b61092c60608701604088016111f1565b606087013561094160a0890160808a016111f1565b61095160c08a0160a08b01611178565b61096160e08b0160c08c01611178565b8a60e0013560405160200161097e99989796959493929190611246565b60405160208183030381529060405280519060200120610bc6565b92915050565b6002545f906001600160a01b031633146109cc576040516389206c0d60e01b815260040160405180910390fd5b5f6109d8888888610276565b909250905063ffffffff85166109f460608a0160408b016111f1565b63ffffffff1614610a3157610a0f6060890160408a016111f1565b60405163205cdac960e01b815263ffffffff9091166004820152602401610523565b83886060013514610a5b5760405163488bf3fb60e11b815260608901356004820152602401610523565b8063ffffffff168363ffffffff161115610a90576040516352b4036360e11b815263ffffffff82166004820152602401610523565b5f82815260036020526040812054610aaf90859063ffffffff166112c6565b5f84815260036020908152604091829020805463ffffffff191663ffffffff85811691821790925583518983168152928301529293509188169185917f559b6b5957d8663a0cbc64d7e1e895678127d9ba2da6da095b79f41f9cbc22fc910160405180910390a350509695505050505050565b6060610b4d7f0000000000000000000000000000000000000000000000000000000000000000610bf2565b905090565b6060610b4d7f0000000000000000000000000000000000000000000000000000000000000000610bf2565b5f5f5f8351604103610bb4576020840151604085015160608601515f1a610ba688828585610c2f565b955095509550505050610bbf565b505081515f91506002905b9250925092565b5f610999610bd2610cf7565b8360405161190160f01b8152600281019290925260228201526042902090565b60605f610bfe83610e20565b6040805160208082528183019092529192505f91906020820181803683375050509182525060208101929092525090565b5f80807f7fffffffffffffffffffffffffffffff5d576e7357a4501ddfe92f46681b20a0841115610c6857505f91506003905082610ced565b604080515f808252602082018084528a905260ff891692820192909252606081018790526080810186905260019060a0016020604051602081039080840390855afa158015610cb9573d5f5f3e3d5ffd5b5050604051601f1901519150506001600160a01b038116610ce457505f925060019150829050610ced565b92505f91508190505b9450945094915050565b5f306001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016148015610d4f57507f000000000000000000000000000000000000000000000000000000000000000046145b15610d7957507f000000000000000000000000000000000000000000000000000000000000000090565b610b4d604080517f8b73c3c69bb8fe3d512ecc4cf759cc79239f7b179b0ffacaa9a75d522b39400f60208201527f0000000000000000000000000000000000000000000000000000000000000000918101919091527f000000000000000000000000000000000000000000000000000000000000000060608201524660808201523060a08201525f9060c00160405160208183030381529060405280519060200120905090565b5f60ff8216601f81111561099957604051632cd44ac360e21b815260040160405180910390fd5b5f60208284031215610e57575f5ffd5b5035919050565b5f81518084528060208401602086015e5f602082860101526020601f19601f83011685010191505092915050565b60ff60f81b8816815260e060208201525f610eaa60e0830189610e5e565b8281036040840152610ebc8189610e5e565b606084018890526001600160a01b038716608085015260a0840186905283810360c0850152845180825260208087019350909101905f5b81811015610f11578351835260209384019390920191600101610ef3565b50909b9a5050505050505050505050565b5f6101008284031215610f33575f5ffd5b50919050565b5f5f83601f840112610f49575f5ffd5b50813567ffffffffffffffff811115610f60575f5ffd5b602083019150836020828501011115610f77575f5ffd5b9250929050565b5f5f5f6101208486031215610f91575f5ffd5b610f9b8585610f22565b925061010084013567ffffffffffffffff811115610fb7575f5ffd5b610fc386828701610f39565b9497909650939450505050565b5f60208284031215610fe0575f5ffd5b81356001600160a01b0381168114610ff6575f5ffd5b9392505050565b5f610100828403121561100e575f5ffd5b610ff68383610f22565b63ffffffff81168114611029575f5ffd5b50565b5f5f5f5f5f5f6101808789031215611042575f5ffd5b61104c8888610f22565b955061010087013567ffffffffffffffff811115611068575f5ffd5b61107489828a01610f39565b90965094505061012087013561108981611018565b925061014087013591506101608701356110a281611018565b809150509295509295509295565b634e487b7160e01b5f52602160045260245ffd5b805180151581146110d3575f5ffd5b919050565b5f60408284031280156110e9575f5ffd5b506040805190810167ffffffffffffffff8111828210171561111957634e487b7160e01b5f52604160045260245ffd5b604052825161112781611018565b8152611135602084016110c4565b60208201529392505050565b5f60208284031215611151575f5ffd5b610ff6826110c4565b5f6020828403121561116a575f5ffd5b815160068110610ff6575f5ffd5b5f60208284031215611188575f5ffd5b813567ffffffffffffffff81168114610ff6575f5ffd5b634e487b7160e01b5f52601160045260245ffd5b67ffffffffffffffff82811682821603908111156109995761099961119f565b5f602082840312156111e3575f5ffd5b813560028110610ff6575f5ffd5b5f60208284031215611201575f5ffd5b8135610ff681611018565b5f6020828403121561121c575f5ffd5b815160058110610ff6575f5ffd5b63ffffffff82811682821603908111156109995761099961119f565b898152610120810160028a1061126a57634e487b7160e01b5f52602160045260245ffd5b60208201999099526001600160a01b0397909716604088015263ffffffff958616606088015260808701949094529190931660a085015267ffffffffffffffff92831660c085015290911660e083015261010090910152919050565b63ffffffff81811683821601908111156109995761099961119f56fea164736f6c6343000827000a",
}

// PrescriptionsABI is the input ABI used to generate the binding from.
// Deprecated: Use PrescriptionsMetaData.ABI instead.
var PrescriptionsABI = PrescriptionsMetaData.ABI

// PrescriptionsBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use PrescriptionsMetaData.Bin instead.
var PrescriptionsBin = PrescriptionsMetaData.Bin

// DeployPrescriptions deploys a new Ethereum contract, binding an instance of Prescriptions to it.
func DeployPrescriptions(auth *bind.TransactOpts, backend bind.ContractBackend, registry_ common.Address) (common.Address, *types.Transaction, *Prescriptions, error) {
	parsed, err := PrescriptionsMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(PrescriptionsBin), backend, registry_)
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
// Solidity: function consume((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature, uint32 pharmacyId, bytes32 productId, uint32 doses) returns(bytes32 id)
func (_Prescriptions *PrescriptionsTransactor) Consume(opts *bind.TransactOpts, o PrescriptionsOrder, signature []byte, pharmacyId uint32, productId [32]byte, doses uint32) (*types.Transaction, error) {
	return _Prescriptions.contract.Transact(opts, "consume", o, signature, pharmacyId, productId, doses)
}

// Consume is a paid mutator transaction binding the contract method 0xe6acb35e.
//
// Solidity: function consume((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature, uint32 pharmacyId, bytes32 productId, uint32 doses) returns(bytes32 id)
func (_Prescriptions *PrescriptionsSession) Consume(o PrescriptionsOrder, signature []byte, pharmacyId uint32, productId [32]byte, doses uint32) (*types.Transaction, error) {
	return _Prescriptions.Contract.Consume(&_Prescriptions.TransactOpts, o, signature, pharmacyId, productId, doses)
}

// Consume is a paid mutator transaction binding the contract method 0xe6acb35e.
//
// Solidity: function consume((uint8,address,uint32,bytes32,uint32,uint64,uint64,bytes32) o, bytes signature, uint32 pharmacyId, bytes32 productId, uint32 doses) returns(bytes32 id)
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
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"contractBondVault\",\"name\":\"vault_\",\"type\":\"address\"},{\"internalType\":\"contractSupplyChain\",\"name\":\"supplyChain_\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"internalType\":\"structReports.Params\",\"name\":\"params_\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"CannotAccuse\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"CaseAlreadyOpen\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EvidenceRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidParameter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAccused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAssignedLab\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"NotOperational\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"WindowClosed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"}],\"name\":\"WindowOpen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumReports.Status\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"WrongStatus\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"enumReports.Status\",\"name\":\"status\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"atFault\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"rulingHash\",\"type\":\"bytes32\"}],\"name\":\"Closed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"by\",\"type\":\"address\"}],\"name\":\"Contested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"attempt\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"ruleBy\",\"type\":\"uint64\"}],\"name\":\"LabAssigned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"indexed\":false,\"internalType\":\"structReports.Params\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"ParamsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"enumReports.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"reporter\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"respondBy\",\"type\":\"uint64\"}],\"name\":\"Reported\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_LAB_ATTEMPTS\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"caseCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"closeUncontested\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"concede\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"contest\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"getCase\",\"outputs\":[{\"components\":[{\"internalType\":\"enumReports.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"enumReports.Status\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"labAttempts\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"reporter\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lab\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"atFault\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"deadline\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"rulingHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"penalty\",\"type\":\"uint256\"}],\"internalType\":\"structReports.Case\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"name\":\"openVolumeCase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"params\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"internalType\":\"structReports.Params\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"name\":\"reassignLab\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumReports.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"reportUnit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"accused\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"reportVolume\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"caseId\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"upheld\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"atFault\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"rulingHash\",\"type\":\"bytes32\"}],\"name\":\"rule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"stake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPenalty\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unitPenaltyMultiplier\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"volumePenaltyBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardBps\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"responseWindow\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"rulingWindow\",\"type\":\"uint64\"}],\"internalType\":\"structReports.Params\",\"name\":\"params_\",\"type\":\"tuple\"}],\"name\":\"setParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"contractSupplyChain\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractBondVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60e060405234801561000f575f5ffd5b50604051612b7d380380612b7d83398101604081905261002e916102bb565b846001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b61006581610092565b506001600160a01b0380851660805283811660a052821660c052610088816100ae565b50505050506103ba565b600180546001600160a01b03191690556100ab8161023d565b50565b805115806100be57506020810151155b806100cb57506040810151155b806100d857506060810151155b806100e857506127108160600151115b806100f557506080810151155b8061010557506113888160800151115b8061011b575060a08101516001600160401b0316155b80610131575060c08101516001600160401b0316155b1561014f57604051630309cb8760e51b815260040160405180910390fd5b805160025560208101516003556040808201516004556060820151600555608082015160065560a08201516007805460c08501516001600160401b0390811668010000000000000000026001600160801b0319909216931692909217919091179055517f89aac2cf86a3f2e1386efb61778b377fa0f8c2585fca47f0cd85e32ccb8dfeb190610232908390815181526020808301519082015260408083015190820152606080830151908201526080808301519082015260a0808301516001600160401b039081169183019190915260c092830151169181019190915260e00190565b60405180910390a150565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b03811681146100ab575f5ffd5b80516001600160401b03811681146102b6575f5ffd5b919050565b5f5f5f5f5f8587036101608112156102d1575f5ffd5b86516102dc8161028c565b60208801519096506102ed8161028c565b60408801519095506102fe8161028c565b606088015190945061030f8161028c565b925060e0607f1982011215610322575f5ffd5b5060405160e081016001600160401b038111828210171561035157634e487b7160e01b5f52604160045260245ffd5b6040908152608088810151835260a0890151602084015260c08901519183019190915260e088015160608301526101008801519082015261039561012088016102a0565b60a08201526103a761014088016102a0565b60c0820152809150509295509295909350565b60805160a05160c0516126f161048c5f395f81816101d1015281816106c101528181610ca801528181610dfb01528181610e9a0152818161115b0152611e6e01525f81816102ef0152818161063c015281816110c30152818161120b015281816112cb0152818161188101528181611abd01528181611b3501528181611d340152611dcf01525f8181610192015281816103de0152818161096f01528181610b1801528181610bbc015281816114c90152818161155a015281816116cb0152818161191b01526119aa01526126f15ff3fe608060405234801561000f575f5ffd5b5060043610610132575f3560e01c8063a91a1080116100b4578063cff0ab9611610079578063cff0ab96146102a8578063da2d7e95146102bd578063e30c3978146102c6578063f2fde38b146102d7578063fbfa77cf146102ea578063fcdca05c14610311575f5ffd5b8063a91a10801461023c578063ac5879d01461025c578063ad21ca7c1461026f578063b16fc70a14610282578063c488ddae14610295575f5ffd5b806388d84b66116100fa57806388d84b66146101cc5780638da5cb5b146101f35780639d1c0bc614610203578063a161121a14610216578063a5876f0b14610229575f5ffd5b80630b21fe68146101365780633ee6630c1461014b578063715018a61461017d57806379ba5097146101855780637b1039991461018d575b5f5ffd5b6101496101443660046120a9565b61032b565b005b61016a6101593660046120d1565b600a6020525f908152604090205481565b6040519081526020015b60405180910390f35b61014961048d565b6101496104ae565b6101b47f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610174565b6101b47f000000000000000000000000000000000000000000000000000000000000000081565b5f546001600160a01b03166101b4565b6101496102113660046120a9565b6104f2565b6101496102243660046120a9565b61058c565b6101496102373660046120a9565b610763565b61024f61024a3660046120a9565b6107b8565b6040516101749190612124565b61016a61026a36600461221c565b61093d565b61014961027d366004612253565b610ace565b610149610290366004612298565b610d7d565b61016a6102a33660046122b1565b610d9c565b6102b0610f65565b60405161017491906122e9565b61016a60085481565b6001546001600160a01b03166101b4565b6101496102e536600461235c565b611006565b6101b47f000000000000000000000000000000000000000000000000000000000000000081565b610319600381565b60405160ff9091168152602001610174565b5f81815260096020526040902060018154610100900460ff166005811115610355576103556120ec565b1415801561037e575060028154610100900460ff16600581111561037b5761037b6120ec565b14155b156103b0578054604051630d64047360e21b81526103a791610100900460ff1690600401612377565b60405180910390fd5b8054604051630dc26ad160e01b8152600160381b90910463ffffffff16600482015233906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa158015610423573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906104479190612385565b6001600160a01b03161461046e57604051639524be0360e01b815260040160405180910390fd5b8054610489908390600160381b900463ffffffff165f611076565b5050565b6104956113eb565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b031681146104e65760405163118cdaa760e01b81526001600160a01b03821660048201526024016103a7565b6104ef81611419565b50565b5f6104fe826001611432565b90506105098161149b565b8054600160981b90046001600160401b0316421061054e5780546040516305bd3a4960e51b8152600160981b9091046001600160401b031660048201526024016103a7565b60405133815282907f83da03a3557faf4aa576e925fefa7a4981c2b1b2351feb88cd9784c93f4aa1a99060200160405180910390a26104898261160e565b5f610598826002611432565b8054909150600160981b90046001600160401b03164210156105e157805460405163adc9513160e01b8152600160981b9091046001600160401b031660048201526024016103a7565b805460036201000090910460ff1610156105fe576104898261160e565b61060b8260055f806117fe565b8054600480830154604051634a7ace9560e01b8152630100000090930463ffffffff169183019190915260248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690634a7ace95906044015f604051808303815f87803b158015610685575f5ffd5b505af1158015610697573d5f5f3e3d5ffd5b50505050600181015415610721576001810154604051639957e7f160e01b815260048101919091527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690639957e7f1906024015f604051808303815f87803b15801561070a575f5ffd5b505af115801561071c573d5f5f3e3d5ffd5b505050505b5f827f85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca660055f5f604051610757939291906123a0565b60405180910390a35050565b5f61076f826001611432565b8054909150600160981b90046001600160401b031642101561046e57805460405163adc9513160e01b8152600160981b9091046001600160401b031660048201526024016103a7565b610825604080516101a08101909152805f81526020015f81525f6020820181905260408201819052606082018190526080820181905260a0820181905260c0820181905260e082018190526101008201819052610120820181905261014082018190526101609091015290565b5f828152600960205260409081902081516101a081019092528054829060ff166002811115610856576108566120ec565b6002811115610867576108676120ec565b81528154602090910190610100900460ff16600581111561088a5761088a6120ec565b600581111561089b5761089b6120ec565b8152815460ff62010000820416602083015263ffffffff6301000000820481166040840152600160381b820481166060840152600160581b820481166080840152600160781b82041660a08301526001600160401b03600160981b9091041660c0820152600182015460e08201526002820154610100820152600382015461012082015260048201546101408201526005909101546101609091015292915050565b5f5f610947611905565b60405163c160b51560e01b815263ffffffff861660048201529091505f906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063c160b51590602401602060405180830381865afa1580156109b4573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906109d891906123bf565b905060018160058111156109ee576109ee6120ec565b14158015610a0e57506002816005811115610a0b57610a0b6120ec565b14155b8015610a2c57506003816005811115610a2957610a296120ec565b14155b15610a5257604051632a56172960e11b815263ffffffff861660048201526024016103a7565b63ffffffff85165f908152600a602052604090205415610a9f5763ffffffff85165f908152600a602052604090819020549051637b9b489d60e01b815260048101919091526024016103a7565b610aad600283875f88611a43565b63ffffffff9095165f908152600a6020526040902085905550929392505050565b5f610ada856002611432565b8054909150600160581b900463ffffffff161580610b925750805460405162b6115360e31b8152336004820152600160581b90910463ffffffff16907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa158015610b65573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610b8991906123dd565b63ffffffff1614155b80610c2f57508054604051635e19b30560e01b8152600160581b90910463ffffffff1660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa158015610c09573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610c2d91906123f8565b155b15610c4d57604051630c9c471d60e31b815260040160405180910390fd5b5f829003610c6e5760405163eb8bf73b60e01b815260040160405180910390fd5b8315610d6c5760018101545f9015610d1e57600182015460405163a7f60f4d60e01b8152600481019190915263ffffffff851660248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a7f60f4d90604401602060405180830381865afa158015610cf5573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610d1991906123f8565b610d33565b815463ffffffff858116600160381b90920416145b905080610d5b57604051632a56172960e11b815263ffffffff851660048201526024016103a7565b610d66868585611076565b50610d76565b610d768583611ce6565b5050505050565b610d856113eb565b6104ef610d973683900383018361245b565b611f08565b5f6002856002811115610db157610db16120ec565b03610dcf57604051630309cb8760e51b815260040160405180910390fd5b5f610dd8611905565b60405163ec13cc7b60e01b8152600481018790529091505f906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063ec13cc7b906024016020604051808303815f875af1158015610e41573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610e6591906123dd565b90508463ffffffff165f03610e78578094505b60405163a7f60f4d60e01b81526004810187905263ffffffff861660248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a7f60f4d90604401602060405180830381865afa158015610ee7573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610f0b91906123f8565b610f3057604051632a56172960e11b815263ffffffff861660048201526024016103a7565b610f3d8783878988611a43565b92508063ffffffff168563ffffffff1614610f5b57610f5b8361160e565b5050949350505050565b610fb06040518060e001604052805f81526020015f81526020015f81526020015f81526020015f81526020015f6001600160401b031681526020015f6001600160401b031681525090565b506040805160e0810182526002548152600354602082015260045491810191909152600554606082015260065460808201526007546001600160401b0380821660a0840152600160401b9091041660c082015290565b61100e6113eb565b600180546001600160a01b0383166001600160a01b0319909116811790915561103e5f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b5f838152600960205260409020600261109285600386866117fe565b8154600480840154604051634a7ace9560e01b8152630100000090930463ffffffff169183019190915260248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690634a7ace95906044015f604051808303815f87803b15801561110c575f5ffd5b505af115801561111e573d5f5f3e3d5ffd5b50505060018301545f9150156111de5760028201546001840154604051633291b80b60e11b8152600481019190915263ffffffff871660248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906365237016906044016020604051808303815f875af11580156111a9573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906111cd91906124ce565b6111d791906124f9565b905061128c565b6003820154604051639f3280f560e01b815263ffffffff8716600482015261271091906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690639f3280f59060240160a060405180830381865afa158015611250573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906112749190612510565b5161127f91906124f9565b6112899190612598565b90505b61129a818360010154612048565b835490915063ffffffff8681166301000000909204161480156112c95760048401546112c690836125b7565b91505b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663078536c68784846113135787546301000000900463ffffffff16611315565b5f5b6004808901546040516001600160e01b031960e088901b16815263ffffffff9586169281019290925260248201939093529216604483015260648201526084016020604051808303815f875af1158015611371573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061139591906124ce565b6005850181905560405163ffffffff88169189917f85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca6916113da91600391908b906123a0565b60405180910390a350505050505050565b5f546001600160a01b031633146114175760405163118cdaa760e01b81523360048201526024016103a7565b565b600180546001600160a01b03191690556104ef8161205a565b5f828152600960205260409020816005811115611451576114516120ec565b8154610100900460ff16600581111561146c5761146c6120ec565b14611495578054604051630d64047360e21b81526103a791610100900460ff1690600401612377565b92915050565b8054604051630dc26ad160e01b8152600160381b90910463ffffffff16600482015233906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690630dc26ad190602401602060405180830381865afa15801561150e573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906115329190612385565b6001600160a01b0316036115435750565b60405163c011b1c360e01b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c011b1c3906024016040805180830381865afa1580156115a6573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906115ca91906125ca565b9050806020015115806115f057508154815163ffffffff908116600160381b9092041614155b1561048957604051639524be0360e01b815260040160405180910390fd5b5f818152600960205260409020805461ff0019166102001780825581906002906116409062010000900460ff16612634565b91906101000a81548160ff021916908360ff1602179055505f6001436116669190612652565b82546040805192406020840152820185905262010000900460ff16606082015260800160408051808303601f19018152908290528051602090910120835463a519b55f60e01b835260048301829052600160581b900463ffffffff16602483015291507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a519b55f90604401602060405180830381865afa158015611718573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061173c91906123dd565b825463ffffffff91909116600160581b0263ffffffff60581b1990911617825560075461177a906001600160401b03600160401b9091041642612665565b825467ffffffffffffffff60981b1916600160981b6001600160401b039283168102919091178085556040805162010000830460ff1681529282049093166020830152600160581b900463ffffffff169185917f62738cfb2751c966185c50f4895fc82980e27bff0df1f8b629ccefb1d55de2e491015b60405180910390a3505050565b5f84815260096020526040902080548490829061ff00191661010083600581111561182b5761182b6120ec565b0217905550805463ffffffff848116600160781b0263ffffffff60781b19909216919091178083556003830184905560405163a1ea34ef60e01b8152600160381b90910490911660048201526001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063a1ea34ef906024015f604051808303815f87803b1580156118c2575f5ffd5b505af11580156118d4573d5f5f3e3d5ffd5b5050505060018101545f03610d765754600160381b900463ffffffff165f908152600a602052604081205550505050565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa158015611968573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061198c91906123dd565b604051635e19b30560e01b815263ffffffff821660048201529091507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa1580156119f7573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611a1b91906123f8565b611a4057604051632a0fa95960e01b815263ffffffff821660048201526024016103a7565b90565b5f818103611a645760405163eb8bf73b60e01b815260040160405180910390fd5b8363ffffffff168563ffffffff1603611a9857604051632a56172960e11b815263ffffffff851660048201526024016103a7565b600254604051631440254b60e31b815263ffffffff87166004820152602481018290527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a2012a58906044015f604051808303815f87803b158015611b06575f5ffd5b505af1158015611b18573d5f5f3e3d5ffd5b505060405163dab8baf160e01b815263ffffffff881660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316925063dab8baf191506024015f604051808303815f87803b158015611b80575f5ffd5b505af1158015611b92573d5f5f3e3d5ffd5b5050505060085f8154611ba490612684565b91829055505f8181526009602052604090208054919350908890829060ff19166001836002811115611bd857611bd86120ec565b021790555080546affffffffffffffff00ff001916630100000063ffffffff898116919091026affffffff00000000000000191691909117600160381b9188169190910217610100178155600181018590556002810184905560048101829055600754611c4e906001600160401b031642612665565b815f0160136101000a8154816001600160401b0302191690836001600160401b031602179055508563ffffffff168763ffffffff16847f1df00a22e167622b61b5d6ae29ccabfe9122ddddd76956dc81e680e0be29dcee8b89338a89895f0160139054906101000a90046001600160401b0316604051611cd39695949392919061269c565b60405180910390a4505095945050505050565b5f82815260096020526040812090611d03908490600490856117fe565b8054600480830154604051634a7ace9560e01b8152630100000090930463ffffffff169183019190915260248201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690634a7ace95906044015f604051808303815f87803b158015611d7d575f5ffd5b505af1158015611d8f573d5f5f3e3d5ffd5b505082546004808501546040516303c29b6360e11b8152630100000090930463ffffffff169183019190915260248201525f6044820181905260648201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316925063078536c691506084016020604051808303815f875af1158015611e1f573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611e4391906124ce565b6005820155600181015415611ece576001810154604051639957e7f160e01b815260048101919091527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690639957e7f1906024015f604051808303815f87803b158015611eb7575f5ffd5b505af1158015611ec9573d5f5f3e3d5ffd5b505050505b5f837f85890423cabc4493fe5af16348f905c2eb4e69f57473d7071d8360017a451ca660048460050154866040516117f1939291906123a0565b80511580611f1857506020810151155b80611f2557506040810151155b80611f3257506060810151155b80611f4257506127108160600151115b80611f4f57506080810151155b80611f5f57506113888160800151115b80611f75575060a08101516001600160401b0316155b80611f8b575060c08101516001600160401b0316155b15611fa957604051630309cb8760e51b815260040160405180910390fd5b805160025560208101516003556040808201516004556060820151600555608082015160065560a08201516007805460c08501516001600160401b03908116600160401b026fffffffffffffffffffffffffffffffff19909216931692909217919091179055517f89aac2cf86a3f2e1386efb61778b377fa0f8c2585fca47f0cd85e32ccb8dfeb19061203d9083906122e9565b60405180910390a150565b5f8282188284110282185b9392505050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f602082840312156120b9575f5ffd5b5035919050565b63ffffffff811681146104ef575f5ffd5b5f602082840312156120e1575f5ffd5b8135612053816120c0565b634e487b7160e01b5f52602160045260245ffd5b60038110612110576121106120ec565b9052565b60068110612110576121106120ec565b5f6101a082019050612137828451612100565b60208301516121496020840182612114565b50604083015161215e604084018260ff169052565b506060830151612176606084018263ffffffff169052565b50608083015161218e608084018263ffffffff169052565b5060a08301516121a660a084018263ffffffff169052565b5060c08301516121be60c084018263ffffffff169052565b5060e08301516121d960e08401826001600160401b03169052565b5061010083015161010083015261012083015161012083015261014083015161014083015261016083015161016083015261018083015161018083015292915050565b5f5f6040838503121561222d575f5ffd5b8235612238816120c0565b946020939093013593505050565b80151581146104ef575f5ffd5b5f5f5f5f60808587031215612266575f5ffd5b84359350602085013561227881612246565b92506040850135612288816120c0565b9396929550929360600135925050565b5f60e08284031280156122a9575f5ffd5b509092915050565b5f5f5f5f608085870312156122c4575f5ffd5b8435600381106122d2575f5ffd5b9350602085013592506040850135612288816120c0565b5f60e08201905082518252602083015160208301526040830151604083015260608301516060830152608083015160808301526001600160401b0360a08401511660a08301526001600160401b0360c08401511660c083015292915050565b6001600160a01b03811681146104ef575f5ffd5b5f6020828403121561236c575f5ffd5b813561205381612348565b602081016114958284612114565b5f60208284031215612395575f5ffd5b815161205381612348565b606081016123ae8286612114565b602082019390935260400152919050565b5f602082840312156123cf575f5ffd5b815160068110612053575f5ffd5b5f602082840312156123ed575f5ffd5b8151612053816120c0565b5f60208284031215612408575f5ffd5b815161205381612246565b60405160e081016001600160401b038111828210171561244157634e487b7160e01b5f52604160045260245ffd5b60405290565b6001600160401b03811681146104ef575f5ffd5b5f60e082840312801561246c575f5ffd5b50612475612413565b823581526020808401359082015260408084013590820152606080840135908201526080808401359082015260a08301356124af81612447565b60a082015260c08301356124c281612447565b60c08201529392505050565b5f602082840312156124de575f5ffd5b5051919050565b634e487b7160e01b5f52601160045260245ffd5b8082028115828204841417611495576114956124e5565b5f60a0828403128015612521575f5ffd5b5060405160a081016001600160401b038111828210171561255057634e487b7160e01b5f52604160045260245ffd5b604090815283518252602080850151908301528381015190820152606083015161257981612447565b6060820152608083015161258c816120c0565b60808201529392505050565b5f826125b257634e487b7160e01b5f52601260045260245ffd5b500490565b80820180821115611495576114956124e5565b5f60408284031280156125db575f5ffd5b50604080519081016001600160401b038111828210171561260a57634e487b7160e01b5f52604160045260245ffd5b6040528251612618816120c0565b8152602083015161262881612246565b60208201529392505050565b5f60ff821660ff8103612649576126496124e5565b60010192915050565b81810381811115611495576114956124e5565b6001600160401b038181168382160190811115611495576114956124e5565b5f60018201612695576126956124e5565b5060010190565b60c081016126aa8289612100565b60208201969096526001600160a01b03949094166040850152606084019290925260808301526001600160401b031660a09091015291905056fea164736f6c6343000827000a",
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
// Solidity: function getCase(uint256 caseId) view returns((uint8,uint8,uint8,uint32,uint32,uint32,uint32,uint64,bytes32,bytes32,bytes32,uint256,uint256))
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
// Solidity: function getCase(uint256 caseId) view returns((uint8,uint8,uint8,uint32,uint32,uint32,uint32,uint64,bytes32,bytes32,bytes32,uint256,uint256))
func (_Reports *ReportsSession) GetCase(caseId *big.Int) (ReportsCase, error) {
	return _Reports.Contract.GetCase(&_Reports.CallOpts, caseId)
}

// GetCase is a free data retrieval call binding the contract method 0xa91a1080.
//
// Solidity: function getCase(uint256 caseId) view returns((uint8,uint8,uint8,uint32,uint32,uint32,uint32,uint64,bytes32,bytes32,bytes32,uint256,uint256))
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
// Solidity: function params() view returns((uint256,uint256,uint256,uint256,uint256,uint64,uint64))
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
// Solidity: function params() view returns((uint256,uint256,uint256,uint256,uint256,uint64,uint64))
func (_Reports *ReportsSession) Params() (ReportsParams, error) {
	return _Reports.Contract.Params(&_Reports.CallOpts)
}

// Params is a free data retrieval call binding the contract method 0xcff0ab96.
//
// Solidity: function params() view returns((uint256,uint256,uint256,uint256,uint256,uint64,uint64))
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

// SetParams is a paid mutator transaction binding the contract method 0xb16fc70a.
//
// Solidity: function setParams((uint256,uint256,uint256,uint256,uint256,uint64,uint64) params_) returns()
func (_Reports *ReportsTransactor) SetParams(opts *bind.TransactOpts, params_ ReportsParams) (*types.Transaction, error) {
	return _Reports.contract.Transact(opts, "setParams", params_)
}

// SetParams is a paid mutator transaction binding the contract method 0xb16fc70a.
//
// Solidity: function setParams((uint256,uint256,uint256,uint256,uint256,uint64,uint64) params_) returns()
func (_Reports *ReportsSession) SetParams(params_ ReportsParams) (*types.Transaction, error) {
	return _Reports.Contract.SetParams(&_Reports.TransactOpts, params_)
}

// SetParams is a paid mutator transaction binding the contract method 0xb16fc70a.
//
// Solidity: function setParams((uint256,uint256,uint256,uint256,uint256,uint64,uint64) params_) returns()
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

// FilterParamsSet is a free log retrieval operation binding the contract event 0x89aac2cf86a3f2e1386efb61778b377fa0f8c2585fca47f0cd85e32ccb8dfeb1.
//
// Solidity: event ParamsSet((uint256,uint256,uint256,uint256,uint256,uint64,uint64) params)
func (_Reports *ReportsFilterer) FilterParamsSet(opts *bind.FilterOpts) (*ReportsParamsSetIterator, error) {

	logs, sub, err := _Reports.contract.FilterLogs(opts, "ParamsSet")
	if err != nil {
		return nil, err
	}
	return &ReportsParamsSetIterator{contract: _Reports.contract, event: "ParamsSet", logs: logs, sub: sub}, nil
}

// WatchParamsSet is a free log subscription operation binding the contract event 0x89aac2cf86a3f2e1386efb61778b377fa0f8c2585fca47f0cd85e32ccb8dfeb1.
//
// Solidity: event ParamsSet((uint256,uint256,uint256,uint256,uint256,uint64,uint64) params)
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

// ParseParamsSet is a log parse operation binding the contract event 0x89aac2cf86a3f2e1386efb61778b377fa0f8c2585fca47f0cd85e32ccb8dfeb1.
//
// Solidity: event ParamsSet((uint256,uint256,uint256,uint256,uint256,uint64,uint64) params)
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
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"contractBondVault\",\"name\":\"vault_\",\"type\":\"address\"},{\"internalType\":\"contractVolumePolicy\",\"name\":\"policy_\",\"type\":\"address\"},{\"internalType\":\"contractPrescriptions\",\"name\":\"prescriptions_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lockPerDose_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"excessMultiplier_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BadBatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidParameter\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"custodian\",\"type\":\"uint32\"}],\"name\":\"NotCustodian\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"name\":\"NotEnoughDoses\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"NotOperational\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"recipient\",\"type\":\"uint32\"}],\"name\":\"NotRecipient\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotReports\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"from\",\"type\":\"uint8\"},{\"internalType\":\"enumMemberRegistry.Role\",\"name\":\"to\",\"type\":\"uint8\"}],\"name\":\"RouteNotAllowed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"surcharge\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"SurchargeAboveLimit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"TooManyHandlers\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"UnitExists\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"UnitIsFrozen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"UnitOpened\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"WrongRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"enumSupplyChain.Status\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"WrongStatus\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"byOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"HandoffEnded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lockPerDose\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"excessMultiplier\",\"type\":\"uint256\"}],\"name\":\"LockRatesSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"reports\",\"type\":\"address\"}],\"name\":\"ReportsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"RetirementCancelled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"reasonHash\",\"type\":\"bytes32\"}],\"name\":\"RetirementRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"fromOrg\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"toOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"excessDoses\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"surcharge\",\"type\":\"uint256\"}],\"name\":\"SignedIn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"fromOrg\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"toOrg\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"}],\"name\":\"SignedOut\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"UnitCommissioned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"atFaultOrg\",\"type\":\"uint32\"}],\"name\":\"UnitCondemned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"orderId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"remaining\",\"type\":\"uint32\"}],\"name\":\"UnitDispensed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"frozen\",\"type\":\"bool\"}],\"name\":\"UnitFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"labId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"worker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"UnitRetired\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_BATCH\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_HANDLERS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LOCK_PER_DOSE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"cancelRetirement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"bytes32[]\",\"name\":\"serialHashes\",\"type\":\"bytes32[]\"}],\"name\":\"commission\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"atFaultOrg\",\"type\":\"uint32\"}],\"name\":\"condemn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"faultLock\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"evidenceHash\",\"type\":\"bytes32\"}],\"name\":\"confirmRetirement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"components\":[{\"internalType\":\"enumPrescriptions.Kind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"prescriber\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"validFrom\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"expiresAt\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"patientCommitment\",\"type\":\"bytes32\"}],\"internalType\":\"structPrescriptions.Order\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"name\":\"dispense\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"}],\"name\":\"endHandoff\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"excessMultiplier\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"freeze\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"custodian\",\"type\":\"uint32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"getUnit\",\"outputs\":[{\"components\":[{\"internalType\":\"enumSupplyChain.Status\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"disputed\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"custodian\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"recipient\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"dispensed\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"productId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"maxSurcharge\",\"type\":\"uint256\"}],\"internalType\":\"structSupplyChain.Unit\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"handlersOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"locked\",\"type\":\"uint256\"}],\"internalType\":\"structSupplyChain.Handler[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"hasHandled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"orgId\",\"type\":\"uint32\"}],\"name\":\"lockOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lockPerDose\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"policy\",\"outputs\":[{\"internalType\":\"contractVolumePolicy\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"prescriptions\",\"outputs\":[{\"internalType\":\"contractPrescriptions\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reports\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"reasonHash\",\"type\":\"bytes32\"}],\"name\":\"requestRetirement\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"lockPerDose_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"excessMultiplier_\",\"type\":\"uint256\"}],\"name\":\"setLockRates\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reports_\",\"type\":\"address\"}],\"name\":\"setReports\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"}],\"name\":\"signIn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"unitIds\",\"type\":\"bytes32[]\"},{\"internalType\":\"uint32\",\"name\":\"toOrg\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"maxSurcharge\",\"type\":\"uint256\"}],\"name\":\"signOut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"unitId\",\"type\":\"bytes32\"}],\"name\":\"unfreeze\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"manufacturerId\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"serialHash\",\"type\":\"bytes32\"}],\"name\":\"unitIdOf\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractBondVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x610100604052348015610010575f5ffd5b5060405161312d38038061312d83398101604081905261002f916101a9565b866001600160a01b03811661005d57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b6100668161009c565b506001600160a01b0380871660805285811660a05284811660c052831660e05261009082826100b8565b5050505050505061022d565b600180546001600160a01b03191690556100b581610146565b50565b8115806100ce575069d3c21bcecceda100000082115b806100d7575080155b806100e25750606481115b1561010057604051630309cb8760e51b815260040160405180910390fd5b6003829055600481905560408051838152602081018390527e1ae2476f9251d0b20351d22af87de70c9849fffe473e3750fddf721ec43e09910160405180910390a15050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b03811681146100b5575f5ffd5b5f5f5f5f5f5f5f60e0888a0312156101bf575f5ffd5b87516101ca81610195565b60208901519097506101db81610195565b60408901519096506101ec81610195565b60608901519095506101fd81610195565b608089015190945061020e81610195565b60a089015160c090990151979a96995094979396949593949392505050565b60805160a05160c05160e051612e336102fa5f395f81816104f0015261132d01525f81816101fb015281816107cf01526113eb01525f81816104c901528181611f9f0152818161211b01528181612265015261246c01525f818161030e015281816106b20152818161098601528181610cf601528181610e1301528181610e9f015281816110bf0152818161114e015281816112010152818161158901528181611618015281816116cb015281816117ff01528181611b3701528181611dfd01526123d90152612e335ff3fe608060405234801561000f575f5ffd5b50600436106101f2575f3560e01c806390604cd411610114578063ea530552116100a9578063efb947c511610079578063efb947c51461048b578063f2fde38b1461049e578063fb2f5645146104b1578063fbfa77cf146104c4578063fe08cdd3146104eb575f5ffd5b8063ea530552146103f6578063ea55de8b1461043d578063ec13cc7b14610450578063eeea79bd14610478575f5ffd5b8063a7f60f4d116100e4578063a7f60f4d1461039c578063ded2b1e5146103bf578063e30c3978146103d2578063e3efcc06146103e3575f5ffd5b806390604cd414610366578063950bff9f1461036e5780639957e7f1146103765780639b8f4b5a14610389575f5ffd5b8063655494d51161018a5780637b1039991161015a5780637b103999146103095780637eac31661461033057806381a6fb79146103435780638da5cb5b14610356575f5ffd5b8063655494d5146102dd578063715018a6146102e6578063761b7c7b146102ee57806379ba509714610301575f5ffd5b80633f1d56ef116101c55780633f1d56ef1461029957806349892834146102ae57806361caba18146102b757806365237016146102ca575f5ffd5b80630505c8c9146101f65780631cb606891461023a57806320bfdfeb1461025957806323fa6b0c14610279575b5f5ffd5b61021d7f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b0390911681526020015b60405180910390f35b61024b69d3c21bcecceda100000081565b604051908152602001610231565b61026c6102673660046127a3565b610512565b60405161023191906127ba565b61028c6102873660046127a3565b610593565b6040516102319190612836565b6102ac6102a7366004612907565b610680565b005b61024b60045481565b6102ac6102c5366004612907565b610967565b61024b6102d8366004612962565b610b54565b61024b60035481565b6102ac610bf0565b61024b6102fc366004612962565b610c11565b6102ac610c9c565b61021d7f000000000000000000000000000000000000000000000000000000000000000081565b6102ac61033e3660046127a3565b610ce0565b6102ac610351366004612990565b610dd7565b5f546001600160a01b031661021d565b61024b600881565b61024b606481565b6102ac6103843660046127a3565b611031565b6102ac6103973660046129e9565b6110a9565b6103af6103aa366004612962565b611514565b6040519015158152602001610231565b6102ac6103cd366004612a8e565b611573565b6001546001600160a01b031661021d565b6102ac6103f1366004612a8e565b6117e9565b61024b610404366004612aae565b6040805163ffffffff841660208201529081018290525f9060600160405160208183030381529060405280519060200120905092915050565b60025461021d906001600160a01b031681565b61046361045e3660046127a3565b6118e7565b60405163ffffffff9091168152602001610231565b6102ac610486366004612aee565b611a2a565b6102ac610499366004612b07565b611ad7565b6102ac6104ac366004612aee565b611d36565b6102ac6104bf366004612a8e565b611da6565b61021d7f000000000000000000000000000000000000000000000000000000000000000081565b61021d7f000000000000000000000000000000000000000000000000000000000000000081565b606060065f8381526020019081526020015f20805480602002602001604051908101604052809291908181526020015f905b82821015610588575f8481526020908190206040805180820190915260028502909101805463ffffffff168252600190810154828401529083529092019101610544565b505050509050919050565b60408051610100810182525f80825260208201819052918101829052606081018290526080810182905260a0810182905260c0810182905260e08101919091525f8281526005602052604090819020815161010081019092528054829060ff1660068111156106045761060461280e565b60068111156106155761061561280e565b8152815460ff6101008204161515602083015263ffffffff62010000820481166040840152600160301b820481166060840152600160501b820481166080840152600160701b9091041660a0820152600182015460c082015260029091015460e09091015292915050565b61068981611dbc565b5f610692611de7565b90505f600360405163c160b51560e01b815263ffffffff841660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa1580156106ff573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906107239190612b5f565b60058111156107345761073461280e565b1490505f5b83811015610960575f85858381811061075457610754612b7d565b9050602002013590505f6107688286611e7c565b805460035491925063ffffffff6201000082048116925f9261079392600160501b9091041690612ba5565b90505f5f87156108ba578454604051631a4212f360e11b815263ffffffff808c166004830152600160501b90920490911660248201525f9081907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063348425e6906044016060604051808303815f875af115801561081d573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906108419190612bbc565b91955092509050831561085c57610859848383611ede565b92505b866002015483111561089d576002870154604051633eca7abb60e11b8152600481018a90526024810185905260448101919091526064015b60405180910390fd5b82156108b7576108b788876108b28689612be7565b611f28565b50505b6108c9868a6108b28487612be7565b845469ffffffff0000000000001963ffffffff8b81166201000081029290921669ffffffffffffffff00ff199093169290921760011787555f60028801556040805133815260208101869052908101849052909186169088907f34e58ef541652f3d42a647e44f81b1eb4cc3f75dd87b8051ad17ba64e909508d9060600160405180910390a4505050505050806001019050610739565b5050505050565b61097081611dbc565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa1580156109d3573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906109f79190612bfa565b90505f5b82811015610b4e575f60055f868685818110610a1957610a19612b7d565b9050602002013581526020019081526020015f209050610a53858584818110610a4457610a44612b7d565b90506020020135826002612180565b805463ffffffff848116620100009092041614801590610a845750805463ffffffff848116600160301b9092041614155b15610ad557848483818110610a9b57610a9b612b7d565b835460405163e0eb8a6f60e01b8152602092909202909301356004820152600160301b90920463ffffffff16602483015250604401610894565b805469ffffffff0000000000ff191660011781555f600282015563ffffffff8316858584818110610b0857610b08612b7d565b60405133815260209182029390930135927f072beea9bdefe20bf096cd8513f69e411b89c01f6afb9356d00d8178f0c1191c92500160405180910390a3506001016109fb565b50505050565b6002545f906001600160a01b03163314610b815760405163050dc5dd60e11b815260040160405180910390fd5b5f838152600560205260409020610b988484610c11565b815469ffffffff00000000ffff191660061782559150610bb784612200565b60405163ffffffff84169085907f1e598d54189c3549526645eb2cc0a7aee868527f4ed968d69733b40233e7d646905f90a35092915050565b610bf8612318565b6040516318bfd51360e31b815260040160405180910390fd5b5f828152600660205260408120815b8154811015610c90578363ffffffff16828281548110610c4257610c42612b7d565b5f91825260209091206002909102015463ffffffff1603610c8857818181548110610c6f57610c6f612b7d565b905f5260205f2090600202016001015492505050610c96565b600101610c20565b505f9150505b92915050565b60015433906001600160a01b03168114610cd45760405163118cdaa760e01b81526001600160a01b0382166004820152602401610894565b610cdd81612346565b50565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa158015610d43573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610d679190612bfa565b90506001610d778383600361235f565b805460ff19166001836006811115610d9157610d9161280e565b021790555060405133815263ffffffff82169083907ff231d3e7d8bc609267b18b61c55d6fb1652c2175b1e7b9300a5cf530dadbe6189060200160405180910390a35050565b610de083611dbc565b5f610de9611de7565b9050610df4836123be565b60405163c160b51560e01b815263ffffffff82166004820152610f24907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa158015610e60573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610e849190612b5f565b60405163c160b51560e01b815263ffffffff861660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa158015610eec573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610f109190612b5f565b8563ffffffff168463ffffffff1614612505565b5f5b84811015611029575f610f53878784818110610f4457610f44612b7d565b9050602002013584600161235f565b8054909150600160701b900463ffffffff1615610f9f57868683818110610f7c57610f7c612b7d565b9050602002013560405163038befc360e41b815260040161089491815260200190565b805469ffffffff0000000000ff1916600160301b63ffffffff87811691820292909217600290811784558301869055908416888885818110610fe357610fe3612b7d565b60405133815260209182029390930135927fa09b207339881b4701dc86747feaf11c60d7e09a7c0463d46e1df8e93479decb92500160405180910390a450600101610f26565b505050505050565b6002546001600160a01b0316331461105c5760405163050dc5dd60e11b815260040160405180910390fd5b5f818152600560209081526040808320805461ff00191690555191825282917f86ff0360a106050ba1bf141def234fe082c38afc8ce7abc44bac0c70fbb75847910160405180910390a250565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa15801561110c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906111309190612bfa565b604051635e19b30560e01b815263ffffffff821660048201529091507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa15801561119b573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906111bf9190612c15565b6111e457604051632a0fa95960e01b815263ffffffff82166004820152602401610894565b600360405163c160b51560e01b815263ffffffff831660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa15801561124e573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906112729190612b5f565b60058111156112835761128361280e565b146112a957604051632b0b8f4360e11b815263ffffffff82166004820152602401610894565b5f6112b68783600161235f565b80549091505f906112dd9063ffffffff600160701b8204811691600160501b900416612c34565b905063ffffffff871615806112fd57508063ffffffff168763ffffffff16115b1561132a57604051638bd65cc760e01b81526004810189905263ffffffff82166024820152604401610894565b5f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663e6acb35e8888888888600101548e6040518763ffffffff1660e01b815260040161138596959493929190612c8f565b6020604051808303815f875af11580156113a1573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906113c59190612d82565b604051631317b97d60e21b815263ffffffff80871660048301528a1660248201529091507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690634c5ee5f4906044015f604051808303815f87803b158015611434575f5ffd5b505af1158015611446573d5f5f3e3d5ffd5b505084548a9250859150600e9061146b908490600160701b900463ffffffff16612d99565b92506101000a81548163ffffffff021916908363ffffffff16021790555087826114959190612c34565b6040805133815263ffffffff8b811660208301528381168284015291519294508392918716918c917f48bbcd24efdc3d189bb9b92e72971f9173e39440027e252e2fb74dd96a14ca59919081900360600190a48163ffffffff165f0361150957825460ff1916600417835561150989612200565b505050505050505050565b5f828152600660205260408120815b8154811015610c90578363ffffffff1682828154811061154557611545612b7d565b5f91825260209091206002909102015463ffffffff160361156b57600192505050610c96565b600101611523565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa1580156115d6573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906115fa9190612bfa565b604051635e19b30560e01b815263ffffffff821660048201529091507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa158015611665573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906116899190612c15565b6116ae57604051632a0fa95960e01b815263ffffffff82166004820152602401610894565b600560405163c160b51560e01b815263ffffffff831660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa158015611718573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061173c9190612b5f565b600581111561174d5761174d61280e565b1461177357604051632b0b8f4360e11b815263ffffffff82166004820152602401610894565b5f83815260056020526040902061178c84826003612180565b805460ff191660051781556117a084612200565b604080513381526020810185905263ffffffff84169186917f82af38f44aa5051effc656474c9a9b9863d68934ddb949bbd7cfccc76bd812e3910160405180910390a350505050565b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa15801561184c573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906118709190612bfa565b905060036118808483600161235f565b805460ff1916600183600681111561189a5761189a61280e565b0217905550604080513381526020810184905263ffffffff83169185917f46b8c4ab3369007939e57fea69ef5e69ecb80b47890e65579e734582da5a4867910160405180910390a3505050565b6002545f906001600160a01b031633146119145760405163050dc5dd60e11b815260040160405180910390fd5b5f8281526005602052604090208054610100900460ff161561194c57604051631961794f60e31b815260048101849052602401610894565b6001815460ff1660068111156119645761196461280e565b1415801561198857506002815460ff1660068111156119855761198561280e565b14155b80156119aa57506003815460ff1660068111156119a7576119a761280e565b14155b156119d257805460405163276065d160e21b815261089491859160ff90911690600401612db5565b805461ff0019166101001781556040516001815283907f86ff0360a106050ba1bf141def234fe082c38afc8ce7abc44bac0c70fbb758479060200160405180910390a25462010000900463ffffffff1690505b919050565b611a32612318565b6002546001600160a01b031615611a5c5760405163a741a04560e01b815260040160405180910390fd5b6001600160a01b038116611a8357604051630309cb8760e51b815260040160405180910390fd5b600280546001600160a01b0319166001600160a01b0383169081179091556040519081527ffabdce0fac8fbe57931df2af5d9cf018fab93e0038ec6000f1630814ba3c1ce09060200160405180910390a150565b611ae081611dbc565b831580611af1575063ffffffff8316155b15611b0f57604051630309cb8760e51b815260040160405180910390fd5b5f611b18611de7565b9050600160405163c160b51560e01b815263ffffffff831660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063c160b51590602401602060405180830381865afa158015611b84573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611ba89190612b5f565b6005811115611bb957611bb961280e565b14611bdf57604051632b0b8f4360e11b815263ffffffff82166004820152602401610894565b5f5b82811015611029575f611c4083868685818110611c0057611c00612b7d565b905060200201356040805163ffffffff841660208201529081018290525f9060600160405160208183030381529060405280519060200120905092915050565b5f818152600560205260408120919250815460ff166006811115611c6657611c6661280e565b14611c875760405163a6c6a9c360e01b815260048101839052602401610894565b805463ffffffff888116600160501b810263ffffffff60501b199288166201000002929092166dffffffff00000000ffffffff00ff199093169290921717600190811783558201899055600354611ce591849187916108b291612ba5565b6040805189815263ffffffff898116602083015233929087169185917f8b18c48cb4e279f1a6a1dd278ab084c621d4d8246016c9e84ef029da44754654910160405180910390a45050600101611be1565b611d3e612318565b600180546001600160a01b0383166001600160a01b03199091168117909155611d6e5f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b611dae612318565b611db882826126c6565b5050565b801580611dc95750606481115b15610cdd576040516321af709760e21b815260040160405180910390fd5b60405162b6115360e31b81523360048201525f907f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316906305b08a9890602401602060405180830381865afa158015611e4a573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190611e6e9190612bfa565b9050611e79816123be565b90565b5f828152600560205260409020611e9583826002612180565b805463ffffffff838116600160301b9092041614610c9657805460405163e0eb8a6f60e01b815260048101859052600160301b90910463ffffffff166024820152604401610894565b5f8115611eeb5781611eee565b60015b8360045486600354611f009190612ba5565b611f0a9190612ba5565b611f149190612ba5565b611f1e9190612dc9565b90505b9392505050565b5f838152600660205260408120905b8154811015612086578363ffffffff16828281548110611f5957611f59612b7d565b5f91825260209091206002909102015463ffffffff160361207e5782828281548110611f8757611f87612b7d565b905f5260205f209060020201600101541015610960577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031663a2012a5885848481548110611fdf57611fdf612b7d565b905f5260205f2090600202016001015486611ffa9190612de8565b6040516001600160e01b031960e085901b16815263ffffffff92909216600483015260248201526044015f604051808303815f87803b15801561203b575f5ffd5b505af115801561204d573d5f5f3e3d5ffd5b505050508282828154811061206457612064612b7d565b905f5260205f209060020201600101819055505050505050565b600101611f37565b508054600719016120ad57604051635c7408a160e11b815260048101859052602401610894565b60408051808201825263ffffffff85811680835260208084018781528654600180820189555f8981529390932095516002909102909501805463ffffffff191695909416949094178355925191909201559051631440254b60e31b81526004810191909152602481018390527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063a2012a58906044015f604051808303815f87803b158015612164575f5ffd5b505af1158015612176573d5f5f3e3d5ffd5b5050505050505050565b8060068111156121925761219261280e565b825460ff1660068111156121a8576121a861280e565b146121d057815460405163276065d160e21b815261089491859160ff90911690600401612db5565b8154610100900460ff16156121fb57604051631961794f60e31b815260048101849052602401610894565b505050565b5f818152600660205260408120905b81548110156121fb575f82828154811061222b5761222b612b7d565b905f5260205f2090600202016001015490505f83838154811061225057612250612b7d565b905f5260205f209060020201600101819055507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316634a7ace958484815481106122a4576122a4612b7d565b5f91825260209091206002909102015460405160e083901b6001600160e01b031916815263ffffffff9091166004820152602481018490526044015f604051808303815f87803b1580156122f6575f5ffd5b505af1158015612308573d5f5f3e3d5ffd5b505050505080600101905061220f565b5f546001600160a01b031633146123445760405163118cdaa760e01b8152336004820152602401610894565b565b600180546001600160a01b0319169055610cdd81612754565b5f838152600560205260409020612377848284612180565b805463ffffffff848116620100009092041614611f2157805460405163c2ade71b60e01b8152600481018690526201000090910463ffffffff166024820152604401610894565b604051635e19b30560e01b815263ffffffff821660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690635e19b30590602401602060405180830381865afa158015612426573d5f5f3e3d5ffd5b505050506040513d601f19601f8201168201806040525081019061244a9190612c15565b15806124df575060405163d6b6224f60e01b815263ffffffff821660048201527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03169063d6b6224f90602401602060405180830381865afa1580156124b9573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906124dd9190612c15565b155b15610cdd57604051632a0fa95960e01b815263ffffffff82166004820152602401610894565b6001600260035f8415801561269957508360058111156125275761252761280e565b8760058111156125395761253961280e565b14801561259257508260058111156125535761255361280e565b8660058111156125655761256561280e565b1480612592575081600581111561257e5761257e61280e565b8660058111156125905761259061280e565b145b8061264157508260058111156125aa576125aa61280e565b8760058111156125bc576125bc61280e565b14801561264157508260058111156125d6576125d661280e565b8660058111156125e8576125e861280e565b148061261557508160058111156126015761260161280e565b8660058111156126135761261361280e565b145b80612641575083600581111561262d5761262d61280e565b86600581111561263f5761263f61280e565b145b8061269957508160058111156126595761265961280e565b87600581111561266b5761266b61280e565b14801561269957508260058111156126855761268561280e565b8660058111156126975761269761280e565b145b9050806126bd578686604051630ff379c760e21b8152600401610894929190612e0b565b50505050505050565b8115806126dc575069d3c21bcecceda100000082115b806126e5575080155b806126f05750606481115b1561270e57604051630309cb8760e51b815260040160405180910390fd5b6003829055600481905560408051838152602081018390527e1ae2476f9251d0b20351d22af87de70c9849fffe473e3750fddf721ec43e09910160405180910390a15050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f602082840312156127b3575f5ffd5b5035919050565b602080825282518282018190525f918401906040840190835b81811015612803578351805163ffffffff16845260209081015181850152909301926040909201916001016127d3565b509095945050505050565b634e487b7160e01b5f52602160045260245ffd5b600781106128325761283261280e565b9052565b5f61010082019050612849828451612822565b60208301511515602083015263ffffffff604084015116604083015263ffffffff6060840151166060830152608083015161288c608084018263ffffffff169052565b5060a08301516128a460a084018263ffffffff169052565b5060c083015160c083015260e083015160e083015292915050565b5f5f83601f8401126128cf575f5ffd5b50813567ffffffffffffffff8111156128e6575f5ffd5b6020830191508360208260051b8501011115612900575f5ffd5b9250929050565b5f5f60208385031215612918575f5ffd5b823567ffffffffffffffff81111561292e575f5ffd5b61293a858286016128bf565b90969095509350505050565b63ffffffff81168114610cdd575f5ffd5b8035611a2581612946565b5f5f60408385031215612973575f5ffd5b82359150602083013561298581612946565b809150509250929050565b5f5f5f5f606085870312156129a3575f5ffd5b843567ffffffffffffffff8111156129b9575f5ffd5b6129c5878288016128bf565b90955093505060208501356129d981612946565b9396929550929360400135925050565b5f5f5f5f5f8587036101608112156129ff575f5ffd5b863595506020870135612a1181612946565b9450610100603f1982011215612a25575f5ffd5b5060408601925061014086013567ffffffffffffffff811115612a46575f5ffd5b8601601f81018813612a56575f5ffd5b803567ffffffffffffffff811115612a6c575f5ffd5b886020828401011115612a7d575f5ffd5b959894975092955050506020019190565b5f5f60408385031215612a9f575f5ffd5b50508035926020909101359150565b5f5f60408385031215612abf575f5ffd5b8235612aca81612946565b946020939093013593505050565b80356001600160a01b0381168114611a25575f5ffd5b5f60208284031215612afe575f5ffd5b611f2182612ad8565b5f5f5f5f60608587031215612b1a575f5ffd5b843593506020850135612b2c81612946565b9250604085013567ffffffffffffffff811115612b47575f5ffd5b612b53878288016128bf565b95989497509550505050565b5f60208284031215612b6f575f5ffd5b815160068110611f21575f5ffd5b634e487b7160e01b5f52603260045260245ffd5b634e487b7160e01b5f52601160045260245ffd5b8082028115828204841417610c9657610c96612b91565b5f5f5f60608486031215612bce575f5ffd5b5050815160208301516040909301519094929350919050565b80820180821115610c9657610c96612b91565b5f60208284031215612c0a575f5ffd5b8151611f2181612946565b5f60208284031215612c25575f5ffd5b81518015158114611f21575f5ffd5b63ffffffff8281168282160390811115610c9657610c96612b91565b803567ffffffffffffffff81168114611a25575f5ffd5b81835281816020850137505f828201602090810191909152601f909101601f19169091010190565b5f873560028110158015612ca1575f5ffd5b508252612cb060208901612ad8565b6001600160a01b03166020830152612cca60408901612957565b63ffffffff16604083015260608881013590830152612ceb60808901612957565b63ffffffff166080830152612d0260a08901612c50565b67ffffffffffffffff1660a0830152612d1d60c08901612c50565b67ffffffffffffffff1660c083015260e088810135908301526101806101008301819052612d4e9083018789612c67565b63ffffffff8616610120840152905083610140830152612d7761016083018463ffffffff169052565b979650505050505050565b5f60208284031215612d92575f5ffd5b5051919050565b63ffffffff8181168382160190811115610c9657610c96612b91565b82815260408101611f216020830184612822565b5f82612de357634e487b7160e01b5f52601260045260245ffd5b500490565b81810381811115610c9657610c96612b91565b600681106128325761283261280e565b60408101612e198285612dfb565b611f216020830184612dfb56fea164736f6c6343000827000a",
}

// SupplyChainABI is the input ABI used to generate the binding from.
// Deprecated: Use SupplyChainMetaData.ABI instead.
var SupplyChainABI = SupplyChainMetaData.ABI

// SupplyChainBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use SupplyChainMetaData.Bin instead.
var SupplyChainBin = SupplyChainMetaData.Bin

// DeploySupplyChain deploys a new Ethereum contract, binding an instance of SupplyChain to it.
func DeploySupplyChain(auth *bind.TransactOpts, backend bind.ContractBackend, governance common.Address, registry_ common.Address, vault_ common.Address, policy_ common.Address, prescriptions_ common.Address, lockPerDose_ *big.Int, excessMultiplier_ *big.Int) (common.Address, *types.Transaction, *SupplyChain, error) {
	parsed, err := SupplyChainMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(SupplyChainBin), backend, governance, registry_, vault_, policy_, prescriptions_, lockPerDose_, excessMultiplier_)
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

// GetUnit is a free data retrieval call binding the contract method 0x23fa6b0c.
//
// Solidity: function getUnit(bytes32 unitId) view returns((uint8,bool,uint32,uint32,uint32,uint32,bytes32,uint256))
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
// Solidity: function getUnit(bytes32 unitId) view returns((uint8,bool,uint32,uint32,uint32,uint32,bytes32,uint256))
func (_SupplyChain *SupplyChainSession) GetUnit(unitId [32]byte) (SupplyChainUnit, error) {
	return _SupplyChain.Contract.GetUnit(&_SupplyChain.CallOpts, unitId)
}

// GetUnit is a free data retrieval call binding the contract method 0x23fa6b0c.
//
// Solidity: function getUnit(bytes32 unitId) view returns((uint8,bool,uint32,uint32,uint32,uint32,bytes32,uint256))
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

// CancelRetirement is a paid mutator transaction binding the contract method 0x7eac3166.
//
// Solidity: function cancelRetirement(bytes32 unitId) returns()
func (_SupplyChain *SupplyChainTransactor) CancelRetirement(opts *bind.TransactOpts, unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "cancelRetirement", unitId)
}

// CancelRetirement is a paid mutator transaction binding the contract method 0x7eac3166.
//
// Solidity: function cancelRetirement(bytes32 unitId) returns()
func (_SupplyChain *SupplyChainSession) CancelRetirement(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.CancelRetirement(&_SupplyChain.TransactOpts, unitId)
}

// CancelRetirement is a paid mutator transaction binding the contract method 0x7eac3166.
//
// Solidity: function cancelRetirement(bytes32 unitId) returns()
func (_SupplyChain *SupplyChainTransactorSession) CancelRetirement(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.CancelRetirement(&_SupplyChain.TransactOpts, unitId)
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

// ConfirmRetirement is a paid mutator transaction binding the contract method 0xded2b1e5.
//
// Solidity: function confirmRetirement(bytes32 unitId, bytes32 evidenceHash) returns()
func (_SupplyChain *SupplyChainTransactor) ConfirmRetirement(opts *bind.TransactOpts, unitId [32]byte, evidenceHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "confirmRetirement", unitId, evidenceHash)
}

// ConfirmRetirement is a paid mutator transaction binding the contract method 0xded2b1e5.
//
// Solidity: function confirmRetirement(bytes32 unitId, bytes32 evidenceHash) returns()
func (_SupplyChain *SupplyChainSession) ConfirmRetirement(unitId [32]byte, evidenceHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.ConfirmRetirement(&_SupplyChain.TransactOpts, unitId, evidenceHash)
}

// ConfirmRetirement is a paid mutator transaction binding the contract method 0xded2b1e5.
//
// Solidity: function confirmRetirement(bytes32 unitId, bytes32 evidenceHash) returns()
func (_SupplyChain *SupplyChainTransactorSession) ConfirmRetirement(unitId [32]byte, evidenceHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.ConfirmRetirement(&_SupplyChain.TransactOpts, unitId, evidenceHash)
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

// Freeze is a paid mutator transaction binding the contract method 0xec13cc7b.
//
// Solidity: function freeze(bytes32 unitId) returns(uint32 custodian)
func (_SupplyChain *SupplyChainTransactor) Freeze(opts *bind.TransactOpts, unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "freeze", unitId)
}

// Freeze is a paid mutator transaction binding the contract method 0xec13cc7b.
//
// Solidity: function freeze(bytes32 unitId) returns(uint32 custodian)
func (_SupplyChain *SupplyChainSession) Freeze(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Freeze(&_SupplyChain.TransactOpts, unitId)
}

// Freeze is a paid mutator transaction binding the contract method 0xec13cc7b.
//
// Solidity: function freeze(bytes32 unitId) returns(uint32 custodian)
func (_SupplyChain *SupplyChainTransactorSession) Freeze(unitId [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.Freeze(&_SupplyChain.TransactOpts, unitId)
}

// RequestRetirement is a paid mutator transaction binding the contract method 0xe3efcc06.
//
// Solidity: function requestRetirement(bytes32 unitId, bytes32 reasonHash) returns()
func (_SupplyChain *SupplyChainTransactor) RequestRetirement(opts *bind.TransactOpts, unitId [32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.contract.Transact(opts, "requestRetirement", unitId, reasonHash)
}

// RequestRetirement is a paid mutator transaction binding the contract method 0xe3efcc06.
//
// Solidity: function requestRetirement(bytes32 unitId, bytes32 reasonHash) returns()
func (_SupplyChain *SupplyChainSession) RequestRetirement(unitId [32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.RequestRetirement(&_SupplyChain.TransactOpts, unitId, reasonHash)
}

// RequestRetirement is a paid mutator transaction binding the contract method 0xe3efcc06.
//
// Solidity: function requestRetirement(bytes32 unitId, bytes32 reasonHash) returns()
func (_SupplyChain *SupplyChainTransactorSession) RequestRetirement(unitId [32]byte, reasonHash [32]byte) (*types.Transaction, error) {
	return _SupplyChain.Contract.RequestRetirement(&_SupplyChain.TransactOpts, unitId, reasonHash)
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

// SupplyChainRetirementCancelledIterator is returned from FilterRetirementCancelled and is used to iterate over the raw logs and unpacked data for RetirementCancelled events raised by the SupplyChain contract.
type SupplyChainRetirementCancelledIterator struct {
	Event *SupplyChainRetirementCancelled // Event containing the contract specifics and raw log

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
func (it *SupplyChainRetirementCancelledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SupplyChainRetirementCancelled)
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
		it.Event = new(SupplyChainRetirementCancelled)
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
func (it *SupplyChainRetirementCancelledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SupplyChainRetirementCancelledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SupplyChainRetirementCancelled represents a RetirementCancelled event raised by the SupplyChain contract.
type SupplyChainRetirementCancelled struct {
	UnitId [32]byte
	OrgId  uint32
	Worker common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRetirementCancelled is a free log retrieval operation binding the contract event 0xf231d3e7d8bc609267b18b61c55d6fb1652c2175b1e7b9300a5cf530dadbe618.
//
// Solidity: event RetirementCancelled(bytes32 indexed unitId, uint32 indexed orgId, address worker)
func (_SupplyChain *SupplyChainFilterer) FilterRetirementCancelled(opts *bind.FilterOpts, unitId [][32]byte, orgId []uint32) (*SupplyChainRetirementCancelledIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "RetirementCancelled", unitIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainRetirementCancelledIterator{contract: _SupplyChain.contract, event: "RetirementCancelled", logs: logs, sub: sub}, nil
}

// WatchRetirementCancelled is a free log subscription operation binding the contract event 0xf231d3e7d8bc609267b18b61c55d6fb1652c2175b1e7b9300a5cf530dadbe618.
//
// Solidity: event RetirementCancelled(bytes32 indexed unitId, uint32 indexed orgId, address worker)
func (_SupplyChain *SupplyChainFilterer) WatchRetirementCancelled(opts *bind.WatchOpts, sink chan<- *SupplyChainRetirementCancelled, unitId [][32]byte, orgId []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "RetirementCancelled", unitIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SupplyChainRetirementCancelled)
				if err := _SupplyChain.contract.UnpackLog(event, "RetirementCancelled", log); err != nil {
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

// ParseRetirementCancelled is a log parse operation binding the contract event 0xf231d3e7d8bc609267b18b61c55d6fb1652c2175b1e7b9300a5cf530dadbe618.
//
// Solidity: event RetirementCancelled(bytes32 indexed unitId, uint32 indexed orgId, address worker)
func (_SupplyChain *SupplyChainFilterer) ParseRetirementCancelled(log types.Log) (*SupplyChainRetirementCancelled, error) {
	event := new(SupplyChainRetirementCancelled)
	if err := _SupplyChain.contract.UnpackLog(event, "RetirementCancelled", log); err != nil {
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
	UnitId     [32]byte
	OrgId      uint32
	Worker     common.Address
	ReasonHash [32]byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterRetirementRequested is a free log retrieval operation binding the contract event 0x46b8c4ab3369007939e57fea69ef5e69ecb80b47890e65579e734582da5a4867.
//
// Solidity: event RetirementRequested(bytes32 indexed unitId, uint32 indexed orgId, address worker, bytes32 reasonHash)
func (_SupplyChain *SupplyChainFilterer) FilterRetirementRequested(opts *bind.FilterOpts, unitId [][32]byte, orgId []uint32) (*SupplyChainRetirementRequestedIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "RetirementRequested", unitIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainRetirementRequestedIterator{contract: _SupplyChain.contract, event: "RetirementRequested", logs: logs, sub: sub}, nil
}

// WatchRetirementRequested is a free log subscription operation binding the contract event 0x46b8c4ab3369007939e57fea69ef5e69ecb80b47890e65579e734582da5a4867.
//
// Solidity: event RetirementRequested(bytes32 indexed unitId, uint32 indexed orgId, address worker, bytes32 reasonHash)
func (_SupplyChain *SupplyChainFilterer) WatchRetirementRequested(opts *bind.WatchOpts, sink chan<- *SupplyChainRetirementRequested, unitId [][32]byte, orgId []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "RetirementRequested", unitIdRule, orgIdRule)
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

// ParseRetirementRequested is a log parse operation binding the contract event 0x46b8c4ab3369007939e57fea69ef5e69ecb80b47890e65579e734582da5a4867.
//
// Solidity: event RetirementRequested(bytes32 indexed unitId, uint32 indexed orgId, address worker, bytes32 reasonHash)
func (_SupplyChain *SupplyChainFilterer) ParseRetirementRequested(log types.Log) (*SupplyChainRetirementRequested, error) {
	event := new(SupplyChainRetirementRequested)
	if err := _SupplyChain.contract.UnpackLog(event, "RetirementRequested", log); err != nil {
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
	LabId        uint32
	Worker       common.Address
	EvidenceHash [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUnitRetired is a free log retrieval operation binding the contract event 0x82af38f44aa5051effc656474c9a9b9863d68934ddb949bbd7cfccc76bd812e3.
//
// Solidity: event UnitRetired(bytes32 indexed unitId, uint32 indexed labId, address worker, bytes32 evidenceHash)
func (_SupplyChain *SupplyChainFilterer) FilterUnitRetired(opts *bind.FilterOpts, unitId [][32]byte, labId []uint32) (*SupplyChainUnitRetiredIterator, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var labIdRule []interface{}
	for _, labIdItem := range labId {
		labIdRule = append(labIdRule, labIdItem)
	}

	logs, sub, err := _SupplyChain.contract.FilterLogs(opts, "UnitRetired", unitIdRule, labIdRule)
	if err != nil {
		return nil, err
	}
	return &SupplyChainUnitRetiredIterator{contract: _SupplyChain.contract, event: "UnitRetired", logs: logs, sub: sub}, nil
}

// WatchUnitRetired is a free log subscription operation binding the contract event 0x82af38f44aa5051effc656474c9a9b9863d68934ddb949bbd7cfccc76bd812e3.
//
// Solidity: event UnitRetired(bytes32 indexed unitId, uint32 indexed labId, address worker, bytes32 evidenceHash)
func (_SupplyChain *SupplyChainFilterer) WatchUnitRetired(opts *bind.WatchOpts, sink chan<- *SupplyChainUnitRetired, unitId [][32]byte, labId []uint32) (event.Subscription, error) {

	var unitIdRule []interface{}
	for _, unitIdItem := range unitId {
		unitIdRule = append(unitIdRule, unitIdItem)
	}
	var labIdRule []interface{}
	for _, labIdItem := range labId {
		labIdRule = append(labIdRule, labIdItem)
	}

	logs, sub, err := _SupplyChain.contract.WatchLogs(opts, "UnitRetired", unitIdRule, labIdRule)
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

// ParseUnitRetired is a log parse operation binding the contract event 0x82af38f44aa5051effc656474c9a9b9863d68934ddb949bbd7cfccc76bd812e3.
//
// Solidity: event UnitRetired(bytes32 indexed unitId, uint32 indexed labId, address worker, bytes32 evidenceHash)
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
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"governance\",\"type\":\"address\"},{\"internalType\":\"contractMemberRegistry\",\"name\":\"registry_\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"periodLength_\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotRenounce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidParameter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotSupplyChain\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"bps\",\"type\":\"uint256\"}],\"name\":\"FacilityMultiplierSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"period\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"level\",\"type\":\"uint64\"}],\"name\":\"LevelChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"supplyChain\",\"type\":\"address\"}],\"name\":\"SupplyChainSet\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"CEILING_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"FLOOR_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"HEADROOM_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"STEP_BPS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"\",\"type\":\"uint8\"}],\"name\":\"facilityMultiplierBps\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"periodLength\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"recordDispense\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"doses\",\"type\":\"uint32\"}],\"name\":\"recordReceipt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"excess\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"usage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"registry\",\"outputs\":[{\"internalType\":\"contractMemberRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumMemberRegistry.Facility\",\"name\":\"facility\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"bps\",\"type\":\"uint256\"}],\"name\":\"setFacilityMultiplier\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"supplyChain_\",\"type\":\"address\"}],\"name\":\"setSupplyChain\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"pharmacyId\",\"type\":\"uint32\"}],\"name\":\"status\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"usage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expected\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"dispensed\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyChain\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60c060405234801561000f575f5ffd5b5060405161141438038061141483398101604081905261002e91610238565b826001600160a01b03811661005c57604051631e4fbdf760e01b81525f600482015260240160405180910390fd5b610065816100e5565b50806001600160401b03165f0361008f57604051630309cb8760e51b815260040160405180910390fd5b6001600160a01b0382166080526001600160401b03811660a0526100b66001612710610101565b6100c36002613a98610101565b6100d06003617530610101565b6100dd6004617530610101565b5050506102ca565b600180546001600160a01b03191690556100fe816101d5565b50565b5f8260048111156101145761011461028d565b1480610121575061271081105b806101375750610134612710600a6102a1565b81115b1561015557604051630309cb8760e51b815260040160405180910390fd5b8060035f84600481111561016b5761016b61028d565b600481111561017c5761017c61028d565b815260208101919091526040015f205581600481111561019e5761019e61028d565b6040518281527f021651556e971ce64ded6db82575aa56c4dc604da6bfc8dc93776d7aa9cabefa9060200160405180910390a25050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b6001600160a01b03811681146100fe575f5ffd5b5f5f5f6060848603121561024a575f5ffd5b835161025581610224565b602085015190935061026681610224565b60408501519092506001600160401b0381168114610282575f5ffd5b809150509250925092565b634e487b7160e01b5f52602160045260245ffd5b80820281158282048414176102c457634e487b7160e01b5f52601160045260245ffd5b92915050565b60805160a0516110ff6103155f395f81816102820152818161081401528181610848015281816108710152610c2101525f81816101a5015281816109090152610ba801526110ff5ff3fe608060405234801561000f575f5ffd5b5060043610610111575f3560e01c806388d84b661161009e578063b9f30afd1161006e578063b9f30afd1461026b578063c46f226e14610274578063d2ca21151461027d578063e30c3978146102bc578063f2fde38b146102cd575f5ffd5b806388d84b66146102165780638da5cb5b146102295780638f75a0ee14610239578063ad6d313714610258575f5ffd5b8063555ab26d116100e4578063555ab26d1461017d578063715018a61461019057806379ba5097146101985780637b103999146101a05780638174263b146101df575f5ffd5b806304871fe214610115578063348425e6146101315780634c15fd7c1461015f5780634c5ee5f414610168575b5f5ffd5b61011e613a9881565b6040519081526020015b60405180910390f35b61014461013f366004610ece565b6102e0565b60408051938452602084019290925290820152606001610128565b61011e6105dc81565b61017b610176366004610ece565b61041e565b005b61017b61018b366004610f0b565b6104a4565b61017b6104ba565b61017b6104db565b6101c77f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160a01b039091168152602001610128565b6101f26101ed366004610f35565b610524565b6040805193845260208401929092526001600160401b031690820152606001610128565b6002546101c7906001600160a01b031681565b5f546001600160a01b03166101c7565b61011e610247366004610f4e565b60036020525f908152604090205481565b61017b610266366004610f69565b610565565b61011e61138881565b61011e6103e881565b6102a47f000000000000000000000000000000000000000000000000000000000000000081565b6040516001600160401b039091168152602001610128565b6001546001600160a01b03166101c7565b61017b6102db366004610f69565b610612565b6002545f90819081906001600160a01b03163314610311576040516389206c0d60e01b815260040160405180910390fd5b5f61031b86610682565b805490915063ffffffff8616908290601190610348908490600160881b90046001600160401b0316610fa3565b82546001600160401b0391821661010093840a90810290830219909116179092556040805160c081018252855460ff81161515825292830484166020820152600160481b8304841691810191909152600160881b9091048216606082015260018401548083166080830152600160401b900490911660a08201526103cc9150610805565b81549093506103ec908790600160481b90046001600160401b03166108db565b91508183116103fb575f610414565b6104146104088385610fc2565b8663ffffffff166109c0565b9350509250925092565b6002546001600160a01b03163314610449576040516389206c0d60e01b815260040160405180910390fd5b8063ffffffff1661045983610682565b600101805460089061047c908490600160401b90046001600160401b0316610fa3565b92506101000a8154816001600160401b0302191690836001600160401b031602179055505050565b6104ac6109cf565b6104b682826109fd565b5050565b6104c26109cf565b6040516318bfd51360e31b815260040160405180910390fd5b60015433906001600160a01b031681146105185760405163118cdaa760e01b81526001600160a01b03821660048201526024015b60405180910390fd5b61052181610ad1565b50565b5f5f5f5f61053185610aea565b905061053c81610805565b6105538683604001516001600160401b03166108db565b60a09092015190969195509350915050565b61056d6109cf565b6002546001600160a01b0316156105975760405163a741a04560e01b815260040160405180910390fd5b6001600160a01b0381166105be57604051630309cb8760e51b815260040160405180910390fd5b600280546001600160a01b0319166001600160a01b0383169081179091556040519081527ffcd4a59d20f583acd2a724a6dda492d07e9e34a51860a094eb572417f27de7049060200160405180910390a150565b61061a6109cf565b600180546001600160a01b0383166001600160a01b0319909116811790915561064a5f546001600160a01b031690565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a350565b63ffffffff81165f908152600460205260408120906106a083610aea565b82546040820151919250600160481b90046001600160401b03908116911614610721578263ffffffff167fb411bca5ba27920c5d451ccb0f440c986e97b46d9f20cf9ada69af7a84f0799f826020015183604001516040516107189291906001600160401b0392831681529116602082015260400190565b60405180910390a25b63ffffffff929092165f90815260046020908152604091829020845181549286015193860151606087015168ffffffffffffffffff1990941691151568ffffffffffffffff001916919091176101006001600160401b03958616021778ffffffffffffffffffffffffffffffff0000000000000000001916600160481b9185169190910267ffffffffffffffff60881b191617600160881b9284169290920291909117815560808401516001909101805460a0909501519183166fffffffffffffffffffffffffffffffff1990951694909417600160401b91909216021790915590565b5f8061083a6001600160401b037f00000000000000000000000000000000000000000000000000000000000000001642610fe9565b61086d906001600160401b037f000000000000000000000000000000000000000000000000000000000000000016610fc2565b90507f00000000000000000000000000000000000000000000000000000000000000006001600160401b03168184608001516001600160401b03166108b29190610ffc565b6108bc9190611013565b83606001516001600160401b03166108d49190611026565b9392505050565b6040516340cf000d60e11b815263ffffffff831660048201525f906127109060039083906001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000169063819e001a90602401602060405180830381865afa15801561094e573d5f5f3e3d5ffd5b505050506040513d601f19601f820116820180604052508101906109729190611039565b600481111561098357610983611054565b600481111561099457610994611054565b81526020019081526020015f2054836109ad9190610ffc565b6109b79190611013565b90505b92915050565b5f8282188284100282186109b7565b5f546001600160a01b031633146109fb5760405163118cdaa760e01b815233600482015260240161050f565b565b5f826004811115610a1057610a10611054565b1480610a1d575061271081105b80610a335750610a30612710600a610ffc565b81115b15610a5157604051630309cb8760e51b815260040160405180910390fd5b8060035f846004811115610a6757610a67611054565b6004811115610a7857610a78611054565b815260208101919091526040015f2055816004811115610a9a57610a9a611054565b6040518281527f021651556e971ce64ded6db82575aa56c4dc604da6bfc8dc93776d7aa9cabefa9060200160405180910390a25050565b600180546001600160a01b031916905561052181610d9e565b6040805160c0810182525f80825260208201819052918101829052606081018290526080810182905260a08101919091525063ffffffff81165f818152600460208181526040808420815160c081018352815460ff81161515825261010081046001600160401b0390811695830195909552600160481b8104851682850152600160881b9004841660608201526001909101548084166080830152600160401b900490921660a0830152516304a2e02760e11b8152918201939093527f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031690630945c04e90602401602060405180830381865afa158015610bf5573d5f5f3e3d5ffd5b505050506040513d601f19601f82011682018060405250810190610c199190611068565b90505f610c467f00000000000000000000000000000000000000000000000000000000000000004261108e565b8351909150610c6e57600183526001600160401b039081166020840152166040820152919050565b5f836020015182610c7f91906110bb565b6001600160401b031690508015610d2b575f5b8181108015610ca15750600c81105b15610cf857610cd485604001516001600160401b03168660a001516001600160401b0316866001600160401b0316610ded565b6001600160401b031660408601525f60a0860152610cf1816110da565b9050610c92565b5080600114610d07575f610d0d565b83606001515b6001600160401b0390811660808601525f6060860152821660208501525b610d8784604001516001600160401b0316612710611388866001600160401b0316610d569190610ffc565b610d609190611013565b612710610d78613a986001600160401b038916610ffc565b610d829190611013565b610e8b565b6001600160401b0316604085015250919392505050565b5f80546001600160a01b038381166001600160a01b0319831681178455604051919092169283917f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e09190a35050565b5f80612710610dfe6105dc82611026565b610e089086610ffc565b610e129190611013565b9050610e5481612710610e276103e882610fc2565b610e319089610ffc565b610e3b9190611013565b612710610e4a6103e882611026565b610d78908a610ffc565b9050610e8281612710610e6961138887610ffc565b610e739190611013565b612710610d78613a9888610ffc565b95945050505050565b5f610e9f610e998585610ea7565b836109c0565b949350505050565b5f8282188284110282186109b7565b803563ffffffff81168114610ec9575f5ffd5b919050565b5f5f60408385031215610edf575f5ffd5b610ee883610eb6565b9150610ef660208401610eb6565b90509250929050565b60058110610521575f5ffd5b5f5f60408385031215610f1c575f5ffd5b8235610f2781610eff565b946020939093013593505050565b5f60208284031215610f45575f5ffd5b6109b782610eb6565b5f60208284031215610f5e575f5ffd5b81356108d481610eff565b5f60208284031215610f79575f5ffd5b81356001600160a01b03811681146108d4575f5ffd5b634e487b7160e01b5f52601160045260245ffd5b6001600160401b0381811683821601908111156109ba576109ba610f8f565b818103818111156109ba576109ba610f8f565b634e487b7160e01b5f52601260045260245ffd5b5f82610ff757610ff7610fd5565b500690565b80820281158282048414176109ba576109ba610f8f565b5f8261102157611021610fd5565b500490565b808201808211156109ba576109ba610f8f565b5f60208284031215611049575f5ffd5b81516108d481610eff565b634e487b7160e01b5f52602160045260245ffd5b5f60208284031215611078575f5ffd5b81516001600160401b03811681146108d4575f5ffd5b5f6001600160401b038316806110a6576110a6610fd5565b806001600160401b0384160491505092915050565b6001600160401b0382811682821603908111156109ba576109ba610f8f565b5f600182016110eb576110eb610f8f565b506001019056fea164736f6c6343000827000a",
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

// RecordDispense is a paid mutator transaction binding the contract method 0x4c5ee5f4.
//
// Solidity: function recordDispense(uint32 pharmacyId, uint32 doses) returns()
func (_VolumePolicy *VolumePolicyTransactor) RecordDispense(opts *bind.TransactOpts, pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "recordDispense", pharmacyId, doses)
}

// RecordDispense is a paid mutator transaction binding the contract method 0x4c5ee5f4.
//
// Solidity: function recordDispense(uint32 pharmacyId, uint32 doses) returns()
func (_VolumePolicy *VolumePolicySession) RecordDispense(pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordDispense(&_VolumePolicy.TransactOpts, pharmacyId, doses)
}

// RecordDispense is a paid mutator transaction binding the contract method 0x4c5ee5f4.
//
// Solidity: function recordDispense(uint32 pharmacyId, uint32 doses) returns()
func (_VolumePolicy *VolumePolicyTransactorSession) RecordDispense(pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordDispense(&_VolumePolicy.TransactOpts, pharmacyId, doses)
}

// RecordReceipt is a paid mutator transaction binding the contract method 0x348425e6.
//
// Solidity: function recordReceipt(uint32 pharmacyId, uint32 doses) returns(uint256 excess, uint256 usage, uint256 expected)
func (_VolumePolicy *VolumePolicyTransactor) RecordReceipt(opts *bind.TransactOpts, pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.contract.Transact(opts, "recordReceipt", pharmacyId, doses)
}

// RecordReceipt is a paid mutator transaction binding the contract method 0x348425e6.
//
// Solidity: function recordReceipt(uint32 pharmacyId, uint32 doses) returns(uint256 excess, uint256 usage, uint256 expected)
func (_VolumePolicy *VolumePolicySession) RecordReceipt(pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordReceipt(&_VolumePolicy.TransactOpts, pharmacyId, doses)
}

// RecordReceipt is a paid mutator transaction binding the contract method 0x348425e6.
//
// Solidity: function recordReceipt(uint32 pharmacyId, uint32 doses) returns(uint256 excess, uint256 usage, uint256 expected)
func (_VolumePolicy *VolumePolicyTransactorSession) RecordReceipt(pharmacyId uint32, doses uint32) (*types.Transaction, error) {
	return _VolumePolicy.Contract.RecordReceipt(&_VolumePolicy.TransactOpts, pharmacyId, doses)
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
