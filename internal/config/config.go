// Package config defines persisted preferences and per-user login entries.
package config

import (
	"encoding/xml"
	"errors"
	"fmt"
	"miustep/internal/animation"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Settings struct {
	Language    string
	AutoUpdates bool
	animation.Behavior
	SavedCoats                               [len(Library)]int
	Opacity                                  int
	Size, Coat, Volume                       int
	Position, Marker, Shortcut               string
	QuietMotion, Sound, MotionSound, Startup bool
}

var Defaults = Settings{Language: "en", Behavior: animation.Behavior{Pet: animation.Bobtail}, Opacity: 100, Size: 96, Volume: 35, Position: "auto", Marker: "dot", Shortcut: "M"}

// Slots are persisted in this order. Append new species without reordering.
var Library = [...]animation.Species{animation.Bobtail, animation.Shiba, animation.Rabbit, animation.Shorthair, animation.Golden, animation.Storm}

func (s Settings) Index() int {
	for i, pet := range Library {
		if s.Pet == pet {
			return i
		}
	}
	return -1
}
func (s *Settings) Choose(i int) {
	if i < 0 || i >= len(Library) || i == s.Index() {
		return
	}
	s.SavedCoats[s.Index()] = s.Coat
	s.Pet = Library[i]
	s.Coat = s.SavedCoats[i]
}
func (s Settings) Valid() bool {
	for _, coat := range s.SavedCoats {
		if coat < 0 || coat >= animation.PaletteCount() {
			return false
		}
	}
	return (s.Language == "en" || s.Language == "vi") && s.Pet.Valid() && s.Opacity >= 30 && s.Opacity <= 100 && s.Pace >= -1 && s.Pace <= 1 && s.Size >= 64 && s.Size <= 184 && s.Volume >= 0 && s.Volume <= 100 && s.Coat >= 0 && s.Coat < animation.PaletteCount() &&
		(s.Position == "auto" || s.Position == "left" || s.Position == "right") &&
		(s.Marker == "dot" || s.Marker == "ring" || s.Marker == "paw") && (s.Shortcut == "M" || s.Shortcut == "J")
}
func AtomicWrite(path string, b []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".miu-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func Login(configFile string, enable bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	var path, body string
	switch runtime.GOOS {
	case "darwin":
		path = filepath.Join(home, "Library", "LaunchAgents", "local.miustep.desktop.plist")
		var escaped strings.Builder
		if err = xml.EscapeText(&escaped, []byte(exe)); err != nil {
			return err
		}
		body = fmt.Sprintf(`<plist version="1.0"><dict><key>Label</key><string>local.miustep.desktop</string><key>ProgramArguments</key><array><string>%s</string><string>-login</string></array><key>RunAtLoad</key><true/></dict></plist>`, escaped.String())
	case "windows":
		path = filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "MiuStep.cmd")
		if strings.ContainsAny(exe, "%!\r\n") {
			return errors.New("unsupported path")
		}
		body = "@echo off\r\nstart \"\" \"" + exe + "\" -login\r\n"
	default:
		path = filepath.Join(filepath.Dir(filepath.Dir(configFile)), "autostart", "miustep.desktop")
		if strings.ContainsAny(exe, "\n\r\\`$\"%") {
			return errors.New("unsupported path")
		}
		body = "[Desktop Entry]\nType=Application\nName=MiuStep\nExec=\"" + exe + "\" -login\n"
	}
	if enable {
		return AtomicWrite(path, []byte(body))
	}
	if err = os.Remove(path); os.IsNotExist(err) {
		return nil
	}
	return err
}
