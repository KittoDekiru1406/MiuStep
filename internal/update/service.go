package update

import (
	"bytes"
	"context"
	"errors"
	"miustep/internal/config"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

type Status struct {
	Phase                string
	Version, Notes, File string
	Percent              int
	Manual               bool
}
type Service struct {
	mu         sync.Mutex
	client     client
	dir, asset string
	status     Status
	cancel     context.CancelFunc
	signed     []byte
	work       string
	auto       bool
}

func New(dir string) *Service {
	s := &Service{dir: dir, client: newClient(), asset: Filename(runtime.GOOS, runtime.GOARCH)}
	if b, err := os.ReadFile(filepath.Join(dir, "result")); err == nil {
		switch string(b) {
		case "restored", "failed", "installed":
			s.status.Phase = string(b)
		}
		os.Remove(filepath.Join(dir, "result"))
	} else {
		s.cached()
	}
	return s
}
func (s *Service) State() Status              { s.mu.Lock(); defer s.mu.Unlock(); return s.status }
func (s *Service) Enable(enabled func() bool) { s.check(true, enabled) }
func (s *Service) StopAuto() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.auto && s.cancel != nil {
		s.cancel()
	}
}
func (s *Service) Run(ctx context.Context, enabled func() bool) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if enabled() {
			s.check(true, enabled)
		}
		select {
		case <-ctx.Done():
			s.Cancel()
			return
		case <-ticker.C:
		}
	}
}
func (s *Service) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}
func (s *Service) Check() bool { return s.check(false, nil) }
func (s *Service) check(auto bool, enabled func() bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil || s.status.Phase == "installing" || auto && (s.status.Phase == "ready" || !enabled()) {
		return false
	}
	stamp := filepath.Join(s.dir, "checked")
	if auto {
		if st, err := os.Stat(stamp); err == nil && time.Since(st.ModTime()) >= 0 && time.Since(st.ModTime()) < 24*time.Hour {
			return false
		}
	}
	if err := config.AtomicWrite(stamp, []byte(Version)); err != nil {
		s.status = Status{Phase: "failed"}
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	s.auto, s.cancel = auto, cancel
	os.Remove(filepath.Join(s.dir, "offer"))
	s.status = Status{Phase: "checking"}
	s.clean()
	go func() {
		defer cancel()
		v, err := s.client.latest(ctx, Version)
		var m Manifest
		var b []byte
		if err == nil && v != Version {
			m, b, err = s.client.manifest(ctx, v)
			if err == nil {
				_, err = m.find(s.asset)
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.cancel = nil
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			s.status = Status{}
		case err != nil:
			s.status = Status{Phase: failure(err)}
		case v == Version:
			s.status = Status{Phase: "current"}
		default:
			s.available(m, b)
			_ = config.AtomicWrite(filepath.Join(s.dir, "offer"), append([]byte(v+"\n"), b...))
		}
	}()
	return true
}
func (s *Service) available(m Manifest, b []byte) {
	s.signed = b
	s.status = Status{Phase: "available", Version: m.Version, Notes: m.Notes, File: s.asset}
}
func (s *Service) cached() {
	data, err := os.ReadFile(filepath.Join(s.dir, "offer"))
	if err != nil {
		return
	}
	v, b, ok := bytes.Cut(data, []byte("\n"))
	if ok && newer(string(v), Version) {
		if m, err := verify(b, string(v), s.client.key); err == nil {
			if _, err = m.find(s.asset); err == nil {
				s.available(m, b)
			}
		}
	}
}
func failure(err error) string {
	if errors.Is(err, ErrInvalid) {
		return "invalid"
	}
	if errors.Is(err, ErrNetwork) {
		return "offline"
	}
	return "failed"
}
func (s *Service) clean() {
	if s.work != "" {
		clearStage(s.work)
		s.work = ""
	}
}
func (s *Service) Download() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil || s.status.Phase != "available" {
		return false
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.auto, s.cancel = false, cancel
	s.status.Phase = "downloading"
	v, b := s.status.Version, s.signed
	go func() {
		defer cancel()
		dir, manual, err := s.prepare(ctx, v, b)
		s.mu.Lock()
		defer s.mu.Unlock()
		s.cancel = nil
		if err != nil || ctx.Err() != nil {
			if dir != "" {
				os.RemoveAll(dir)
			}
			if ctx.Err() != nil {
				s.status.Phase = "available"
				s.status.Percent = 0
			} else {
				s.status = Status{Phase: failure(err)}
			}
			return
		}
		s.work = dir
		s.status.Manual = manual
		s.status.Phase = "ready"
	}()
	return true
}
func (s *Service) prepare(ctx context.Context, v string, b []byte) (string, bool, error) {
	m, err := verify(b, v, s.client.key)
	if err != nil || !newer(v, Version) {
		return "", false, ErrInvalid
	}
	a, err := m.find(s.asset)
	if err != nil {
		return "", false, err
	}
	dir, err := os.MkdirTemp(s.dir, "stage-")
	if err != nil {
		return "", false, err
	}
	if err = os.WriteFile(filepath.Join(dir, ManifestName), b, 0600); err != nil {
		return dir, false, err
	}
	progress := func(n int) { s.mu.Lock(); s.status.Percent = n; s.mu.Unlock() }
	path, err := s.client.fetch(ctx, dir, v, a, progress)
	if err != nil {
		return dir, false, err
	}
	if !canInstall(ctx, path) {
		return dir, true, nil
	}
	// Package-managed installs require a verified rollback installer before exit.
	if runtime.GOOS != "darwin" {
		s.mu.Lock()
		s.status.Phase = "backup"
		s.status.Percent = 0
		s.mu.Unlock()
		old, raw, err := s.client.manifest(ctx, Version)
		if err != nil {
			return dir, true, nil
		}
		previous, err := old.find(s.asset)
		if err != nil {
			return dir, true, nil
		}
		back := filepath.Join(dir, "previous")
		if os.Mkdir(back, 0700) != nil || os.WriteFile(filepath.Join(back, ManifestName), raw, 0600) != nil {
			return dir, true, nil
		}
		if _, err = s.client.fetch(ctx, back, Version, previous, progress); err != nil {
			return dir, true, nil
		}
	}
	return dir, false, nil
}
