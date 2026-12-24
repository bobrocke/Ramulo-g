package main

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// dependencyColumn is one column of the dependency map.
type dependencyColumn struct {
	Depth int
	Items []string
}

// packageColumns builds the horizontally scrolling row of package
// columns: root formulae first, then the selected formula's
// dependencies and the selected dependencies' dependencies.
func packageColumns(w *gui.Window, app *App) gui.View {
	installed := app.Installed
	columns := []gui.View{formulaListColumn(w, app, installed)}
	for _, col := range makeDependencyColumns(installed, app.SelectedFormula(), app.SelectedDependencyPath) {
		columns = append(columns, dependencyColumnView(w, app, installed, col))
	}

	return gui.Row(gui.ContainerCfg{
		ID:         "package-columns",
		Sizing:     gui.FillFill,
		Scrollable: true,
		ScrollMode: gui.ScrollHorizontalOnly,
		Spacing:    gui.SpacingMedium,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content:    columns,
	})
}

// formulaListColumn shows the packages that are not a dependency of
// another package.
func formulaListColumn(w *gui.Window, app *App, installed *BrewInstalled) gui.View {
	roots := installed.RootFormulae()
	rows := make([]gui.View, 0, len(roots))
	for _, formula := range roots {
		rows = append(rows, rootFormulaRow(w, app, formula))
	}

	return gui.Column(gui.ContainerCfg{
		ID:         "root-column",
		Sizing:     gui.FixedFill,
		Width:      240,
		Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly,
		Spacing:    gui.SpacingTight,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content:    rows,
	})
}

func rootFormulaRow(w *gui.Window, app *App, formula *BrewFormula) gui.View {
	row := formulaRow(w, gui.ScopeID("root-list", "row", formula.ID()),
		formula.Name, formula.Desc, formula.ID() == app.SelectedFormulaID,
		func(ctx gui.EventCtx) {
			selectRootFormula(ctx.Window, formula.ID())
			ctx.Consume()
		})

	return gui.ContextMenu(w, gui.ContextMenuCfg{
		ID:         gui.ScopeID("root-list", "menu", formula.ID()),
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Items: []gui.MenuItemCfg{
			{
				ID:        "delete-package",
				Text:      "Delete Package…",
				CommandID: "package.delete.context",
				Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
					requestDeletion(ctx.Window, formula)
					ctx.Consume()
				},
			},
		},
		Content: []gui.View{row},
	})
}

// dependencyColumnView shows the dependencies of a formula at col.Depth.
func dependencyColumnView(w *gui.Window, app *App, installed *BrewInstalled, col dependencyColumn) gui.View {
	columnID := fmt.Sprintf("dependency-column-%d", col.Depth)
	if len(col.Items) == 0 {
		return gui.Column(gui.ContainerCfg{
			ID:         columnID,
			Sizing:     gui.FixedFill,
			Width:      200,
			HAlign:     gui.HAlignCenter,
			VAlign:     gui.VAlignMiddle,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text:      "No dependencies",
					TextStyle: gui.CurrentTheme().TextStyleSecondary,
				}),
			},
		})
	}

	rows := make([]gui.View, 0, len(col.Items))
	selectedName := ""
	if col.Depth < len(app.SelectedDependencyPath) {
		selectedName = app.SelectedDependencyPath[col.Depth]
	}
	for i, dependency := range col.Items {
		label := dependency
		desc := ""
		if formula := installed.Formula(dependency); formula != nil {
			label = formula.Name
			desc = formula.Desc
		}
		rowID := gui.ScopeIDN(columnID, "row", i)
		rows = append(rows, formulaRow(w, rowID, label, desc, dependency == selectedName,
			func(ctx gui.EventCtx) {
				selectDependency(ctx.Window, col.Depth, dependency)
				ctx.Consume()
			}))
	}

	return gui.Column(gui.ContainerCfg{
		ID:         columnID,
		Sizing:     gui.FixedFill,
		Width:      200,
		Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly,
		Spacing:    gui.SpacingTight,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Content:    rows,
	})
}

// formulaRow renders one selectable two-line package row.
func formulaRow(w *gui.Window, id, name, desc string, selected bool, onClick func(gui.EventCtx)) gui.View {
	theme := gui.CurrentTheme()

	nameStyle := theme.TextStyleBody
	descStyle := theme.TextStyleSecondary
	var fill gui.Color
	if selected {
		fill = theme.ColorSelect
		nameStyle.Color = theme.ColorTextOnSelect
		descStyle = theme.TextStyleCaption
		descStyle.Color = theme.ColorTextOnSelect
	}

	rowContent := []gui.View{
		gui.Text(gui.TextCfg{
			Text:      name,
			TextStyle: nameStyle,
			Mode:      gui.TextModeSingleLine,
			Sizing:    gui.FillFit,
		}),
	}
	if desc != "" {
		rowContent = append(rowContent, gui.Text(gui.TextCfg{
			Text:      desc,
			TextStyle: descStyle,
			Mode:      gui.TextModeSingleLine,
			Sizing:    gui.FillFit,
		}))
	}

	return gui.Button(gui.ButtonCfg{
		ID:      id,
		Variant: gui.ButtonGhost,
		Sizing:  gui.FillFit,
		HAlign:  gui.Some(gui.HAlignLeft),
		Padding: gui.PaddingSmall,
		Radius:  gui.RadiusMedium,
		Color:   fill,
		OnClick: onClick,
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Spacing:    gui.SpacingTight,
				Content:    rowContent,
			}),
		},
	})
}

// makeDependencyColumns walks from root through the selected
// dependency path, one column per depth.
func makeDependencyColumns(installed *BrewInstalled, root *BrewFormula, path []string) []dependencyColumn {
	if installed == nil || root == nil {
		return nil
	}

	var columns []dependencyColumn
	current := root
	depth := 0
	visited := map[string]bool{root.ID(): true}

	for current != nil {
		columns = append(columns, dependencyColumn{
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

// deleteDialogContent builds the body of the delete confirmation dialog.
func deleteDialogContent(w *gui.Window) gui.View {
	app := gui.State[App](w)
	theme := gui.CurrentTheme()
	formula := app.FormulaPendingDeletion
	if formula == nil || app.Installed == nil {
		return gui.Column(gui.ContainerCfg{
			Sizing:     gui.FillFit,
			Padding:    gui.NoPadding,
			SizeBorder: gui.NoBorder,
		})
	}

	options := app.Installed.DeletionOptions(formula)
	radioOptions := make([]gui.RadioOption, 0, len(options))
	hasSelection := false
	for _, option := range options {
		radioOptions = append(radioOptions, gui.NewRadioOption(option.Title, option.ID))
		if option.ID == app.DeleteOptionID {
			hasSelection = true
		}
	}

	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFit,
		Padding:    gui.NoPadding,
		SizeBorder: gui.NoBorder,
		Spacing:    gui.SpacingMedium,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text:      "This runs `brew uninstall` and cannot be undone.",
				TextStyle: theme.TextStyleSecondary,
				Mode:      gui.TextModeWrap,
			}),
			gui.RadioButtonGroupColumn(gui.RadioButtonGroupCfg{
				ID:      "delete-option",
				Options: radioOptions,
				Value:   app.DeleteOptionID,
				OnSelect: func(value string, ctx gui.EventCtx) {
					gui.State[App](ctx.Window).DeleteOptionID = value
					ctx.Consume()
				},
			}),
			gui.Row(gui.ContainerCfg{
				Sizing:     gui.FillFit,
				HAlign:     gui.HAlignEnd,
				Padding:    gui.NoPadding,
				SizeBorder: gui.NoBorder,
				Spacing:    gui.SpacingMedium,
				Content: []gui.View{
					gui.Button(gui.ButtonCfg{
						ID:    "delete-dialog-cancel",
						Label: "Cancel",
						OnClick: func(ctx gui.EventCtx) {
							clearPendingDeletion(ctx.Window)
							ctx.Window.DialogDismiss()
							ctx.Consume()
						},
					}),
					gui.Button(gui.ButtonCfg{
						ID:       "delete-dialog-ok",
						Label:    "OK",
						Variant:  gui.ButtonPrimary,
						Disabled: !hasSelection,
						OnClick: func(ctx gui.EventCtx) {
							confirmDelete(ctx.Window)
							ctx.Consume()
						},
					}),
				},
			}),
		},
	})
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
