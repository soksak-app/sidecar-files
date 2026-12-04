//go:build windows

package windows

import "errors"

// SetProcessDisplayName is the LaunchServices registration of macOS, which Windows does not have; main calls it only on macOS.
// The title of a console window is a different thing: it names a window and not the process, and the sidecar has no console
// window of its own.
func (implementation) SetProcessDisplayName(string) error {
	return errors.New("not implemented on windows")
}
