package views

import (
	"testing"

	"Ramulo/Controllers"
	"Ramulo/Models"

	"github.com/go-gui-org/go-gui/gui"
)

func sampleInstalled() *models.BrewInstalled {
	return &models.BrewInstalled{
		Formulae: []models.BrewFormula{
			{Name: "base", FullName: "base", Desc: "Base library", Dependencies: []string{}},
			{Name: "libx", FullName: "libx", Desc: "X library", Dependencies: []string{"base"}},
			{Name: "alpha", FullName: "alpha", Desc: "Alpha tool", Dependencies: []string{"libx"}},
			{Name: "beta", FullName: "beta", Desc: "Beta tool", Dependencies: []string{"base"}},
			{Name: "gamma", FullName: "gamma", Desc: "Gamma tool", Dependencies: []string{}},
		},
	}
}

func TestMainViewSelectionAndDeleteDialog(t *testing.T) {
	gui.SetTheme(gui.ThemeDark)

	state := &controllers.App{Installed: sampleInstalled()}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State:  state,
		Width:  900,
		Height: 600,
	})
	w.TestRender(MainView)

	if found := w.TestFindings(gui.DebugAll); len(found) > 0 {
		t.Fatalf("debug findings: %v", found)
	}

	if err := w.TestClick("root-list:row:alpha"); err != nil {
		t.Fatalf("click alpha: %v", err)
	}
	w.TestRender(nil)
	if state.SelectedFormulaID != "alpha" {
		t.Fatalf("SelectedFormulaID = %q, want alpha", state.SelectedFormulaID)
	}
	if ids := w.ResolveID("dependency-column-0:row:0"); len(ids) == 0 {
		t.Fatal("dependency column 0 row missing after selecting alpha")
	}

	if err := w.TestClick("dependency-column-0:row:0"); err != nil {
		t.Fatalf("click libx: %v", err)
	}
	w.TestRender(nil)
	if len(state.SelectedDependencyPath) != 1 || state.SelectedDependencyPath[0] != "libx" {
		t.Fatalf("SelectedDependencyPath = %v, want [libx]", state.SelectedDependencyPath)
	}
	if ids := w.ResolveID("dependency-column-1:row:0"); len(ids) == 0 {
		t.Fatal("dependency column 1 row missing after selecting libx")
	}

	controllers.RequestDeletion(w, state.Installed.Formula("libx"), DeleteDialogContent)
	w.TestRender(nil)
	if !w.DialogIsVisible() {
		t.Fatal("delete dialog is not visible")
	}
	if state.DeleteOptionID != "package" {
		t.Errorf("DeleteOptionID = %q, want package", state.DeleteOptionID)
	}
	if state.SelectedFormulaID != "libx" {
		t.Errorf("SelectedFormulaID = %q, want libx", state.SelectedFormulaID)
	}

	cancelIDs := w.ResolveID("delete-dialog-cancel")
	if len(cancelIDs) == 0 {
		t.Fatal("delete dialog cancel button not found")
	}
	if err := w.TestClick(cancelIDs[0]); err != nil {
		t.Fatalf("click cancel: %v", err)
	}
	w.TestRender(nil)
	if w.DialogIsVisible() {
		t.Fatal("dialog still visible after cancel")
	}
	if state.FormulaPendingDeletion != nil {
		t.Errorf("FormulaPendingDeletion = %v, want nil", state.FormulaPendingDeletion)
	}

	if found := w.TestFindings(gui.DebugAll); len(found) > 0 {
		t.Fatalf("debug findings after interaction: %v", found)
	}
}
