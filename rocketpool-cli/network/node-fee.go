package network

import (
	"fmt"

	"github.com/rocket-pool/smartnode/shared/services/rocketpool"
	"github.com/rocket-pool/smartnode/shared/units"
)

func getNodeFee() error {

	// Get RP client
	rp, err := rocketpool.NewClient().WithReady()
	if err != nil {
		return err
	}
	defer rp.Close()

	// Get node fee
	response, err := rp.NodeFee()
	if err != nil {
		return err
	}

	// Print & return
	fmt.Printf("The current network node commission rate is %f%%.\n", units.Percent(response.NodeFee.Decimal))
	fmt.Printf("Minimum node commission rate: %f%%\n", units.Percent(response.MinNodeFee.Decimal))
	fmt.Printf("Target node commission rate:  %f%%\n", units.Percent(response.TargetNodeFee.Decimal))
	fmt.Printf("Maximum node commission rate: %f%%\n", units.Percent(response.MaxNodeFee.Decimal))
	return nil

}
