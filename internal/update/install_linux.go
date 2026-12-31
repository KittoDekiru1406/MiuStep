package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func destination() string { return "/usr/bin/miustep" }
func canInstall(ctx context.Context, _ string) bool {
	exe, err := os.Executable()
	if err != nil || exe != destination() || os.Geteuid() == 0 {
		return false
	}
	if _, err = os.Stat("/usr/bin/pkexec"); err != nil {
		return false
	}
	b, err := exec.CommandContext(ctx, "/usr/bin/dpkg-query", "-W", "-f=${Status} ${Version}", "miustep").Output()
	return err == nil && strings.TrimSpace(string(b)) == "install ok installed "+Version
}
func prepareInstall(ctx context.Context, work, path string) (transaction, error) {
	prev := filepath.Join(work, "previous")
	if _, err := checkFile(prev, Version); err != nil {
		return transaction{}, err
	}
	// The system authorization dialog belongs to polkit. Do not run the app
	// as root or request credentials in the settings window.
	run := func(p string) error {
		return exec.CommandContext(ctx, "/usr/bin/pkexec", "/usr/bin/dpkg", "--install", p).Run()
	}
	return transaction{func() error { return run(path) }, func() error {
		if canInstall(ctx, path) {
			return nil
		}
		old, err := checkFile(prev, Version)
		if err != nil {
			return err
		}
		return run(old)
	}, func() {}}, nil
}
