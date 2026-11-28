package files_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// listedEntry is one entry of a list reply.
type listedEntry struct {
	Name      string `json:"name"`
	Directory bool   `json:"directory"`
}

// listedEntries returns the entries of a list reply.
func listedEntries(t *testing.T, reply map[string]any) []listedEntry {
	t.Helper()
	raw, err := json.Marshal(reply["entries"])
	if err != nil {
		t.Fatal(err)
	}
	var entries []listedEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("entries of %v: %v", reply, err)
	}
	return entries
}

// A link whose target lies outside the root reports its own information, not the target's: the target is a folder, but the
// link is not a folder of the root. A link inside the root still reports the kind of its target.
func TestListReportsALinkOutsideTheRootAsItself(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	inner := filepath.Join(root, "inner")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "out")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(inner, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	reply := textReply(t, root, map[string]any{"operation": "list", "id": "l", "path": ""})
	want := map[string]bool{"alias": true, "inner": true, "out": false}
	got := map[string]bool{}
	for _, entry := range listedEntries(t, reply) {
		got[entry.Name] = entry.Directory
	}
	for name, directory := range want {
		if got[name] != directory {
			t.Fatalf("entry %s has directory %v, want %v: reply %v", name, got[name], directory, reply)
		}
	}
}

// A folder with more than 10000 direct entries fails the listing with the entry limit, and a folder of exactly 10000 entries lists.
func TestListRefusesAFolderWithMoreThanTheEntryLimit(t *testing.T) {
	root := t.TempDir()
	for i := 0; i <= 10000; i++ {
		file, err := os.Create(filepath.Join(root, fmt.Sprintf("f%05d", i)))
		if err != nil {
			t.Fatal(err)
		}
		file.Close()
	}
	wantError(t, textReply(t, root, map[string]any{"operation": "list", "id": "l", "path": ""}), "list has more than 10000 entries")
	if err := os.Remove(filepath.Join(root, "f00000")); err != nil {
		t.Fatal(err)
	}
	if got := len(listedEntries(t, textReply(t, root, map[string]any{"operation": "list", "id": "m", "path": ""}))); got != 10000 {
		t.Fatalf("listed %d entries, want 10000", got)
	}
}
