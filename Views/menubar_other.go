//go:build !darwin

package views

import "github.com/go-gui-org/go-gui/gui"

// windowMenubar returns the in-window menubar used on non-macOS
// platforms.
func windowMenubar(w *gui.Window) gui.View {
	return gui.Menubar(w, gui.MenubarCfg{
		Action: func(id string, ctx gui.EventCtx) {
			if id == "help.about" {
				OpenAboutWindow(ctx.Window.App())
				ctx.Consume()
			}
		},
		Items: []gui.MenuItemCfg{
			gui.MenuSubmenu("edit", "Edit", []gui.MenuItemCfg{
				{
					ID:        "edit.delete-package",
					Text:      "Delete Package…",
					CommandID: "package.delete",
				},
			}),
			gui.MenuSubmenu("help", "Help", []gui.MenuItemCfg{
				gui.MenuItemText("help.about", "About Ramulo"),
			}),
		},
	})
}
