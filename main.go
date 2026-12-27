package main

import (
	"Ramulo/Controllers"
	"Ramulo/Views"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

func main() {
	appPointer := gui.NewApp()
	state := controllers.NewApp(appPointer)

	w := gui.NewWindow(gui.WindowCfg{
		State:     state,
		Title:     "Ramulo",
		Width:     900,
		Height:    600,
		MinWidth:  600,
		MinHeight: 400,
		OnInit: func(w *gui.Window) {
			controllers.SetupMenubar(appPointer, w, views.OpenAboutWindow)
			w.FollowSystemAppearance(
				gui.ThemeLight.WithBorders(true),
				gui.ThemeDark.WithBorders(true),
			)
			controllers.RegisterCommands(w, views.DeleteDialogContent)
			w.SetView(views.MainView)
			controllers.LoadInstalled(w)
		},
	})

	backend.RunApp(appPointer, w)
}
