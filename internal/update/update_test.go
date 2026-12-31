package update

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (rt transport) RoundTrip(r *http.Request) (*http.Response, error) { return rt(r) }
func fixture(t *testing.T) (*Service, map[string][]byte) {
	t.Helper()
	s := New(t.TempDir())
	key, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s.client.key = key
	data := []byte("fixture installer")
	f := filepath.Join(t.TempDir(), "fixture")
	if err := os.WriteFile(f, data, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := Digest(s.asset, f)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := Sign(Manifest{"2.10.0", "Release notes", []Asset{a}}, priv)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{releases: []byte(`[{"tag_name":"v9.0.0","draft":true},{"tag_name":"v2.9.0"},{"tag_name":"v2.10.0","prerelease":true},{"tag_name":"v3.0.0-rc1"}]`), downloads + "2.10.0/" + ManifestName: manifest, downloads + "2.10.0/" + s.asset: data}
	s.client.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("unexpected request")
		}
		b, ok := files[r.URL.String()]
		if !ok {
			return nil, errors.New("unavailable")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
	})
	return s, files
}
func wait(t *testing.T, s *Service, phase string) Status {
	t.Helper()
	for i := 0; i < 300; i++ {
		st := s.State()
		if st.Phase == phase {
			return st
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected %q got %+v", phase, s.State())
	return Status{}
}
func TestTargets(t *testing.T) {
	if len(PublicKey()) != 32 {
		t.Fatal("release verification key")
	}
	for _, p := range []struct{ os, arch, want string }{
		{"darwin", "amd64", "MiuStep-mac-universal.dmg"}, {"darwin", "arm64", "MiuStep-mac-universal.dmg"},
		{"windows", "386", "MiuStep-windows-386-setup.exe"}, {"windows", "arm64", "MiuStep-windows-arm64-setup.exe"},
		{"windows", "amd64", "MiuStep-windows-amd64-setup.exe"}, {"linux", "arm64", "MiuStep-linux-arm64.deb"},
		{"linux", "amd64", "MiuStep-linux-amd64.deb"}, {"linux", "386", ""}, {"windows", "../x", ""},
	} {
		if Filename(p.os, p.arch) != p.want {
			t.Error(p)
		}
	}
	for _, v := range []string{"2.1.0/exec", "3.09.0", "3.0", "2.0.1-beta", "3.1.-1", "4294967296.1.0", "1.2.3", "0.12.2"} {
		if newer(v, "1.2.3") {
			t.Error(v)
		}
	}
	for _, url := range []string{"http://github.com", "https://release-assets.githubusercontent.com.bad.com", "https://github.com@bad.com", "https://github.com:8000"} {
		r, _ := http.NewRequest("GET", url, nil)
		if redirect(r, nil) == nil {
			t.Error(url)
		}
	}
}
func TestSignedDownload(t *testing.T) {
	s, _ := fixture(t)
	if s.Download() || s.Install("2.10.0") || s.Reveal() {
		t.Fatal("actions before check")
	}
	if !s.Check() {
		t.Fatal("start")
	}
	st := wait(t, s, "available")
	cached := &Service{dir: s.dir, asset: s.asset, client: s.client}
	cached.cached()
	if cached.State() != st {
		t.Fatal("lost signed offer")
	}
	if st.Version != "2.10.0" || st.Notes != "Release notes" || st.File != Filename(runtime.GOOS, runtime.GOARCH) {
		t.Fatal(st)
	}
	if !s.Download() {
		t.Fatal("download")
	}
	st = wait(t, s, "ready")
	if !st.Manual || st.Percent != 100 || s.Install("2.10.0") {
		t.Fatal(st)
	}
	if _, err := checkFile(s.work, st.Version); err == nil {
		t.Fatal("test key accepted by production helper")
	}
}
func TestRejectTampering(t *testing.T) {
	for _, tc := range []string{"signature", "version", "short", "long", "wrong", "oversize", "offline", "current"} {
		t.Run(tc, func(t *testing.T) {
			s, files := fixture(t)
			meta := downloads + "2.10.0/" + ManifestName
			path := downloads + "2.10.0/" + s.asset
			expected := "invalid"
			switch tc {
			case "signature":
				var e envelope
				json.Unmarshal(files[meta], &e)
				e.Signature[0] ^= 1
				files[meta], _ = json.Marshal(e)
			case "version":
				files[releases] = []byte(`[{"tag_name":"v2.11.0"}]`)
				files[downloads+"2.11.0/"+ManifestName] = files[meta]
			case "short":
				files[path] = files[path][:3]
			case "long":
				files[path] = append(files[path], 1)
			case "wrong":
				files[path][0] ^= 1
			case "oversize":
				files[meta] = bytes.Repeat([]byte("x"), 65537)
			case "offline":
				delete(files, releases)
				expected = "offline"
			case "current":
				files[releases] = []byte(`[{"tag_name":"v0.12.3"}]`)
				expected = "current"
			}
			s.Check()
			if tc == "short" || tc == "long" || tc == "wrong" {
				wait(t, s, "available")
				s.Download()
			}
			wait(t, s, expected)
			if s.Install("2.10.0") {
				t.Fatal("installed unverified data")
			}
			paths, _ := filepath.Glob(filepath.Join(s.dir, "stage-*"))
			if len(paths) > 0 {
				t.Fatal(paths)
			}
		})
	}
}
func TestDailyAndCancel(t *testing.T) {
	s, _ := fixture(t)
	if s.check(true, func() bool { return false }) {
		t.Fatal("opt out")
	}
	enabled := func() bool { return true }
	s.Enable(enabled)
	wait(t, s, "available")
	if s.check(true, enabled) || New(s.dir).check(true, enabled) {
		t.Fatal("within day")
	}
	yesterday := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(filepath.Join(s.dir, "checked"), yesterday, yesterday); err != nil {
		t.Fatal(err)
	}
	s.client.http.Transport = transport(func(r *http.Request) (*http.Response, error) { <-r.Context().Done(); return nil, r.Context().Err() })
	if !s.check(true, enabled) || s.Check() {
		t.Fatal("concurrent check")
	}
	s.StopAuto()
	wait(t, s, "")
	s, _ = fixture(t)
	s.Check()
	wait(t, s, "available")
	s.client.http.Transport = transport(func(r *http.Request) (*http.Response, error) { <-r.Context().Done(); return nil, r.Context().Err() })
	s.Download()
	if s.Download() || s.Check() {
		t.Fatal("concurrent download")
	}
	s.Cancel()
	wait(t, s, "available")
}
func TestTransaction(t *testing.T) {
	for _, fail := range []string{"", "install", "launch", "rollback", "settings"} {
		var trace strings.Builder
		op := func(s string) error {
			trace.WriteString(s + " ")
			if s == fail {
				return ErrInvalid
			}
			return nil
		}
		got := apply(transaction{func() error { return op("install") }, func() error { return op("rollback") }, func() { op("commit") }}, func() bool { return op("launch") == nil && fail == "" }, func() bool { return op("settings") == nil })
		switch fail {
		case "":
			if got != "installed" || trace.String() != "install launch commit " {
				t.Fatal(trace.String())
			}
		case "launch", "install":
			if got != "restored" || !strings.HasSuffix(trace.String(), "rollback settings ") {
				t.Fatal(got, trace.String())
			}
		default:
			if got != "failed" {
				t.Fatal(got)
			}
		}
	}
}
func TestPublicPackages(t *testing.T) {
	dir := os.Getenv("MIUSTEP_VERIFY_PACKAGES")
	if dir == "" {
		t.Skip("optional signed release directory")
	}
	b, err := os.ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	m, err := verify(b, Version, PublicKey())
	if err != nil || len(m.Assets) != 6 {
		t.Fatal("release signature")
	}
	for _, a := range m.Assets {
		if !matches(a, filepath.Join(dir, a.Name)) {
			t.Fatal(a.Name)
		}
	}
	if _, err := checkFile(dir, Version); err != nil {
		t.Fatal(err)
	}
}
func TestPublicFeed(t *testing.T) {
	if os.Getenv("MIUSTEP_TEST_FEED") != "1" {
		t.Skip("optional live GitHub check")
	}
	c := newClient()
	if _, err := c.latest(context.Background(), Version); err != nil {
		t.Fatal(err)
	}
}
