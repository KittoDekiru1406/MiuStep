package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

// Only the prefix of MSLLHOOKSTRUCT through mouseData is needed.
type mouseEvent struct {
	at   point
	data uint32
}

// Precision touchpads may deliver promoted mouse messages without a raw
// mouse packet. Keep this observer off the rendering thread. Its callback
// never handles keyboard input, consumes an event or calls the renderer.
func observeTouchpad(events *pointerEvents) (func(), bool) {
	const whMouseLL = 14
	const wmQuit = 0x12
	ready := make(chan uintptr, 1)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		next := user.NewProc("CallNextHookEx")
		if next.Find() != nil {
			ready <- 0
			return
		}
		unhook := user.NewProc("UnhookWindowsHookEx")
		get := user.NewProc("GetMessageW")
		var msg message
		// Ensure a message queue exists before reporting the thread ID.
		user.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
		kernel := syscall.NewLazyDLL("kernel32.dll")
		thread, _, _ := kernel.NewProc("GetCurrentThreadId").Call()
		module, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
		callback := syscall.NewCallback(func(code int32, kind uintptr, event *mouseEvent) uintptr {
			if code == 0 && kind != 0x200 && event != nil && !paused.Load() {
				events.observe(uint32(kind), event.data, event.at)
			}
			result, _, _ := next.Call(0, uintptr(code), kind, uintptr(unsafe.Pointer(event)))
			return result
		})
		hook, _, _ := user.NewProc("SetWindowsHookExW").Call(whMouseLL, callback, module, 0)
		// Raw input and physical polling remain active if unavailable.
		if hook == 0 {
			ready <- 0
			return
		}
		defer unhook.Call(hook)
		ready <- thread
		for {
			ok, _, _ := get.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ok) <= 0 {
				return
			}
		}
	}()
	thread := <-ready
	return func() {
		if thread != 0 {
			if ok, _, _ := user.NewProc("PostThreadMessageW").Call(thread, wmQuit, 0, 0); ok == 0 {
				return
			}
		}
		<-done
	}, thread != 0
}
