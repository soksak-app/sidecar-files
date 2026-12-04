//go:build windows

package windows

import (
	"errors"
	"fmt"
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

// MonotonicNanos reads QueryUnbiasedInterruptTimePrecise in nanoseconds: the interrupt time of the system without the time that
// the machine slept, in units of 100 ns, which is the clock of the events of the other processes of the application on Windows
// (core docs/spec/logging.md#event). QueryPerformanceCounter is not this clock, and the monotonic clock of the Go runtime is
// private to the process.
func (implementation) MonotonicNanos() (uint64, error) {
	if err := procQueryUnbiasedInterruptTimePrecise.Find(); err != nil {
		return 0, fmt.Errorf("the monotonic clock cannot be read: %w", err)
	}
	var units uint64
	// silent: QueryUnbiasedInterruptTimePrecise returns void and sets no last error, so Call has no result and no error to read.
	procQueryUnbiasedInterruptTimePrecise.Call(uintptr(unsafe.Pointer(&units)))
	if units == 0 {
		return 0, errors.New("the monotonic clock cannot be read: it returned zero")
	}
	if units > math.MaxUint64/100 {
		return 0, fmt.Errorf("the monotonic clock cannot be read: %d units of 100 ns exceed the nanoseconds of uint64", units)
	}
	return units * 100, nil
}

var procQueryUnbiasedInterruptTimePrecise = windows.NewLazySystemDLL("kernelbase.dll").NewProc("QueryUnbiasedInterruptTimePrecise")
