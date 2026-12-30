package queue

import (
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/rocket-pool/smartnode/bindings/deposit"
	"github.com/rocket-pool/smartnode/bindings/settings/protocol"
	"github.com/rocket-pool/smartnode/rocketpool/api/response"
	"github.com/rocket-pool/smartnode/rocketpool/api/snroute"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/types/api"
)

func getQueueDetails(c *cli.Command) (*api.GetQueueDetailsResponse, error) {

	// Get services
	if err := services.RequireNodeRegistered(c); err != nil {
		return nil, err
	}
	rp, err := services.GetRocketPool(c)
	if err != nil {
		return nil, err
	}

	// Response
	response := api.GetQueueDetailsResponse{}

	// Get data
	var wg errgroup.Group
	// Get the express ticket count

	//
	wg.Go(func() error {
		var err error
		response.ExpressLength, err = deposit.GetExpressQueueLength(rp, nil)
		return err
	})

	//
	wg.Go(func() error {
		var err error
		response.StandardLength, err = deposit.GetStandardQueueLength(rp, nil)
		return err
	})

	wg.Go(func() error {
		var err error
		response.TotalLength, err = deposit.GetTotalQueueLength(rp, nil)
		return err
	})

	wg.Go(func() error {
		var err error
		response.QueueIndex, err = deposit.GetQueueIndex(rp, nil)
		return err
	})

	wg.Go(func() error {
		var err error
		response.ExpressRate, err = protocol.GetExpressQueueRate(rp, nil)
		return err
	})

	// Wait for data
	if err := wg.Wait(); err != nil {
		return nil, err
	}
	return &response, nil

}

func getQueueDetailsHandler(ctx snroute.Context) {
	resp, err := getQueueDetails(ctx.Command())
	response.WriteResponse(ctx.Writer, resp, err)
}
