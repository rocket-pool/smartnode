package config

import (
	"fmt"

	"github.com/rivo/tview"
)

// Creates a text view for a line of navigation help
func newNavTextView(text string) *tview.TextView {
	textView := tview.NewTextView().
		SetDynamicColors(false).
		SetRegions(false).
		SetWrap(false)
	if _, err := fmt.Fprint(textView, text); err != nil {
		panic(fmt.Errorf("error writing nav string: %w", err))
	}
	return textView
}

// Creates a navigation footer with each line of help centered on its own row
func newNavFooter(lines ...string) *tview.Flex {
	navBar := tview.NewFlex().
		SetDirection(tview.FlexRow)
	for _, line := range lines {
		navBar.AddItem(tview.NewFlex().
			AddItem(tview.NewBox(), 0, 1, false).
			AddItem(newNavTextView(line), len(line), 1, false).
			AddItem(tview.NewBox(), 0, 1, false),
			1, 1, false)
	}
	return navBar
}
