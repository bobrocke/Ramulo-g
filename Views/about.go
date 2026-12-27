package views

import (
	"os/exec"
	"runtime"

	"github.com/go-gui-org/go-gui/gui"
)

const appVersion = "0.1"

const releasesURL = "https://github.com/bobrocke/Ramulo/releases"

func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

// OpenAboutWindow opens the About Ramulo window.
func OpenAboutWindow(app *gui.App) {
	if app == nil {
		return
	}
	app.OpenWindow(gui.WindowCfg{
		Title:  "About Ramulo",
		Width:  420,
		Height: 320,
		OnInit: func(w *gui.Window) {
			w.FollowSystemAppearance(
				gui.ThemeLight.WithBorders(true),
				gui.ThemeDark.WithBorders(true),
			)
			w.SetView(AboutView)
		},
	})
}

// AboutView renders the About Ramulo window.
func AboutView(w *gui.Window) gui.View {
	theme := gui.CurrentTheme()

	titleStyle := theme.TextStyleTitleSmall
	titleStyle.Align = gui.TextAlignCenter

	bylineStyle := theme.TextStyleBody
	bylineStyle.Align = gui.TextAlignCenter

	versionStyle := theme.TextStyleCaption
	versionStyle.Color = theme.TextStyleSecondary.Color
	versionStyle.Align = gui.TextAlignCenter

	bodyStyle := theme.TextStyleBodySmall
	bodyStyle.Align = gui.TextAlignLeft

	footerStyle := theme.TextStyleCaption
	footerStyle.Color = theme.TextStyleSecondary.Color
	footerStyle.Align = gui.TextAlignCenter

	linkStyle := theme.TextStyleLink

	return gui.Column(gui.ContainerCfg{
		Sizing:  gui.FillFill,
		Padding: gui.PadAll(24),
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				Sizing:  gui.FillFit,
				Spacing: gui.SpacingPx(8),
				Content: []gui.View{
					gui.Row(gui.ContainerCfg{
						Sizing:  gui.FillFit,
						VAlign:  gui.VAlignTop,
						Spacing: gui.SpacingPx(16),
						Content: []gui.View{
							aboutIcon(),
							gui.Column(gui.ContainerCfg{
								Sizing:  gui.FillFit,
								HAlign:  gui.HAlignCenter,
								Spacing: gui.SpacingPx(2),
								Content: []gui.View{
									gui.Text(gui.TextCfg{
										Text:      "Ramulo: Tend your tools",
										TextStyle: titleStyle,
										Sizing:    gui.FillFit,
									}),
									gui.Text(gui.TextCfg{
										Text:      "by Robert J. Rockefeller",
										TextStyle: bylineStyle,
										Sizing:    gui.FillFit,
									}),
									gui.Text(gui.TextCfg{
										Text:      "Version " + appVersion,
										TextStyle: versionStyle,
										Sizing:    gui.FillFit,
									}),
									gui.Button(gui.ButtonCfg{
										ID:         "about_updates",
										Variant:    gui.ButtonGhost,
										Padding:    gui.NoPadding,
										SizeBorder: gui.NoBorder,
										Sizing:     gui.FitFit,
										Content: []gui.View{
											gui.Text(gui.TextCfg{
												Text:      "Check for Updates",
												TextStyle: linkStyle,
											}),
										},
										OnClick: func(ctx gui.EventCtx) {
											openURL(releasesURL)
											ctx.Consume()
										},
									}),
								},
							}),
							gui.Rectangle(gui.RectangleCfg{
								Width:      32,
								Height:     1,
								Sizing:     gui.FixedFixed,
								Color:      gui.ColorTransparent,
								SizeBorder: 0,
							}),
						},
					}),
					gui.Rectangle(gui.RectangleCfg{
						Height:     4,
						Sizing:     gui.FillFixed,
						Color:      gui.ColorTransparent,
						SizeBorder: 0,
					}),
					gui.Text(gui.TextCfg{
						Text:      "Ramulo is a desktop app for managing your Homebrew packages. See everything you've installed, check what's out of date, and install, update, or remove packages with a click. Understand dependencies, so you can tell what's safe to remove.",
						Mode:      gui.TextModeWrap,
						TextStyle: bodyStyle,
						Sizing:    gui.FillFit,
					}),
					gui.Rectangle(gui.RectangleCfg{
						Height:     4,
						Sizing:     gui.FillFixed,
						Color:      gui.ColorTransparent,
						SizeBorder: 0,
					}),
					gui.Text(gui.TextCfg{
						Text:      "Copyright © 2026 Robert J. Rockefeller\nLicensed under the MIT License",
						Mode:      gui.TextModeWrap,
						TextStyle: footerStyle,
						Sizing:    gui.FillFit,
					}),
				},
			}),
		},
	})
}

func aboutIcon() gui.View {
	// Simple app icon stand-in (no bundled asset yet).
	return gui.Svg(gui.SvgCfg{
		Width:  64,
		Height: 64,
		SvgData: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
  <defs>
    <linearGradient id="g" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#7DD3FC"/>
      <stop offset="100%" stop-color="#2563EB"/>
    </linearGradient>
  </defs>
  <rect x="6" y="6" width="52" height="52" rx="14" fill="url(#g)"/>
  <path d="M22 42 L22 22 L34 22 Q42 22 42 30 Q42 36 36 37 L43 44 L38 44 L32 38 L27 38 L27 42 Z M27 26 L27 34 L33 34 Q37 34 37 30 Q37 26 33 26 Z" fill="white"/>
</svg>`,
	})
}
