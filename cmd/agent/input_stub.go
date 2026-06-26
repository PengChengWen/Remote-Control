//go:build !windows

package main

import (
	"image"

	"remote-control/internal/protocol"
)

func handleInput(event protocol.InputEvent, bounds image.Rectangle, info protocol.ScreenInfo) {}
