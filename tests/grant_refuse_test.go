package files_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	files "github.com/soksak-app/sidecar-files/src/files"
)

// grantReply sends one request with the grant member of a core grant request and returns its reply body.
func grantReply(t *testing.T, root string, body map[string]any) map[string]any {
	t.Helper()
	line, err := json.Marshal(map[string]any{"surface": "state:files:g1", "root": root, "grant": true, "body": body})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := files.Serve(bytes.NewReader(append(line, '\n')), &out, nil); err != nil {
		t.Fatalf("serve: %v", err)
	}
	var event map[string]any
	if err := json.Unmarshal(out.Bytes(), &event); err != nil {
		t.Fatalf("invalid event %q: %v", out.String(), err)
	}
	reply, ok := event["body"].(map[string]any)
	if !ok {
		t.Fatalf("event without body: %s", out.String())
	}
	return reply
}

// A grant request reads only: a write, a create, a watch and a snapshot are refused with the grant text, and none of them runs.
func TestAGrantRequestRefusesEveryOperationThatWritesCreatesOrKeepsState(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "doc.txt")
	if err := os.WriteFile(target, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	refused := []map[string]any{
		{"operation": "write", "id": "w", "path": "doc.txt", "text": "changed", "expect": nil, "bom": false},
		{"operation": "writeBytes", "id": "b", "path": "doc.txt", "data": "AAAA", "expect": nil},
		{"operation": "createFolder", "id": "c", "path": "made"},
		{"operation": "watch", "id": "x", "paths": []string{""}},
		{"operation": "snapshot", "id": "s"},
	}
	for _, body := range refused {
		reply := grantReply(t, root, body)
		want := "grant request refuses operation " + body["operation"].(string)
		if got, _ := reply["error"].(string); got != want {
			t.Fatalf("reply = %v, want the error %q", reply, want)
		}
	}
	if got, _ := os.ReadFile(target); string(got) != "keep" {
		t.Fatalf("the granted folder was written: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "made")); !os.IsNotExist(err) {
		t.Fatalf("the granted folder got a created folder: %v", err)
	}
}

// A grant request still lists, reads and reads bytes of the granted folder.
func TestAGrantRequestStillReadsTheGrantedFolder(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "doc.txt"), []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	if reply := grantReply(t, root, map[string]any{"operation": "list", "id": "l", "path": ""}); reply["error"] != nil {
		t.Fatalf("list refused: %v", reply)
	}
	if reply := grantReply(t, root, map[string]any{"operation": "read", "id": "r", "path": "doc.txt"}); reply["error"] != nil {
		t.Fatalf("read refused: %v", reply)
	}
	if reply := grantReply(t, root, map[string]any{"operation": "readBytes", "id": "b", "path": "doc.txt"}); reply["error"] != nil {
		t.Fatalf("readBytes refused: %v", reply)
	}
}
