package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAtomicWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	for _, v := range []string{"first", "next"} {
		if err := AtomicWrite(path, []byte(v)); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(path)
		if err != nil || string(b) != v {
			t.Fatal("wrong contents")
		}
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Fatal("leftover partial write")
	}
}
func TestLoginEntry(t *testing.T) {
	// Use a disposable profile, never register a job with a service manager.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("APPDATA", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, "MiuStep", "settings.json")
	entry := filepath.Join(home, "autostart", "miustep.desktop")
	switch runtime.GOOS {
	case "darwin":
		entry = filepath.Join(home, "Library", "LaunchAgents", "local.miustep.desktop.plist")
	case "windows":
		entry = filepath.Join(home, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "MiuStep.cmd")
	}
	if err := Login(path, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(entry); err != nil {
		t.Fatal(err)
	}
	if err := Login(path, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(entry); !os.IsNotExist(err) {
		t.Fatal("startup file retained")
	}
}

func TestRememberEachPet(t *testing.T) {
	s := Defaults
	s.Coat = 2
	s.Choose(1)
	if s.Coat != 0 {
		t.Fatal(s)
	}
	s.Coat = 1
	s.Choose(2)
	s.Choose(0)
	if s.Coat != 2 || !s.Valid() {
		t.Fatal(s)
	}
	s.Choose(1)
	if s.Coat != 1 {
		t.Fatal(s)
	}
	s.SavedCoats[2] = -1
	if s.Valid() {
		t.Fatal("corrupt palette accepted")
	}
}

func TestUpgradeLibrary(t *testing.T) {
	s := Defaults
	if err := json.Unmarshal([]byte(`{"Pet":"rabbit","Coat":2,"SavedCoats":[2,1,0]}`), &s); err != nil {
		t.Fatal(err)
	}
	s.Choose(4)
	if !s.Valid() || s.Pet != "golden" || s.Coat != 0 {
		t.Fatal(s)
	}
	s.Coat = 1
	s.Choose(2)
	if s.Coat != 2 {
		t.Fatal(s)
	}
	s.Choose(4)
	if s.Coat != 1 || s.SavedCoats[0] != 2 {
		t.Fatal(s)
	}
}
