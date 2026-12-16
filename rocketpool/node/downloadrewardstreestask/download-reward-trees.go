package downloadrewardstreestask

import (
	"fmt"
	"os"

	"github.com/rocket-pool/smartnode/rocketpool/task"
	"github.com/urfave/cli/v3"

	"github.com/fatih/color"

	log "github.com/rocket-pool/smartnode/shared/logger"
	"github.com/rocket-pool/smartnode/shared/services/config"
	rprewards "github.com/rocket-pool/smartnode/shared/services/rewards"
	"github.com/rocket-pool/smartnode/shared/services/state"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

// Manage download rewards trees task
type Task struct {
	task.Services
	task.Cooldown
}

var _ task.Task = (*Task)(nil)

// Create manage fee recipient task
const downloadRewardsTreesColor = color.FgGreen

var logger = log.NewColorLogger(downloadRewardsTreesColor)

func (d *Task) Init(_ *cli.Command) error {
	return nil
}

// Disabled reports whether the user opted out of downloading rewards files
func (d *Task) Disabled() bool {
	return d.Cfg.Smartnode.RewardsTreeMode.Value.(cfgtypes.RewardsMode) != cfgtypes.RewardsMode_Download
}

// Manage fee recipient
func (d *Task) Run(state *state.NetworkStateIndex) error {
	// Log
	logger.Println("Checking for new rewards tree files to download...")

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
			logger.Printlnf("You are missing the rewards tree file for interval %d.", i)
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
