# AGENTS.md — Ramulo-g

## Project Overview

Ramulo is a Homebrew utility application built with [go-gui](https://github.com/go-gui-org/go-gui) (hybrid-mode GUI framework for
Go — pure Go UI, no HTML/JS). It is a Go translation of the Swift/SwiftUI
Ramulo app.

## Stack

- **Go 1.27.5** (`go 1.27.5` in go.mod)
- **go-gui v0.101.0** — GUI toolkit. Do not downgrade; the API used in this
  repo (`gui.NewApp`, `backend.RunApp`, `gui.State[T]`, `gui.Opt[T]`) is the
  current-generation API and differs from older `backend.Run(w)` examples.

## Commands

- `go build ./...` — compile (pure Go; Metal backend on darwin).
- `go run .` — run the app.
- `go test ./...` — model tests and the window integration test.
- `go vet ./...` — static checks.
- `go mod tidy` — tidy module requirements.

## Layout

A single `package main`, split by role:

```
main.go          # appVersion, App state, main() window setup
state.go         # SelectedFormula, commands, menubar refresh, selection updates
workflow.go      # background load/delete flows, delete dialog request + confirm
brew_models.go   # brew info JSON models, dependency graph, deletion options
brew_client.go   # brew CLI wrapper (info --json=v2 --installed, uninstall)
main_view.go     # mainView, progressRow
content_view.go  # package columns, dependency map, rows, delete dialog content
about.go         # openURL, openAboutWindow, aboutView
menubar_darwin.go # //go:build darwin — native macOS menubar (setupMenubar, refreshMenubar, windowMenubar)
menubar_other.go  # //go:build !darwin — in-window Menubar view
brew_models_test.go # model + helper unit tests
view_test.go     # window integration test
README.md        # overview and commands
```

Keep responsibilities separated by file: model files must not import
`gui`; views read `gui.State[App](w)` and call handler funcs; handlers
mutate the `App` through `gui.State[App](w)`. Avoid new packages or
adapter layers unless the app grows well beyond its current size.

## Conventions

- **View pattern**: `mainView(w *gui.Window) gui.View` is installed via
  `w.UpdateView(mainView)` in `WindowCfg.OnInit`.
- **State**: app state lives in `App`, stored in `WindowCfg.State` and accessed
  with `gui.State[App](w)`. Mutations from callbacks happen through that
  pointer, then `ctx.Consume()`. Background goroutines must post results back
  with `w.QueueCommand` followed by `w.InvalidateLayout()`.
- **Platform split**: macOS gets a native menu bar (`*gui.App.SetNativeMenubar`)
  and `windowMenubar` returns nil; other platforms get an in-window
  `gui.Menubar` view prepended in `mainView`. Keep both menubar files' menu
  actions in sync.
- **Menu item IDs / commands**: commands are registered in `registerCommands`
  (`package.delete`, `package.delete.context`). The Darwin native menu item's
  `ID` must equal the command ID so the app's action callback dispatches to the
  command; `refreshMenubar` rebuilds the native menubar when the command's
  availability changes. The in-window menubar uses `CommandID` so disabled
  state follows `Command.CanExecute` every frame.
- **Theming**: windows follow system appearance via
  `w.FollowSystemAppearance(gui.ThemeLight.WithBorders(true), gui.ThemeDark.WithBorders(true))`.
  Use theme roles (`gui.CurrentTheme().N4/B1/...`) and `gui.Some[T]`/`gui.SomeF` for optional
  config fields, never raw pointers.
- **Widget IDs**: required for focusable/scrollable widgets and any
  state-keyed widget (inputs, scroll containers). e.g. `ID: "click-btn"`.
  Compose with `gui.ScopeID`/`gui.ScopeIDN`; a leaf containing `:` is absolute.
  Integration tests reference these IDs.
- **Build tags** must stay on the menubar files (`darwin` / `!darwin`); any
  platform build must have exactly one implementation of `setupMenubar`,
  `refreshMenubar`, and `windowMenubar`.
- Indents are two spaces
- Use idiomatic Go
