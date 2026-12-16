package downloadrewardstreestask

import (
	"fmt"
	"os"

	"github.com/rocket-pool/smartnode/rocketpool/task"

	"github.com/fatih/color"

	"github.com/moby/moby/client"
	"github.com/urfave/cli/v3"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rprewards "github.com/rocket-pool/smartnode/shared/services/rewards"
	"github.com/rocket-pool/smartnode/shared/services/state"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

// Manage download rewards trees task
type Task struct {
	c   *cli.Command
	log log.ColorLogger
	d   *client.Client

	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

// Create manage fee recipient task
const downloadRewardsTreesColor = color.FgGreen

func (d *Task) Init(c *cli.Command) error {
	logger := log.NewColorLogger(downloadRewardsTreesColor)

	// Get services
	s, err := task.LoadServices(c)
	if err != nil {
		return err
	}

	docker, err := services.GetDocker(c)
	if err != nil {
		return err
	}
	*d = Task{
		Services: s,
		c:        c,
		log:      logger,
		d:        docker,
	}
	return nil
}

// Manage fee recipient
func (d *Task) Run(state *state.NetworkStateIndex) error {

	// Wait for eth client to sync
	if err := services.WaitEthClientSynced(d.c, true); err != nil {
		return err
	}

	// Check if the user opted into downloading rewards files
	if d.Cfg.Smartnode.RewardsTreeMode.Value.(cfgtypes.RewardsMode) != cfgtypes.RewardsMode_Download {
		return nil
	}

	// Log
	d.log.Println("Checking for new rewards tree files to download...")

	// Get node account
	nodeAccount, err := d.Wallet.GetNodeAccount()
	if err != nil {
		return err
	}

	// Get the current interval
	currentIndex := state.NetworkDetails.RewardIndex

	// Check for missing intervals
	missingIntervals := []uint64{}
	for i := uint64(0); i < currentIndex; i++ {
		// Check if the tree file exists
		treeFilePath := d.Cfg.Smartnode.GetRewardsTreePath(i, true, config.RewardsExtensionJSON)
		_, err = os.Stat(treeFilePath)
		if os.IsNotExist(err) {
			d.log.Printlnf("You are missing the rewards tree file for interval %d.", i)
			missingIntervals = append(missingIntervals, i)
		} else if err != nil {
			return fmt.Errorf("error checking if rewards interval %d file exists: %w", i, err)
		}
	}

	if len(missingIntervals) == 0 {
		return nil
	}

	// Download missing intervals
	for _, missingInterval := range missingIntervals {
		fmt.Printf("Downloading interval %d file... ", missingInterval)
		intervalInfo, err := rprewards.GetIntervalInfo(d.RP, d.Cfg, nodeAccount.Address, missingInterval, nil)
		if err != nil {
			return fmt.Errorf("error getting interval %d info: %w", missingInterval, err)
		}
		err = intervalInfo.DownloadRewardsFile(d.Cfg, true)
		if err != nil {
			fmt.Println()
			return err
		}
		fmt.Println("done!")
	}

	return nil

}
