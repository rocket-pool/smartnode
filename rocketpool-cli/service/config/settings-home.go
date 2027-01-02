package config

const settingsHomeID string = "settings-home"

// This is a container for the primary settings category selection home screen.
type settingsHome struct {
	settingsHomeLayout

	smartnodePage *SmartnodeConfigPage
	apiPage       *ApiConfigPage
	ecPage        *ExecutionConfigPage
	fallbackPage  *FallbackConfigPage
	ccPage        *ConsensusConfigPage
	epbsPage      *EpbsPage
	metricsPage   *MetricsConfigPage
	alertingPage  *AlertingConfigPage
	addonsPage    *AddonsPage
}

// Creates a new SettingsHome instance and adds (and its subpages) it to the main display.
func newSettingsHome(md *MainDisplay) *settingsHome {

	// Create the page and return it
	home := &settingsHome{
		settingsHomeLayout: settingsHomeLayout{
			md:       md,
			homePage: newPage(nil, settingsHomeID, "Categories", "", nil),
		},
	}

	// Create the settings subpages
	home.smartnodePage = NewSmartnodeConfigPage(home)
	home.apiPage = NewApiConfigPage(home)
	home.ecPage = NewExecutionConfigPage(home)
	home.ccPage = NewConsensusConfigPage(home)
	home.fallbackPage = NewFallbackConfigPage(home)
	home.epbsPage = NewEpbsPage(home)
	home.metricsPage = NewMetricsConfigPage(home)
	home.alertingPage = NewAlertingConfigPage(home)
	home.addonsPage = NewAddonsPage(home)
	settingsSubpages := []settingsPage{
		home.smartnodePage,
		home.apiPage,
		home.ecPage,
		home.ccPage,
		home.fallbackPage,
		home.epbsPage,
		home.metricsPage,
		home.alertingPage,
		home.addonsPage,
	}

	categories := make([]*page, len(settingsSubpages))
	for i, subpage := range settingsSubpages {
		categories[i] = subpage.getPage()
	}
	home.createPages(
		categories,
		func(index int) { settingsSubpages[index].handleLayoutChanged() },
		func() { md.showReviewPage(newDockerReviewPage(md, md.PreviousConfig, md.Config)) },
		func() { md.dockerWizard.welcomeModal.show() },
	)
	return home

}

// Refreshes the settings on all of the config pages to match the config's values
func (home *settingsHome) refresh() {
	/*
		if home.smartnodePage != nil {
			home.smartnodePage.layout.refresh()
		}*/

	if home.apiPage != nil {
		home.apiPage.handleLayoutChanged()
	}

	if home.ecPage != nil {
		home.ecPage.handleLayoutChanged()
	}

	if home.ccPage != nil {
		home.ccPage.handleLayoutChanged()
	}

	if home.fallbackPage != nil {
		home.fallbackPage.layout.refresh()
	}

	if home.fallbackPage != nil {
		home.fallbackPage.layout.refresh()
	}

	if home.epbsPage != nil {
		home.epbsPage.handleLayoutChanged()
	}

	if home.metricsPage != nil {
		home.metricsPage.layout.refresh()
	}

	if home.alertingPage != nil {
		home.alertingPage.layout.refresh()
	}
}
