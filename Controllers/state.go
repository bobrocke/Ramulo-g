package controllers

import (
	"log"

	"Ramulo/Models"

	"github.com/go-gui-org/go-gui/gui"
)

// App is the window state. The view reads it on every frame.
type App struct {
	Installed              *models.BrewInstalled
	IsLoading              bool
	IsDeleting             bool
	ErrorMessage           string
	SelectedFormulaID      string
	FormulaPendingDeletion *models.BrewFormula
	SelectedDependencyPath []string
	DeleteOptionID         string

	guiApp            *gui.App
	menuDeleteEnabled bool
	openAbout         func(*gui.App)
}

// NewApp creates the controller state for the main window.
func NewApp(guiApp *gui.App) *App {
	return &App{guiApp: guiApp}
}

// SelectedFormula returns the formula selected in the first column.
func (a *App) SelectedFormula() *models.BrewFormula {
	if a.Installed == nil || a.SelectedFormulaID == "" {
		return nil
	}
	for i := range a.Installed.Formulae {
		if a.Installed.Formulae[i].ID() == a.SelectedFormulaID {
			return &a.Installed.Formulae[i]
		}
	}
	return nil
}

// RegisterCommands installs the commands shared by the native menubar,
// the in-window menubar, and keyboard shortcuts. deleteDialogView is
// the view builder for the delete confirmation dialog.
func RegisterCommands(w *gui.Window, deleteDialogView func(*gui.Window) gui.View) {
	if err := w.RegisterCommands(
		gui.Command{
			ID:       "package.delete",
			Label:    "Delete Package…",
			Shortcut: gui.Shortcut{Key: gui.KeyBackspace, Modifiers: gui.ModSuper},
			Global:   true,
			CanExecute: func(w *gui.Window) bool {
				app := gui.State[App](w)
				return app.SelectedFormula() != nil && !app.IsDeleting
			},
			Execute: func(_ *gui.Event, w *gui.Window) {
				RequestDeletion(w, nil, deleteDialogView)
			},
		},
		gui.Command{
			ID:    "package.delete.context",
			Label: "Delete Package…",
			CanExecute: func(w *gui.Window) bool {
				return !gui.State[App](w).IsDeleting
			},
		},
	); err != nil {
		log.Printf("register commands: %v", err)
	}
}

// updateMenubar refreshes the native menubar's enabled state when the
// delete command's availability changes. The in-window menubar reads
// command state every frame and needs no refresh.
func updateMenubar(w *gui.Window) {
	app := gui.State[App](w)
	if app.guiApp == nil {
		return
	}
	enabled := app.SelectedFormula() != nil && !app.IsDeleting
	if enabled == app.menuDeleteEnabled {
		return
	}
	app.menuDeleteEnabled = enabled
	RefreshMenubar(app.guiApp, w)
}

// SelectRootFormula selects a formula in the first column and clears
// any deeper dependency selection.
func SelectRootFormula(w *gui.Window, id string) {
	app := gui.State[App](w)
	if app.SelectedFormulaID == id {
		return
	}
	app.SelectedFormulaID = id
	app.SelectedDependencyPath = nil
	updateMenubar(w)
}

// SelectDependency records the chosen dependency at depth and drops any
// deeper selections.
func SelectDependency(w *gui.Window, depth int, name string) {
	app := gui.State[App](w)
	if depth > len(app.SelectedDependencyPath) {
		return
	}
	prefix := append([]string(nil), app.SelectedDependencyPath[:depth]...)
	app.SelectedDependencyPath = append(prefix, name)
}
