package files_test

import (
	"os"
	"path/filepath"
	"testing"
)

// A grant request reads only inside the granted folder: a read or readBytes path that leaves the folder through `..` or through a
// symbolic link whose target lies outside it fails with the containment text, as a project request does.
func TestAGrantRequestRefusesAPathThatLeavesTheGrantedFolder(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "link.txt")); err != nil {
		t.Fatal(err)
	}
	for _, body := range []map[string]any{
		{"operation": "read", "id": "r1", "path": "../secret.txt"},
		{"operation": "read", "id": "r2", "path": "link.txt"},
		{"operation": "readBytes", "id": "b1", "path": "../secret.txt"},
		{"operation": "readBytes", "id": "b2", "path": "link.txt"},
	} {
		wantErrorContaining(t, grantReply(t, root, body), "leaves the root")
	}
}

// A grant request reads at most 32 MiB with readBytes, and a larger file fails with the byte limit text.
func TestAGrantRequestRefusesAFileAboveTheByteLimit(t *testing.T) {
	root := t.TempDir()
	large := filepath.Join(root, "large.bin")
	file, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(33554432 + 1); err != nil {
		t.Fatal(err)
	}
	file.Close()
	wantError(t, grantReply(t, root, map[string]any{"operation": "readBytes", "id": "b", "path": "large.bin"}),
		"file is 33554433 bytes, above the 33554432-byte limit: large.bin")
}
