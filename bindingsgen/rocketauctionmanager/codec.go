// Code generated via abigen V2 - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rocketauctionmanager

import (
	"bytes"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = bytes.Equal
	_ = errors.New
	_ = big.NewInt
	_ = common.Big1
	_ = types.BloomLookup
	_ = abi.ConvertType
)

// RocketAuctionManagerMetaData contains all meta data concerning the RocketAuctionManager contract.
var RocketAuctionManagerMetaData = bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRocketStorageInterface\",\"name\":\"_rocketStorageAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"lotIndex\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"by\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"bidAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BidClaimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"lotIndex\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"by\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"bidAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"BidPlaced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"lotIndex\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"by\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"LotCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"lotIndex\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"by\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rplAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"time\",\"type\":\"uint256\"}],\"name\":\"RPLRecovered\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_lotIndex\",\"type\":\"uint256\"}],\"name\":\"claimBid\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"createLot\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllottedRPLBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_bidder\",\"type\":\"address\"}],\"name\":\"getLotAddressBidAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotClaimedRPLAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLotCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotCurrentPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotEndBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotExists\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotIsCleared\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_block\",\"type\":\"uint256\"}],\"name\":\"getLotPriceAtBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotPriceAtCurrentBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotPriceByTotalBids\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotRPLRecovered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotRemainingRPLAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotReservePrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotStartBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotStartPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotTotalBidAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getLotTotalRPLAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRemainingRPLBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalRPLBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_lotIndex\",\"type\":\"uint256\"}],\"name\":\"placeBid\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_lotIndex\",\"type\":\"uint256\"}],\"name\":\"recoverUnclaimedRPL\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	ID:  "RocketAuctionManager",
}

// RocketAuctionManager is an auto generated Go binding around an Ethereum contract.
type RocketAuctionManager struct {
	abi abi.ABI
}

// GetABI returns the ABI associated with this contract binding.
func (c *RocketAuctionManager) GetABI() abi.ABI {
	return c.abi
}

// NewRocketAuctionManager creates a new instance of RocketAuctionManager.
func NewRocketAuctionManager() *RocketAuctionManager {
	parsed, err := RocketAuctionManagerMetaData.ParseABI()
	if err != nil {
		panic(errors.New("invalid ABI: " + err.Error()))
	}
	return &RocketAuctionManager{abi: *parsed}
}

// Instance creates a wrapper for a deployed contract instance at the given address.
// Use this to create the instance object passed to abigen v2 library functions Call, Transact, etc.
func (c *RocketAuctionManager) Instance(backend bind.ContractBackend, addr common.Address) *bind.BoundContract {
	return bind.NewBoundContract(addr, c.abi, backend, backend, backend)
}

// PackConstructor is the Go binding used to pack the parameters required for
// contract deployment.
//
// Solidity: constructor(address _rocketStorageAddress) returns()
func (rocketAuctionManager *RocketAuctionManager) PackConstructor(_rocketStorageAddress common.Address) []byte {
	enc, err := rocketAuctionManager.abi.Pack("", _rocketStorageAddress)
	if err != nil {
		panic(err)
	}
	return enc
}

// PackClaimBid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x21113057.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function claimBid(uint256 _lotIndex) returns()
func (rocketAuctionManager *RocketAuctionManager) PackClaimBid(lotIndex *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("claimBid", lotIndex)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackClaimBid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x21113057.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function claimBid(uint256 _lotIndex) returns()
func (rocketAuctionManager *RocketAuctionManager) TryPackClaimBid(lotIndex *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("claimBid", lotIndex)
}

// PackCreateLot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d3d3538.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function createLot() returns()
func (rocketAuctionManager *RocketAuctionManager) PackCreateLot() []byte {
	enc, err := rocketAuctionManager.abi.Pack("createLot")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackCreateLot is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x1d3d3538.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function createLot() returns()
func (rocketAuctionManager *RocketAuctionManager) TryPackCreateLot() ([]byte, error) {
	return rocketAuctionManager.abi.Pack("createLot")
}

// PackGetAllottedRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc47e8088.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getAllottedRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetAllottedRPLBalance() []byte {
	enc, err := rocketAuctionManager.abi.Pack("getAllottedRPLBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetAllottedRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xc47e8088.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getAllottedRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetAllottedRPLBalance() ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getAllottedRPLBalance")
}

// UnpackGetAllottedRPLBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xc47e8088.
//
// Solidity: function getAllottedRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetAllottedRPLBalance(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getAllottedRPLBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotAddressBidAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b7052d4.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotAddressBidAmount(uint256 _index, address _bidder) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotAddressBidAmount(index *big.Int, bidder common.Address) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotAddressBidAmount", index, bidder)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotAddressBidAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b7052d4.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotAddressBidAmount(uint256 _index, address _bidder) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotAddressBidAmount(index *big.Int, bidder common.Address) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotAddressBidAmount", index, bidder)
}

// UnpackGetLotAddressBidAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8b7052d4.
//
// Solidity: function getLotAddressBidAmount(uint256 _index, address _bidder) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotAddressBidAmount(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotAddressBidAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotClaimedRPLAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8ce4764.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotClaimedRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotClaimedRPLAmount(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotClaimedRPLAmount", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotClaimedRPLAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf8ce4764.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotClaimedRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotClaimedRPLAmount(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotClaimedRPLAmount", index)
}

// UnpackGetLotClaimedRPLAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf8ce4764.
//
// Solidity: function getLotClaimedRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotClaimedRPLAmount(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotClaimedRPLAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e58d6a7.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotCount() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotCount() []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotCount")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotCount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5e58d6a7.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotCount() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotCount() ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotCount")
}

// UnpackGetLotCount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5e58d6a7.
//
// Solidity: function getLotCount() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotCount(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotCount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotCurrentPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f9becf6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotCurrentPrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotCurrentPrice(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotCurrentPrice", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotCurrentPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x7f9becf6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotCurrentPrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotCurrentPrice(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotCurrentPrice", index)
}

// UnpackGetLotCurrentPrice is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x7f9becf6.
//
// Solidity: function getLotCurrentPrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotCurrentPrice(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotCurrentPrice", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotEndBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa832bd17.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotEndBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotEndBlock(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotEndBlock", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotEndBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xa832bd17.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotEndBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotEndBlock(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotEndBlock", index)
}

// UnpackGetLotEndBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xa832bd17.
//
// Solidity: function getLotEndBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotEndBlock(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotEndBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotExists is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd994ecda.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotExists(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotExists(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotExists", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotExists is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xd994ecda.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotExists(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotExists(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotExists", index)
}

// UnpackGetLotExists is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xd994ecda.
//
// Solidity: function getLotExists(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotExists(data []byte) (bool, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotExists", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetLotIsCleared is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x710d3e46.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotIsCleared(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotIsCleared(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotIsCleared", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotIsCleared is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x710d3e46.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotIsCleared(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotIsCleared(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotIsCleared", index)
}

// UnpackGetLotIsCleared is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x710d3e46.
//
// Solidity: function getLotIsCleared(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotIsCleared(data []byte) (bool, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotIsCleared", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetLotPriceAtBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x149dc23c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotPriceAtBlock(uint256 _index, uint256 _block) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotPriceAtBlock(index *big.Int, block *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotPriceAtBlock", index, block)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotPriceAtBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x149dc23c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotPriceAtBlock(uint256 _index, uint256 _block) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotPriceAtBlock(index *big.Int, block *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotPriceAtBlock", index, block)
}

// UnpackGetLotPriceAtBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x149dc23c.
//
// Solidity: function getLotPriceAtBlock(uint256 _index, uint256 _block) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotPriceAtBlock(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotPriceAtBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotPriceAtCurrentBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5d2d5a85.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotPriceAtCurrentBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotPriceAtCurrentBlock(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotPriceAtCurrentBlock", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotPriceAtCurrentBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x5d2d5a85.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotPriceAtCurrentBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotPriceAtCurrentBlock(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotPriceAtCurrentBlock", index)
}

// UnpackGetLotPriceAtCurrentBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x5d2d5a85.
//
// Solidity: function getLotPriceAtCurrentBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotPriceAtCurrentBlock(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotPriceAtCurrentBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotPriceByTotalBids is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b9eb1a6.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotPriceByTotalBids(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotPriceByTotalBids(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotPriceByTotalBids", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotPriceByTotalBids is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8b9eb1a6.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotPriceByTotalBids(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotPriceByTotalBids(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotPriceByTotalBids", index)
}

// UnpackGetLotPriceByTotalBids is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8b9eb1a6.
//
// Solidity: function getLotPriceByTotalBids(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotPriceByTotalBids(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotPriceByTotalBids", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotRPLRecovered is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12cf1ede.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotRPLRecovered(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotRPLRecovered(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotRPLRecovered", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotRPLRecovered is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x12cf1ede.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotRPLRecovered(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotRPLRecovered(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotRPLRecovered", index)
}

// UnpackGetLotRPLRecovered is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x12cf1ede.
//
// Solidity: function getLotRPLRecovered(uint256 _index) view returns(bool)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotRPLRecovered(data []byte) (bool, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotRPLRecovered", data)
	if err != nil {
		return *new(bool), err
	}
	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	return out0, nil
}

// PackGetLotRemainingRPLAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x36983661.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotRemainingRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotRemainingRPLAmount(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotRemainingRPLAmount", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotRemainingRPLAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x36983661.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotRemainingRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotRemainingRPLAmount(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotRemainingRPLAmount", index)
}

// UnpackGetLotRemainingRPLAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x36983661.
//
// Solidity: function getLotRemainingRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotRemainingRPLAmount(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotRemainingRPLAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotReservePrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3cf7bcf.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotReservePrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotReservePrice(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotReservePrice", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotReservePrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xf3cf7bcf.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotReservePrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotReservePrice(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotReservePrice", index)
}

// UnpackGetLotReservePrice is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xf3cf7bcf.
//
// Solidity: function getLotReservePrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotReservePrice(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotReservePrice", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotStartBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0ed24f3b.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotStartBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotStartBlock(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotStartBlock", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotStartBlock is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x0ed24f3b.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotStartBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotStartBlock(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotStartBlock", index)
}

// UnpackGetLotStartBlock is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x0ed24f3b.
//
// Solidity: function getLotStartBlock(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotStartBlock(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotStartBlock", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotStartPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb00c4e75.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotStartPrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotStartPrice(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotStartPrice", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotStartPrice is the Go binding used to pack the parameters required for calling
// the contract method with ID 0xb00c4e75.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotStartPrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotStartPrice(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotStartPrice", index)
}

// UnpackGetLotStartPrice is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0xb00c4e75.
//
// Solidity: function getLotStartPrice(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotStartPrice(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotStartPrice", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotTotalBidAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e8f0042.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotTotalBidAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotTotalBidAmount(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotTotalBidAmount", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotTotalBidAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x4e8f0042.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotTotalBidAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotTotalBidAmount(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotTotalBidAmount", index)
}

// UnpackGetLotTotalBidAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x4e8f0042.
//
// Solidity: function getLotTotalBidAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotTotalBidAmount(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotTotalBidAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetLotTotalRPLAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46ee6b0e.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getLotTotalRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetLotTotalRPLAmount(index *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("getLotTotalRPLAmount", index)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetLotTotalRPLAmount is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x46ee6b0e.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getLotTotalRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetLotTotalRPLAmount(index *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getLotTotalRPLAmount", index)
}

// UnpackGetLotTotalRPLAmount is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x46ee6b0e.
//
// Solidity: function getLotTotalRPLAmount(uint256 _index) view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetLotTotalRPLAmount(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getLotTotalRPLAmount", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetRemainingRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74ea5f3c.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getRemainingRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetRemainingRPLBalance() []byte {
	enc, err := rocketAuctionManager.abi.Pack("getRemainingRPLBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetRemainingRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x74ea5f3c.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getRemainingRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetRemainingRPLBalance() ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getRemainingRPLBalance")
}

// UnpackGetRemainingRPLBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x74ea5f3c.
//
// Solidity: function getRemainingRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetRemainingRPLBalance(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getRemainingRPLBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackGetTotalRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8722e9f3.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function getTotalRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) PackGetTotalRPLBalance() []byte {
	enc, err := rocketAuctionManager.abi.Pack("getTotalRPLBalance")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackGetTotalRPLBalance is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x8722e9f3.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function getTotalRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) TryPackGetTotalRPLBalance() ([]byte, error) {
	return rocketAuctionManager.abi.Pack("getTotalRPLBalance")
}

// UnpackGetTotalRPLBalance is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x8722e9f3.
//
// Solidity: function getTotalRPLBalance() view returns(uint256)
func (rocketAuctionManager *RocketAuctionManager) UnpackGetTotalRPLBalance(data []byte) (*big.Int, error) {
	out, err := rocketAuctionManager.abi.Unpack("getTotalRPLBalance", data)
	if err != nil {
		return new(big.Int), err
	}
	out0 := abi.ConvertType(out[0], new(big.Int)).(*big.Int)
	return out0, nil
}

// PackPlaceBid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9979ef45.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function placeBid(uint256 _lotIndex) payable returns()
func (rocketAuctionManager *RocketAuctionManager) PackPlaceBid(lotIndex *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("placeBid", lotIndex)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackPlaceBid is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x9979ef45.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function placeBid(uint256 _lotIndex) payable returns()
func (rocketAuctionManager *RocketAuctionManager) TryPackPlaceBid(lotIndex *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("placeBid", lotIndex)
}

// PackRecoverUnclaimedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x767a6d2f.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function recoverUnclaimedRPL(uint256 _lotIndex) returns()
func (rocketAuctionManager *RocketAuctionManager) PackRecoverUnclaimedRPL(lotIndex *big.Int) []byte {
	enc, err := rocketAuctionManager.abi.Pack("recoverUnclaimedRPL", lotIndex)
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackRecoverUnclaimedRPL is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x767a6d2f.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function recoverUnclaimedRPL(uint256 _lotIndex) returns()
func (rocketAuctionManager *RocketAuctionManager) TryPackRecoverUnclaimedRPL(lotIndex *big.Int) ([]byte, error) {
	return rocketAuctionManager.abi.Pack("recoverUnclaimedRPL", lotIndex)
}

// PackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will panic if any
// invalid/nil inputs are passed.
//
// Solidity: function version() view returns(uint8)
func (rocketAuctionManager *RocketAuctionManager) PackVersion() []byte {
	enc, err := rocketAuctionManager.abi.Pack("version")
	if err != nil {
		panic(err)
	}
	return enc
}

// TryPackVersion is the Go binding used to pack the parameters required for calling
// the contract method with ID 0x54fd4d50.  This method will return an error
// if any inputs are invalid/nil.
//
// Solidity: function version() view returns(uint8)
func (rocketAuctionManager *RocketAuctionManager) TryPackVersion() ([]byte, error) {
	return rocketAuctionManager.abi.Pack("version")
}

// UnpackVersion is the Go binding that unpacks the parameters returned
// from invoking the contract method with ID 0x54fd4d50.
//
// Solidity: function version() view returns(uint8)
func (rocketAuctionManager *RocketAuctionManager) UnpackVersion(data []byte) (uint8, error) {
	out, err := rocketAuctionManager.abi.Unpack("version", data)
	if err != nil {
		return *new(uint8), err
	}
	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)
	return out0, nil
}

// RocketAuctionManagerBidClaimed represents a BidClaimed event raised by the RocketAuctionManager contract.
type RocketAuctionManagerBidClaimed struct {
	LotIndex  *big.Int
	By        common.Address
	BidAmount *big.Int
	RplAmount *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketAuctionManagerBidClaimedEventName = "BidClaimed"

// ContractEventName returns the user-defined event name.
func (RocketAuctionManagerBidClaimed) ContractEventName() string {
	return RocketAuctionManagerBidClaimedEventName
}

// UnpackBidClaimedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BidClaimed(uint256 indexed lotIndex, address indexed by, uint256 bidAmount, uint256 rplAmount, uint256 time)
func (rocketAuctionManager *RocketAuctionManager) UnpackBidClaimedEvent(log *types.Log) (*RocketAuctionManagerBidClaimed, error) {
	event := "BidClaimed"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketAuctionManager.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketAuctionManagerBidClaimed)
	if len(log.Data) > 0 {
		if err := rocketAuctionManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketAuctionManager.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketAuctionManagerBidPlaced represents a BidPlaced event raised by the RocketAuctionManager contract.
type RocketAuctionManagerBidPlaced struct {
	LotIndex  *big.Int
	By        common.Address
	BidAmount *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketAuctionManagerBidPlacedEventName = "BidPlaced"

// ContractEventName returns the user-defined event name.
func (RocketAuctionManagerBidPlaced) ContractEventName() string {
	return RocketAuctionManagerBidPlacedEventName
}

// UnpackBidPlacedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event BidPlaced(uint256 indexed lotIndex, address indexed by, uint256 bidAmount, uint256 time)
func (rocketAuctionManager *RocketAuctionManager) UnpackBidPlacedEvent(log *types.Log) (*RocketAuctionManagerBidPlaced, error) {
	event := "BidPlaced"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketAuctionManager.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketAuctionManagerBidPlaced)
	if len(log.Data) > 0 {
		if err := rocketAuctionManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketAuctionManager.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketAuctionManagerLotCreated represents a LotCreated event raised by the RocketAuctionManager contract.
type RocketAuctionManagerLotCreated struct {
	LotIndex  *big.Int
	By        common.Address
	RplAmount *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketAuctionManagerLotCreatedEventName = "LotCreated"

// ContractEventName returns the user-defined event name.
func (RocketAuctionManagerLotCreated) ContractEventName() string {
	return RocketAuctionManagerLotCreatedEventName
}

// UnpackLotCreatedEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event LotCreated(uint256 indexed lotIndex, address indexed by, uint256 rplAmount, uint256 time)
func (rocketAuctionManager *RocketAuctionManager) UnpackLotCreatedEvent(log *types.Log) (*RocketAuctionManagerLotCreated, error) {
	event := "LotCreated"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketAuctionManager.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketAuctionManagerLotCreated)
	if len(log.Data) > 0 {
		if err := rocketAuctionManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketAuctionManager.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}

// RocketAuctionManagerRPLRecovered represents a RPLRecovered event raised by the RocketAuctionManager contract.
type RocketAuctionManagerRPLRecovered struct {
	LotIndex  *big.Int
	By        common.Address
	RplAmount *big.Int
	Time      *big.Int
	Raw       *types.Log // Blockchain specific contextual infos
}

const RocketAuctionManagerRPLRecoveredEventName = "RPLRecovered"

// ContractEventName returns the user-defined event name.
func (RocketAuctionManagerRPLRecovered) ContractEventName() string {
	return RocketAuctionManagerRPLRecoveredEventName
}

// UnpackRPLRecoveredEvent is the Go binding that unpacks the event data emitted
// by contract.
//
// Solidity: event RPLRecovered(uint256 indexed lotIndex, address indexed by, uint256 rplAmount, uint256 time)
func (rocketAuctionManager *RocketAuctionManager) UnpackRPLRecoveredEvent(log *types.Log) (*RocketAuctionManagerRPLRecovered, error) {
	event := "RPLRecovered"
	if len(log.Topics) == 0 {
		return nil, bind.ErrNoEventSignature
	}
	if log.Topics[0] != rocketAuctionManager.abi.Events[event].ID {
		return nil, bind.ErrEventSignatureMismatch
	}
	out := new(RocketAuctionManagerRPLRecovered)
	if len(log.Data) > 0 {
		if err := rocketAuctionManager.abi.UnpackIntoInterface(out, event, log.Data); err != nil {
			return nil, err
		}
	}
	var indexed abi.Arguments
	for _, arg := range rocketAuctionManager.abi.Events[event].Inputs {
		if arg.Indexed {
			indexed = append(indexed, arg)
		}
	}
	if err := abi.ParseTopics(out, indexed, log.Topics[1:]); err != nil {
		return nil, err
	}
	out.Raw = log
	return out, nil
}
