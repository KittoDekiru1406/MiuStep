package main

import (
	"encoding/json"
	"errors"
	"miustep/internal/audio"
	"miustep/internal/config"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

type Settings = config.Settings

var defaults = config.Defaults
var preferences atomic.Pointer[Settings]
var paused, quitting, replacing, hotkeyOK atomic.Bool
var configLock sync.Mutex
var configFile string

func init() { preferences.Store(&defaults) }
func loadSettings() bool {
	dir, err := os.UserConfigDir()
	if err != nil {
		return true
	}
	configFile = filepath.Join(dir, "MiuStep", "settings.json")
	b, err := os.ReadFile(configFile)
	s := defaults
	if err != nil || json.Unmarshal(b, &s) != nil || !s.Valid() {
		return true
	}
	preferences.Store(&s)
	return false
}
func change(edit func(*Settings)) error {
	configLock.Lock()
	defer configLock.Unlock()
	old := preferences.Load()
	s := *old
	edit(&s)
	if !s.Valid() || configFile == "" {
		return errors.New("invalid settings")
	}
	if s.Shortcut != old.Shortcut {
		replacing.Store(false)
	}
	if old.Startup != s.Startup {
		if err := config.Login(configFile, s.Startup); err != nil {
			return err
		}
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	if err := config.AtomicWrite(configFile, b); err != nil {
		if old.Startup != s.Startup {
			_ = config.Login(configFile, old.Startup)
		}
		return err
	}
	preferences.Store(&s)
	if updates != nil && old.AutoUpdates != s.AutoUpdates {
		if s.AutoUpdates {
			updates.Enable(func() bool { return preferences.Load().AutoUpdates })
		} else {
			updates.StopAuto()
		}
	}
	if !s.Sound || s.Volume == 0 || s.MotionSound != old.MotionSound || s.VoiceVolume != old.VoiceVolume || s.MotionVolume != old.MotionVolume || s.TapVolume != old.TapVolume {
		audio.Silence()
	}
	return nil
}

var pauseChanged func()

func setPause(on bool) {
	replacing.Store(false)
	if paused.Swap(on) != on && pauseChanged != nil {
		pauseChanged()
	}
	if on {
		audio.Silence()
	}
}

func localized(english, vietnamese string) string {
	if preferences.Load().Language == "vi" {
		return vietnamese
	}
	return english
}
