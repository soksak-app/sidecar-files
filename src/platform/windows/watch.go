//go:build windows

package windows

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"github.com/soksak-app/sidecar-files/src/platform"
	"github.com/soksak-app/sidecar-files/src/routine"
	"golang.org/x/sys/windows"
)

type implementation struct{}

func init() { platform.Register(implementation{}) }

// watched is the change of a directory that the watches of macOS and Linux report: an entry of the directory is created,
// removed or renamed.
const watched = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME

// watchedFile is the change of a regular file that the platform interface reports: a write that changes the last write time
// or the size, and the removal or the rename of the file itself. ReadDirectoryChangesW watches only directories, so the watch of
// a file watches its parent directory and keeps the records that name the file.
const watchedFile = windows.FILE_NOTIFY_CHANGE_LAST_WRITE | windows.FILE_NOTIFY_CHANGE_SIZE | windows.FILE_NOTIFY_CHANGE_FILE_NAME

// bufferSize is the size of the buffer of ReadDirectoryChangesW in bytes. A change that does not fit makes the read complete with
// no record, and the watch reports it as a change.
const bufferSize = 64 * 1024

// Watch opens the directory, or the parent directory of a regular file, for ReadDirectoryChangesW with an overlapped read, and
// waits for the completion of the read and for a stop event, as the watches of macOS and Linux wait for their event source and
// for the pipe that stops them. A directory reports the creation, removal and rename of its entries; a regular file reports the
// writes of its content and its own removal and rename.
func (implementation) Watch(path string, changed func(), failed func(error)) (func() error, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	directory, mask, name := path, uint32(watched), ""
	switch {
	case info.IsDir():
	case info.Mode().IsRegular():
		directory, mask, name = filepath.Dir(path), watchedFile, filepath.Base(path)
	default:
		return nil, fmt.Errorf("watch %s: not a regular file or directory", path)
	}
	directoryName, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return nil, fmt.Errorf("watch %s: %w", path, err)
	}
	// FILE_SHARE_DELETE lets other processes remove and rename the watched directory and its entries while it is open.
	handle, err := windows.CreateFile(directoryName, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", directory, err)
	}
	completed, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("event: %w", err), windows.CloseHandle(handle))
	}
	stopped, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("event: %w", err), windows.CloseHandle(handle), windows.CloseHandle(completed))
	}
	closeAll := func() error {
		var first error
		for _, each := range []windows.Handle{handle, completed, stopped} {
			if err := windows.CloseHandle(each); err != nil && first == nil {
				first = fmt.Errorf("close watch of %s: %w", path, err)
			}
		}
		return first
	}
	// The buffer holds uint32 values because ReadDirectoryChangesW requires a buffer aligned on a DWORD boundary. The buffer and
	// the overlapped structure stay referenced by the watch routine while a read is pending.
	buffer := make([]uint32, bufferSize/4)
	overlapped := &windows.Overlapped{HEvent: completed}
	read := func() error {
		if err := windows.ReadDirectoryChanges(handle, (*byte)(unsafe.Pointer(&buffer[0])), bufferSize, false, mask, nil, overlapped, 0); err != nil {
			return fmt.Errorf("ReadDirectoryChangesW %s: %w", directory, err)
		}
		return nil
	}
	if err := read(); err != nil {
		return nil, errors.Join(err, closeAll())
	}
	// The routine closes the handles when it ends, and the stop function sets the stop event only while the handles are open, so
	// the lock orders the two. The stop function does not wait for the routine: a change callback may call it, as the policy watch
	// does, and the routine of that callback cannot end before the callback returns.
	var mu sync.Mutex
	ended, stopCalled := false, false
	routine.Go("watch", func() {
		defer func() {
			mu.Lock()
			err := closeAll()
			ended = true
			mu.Unlock()
			if err != nil {
				failed(err)
			}
		}()
		for {
			event, err := windows.WaitForMultipleObjects([]windows.Handle{completed, stopped}, false, windows.INFINITE)
			if err != nil {
				failed(errors.Join(fmt.Errorf("wait for the watch of %s: %w", path, err), cancel(handle, overlapped)))
				return
			}
			if event == windows.WAIT_OBJECT_0+1 {
				if err := cancel(handle, overlapped); err != nil {
					failed(fmt.Errorf("stop the watch of %s: %w", path, err))
				}
				return
			}
			// A read whose records did not fit the buffer completes with ERROR_NOTIFY_ENUM_DIR or with no record; the records are
			// lost, and a change of the watched path may be among them, so the watch reports a change.
			var count uint32
			if err := windows.GetOverlappedResult(handle, overlapped, &count, false); err != nil && !errors.Is(err, windows.ERROR_NOTIFY_ENUM_DIR) {
				failed(fmt.Errorf("ReadDirectoryChangesW %s: %w", directory, err))
				return
			}
			if err := windows.ResetEvent(completed); err != nil {
				failed(fmt.Errorf("reset the event of the watch of %s: %w", path, err))
				return
			}
			report := count == 0 || name == "" || names(unsafe.Slice((*byte)(unsafe.Pointer(&buffer[0])), count), name)
			if err := read(); err != nil {
				failed(err)
				return
			}
			if report {
				changed()
			}
		}
	})
	// Setting the stop event makes the watch routine cancel the pending read, close the handles and end. A routine that already
	// ended after a failure has nothing left to stop.
	return func() error {
		mu.Lock()
		defer mu.Unlock()
		if stopCalled {
			return fmt.Errorf("stop the watch of %s: the watch is already stopped", path)
		}
		stopCalled = true
		if ended {
			return nil
		}
		if err := windows.SetEvent(stopped); err != nil {
			return fmt.Errorf("stop the watch of %s: %w", path, err)
		}
		return nil
	}, nil
}

// cancel cancels the pending read and waits until it completes, so the buffer and the overlapped structure are no longer in use
// when the handles close. A read that completed before the cancellation is not an error.
func cancel(handle windows.Handle, overlapped *windows.Overlapped) error {
	if err := windows.CancelIoEx(handle, overlapped); err != nil && !errors.Is(err, windows.ERROR_NOT_FOUND) {
		return fmt.Errorf("CancelIoEx: %w", err)
	}
	var count uint32
	if err := windows.GetOverlappedResult(handle, overlapped, &count, true); err != nil && !errors.Is(err, windows.ERROR_OPERATION_ABORTED) {
		return fmt.Errorf("complete the cancelled read: %w", err)
	}
	return nil
}

// names reports whether a record of the FILE_NOTIFY_INFORMATION records in records names the entry name. The file systems of
// Windows compare names without case, so the comparison ignores case.
func names(records []byte, name string) bool {
	for offset := 0; offset+int(unsafe.Offsetof(windows.FileNotifyInformation{}.FileName)) <= len(records); {
		record := (*windows.FileNotifyInformation)(unsafe.Pointer(&records[offset]))
		characters := unsafe.Slice(&record.FileName, record.FileNameLength/2)
		if strings.EqualFold(windows.UTF16ToString(characters), name) {
			return true
		}
		if record.NextEntryOffset == 0 {
			return false
		}
		offset += int(record.NextEntryOffset)
	}
	return false
}
