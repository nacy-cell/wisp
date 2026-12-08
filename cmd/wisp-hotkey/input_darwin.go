//go:build darwin

package main

import (
	"os/exec"
	"strings"
)

const inputScript = `
try
	set r to display dialog "记一条念头" default answer "" with title "wisp" buttons {"取消", "记录"} default button "记录"
	return text returned of r
on error number -128
	return ""
end try
`

func promptText() (string, error) {
	out, err := exec.Command("osascript", "-e", inputScript).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}
