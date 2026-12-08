//go:build linux

package main

import "golang.design/x/hotkey"

const (
	hotkeyLabel = "Ctrl+Alt+W"
	hotkeyHint  = "requires an X11 session with DISPLAY set; Wayland without XWayland is unsupported"
)

func newHotkey() *hotkey.Hotkey {
	return hotkey.New([]hotkey.Modifier{hotkey.ModCtrl, hotkey.Mod1}, hotkey.KeyW)
}
