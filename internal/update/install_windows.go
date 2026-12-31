package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func destination() string {
	root := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(root) {
		return ""
	}
	return filepath.Join(root, "Programs", "MiuStep", "MiuStep.exe")
}
func canInstall(_ context.Context, path string) bool {
	exe, err := os.Executable()
	if err != nil || destination() == "" {
		return false
	}
	return strings.EqualFold(exe, destination()) || strings.EqualFold(exe, filepath.Join(filepath.Dir(path), "helper.exe"))
}
func prepareInstall(ctx context.Context, work, path string) (transaction, error) {
	prev := filepath.Join(work, "previous")
	if _, err := checkFile(prev, Version); err != nil {
		return transaction{}, err
	}
	run := func(p string) error {
		// The signed NSIS package installs only under the current user's profile.
		cmd := exec.CommandContext(ctx, p, "/S")
		cmd.Dir = filepath.Dir(p)
		return cmd.Run()
	}
	return transaction{func() error { return run(path) }, func() error {
		old, err := checkFile(prev, Version)
		if err != nil {
			return err
		}
		return run(old)
	}, func() {}}, nil
}
