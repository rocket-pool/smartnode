package node

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/shopspring/decimal"
	"github.com/urfave/cli/v3"

	"github.com/rocket-pool/smartnode/bindings/erc20"
	"github.com/rocket-pool/smartnode/bindings/tokens"
	"github.com/rocket-pool/smartnode/bindings/transactions"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/units"

	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

func canNodeSend(c *cli.Command, amount decimal.Decimal, token string, to common.Address) (*api.CanNodeSendResponse, error) {

	// Get services
	if err := services.RequireNodeWallet(c); err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	ec, err := services.GetEthClient(c)
	if err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.CanNodeSendResponse{}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Get the sending opts
	opts, err := w.GetNodeAccountTransactor()
	if err != nil {
		return nil, err
	}

	// Get the well-known contracts
	rplContract, err := rp.GetContract("rocketTokenRPL", nil)
	if err != nil {
		return nil, fmt.Errorf("error getting RPL contract address: %w", err)
	}
	fsrplContract, err := rp.GetContract("rocketTokenRPLFixedSupply", nil)
	if err != nil {
		return nil, fmt.Errorf("error getting legacy RPL contract address: %w", err)
	}
	rethContract, err := rp.GetContract("rocketTokenRETH", nil)
	if err != nil {
		return nil, fmt.Errorf("error getting rETH contract address: %w", err)
	}

	// Error out if the recipient is one of the contract addresses
	if to == *rplContract.Address {
		return nil, fmt.Errorf("sending tokens to the RPL contract address is prohibited for safety")
	}
	if to == *fsrplContract.Address {
		return nil, fmt.Errorf("sending tokens to the legacy RPL contract address is prohibited for safety")
	}
	if to == *rethContract.Address {
		return nil, fmt.Errorf("sending tokens to the rETH contract address is prohibited for safety")
	}

	// Handle explicit token addresses
	if strings.HasPrefix(token, "0x") {
		tokenAddress := common.HexToAddress(token)

		if bytes.Equal(to.Bytes(), tokenAddress.Bytes()) {
			return nil, fmt.Errorf("sending tokens to the same address as the token is prohibited for safety")
		}

		// Error out if using one of the well-known ones
		if tokenAddress == *rplContract.Address {
			return nil, fmt.Errorf("sending RPL via the token address is prohibited for safety; please use 'rpl' as the token to send instead of its address")
		}
		if tokenAddress == *fsrplContract.Address {
			return nil, fmt.Errorf("sending legacy RPL via the token address is prohibited for safety; please use 'fsrpl' as the token to send instead of its address")
		}
		if tokenAddress == *rethContract.Address {
			return nil, fmt.Errorf("sending rETH via the token address is prohibited for safety; please use 'reth' as the token to send instead of its address")
		}

		// Create the ERC20 binding
		contract, err := erc20.NewErc20Contract(tokenAddress, ec, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating ERC20 contract binding: %w", err)
		}

		amountWei, err := units.TokenAmountFromDecimal(amount, contract.Decimals)
		if err != nil {
			return nil, fmt.Errorf("invalid amount %s for token %s: %w", amount, contract.Symbol, err)
		}
		response.TokenName = contract.Name
		response.TokenSymbol = contract.Symbol

		// Get the balance
		balance, err := contract.BalanceOf(nodeAccount.Address, nil)
		if err != nil {
			return nil, fmt.Errorf("error getting ERC20 balance: %w", err)
		}

		response.Balance = units.TokenAmountToDecimal(balance, contract.Decimals)
		response.InsufficientBalance = (amountWei.Cmp(balance) > 0)

		// Get the gas info
		gasLimits, err := contract.EstimateTransferGas(to, amountWei, opts)
		if err != nil {
			return nil, err
		}
		response.GasLimits = gasLimits
	} else {
		// Handle well-known token types; these all have 18 decimals
		amountWei, err := units.TokenAmountFromDecimal(amount, 18)
		if err != nil {
			return nil, fmt.Errorf("invalid amount %s: %w", amount, err)
		}
		var balanceWei units.Wei
		switch token {
		case "eth":

			// Check node ETH balance
			balanceWei, err = ec.BalanceAt(context.Background(), nodeAccount.Address, nil)
			if err != nil {
				return nil, err
			}
			response.InsufficientBalance = (amountWei.Cmp(balanceWei) > 0)
			gasLimits, err := transactions.EstimateSendTransactionGas(ec, to, nil, false, opts)
			if err != nil {
				return nil, err
			}
			response.GasLimits = gasLimits

		case "rpl":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			// Check node RPL balance
			balanceWei, err = tokens.GetRPLBalance(rp, nodeAccount.Address, nil)
			if err != nil {
				return nil, err
			}
			response.InsufficientBalance = (amountWei.Cmp(balanceWei) > 0)
			gasLimits, err := tokens.EstimateTransferRPLGas(rp, to, amountWei, opts)
			if err != nil {
				return nil, err
			}
			response.GasLimits = gasLimits

		case "fsrpl":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			// Check node fixed-supply RPL balance
			balanceWei, err = tokens.GetFixedSupplyRPLBalance(rp, nodeAccount.Address, nil)
			if err != nil {
				return nil, err
			}
			response.InsufficientBalance = (amountWei.Cmp(balanceWei) > 0)
			gasLimits, err := tokens.EstimateTransferFixedSupplyRPLGas(rp, to, amountWei, opts)
			if err != nil {
				return nil, err
			}
			response.GasLimits = gasLimits

		case "reth":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			// Check node rETH balance
			balanceWei, err = tokens.GetRETHBalance(rp, nodeAccount.Address, nil)
			if err != nil {
				return nil, err
			}
			response.InsufficientBalance = (amountWei.Cmp(balanceWei) > 0)
			gasLimits, err := tokens.EstimateTransferRETHGas(rp, to, amountWei, opts)
			if err != nil {
				return nil, err
			}
			response.GasLimits = gasLimits

		}
		response.Balance = units.TokenAmountToDecimal(balanceWei, 18)
	}

	// Update & return response
	response.CanSend = !response.InsufficientBalance
	return &response, nil

}

func nodeSend(c *cli.Command, amount decimal.Decimal, token string, to common.Address, t *snroute.TransactOpts) (*api.NodeSendResponse, error) {
	opts := t.Opts()

	// Get services
	if err := services.RequireNodeWallet(c); err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	ec, err := services.GetEthClient(c)
	if err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.NodeSendResponse{}

	// Handle explicit token addresses
	if strings.HasPrefix(token, "0x") {
		tokenAddress := common.HexToAddress(token)
		contract, err := erc20.NewErc20Contract(tokenAddress, ec, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating ERC20 contract binding: %w", err)
		}

		amountWei, err := units.TokenAmountFromDecimal(amount, contract.Decimals)
		if err != nil {
			return nil, fmt.Errorf("invalid amount %s for token %s: %w", amount, contract.Symbol, err)
		}

		tx, err := contract.Transfer(to, amountWei, opts)
		if err != nil {
			return nil, err
		}
		response.TxHash = tx.Hash()
	} else {
		// Well-known token types all have 18 decimals
		amountWei, err := units.TokenAmountFromDecimal(amount, 18)
		if err != nil {
			return nil, fmt.Errorf("invalid amount %s: %w", amount, err)
		}
		// Handle token type
		switch token {
		case "eth":

			// Transfer ETH
			opts.Value = amountWei.BigInt()
			hash, err := transactions.SendTransaction(ec, to, w.GetChainID(), nil, false, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash

		case "rpl":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			// Transfer RPL
			hash, err := tokens.TransferRPL(rp, to, amountWei, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash

		case "fsrpl":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			// Transfer fixed-supply RPL
			hash, err := tokens.TransferFixedSupplyRPL(rp, to, amountWei, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash

		case "reth":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			// Transfer rETH
			hash, err := tokens.TransferRETH(rp, to, amountWei, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash

		}
	}

	// Return response
	return &response, nil

}

// nodeSendAllTokens sends the entire on-chain balance of the specified token to
// the recipient, using the exact *big.Int balance to avoid float64 rounding
// errors that would cause "transfer amount exceeds balance" failures.
// ETH is not supported here; use nodeSend with a pre-computed amount instead.
func nodeSendAllTokens(c *cli.Command, token string, to common.Address, t *snroute.TransactOpts) (*api.NodeSendResponse, error) {
	opts := t.Opts()

	// Get services
	if err := services.RequireNodeWallet(c); err != nil {
		return nil, err
	}
	w, err := services.GetWallet(c)
	if err != nil {
		return nil, err
	}
	ec, err := services.GetEthClient(c)
	if err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.NodeSendResponse{}

	// Get node account
	nodeAccount, err := w.GetNodeAccount()
	if err != nil {
		return nil, err
	}

	// Handle explicit token addresses
	if strings.HasPrefix(token, "0x") {
		tokenAddress := common.HexToAddress(token)
		contract, err := erc20.NewErc20Contract(tokenAddress, ec, nil)
		if err != nil {
			return nil, fmt.Errorf("error creating ERC20 contract binding: %w", err)
		}

		balanceWei, err := contract.BalanceOf(nodeAccount.Address, nil)
		if err != nil {
			return nil, fmt.Errorf("error getting ERC20 balance: %w", err)
		}

		tx, err := contract.Transfer(to, balanceWei, opts)
		if err != nil {
			return nil, err
		}
		response.TxHash = tx.Hash()
	} else {
		switch token {
		case "rpl":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			balanceWei, err := tokens.GetRPLBalance(rp, nodeAccount.Address, nil)
			if err != nil {
				return nil, err
			}
			hash, err := tokens.TransferRPL(rp, to, balanceWei, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash

		case "fsrpl":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			balanceWei, err := tokens.GetFixedSupplyRPLBalance(rp, nodeAccount.Address, nil)
			if err != nil {
				return nil, err
			}
			hash, err := tokens.TransferFixedSupplyRPL(rp, to, balanceWei, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash

		case "reth":

			// Get RocketStorage
			if err := services.RequireRocketStorage(c); err != nil {
				return nil, err
			}
			balanceWei, err := tokens.GetRETHBalance(rp, nodeAccount.Address, nil)
			if err != nil {
				return nil, err
			}
			hash, err := tokens.TransferRETH(rp, to, balanceWei, opts)
			if err != nil {
				return nil, err
			}
			response.TxHash = hash

		default:
			return nil, fmt.Errorf("unsupported token '%s' for send-all; use 'eth' with an explicit amount", token)
		}
	}

	// Return response
	return &response, nil

}

func canSendHandler(ctx snroute.Context) {
	amount, err := parseNodeDecimal(ctx.Request, "amountRaw")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	token, to, err := parseSendParams(ctx.Request)
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := canNodeSend(ctx.Command(), amount, token, to)
	response.WriteResponse(ctx.Writer, resp, err)
}

func sendHandler(ctx snroute.WriteContext) {
	amount, err := parseNodeDecimal(ctx.Request, "amountRaw")
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	token, to, err := parseSendParams(ctx.Request)
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := nodeSend(ctx.Command(), amount, token, to, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}

func sendAllHandler(ctx snroute.WriteContext) {
	token, to, err := parseSendParams(ctx.Request)
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	opts, err := ctx.Transactor()
	if err != nil {
		response.WriteErrorResponse(ctx.Writer, err)
		return
	}
	resp, err := nodeSendAllTokens(ctx.Command(), token, to, opts)
	response.WriteResponse(ctx.Writer, resp, err)
}

// Read the token and recipient of a send. common.HexToAddress never fails: it
// pads or truncates malformed hex into some other address and turns a missing
// value into the zero address, so a bad request would send funds there.
func parseSendParams(r *http.Request) (string, common.Address, error) {
	token := r.FormValue("token")
	if strings.HasPrefix(token, "0x") && !common.IsHexAddress(token) {
		return "", common.Address{}, fmt.Errorf("invalid token address '%s': must be 0x followed by 40 hex characters", token)
	}
	rawTo := r.FormValue("to")
	if !common.IsHexAddress(rawTo) {
		return "", common.Address{}, fmt.Errorf("invalid recipient address '%s'", rawTo)
	}
	to := common.HexToAddress(rawTo)
	if to == (common.Address{}) {
		return "", common.Address{}, fmt.Errorf("sending to the zero address is prohibited for safety")
	}
	return token, to, nil
}
