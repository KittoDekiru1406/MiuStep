package main

import (
	"bytes"

	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSettingsAPI(t *testing.T) {
	old, path := preferences.Load(), configFile
	t.Cleanup(func() { preferences.Store(old); configFile = path; pause(false); hotkeyOK.Store(false) })
	configFile = filepath.Join(t.TempDir(), "settings.json")
	const origin = "http://127.0.0.1:4817"
	handler := handler(origin, "valid")
	request := func(path, from, key string, s Settings) int {
		b, _ := json.Marshal(s)
		req := httptest.NewRequest("POST", origin+path, bytes.NewReader(b))
		req.Header.Set("Origin", from)
		req.Header.Set("X-Miu", key)
		w := httptest.NewRecorder()
		handler(w, req)
		return w.Code
	}
	s := defaults
	s.Size = 142
	for _, path := range []string{"/performance", "/focus?minutes=15", "/resume"} {
		if request(path, origin, "wrong", s) != 403 || request(path, origin, "valid", s) != 200 {
			t.Fatal("access", path)
		}
	}
	if paused.Load() || request("/focus?minutes=-1", origin, "valid", s) != 400 {
		t.Fatal("focus validation")
	}
	for _, op := range []string{"check", "download", "cancel", "reveal", "install"} {
		if request("/updates/"+op, origin, "invalid", s) != 403 || request("/updates/"+op, "https://example.org", "valid", s) != 403 {
			t.Fatal("unprotected update route", op)
		}
	}
	if request("/sample/thunder", origin, "wrong", s) != 403 || request("/sample/thunder", origin, "valid", s) != 200 || request("/sample/unknown", origin, "valid", s) != 404 {
		t.Fatal("sample access")
	}

	for _, bad := range []string{"frame=121", "frame=-8", "frame=x", "direction=-1", "direction=9", "angle=-1", "angle=360", "portrait=1", "draft=1"} {
		if request("/preview?pet=golden&coat=0&action=roll&"+bad, origin, "valid", s) != 400 {
			t.Fatal("accepted invalid preview", bad)
		}
	}
	s.Coat = 2
	if request("/save", origin, "bad", s) != 403 || request("/save", "https://example.org", "valid", s) != 403 {
		t.Fatal("unauthorized")
	}
	if _, err := os.Stat(configFile); !os.IsNotExist(err) {
		t.Fatal("unexpected write")
	}
	if request("/save", origin, "valid", s) != 200 || *preferences.Load() != s {
		t.Fatal("save")
	}
	var decoded Settings
	b, _ := os.ReadFile(configFile)
	if json.Unmarshal(b, &decoded) != nil || decoded != s {
		t.Fatal("roundtrip")
	}
	for _, bad := range []func(*Settings){
		func(s *Settings) { s.Language = "invalid" }, func(s *Settings) { s.Size = 185 }, func(s *Settings) { s.Volume = 101 }, func(s *Settings) { s.Shortcut = "A" }, func(s *Settings) { s.Marker = "unknown" }, func(s *Settings) { s.Coat = -1 }} {
		v := s
		bad(&v)
		if request("/save", origin, "valid", v) != 400 || *preferences.Load() != s {
			t.Fatal(v)
		}
	}
	if request("/replace", origin, "valid", s) != 409 {
		t.Fatal("unsafe replacement")
	}
	// A stale settings window must never re-arm after the guard restored
	// the pointer, even when a shortcut failed or two requests arrive.
	replacing.Store(true)
	if request("/restore", origin, "wrong", s) != 403 || !replacing.Load() {
		t.Fatal("unauthorized restore")
	}
	for i := 0; i < 2; i++ {
		if request("/restore", origin, "valid", s) != 200 || replacing.Load() || paused.Load() {
			t.Fatal("restore must be unconditional and idempotent")
		}
	}
	hotkeyOK.Store(true)
	if runtime.GOOS != "windows" {
		for i := 0; i < 2; i++ {
			if request("/replace", origin, "valid", s) != 200 || !replacing.Load() {
				t.Fatal("enable requests must not toggle")
			}
		}
		replacing.Store(false) // Guard or menu restored while settings were stale.
		if request("/restore", origin, "valid", s) != 200 || replacing.Load() {
			t.Fatal("stale restore re-armed replacement")
		}
	} else if request("/replace", origin, "valid", s) != 409 || replacing.Load() {
		t.Fatal("unsupported replacement on Windows")
	}
	replacing.Store(true)
	request("/pause", origin, "valid", s)
	if !paused.Load() || replacing.Load() {
		t.Fatal("pause")
	}
	request("/reset", origin, "valid", s)
	if paused.Load() || replacing.Load() || *preferences.Load() != defaults {
		t.Fatal("reset")
	}
}

func TestUpgradeFrom02(t *testing.T) {
	dir := t.TempDir()
	old, path := preferences.Load(), configFile
	t.Cleanup(func() { preferences.Store(old); configFile = path })
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData", "APPDATA"} {
		t.Setenv(name, dir)
	}
	base, err := os.UserConfigDir()
	if err != nil || !strings.HasPrefix(base, dir) {
		t.Fatal("isolated profile unavailable")
	}
	file := filepath.Join(base, "MiuStep", "settings.json")
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`{"Coat":2,"Size":132,"QuietMotion":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	if loadSettings() {
		t.Fatal("discarded old profile")
	}
	s := preferences.Load()
	if s.Language != "en" || s.Coat != 2 || s.Size != 132 || !s.QuietMotion || s.Pet != "bobtail" || s.Opacity != 100 {
		t.Fatal(s)
	}
}

func TestUpgradeFrom010(t *testing.T) {
	old, path := preferences.Load(), configFile
	t.Cleanup(func() { preferences.Store(old); configFile = path })
	dir := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData", "APPDATA"} {
		t.Setenv(name, dir)
	}
	base, err := os.UserConfigDir()
	if err != nil || !strings.HasPrefix(base, dir) {
		t.Fatal("isolated profile unavailable")
	}
	file := filepath.Join(base, "MiuStep", "settings.json")
	profile := []byte(`{"Pet":"shiba","Coat":2,"SavedCoats":[1,2,0,1,2],"Size":143,"Language":"vi","MotionSound":true,"Sound":true,"Volume":18,"Marker":"paw","Shortcut":"J"}`)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, profile, 0600); err != nil {
		t.Fatal(err)
	}
	if loadSettings() {
		t.Fatal("unexpected first run")
	}
	s := preferences.Load()
	if s.Performance != "auto" || s.VoiceVolume != 100 || s.TapVolume != 100 || s.MotionVolume != 100 || s.LargeMarker || s.HideFullscreen || s.Exclusions != "" {
		t.Fatal("old preferences must keep sounds and automatic power defaults")
	}
	if s.Language != "vi" || s.Pet != "shiba" || s.Coat != 2 || s.Size != 143 || !s.Sound || !s.MotionSound || s.Volume != 18 || s.Shortcut != "J" || s.Marker != "paw" || s.SavedCoats[4] != 2 {
		t.Fatal(s)
	}
	b, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(b, profile) {
		t.Fatal("upgrade rewrote profile on launch")
	}
}
