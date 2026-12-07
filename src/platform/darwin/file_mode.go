//go:build darwin

package darwin

import "os"

// SetExecutable sets the mode 0755 on the open file. Chmod ignores the umask, so the mode is exact.
func (implementation) SetExecutable(file *os.File) error {
	return file.Chmod(0o755)
}
