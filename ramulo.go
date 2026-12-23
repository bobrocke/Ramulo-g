package main

import (
  "github.com/go-gui-org/go-gui/gui"
  "github.com/go-gui-org/go-gui/gui/backend"
)

const appVersion = "0.1.0"

type App struct{}

func main() {
  app := gui.NewApp()

  w := gui.NewWindow(gui.WindowCfg{
    State:  &App{},
    Title:  "Ramulo",
    Width:  900,
    Height: 600,
    OnInit: func(w *gui.Window) {
      setupMenubar(app, w)
      w.FollowSystemAppearance(
        gui.ThemeLight.WithBorders(true),
        gui.ThemeDark.WithBorders(true),
      )
      w.UpdateView(mainView)
    },
  })

  backend.RunApp(app, w)
}

func mainView(w *gui.Window) gui.View {
  theme := gui.CurrentTheme()
  content := []gui.View{}

  if bar := windowMenubar(w); bar != nil {
    content = append(content, bar)
  }

  titleStyle := theme.TextStyleDisplay
  subStyle := theme.TextStyleBody
  subStyle.Color = theme.TextStyleSecondary.Color

  content = append(content,
    gui.Column(gui.ContainerCfg{
      Sizing:  gui.FillFill,
      HAlign:  gui.HAlignCenter,
      VAlign:  gui.VAlignMiddle,
      Spacing: gui.SpacingPx(8),
      Content: []gui.View{
        gui.Text(gui.TextCfg{
          Text:      "Ramulo",
          TextStyle: titleStyle,
        }),
        gui.Text(gui.TextCfg{
          Text:      "Tend your tools.",
          TextStyle: subStyle,
        }),
      },
    }),
  )

  return gui.Column(gui.ContainerCfg{
    Sizing:  gui.FillFill,
    Spacing: gui.NoSpacing,
    Content: content,
  })
}
