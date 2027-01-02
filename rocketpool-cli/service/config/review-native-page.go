package config

import (
	"strings"

	"github.com/rocket-pool/smartnode/shared/services/config"
)

// Create a page to review any changes
func newNativeReviewPage(md *MainDisplay, oldConfig *config.RocketPoolConfig, newConfig *config.RocketPoolConfig) *page {

	// Create the visual list for all of the changed settings
	changeBox := newReviewChangeBox()

	builder := strings.Builder{}
	errors := newConfig.Validate()
	if len(errors) > 0 {
		writeReviewErrors(&builder, errors)
	} else {
		// Get the map of changed settings by category
		changedSettings, _, _ := newConfig.GetChanges(oldConfig)
		writeChangedSettings(&builder, changedSettings)

		if builder.String() == "" {
			builder.WriteString("<No changes>")
		}
	}
	changeBox.SetText(builder.String())

	save := func() {
		md.ShouldSave = true
		md.app.Stop()
	}
	goBack := func() {
		md.setPage(md.settingsNativeHome.homePage)
	}
	return newReviewPage(changeBox, save, goBack)

}
