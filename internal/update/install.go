package update

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"miustep/internal/config"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func Directory() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "MiuStep", "updates")
}
func checkFile(dir, v string) (string, error) {
	name := Filename(runtime.GOOS, runtime.GOARCH)
	data, err := os.ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		return "", err
	}
	m, err := verify(data, v, PublicKey())
	if err != nil {
		return "", err
	}
	a, err := m.find(name)
	path := filepath.Join(dir, name)
	st, statErr := os.Lstat(path)
	if err != nil || statErr != nil || !st.Mode().IsRegular() || !matches(a, path) {
		return "", ErrInvalid
	}
	return path, nil
}
func (s *Service) Reveal() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Phase != "ready" {
		return false
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("/usr/bin/open", s.work)
	case "windows":
		cmd = exec.Command(filepath.Join(os.Getenv("WINDIR"), "explorer.exe"), s.work)
	default:
		cmd = exec.Command("xdg-open", s.work)
	}
	if cmd.Start() != nil {
		return false
	}
	go cmd.Wait()
	return true
}

// The helper receives only a version and a staging directory basename. An
// inherited pipe stays open until the parent exits, including Cocoa teardown.
func (s *Service) Install(v string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Phase != "ready" || v != s.status.Version || s.status.Manual {
		return false
	}
	if _, err := checkFile(s.work, v); err != nil {
		s.status = Status{Phase: "invalid"}
		return false
	}
	if err := startHelper(s.work, v); err != nil {
		s.status.Phase = "failed"
		return false
	}
	s.status.Phase = "installing"
	return true
}

var exitPipe *os.File

func startHelper(work, v string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		b, err := os.ReadFile(exe)
		if err != nil {
			return err
		}
		exe = filepath.Join(work, "helper.exe")
		if err = os.WriteFile(exe, b, 0700); err != nil {
			return err
		}
	}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	cmd := exec.Command(exe, "-finish-update", filepath.Base(work), v)
	cmd.Stdin = r
	if err = cmd.Start(); err != nil {
		w.Close()
		return err
	}
	exitPipe = w
	return nil
}

// Finish runs outside the GUI. Never accept a command, URL, install target
// or public key from the settings page or the update package.
func Finish(name, v string) {
	dir := Directory()
	if dir == "" || !strings.HasPrefix(name, "stage-") || strings.ContainsAny(name, "/\\:") || !newer(v, Version) {
		return
	}
	work := filepath.Join(dir, name)
	if path, err := filepath.EvalSymlinks(work); err != nil || path != work {
		return
	}
	if info, err := os.Stdin.Stat(); err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		return
	}
	if _, err := io.ReadFull(os.Stdin, make([]byte, 1)); err != io.EOF {
		return
	}
	time.Sleep(500 * time.Millisecond)
	record := func(status string) { _ = config.AtomicWrite(filepath.Join(dir, "result"), []byte(status)) }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	exe := destination()
	path, err := checkFile(work, v)
	if exe == "" {
		return
	}
	if err != nil || !canInstall(ctx, path) {
		record("failed")
		restart(exe)
		return
	}
	settings := filepath.Join(filepath.Dir(dir), "settings.json")
	saved, err := os.ReadFile(settings)
	if err != nil && !os.IsNotExist(err) {
		record("failed")
		restart(exe)
		return
	}
	if len(saved) > 0 && os.WriteFile(filepath.Join(work, "settings.backup"), saved, 0600) != nil {
		record("failed")
		restart(exe)
		return
	}
	change, err := prepareInstall(ctx, work, path)
	if err != nil {
		record("failed")
		restart(exe)
		return
	}
	result := apply(change, func() bool { return healthy(exe, dir, v) }, func() bool {
		return len(saved) == 0 || config.AtomicWrite(settings, saved) == nil
	})
	record(result)
	if result != "installed" {
		restart(exe)
	}
	if result != "failed" {
		clearStage(work)
	}
}

// A user may have opened this directory. Never delete unrelated files.
func clearStage(work string) {
	for _, dir := range []string{filepath.Join(work, "previous"), work} {
		if st, err := os.Lstat(dir); err != nil || !st.IsDir() {
			continue
		}
		for _, name := range []string{ManifestName, Filename(runtime.GOOS, runtime.GOARCH), "helper.exe", "settings.backup"} {
			if name != "" {
				_ = os.Remove(filepath.Join(dir, name))
			}
		}
		_ = os.Remove(dir)
	}
}
func restart(exe string) { _ = exec.Command(exe, "-login").Start() }

type transaction struct {
	install, rollback func() error
	commit            func()
}

func apply(t transaction, health, restore func() bool) string {
	if t.install() == nil && health() {
		t.commit()
		return "installed"
	}
	rollbackErr := t.rollback()
	if !restore() || rollbackErr != nil {
		return "failed"
	}
	return "restored"
}

// The launched copy must reach the desktop render loop and stay alive.
// Only terminate the child we started, never a second user session.
func healthy(exe, dir, v string) bool {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return false
	}
	id := hex.EncodeToString(nonce[:])
	marker := filepath.Join(dir, id)
	defer os.Remove(marker)
	cmd := exec.Command(exe, "-login")
	cmd.Env = append(os.Environ(), "MIUSTEP_READY="+id)
	if cmd.Start() != nil {
		return false
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for i := 0; i < 100; i++ {
		select {
		case <-done:
			return false
		case <-time.After(200 * time.Millisecond):
		}
		if data, err := os.ReadFile(marker); err == nil && string(data) == v {
			select {
			case <-done:
				return false
			case <-time.After(2 * time.Second):
				return true
			}
		}
	}
	_ = cmd.Process.Kill()
	<-done
	return false
}
func Ready(id string) {
	if b, err := hex.DecodeString(id); err == nil && len(b) == 16 && Directory() != "" {
		_ = config.AtomicWrite(filepath.Join(Directory(), id), []byte(Version))
	}
}
