package models

import (
	"reflect"
	"testing"
)

func sampleInstalled() *BrewInstalled {
	return &BrewInstalled{
		Formulae: []BrewFormula{
			{Name: "base", FullName: "base", Desc: "Base library", Dependencies: []string{}},
			{Name: "libx", FullName: "libx", Desc: "X library", Dependencies: []string{"base"}},
			{Name: "alpha", FullName: "alpha", Desc: "Alpha tool", Dependencies: []string{"libx"}},
			{Name: "beta", FullName: "beta", Desc: "Beta tool", Dependencies: []string{"base"}},
			{Name: "gamma", FullName: "gamma", Desc: "Gamma tool", Dependencies: []string{}},
		},
	}
}

func TestParseInstalled(t *testing.T) {
	t.Parallel()

	data := []byte(`{
		"formulae": [
			{
				"name": "alpha",
				"full_name": "alpha",
				"desc": "Alpha tool",
				"tap": "homebrew/core",
				"installed": [
					{"version": "1.0", "installed_on_request": true, "time": 123}
				],
				"pinned": false,
				"outdated": true,
				"dependencies": ["libx"]
			}
		],
		"casks": [
			{
				"token": "codex",
				"name": ["Codex"],
				"desc": "A cask",
				"version": "0.179.0",
				"installed": null,
				"outdated": true
			}
		]
	}`)

	installed, err := ParseInstalled(data)
	if err != nil {
		t.Fatalf("parseInstalled: %v", err)
	}
	if len(installed.Formulae) != 1 {
		t.Fatalf("formulae = %d, want 1", len(installed.Formulae))
	}
	alpha := installed.Formulae[0]
	if alpha.ID() != "alpha" || alpha.Desc != "Alpha tool" {
		t.Errorf("formula = %+v", alpha)
	}
	if alpha.InstalledVersion() != "1.0" {
		t.Errorf("InstalledVersion = %q, want 1.0", alpha.InstalledVersion())
	}
	if !alpha.InstalledOnRequest() {
		t.Error("InstalledOnRequest = false, want true")
	}
	if len(installed.Casks) != 1 {
		t.Fatalf("casks = %d, want 1", len(installed.Casks))
	}
	cask := installed.Casks[0]
	if cask.ID() != "codex" || cask.DisplayName() != "Codex" {
		t.Errorf("cask = %+v", cask)
	}
}

func TestRootFormulae(t *testing.T) {
	t.Parallel()

	roots := sampleInstalled().RootFormulae()
	var names []string
	for _, f := range roots {
		names = append(names, f.Name)
	}
	want := []string{"alpha", "beta", "gamma"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("roots = %v, want %v", names, want)
	}
}

func TestFormulaNamed(t *testing.T) {
	t.Parallel()

	installed := sampleInstalled()
	if f := installed.Formula("libx"); f == nil || f.Name != "libx" {
		t.Errorf("Formula(libx) = %v", f)
	}
	if f := installed.Formula("missing"); f != nil {
		t.Errorf("Formula(missing) = %v, want nil", f)
	}
}

func TestAllDependencies(t *testing.T) {
	t.Parallel()

	installed := sampleInstalled()
	deps := installed.AllDependencies(installed.Formula("alpha"))
	var names []string
	for _, f := range deps {
		names = append(names, f.Name)
	}
	want := []string{"base", "libx"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("dependencies = %v, want %v", names, want)
	}
}

func TestAllDependents(t *testing.T) {
	t.Parallel()

	installed := sampleInstalled()
	dependents := installed.AllDependents(installed.Formula("base"))
	var names []string
	for _, f := range dependents {
		names = append(names, f.Name)
	}
	want := []string{"alpha", "beta", "libx"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("dependents = %v, want %v", names, want)
	}
}

func TestDeletionOptions(t *testing.T) {
	t.Parallel()

	installed := sampleInstalled()

	t.Run("no dependencies and no dependents", func(t *testing.T) {
		options := installed.DeletionOptions(installed.Formula("gamma"))
		if len(options) != 1 {
			t.Fatalf("options = %d, want 1", len(options))
		}
		if options[0].Title != "Delete gamma" {
			t.Errorf("title = %q", options[0].Title)
		}
		if !reflect.DeepEqual(options[0].PackageNames, []string{"gamma"}) {
			t.Errorf("packageNames = %v", options[0].PackageNames)
		}
	})

	t.Run("dependencies only", func(t *testing.T) {
		options := installed.DeletionOptions(installed.Formula("alpha"))
		if len(options) != 2 {
			t.Fatalf("options = %d, want 2", len(options))
		}
		if options[0].Title != "Delete alpha only" {
			t.Errorf("options[0].Title = %q", options[0].Title)
		}
		if want := "Delete alpha and all dependencies (base, libx)"; options[1].Title != want {
			t.Errorf("options[1].Title = %q, want %q", options[1].Title, want)
		}
		if !reflect.DeepEqual(options[1].PackageNames, []string{"alpha", "base", "libx"}) {
			t.Errorf("options[1].PackageNames = %v", options[1].PackageNames)
		}
	})

	t.Run("dependents", func(t *testing.T) {
		options := installed.DeletionOptions(installed.Formula("libx"))
		if len(options) != 2 {
			t.Fatalf("options = %d, want 2", len(options))
		}
		if want := "Delete libx and dependent packages (alpha)"; options[1].Title != want {
			t.Errorf("options[1].Title = %q, want %q", options[1].Title, want)
		}
		if !reflect.DeepEqual(options[1].PackageNames, []string{"libx", "alpha"}) {
			t.Errorf("options[1].PackageNames = %v", options[1].PackageNames)
		}
	})
}

func TestMakeDependencyColumns(t *testing.T) {
	t.Parallel()

	installed := sampleInstalled()
	root := installed.Formula("alpha")

	columns := MakeDependencyColumns(installed, root, nil)
	if len(columns) != 1 {
		t.Fatalf("columns = %d, want 1", len(columns))
	}
	if !reflect.DeepEqual(columns[0].Items, []string{"libx"}) {
		t.Errorf("column items = %v", columns[0].Items)
	}

	columns = MakeDependencyColumns(installed, root, []string{"libx"})
	if len(columns) != 2 {
		t.Fatalf("columns = %d, want 2", len(columns))
	}
	if !reflect.DeepEqual(columns[1].Items, []string{"base"}) {
		t.Errorf("second column items = %v", columns[1].Items)
	}

	if got := MakeDependencyColumns(installed, nil, nil); got != nil {
		t.Errorf("nil root columns = %v, want nil", got)
	}
}
