//go:build darwin

package main

import "golang.design/x/hotkey"

const (
	hotkeyLabel = "Ctrl+Option+W"
	hotkeyHint  = "grant Accessibility (Input Monitoring) permission in System Settings > Privacy & Security"
)

func newHotkey() *hotkey.Hotkey {
	return hotkey.New([]hotkey.Modifier{hotkey.ModCtrl, hotkey.ModOption}, hotkey.KeyW)
}
