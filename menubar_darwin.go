//go:build darwin

package main

import "github.com/go-gui-org/go-gui/gui"

func setupMenubar(app *gui.App, w *gui.Window) {
  app.SetNativeMenubar(gui.NativeMenubarCfg{
    AppName:       "Ramulo",
    AboutActionID: "help.about",
    Menus: []gui.NativeMenuCfg{
      {
        Title: "File",
        Items: []gui.NativeMenuItemCfg{
          {ID: "file.quit", Text: "Quit", Shortcut: gui.Shortcut{Key: gui.KeyQ, Modifiers: gui.ModSuper}},
        },
      },
      {
        Title: "Help",
        Items: []gui.NativeMenuItemCfg{
          {ID: "help.about", Text: "About Ramulo"},
        },
      },
    },
    OnAction: func(id string) {
      if id == "file.quit" {
        gui.DispatchQuitRequest(app)
        return
      }
      w.QueueCommand(func(w *gui.Window) {
        switch id {
        case "help.about":
          openAboutWindow(app)
        }
      })
    },
  })
}

func windowMenubar(w *gui.Window) gui.View {
  return nil
}
