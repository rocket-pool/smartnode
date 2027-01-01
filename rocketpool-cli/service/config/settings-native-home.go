package config

const settingsNativeHomeID string = "settings-native-home"

// This is a container for the primary settings category selection home screen.
type settingsNativeHome struct {
	settingsHomeLayout

	smartnodePage *NativeSmartnodeConfigPage
	apiPage       *ApiConfigPage
	nativePage    *NativePage
	fallbackPage  *NativeFallbackConfigPage
	metricsPage   *NativeMetricsConfigPage
	alertingPage  *AlertingConfigPage
}

// Creates a new SettingsNativeHome instance and adds (and its subpages) it to the main display.
func newSettingsNativeHome(md *MainDisplay) *settingsNativeHome {

	// Create the page and return it
	home := &settingsNativeHome{
		settingsHomeLayout: settingsHomeLayout{
			md:       md,
			homePage: newPage(nil, settingsNativeHomeID, "Categories", "", nil),
		},
	}

	// Create the settings subpages
	home.smartnodePage = NewNativeSmartnodeConfigPage(home)
	home.apiPage = NewApiConfigPageForNative(home)
	home.nativePage = NewNativePage(home)
	home.fallbackPage = NewNativeFallbackConfigPage(home)
	home.metricsPage = NewNativeMetricsConfigPage(home)
	home.alertingPage = NewAlertingConfigPageForNative(home)
	categories := []*page{
		home.smartnodePage.page,
		home.apiPage.page,
		home.nativePage.page,
		home.fallbackPage.page,
		home.metricsPage.page,
		home.alertingPage.page,
	}

	home.createPages(
		categories,
		func(index int) {},
		func() { md.showReviewPage(newNativeReviewPage(md, md.PreviousConfig, md.Config)) },
		func() { md.dockerWizard.nativeWelcomeModal.show() },
	)
	return home

}

// Refreshes the settings on all of the config pages to match the config's values
func (home *settingsNativeHome) refresh() {
	/*
		if home.smartnodePage != nil {
			home.smartnodePage.layout.refresh()
		}*/

	if home.apiPage != nil {
		home.apiPage.handleLayoutChanged()
	}

	if home.nativePage != nil {
		home.nativePage.layout.refresh()
	}

	if home.fallbackPage != nil {
		home.fallbackPage.layout.refresh()
	}

	if home.metricsPage != nil {
		home.metricsPage.layout.refresh()
	}

	if home.alertingPage != nil {
		home.alertingPage.layout.refresh()
	}
}
