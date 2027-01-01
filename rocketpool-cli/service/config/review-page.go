package config

import (
	"fmt"
	"strings"

	"github.com/rocket-pool/smartnode/shared"
	"github.com/rocket-pool/smartnode/shared/services/config"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

// Create a page to review any changes
func newDockerReviewPage(md *MainDisplay, oldConfig *config.RocketPoolConfig, newConfig *config.RocketPoolConfig) *page {

	// Create the visual list for all of the changed settings
	changeBox := newReviewChangeBox().
		SetWordWrap(true)

	goBack := func() {
		md.setPage(md.settingsHome.homePage)
	}

	builder := strings.Builder{}
	errors := newConfig.Validate()
	if len(errors) > 0 {
		writeReviewErrors(&builder, errors)
		changeBox.SetText(builder.String())
		return newReviewPage(changeBox, nil, goBack)
	}

	// Get the map of changed settings by category
	changedSettings, totalAffectedContainers, changeNetworks := newConfig.GetChanges(oldConfig)

	if md.isUpdate {
		totalAffectedContainers[cfgtypes.ContainerID_Node] = true
		totalAffectedContainers[cfgtypes.ContainerID_Watchtower] = true

		if newConfig.ExecutionClientMode.Value.(cfgtypes.Mode) == cfgtypes.Mode_Local && newConfig.ExecutionClient.Value.(cfgtypes.ExecutionClient) != cfgtypes.ExecutionClient_Geth {
			totalAffectedContainers[cfgtypes.ContainerID_Eth1] = true
		}
		builder.WriteString("Updated to Smart Node v" + shared.RocketPoolVersion() + " (will affect several containers)\n\n")
	}

	writeChangedSettings(&builder, changedSettings)

	var containersToRestart []cfgtypes.ContainerID
	if builder.String() == "" {
		builder.WriteString("<No changes>")
	} else {
		builder.WriteString("The following containers must be restarted for these changes to take effect:")
		for container := range totalAffectedContainers {
			_, _ = fmt.Fprintf(&builder, "\n\t%v", container)
			containersToRestart = append(containersToRestart, container)
		}
	}
	changeBox.SetText(builder.String())

	save := func() {
		md.ShouldSave = true
		md.ContainersToRestart = containersToRestart
		if changeNetworks && !md.isNew {
			md.ChangeNetworks = true
		}
		md.app.Stop()
	}
	return newReviewPage(changeBox, save, goBack)

}
