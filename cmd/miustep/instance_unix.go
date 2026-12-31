//go:build darwin || linux

package main

import (
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Hold a kernel lock through teardown. A second desktop launch only asks
// the first process to reopen its own UI. No session URL is written to disk.
func instance() (func(), bool) {
	dir := filepath.Dir(configFile)
	if configFile == "" || os.MkdirAll(dir, 0700) != nil {
		return func() {}, true
	}
	f, err := os.OpenFile(filepath.Join(dir, "running"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return func() {}, true
	}
	path := filepath.Join(dir, "open.sock")
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		if !*loginRun {
			if conn, err := net.DialTimeout("unix", path, time.Second); err == nil {
				conn.Close()
			}
		}
		return nil, false
	}
	os.Remove(path)
	l, err := net.Listen("unix", path)
	if err != nil {
		return func() { f.Close() }, true
	}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
			showSettings()
		}
	}()
	return func() { l.Close(); f.Close() }, true
}
