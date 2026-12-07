//go:build !windows

package platform

import "os"

// OpenShared opens the existing file path for reading. macOS and Linux let another process write, remove or replace an open
// file, so it is os.Open.
func OpenShared(path string) (*os.File, error) {
	return os.Open(path)
}

// Rename moves oldpath to newpath and replaces a file at newpath; rename(2) on macOS and Linux already lets an open file be
// replaced, so it is os.Rename.
func Rename(oldpath, newpath string) error {
	return os.Rename(oldpath, newpath)
}

// ReadFile reads the whole file path; it is os.ReadFile on macOS and Linux.
func ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
