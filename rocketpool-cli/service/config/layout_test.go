package config

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/rocket-pool/smartnode/shared"
	"github.com/rocket-pool/smartnode/shared/services/config"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

// Changes a setting that only affects one container, as they're listed in a random order
func changeOneSetting(cfg *config.RocketPoolConfig) {
	cfg.Grafana.Port.Value = uint16(3999)
}

// Makes the config fail validation
func makeInvalid(cfg *config.RocketPoolConfig) {
	cfg.ExecutionClientMode.Value = cfgtypes.Mode_Local
	cfg.ConsensusClientMode.Value = cfgtypes.Mode_External
}

func openReview(t *testing.T, opts testTUIOptions) *testTUI {
	t.Helper()
	tui := startTestTUI(t, opts)
	tui.press(tcell.KeyTab, tcell.KeyEnter)
	tui.assertShows("Navigation: Review Settings", " Review Changes ")
	return tui
}

func TestSettingsHome(t *testing.T) {
	tests := []struct {
		name   string
		native bool
	}{
		{"home-docker", false},
		{"home-native", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tui := startTestTUI(t, testTUIOptions{isNative: test.native})
			tui.assertShows("Navigation: Categories")
			tui.assertGolden(test.name)

			// The description follows the selection
			second := tui.md.settingsHome.apiPage.page
			if test.native {
				second = tui.md.settingsNativeHome.apiPage.page
			}
			want := strings.Join(strings.Fields(second.description), " ")
			if got := tui.description(); got == want {
				t.Errorf("%q is shown before its category is selected", got)
			}
			tui.press(tcell.KeyDown)
			if got := tui.description(); got != want {
				t.Errorf("got description %q, want %q", got, want)
			}

			// Tab goes between the list and the buttons, and the arrows between the buttons
			assertFocus := func(want tview.Primitive) {
				t.Helper()
				tui.sync(func() {
					if got := tui.app.GetFocus(); got != want {
						t.Errorf("wrong item has the focus: %T", got)
					}
				})
			}
			list, save, wizard := homeControls(tui.md, test.native)
			assertFocus(list)
			for _, tab := range []tcell.Key{tcell.KeyTab, tcell.KeyBacktab} {
				tui.press(tab)
				assertFocus(save)
				for _, arrow := range []tcell.Key{tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight} {
					tui.press(arrow)
					assertFocus(wizard)
					tui.press(arrow)
					assertFocus(save)
				}
				tui.press(tab)
				assertFocus(list)
				tui.press(tab, tcell.KeyRight, tab)
				assertFocus(list)
			}

			// Each mode has its own wizard
			tui.press(tcell.KeyTab, tcell.KeyRight, tcell.KeyEnter)
			tui.assertShows("Navigation: Config Wizard > ", "] Welcome")
			if got := strings.Contains(tui.text(), "Native mode"); got != test.native {
				t.Errorf("opened the Native mode wizard = %t, want %t", got, test.native)
			}
		})
	}
}

func homeControls(md *MainDisplay, native bool) (list, save, wizard tview.Primitive) {
	if native {
		home := md.settingsNativeHome
		return home.categoryList, home.saveButton, home.wizardButton
	}
	home := md.settingsHome
	return home.categoryList, home.saveButton, home.wizardButton
}

// Every category has to open its own page, and escape has to return from it
func TestSettingsHomeOpensEachCategory(t *testing.T) {
	tests := []struct {
		name   string
		native bool
		titles []string
	}{
		{"docker", false, []string{
			"Smart Node and TX Fees", "API", "Execution Client (ETH1)", "Consensus Client (ETH2)", "Fallback Clients",
			"ePBS", "Monitoring / Metrics", "Monitoring / Alerting", "Addons",
		}},
		{"native", true, []string{
			"Smart Node and TX Fees", "API", "Native Mode Settings", "Fallback Clients", "Monitoring / Metrics", "Monitoring / Alerting",
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tui := startTestTUI(t, testTUIOptions{isNative: test.native})
			for i, title := range test.titles {
				if i > 0 {
					tui.press(tcell.KeyDown)
				}
				tui.press(tcell.KeyEnter)
				tui.assertShows("Navigation: Categories > " + title)
				tui.press(tcell.KeyEsc)
				tui.assertShows("Navigation: Categories  ", "Select a Category")
			}
		})
	}
}

func TestReviewScreens(t *testing.T) {
	tests := []struct {
		name string
		opts testTUIOptions
	}{
		{"review-docker", testTUIOptions{change: changeOneSetting}},
		{"review-docker-unchanged", testTUIOptions{}},
		{"review-docker-invalid", testTUIOptions{change: makeInvalid}},
		{"review-native", testTUIOptions{isNative: true, change: changeOneSetting}},
		{"review-native-unchanged", testTUIOptions{isNative: true}},
		{"review-native-invalid", testTUIOptions{isNative: true, change: makeInvalid}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tui := openReview(t, test.opts)
			tui.assertGolden(test.name)
			tui.press(tcell.KeyEsc)
			tui.assertShows("Navigation: Categories  ")
			if tui.md.ShouldSave {
				t.Error("leaving the review saved the config")
			}

			// It can be opened again
			tui.press(tcell.KeyTab, tcell.KeyEnter)
			tui.assertGolden(test.name)
		})
	}
}

func TestReviewSave(t *testing.T) {
	changeNetwork := func(cfg *config.RocketPoolConfig) { cfg.ChangeNetwork("testnet") }
	tests := []struct {
		name           string
		opts           testTUIOptions
		save           bool
		containers     []cfgtypes.ContainerID // Must all be restarted
		noContainers   bool
		changeNetworks bool
	}{
		{"docker", testTUIOptions{change: changeOneSetting}, true, []cfgtypes.ContainerID{cfgtypes.ContainerID_Grafana}, false, false},
		{"docker unchanged", testTUIOptions{}, true, nil, true, false},
		{"docker invalid", testTUIOptions{change: makeInvalid}, false, nil, true, false},
		{"docker update", testTUIOptions{isUpdate: true}, true, []cfgtypes.ContainerID{cfgtypes.ContainerID_Node, cfgtypes.ContainerID_Watchtower}, false, false},
		{"docker network", testTUIOptions{change: changeNetwork}, true, []cfgtypes.ContainerID{cfgtypes.ContainerID_Node}, false, true},
		{"native", testTUIOptions{isNative: true, change: changeOneSetting}, true, nil, true, false},
		{"native network", testTUIOptions{isNative: true, change: changeNetwork}, true, nil, true, false},
		{"native update", testTUIOptions{isNative: true, isUpdate: true}, true, nil, true, false},
		// Unlike Docker mode, native mode can save a config that failed validation
		{"native invalid", testTUIOptions{isNative: true, change: makeInvalid}, true, nil, true, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tui := openReview(t, test.opts)
			tui.press(tcell.KeyEnter)
			if test.save {
				tui.assertStops()
			} else {
				tui.assertShows("Review Changes")
			}
			if tui.md.ShouldSave != test.save {
				t.Errorf("ShouldSave = %t, want %t", tui.md.ShouldSave, test.save)
			}
			if tui.md.ChangeNetworks != test.changeNetworks {
				t.Errorf("ChangeNetworks = %t, want %t", tui.md.ChangeNetworks, test.changeNetworks)
			}
			for _, container := range test.containers {
				if !slices.Contains(tui.md.ContainersToRestart, container) {
					t.Errorf("%s is missing from ContainersToRestart: %v", container, tui.md.ContainersToRestart)
				}
			}
			if test.noContainers && len(tui.md.ContainersToRestart) != 0 {
				t.Errorf("unexpected ContainersToRestart: %v", tui.md.ContainersToRestart)
			}
		})
	}
}

// The network of a new install isn't being changed from anything
func TestReviewNetworkOfNewInstall(t *testing.T) {
	tui := startTestTUI(t, testTUIOptions{isNew: true, change: func(cfg *config.RocketPoolConfig) {
		cfg.ChangeNetwork("testnet")
	}})
	tui.sync(func() {
		tui.md.setPage(tui.md.settingsHome.homePage)
		tui.app.SetFocus(tui.md.settingsHome.saveButton)
	})
	tui.press(tcell.KeyEnter)
	tui.assertShows("Review Changes")
	tui.press(tcell.KeyEnter)
	tui.assertStops()
	if !tui.md.ShouldSave || tui.md.ChangeNetworks {
		t.Errorf("ShouldSave = %t, ChangeNetworks = %t", tui.md.ShouldSave, tui.md.ChangeNetworks)
	}
}

func TestReviewUpdateMessage(t *testing.T) {
	message := "Updated to Smart Node v" + shared.RocketPoolVersion()
	openReview(t, testTUIOptions{isUpdate: true}).assertShows(message)
	openReview(t, testTUIOptions{isUpdate: true, isNative: true}).assertShows("<No changes>")
}

// The arrow keys scroll the list of changes while the save button has the focus
func TestReviewScrolls(t *testing.T) {
	for _, native := range []bool{false, true} {
		tui := openReview(t, testTUIOptions{isNative: native, change: func(cfg *config.RocketPoolConfig) {
			for _, param := range cfg.Alertmanager.GetParameters() {
				if value, ok := param.Value.(bool); ok {
					param.Value = !value
				}
			}
			cfg.Smartnode.ProjectName.Value = "changed"
		}})
		before := tui.text()
		tui.press(tcell.KeyDown, tcell.KeyDown)
		scrolled := tui.text()
		if before == scrolled {
			t.Errorf("native = %t: down didn't scroll:\n%s", native, before)
		}
		tui.press(tcell.KeyUp, tcell.KeyUp)
		if tui.text() != before {
			t.Errorf("native = %t: up didn't scroll back", native)
		}
	}
}

const testModalText = "This is some text which is long enough that it has to be wrapped onto a second line when it's put into the modal."

func TestChoiceModal(t *testing.T) {
	labels := []string{"One", "Number Two", "Three"}
	tests := []struct {
		name         string
		direction    int
		descriptions []string
	}{
		{"modal-choice-horizontal", DirectionalModalHorizontal, nil},
		{"modal-choice-vertical", DirectionalModalVertical, nil},
		{"modal-choice-described", DirectionalModalVertical, []string{"First description", "Second description", "Third description"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := tview.NewApplication()
			modal := newChoiceModalLayout(app, "Test Title", 70, testModalText, labels, test.descriptions, test.direction)
			var done []int
			modal.done = func(index int, _ string) { done = append(done, index) }
			tui := startTestPrimitive(t, app, modal.borderGrid, func() { modal.focus(0) })
			tui.assertGolden(test.name)
			tui.press(tcell.KeyEnter, tcell.KeyDown, tcell.KeyEnter, tcell.KeyDown, tcell.KeyEnter, tcell.KeyDown, tcell.KeyEnter, tcell.KeyUp, tcell.KeyEnter)
			if want := []int{0, 1, 2, 0, 2}; !reflect.DeepEqual(done, want) {
				t.Errorf("selected %v, want %v", done, want)
			}
			assertModalBack(tui, func(back func()) { modal.back = back })
		})
	}
}

func TestCheckBoxModal(t *testing.T) {
	app := tview.NewApplication()
	modal := newCheckBoxModalLayout(app, "Test Title", 90, testModalText)
	modal.generateCheckboxes([]string{"One", "Two"}, []string{"First description", "Second description"}, []bool{true, false})
	var done map[string]bool
	modal.done = func(settings map[string]bool) { done = settings }
	tui := startTestPrimitive(t, app, modal.borderGrid, modal.focus)
	tui.assertGolden("modal-checkbox")
	tui.press(tcell.KeyEnter, tcell.KeyDown)
	tui.assertShows("Second description")
	tui.press(tcell.KeyEnter, tcell.KeyDown, tcell.KeyEnter)
	if want := map[string]bool{"One": false, "Two": true}; !maps.Equal(done, want) {
		t.Errorf("got %v, want %v", done, want)
	}
	assertModalBack(tui, func(back func()) { modal.back = back })
}

func TestTextBoxModal(t *testing.T) {
	app := tview.NewApplication()
	modal := newTextBoxModalLayout(app, "Test Title", 70, testModalText, []string{"One", "Two"}, []int{3, 0}, []string{"", ""})
	var done map[string]string
	modal.done = func(text map[string]string) { done = text }
	tui := startTestPrimitive(t, app, modal.borderGrid, modal.focus)
	tui.assertGolden("modal-textbox")
	for _, r := range "abcd" {
		tui.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
	tui.press(tcell.KeyTab)
	for _, r := range " efgh " {
		tui.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
	tui.press(tcell.KeyTab, tcell.KeyEnter)
	if want := map[string]string{"One": "abc", "Two": "efgh"}; !maps.Equal(done, want) {
		t.Errorf("got %v, want %v", done, want)
	}
	assertModalBack(tui, func(back func()) { modal.back = back })
}

// The wizard sets back after creating the modal, and not every modal has one
func assertModalBack(tui *testTUI, setBack func(func())) {
	tui.t.Helper()
	tui.press(tcell.KeyEsc)
	calls := 0
	tui.sync(func() { setBack(func() { calls++ }) })
	tui.press(tcell.KeyEsc)
	if calls != 1 {
		tui.t.Errorf("back was called %d times, want 1", calls)
	}
}
