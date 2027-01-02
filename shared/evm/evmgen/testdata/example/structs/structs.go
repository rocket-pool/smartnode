// Package structs has examples of everything that evm tags support
package structs

import (
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/shared/evm/evmgen/testdata/example/examplevalues"
	"github.com/rocket-pool/smartnode/shared/units"
)

//go:generate go run github.com/rocket-pool/smartnode/shared/evm/evmgen -dir .. -out ..
//go:generate go run github.com/rocket-pool/smartnode/shared/evm/evmgen -dir .. -out .. -structs .

type Status uint8

type Key [3]byte

// Results reads results of every type
type Results struct {
	BigInt     *big.Int                         `json:"bigInt" evm:"exampleValues.getNumber()"`
	Wei        units.Wei                        `evm:"exampleValues.getNumber()"`
	Eth        units.Eth                        `evm:"exampleValues.getNumber()"`
	Uint64     uint64                           `evm:"exampleValues.getNumber()"`
	Uint8      uint8                            `evm:"exampleValues.getNumber()"`
	Time       time.Time                        `evm:"exampleValues.getNumber()"`
	Duration   time.Duration                    `evm:"exampleValues.getNumber()"`
	Signed     *big.Int                         `evm:"exampleValues.getSigned()"`
	SignedWei  units.Wei                        `evm:"exampleValues.getSigned()"`
	AmountWei  units.Wei                        `evm:"exampleValues.getAmount()"`
	AmountEth  units.Eth                        `evm:"exampleValues.getAmount()"`
	AmountBig  *big.Int                         `evm:"exampleValues.getAmount()"`
	Flag       bool                             `evm:"exampleValues.getFlag()"`
	Text       string                           `evm:"exampleValues.getText()"`
	Data       []byte                           `evm:"exampleValues.getData()"`
	FixedData  Key                              `evm:"exampleValues.getData()"`
	NoData     Key                              `evm:"exampleValues.getNoData()"`
	Hash       common.Hash                      `evm:"exampleValues.getHash()"`
	RawHash    [32]byte                         `evm:"exampleValues.getHash()"`
	Status     Status                           `evm:"exampleValues.getStatus()"`
	Widened    uint64                           `evm:"exampleValues.getSmall()"`
	Point      examplevalues.ExampleValuesPoint `evm:"exampleValues.getPoint()"`
	Address    common.Address                   `evm:"exampleValues.getSender()"`
	unexported bool                             `evm:"exampleValues.getFlag()"`

	// Untagged fields are left alone
	Untagged string
}

// Unexported returns a field that tests can't access
func (r Results) Unexported() bool {
	return r.unexported
}

// Arguments passes arguments of every type
type Arguments struct {
	InText    string
	InBig     *big.Int
	InWei     units.Wei
	InUint64  uint64
	InUint8   uint8
	InInt64   int64
	InFlag    bool
	InHash    common.Hash
	InAddress common.Address

	LiteralText   string         `evm:"exampleValues.echoText('with, comma')"`
	LiteralNumber uint64         `evm:"exampleValues.echoNumber(7)"`
	LiteralSigned *big.Int       `evm:"exampleValues.echoSigned(-7)"`
	LiteralSmall  uint32         `evm:"exampleValues.echoSmall(7)"`
	LiteralFlag   bool           `evm:"exampleValues.echoFlag(true)"`
	FieldText     string         `evm:"exampleValues.echoText(InText)"`
	FieldBig      *big.Int       `evm:"exampleValues.echoNumber(InBig)"`
	FieldWei      units.Wei      `evm:"exampleValues.echoNumber(InWei)"`
	FieldUint64   uint64         `evm:"exampleValues.echoNumber(InUint64)"`
	FieldSigned   *big.Int       `evm:"exampleValues.echoSigned(InInt64)"`
	FieldWidened  uint32         `evm:"exampleValues.echoSmall(InUint8)"`
	FieldFlag     bool           `evm:"exampleValues.echoFlag(InFlag)"`
	FieldHash     common.Hash    `evm:"exampleValues.echoHash(InHash)"`
	FieldAddress  common.Address `evm:"exampleValues.echoAddress(InAddress)"`
	Multiple      uint64         `evm:"exampleValues.add(InUint64, 1)"`
	Overload      uint64         `evm:"exampleValues.PickAddress(InAddress)"`
	KeywordArg    uint64         `evm:"exampleValues.getType('four')"`
}

// Item reads from a contract with many deployments
type Item struct {
	Address common.Address
	Amount  *big.Int

	ID    uint64    `evm:"exampleItem@Address.getID()"`
	Share units.Wei `evm:"exampleItem@Address.getShare(Amount)"`
}

// Special can only be read from some items
type Special struct {
	Address common.Address
	Value   uint64 `evm:"exampleItem@Address.getSpecial()"`
}

// NotRead has no tags, so nothing is generated for it
type NotRead struct {
	Value uint64
}
