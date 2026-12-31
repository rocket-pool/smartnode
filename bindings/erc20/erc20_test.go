package erc20

import (
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestGetErc20AbiConcurrent(t *testing.T) {
	const workers = 16

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		addr := common.BigToAddress(common.Big1)
		addr[19] = byte(i + 1)

		go func() {
			defer wg.Done()
			parsedAbi, err := getErc20Abi()
			if err != nil {
				t.Errorf("getErc20Abi: %v", err)
				return
			}
			if _, err := parsedAbi.Pack("balanceOf", addr); err != nil {
				t.Errorf("Pack: %v", err)
			}
		}()
	}
	wg.Wait()
}
