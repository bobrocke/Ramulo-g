//go:build darwin

package controllers

import "github.com/go-gui-org/go-gui/gui"

// SetupMenubar installs the native macOS menubar. openAbout is called
// when the About item is chosen.
func SetupMenubar(app *gui.App, w *gui.Window, openAbout func(*gui.App)) {
	if app == nil || w == nil {
		return
	}
	appState := gui.State[App](w)
	if openAbout != nil {
		appState.openAbout = openAbout
	}
	buildNativeMenubar(app, appState)
}

// RefreshMenubar rebuilds the native menubar so the Delete Package item
// reflects the current selection and deletion state.
func RefreshMenubar(app *gui.App, w *gui.Window) {
	if app == nil || w == nil {
		return
	}
	buildNativeMenubar(app, gui.State[App](w))
}

func buildNativeMenubar(app *gui.App, appState *App) {
	enabled := appState.SelectedFormula() != nil && !appState.IsDeleting
	appState.menuDeleteEnabled = enabled

	app.SetNativeMenubar(gui.NativeMenubarCfg{
		AppName:       "Ramulo",
		AboutActionID: "app.about",
		Menus: []gui.NativeMenuCfg{
			{
				Title: "Edit",
				Items: []gui.NativeMenuItemCfg{
					{
						ID:        "package.delete",
						Text:      "Delete Package…",
						CommandID: "package.delete",
						Disabled:  !enabled,
					},
				},
			},
		},
		OnAction: func(id string) {
			switch id {
			case "app.about":
				if appState.openAbout != nil {
					appState.openAbout(app)
				}
			}
		},
	})
}
