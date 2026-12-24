# Ramulo-g

Ramulo: Tend your tools.

A friendly macOS app for managing your Homebrew packages, built with [go-gui](https://github.com/go-gui-org/go-gui) (pure Go UI — no HTML/JS). This is a Go translation of the Swift/SwiftUI Ramulo app.

## Features

- Browse installed formulae and casks as a dependency map: root packages in the first column, and each selected package's dependencies in the next columns, so you can tell what's safe to remove.
- Delete a package from the Edit menu (⌘⌫) or a row's context menu.
- Preview deletion with options that depend on what the package depends on and what depends on it.
- Runs the same `brew` commands you would type (`brew info --json=v2 --installed`, `brew uninstall --ignore-dependencies`).
- About window with version and update link.

## Requirements

- Go 1.27.5
- Homebrew at `/opt/homebrew/bin/brew` or `/usr/local/bin/brew`

## Commands

```sh
make build   # go build -o Ramulo .
make run     # go run .
make vet     # go vet ./...
make test    # go test ./...
```

## Disclaimer

Ramulo is an independent project and is not affiliated with or endorsed by Homebrew.
