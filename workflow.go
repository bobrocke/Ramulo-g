package main

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// loadInstalled loads the installed packages in the background.
func loadInstalled(w *gui.Window) {
	app := gui.State[App](w)
	if app.IsLoading {
		return
	}
	app.IsLoading = true
	app.ErrorMessage = ""

	go func() {
		installed, err := fetchInstalled()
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

// confirmDelete dismisses the dialog and deletes the pending formula
// with the chosen option.
func confirmDelete(w *gui.Window) {
	app := gui.State[App](w)
	if app.FormulaPendingDeletion == nil || app.Installed == nil {
		return
	}
	target := *app.FormulaPendingDeletion
	var chosen *FormulaDeletionOption
	for _, option := range app.Installed.DeletionOptions(&target) {
		if option.ID == app.DeleteOptionID {
			o := option
			chosen = &o
			break
		}
	}
	if chosen == nil {
		return
	}

	app.FormulaPendingDeletion = nil
	w.DialogDismiss()
	deleteFormula(w, target.ID(), *chosen)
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
		if err = uninstallPackages(names); err == nil {
			installed, err = fetchInstalled()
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
