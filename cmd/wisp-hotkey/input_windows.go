//go:build windows

package main

import (
	"os/exec"
	"strings"
	"syscall"
)

const inputScript = `
try { [Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false) } catch {}
Add-Type -AssemblyName Microsoft.VisualBasic
[Microsoft.VisualBasic.Interaction]::InputBox('记一条念头，回车保存', 'wisp')
`

func promptText() (string, error) {
	cmd := exec.Command(
		"powershell.exe",
		"-NoProfile",
		"-STA",
		"-WindowStyle", "Hidden",
		"-Command", inputScript,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}
