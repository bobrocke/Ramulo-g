# AGENTS.md — Ramulo-g

## Project Overview

Ramulo is a Homebrew utility application built with [go-gui](https://github.com/go-gui-org/go-gui) (hybrid-mode GUI framework for
Go — pure Go UI, no HTML/JS). It is a Go translation of the Swift/SwiftUI
Ramulo app.

## Stack

- **Go 1.27.5** (`go 1.27.5` in go.mod)
- **go-gui v0.102.0** — GUI toolkit. Do not downgrade; the API used in this
  repo (`gui.NewApp`, `backend.RunApp`, `gui.State[T]`, `gui.Opt[T]`) is the
  current-generation API and differs from older `backend.Run(w)` examples.

## Commands

- `go build ./...` — compile (pure Go; Metal backend on darwin).
- `go run .` — run the app.
- `go test ./...` — model tests and the window integration test.
- `go vet ./...` — static checks.
- `go mod tidy` — tidy module requirements.

## Layout

MVC layout: root `package main` only wires the app; `Models`,
`Controllers`, and `Views` are separate packages.

```
main.go                   # main() window setup and wiring
Models/
  brew_models.go          # brew info JSON models, dependency graph, deletion options
  brew_client.go          # brew CLI wrapper (info --json=v2 --installed, uninstall)
  brew_models_test.go     # model + helper unit tests
Controllers/
  state.go                # App state, SelectedFormula, commands, selection updates
  workflow.go             # background load/delete flows, delete dialog request + confirm
  menubar_darwin.go       # //go:build darwin — native macOS menubar setup/refresh
  menubar_other.go        # //go:build !darwin — menubar setup/refresh no-ops
Views/
  main.go                 # MainView, progressRow
  content.go              # package columns, dependency map, rows, DeleteDialogContent
  about.go                # openURL, OpenAboutWindow, AboutView
  menubar_darwin.go       # //go:build darwin — windowMenubar returns nil
  menubar_other.go        # //go:build !darwin — in-window Menubar view
  view_test.go            # window integration test
README.md                 # overview and commands
```

Dependency direction: `main` imports `Controllers` and `Views`;
`Views` imports `Controllers` and `Models`; `Controllers` imports
`Models` only. Model files must not import `gui`. Views read
`gui.State[controllers.App](w)` and call controller actions; controllers
mutate `App` through `gui.State[controllers.App](w)`. Views are injected
into controllers through callbacks (e.g. the delete dialog view builder
passed to `RegisterCommands`, the about-window opener passed to
`SetupMenubar`) so `Controllers` never imports `Views`.

## Conventions

- **View pattern**: `views.MainView(w *gui.Window) gui.View` is installed via
  `w.SetView(views.MainView)` in `WindowCfg.OnInit`.
- **State**: app state lives in `controllers.App`, stored in `WindowCfg.State`
  and accessed with `gui.State[controllers.App](w)`. Mutations from callbacks
  happen through that pointer, then `ctx.Consume()`. Background goroutines
  must post results back with `w.QueueCommand` followed by
  `w.InvalidateLayout()`.
- **Platform split**: macOS gets a native menu bar (`*gui.App.SetNativeMenubar`)
  in `Controllers/menubar_darwin.go` and `views.windowMenubar` returns nil;
  other platforms get controller no-ops and an in-window `gui.Menubar` view in
  `Views/menubar_other.go` prepended in `MainView`. Keep both menubar files'
  menu actions in sync.
- **Menu item IDs / commands**: commands are registered in
  `controllers.RegisterCommands` (`package.delete`, `package.delete.context`).
  The Darwin native menu item's `ID` must equal the command ID so the app's
  action callback dispatches to the command; `RefreshMenubar` rebuilds the
  native menubar when the command's availability changes. The in-window
  menubar uses `CommandID` so disabled state follows `Command.CanExecute`
  every frame.
- **Theming**: windows follow system appearance via
  `w.FollowSystemAppearance(gui.ThemeLight.WithBorders(true), gui.ThemeDark.WithBorders(true))`.
  Use theme roles (`gui.CurrentTheme().N4/B1/...`) and `gui.Some[T]`/`gui.SomeF` for optional
  config fields, never raw pointers.
- **Widget IDs**: required for focusable/scrollable widgets and any
  state-keyed widget (inputs, scroll containers). e.g. `ID: "click-btn"`.
  Compose with `gui.ScopeID`/`gui.ScopeIDN`; a leaf containing `:` is absolute.
  Integration tests reference these IDs.
- **Build tags** must stay on the menubar files (`darwin` / `!darwin`); any
  platform build must have exactly one implementation of `SetupMenubar`,
  `RefreshMenubar`, and `windowMenubar`.
- Indents are two spaces
- Use idiomatic Go
