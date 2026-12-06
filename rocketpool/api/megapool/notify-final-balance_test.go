package megapool

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestSignedTransactionHexPreservesSignature(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	chainID := big.NewInt(1)
	to := common.HexToAddress("0x1111111111111111111111111111111111111111")
	tx := types.NewTx(&types.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     7,
		GasTipCap: big.NewInt(1),
		GasFeeCap: big.NewInt(2),
		Gas:       21000,
		To:        &to,
		Value:     big.NewInt(0),
		Data:      []byte{0xab, 0xcd},
	})
	signed, err := types.SignTx(tx, types.NewLondonSigner(chainID), key)
	if err != nil {
		t.Fatal(err)
	}

	encoded, err := signedTransactionHex(signed)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := hexutil.Decode(encoded)
	if err != nil {
		t.Fatalf("encoded transaction %q: %v", encoded, err)
	}
	decoded := new(types.Transaction)
	if err := decoded.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	if decoded.Hash() != signed.Hash() {
		t.Fatalf("decoded hash %s, signed hash %s", decoded.Hash(), signed.Hash())
	}
	if decoded.ChainId().Cmp(chainID) != 0 || decoded.Nonce() != 7 || decoded.Gas() != 21000 {
		t.Fatalf("decoded transaction fields changed: chain %s nonce %d gas %d", decoded.ChainId(), decoded.Nonce(), decoded.Gas())
	}
}
