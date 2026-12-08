//go:build windows

package main

import "golang.design/x/hotkey"

const (
	hotkeyLabel = "Ctrl+Alt+W"
	hotkeyHint  = "another application may already be using this hotkey"
)

func newHotkey() *hotkey.Hotkey {
	return hotkey.New([]hotkey.Modifier{hotkey.ModCtrl, hotkey.ModAlt}, hotkey.KeyW)
}
