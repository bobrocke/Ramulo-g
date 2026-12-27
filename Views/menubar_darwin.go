//go:build darwin

package views

import "github.com/go-gui-org/go-gui/gui"

// windowMenubar returns nil on macOS: the native menubar is installed
// by the controller.
func windowMenubar(w *gui.Window) gui.View {
	return nil
}
