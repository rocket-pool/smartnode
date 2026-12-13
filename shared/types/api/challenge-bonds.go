package api

import (
	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/transactions/gaslimit"
	"github.com/rocket-pool/smartnode/shared/units"
)

type CanSettleChallengeBondResponse struct {
	APIResponse
	Saturn2Deployed bool            `json:"saturn2Deployed"`
	CanSettle       bool            `json:"canSettle"`
	Reason          string          `json:"reason"`
	Proposer        common.Address  `json:"proposer"`
	Responder       common.Address  `json:"responder"`
	BondAmount      units.Wei       `json:"bondAmount"`
	EstimatedReward units.Wei       `json:"estimatedReward"`
	EstimatedBurn   units.Wei       `json:"estimatedBurn"`
	GasLimits       gaslimit.Limits `json:"gasLimits"`
}

type SettleChallengeBondResponse struct {
	APIResponse
	TxHash common.Hash `json:"txHash"`
}
