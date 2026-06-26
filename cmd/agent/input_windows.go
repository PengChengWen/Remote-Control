//go:build windows

package main

import (
	"image"
	"strings"

	"golang.org/x/sys/windows"

	"remote-control/internal/protocol"
)

const (
	mouseEventFLeftDown   = 0x0002
	mouseEventFLeftUp     = 0x0004
	mouseEventFRightDown  = 0x0008
	mouseEventFRightUp    = 0x0010
	mouseEventFMiddleDown = 0x0020
	mouseEventFMiddleUp   = 0x0040
	mouseEventFWheel      = 0x0800

	keyEventFKeyUp = 0x0002
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procKeybdEvent   = user32.NewProc("keybd_event")
	procVkKeyScanW   = user32.NewProc("VkKeyScanW")
)

func handleInput(event protocol.InputEvent, bounds image.Rectangle, info protocol.ScreenInfo) {
	switch event.Event {
	case "mouse_move":
		moveMouse(event, bounds, info)
	case "mouse_down":
		moveMouse(event, bounds, info)
		mouseButton(event.Button, true)
	case "mouse_up":
		moveMouse(event, bounds, info)
		mouseButton(event.Button, false)
	case "double_click":
		moveMouse(event, bounds, info)
		mouseButton("left", true)
		mouseButton("left", false)
		mouseButton("left", true)
		mouseButton("left", false)
	case "mouse_wheel":
		moveMouse(event, bounds, info)
		wheelDelta := -event.DeltaY
		if wheelDelta > 0 {
			mouseEvent(mouseEventFWheel, uint32(wheelDelta))
		} else if wheelDelta < 0 {
			mouseEvent(mouseEventFWheel, uint32(int32(wheelDelta)))
		}
	case "key_down":
		keyDown(event.Key)
	case "key_up":
		keyUp(event.Key)
	}
}

func moveMouse(event protocol.InputEvent, bounds image.Rectangle, info protocol.ScreenInfo) {
	if info.Width <= 0 || info.Height <= 0 {
		return
	}
	x := bounds.Min.X + event.X*bounds.Dx()/info.Width
	y := bounds.Min.Y + event.Y*bounds.Dy()/info.Height
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

func mouseButton(button string, down bool) {
	switch strings.ToLower(button) {
	case "right":
		if down {
			mouseEvent(mouseEventFRightDown, 0)
		} else {
			mouseEvent(mouseEventFRightUp, 0)
		}
	case "middle":
		if down {
			mouseEvent(mouseEventFMiddleDown, 0)
		} else {
			mouseEvent(mouseEventFMiddleUp, 0)
		}
	default:
		if down {
			mouseEvent(mouseEventFLeftDown, 0)
		} else {
			mouseEvent(mouseEventFLeftUp, 0)
		}
	}
}

func mouseEvent(flags uintptr, data uint32) {
	procMouseEvent.Call(flags, 0, 0, uintptr(data), 0)
}

func keyDown(key string) {
	if vk, ok := modifierVK(key); ok {
		keyEvent(vk, false)
		return
	}
	if vk, ok := specialVK(key); ok {
		tapVirtualKey(vk)
		return
	}
	if len([]rune(key)) == 1 {
		tapChar([]rune(key)[0])
	}
}

func keyUp(key string) {
	if vk, ok := modifierVK(key); ok {
		keyEvent(vk, true)
	}
}

func tapChar(ch rune) {
	ret, _, _ := procVkKeyScanW.Call(uintptr(ch))
	if int16(ret) == -1 {
		return
	}
	vk := byte(ret & 0xff)
	shiftState := byte((ret >> 8) & 0xff)

	if shiftState&1 != 0 {
		keyEvent(0x10, false)
	}
	if shiftState&2 != 0 {
		keyEvent(0x11, false)
	}
	if shiftState&4 != 0 {
		keyEvent(0x12, false)
	}

	tapVirtualKey(vk)

	if shiftState&4 != 0 {
		keyEvent(0x12, true)
	}
	if shiftState&2 != 0 {
		keyEvent(0x11, true)
	}
	if shiftState&1 != 0 {
		keyEvent(0x10, true)
	}
}

func tapVirtualKey(vk byte) {
	keyEvent(vk, false)
	keyEvent(vk, true)
}

func keyEvent(vk byte, up bool) {
	flags := uintptr(0)
	if up {
		flags = keyEventFKeyUp
	}
	procKeybdEvent.Call(uintptr(vk), 0, flags, 0)
}

func modifierVK(key string) (byte, bool) {
	switch key {
	case "Shift":
		return 0x10, true
	case "Control":
		return 0x11, true
	case "Alt":
		return 0x12, true
	case "Meta", "OS":
		return 0x5B, true
	default:
		return 0, false
	}
}

func specialVK(key string) (byte, bool) {
	switch key {
	case "Enter":
		return 0x0D, true
	case "Backspace":
		return 0x08, true
	case "Tab":
		return 0x09, true
	case "Escape":
		return 0x1B, true
	case "Delete":
		return 0x2E, true
	case "Home":
		return 0x24, true
	case "End":
		return 0x23, true
	case "PageUp":
		return 0x21, true
	case "PageDown":
		return 0x22, true
	case "ArrowLeft":
		return 0x25, true
	case "ArrowUp":
		return 0x26, true
	case "ArrowRight":
		return 0x27, true
	case "ArrowDown":
		return 0x28, true
	case " ":
		return 0x20, true
	default:
		return 0, false
	}
}
