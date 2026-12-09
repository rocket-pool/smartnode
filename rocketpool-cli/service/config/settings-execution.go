package config

import (
	"github.com/rocket-pool/smartnode/shared/services/config"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

// The page wrapper for the EC config
type ExecutionConfigPage struct {
	home            *settingsHome
	page            *page
	layout          *standardLayout
	masterConfig    *config.RocketPoolConfig
	ecModeDropdown  *parameterizedFormItem
	ecDropdown      *parameterizedFormItem
	ecCommonItems   []*parameterizedFormItem
	gethItems       []*parameterizedFormItem
	nethermindItems []*parameterizedFormItem
	besuItems       []*parameterizedFormItem
	rethItems       []*parameterizedFormItem
	erigonItems     []*parameterizedFormItem
	ethrexItems     []*parameterizedFormItem
	externalEcItems []*parameterizedFormItem
}

// Creates a new page for the Execution client settings
func NewExecutionConfigPage(home *settingsHome) *ExecutionConfigPage {

	configPage := &ExecutionConfigPage{
		home:         home,
		masterConfig: home.md.Config,
	}
	configPage.createContent()

	configPage.page = newPage(
		home.homePage,
		"settings-execution",
		"Execution Client (ETH1)",
		"Select this to choose your Execution client (formerly called \"ETH1 client\") and configure its settings.",
		configPage.layout.grid,
	)

	return configPage

}

// Get the underlying page
func (configPage *ExecutionConfigPage) getPage() *page {
	return configPage.page
}

// Creates the content for the Execution client settings page
func (configPage *ExecutionConfigPage) createContent() {

	// Create the layout
	configPage.layout = newStandardLayout()
	configPage.layout.createForm(&configPage.masterConfig.Smartnode.Network, "Execution Client (ETH1) Settings")
	configPage.layout.setupEscapeReturnHomeHandler(configPage.home.md, configPage.home.homePage)

	// Set up the form items
	configPage.ecModeDropdown = createParameterizedDropDown(&configPage.masterConfig.ExecutionClientMode, configPage.layout.descriptionBox)
	configPage.ecDropdown = createParameterizedDropDown(&configPage.masterConfig.ExecutionClient, configPage.layout.descriptionBox)
	configPage.ecCommonItems = createParameterizedFormItems(configPage.masterConfig.ExecutionCommon.GetParameters(), configPage.layout)
	configPage.gethItems = createParameterizedFormItems(configPage.masterConfig.Geth.GetParameters(), configPage.layout)
	configPage.nethermindItems = createParameterizedFormItems(configPage.masterConfig.Nethermind.GetParameters(), configPage.layout)
	configPage.besuItems = createParameterizedFormItems(configPage.masterConfig.Besu.GetParameters(), configPage.layout)
	configPage.rethItems = createParameterizedFormItems(configPage.masterConfig.Reth.GetParameters(), configPage.layout)
	configPage.erigonItems = createParameterizedFormItems(configPage.masterConfig.Erigon.GetParameters(), configPage.layout)
	configPage.ethrexItems = createParameterizedFormItems(configPage.masterConfig.Ethrex.GetParameters(), configPage.layout)
	configPage.externalEcItems = createParameterizedFormItems(configPage.masterConfig.ExternalExecution.GetParameters(), configPage.layout)

	// Map the parameters to the form items in the layout
	configPage.layout.mapParameterizedFormItems(configPage.ecModeDropdown, configPage.ecDropdown)
	configPage.layout.mapParameterizedFormItems(configPage.ecCommonItems...)
	configPage.layout.mapParameterizedFormItems(configPage.gethItems...)
	configPage.layout.mapParameterizedFormItems(configPage.nethermindItems...)
	configPage.layout.mapParameterizedFormItems(configPage.besuItems...)
	configPage.layout.mapParameterizedFormItems(configPage.rethItems...)
	configPage.layout.mapParameterizedFormItems(configPage.erigonItems...)
	configPage.layout.mapParameterizedFormItems(configPage.ethrexItems...)
	configPage.layout.mapParameterizedFormItems(configPage.externalEcItems...)

	// Set up the setting callbacks
	configPage.ecModeDropdown.item.(*DropDown).SetSelectedFunc(func(text string, index int) {
		if configPage.masterConfig.ExecutionClientMode.Value == configPage.masterConfig.ExecutionClientMode.Options[index].Value {
			return
		}
		configPage.masterConfig.ExecutionClientMode.Value = configPage.masterConfig.ExecutionClientMode.Options[index].Value
		configPage.masterConfig.ConsensusClientMode.Value = configPage.masterConfig.ConsensusClientMode.Options[index].Value
		configPage.handleEcModeChanged()
	})
	configPage.ecDropdown.item.(*DropDown).SetSelectedFunc(func(text string, index int) {
		if configPage.masterConfig.ExecutionClient.Value == configPage.masterConfig.ExecutionClient.Options[index].Value {
			return
		}
		configPage.masterConfig.ExecutionClient.Value = configPage.masterConfig.ExecutionClient.Options[index].Value
		configPage.handleLocalEcChanged()
	})

	// Do the initial draw
	configPage.handleEcModeChanged()

}

// Handle all of the form changes when the EC mode has changed
func (configPage *ExecutionConfigPage) handleEcModeChanged() {
	configPage.layout.form.Clear(true)
	configPage.layout.form.AddFormItem(configPage.ecModeDropdown.item)

	selectedMode := configPage.masterConfig.ExecutionClientMode.Value.(cfgtypes.Mode)
	switch selectedMode {
	case cfgtypes.Mode_Local:
		// Local (Docker mode)
		configPage.handleLocalEcChanged()

	case cfgtypes.Mode_External:
		// External (Hybrid mode)
		for _, param := range configPage.externalEcItems {
			configPage.layout.form.AddFormItem(param.item)
		}
		configPage.layout.refresh()
	}
}

// Handle all of the form changes when the EC has changed
func (configPage *ExecutionConfigPage) handleLocalEcChanged() {
	configPage.layout.form.Clear(true)
	configPage.layout.form.AddFormItem(configPage.ecModeDropdown.item)
	configPage.layout.form.AddFormItem(configPage.ecDropdown.item)
	selectedEc := configPage.masterConfig.ExecutionClient.Value.(cfgtypes.ExecutionClient)

	switch selectedEc {
	case cfgtypes.ExecutionClient_Geth:
		configPage.layout.addFormItemsWithCommonParams(configPage.ecCommonItems, configPage.gethItems, configPage.masterConfig.Geth.UnsupportedCommonParams)
	case cfgtypes.ExecutionClient_Nethermind:
		configPage.layout.addFormItemsWithCommonParams(configPage.ecCommonItems, configPage.nethermindItems, configPage.masterConfig.Nethermind.UnsupportedCommonParams)
	case cfgtypes.ExecutionClient_Besu:
		configPage.layout.addFormItemsWithCommonParams(configPage.ecCommonItems, configPage.besuItems, configPage.masterConfig.Besu.UnsupportedCommonParams)
	case cfgtypes.ExecutionClient_Reth:
		configPage.layout.addFormItemsWithCommonParams(configPage.ecCommonItems, configPage.rethItems, configPage.masterConfig.Reth.UnsupportedCommonParams)
	case cfgtypes.ExecutionClient_Erigon:
		configPage.layout.addFormItemsWithCommonParams(configPage.ecCommonItems, configPage.erigonItems, configPage.masterConfig.Erigon.UnsupportedCommonParams)
	case cfgtypes.ExecutionClient_Ethrex:
		configPage.layout.addFormItemsWithCommonParams(configPage.ecCommonItems, configPage.ethrexItems, configPage.masterConfig.Ethrex.UnsupportedCommonParams)
	}

	configPage.layout.refresh()
}

// Handle a bulk redraw request
func (configPage *ExecutionConfigPage) handleLayoutChanged() {
	configPage.handleEcModeChanged()
}
