//go:build !windows

package events

import (
	"os"
	"syscall"
)

// makePrivateFolder creates the log folder and its missing parents with mode 0700 and gives a folder that existed before the
// mode 0700 too, because the log folder of the contract is private.
func makePrivateFolder(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	return os.Chmod(path, 0o700)
}

// openFile opens the event file for appending, close-on-exec, with mode 0600. extra is os.O_EXCL for a file that must be new.
func openFile(path string, extra int) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY|syscall.O_CLOEXEC|extra, 0o600)
}
