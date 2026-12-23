package main

import (
	"fmt"
	"log"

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

var brewClient BrewClient

func main() {
	guiApp := gui.NewApp()
	state := &App{guiApp: guiApp}

	w := gui.NewWindow(gui.WindowCfg{
		State:     state,
		Title:     "Ramulo",
		Width:     900,
		Height:    600,
		MinWidth:  600,
		MinHeight: 400,
		OnInit: func(w *gui.Window) {
			setupMenubar(guiApp, w)
			w.FollowSystemAppearance(
				gui.ThemeLight.WithBorders(true),
				gui.ThemeDark.WithBorders(true),
			)
			registerCommands(w)
			w.UpdateView(mainView)
			loadInstalled(w)
		},
	})

	backend.RunApp(guiApp, w)
}

// SelectedFormula returns the formula selected in the first column.
func (a *App) SelectedFormula() *BrewFormula {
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

func mainView(w *gui.Window) gui.View {
	app := gui.State[App](w)
	theme := gui.CurrentTheme()

	content := []gui.View{}
	if bar := windowMenubar(w); bar != nil {
		content = append(content, bar)
	}

	body := []gui.View{
		gui.Text(gui.TextCfg{
			Text:      "Ramulo",
			TextStyle: theme.TextStyleDisplay,
		}),
	}

	switch {
	case app.IsLoading:
		body = append(body, progressRow("loading", "Loading Homebrew packages…"))
	case app.ErrorMessage != "":
		body = append(body,
			gui.Text(gui.TextCfg{
				Text:      "Could not load Homebrew packages",
				TextStyle: theme.TextStyleTitleSmall,
			}),
			gui.Text(gui.TextCfg{
				Text:      app.ErrorMessage,
				TextStyle: theme.TextStyleSecondary,
				Mode:      gui.TextModeWrap,
			}),
		)
	case app.Installed != nil:
		body = append(body, packageColumns(w, app))
	default:
		body = append(body, gui.Text(gui.TextCfg{
			Text:      "No Homebrew data loaded yet.",
			TextStyle: theme.TextStyleSecondary,
		}))
	}

	if app.IsDeleting {
		body = append(body, progressRow("deleting", "Deleting package…"))
	}

	content = append(content, gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		Padding:    gui.PaddingMedium,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingMedium,
		Content:    body,
	}))

	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.NoSpacing,
		Content:    content,
	})
}

func progressRow(id, label string) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingSmall,
		VAlign:     gui.VAlignMiddle,
		Content: []gui.View{
			gui.SvgSpinner(gui.SvgSpinnerCfg{
				ID:     id + "-spinner",
				Width:  18,
				Height: 18,
			}),
			gui.Text(gui.TextCfg{
				Text:      label,
				TextStyle: gui.CurrentTheme().TextStyleBody,
			}),
		},
	})
}

// registerCommands installs the commands shared by the native menubar,
// the in-window menubar, and keyboard shortcuts.
func registerCommands(w *gui.Window) {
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
				requestDeletion(w, nil)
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
	refreshMenubar(app.guiApp, w)
}

// selectRootFormula selects a formula in the first column and clears
// any deeper dependency selection.
func selectRootFormula(w *gui.Window, id string) {
	app := gui.State[App](w)
	if app.SelectedFormulaID == id {
		return
	}
	app.SelectedFormulaID = id
	app.SelectedDependencyPath = nil
	updateMenubar(w)
}

// selectDependency records the chosen dependency at depth and drops any
// deeper selections.
func selectDependency(w *gui.Window, depth int, name string) {
	app := gui.State[App](w)
	if depth > len(app.SelectedDependencyPath) {
		return
	}
	prefix := append([]string(nil), app.SelectedDependencyPath[:depth]...)
	app.SelectedDependencyPath = append(prefix, name)
}

// loadInstalled loads the installed packages in the background.
func loadInstalled(w *gui.Window) {
	app := gui.State[App](w)
	if app.IsLoading {
		return
	}
	app.IsLoading = true
	app.ErrorMessage = ""

	go func() {
		installed, err := brewClient.LoadInstalled()
		w.QueueCommand(func(w *gui.Window) {
			a := gui.State[App](w)
			if err != nil {
				a.ErrorMessage = err.Error()
			} else {
				a.Installed = installed
			}
			a.IsLoading = false
			w.InvalidateLayout()
		})
	}()
}

// requestDeletion opens the delete confirmation dialog for formula, or
// for the currently selected formula when formula is nil.
func requestDeletion(w *gui.Window, formula *BrewFormula) {
	app := gui.State[App](w)
	if app.IsDeleting || app.Installed == nil {
		return
	}
	target := formula
	if target == nil {
		target = app.SelectedFormula()
	}
	if target == nil {
		return
	}

	if app.SelectedFormulaID != target.ID() {
		app.SelectedFormulaID = target.ID()
		app.SelectedDependencyPath = nil
		updateMenubar(w)
	}

	app.FormulaPendingDeletion = target
	options := app.Installed.DeletionOptions(target)
	if len(options) > 0 {
		app.DeleteOptionID = options[0].ID
	} else {
		app.DeleteOptionID = ""
	}

	w.Dialog(gui.DialogCfg{
		ID:         "delete-dialog",
		DialogType: gui.DialogCustom,
		Title:      fmt.Sprintf("Delete %s?", target.Name),
		MinWidth:   gui.SomeF(380),
		FocusID:    "delete-dialog-ok",
		OnCancelNo: func(w *gui.Window) {
			clearPendingDeletion(w)
		},
		CustomView: deleteDialogContent,
	})
}

func clearPendingDeletion(w *gui.Window) {
	gui.State[App](w).FormulaPendingDeletion = nil
}

// deleteFormula runs `brew uninstall` in the background, then reloads
// the installed packages.
func deleteFormula(w *gui.Window, formulaID string, option FormulaDeletionOption) {
	app := gui.State[App](w)
	if app.IsDeleting {
		return
	}
	app.IsDeleting = true
	app.ErrorMessage = ""
	updateMenubar(w)
	w.InvalidateLayout()

	names := append([]string(nil), option.PackageNames...)

	go func() {
		var installed *BrewInstalled
		var err error
		if err = brewClient.Uninstall(names); err == nil {
			installed, err = brewClient.LoadInstalled()
		}
		w.QueueCommand(func(w *gui.Window) {
			a := gui.State[App](w)
			a.IsDeleting = false
			if err != nil {
				a.ErrorMessage = err.Error()
			} else {
				a.Installed = installed
				if a.SelectedFormulaID == formulaID {
					a.SelectedFormulaID = ""
					a.SelectedDependencyPath = nil
				}
			}
			updateMenubar(w)
			w.InvalidateLayout()
		})
	}()
}
