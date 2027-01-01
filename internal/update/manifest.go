// Package update implements the signed desktop release channel.
package update

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
)

const Version = "0.14.0"
const ManifestName = "MiuStep-update.json"
const domain = "MiuStep desktop update v1\n"
const maxPackage = 100 << 20

var ErrInvalid = errors.New("invalid signed update")
var ErrNetwork = errors.New("release unavailable")

type Asset struct {
	Name   string
	Size   int64
	SHA256 string
}
type Manifest struct {
	Version string
	Notes   string
	Assets  []Asset
}
type envelope struct{ Payload, Signature []byte }

func validVersion(v string) bool {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		n, err := strconv.ParseUint(part, 10, 32)
		if err != nil || strconv.FormatUint(n, 10) != part {
			return false
		}
	}
	return true
}
func newer(v, old string) bool {
	if !validVersion(v) || !validVersion(old) {
		return false
	}
	prev := strings.Split(old, ".")
	for i, p := range strings.Split(v, ".") {
		a, _ := strconv.ParseUint(p, 10, 32)
		b, _ := strconv.ParseUint(prev[i], 10, 32)
		if a != b {
			return a > b
		}
	}
	return false
}
func Filename(platform, arch string) string {
	switch platform {
	case "darwin":
		if arch == "amd64" || arch == "arm64" {
			return "MiuStep-mac-universal.dmg"
		}
	case "windows":
		if arch == "amd64" || arch == "arm64" || arch == "386" {
			return "MiuStep-windows-" + arch + "-setup.exe"
		}
	case "linux":
		if arch == "amd64" || arch == "arm64" {
			return "MiuStep-linux-" + arch + ".deb"
		}
	}
	return ""
}
func (m Manifest) find(name string) (Asset, error) {
	for _, a := range m.Assets {
		if name != "" && a.Name == name && a.Size > 0 && a.Size <= maxPackage && len(a.SHA256) == 64 {
			if _, err := hex.DecodeString(a.SHA256); err == nil {
				return a, nil
			}
		}
	}
	return Asset{}, ErrInvalid
}
func Sign(m Manifest, key ed25519.PrivateKey) ([]byte, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return json.Marshal(envelope{b, ed25519.Sign(key, append([]byte(domain), b...))})
}
func verify(b []byte, v string, key ed25519.PublicKey) (Manifest, error) {
	var e envelope
	var m Manifest
	if len(key) != ed25519.PublicKeySize || !validVersion(v) || len(b) > 65536 || json.Unmarshal(b, &e) != nil ||
		!ed25519.Verify(key, append([]byte(domain), e.Payload...), e.Signature) ||
		json.Unmarshal(e.Payload, &m) != nil || m.Version != v || len(m.Notes) > 8192 {
		return Manifest{}, ErrInvalid
	}
	return m, nil
}
func PublicKey() ed25519.PublicKey {
	b, _ := base64.StdEncoding.DecodeString(publicKey)
	return b
}
func Digest(name, path string) (Asset, error) {
	f, err := os.Open(path)
	if err != nil {
		return Asset{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, maxPackage+1))
	if err != nil || n < 1 || n > maxPackage {
		return Asset{}, ErrInvalid
	}
	return Asset{name, n, hex.EncodeToString(h.Sum(nil))}, nil
}
func matches(pkg Asset, path string) bool {
	got, err := Digest(pkg.Name, path)
	return err == nil && got.Size == pkg.Size && bytes.Equal([]byte(got.SHA256), []byte(pkg.SHA256))
}
