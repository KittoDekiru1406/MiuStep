//go:build darwin || linux

package audio

import (
	"os"
	"os/exec"
	"runtime"
)

func output(b []byte) (func() error, func()) {
	fail := func(err error) (func() error, func()) { return func() error { return err }, nil }
	f, err := os.CreateTemp("", "miustep-*.wav")
	if err != nil {
		return fail(err)
	}
	path := f.Name()
	_, err = f.Write(b)
	f.Close()
	cmd := exec.Command("aplay", "-q", path)
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("/usr/bin/afplay", path)
	}
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		os.Remove(path)
		return fail(err)
	}
	return func() error {
		defer os.Remove(path)
		err := cmd.Wait()
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == -1 {
			return nil
		}
		return err
	}, func() { cmd.Process.Kill(); audio.stop = nil }
}
