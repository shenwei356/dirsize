//go:build !linux && !darwin && !freebsd && !openbsd

package main

import (
	"fmt"
	"os"
	"runtime"
)

// diskUsageMeasure reports that allocated block counts are unavailable.
func diskUsageMeasure() (func(os.FileInfo) int64, error) {
	return nil, fmt.Errorf("-D is unavailable on %s", runtime.GOOS)
}
