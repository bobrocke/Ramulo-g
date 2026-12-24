package main

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

const appVersion = "0.1"

// App is the window state. The view reads it on every frame.
type App struct {
	Installed              *BrewInstalled
	IsLoading              bool
	IsDeleting             bool
	ErrorMessage           string
	SelectedFormulaID      string
	FormulaPendingDeletion *BrewFormula
	SelectedDependencyPath []string
	DeleteOptionID         string

	guiApp            *gui.App
	menuDeleteEnabled bool
}

func main() {
	appPointer := gui.NewApp()
	state := &App{guiApp: appPointer}

	w := gui.NewWindow(gui.WindowCfg{
		State:     state,
		Title:     "Ramulo",
		Width:     900,
		Height:    600,
		MinWidth:  600,
		MinHeight: 400,
		OnInit: func(w *gui.Window) {
			setupMenubar(appPointer, w)
			w.FollowSystemAppearance(
				gui.ThemeLight.WithBorders(true),
				gui.ThemeDark.WithBorders(true),
			)
			registerCommands(w)
			w.UpdateView(mainView)
			loadInstalled(w)
		},
	})

	backend.RunApp(appPointer, w)
}
