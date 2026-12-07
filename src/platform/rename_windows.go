//go:build windows

package platform

import (
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The flags of FILE_RENAME_INFO for the class FileRenameInfoEx (Windows 10 1709 and later).
const (
	fileRenameFlagReplaceIfExists = 0x1
	fileRenameFlagPOSIXSemantics  = 0x2
)

// fileRenameInfo is FILE_RENAME_INFO with the flags of FileRenameInfoEx and a name buffer of the longest path.
type fileRenameInfo struct {
	Flags          uint32
	RootDirectory  windows.Handle
	FileNameLength uint32
	FileName       [windows.MAX_LONG_PATH]uint16
}

// Rename moves oldpath to newpath and replaces a file at newpath with POSIX semantics: the name newpath names the moved file at
// once, even while another process holds the replaced file open with FILE_SHARE_DELETE, as a reader of the shared open does, and
// that process keeps reading the replaced content. os.Rename uses MoveFileEx, which fails with ERROR_ACCESS_DENIED while any
// handle to the replaced file is open. A file system that refuses POSIX semantics, such as FAT, fails the rename with its error;
// the rename does not fall back to MoveFileEx, so a replace that a reader can break is not hidden.
func Rename(oldpath, newpath string) error {
	fail := func(err error) error { return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err} }
	target, err := filepath.Abs(newpath)
	if err != nil {
		return fail(err)
	}
	name, err := windows.UTF16FromString(target)
	if err != nil {
		return fail(err)
	}
	source, err := windows.UTF16PtrFromString(oldpath)
	if err != nil {
		return fail(err)
	}
	// The source is opened for deletion, which a rename needs, and shares everything, so the open does not stop a reader of it.
	// A symbolic link is moved itself, as os.Rename moves it, and a folder is opened with backup semantics.
	handle, err := windows.CreateFile(source, windows.DELETE|windows.SYNCHRONIZE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return fail(err)
	}
	defer windows.CloseHandle(handle)
	info := new(fileRenameInfo)
	if len(name) > len(info.FileName) {
		return fail(windows.ERROR_FILENAME_EXCED_RANGE)
	}
	info.Flags = fileRenameFlagReplaceIfExists | fileRenameFlagPOSIXSemantics
	copy(info.FileName[:], name)
	info.FileNameLength = uint32((len(name) - 1) * 2)
	size := uint32(unsafe.Offsetof(info.FileName)) + uint32(len(name)*2)
	if err := windows.SetFileInformationByHandle(handle, windows.FileRenameInfoEx, (*byte)(unsafe.Pointer(info)), size); err != nil {
		return fail(err)
	}
	return nil
}
