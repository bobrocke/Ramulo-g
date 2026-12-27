package views

import (
	"Ramulo/Controllers"

	"github.com/go-gui-org/go-gui/gui"
)

// MainView renders the main Ramulo window.
func MainView(w *gui.Window) gui.View {
	app := gui.State[controllers.App](w)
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
