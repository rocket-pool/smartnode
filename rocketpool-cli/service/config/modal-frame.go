package config

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// The parts shared by the layouts that mimic a modal display: a bordered box with a title,
// some text, and the controls below it, along with a navigation footer
type modalFrame struct {
	borderGrid  *tview.Grid
	contentGrid *tview.Grid

	// Called when escape is pressed, if set
	back func()
}

// Creates the grids for the frame. extraHeight is the number of rows to add to the height
// of the text and controls.
func (frame *modalFrame) createFrame(title string, width int, text string, controls *tview.Grid, controlsHeight int, extraHeight int) {

	// Create the main text view
	textView := tview.NewTextView().
		SetText(text).
		SetTextAlign(tview.AlignCenter).
		SetWordWrap(true).
		SetTextColor(tview.Styles.PrimaryTextColor).
		SetDynamicColors(true)
	textView.SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	textView.SetBorderPadding(0, 0, 1, 1)

	// Row spacers with the correct background color
	spacer1 := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	spacer2 := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	spacer3 := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)

	// The main content grid
	contentGrid := tview.NewGrid().
		SetRows(1, 0, 1, controlsHeight, 1).
		AddItem(spacer1, 0, 0, 1, 1, 0, 0, false).
		AddItem(textView, 1, 0, 1, 1, 0, 0, false).
		AddItem(spacer2, 2, 0, 1, 1, 0, 0, false).
		AddItem(controls, 3, 0, 1, 1, 0, 0, true).
		AddItem(spacer3, 4, 0, 1, 1, 0, 0, false)
	contentGrid.
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor).
		SetBorder(true).
		SetTitle(" " + title + " ")
	controls.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape && frame.back != nil {
			frame.back()
			return nil
		}
		return event
	})

	// A grid with variable spaced borders that surrounds the fixed-size content grid
	borderGrid := tview.NewGrid().
		SetColumns(0, width, 0)
	borderGrid.AddItem(contentGrid, 1, 1, 1, 1, 0, 0, true)

	// Get the total content height, including spacers and borders
	lines := tview.WordWrap(text, width-4)
	textViewHeight := len(lines) + 4
	borderGrid.SetRows(0, textViewHeight+controlsHeight+extraHeight, 0, 2)

	// Create the nav footer
	navBar := newNavFooter(
		"Arrow keys: Navigate     Space/Enter: Select",
		"Esc: Go Back     Ctrl+C: Quit without Saving",
	)
	borderGrid.AddItem(navBar, 3, 1, 1, 1, 0, 0, true)

	frame.contentGrid = contentGrid
	frame.borderGrid = borderGrid

}
