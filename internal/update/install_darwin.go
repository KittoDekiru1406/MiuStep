package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
)

const app = "/Applications/MiuStep.app"

func destination() string { return app + "/Contents/MacOS/MiuStep" }
func canInstall(ctx context.Context, path string) bool {
	// Preserve Gatekeeper checks when the user opens a downloaded DMG.
	if exec.CommandContext(ctx, "/usr/bin/xattr", "-w", "com.apple.quarantine", "0083;00000000;MiuStep;", path).Run() != nil {
		return false
	}
	exe, err := os.Executable()
	if err != nil || exe != destination() {
		return false
	}
	// Ad hoc previews never replace themselves unattended.
	return assess(ctx, app) == nil
}
func assess(ctx context.Context, bundle string) error {
	if err := exec.CommandContext(ctx, "/usr/bin/codesign", "--verify", "--strict", "-R=identifier \"local.miustep.desktop\"", bundle).Run(); err != nil {
		return err
	}
	return exec.CommandContext(ctx, "/usr/sbin/spctl", "-a", "-t", "execute", bundle).Run()
}
func prepareInstall(ctx context.Context, work, path string) (transaction, error) {
	mount := filepath.Join(work, "volume")
	if err := os.Mkdir(mount, 0700); err != nil {
		return transaction{}, err
	}
	if err := exec.CommandContext(ctx, "/usr/bin/hdiutil", "attach", "-readonly", "-nobrowse", "-noautoopen", "-mountpoint", mount, path).Run(); err != nil {
		return transaction{}, err
	}
	defer exec.Command("/usr/bin/hdiutil", "detach", mount).Run()
	src := filepath.Join(mount, "MiuStep.app")
	if err := assess(ctx, src); err != nil {
		return transaction{}, err
	}
	stage, err := os.MkdirTemp(filepath.Dir(app), ".MiuStep-")
	if err != nil {
		return transaction{}, err
	}
	next, backup := filepath.Join(stage, "new.app"), filepath.Join(stage, "previous.app")
	if err = exec.CommandContext(ctx, "/usr/bin/ditto", src, next).Run(); err == nil {
		err = assess(ctx, next)
	}
	if err != nil {
		os.RemoveAll(stage)
		return transaction{}, err
	}
	moved, installed := false, false
	return transaction{func() error {
		if err := os.Rename(app, backup); err != nil {
			return err
		}
		moved = true
		err := os.Rename(next, app)
		installed = err == nil
		return err
	}, func() error {
		if installed {
			if err := os.Rename(app, next); err != nil {
				return err
			}
		}
		if moved {
			if err := os.Rename(backup, app); err != nil {
				return err
			}
		}
		return os.RemoveAll(stage)
	}, func() { os.RemoveAll(stage) }}, nil
}
