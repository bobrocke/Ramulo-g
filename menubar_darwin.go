//go:build darwin

package main

import "github.com/go-gui-org/go-gui/gui"

func setupMenubar(app *gui.App, w *gui.Window) {
	if app == nil || w == nil {
		return
	}
	appState := gui.State[App](w)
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
				openAboutWindow(app)
			}
		},
	})
}

// refreshMenubar rebuilds the native menubar so the Delete Package item
// reflects the current selection and deletion state.
func refreshMenubar(app *gui.App, w *gui.Window) {
	setupMenubar(app, w)
}

func windowMenubar(w *gui.Window) gui.View {
	return nil
}
