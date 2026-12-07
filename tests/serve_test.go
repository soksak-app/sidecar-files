package files_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/soksak-app/sidecar-files/src/files"
)

// serve 는 요청 줄들을 처리하고 받은 이벤트를 반환한다.
func serve(t *testing.T, lines ...string) []files.Event {
	t.Helper()
	var out bytes.Buffer
	if err := files.Serve(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out, nil); err != nil {
		t.Fatalf("serve: %v", err)
	}
	var events []files.Event
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var event files.Event
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatalf("invalid event %q: %v", line, err)
		}
		events = append(events, event)
	}
	return events
}

// closedLine is the close message of a surface. The root is encoded as a JSON string, so the backslashes of a Windows path are
// escaped.
func closedLine(t *testing.T, surface, root string) string {
	t.Helper()
	line, err := json.Marshal(map[string]any{"surface": surface, "root": root, "closed": true})
	if err != nil {
		t.Fatal(err)
	}
	return string(line)
}

func request(t *testing.T, root, id, path string) string {
	t.Helper()
	line, err := json.Marshal(map[string]any{"surface": "state:files:p1", "root": root,
		"body": map[string]any{"operation": "list", "id": id, "path": path}})
	if err != nil {
		t.Fatal(err)
	}
	return string(line)
}

func TestListReturnsDirectoriesFirstThenFilesByName(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"src", "b-dir"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"z.txt", "a.txt", "src/main.go"} {
		if err := os.WriteFile(filepath.Join(root, file), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "b-dir", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Each entry gets a fixed modification time, so the listing is compared as one literal text.
	for i, entry := range []string{"b-dir", "src", "a.txt", "z.txt", "src/main.go"} {
		at := time.UnixMilli(1700000000000 + int64(i)*1000)
		if err := os.Chtimes(filepath.Join(root, entry), at, at); err != nil {
			t.Fatal(err)
		}
	}
	events := serve(t, request(t, root, "1", ""), request(t, root, "2", "src"), request(t, root, "3", "b-dir/empty"))
	if got, _ := json.Marshal(events[2].Body); string(got) != `{"id":"3","entries":[]}` {
		t.Fatalf("empty listing = %s", got)
	}
	events = events[:2]
	if len(events) != 2 {
		t.Fatalf("events = %+v", events)
	}
	got, _ := json.Marshal(events[0].Body)
	want := `{"id":"1","entries":[{"directory":true,"modified":1700000000000,"name":"b-dir"},{"directory":true,"modified":1700000001000,"name":"src"},{"directory":false,"modified":1700000002000,"name":"a.txt"},{"directory":false,"modified":1700000003000,"name":"z.txt"}]}`
	if string(got) != want {
		t.Fatalf("root listing = %s, want %s", got, want)
	}
	if events[0].Surface != "state:files:p1" {
		t.Fatalf("surface = %q", events[0].Surface)
	}
	if got, _ := json.Marshal(events[1].Body); string(got) != `{"id":"2","entries":[{"directory":false,"modified":1700000004000,"name":"main.go"}]}` {
		t.Fatalf("src listing = %s", got)
	}
}

// A symbolic link with a target carries the modification time of its target, as it carries the kind of its target; a link without a
// target carries its own modification time (docs/spec/files.md, list).
func TestListReturnsTheModificationTimeOfEachEntryInMilliseconds(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "art"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "hero.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("hero.png", filepath.Join(root, "link.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing.png", filepath.Join(root, "dangling.png")); err != nil {
		t.Fatal(err)
	}
	art, hero := time.UnixMilli(1700000000123), time.UnixMilli(1700000005456)
	if err := os.Chtimes(filepath.Join(root, "art"), art, art); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(root, "hero.png"), hero, hero); err != nil {
		t.Fatal(err)
	}
	dangling, err := os.Lstat(filepath.Join(root, "dangling.png"))
	if err != nil {
		t.Fatal(err)
	}
	events := serve(t, request(t, root, "1", ""))
	got, _ := json.Marshal(events[0].Body)
	want := fmt.Sprintf(`{"id":"1","entries":[{"directory":true,"modified":1700000000123,"name":"art"},{"directory":false,"modified":%d,"name":"dangling.png"},{"directory":false,"modified":1700000005456,"name":"hero.png"},{"directory":false,"modified":1700000005456,"name":"link.png"}]}`, dangling.ModTime().UnixMilli())
	if string(got) != want {
		t.Fatalf("listing = %s, want %s", got, want)
	}
}

func TestListRejectsPathsOutsideTheRootAndReportsFailuresWithTheRequestID(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	// The text of a missing file is the text of the system: "no such file or directory" on POSIX, "The system cannot find the
	// file specified." on Windows.
	_, missing := os.Lstat(filepath.Join(root, "missing"))
	var lookup *os.PathError
	if !errors.As(missing, &lookup) {
		t.Fatalf("the lookup of a missing file gave %v", missing)
	}
	cases := map[string]string{"..": "leaves the root", "/etc": "must be relative", "link": "leaves the root", "missing": lookup.Err.Error()}
	for path, message := range cases {
		events := serve(t, request(t, root, "r", path))
		if len(events) != 1 || events[0].Body.ID != "r" || !strings.Contains(events[0].Body.Error, message) {
			t.Fatalf("path %q: events = %+v, want an error containing %q", path, events, message)
		}
	}
	events := serve(t, request(t, "", "r", ""))
	if len(events) != 1 || !strings.Contains(events[0].Body.Error, "requires a root") {
		t.Fatalf("missing root: %+v", events)
	}
}

func TestClosedIsAnsweredAfterItsWatchesEnd(t *testing.T) {
	root := t.TempDir()
	var out bytes.Buffer
	input := request(t, root, "r1", ".") + "\n" + closedLine(t, "state:files:p1", root) + "\n"
	if err := files.Serve(strings.NewReader(input), &out, nil); err != nil {
		t.Fatalf("serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	var answer map[string]any
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &answer); err != nil {
		t.Fatalf("invalid answer %q: %v", lines[len(lines)-1], err)
	}
	if want := map[string]any{"surface": "state:files:p1", "closed": true}; fmt.Sprint(answer) != fmt.Sprint(want) {
		t.Fatalf("the last message is %v, want the close answer %v", answer, want)
	}
}

// An invalid request is refused and the sidecar keeps running: a request whose surface can be read is answered with its error,
// and a line without a readable surface has no reply, so it is only logged and the next request is answered.
func TestAnInvalidRequestIsRefusedAndTheSidecarKeepsRunning(t *testing.T) {
	root := t.TempDir()
	events := serve(t, `{"surface": 3`, `{"surface":"state:files:p1","body":"not an object"}`, request(t, root, "7", ""))
	if len(events) != 2 {
		t.Fatalf("events = %d, want the refusal and the answer of the valid request", len(events))
	}
	if events[0].Surface != "state:files:p1" || events[0].Body == nil || events[0].Body.Error == "" {
		t.Fatalf("refusal = %+v, want an error reply on the surface", events[0])
	}
	if events[1].Body == nil || events[1].Body.ID != "7" || events[1].Body.Error != "" {
		t.Fatalf("answer = %+v, want the listing of request 7", events[1])
	}
}
