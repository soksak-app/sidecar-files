package files_test

// The cases of this file state the Windows side of the POSIX members of the file operations (docs/spec/files.md). Windows keeps
// no file modes, so a created file or folder takes the access list that it inherits from its folder, as the files of a release
// do (core docs/spec/installation.md); an existing file keeps its access list, its identity, its hard links and its alternate data
// streams; and `executable` gives the file the protected access list that core maps the mode 0755 to (core docs/spec/hosts.md),
// in which the owner has all access and Everyone reads and executes. Windows starts a file as a program by its extension.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// accessList returns the access list of path in the security descriptor string form.
func accessList(t *testing.T, path string) string {
	t.Helper()
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("access list of %s: %v", path, err)
	}
	return descriptor.String()
}

// withoutAutoInherited removes the flags AI and AR from the control of an access list in the security descriptor string form.
// Windows sets AI on the access list that it writes and propagates, and the flag states how the list was made, not which access
// it gives; the contract states the protection and the entries of a list.
func withoutAutoInherited(list string) string {
	control, entries, found := strings.Cut(strings.TrimPrefix(list, "D:"), "(")
	if !strings.HasPrefix(list, "D:") || !found {
		return list
	}
	control = strings.NewReplacer("AI", "", "AR", "").Replace(control)
	return "D:" + control + "(" + entries
}

// executableAccess is the access list of the mode 0755 for the owner of path, in the form that accessList returns.
func executableAccess(t *testing.T, path string) string {
	t.Helper()
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	owner, _, err := descriptor.Owner()
	if err != nil {
		t.Fatal(err)
	}
	want, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + owner.String() + ")(A;;FRFX;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	return withoutAutoInherited(want.String())
}

// wantWritable requires that path is not read-only: Go reports a read-only file with the mode 0444 on Windows.
func wantWritable(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o666 {
		t.Fatalf("%s has mode %o, want a file that is not read-only (0666)", path, info.Mode().Perm())
	}
}

// protectCurrentUser gives path a protected access list with one entry that allows the current user all access, and returns it.
func protectCurrentUser(t *testing.T, path string) string {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		t.Fatal(err)
	}
	list, _, err := descriptor.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil); err != nil {
		t.Fatal(err)
	}
	return accessList(t, path)
}

func TestWindowsWriteCreatesAFileWithTheAccessListOfItsFolder(t *testing.T) {
	text := "@echo made\r\n"
	for _, executable := range []any{nil, false} {
		root := t.TempDir()
		reference := filepath.Join(root, "reference.txt")
		if err := os.WriteFile(reference, nil, 0o666); err != nil {
			t.Fatal(err)
		}
		body := map[string]any{"operation": "write", "id": "w", "path": "made.cmd", "text": text, "expect": nil, "bom": false}
		if executable != nil {
			body["executable"] = executable
		}
		if reply := textReply(t, root, body); reply["version"] != version([]byte(text)) {
			t.Fatalf("executable %v: reply = %v", executable, reply)
		}
		made := filepath.Join(root, "made.cmd")
		if got, want := accessList(t, made), accessList(t, reference); got != want {
			t.Fatalf("executable %v: access list %s, want %s, the list that a file of the folder inherits", executable, got, want)
		}
		wantWritable(t, made)
	}
}

func TestWindowsWriteKeepsTheAccessListIdentityLinksAndStreamsOfAnExistingFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "f.txt")
	old := "a longer first content\n"
	if err := os.WriteFile(path, []byte(old), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+":soksak", []byte("kept"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(path, filepath.Join(root, "hard.txt")); err != nil {
		t.Fatal(err)
	}
	protected := protectCurrentUser(t, path)
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	reply := textReply(t, root, map[string]any{"operation": "write", "id": "w", "path": "f.txt", "text": "short", "expect": version([]byte(old)), "bom": false, "executable": false})
	if reply["version"] != version([]byte("short")) {
		t.Fatalf("reply = %v", reply)
	}
	if got := contentOf(t, path); got != "short" {
		t.Fatalf("content = %q, want the shorter text without the old tail", got)
	}
	if got := contentOf(t, filepath.Join(root, "hard.txt")); got != "short" {
		t.Fatalf("hard link content = %q", got)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(before, after) {
		t.Fatal("the write replaced the file instead of writing it in place")
	}
	if got := accessList(t, path); got != protected {
		t.Fatalf("access list %s, want the kept list %s", got, protected)
	}
	if got := contentOf(t, path+":soksak"); got != "kept" {
		t.Fatalf("alternate data stream = %q, want kept", got)
	}
	wantWritable(t, path)
}

func TestWindowsWriteExecutableGivesTheAccessListOfTheMode0755(t *testing.T) {
	root := t.TempDir()
	text := "@echo run\r\n"
	reply := textReply(t, root, map[string]any{"operation": "write", "id": "w", "path": "run.cmd", "text": text, "expect": nil, "bom": false, "executable": true})
	if reply["version"] != version([]byte(text)) {
		t.Fatalf("new file: reply = %v", reply)
	}
	made := filepath.Join(root, "run.cmd")
	if got, want := withoutAutoInherited(accessList(t, made)), executableAccess(t, made); got != want {
		t.Fatalf("new file: access list %s, want %s", got, want)
	}
	path := filepath.Join(root, "old.cmd")
	if err := os.WriteFile(path, []byte("old"), 0o666); err != nil {
		t.Fatal(err)
	}
	protectCurrentUser(t, path)
	reply = textReply(t, root, map[string]any{"operation": "write", "id": "w", "path": "old.cmd", "text": "new", "expect": version([]byte("old")), "bom": false, "executable": true})
	if reply["version"] != version([]byte("new")) {
		t.Fatalf("existing file: reply = %v", reply)
	}
	if got, want := withoutAutoInherited(accessList(t, path)), executableAccess(t, path); got != want {
		t.Fatalf("existing file: access list %s, want %s", got, want)
	}
	if got := contentOf(t, path); got != "new" {
		t.Fatalf("existing file: content = %q", got)
	}
}

func TestWindowsWriteExecutableRefusesAChangeOnDiskWithoutChangingTheAccessList(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "run.cmd")
	if err := os.WriteFile(path, []byte("changed"), 0o666); err != nil {
		t.Fatal(err)
	}
	protected := protectCurrentUser(t, path)
	reply := textReply(t, root, map[string]any{"operation": "write", "id": "w", "path": "run.cmd", "text": "new", "expect": version([]byte("old")), "bom": false, "executable": true})
	wantError(t, reply, "changed on disk: run.cmd")
	if got := accessList(t, path); got != protected {
		t.Fatalf("access list %s, want the kept list %s", got, protected)
	}
	if got := contentOf(t, path); got != "changed" {
		t.Fatalf("content = %q, want it unchanged", got)
	}
}

func TestWindowsCreateFolderCreatesFoldersWithTheAccessListOfTheirParent(t *testing.T) {
	root := t.TempDir()
	reference := filepath.Join(root, "reference")
	if err := os.Mkdir(reference, 0o777); err != nil {
		t.Fatal(err)
	}
	reply := textReply(t, root, map[string]any{"operation": "createFolder", "id": "f", "path": ".moai/config"})
	if got, _ := reply["error"].(string); got != "" || reply["id"] != "f" {
		t.Fatalf("createFolder = %v", reply)
	}
	// Each created folder is compared with a folder that os.Mkdir creates in the same parent.
	inner := filepath.Join(root, ".moai", "reference")
	if err := os.Mkdir(inner, 0o777); err != nil {
		t.Fatal(err)
	}
	for folder, sibling := range map[string]string{".moai": reference, filepath.Join(".moai", "config"): inner} {
		if got, want := accessList(t, filepath.Join(root, folder)), accessList(t, sibling); got != want {
			t.Fatalf("%s has the access list %s, want %s, the list that a folder of the parent inherits", folder, got, want)
		}
	}
}
