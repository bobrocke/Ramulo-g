//go:build !darwin

package main

import "github.com/go-gui-org/go-gui/gui"

func setupMenubar(app *gui.App, w *gui.Window) {}

func windowMenubar(w *gui.Window) gui.View {
  return gui.Menubar(w, gui.MenubarCfg{
    Action: func(id string, ctx gui.EventCtx) {
      if id == "help.about" {
        openAboutWindow(ctx.Window.App())
        ctx.Consume()
      }
    },
    Items: []gui.MenuItemCfg{
      gui.MenuSubmenu("help", "Help", []gui.MenuItemCfg{
        gui.MenuItemText("help.about", "About Ramulo"),
      }),
    },
  })
}
