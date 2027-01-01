package main

import (
	"syscall"
	"time"
	"unsafe"
)

var kernelUsage = syscall.NewLazyDLL("kernel32.dll")
var processTimes = kernelUsage.NewProc("GetProcessTimes")
var processMemory = kernelUsage.NewProc("K32GetProcessMemoryInfo")

func processUsage() (time.Duration, uint64) {
	var create, exit, kernel, userTime uint64
	var stats struct {
		size, faults   uint32
		peak, resident uintptr
		other          [6]uintptr
	}
	stats.size = uint32(unsafe.Sizeof(stats))
	current := ^uintptr(0)
	processTimes.Call(current, uintptr(unsafe.Pointer(&create)), uintptr(unsafe.Pointer(&exit)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&userTime)))
	processMemory.Call(current, uintptr(unsafe.Pointer(&stats)), uintptr(stats.size))
	return time.Duration(kernel+userTime) * 100, uint64(stats.resident)
}
