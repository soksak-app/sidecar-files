//go:build unix

package files_test

// The cases of this file state the POSIX side of the file operations: the umask, the inode, the hard link count, the mode
// bits, extended attributes and FIFOs. Windows has none of them in this form, and the meaning of these members of the contract
// on Windows is S75-7.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// processUmask reads the umask of the process. The call sets it twice and restores it; no test runs in parallel.
func processUmask() os.FileMode {
	previous := syscall.Umask(0)
	syscall.Umask(previous)
	return os.FileMode(previous)
}

func TestCreateFolderCreatesMissingParentsWithUmaskMode(t *testing.T) {
	root := t.TempDir()
	reply := textReply(t, root, map[string]any{"operation": "createFolder", "id": "f", "path": ".moai/config"})
	if got, _ := reply["error"].(string); got != "" {
		t.Fatalf("createFolder = %v", reply)
	}
	if reply["id"] != "f" {
		t.Fatalf("createFolder reply = %v, want id f", reply)
	}
	info, err := os.Stat(filepath.Join(root, ".moai", "config"))
	if err != nil || !info.IsDir() {
		t.Fatalf("the folder .moai/config is not a folder: %v", err)
	}
	if want := os.FileMode(0o777) &^ processUmask(); info.Mode().Perm() != want {
		t.Fatalf("mode %o, want %o (0777 masked by the umask)", info.Mode().Perm(), want)
	}
}

func inode(t *testing.T, path string) *syscall.Stat_t {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Sys().(*syscall.Stat_t)
}

func TestReadRejectsAFifo(t *testing.T) {
	root := t.TempDir()
	if err := unix.Mkfifo(filepath.Join(root, "pipe"), 0o644); err != nil {
		t.Fatal(err)
	}
	wantError(t, textReply(t, root, map[string]any{"operation": "read", "id": "r", "path": "pipe"}), "not a regular file: pipe")
}

func TestWriteWithExpectReplacesTheContentInPlace(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "f.txt")
	old := "a longer first content\n"
	if err := os.WriteFile(path, []byte(old), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := unix.Setxattr(path, "user.soksak", []byte("kept"), 0); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, filepath.Join(root, "hard.txt")); err != nil {
		t.Fatal(err)
	}
	before := inode(t, path)
	reply := textReply(t, root, map[string]any{"operation": "write", "id": "w", "path": "f.txt", "text": "short", "expect": version([]byte(old)), "bom": false})
	if got, _ := json.Marshal(reply); string(got) != `{"id":"w","version":"`+version([]byte("short"))+`"}` {
		t.Fatalf("reply = %s", got)
	}
	if got := contentOf(t, path); got != "short" {
		t.Fatalf("content = %q, want the shorter text without the old tail", got)
	}
	if got := contentOf(t, filepath.Join(root, "hard.txt")); got != "short" {
		t.Fatalf("hard link content = %q", got)
	}
	after := inode(t, path)
	if after.Ino != before.Ino || after.Nlink != 2 || after.Mode != before.Mode {
		t.Fatalf("inode %d nlink %d mode %o, want inode %d nlink 2 mode %o", after.Ino, after.Nlink, after.Mode, before.Ino, before.Mode)
	}
	attribute := make([]byte, 16)
	n, err := unix.Getxattr(path, "user.soksak", attribute)
	if err != nil || string(attribute[:n]) != "kept" {
		t.Fatalf("extended attribute = %q, %v", attribute[:n], err)
	}
	// bom 이면 BOM 과 text 를 쓰고, 그 바이트의 SHA-256 을 돌려준다.
	reply = textReply(t, root, map[string]any{"operation": "write", "id": "w", "path": "f.txt", "text": "x\r\n", "expect": version([]byte("short")), "bom": true})
	if want := "\xef\xbb\xbfx\r\n"; reply["version"] != version([]byte(want)) || contentOf(t, path) != want {
		t.Fatalf("reply = %v, content = %q, want %q", reply, contentOf(t, path), want)
	}
}

// contract: log.writer.files-are-private
func TestTheFileAndTheFolderArePrivate(t *testing.T) {
	log := startLog(t, nil)
	info, err := os.Stat(log.Path())
	if err != nil {
		t.Fatal(err)
	}
	folder, err := os.Stat(filepath.Dir(log.Path()))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 || folder.Mode().Perm() != 0o700 {
		t.Fatalf("file %v, folder %v", info.Mode().Perm(), folder.Mode().Perm())
	}
}

// denyListing takes the read and search access of dir away and returns the text of the failure of its listing; the cleanup
// gives the access back, so the folder can be removed.
func denyListing(t *testing.T, dir string) string {
	t.Helper()
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	return "permission denied"
}

// closedHandle reports whether err is the failure of an operation on a closed handle other than os.ErrClosed; POSIX has none.
func closedHandle(err error) bool { return false }
