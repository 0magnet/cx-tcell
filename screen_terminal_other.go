//go:build !js

package cxtcell

import "github.com/gdamore/tcell/v3"

// screenTerminalNew returns a screen on the terminal of the process.
func screenTerminalNew() (tcell.Screen, error) { return tcell.NewScreen() }
