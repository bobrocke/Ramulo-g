//go:build !darwin

package controllers

import "github.com/go-gui-org/go-gui/gui"

func SetupMenubar(app *gui.App, w *gui.Window, openAbout func(*gui.App)) {}

// RefreshMenubar is a no-op: the in-window menubar reads command state
// every frame, so the Delete Package item disables itself.
func RefreshMenubar(app *gui.App, w *gui.Window) {}
