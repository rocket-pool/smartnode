package config

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// A layout container that mimics a modal display with a series of textboxes and done/back buttons
type textBoxModalLayout struct {
	modalFrame

	// The parent application that owns this modal (for focus changes on vertical layouts)
	app *tview.Application

	width int

	controlGrid *tview.Grid
	done        func(text map[string]string)
	form        *Form

	firstTextbox *tview.InputField
	textboxes    map[string]*tview.InputField

	page *page
}

// Creates a new TextBoxModalLayout instance
func newTextBoxModalLayout(app *tview.Application, title string, width int, text string, labels []string, maxLengths []int, regexes []string) *textBoxModalLayout {

	layout := &textBoxModalLayout{
		app:       app,
		width:     width,
		textboxes: map[string]*tview.InputField{},
	}

	// Create the button grid
	height := layout.createControlGrid(labels, maxLengths, regexes)

	layout.createFrame(title, width, text, layout.controlGrid, height, 3)
	return layout

}

// Creates the grid for the layout's controls
func (layout *textBoxModalLayout) createControlGrid(labels []string, maxLengths []int, regexes []string) int {

	controlGrid := tview.NewGrid().
		SetRows(0).
		SetColumns(-1, -5, -1)
	controlGrid.SetBackgroundColor(tview.Styles.ContrastBackgroundColor)

	// Create the form for the controls
	form := NewForm().
		SetButtonsAlign(tview.AlignCenter).
		SetButtonBackgroundColor(tview.Styles.PrimitiveBackgroundColor).
		SetButtonTextColor(tview.Styles.PrimaryTextColor).
		SetFieldBackgroundColor(tcell.ColorBlack)
	form.
		SetBackgroundColor(tview.Styles.ContrastBackgroundColor).
		SetBorderPadding(0, 0, 0, 0)
	layout.form = form

	// Create the controls and add listeners
	for i := 0; i < len(labels); i++ {
		textbox := tview.NewInputField().
			SetLabel(labels[i])
		maxLength := maxLengths[i]
		textbox.SetAcceptanceFunc(func(textToCheck string, lastChar rune) bool {
			if maxLength > 0 {
				if len(textToCheck) > maxLength {
					return false
				}
			}
			// TODO: regex support
			return true
		})
		form.AddFormItem(textbox)
		layout.textboxes[labels[i]] = textbox

		if layout.firstTextbox == nil {
			layout.firstTextbox = textbox
		}
	}
	form.AddButton("Next", func() {
		if layout.done != nil {
			text := map[string]string{}
			for label, textbox := range layout.textboxes {
				text[label] = strings.TrimSpace(textbox.GetText())
			}
			layout.done(text)
		}
	}).
		SetButtonTextColor(tcell.ColorLightGray).
		SetButtonBackgroundActivatedColor(tcell.Color46).
		SetButtonTextActivatedColor(tcell.ColorBlack)

	// Create the columns, including the left and right spacers
	leftSpacer := tview.NewBox().SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	rightSpacer := tview.NewBox().SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	controlGrid.
		AddItem(leftSpacer, 0, 0, 1, 1, 0, 0, false).
		AddItem(form, 0, 1, 1, 1, 0, 0, true).
		AddItem(rightSpacer, 0, 2, 1, 1, 0, 0, false)
	layout.controlGrid = controlGrid

	return len(labels)*2 + 1
}

// Focuses the textbox
func (layout *textBoxModalLayout) focus() {
	layout.app.SetFocus(layout.firstTextbox)
	layout.form.SetFocus(0)
}
