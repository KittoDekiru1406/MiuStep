//go:build !windows

package update

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Use a disposable child rather than restarting the installed application.
func TestStartupHandshake(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MIU_TEST_DIR", dir)
	path := filepath.Join(dir, "desktop")
	for _, tc := range []struct {
		script string
		ok     bool
	}{
		{"exit 1", false},
		{"echo wrong > \"$MIU_TEST_DIR/$MIUSTEP_READY\"; exit 0", false},
		{fmt.Sprintf("printf %%s %s > \"$MIU_TEST_DIR/$MIUSTEP_READY\"; sleep 3", Version), true},
	} {
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+tc.script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		if healthy(path, dir, Version) != tc.ok {
			t.Fatal(tc.script)
		}
	}
}
