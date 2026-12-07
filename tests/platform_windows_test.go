package files_test

// The cases of this file state the Windows side of the private event log and of the relative paths of the requests. Windows keeps
// no file modes, so a private file and folder have the protected access list of core
// (platform.windows.private.protected-list-of-the-current-user): the current user owns them, and one entry allows the current
// user all access, which the folder passes to its contents. A path that starts with a separator names the root of a drive, and
// one with a volume names another drive, so neither is relative to the root.

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// currentUser is the security identifier of the user of the process, in the string form.
func currentUser(t *testing.T) string {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	return user.User.Sid.String()
}

// canonicalList is the access list of the security descriptor string form list as accessList returns it.
func canonicalList(t *testing.T, list string) string {
	t.Helper()
	descriptor, err := windows.SecurityDescriptorFromString(list)
	if err != nil {
		t.Fatal(err)
	}
	return descriptor.String()
}

// ownerOf is the security identifier of the owner of path, in the string form.
func ownerOf(t *testing.T, path string) string {
	t.Helper()
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	owner, _, err := descriptor.Owner()
	if err != nil {
		t.Fatal(err)
	}
	return owner.String()
}

// denyListing holds dir open without sharing, so every other open of dir, and with it its listing, fails with a sharing
// violation, and returns the text of that failure; the cleanup closes the handle, so the folder can be removed. An access list
// cannot refuse the listing to every user: Go opens a folder with FILE_FLAG_BACKUP_SEMANTICS, so a token whose backup privilege is
// enabled, as the elevated administrator of a GitHub Windows runner can be, reads a folder whose access list allows nobody. A
// sharing mode binds every open, whatever its privileges.
func denyListing(t *testing.T, dir string) string {
	t.Helper()
	name, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.FILE_LIST_DIRECTORY, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		t.Fatalf("open %s without sharing: %v", dir, err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(handle) })
	return windows.ERROR_SHARING_VIOLATION.Error()
}

// contract: log.writer.files-are-private
func TestTheFileAndTheFolderArePrivate(t *testing.T) {
	log := startLog(t, nil)
	user := currentUser(t)
	folder := filepath.Dir(log.Path())
	for path, want := range map[string]string{
		log.Path(): canonicalList(t, "D:P(A;;FA;;;"+user+")"),
		folder:     canonicalList(t, "D:P(A;OICI;FA;;;"+user+")"),
	} {
		if got := withoutAutoInherited(accessList(t, path)); got != want {
			t.Fatalf("%s has the access list %s, want %s", path, got, want)
		}
		if got := ownerOf(t, path); got != user {
			t.Fatalf("%s is owned by %s, want the current user %s", path, got, user)
		}
	}
}

func TestWindowsPathsThatStartWithASeparatorOrNameAVolumeAreNotRelative(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{`\etc\hosts`, `/etc/hosts`, `C:hosts`, `C:\hosts`, `\server\share\hosts`} {
		wantErrorContaining(t, textReply(t, root, map[string]any{"operation": "read", "id": "r", "path": path}), "must be relative")
		wantErrorContaining(t, textReply(t, root, map[string]any{"operation": "createFolder", "id": "f", "path": path}), "must be relative")
		events := serve(t, request(t, root, "l", path))
		if len(events) != 1 || events[0].Body.ID != "l" || !strings.Contains(events[0].Body.Error, "must be relative") {
			t.Fatalf("list %q: events = %+v, want an error containing %q", path, events, "must be relative")
		}
	}
}

// closedHandle reports whether err is the failure of an operation on a closed handle other than os.ErrClosed: on Windows the Stat
// of a closed os.File asks GetFileType of its handle, which fails with ERROR_INVALID_HANDLE.
func closedHandle(err error) bool { return errors.Is(err, windows.ERROR_INVALID_HANDLE) }
