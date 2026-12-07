package files_test

// The sidecar reads files that another process may replace while it reads them: the host writes the log policy, and an editor
// saves a project file, by writing a new file and renaming it over the old one. On Windows that rename fails with "Access is
// denied" while another handle holds the file open without FILE_SHARE_DELETE, which os.Open and os.ReadFile do not give, so a
// read of the sidecar must not make the replace of the host or of an editor fail. The sidecar reads such files only through the
// shared open of the platform, which shares reading, writing and deletion. Sharing deletion is not enough: MoveFileEx, which
// os.Rename uses, still fails while any handle to the replaced file is open, so a replace goes through the rename of the platform,
// which replaces with POSIX semantics on Windows; the sidecar moves its own files only through it (S75-1).

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/soksak-app/sidecar-files/src/platform"
)

func TestTheSidecarReadsFilesOnlyThroughTheSharedOpen(t *testing.T) {
	direct := regexp.MustCompile(`\bos\.(?:ReadFile|Open|Rename)\(`)
	var found []string
	err := filepath.WalkDir(filepath.Join("..", "src"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// The platform holds the shared open itself.
		if entry.IsDir() && entry.Name() == "platform" {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for number, line := range strings.Split(string(text), "\n") {
			if direct.MatchString(line) {
				found = append(found, filepath.ToSlash(path)+":"+strings.TrimSpace(strings.Split(line, "//")[0])+" (line "+strconv.Itoa(number+1)+")")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Fatalf("the sidecar reads or moves files without the shared open or the rename of the platform:\n%s", strings.Join(found, "\n"))
	}
}

// A file held open by the shared open of the platform, as the policy reader and the text read hold it while they read, can be
// replaced by the rename of the platform over it, as the host must replace the policy; the open handle keeps reading the content
// that it opened.
func TestAFileHeldByTheSharedOpenCanBeReplacedByARename(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "log-policy.json")
	if err := os.WriteFile(path, []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	held, err := platform.OpenShared(path)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	next := path + ".next"
	if err := os.WriteFile(next, []byte("after"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := platform.Rename(next, path); err != nil {
		t.Fatalf("a rename over the file held by the shared open failed: %v", err)
	}
	if text, err := platform.ReadFile(path); err != nil || string(text) != "after" {
		t.Fatalf("the replaced file reads %q, %v, want after", text, err)
	}
	if text, err := io.ReadAll(held); err != nil || string(text) != "before" {
		t.Fatalf("the held handle reads %q, %v, want before", text, err)
	}
}
