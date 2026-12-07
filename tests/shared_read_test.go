package files_test

// The sidecar reads files that another process may replace while it reads them: the host writes the log policy, and an editor
// saves a project file, by writing a new file and renaming it over the old one. On Windows that rename fails with "Access is
// denied" while another handle holds the file open without FILE_SHARE_DELETE, which os.Open and os.ReadFile do not give, so a
// read of the sidecar must not make the replace of the host or of an editor fail. The sidecar reads such files only through the
// shared open of the platform, which shares reading, writing and deletion (S75-1).

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestTheSidecarReadsFilesOnlyThroughTheSharedOpen(t *testing.T) {
	direct := regexp.MustCompile(`\bos\.(?:ReadFile|Open)\(`)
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
		t.Fatalf("the sidecar reads files without the shared open of the platform:\n%s", strings.Join(found, "\n"))
	}
}
