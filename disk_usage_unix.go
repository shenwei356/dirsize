//go:build linux || darwin || freebsd || openbsd

package main

import (
	"os"
	"syscall"
)

// diskUsageMeasure returns a measurement based on the allocated 512-byte blocks
// reported by the filesystem for each entry.
func diskUsageMeasure() (func(os.FileInfo) int64, error) {
	return func(file os.FileInfo) int64 {
		return file.Sys().(*syscall.Stat_t).Blocks * 512
	}, nil
}
