//go:build windows

package platform

import (
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// OpenShared opens the existing file path for reading, sharing reading, writing and deletion, so another process can write,
// remove or replace the file while it is open. os.Open does not share deletion on Windows, and a rename over a file fails with
// ERROR_ACCESS_DENIED while a handle without that share is open. The handle is not inherited by a child process.
func OpenShared(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(handle), path), nil
}

// ReadFile reads the whole file path through OpenShared.
func ReadFile(path string) ([]byte, error) {
	file, err := OpenShared(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}
