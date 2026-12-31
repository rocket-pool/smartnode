package state

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
	"github.com/rocket-pool/smartnode/bindings/utils/multicall"
)

const mockNodeManagerABI = `[
	{"name":"getNodeExists","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"bool"}]},
	{"name":"getNodeRegistrationTime","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeTimezoneLocation","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"string"}]},
	{"name":"getFeeDistributorInitialised","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"bool"}]},
	{"name":"getRewardNetwork","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getSmoothingPoolRegistrationState","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"bool"}]},
	{"name":"getSmoothingPoolRegistrationChanged","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]}
]`

const mockDistributorFactoryABI = `[
	{"name":"getProxyAddress","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"address"}]}
]`

const mockMinipoolManagerABI = `[
	{"name":"getNodeMinipoolCount","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]}
]`

const mockERC20ABI = `[
	{"name":"balanceOf","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]}
]`

const mockStorageABI = `[
	{"name":"getNodeWithdrawalAddress","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"address"}]},
	{"name":"getNodePendingWithdrawalAddress","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"address"}]}
]`

const mockNodeDepositABI = `[
	{"name":"getNodeDepositCredit","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]}
]`

const mockNodeStakingABI = `[
	{"name":"getNodeETHCollateralisationRatio","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeETHBorrowed","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeMegapoolETHBorrowed","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeMinipoolETHBorrowed","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeETHBonded","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeMegapoolETHBonded","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeMinipoolETHBonded","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeMegapoolStakedRPL","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeLegacyStakedRPL","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeUnstakingRPL","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]},
	{"name":"getNodeLockedRPL","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"uint256"}]}
]`

const mockMegapoolFactoryABI = `[
	{"name":"getExpectedAddress","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"address"}]},
	{"name":"getMegapoolDeployed","type":"function","inputs":[{"type":"address"}],"outputs":[{"type":"bool"}]}
]`

type nodeCallRecordingClient struct {
	rocketpool.ExecutionClient
	mcABI          abi.ABI
	nodeManagerABI abi.ABI
	calledMethods  []string
}

func (c *nodeCallRecordingClient) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	args, err := c.mcABI.Methods["tryAggregate"].Inputs.Unpack(msg.Data[4:])
	if err != nil {
		return nil, err
	}
	calls := args[1].([]struct {
		Target   common.Address `json:"target"`
		CallData []byte         `json:"callData"`
	})
	for _, call := range calls {
		if m, err := c.nodeManagerABI.MethodById(call.CallData); err == nil {
			c.calledMethods = append(c.calledMethods, m.RawName)
		}
	}
	return nil, context.Canceled
}

func mustParseContract(t *testing.T, rawABI string, addrHex string) *rocketpool.Contract {
	t.Helper()
	parsed, err := abi.JSON(strings.NewReader(rawABI))
	if err != nil {
		t.Fatalf("parse ABI: %v", err)
	}
	addr := common.HexToAddress(addrHex)
	return &rocketpool.Contract{Address: &addr, ABI: &parsed}
}

func TestAddNodeDetailsCalls_OmitsTimezoneLocation(t *testing.T) {
	mcABI, err := abi.JSON(strings.NewReader(multicall.MulticallABI))
	if err != nil {
		t.Fatalf("parse multicall ABI: %v", err)
	}

	nodeMgr := mustParseContract(t, mockNodeManagerABI, "0x0000000000000000000000000000000000000010")
	contracts := &NetworkContracts{
		RocketNodeManager:            nodeMgr,
		RocketNodeDistributorFactory: mustParseContract(t, mockDistributorFactoryABI, "0x0000000000000000000000000000000000000011"),
		RocketMinipoolManager:        mustParseContract(t, mockMinipoolManagerABI, "0x0000000000000000000000000000000000000012"),
		RocketTokenRETH:              mustParseContract(t, mockERC20ABI, "0x0000000000000000000000000000000000000013"),
		RocketTokenRPL:               mustParseContract(t, mockERC20ABI, "0x0000000000000000000000000000000000000014"),
		RocketTokenRPLFixedSupply:    mustParseContract(t, mockERC20ABI, "0x0000000000000000000000000000000000000015"),
		RocketStorage:                mustParseContract(t, mockStorageABI, "0x0000000000000000000000000000000000000016"),
		RocketNodeDeposit:            mustParseContract(t, mockNodeDepositABI, "0x0000000000000000000000000000000000000017"),
		RocketNodeStaking:            mustParseContract(t, mockNodeStakingABI, "0x0000000000000000000000000000000000000018"),
		RocketMegapoolFactory:        mustParseContract(t, mockMegapoolFactoryABI, "0x0000000000000000000000000000000000000019"),
	}

	client := &nodeCallRecordingClient{
		mcABI:          mcABI,
		nodeManagerABI: *nodeMgr.ABI,
	}
	mc, err := multicall.NewMultiCaller(client, common.HexToAddress("0x0000000000000000000000000000000000000020"))
	if err != nil {
		t.Fatalf("NewMultiCaller: %v", err)
	}

	var details NativeNodeDetails
	nodeAddr := common.HexToAddress("0x0000000000000000000000000000000000000099")
	if err := addNodeDetailsCalls(contracts, mc, &details, nodeAddr); err != nil {
		t.Fatalf("addNodeDetailsCalls: %v", err)
	}
	_, _ = mc.FlexibleCall(true, &bind.CallOpts{})

	if len(client.calledMethods) == 0 {
		t.Fatal("expected node manager calls to be recorded")
	}
	for _, method := range client.calledMethods {
		if method == "getNodeTimezoneLocation" {
			t.Fatal("addNodeDetailsCalls must not call getNodeTimezoneLocation")
		}
	}
}
