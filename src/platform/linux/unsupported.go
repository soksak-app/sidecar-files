//go:build linux

package linux

import "errors"

// SetProcessDisplayName is the LaunchServices registration of macOS, which Linux does not have; main calls it only on macOS.
func (implementation) SetProcessDisplayName(string) error {
	return errors.New("not implemented on linux")
}
