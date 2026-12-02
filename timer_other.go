//go:build !windows

package main

import "time"

// startTimer starts a timer and returns a function that reports the elapsed time.
// Outside Windows time.Now already has nanosecond resolution.
func startTimer() func() time.Duration {
	start := time.Now()
	return func() time.Duration { return time.Since(start) }
}
