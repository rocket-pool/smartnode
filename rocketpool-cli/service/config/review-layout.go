package config

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

const reviewPageID string = "review-settings"

// Opens a page to review changes, replacing the one from any earlier review
func (md *MainDisplay) showReviewPage(page *page) {
	md.pages.AddPage(page.id, page.content, true, true)
	md.setPage(page)
}

// Creates the text view that lists the changes in a review
func newReviewChangeBox() *tview.TextView {
	changeBox := tview.NewTextView().
		SetDynamicColors(true)
	changeBox.SetBorder(true)
	changeBox.SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	changeBox.SetBorderPadding(0, 0, 1, 1)
	return changeBox
}

// Writes the errors that were found in a config
func writeReviewErrors(builder *strings.Builder, errors []string) {
	builder.WriteString("[orange]WARNING: Your configuration encountered errors. You must correct the following in order to save it:\n\n")
	for _, err := range errors {
		builder.WriteString(err + "\n\n")
	}
}

// Writes the settings that were changed, by category
func writeChangedSettings(builder *strings.Builder, changedSettings map[string][]cfgtypes.ChangedSetting) {
	for categoryName, changedSettingsList := range changedSettings {
		if len(changedSettingsList) > 0 {
			builder.WriteString(categoryName + "\n")
			for _, pair := range changedSettingsList {
				builder.WriteString("\t" + pair.Name + ": " + pair.OldValue + " => " + pair.NewValue + "\n")
			}
			builder.WriteString("\n")
		}
	}
}

// Creates the page for a review. There's no save button if save is nil.
func newReviewPage(changeBox *tview.TextView, save func(), goBack func()) *page {

	// Create the layout
	width := 86

	// Create the main text view
	descriptionText := "Please review your changes below.\nScroll through them using the arrow keys, and press Enter when you're ready to save them."
	lines := tview.WordWrap(descriptionText, width-4)
	textViewHeight := len(lines) + 1
	textView := tview.NewTextView().
		SetText(descriptionText).
		SetTextAlign(tview.AlignCenter).
		SetWordWrap(true).
		SetTextColor(tview.Styles.PrimaryTextColor)
	textView.SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	textView.SetBorderPadding(0, 0, 1, 1)

	buttonGrid := tview.NewFlex().
		SetDirection(tview.FlexColumn).
		AddItem(tview.NewBox().
			SetBackgroundColor(tview.Styles.ContrastBackgroundColor), 0, 1, false)
	if save != nil {
		// Create the save button
		saveButton := tview.NewButton("Save Settings")
		saveButton.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
			if event.Key() == tcell.KeyUp || event.Key() == tcell.KeyDown {
				changeBox.InputHandler()(event, nil)
				return nil
			}
			return event
		})
		// Save when selected
		saveButton.SetSelectedFunc(save)
		saveButton.SetBackgroundColorActivated(tcell.Color46)
		saveButton.SetLabelColorActivated(tcell.ColorBlack)

		buttonGrid.
			AddItem(saveButton, len(saveButton.GetLabel())+2, 0, true).
			AddItem(tview.NewBox().
				SetBackgroundColor(tview.Styles.ContrastBackgroundColor), 0, 1, false)
	}

	// Row spacers with the correct background color
	spacer1 := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	spacer2 := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	spacer3 := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	spacer4 := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	spacerL := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	spacerR := tview.NewBox().
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor)

	// The main content grid
	contentGrid := tview.NewGrid().
		SetRows(1, textViewHeight, 1, 0, 1, 1, 1).
		SetColumns(1, 0, 1).
		AddItem(spacer1, 0, 1, 1, 1, 0, 0, false).
		AddItem(textView, 1, 1, 1, 1, 0, 0, false).
		AddItem(spacer2, 2, 1, 1, 1, 0, 0, false).
		AddItem(changeBox, 3, 1, 1, 1, 0, 0, false).
		AddItem(spacer3, 4, 1, 1, 1, 0, 0, false).
		AddItem(buttonGrid, 5, 1, 1, 1, 0, 0, true).
		AddItem(spacer4, 6, 1, 1, 1, 0, 0, false).
		AddItem(spacerL, 0, 0, 7, 1, 0, 0, false).
		AddItem(spacerR, 0, 2, 7, 1, 0, 0, false)
	contentGrid.
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor).
		SetBorder(true).
		SetTitle(" Review Changes ")
	contentGrid.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			goBack()
			return nil
		default:
			return event
		}
	})

	// A grid with variable spaced borders that surrounds the fixed-size content grid
	borderGrid := tview.NewGrid().
		SetColumns(0, width, 0)
	borderGrid.AddItem(contentGrid, 1, 1, 1, 1, 0, 0, true)

	// Get the total content height, including spacers and borders
	borderGrid.SetRows(1, 0, 1, 1, 1)

	// Create the nav footer
	navBar := newNavFooter(
		"Arrow keys: Navigate     Space/Enter: Select",
		"Esc: Go Back     Ctrl+C: Quit without Saving",
	)
	borderGrid.AddItem(navBar, 3, 1, 1, 1, 0, 0, true)

	return newPage(nil, reviewPageID, "Review Settings", "", borderGrid)

}
