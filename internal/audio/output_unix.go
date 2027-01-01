//go:build linux

package audio

import (
	"bytes"
	"os/exec"
)

// aplay reads a complete WAV from stdin. The process owns no user files.
func output(b []byte) (func() error, func()) {
	cmd := exec.Command("aplay", "-q")
	cmd.Stdin = bytes.NewReader(b)
	if err := cmd.Start(); err != nil {
		return func() error { return err }, nil
	}
	return func() error {
		err := cmd.Wait()
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == -1 {
			return nil
		}
		return err
	}, func() { cmd.Process.Kill(); audio.stop = nil }
}
