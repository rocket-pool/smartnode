package megapool

import (
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
)

func TestNewMegaPoolConcurrent(t *testing.T) {
	rp := &rocketpool.RocketPool{}
	const workers = 16

	var wg sync.WaitGroup
	wg.Add(workers * 2)
	for i := range workers {
		addr := common.BigToAddress(common.Big1)
		addr[19] = byte(i + 1)

		go func() {
			defer wg.Done()
			mp, err := NewMegaPoolV1(rp, addr, nil)
			if err != nil {
				t.Errorf("NewMegaPoolV1: %v", err)
				return
			}
			if _, err := mp.GetContract().ABI.Pack("getValidatorInfoAndPubkey", uint32(0)); err != nil {
				t.Errorf("V1 Pack: %v", err)
			}
		}()

		go func() {
			defer wg.Done()
			mp, err := NewMegaPoolV2(rp, addr, nil)
			if err != nil {
				t.Errorf("NewMegaPoolV2: %v", err)
				return
			}
			if _, err := mp.GetContract().ABI.Pack("getValidatorInfoAndPubkey", uint32(0)); err != nil {
				t.Errorf("V2 Pack: %v", err)
			}
		}()
	}
	wg.Wait()
}
