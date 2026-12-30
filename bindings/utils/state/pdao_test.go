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

const mockProposalABI = `[
	{"name":"getProposer","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"address"}]},
	{"name":"getProposalBlock","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getMessage","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"string"}]},
	{"name":"getStart","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getPhase1End","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getPhase2End","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getExpires","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getCreated","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getVotingPowerRequired","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getVotingPowerFor","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getVotingPowerAgainst","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getVotingPowerAbstained","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getVotingPowerVeto","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getDestroyed","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"bool"}]},
	{"name":"getFinalised","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"bool"}]},
	{"name":"getExecuted","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"bool"}]},
	{"name":"getVetoed","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"bool"}]},
	{"name":"getProposalVetoQuorum","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getPayload","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"bytes"}]},
	{"name":"getState","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint8"}]}
]`

const mockVerifierABI = `[
	{"name":"getDefeatIndex","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getProposalBond","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getChallengeBond","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]},
	{"name":"getChallengePeriod","type":"function","inputs":[{"type":"uint256"}],"outputs":[{"type":"uint256"}]}
]`

type recordingClient struct {
	rocketpool.ExecutionClient
	mcABI       abi.ABI
	proposalABI abi.ABI
	calledNames []string
	calledIDs   []uint64
}

func (c *recordingClient) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	// Decode tryAggregate(bool, (address,bytes)[])
	args, err := c.mcABI.Methods["tryAggregate"].Inputs.Unpack(msg.Data[4:])
	if err != nil {
		return nil, err
	}
	calls := args[1].([]struct {
		Target   common.Address `json:"target"`
		CallData []byte         `json:"callData"`
	})
	for _, call := range calls {
		if m, err := c.proposalABI.MethodById(call.CallData); err == nil {
			c.calledNames = append(c.calledNames, m.RawName)
			if unpacked, err := m.Inputs.Unpack(call.CallData[4:]); err == nil && len(unpacked) == 1 {
				if id, ok := unpacked[0].(*big.Int); ok {
					c.calledIDs = append(c.calledIDs, id.Uint64())
				}
			}
		}
	}
	// Return a synthetic error so FlexibleCall returns after recording calls.
	return nil, context.Canceled
}

func TestAddProposalCalls_IncludeDynamicFieldsToggle(t *testing.T) {
	propABI, err := abi.JSON(strings.NewReader(mockProposalABI))
	if err != nil {
		t.Fatalf("parse proposal ABI: %v", err)
	}
	verABI, err := abi.JSON(strings.NewReader(mockVerifierABI))
	if err != nil {
		t.Fatalf("parse verifier ABI: %v", err)
	}
	mcABI, err := abi.JSON(strings.NewReader(multicall.MulticallABI))
	if err != nil {
		t.Fatalf("parse multicall ABI: %v", err)
	}

	propAddr := common.HexToAddress("0x0000000000000000000000000000000000000001")
	verAddr := common.HexToAddress("0x0000000000000000000000000000000000000002")
	contracts := &NetworkContracts{
		RocketDAOProtocolProposal: &rocketpool.Contract{Address: &propAddr, ABI: &propABI},
		RocketDAOProtocolVerifier: &rocketpool.Contract{Address: &verAddr, ABI: &verABI},
	}

	for _, tc := range []struct {
		name                 string
		includeDynamicFields bool
		wantDynamic          bool
	}{
		{name: "without dynamic fields", includeDynamicFields: false, wantDynamic: false},
		{name: "with dynamic fields", includeDynamicFields: true, wantDynamic: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &recordingClient{mcABI: mcABI, proposalABI: propABI}
			mc, err := multicall.NewMultiCaller(client, common.HexToAddress("0x0000000000000000000000000000000000000003"))
			if err != nil {
				t.Fatalf("NewMultiCaller: %v", err)
			}
			raw := protocolDaoProposalDetailsRaw{ID: 7}
			if err := addProposalCalls(contracts, mc, &raw, tc.includeDynamicFields); err != nil {
				t.Fatalf("addProposalCalls: %v", err)
			}
			_, _ = mc.FlexibleCall(true, &bind.CallOpts{})

			foundGetPayload := false
			foundGetMessage := false
			for _, name := range client.calledNames {
				if name == "getPayload" {
					foundGetPayload = true
				}
				if name == "getMessage" {
					foundGetMessage = true
				}
			}
			if foundGetPayload != tc.wantDynamic {
				t.Fatalf("found getPayload=%v, want %v", foundGetPayload, tc.wantDynamic)
			}
			if foundGetMessage != tc.wantDynamic {
				t.Fatalf("found getMessage=%v, want %v", foundGetMessage, tc.wantDynamic)
			}
		})
	}

	t.Run("GetProtocolDaoProposalDetails uses requested proposal ID", func(t *testing.T) {
		client := &recordingClient{mcABI: mcABI, proposalABI: propABI}
		mc, err := multicall.NewMultiCaller(client, common.HexToAddress("0x0000000000000000000000000000000000000003"))
		if err != nil {
			t.Fatalf("NewMultiCaller: %v", err)
		}
		contractsWithMC := &NetworkContracts{
			Multicaller:               mc,
			RocketDAOProtocolProposal: contracts.RocketDAOProtocolProposal,
			RocketDAOProtocolVerifier: contracts.RocketDAOProtocolVerifier,
		}
		_, _ = GetProtocolDaoProposalDetails(nil, contractsWithMC, 42)
		if len(client.calledIDs) == 0 {
			t.Fatal("expected multicall to record proposal calls")
		}
		for _, id := range client.calledIDs {
			if id != 42 {
				t.Fatalf("called proposal ID = %d, want 42", id)
			}
		}
	})
}
