//go:build windows || linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

func showSettings() {
	if settingsURL == "" {
		return
	}
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", settingsURL)
	default:
		c = exec.Command("xdg-open", settingsURL)
	}
	go func() {
		if c.Run() != nil {
			fmt.Fprintln(os.Stderr, "Cannot open settings. Relaunch with -no-open to get a temporary local URL.")
		}
	}()
}
