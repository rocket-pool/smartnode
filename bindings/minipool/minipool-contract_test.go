package minipool

import (
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"github.com/rocket-pool/smartnode/bindings/rocketpool"
)

func TestNewMinipoolFromVersionConcurrent(t *testing.T) {
	rp := &rocketpool.RocketPool{}
	const workers = 16
	versions := []uint8{2, 3, 4}

	var wg sync.WaitGroup
	wg.Add(workers * len(versions))
	for i := range workers {
		addr := common.BigToAddress(common.Big1)
		addr[19] = byte(i + 1)

		for _, v := range versions {
			go func() {
				defer wg.Done()
				mp, err := NewMinipoolFromVersion(rp, addr, v, nil)
				if err != nil {
					t.Errorf("NewMinipoolFromVersion(v%d): %v", v, err)
					return
				}
				if _, err := mp.GetContract().ABI.Pack("getStatus"); err != nil {
					t.Errorf("v%d Pack: %v", v, err)
				}
			}()
		}
	}
	wg.Wait()
}
