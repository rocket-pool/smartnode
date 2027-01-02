package evm_test

import (
	"math/big"
	"testing"
	"time"

	"github.com/rocket-pool/smartnode/shared/evm"
)

func TestConversionRanges(t *testing.T) {
	power := func(bits uint) *big.Int { return new(big.Int).Lsh(big.NewInt(1), bits) }
	below := func(value *big.Int) *big.Int { return new(big.Int).Sub(value, big.NewInt(1)) }

	if got, err := evm.ToUint[uint64](below(power(64))); err != nil || got != 1<<64-1 {
		t.Errorf("got %d, %v", got, err)
	}
	if got, err := evm.ToUint[uint32](below(power(32))); err != nil || got != 1<<32-1 {
		t.Errorf("got %d, %v", got, err)
	}
	for _, value := range []*big.Int{big.NewInt(-1), power(64), power(255)} {
		if got, err := evm.ToUint[uint64](value); err == nil {
			t.Errorf("uint64: got %d for %s", got, value)
		}
	}
	if got, err := evm.ToUint[uint32](power(32)); err == nil {
		t.Errorf("uint32: got %d", got)
	}

	if got, err := evm.ToTime(big.NewInt(1700000000)); err != nil || !got.Equal(time.Unix(1700000000, 0)) {
		t.Errorf("got %s, %v", got, err)
	}
	if got, err := evm.ToTime(power(63)); err == nil {
		t.Errorf("time: got %s", got)
	}
	if got, err := evm.ToDuration(big.NewInt(3600)); err != nil || got != time.Hour {
		t.Errorf("got %s, %v", got, err)
	}
	if got, err := evm.ToDuration(power(40)); err == nil {
		t.Errorf("duration: got %s", got)
	}
}

func TestCopyBytes(t *testing.T) {
	var fixed [3]byte
	for _, length := range []int{1, 2, 4} {
		if err := evm.CopyBytes(fixed[:], make([]byte, length)); err == nil {
			t.Errorf("no error for %d bytes", length)
		}
	}
	if err := evm.CopyBytes(fixed[:], nil); err != nil || fixed != [3]byte{} {
		t.Errorf("got %v, %v", fixed, err)
	}
	if err := evm.CopyBytes(fixed[:], []byte{1, 2, 3}); err != nil || fixed != [3]byte{1, 2, 3} {
		t.Errorf("got %v, %v", fixed, err)
	}
}
