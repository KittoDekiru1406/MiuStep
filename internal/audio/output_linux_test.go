package audio

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestPlayerStdin(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	t.Setenv("MIU_TEST_OUTPUT", filepath.Join(d, "received"))
	if err := os.WriteFile(filepath.Join(d, "aplay"), []byte("#!/bin/sh\n[ \"$#\" = 1 ] && [ \"$1\" = -q ] && /bin/cat > \"$MIU_TEST_OUTPUT\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	data := Sample("meow", 35)
	wait, _ := output(data)
	if err := wait(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(d, "received"))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal("wrong input", err)
	}
}
