package megapool

import (
	"fmt"
	"strconv"

	"github.com/ethereum/go-ethereum/common/hexutil"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/megapool"
	"github.com/rocket-pool/smartnode/bindings/types"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

func canNotifyFinalBalance(c *cli.Command, validatorId uint32, withdrawalSlot uint64) (*api.CanNotifyFinalBalanceResponse, error) {

	// Get services
	if err := services.RequireNodeRegistered(c); err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.CanNotifyFinalBalanceResponse{}

	// Validate minipool owner
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Get the megapool address
	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, err
	}

	// Load the megapool
	mp, err := megapool.NewMegaPoolV1(rp, megapoolAddress, nil)
	if err != nil {
		return nil, err
	}
	validatorInfo, err := mp.GetValidatorInfoAndPubkey(validatorId, nil)
	if err != nil {
		return nil, err
	}

	// notifyFinalBalance reverts unless the validator is exiting and not yet exited
	if validatorInfo.Exited {
		response.AlreadyExited = true
		response.CanExit = false
		return &response, nil
	}
	if !validatorInfo.Exiting {
		response.InvalidStatus = true
		response.CanExit = false
		return &response, nil
	}

	validatorStatus, err := bc.GetValidatorStatus(types.ValidatorPubkey(validatorInfo.Pubkey), nil)
	if err != nil {
		return nil, fmt.Errorf("Error getting validator status from beacon chain: %w", err)
	}
	validatorIndex, err := strconv.ParseUint(validatorStatus.Index, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("Error parsing the validator index")
	}
	// If the slot was not provided, use the validator's withdrawable epoch supplied by the beacon client
	if withdrawalSlot == 0 {
		eth2Config, err := bc.GetEth2Config()
		if err != nil {
			return nil, err
		}
		withdrawalSlot = validatorStatus.WithdrawableEpoch * eth2Config.SlotsPerEpoch
	}

	opts, err := w.GetNodeAccountTransactor()
	if err != nil {
		return nil, err
	}

	proof, err := services.BuildMegapoolFinalBalanceProof(c, rp, withdrawalSlot, validatorIndex, types.ValidatorPubkey(validatorInfo.Pubkey))
	if err != nil {
		return nil, err
	}

	// Notify the validator exit
	gasLimits, err := services.EstimateMegapoolNotifyFinalBalanceGas(rp, megapoolAddress, validatorId, proof, opts)
	if err != nil {
		return nil, err
	}

	// Update & return response
	response.GasLimits = gasLimits
	response.CanExit = true
	return &response, nil

}

func notifyFinalBalance(c *cli.Command, validatorId uint32, withdrawalSlot uint64, noSend bool, t *snroute.TransactOpts) (*api.NotifyFinalBalanceResponse, error) {
	opts := t.Opts()
	opts.NoSend = noSend

	// Get services
	if err := services.RequireNodeRegistered(c); err != nil {
		return nil, err
	}
	if err := services.RequireBeaconClientSynced(c); err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}
	bc, err := services.GetBeaconClient(c)
	if err != nil {
		return nil, err
	}

	// Validate minipool owner
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Response
	response := api.NotifyFinalBalanceResponse{}

	// Get the megapool address
	megapoolAddress, err := megapool.GetMegapoolExpectedAddress(rp, nodeAccount.Address, nil)
	if err != nil {
		return nil, err
	}

	// Load the megapool
	mp, err := megapool.NewMegaPoolV1(rp, megapoolAddress, nil)
	if err != nil {
		return nil, err
	}

	// Get the validator pubkey
	validatorInfo, err := mp.GetValidatorInfoAndPubkey(validatorId, nil)
	if err != nil {
		return nil, err
	}

	validatorStatus, err := bc.GetValidatorStatus(types.ValidatorPubkey(validatorInfo.Pubkey), nil)
	if err != nil {
		return nil, fmt.Errorf("Error getting validator status from beacon chain: %w", err)
	}
	validatorIndex, err := strconv.ParseUint(validatorStatus.Index, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("Error parsing the validator index")
	}
	// If the slot was not provided, use the validator's withdrawable epoch supplied by the beacon client
	if withdrawalSlot == 0 {
		eth2Config, err := bc.GetEth2Config()
		if err != nil {
			return nil, err
		}
		withdrawalSlot = validatorStatus.WithdrawableEpoch * eth2Config.SlotsPerEpoch
	}

	proof, err := services.BuildMegapoolFinalBalanceProof(c, rp, withdrawalSlot, validatorIndex, types.ValidatorPubkey(validatorInfo.Pubkey))
	if err != nil {
		return nil, err
	}

	tx, err := services.NotifyMegapoolFinalBalance(rp, megapoolAddress, validatorId, proof, opts)
	if err != nil {
		return nil, err
	}
	response.TxHash = tx.Hash()
	if noSend {
		signedTx, err := signedTransactionHex(tx)
		if err != nil {
			return nil, err
		}
		response.SignedTx = signedTx
	}

	// Return response
	return &response, nil

}

func signedTransactionHex(tx *ethtypes.Transaction) (string, error) {
	raw, err := tx.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("error encoding signed transaction: %w", err)
	}
	return hexutil.Encode(raw), nil
}

func canNotifyFinalBalanceHandler(ctx snroute.Context) {
	validatorId, err := parseUint32(ctx.Request, "validatorId")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	slot, err := parseUint64(ctx.Request, "slot")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := canNotifyFinalBalance(ctx.Command(), validatorId, slot)
	response.WriteResponse(ctx.Writer, resp, err)
}

func notifyFinalBalanceHandler(ctx snroute.WriteContext) {
	validatorId, err := parseUint32(ctx.Request, "validatorId")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	slot, err := parseUint64(ctx.Request, "slot")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	noSend := ctx.Request.FormValue("noSend") == "true"
	resp, err := notifyFinalBalance(ctx.Command(), validatorId, slot, noSend, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}
