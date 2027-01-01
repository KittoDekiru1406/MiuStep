//go:build linux || darwin

package main

import (
	"syscall"
	"time"
)

func processUsage() (time.Duration, uint64) {
	var usage syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &usage)
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano()), residentBytes()
}
