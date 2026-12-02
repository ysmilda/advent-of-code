//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"
)

// time.Now only advances in steps of ~0.5-1ms on Windows, which makes short runs read as 0s.
// QueryPerformanceCounter has a resolution of ~100ns or better.
var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procQueryPerfCounter   = kernel32.NewProc("QueryPerformanceCounter")
	procQueryPerfFrequency = kernel32.NewProc("QueryPerformanceFrequency")
	perfFrequency          = queryPerfFrequency()
)

func queryPerfFrequency() int64 {
	var freq int64
	if r, _, _ := procQueryPerfFrequency.Call(uintptr(unsafe.Pointer(&freq))); r == 0 || freq <= 0 {
		return 0
	}
	return freq
}

func queryPerfCounter() int64 {
	var counter int64
	procQueryPerfCounter.Call(uintptr(unsafe.Pointer(&counter)))
	return counter
}

// startTimer starts a high resolution timer and returns a function that reports the elapsed time.
func startTimer() func() time.Duration {
	if perfFrequency == 0 {
		start := time.Now()
		return func() time.Duration { return time.Since(start) }
	}

	start := queryPerfCounter()
	return func() time.Duration {
		ticks := queryPerfCounter() - start
		// Split into seconds and remainder so the multiplication cannot overflow.
		seconds := ticks / perfFrequency
		remainder := ticks % perfFrequency
		return time.Duration(seconds)*time.Second +
			time.Duration(remainder*int64(time.Second)/perfFrequency)
	}
}
