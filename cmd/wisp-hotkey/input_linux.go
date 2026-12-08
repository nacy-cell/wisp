//go:build linux

package main

import (
	"errors"
	"os/exec"
	"strings"
)

const inputText = "记一条念头，回车保存"

func promptText() (string, error) {
	dialogs := []struct {
		name string
		args []string
	}{
		{name: "zenity", args: []string{"--entry", "--title=wisp", "--text=" + inputText}},
		{name: "yad", args: []string{"--entry", "--title=wisp", "--text=" + inputText}},
		{name: "kdialog", args: []string{"--title", "wisp", "--inputbox", inputText}},
	}

	for _, dialog := range dialogs {
		path, err := exec.LookPath(dialog.name)
		if err != nil {
			continue
		}
		out, err := exec.Command(path, dialog.args...).Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
				return "", nil // The user cancelled.
			}
			return "", err
		}
		return strings.TrimRight(string(out), "\r\n"), nil
	}

	return "", errors.New("no input dialog found; install zenity, yad, or kdialog")
}
