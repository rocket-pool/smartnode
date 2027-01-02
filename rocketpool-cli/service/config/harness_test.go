package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/rocket-pool/smartnode/shared/services/config"
)

const (
	testScreenWidth  = 120
	testScreenHeight = 40
)

// Runs the real tview application on a simulated terminal
type testTUI struct {
	t       *testing.T
	app     *tview.Application
	md      *MainDisplay // nil when only a modal is being tested
	screen  tcell.SimulationScreen
	synced  chan struct{}
	stopped chan struct{}
}

// A simulated terminal with a fixed size. The app initializes it, which resets it to 80x25.
type testScreen struct {
	tcell.SimulationScreen
}

func (screen *testScreen) Init() error {
	if err := screen.SimulationScreen.Init(); err != nil {
		return err
	}
	screen.SetSize(testScreenWidth, testScreenHeight)
	return nil
}

// Drops the event for the initial size, as it can arrive at any time and redraw the screen
func (screen *testScreen) PollEvent() tcell.Event {
	for {
		event := screen.SimulationScreen.PollEvent()
		if _, ok := event.(*tcell.EventResize); !ok {
			return event
		}
	}
}

type testTUIOptions struct {
	isNew    bool
	isUpdate bool
	isNative bool
	// Changes the config after the previous one has been copied from it
	change func(cfg *config.RocketPoolConfig)
}

// Opens the full config TUI
func startTestTUI(t *testing.T, opts testTUIOptions) *testTUI {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig("/rp", opts.isNative)
	if err != nil {
		t.Fatal(err)
	}
	cfg.EnableMevBoost.Value = false // The default config has no relays selected, so it isn't valid
	previous := cfg.CreateCopy()
	if opts.change != nil {
		opts.change(cfg)
	}
	app := tview.NewApplication()
	md := NewMainDisplay(app, previous, cfg, opts.isNew, opts.isUpdate, opts.isNative)
	tui := runTestApp(t, app)
	tui.md = md
	return tui
}

// Opens a single primitive. setup runs after it has been made the root, so it can set the focus.
func startTestPrimitive(t *testing.T, app *tview.Application, root tview.Primitive, setup func()) *testTUI {
	t.Helper()
	app.SetRoot(root, true)
	setup()
	return runTestApp(t, app)
}

func runTestApp(t *testing.T, app *tview.Application) *testTUI {
	t.Helper()
	screen := &testScreen{tcell.NewSimulationScreen("UTF-8")}
	tui := &testTUI{
		t:       t,
		app:     app,
		screen:  screen,
		synced:  make(chan struct{}),
		stopped: make(chan struct{}),
	}

	// Events are handled in order, so once this key arrives all of the earlier ones are done
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyF64 {
			tui.synced <- struct{}{}
			<-tui.synced
			return nil
		}
		return event
	})
	app.SetScreen(screen)
	go func() {
		defer close(tui.stopped)
		if err := app.Run(); err != nil {
			t.Errorf("app.Run: %v", err)
		}
	}()
	t.Cleanup(func() {
		app.Stop()
		<-tui.stopped
	})
	tui.sync(nil)
	return tui
}

// Waits for the pending events, then runs f while the event loop is paused.
// Returns false if the application has stopped.
func (tui *testTUI) sync(f func()) bool {
	tui.t.Helper()
	select {
	case <-tui.stopped:
		return false
	default:
	}
	tui.app.QueueEvent(tcell.NewEventKey(tcell.KeyF64, 0, tcell.ModNone))
	select {
	case <-tui.synced:
		if f != nil {
			f()
		}
		tui.synced <- struct{}{}
		return true
	case <-tui.stopped:
		return false
	case <-time.After(10 * time.Second):
		tui.t.Fatal("timed out waiting for the TUI")
		return false
	}
}

func (tui *testTUI) press(keys ...tcell.Key) {
	tui.t.Helper()
	for _, key := range keys {
		tui.app.QueueEvent(tcell.NewEventKey(key, 0, tcell.ModNone))
		if !tui.sync(nil) {
			return
		}
	}
}

// The app can handle a few more events after it has been told to stop
func (tui *testTUI) assertStops() {
	tui.t.Helper()
	select {
	case <-tui.stopped:
	case <-time.After(10 * time.Second):
		tui.t.Fatal("the app didn't stop")
	}
}

// Returns the text on the screen, and the runs of styles it was drawn with
func (tui *testTUI) snapshot() (text []string, styles []string) {
	tui.t.Helper()
	if !tui.sync(func() {
		cells, width, height := tui.screen.GetContents()
		for y := range height {
			var line strings.Builder
			var runs []string
			last, count := "", 0
			flush := func() {
				if count > 0 {
					runs = append(runs, fmt.Sprintf("%s*%d", last, count))
				}
			}
			for x := range width {
				cell := cells[y*width+x]
				if len(cell.Runes) == 0 {
					line.WriteRune(' ')
				} else {
					line.WriteString(string(cell.Runes))
				}
				fg, bg, attrs := cell.Style.Decompose()
				style := fmt.Sprintf("%s/%s/%d", colorName(fg), colorName(bg), attrs)
				if style != last {
					flush()
					last, count = style, 0
				}
				count++
			}
			flush()
			text = append(text, strings.TrimRight(line.String(), " "))
			styles = append(styles, strings.Join(runs, " "))
		}
	}) {
		tui.t.Fatal("the TUI has stopped")
	}
	return text, styles
}

// Color.String picks a random name for colors which have several
func colorName(color tcell.Color) string {
	if color == tcell.ColorDefault {
		return "default"
	}
	return fmt.Sprintf("#%06x", color.Hex())
}

func (tui *testTUI) text() string {
	tui.t.Helper()
	text, _ := tui.snapshot()
	return strings.Join(text, "\n")
}

func (tui *testTUI) assertShows(want ...string) {
	tui.t.Helper()
	text := tui.text()
	for _, w := range want {
		if !strings.Contains(text, w) {
			tui.t.Fatalf("expected the screen to contain %q, got:\n%s", w, text)
		}
	}
}

// Returns the text in the description box on the right of the screen, without its line breaks
func (tui *testTUI) description() string {
	tui.t.Helper()
	text, _ := tui.snapshot()
	var words []string
	for _, line := range text {
		if columns := strings.Split(line, "│"); len(columns) == 3 {
			words = append(words, strings.Fields(columns[1])...)
		}
	}
	return strings.Join(words, " ")
}

// Compares the screen to testdata/<name>.txt. Set UPDATE_GOLDEN=1 to rewrite it.
func (tui *testTUI) assertGolden(name string) {
	tui.t.Helper()
	text, styles := tui.snapshot()
	if tui.md != nil {
		// The title has the Smart Node version in it
		text[0] = "<title>"
		styles[0] = "<title>"
	}

	// Only list the styles when they change
	var out strings.Builder
	out.WriteString(strings.Join(text, "\n"))
	out.WriteString("\n\nStyles (foreground/background/attributes*columns):\n")
	for y, style := range styles {
		if y == 0 || style != styles[y-1] {
			_, _ = fmt.Fprintf(&out, "%d: %s\n", y, style)
		}
	}

	path := filepath.Join("testdata", name+".txt")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.MkdirAll("testdata", 0755); err != nil {
			tui.t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(out.String()), 0644); err != nil {
			tui.t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		tui.t.Fatal(err)
	}
	if out.String() != string(want) {
		tui.t.Errorf("the screen doesn't match %s, got:\n%s", path, out.String())
	}
}
