# AGENTS.md — Ramulo-g

## Project Overview

Ramulo is a Homebrew utility application built with [go-gui](https://github.com/go-gui-org/go-gui) (hybrid-mode GUI framework for
Go — pure Go UI, no HTML/JS).

## Stack

- **Go 1.27.5** (`go 1.27.5` in go.mod)
- **go-gui v0.101.0** — GUI toolkit. Do not downgrade; the API used in this
  repo (`gui.NewApp`, `backend.RunApp`, `gui.State[T]`, `gui.Opt[T]`) is the
  current-generation API and differs from older `backend.Run(w)` examples.

## Commands

- `go build ./...` — compile (CGo; on darwin this is Metal backend).
- `go run .` — run the app.
- `go test ./...` — tests (none yet; add them as features land).
- `go vet ./...` — static checks.
- `go mod tidy` — 

## Layout

```
ramulo.go          # package main: App state, main(), mainView(w *gui.Window) gui.View
menubar_darwin.go    # //go:build darwin — native macOS menu bar (setupMenubar)
menubar_other.go     # //go:build !darwin — in-window Menubar view (windowMenubar)
README.md            # minimal
```

## Conventions

- **View pattern**: every screen is a `func mainView(w *gui.Window) gui.View`
  installed via `w.UpdateView(mainView)` in `WindowCfg.OnInit`.
- **State**: app state lives in a struct stored in `WindowCfg.State`, accessed
  with `gui.State[App](w)`; mutations from callbacks happen through that
  pointer, then `ctx.Consume()`.
- **Platform split**: macOS gets a native menu bar (`*gui.App.SetNativeMenubar`)
  and `windowMenubar` returns nil; other platforms get an in-window
  `gui.Menubar` view prepended in `mainView`. Keep both files' menu actions
  in sync.
- **Menu item IDs** are stable string IDs (e.g. `file.new`, `file.quit`)
  passed to `OnAction`. Darwin uses `file.*` prefixed IDs; the in-window bar
  currently uses bare `new`/`open`/`quit` — keep terminology consistent when
  wiring actions.
- **Theming**: dark theme set at startup via
  `gui.SetTheme(gui.ThemeDark.WithBorders(true))`. Use theme roles
  (`gui.CurrentTheme().N4/B1/...`) and `gui.Some[T]`/`gui.SomeF` for optional
  config fields, never raw pointers.
- **Widget IDs**: required for focusable/scrollable widgets and any
  state-keyed widget (inputs, scroll containers). e.g. `ID: "click-btn"`.
- **Build tags** must stay on the menubar files (`darwin` / `!darwin`); the
  build on any platform must have exactly one implementation of both
  `setupMenubar` and `windowMenubar`.
- Indents are two spaces
- Use idiomatic Go
