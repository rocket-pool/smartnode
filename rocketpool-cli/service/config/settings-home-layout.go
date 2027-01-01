package config

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// The parts shared by the Docker and Native mode home screens: a list of settings categories,
// and a footer with buttons to review the changes or open the wizard
type settingsHomeLayout struct {
	homePage     *page
	saveButton   *tview.Button
	wizardButton *tview.Button
	categoryList *tview.List
	md           *MainDisplay
}

// Adds the home page and the page of each category to the main display.
// selected is called with the index of a category when it's opened.
func (home *settingsHomeLayout) createPages(categories []*page, selected func(index int), review func(), wizard func()) {

	// Add the subpages to the main display
	for _, category := range categories {
		home.md.pages.AddPage(category.id, category.content, true, false)
	}

	layout := newStandardLayout()

	// Create the category list
	categoryList := tview.NewList().
		SetChangedFunc(func(index int, mainText, secondaryText string, shortcut rune) {
			layout.descriptionBox.SetText(categories[index].description)
		})
	categoryList.SetBackgroundColor(tview.Styles.ContrastBackgroundColor)
	categoryList.SetBorderPadding(0, 0, 1, 1)
	home.categoryList = categoryList

	// Set tab to switch to the save and quit buttons
	categoryList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab || event.Key() == tcell.KeyBacktab {
			home.md.app.SetFocus(home.saveButton)
			return nil
		}
		return event
	})

	// Add all of the subpages to the list
	for _, category := range categories {
		categoryList.AddItem(category.title, "", 0, nil)
	}
	categoryList.SetSelectedFunc(func(i int, s1, s2 string, r rune) {
		selected(i)
		home.md.setPage(categories[i])
	})

	// Make it the content of the layout and set the default description text
	layout.setContent(categoryList, categoryList.Box, "Select a Category")
	layout.descriptionBox.SetText(categories[0].description)

	// Make the footer
	footer, height := home.createFooter(review, wizard)
	layout.setFooter(footer, height)

	// Set the home page's content to be the standard layout's grid
	home.homePage.content = layout.grid
	home.md.pages.AddPage(home.homePage.id, home.homePage.content, true, false)

}

// Create the footer, including the nav bar and the save / wizard buttons
func (home *settingsHomeLayout) createFooter(review func(), wizard func()) (tview.Primitive, int) {

	home.saveButton = tview.NewButton("Review Changes and Save")
	home.wizardButton = tview.NewButton("Open the Config Wizard")
	home.setupButton(home.saveButton, home.wizardButton, review)
	home.setupButton(home.wizardButton, home.saveButton, wizard)

	// Create overall layout for the footer
	buttonBar := tview.NewFlex().
		AddItem(nil, 0, 3, false).
		AddItem(home.saveButton, 25, 1, false).
		AddItem(nil, 0, 1, false).
		AddItem(home.wizardButton, 24, 1, false).
		AddItem(nil, 0, 3, false)

	footer := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(buttonBar, 1, 1, false).
		AddItem(nil, 1, 1, false)
	for _, line := range []string{
		"Arrow keys: Navigate             Space/Enter: Select",
		"Tab: Go to the Buttons   Ctrl+C: Quit without Saving",
	} {
		footer.AddItem(tview.NewFlex().
			AddItem(nil, 0, 1, false).
			AddItem(newNavTextView(line), len(line), 1, false).
			AddItem(nil, 0, 1, false),
			1, 1, false)
	}

	return footer, footer.GetItemCount()

}

// Set up a footer button, where tab goes back to the category list and the arrow keys go to the other button
func (home *settingsHomeLayout) setupButton(button *tview.Button, other *tview.Button, selected func()) {
	button.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab:
			home.md.app.SetFocus(home.categoryList)
			return nil
		case tcell.KeyRight, tcell.KeyLeft, tcell.KeyUp, tcell.KeyDown:
			home.md.app.SetFocus(other)
			return nil
		}
		return event
	})
	button.SetSelectedFunc(selected)
	button.SetBackgroundColorActivated(tcell.Color46)
	button.SetLabelColorActivated(tcell.ColorBlack)
}
