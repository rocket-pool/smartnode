package rocketpool

import (
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestGetRocketVersionContractConcurrent(t *testing.T) {
	rp := &RocketPool{}
	const workers = 16

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		addr := common.BigToAddress(common.Big1)
		addr[19] = byte(i + 1)

		go func() {
			defer wg.Done()
			contract, err := GetRocketVersionContractForAddress(rp, addr)
			if err != nil {
				t.Errorf("GetRocketVersionContractForAddress: %v", err)
				return
			}
			if _, err := contract.ABI.Pack("version"); err != nil {
				t.Errorf("Pack: %v", err)
			}
		}()
	}
	wg.Wait()
}
