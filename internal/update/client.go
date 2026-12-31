package update

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const repo = "KittoDekiru1406/MiuStep"
const releases = "https://api.github.com/repos/" + repo + "/releases?per_page=30"
const downloads = "https://github.com/" + repo + "/releases/download/v"

type client struct {
	http *http.Client
	key  ed25519.PublicKey
}

func newClient() client {
	return client{&http.Client{Timeout: 2 * time.Minute, CheckRedirect: redirect}, PublicKey()}
}
func redirect(req *http.Request, via []*http.Request) error {
	if len(via) > 4 || req.URL.Scheme != "https" || req.URL.User != nil {
		return ErrInvalid
	}
	switch req.URL.Host {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github.com":
		return nil
	}
	return ErrInvalid
}
func (c client) get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MiuStep-Update")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, ErrNetwork
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		if res.StatusCode == 404 {
			return nil, ErrInvalid
		}
		return nil, ErrNetwork
	}
	return res.Body, nil
}
func (c client) read(ctx context.Context, url string, limit int64) ([]byte, error) {
	body, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, ErrInvalid
	}
	return data, nil
}
func (c client) latest(ctx context.Context, current string) (string, error) {
	data, err := c.read(ctx, releases, 2<<20)
	if err != nil {
		return "", err
	}
	var list []struct {
		Tag   string `json:"tag_name"`
		Draft bool
	}
	if json.Unmarshal(data, &list) != nil || len(list) == 0 {
		return "", ErrInvalid
	}
	best := current
	for _, r := range list {
		if v, ok := strings.CutPrefix(r.Tag, "v"); ok && !r.Draft && newer(v, best) {
			best = v
		}
	}
	return best, nil
}
func (c client) manifest(ctx context.Context, v string) (Manifest, []byte, error) {
	if !validVersion(v) {
		return Manifest{}, nil, ErrInvalid
	}
	raw, err := c.read(ctx, downloads+v+"/"+ManifestName, 65536)
	if err != nil {
		return Manifest{}, nil, err
	}
	m, err := verify(raw, v, c.key)
	return m, raw, err
}
func (c client) fetch(ctx context.Context, dir, v string, a Asset, onProgress func(int)) (string, error) {
	body, err := c.get(ctx, downloads+v+"/"+a.Name)
	if err != nil {
		return "", err
	}
	defer body.Close()
	f, err := os.CreateTemp(dir, ".download-")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	n, err := io.Copy(f, io.LimitReader(&progress{body, 0, a.Size, onProgress}, a.Size+1))
	closeErr := f.Close()
	if err != nil {
		return "", ErrNetwork
	}
	if closeErr != nil {
		return "", closeErr
	}
	if n != a.Size || !matches(a, f.Name()) {
		return "", ErrInvalid
	}
	path := filepath.Join(dir, a.Name)
	if err = os.Rename(f.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}

type progress struct {
	r        io.Reader
	n, total int64
	notify   func(int)
}

func (p *progress) Read(buf []byte) (int, error) {
	n, err := p.r.Read(buf)
	p.n += int64(n)
	if p.notify != nil {
		p.notify(int(p.n * 100 / p.total))
	}
	return n, err
}
