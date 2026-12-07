//go:build windows

package events

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows keeps no file modes, so the private folder and files of the log have the protected access list of core
// (platform.windows.private.protected-list-of-the-current-user): the current user owns each folder and file that the log
// creates, the missing parents included, and one entry allows the current user all access, which a folder passes to its
// contents. A folder or file that existed before keeps its access list (platform.windows.private.existing-file-keeps-its-access).

// privateAttributes returns the security attributes of a new private folder (folder true) or file, which a child process does
// not inherit.
func privateAttributes(folder bool) (*windows.SecurityAttributes, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sid := user.User.Sid.String()
	inherit := ""
	if folder {
		inherit = "OICI"
	}
	descriptor, err := windows.SecurityDescriptorFromString("O:" + sid + "D:P(A;" + inherit + ";FA;;;" + sid + ")")
	if err != nil {
		return nil, err
	}
	return &windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: descriptor}, nil
}

// makePrivateFolder creates the log folder and each missing parent with the private access list.
func makePrivateFolder(path string) error {
	info, err := os.Stat(path)
	if err == nil {
		if info.IsDir() {
			return nil
		}
		return &os.PathError{Op: "mkdir", Path: path, Err: syscall.ENOTDIR}
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if parent := filepath.Dir(path); parent != path {
		if err := makePrivateFolder(parent); err != nil {
			return err
		}
	}
	attributes, err := privateAttributes(true)
	if err != nil {
		return &os.PathError{Op: "mkdir", Path: path, Err: err}
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return &os.PathError{Op: "mkdir", Path: path, Err: err}
	}
	if err := windows.CreateDirectory(name, attributes); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return &os.PathError{Op: "mkdir", Path: path, Err: err}
	}
	return nil
}

// openFile opens the event file for appending with the access that os.OpenFile gives O_APPEND, and a new file has the private
// access list. extra is os.O_EXCL for a file that must be new. The handle shares deletion, so the rotation can rename the file
// that it writes, as core allows another open to read and delete an open private file; a child process does not inherit it.
func openFile(path string, extra int) (*os.File, error) {
	attributes, err := privateAttributes(false)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	disposition := uint32(windows.OPEN_ALWAYS)
	if extra&os.O_EXCL != 0 {
		disposition = windows.CREATE_NEW
	}
	access := uint32(windows.FILE_APPEND_DATA | windows.FILE_WRITE_ATTRIBUTES | windows.FILE_WRITE_EA | windows.STANDARD_RIGHTS_WRITE | windows.SYNCHRONIZE)
	share := uint32(windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE)
	handle, err := windows.CreateFile(name, access, share, attributes, disposition, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(handle), path), nil
}
