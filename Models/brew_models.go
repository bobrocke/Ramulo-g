package models

import (
	"cmp"
	"slices"
	"strings"
)

// BrewInstalled mirrors the top level of `brew info --json=v2 --installed`.
type BrewInstalled struct {
	Formulae []BrewFormula `json:"formulae"`
	Casks    []BrewCask    `json:"casks"`
}

// BrewFormula is one installed Homebrew formula.
type BrewFormula struct {
	Name         string           `json:"name"`
	FullName     string           `json:"full_name"`
	Desc         string           `json:"desc"`
	Tap          string           `json:"tap"`
	Homepage     string           `json:"homepage"`
	Installed    []FormulaInstall `json:"installed"`
	LinkedKeg    string           `json:"linked_keg"`
	Pinned       bool             `json:"pinned"`
	Outdated     bool             `json:"outdated"`
	Dependencies []string         `json:"dependencies"`
}

// ID identifies a formula. Homebrew's full name is unique across taps.
func (f BrewFormula) ID() string { return f.FullName }

// InstalledVersion returns the version of the most recent install.
func (f BrewFormula) InstalledVersion() string {
	if len(f.Installed) == 0 {
		return ""
	}
	return f.Installed[len(f.Installed)-1].Version
}

// InstalledOnRequest reports whether the user asked for this formula
// directly, rather than it arriving as a dependency.
func (f BrewFormula) InstalledOnRequest() bool {
	if len(f.Installed) == 0 {
		return false
	}
	return f.Installed[len(f.Installed)-1].InstalledOnRequest
}

// FormulaInstall is one entry of a formula's installed versions.
type FormulaInstall struct {
	Version            string  `json:"version"`
	InstalledOnRequest bool    `json:"installed_on_request"`
	Time               float64 `json:"time"`
}

// BrewCask is one installed Homebrew cask.
type BrewCask struct {
	Token     string   `json:"token"`
	Name      []string `json:"name"`
	Desc      string   `json:"desc"`
	Tap       string   `json:"tap"`
	Homepage  string   `json:"homepage"`
	Version   string   `json:"version"`
	Installed string   `json:"installed"`
	Outdated  bool     `json:"outdated"`
}

// ID identifies a cask.
func (c BrewCask) ID() string { return c.Token }

// DisplayName returns the cask's first human-readable name, or its token.
func (c BrewCask) DisplayName() string {
	if len(c.Name) > 0 {
		return c.Name[0]
	}
	return c.Token
}

// FormulaDeletionOption is one choice in the delete confirmation dialog.
type FormulaDeletionOption struct {
	ID           string
	Title        string
	PackageNames []string
}

// Formula returns the installed formula with the given name or full name.
func (b *BrewInstalled) Formula(named string) *BrewFormula {
	if b == nil {
		return nil
	}
	for i := range b.Formulae {
		f := &b.Formulae[i]
		if f.Name == named || f.FullName == named {
			return f
		}
	}
	return nil
}

// RootFormulae returns installed formulae that are not a dependency of
// another installed formula, sorted by name.
func (b *BrewInstalled) RootFormulae() []*BrewFormula {
	if b == nil {
		return nil
	}
	allDependencies := make(map[string]bool)
	for i := range b.Formulae {
		for _, dep := range b.Formulae[i].Dependencies {
			allDependencies[dep] = true
		}
	}
	roots := make([]*BrewFormula, 0, len(b.Formulae))
	for i := range b.Formulae {
		f := &b.Formulae[i]
		if allDependencies[f.Name] || allDependencies[f.FullName] {
			continue
		}
		roots = append(roots, f)
	}
	sortFormulae(roots)
	return roots
}

// AllDependencies returns the transitive installed dependencies of
// formula, sorted by name.
func (b *BrewInstalled) AllDependencies(of *BrewFormula) []*BrewFormula {
	if b == nil || of == nil {
		return nil
	}
	var result []*BrewFormula
	visited := map[string]bool{of.ID(): true}

	var visit func(current *BrewFormula)
	visit = func(current *BrewFormula) {
		for _, dependency := range current.Dependencies {
			dep := b.Formula(dependency)
			if dep == nil {
				continue
			}
			if !visited[dep.ID()] {
				visited[dep.ID()] = true
				result = append(result, dep)
				visit(dep)
			}
		}
	}

	visit(of)
	sortFormulae(result)
	return result
}

// AllDependents returns the installed formulae that transitively depend
// on formula, sorted by name.
func (b *BrewInstalled) AllDependents(of *BrewFormula) []*BrewFormula {
	if b == nil || of == nil {
		return nil
	}
	var result []*BrewFormula
	visited := map[string]bool{of.ID(): true}
	queue := []*BrewFormula{of}

	for len(queue) > 0 {
		current := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for i := range b.Formulae {
			candidate := &b.Formulae[i]
			if visited[candidate.ID()] {
				continue
			}
			dependsOnCurrent := false
			for _, dependency := range candidate.Dependencies {
				if dependency == current.Name || dependency == current.FullName {
					dependsOnCurrent = true
					break
				}
			}
			if dependsOnCurrent && !visited[candidate.ID()] {
				visited[candidate.ID()] = true
				result = append(result, candidate)
				queue = append(queue, candidate)
			}
		}
	}

	sortFormulae(result)
	return result
}

// DeletionOptions returns the choices to offer before uninstalling
// formula: everything that depends on it, everything it depends on, or
// just the package itself.
func (b *BrewInstalled) DeletionOptions(formula *BrewFormula) []FormulaDeletionOption {
	if b == nil || formula == nil {
		return nil
	}
	dependents := b.AllDependents(formula)
	dependencies := b.AllDependencies(formula)

	if len(dependents) > 0 {
		dependentNames := formulaNames(dependents)
		return []FormulaDeletionOption{
			{
				ID:           "package",
				Title:        "Delete " + formula.Name + " only",
				PackageNames: []string{formula.Name},
			},
			{
				ID:           "dependents",
				Title:        "Delete " + formula.Name + " and dependent packages (" + strings.Join(dependentNames, ", ") + ")",
				PackageNames: append([]string{formula.Name}, dependentNames...),
			},
		}
	}

	if len(dependencies) == 0 {
		return []FormulaDeletionOption{
			{
				ID:           "package",
				Title:        "Delete " + formula.Name,
				PackageNames: []string{formula.Name},
			},
		}
	}

	dependencyNames := formulaNames(dependencies)
	return []FormulaDeletionOption{
		{
			ID:           "package",
			Title:        "Delete " + formula.Name + " only",
			PackageNames: []string{formula.Name},
		},
		{
			ID:           "dependencies",
			Title:        "Delete " + formula.Name + " and all dependencies (" + strings.Join(dependencyNames, ", ") + ")",
			PackageNames: append([]string{formula.Name}, dependencyNames...),
		},
	}
}

func formulaNames(formulae []*BrewFormula) []string {
	names := make([]string, len(formulae))
	for i, f := range formulae {
		names[i] = f.Name
	}
	return names
}

func sortFormulae(formulae []*BrewFormula) {
	slices.SortFunc(formulae, func(a, b *BrewFormula) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
}

// sortedNames returns a case-insensitive sorted copy of names.
func sortedNames(names []string) []string {
	sorted := slices.Clone(names)
	slices.SortFunc(sorted, func(a, b string) int {
		return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return sorted
}

// DependencyColumn is one column of the dependency map.
type DependencyColumn struct {
	Depth int
	Items []string
}

// MakeDependencyColumns walks from root through the selected
// dependency path, one column per depth.
func MakeDependencyColumns(installed *BrewInstalled, root *BrewFormula, path []string) []DependencyColumn {
	if installed == nil || root == nil {
		return nil
	}

	var columns []DependencyColumn
	current := root
	depth := 0
	visited := map[string]bool{root.ID(): true}

	for current != nil {
		columns = append(columns, DependencyColumn{
			Depth: depth,
			Items: sortedNames(current.Dependencies),
		})

		if depth >= len(path) {
			break
		}
		next := installed.Formula(path[depth])
		if next == nil || visited[next.ID()] {
			break
		}
		visited[next.ID()] = true
		current = next
		depth++
	}

	return columns
}
