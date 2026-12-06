package vfs

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func newTestHostFS(t *testing.T) (*HostFS, string) {
	t.Helper()

	root := t.TempDir()

	h, err := NewHostFS(root)
	if err != nil {
		t.Fatalf("NewHostFS() error = %v", err)
	}

	return h, root
}

func writeTestFile(t *testing.T, root, name, content string) {
	t.Helper()

	path := filepath.Join(root, name)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func readTestFile(t *testing.T, h *HostFS, name string) string {
	t.Helper()

	f, err := h.Open(name)
	if err != nil {
		t.Fatalf("Open(%q) error = %v", name, err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}

	return string(data)
}

func TestNewHostFS(t *testing.T) {
	root := t.TempDir()

	h, err := NewHostFS(root)
	if err != nil {
		t.Fatalf("NewHostFS() error = %v", err)
	}

	if h == nil {
		t.Fatal("NewHostFS() returned nil")
	}

	expected, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}

	if h.root != expected {
		t.Errorf("root = %q, want %q", h.root, expected)
	}
}

func TestNewHostFSWithRelativePath(t *testing.T) {
	root := "."

	h, err := NewHostFS(root)
	if err != nil {
		t.Fatalf("NewHostFS() error = %v", err)
	}

	expected, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}

	if h.root != expected {
		t.Errorf("root = %q, want %q", h.root, expected)
	}
}

func TestHostFSResolve(t *testing.T) {
	h, root := newTestHostFS(t)

	tests := []struct {
		name    string
		want    string
		wantErr error
	}{
		{
			name: ".",
			want: root,
		},
		{
			name: "",
			want: root,
		},
		{
			name: "file.txt",
			want: filepath.Join(root, "file.txt"),
		},
		{
			name: "dir/file.txt",
			want: filepath.Join(root, "dir", "file.txt"),
		},
		{
			name: "dir/../file.txt",
			want: filepath.Join(root, "file.txt"),
		},
		{
			name:    "../outside.txt",
			wantErr: fs.ErrPermission,
		},
		{
			name:    "..",
			wantErr: fs.ErrPermission,
		},
		{
			name:    "../../outside.txt",
			wantErr: fs.ErrPermission,
		},
		{
			name:    "/etc/passwd",
			wantErr: fs.ErrInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := h.resolve(tt.name)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("resolve() error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("resolve() error = %v", err)
			}

			if got != tt.want {
				t.Errorf("resolve() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestHostFSResolveAbsolutePath(t *testing.T) {
	h, _ := newTestHostFS(t)

	absolute := filepath.Join(string(filepath.Separator), "tmp", "file.txt")

	got, err := h.resolve(absolute)

	if got != "" {
		t.Errorf("resolve() path = %q, want empty", got)
	}

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("resolve() error = %v, want %v", err, fs.ErrInvalid)
	}
}

func TestHostFSOpen(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "hello.txt", "hello world")

	f, err := h.Open("hello.txt")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}

	if string(data) != "hello world" {
		t.Errorf("content = %q, want %q", data, "hello world")
	}
}

func TestHostFSOpenNestedFile(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "a/b/file.txt", "nested")

	if got := readTestFile(t, h, "a/b/file.txt"); got != "nested" {
		t.Errorf("content = %q, want %q", got, "nested")
	}
}

func TestHostFSOpenMissingFile(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.Open("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestHostFSOpenInvalidPath(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.Open("../outside.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Open() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestHostFSOpenAbsolutePath(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.Open(filepath.Join(string(filepath.Separator), "tmp", "file.txt"))

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("Open() error = %v, want %v", err, fs.ErrInvalid)
	}
}

func TestHostFSOpenDirectory(t *testing.T) {
	h, root := newTestHostFS(t)

	if err := os.Mkdir(filepath.Join(root, "dir"), 0755); err != nil {
		t.Fatal(err)
	}

	_, err := h.Open("dir")
	if err == nil {
		t.Fatalf("Expected error calling Open() on directory")
	}
}

func TestHostFSCreate(t *testing.T) {
	h, root := newTestHostFS(t)

	f, err := h.Create("hello.txt")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	content := []byte("hello world")

	if _, err = f.Write(content); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	if err = f.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	got, err2 := os.ReadFile(filepath.Join(root, "hello.txt"))
	if err2 != nil {
		t.Fatal(err2)
	}

	if string(got) != string(content) {
		t.Errorf("content = %q, want %q", got, content)
	}
}

func TestHostFSCreateNestedDirectories(t *testing.T) {
	h, root := newTestHostFS(t)

	f, err := h.Create("a/b/c/file.txt")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if _, err = f.Write([]byte("nested")); err != nil {
		t.Fatal(err)
	}

	if err = f.Close(); err != nil {
		t.Fatal(err)
	}

	got, err2 := os.ReadFile(filepath.Join(root, "a/b/c/file.txt"))
	if err2 != nil {
		t.Fatal(err2)
	}

	if string(got) != "nested" {
		t.Errorf("content = %q, want nested", got)
	}
}

func TestHostFSCreateTruncatesExistingFile(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "file.txt", "old content")

	f, err := h.Create("file.txt")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = f.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}

	if err = f.Close(); err != nil {
		t.Fatal(err)
	}

	got, err2 := os.ReadFile(filepath.Join(root, "file.txt"))
	if err2 != nil {
		t.Fatal(err2)
	}

	if string(got) != "new" {
		t.Errorf("content = %q, want %q", got, "new")
	}
}

func TestHostFSCreateInvalidPath(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.Create("../outside.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Create() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestHostFSCreateAbsolutePath(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.Create(filepath.Join(string(filepath.Separator), "tmp", "file.txt"))

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("Create() error = %v, want %v", err, fs.ErrInvalid)
	}
}

func TestHostFSCreateWhenParentIsFile(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "parent", "not a directory")

	_, err := h.Create("parent/file.txt")

	if err == nil {
		t.Fatal("Create() expected an error when parent is a file")
	}
}

func TestHostFSReadDir(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "dir/a.txt", "a")
	writeTestFile(t, root, "dir/b.txt", "b")
	writeTestFile(t, root, "dir/c.txt", "c")

	entries, err := h.ReadDir("dir")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) != 3 {
		t.Fatalf("ReadDir() returned %d entries, want 3", len(entries))
	}

	names := []string{"a.txt", "b.txt", "c.txt"}

	for i, entry := range entries {
		if entry.Name() != names[i] {
			t.Errorf("entry[%d] = %q, want %q", i, entry.Name(), names[i])
		}

		if entry.IsDir() {
			t.Errorf("entry %q unexpectedly identified as directory", entry.Name())
		}
	}

	_ = root
}

func TestHostFSReadDirSubdirectories(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "dir/sub/file.txt", "data")
	writeTestFile(t, root, "dir/file.txt", "data")

	entries, err := h.ReadDir("dir")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 2 {
		t.Fatalf("ReadDir() returned %d entries, want 2", len(entries))
	}

	if !entries[1].IsDir() {
		t.Errorf("expected subdirectory entry, got %q", entries[1].Name())
	}
}

func TestHostFSReadDirEmptyDirectory(t *testing.T) {
	h, root := newTestHostFS(t)

	if err := os.Mkdir(filepath.Join(root, "empty"), 0755); err != nil {
		t.Fatal(err)
	}

	entries, err := h.ReadDir("empty")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 0 {
		t.Errorf("ReadDir() returned %d entries, want 0", len(entries))
	}
}

func TestHostFSReadDirRoot(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "file.txt", "data")

	entries, err := h.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Errorf("ReadDir() returned %d entries, want 1", len(entries))
	}
}

func TestHostFSReadDirMissingDirectory(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.ReadDir("missing")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadDir() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestHostFSReadDirInvalidPath(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.ReadDir("../outside")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("ReadDir() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestHostFSRename(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "old.txt", "content")

	if err := h.Rename("old.txt", "new.txt"); err != nil {
		t.Fatalf("Rename() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "old.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("old file still exists or unexpected error: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(root, "new.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "content" {
		t.Errorf("content = %q, want content", got)
	}
}

func TestHostFSRenameIntoNestedDirectory(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "old.txt", "content")

	if err := os.Mkdir(filepath.Join(root, "destination"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := h.Rename("old.txt", "destination/new.txt"); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "destination/new.txt")); err != nil {
		t.Errorf("renamed file not found: %v", err)
	}
}

func TestHostFSRenameMissingSource(t *testing.T) {
	h, _ := newTestHostFS(t)

	err := h.Rename("missing.txt", "new.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestHostFSRenameInvalidOldPath(t *testing.T) {
	h, _ := newTestHostFS(t)

	err := h.Rename("../old.txt", "new.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestHostFSRenameInvalidNewPath(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "old.txt", "content")

	err := h.Rename("old.txt", "../new.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
	}

	if _, err := os.Stat(filepath.Join(root, "old.txt")); err != nil {
		t.Errorf("source file should remain unchanged: %v", err)
	}
}

func TestHostFSRenameAbsolutePath(t *testing.T) {
	h, _ := newTestHostFS(t)

	err := h.Rename(
		filepath.Join(string(filepath.Separator), "tmp", "old.txt"),
		"new.txt",
	)

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrInvalid)
	}
}

func TestHostFSStatFile(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "file.txt", "hello")

	info, err := h.Stat("file.txt")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Name() != "file.txt" {
		t.Errorf("Name() = %q, want file.txt", info.Name())
	}

	if info.Size() != 5 {
		t.Errorf("Size() = %d, want 5", info.Size())
	}

	if info.IsDir() {
		t.Error("expected file, got directory")
	}

	if info.Mode().IsRegular() == false {
		t.Error("expected regular file")
	}
}

func TestHostFSStatDirectory(t *testing.T) {
	h, root := newTestHostFS(t)

	if err := os.Mkdir(filepath.Join(root, "dir"), 0755); err != nil {
		t.Fatal(err)
	}

	info, err := h.Stat("dir")
	if err != nil {
		t.Fatal(err)
	}

	if !info.IsDir() {
		t.Error("expected directory")
	}
}

func TestHostFSStatRoot(t *testing.T) {
	h, _ := newTestHostFS(t)

	info, err := h.Stat(".")
	if err != nil {
		t.Fatal(err)
	}

	if !info.IsDir() {
		t.Error("root should be a directory")
	}
}

func TestHostFSStatMissingFile(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.Stat("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestHostFSStatInvalidPath(t *testing.T) {
	h, _ := newTestHostFS(t)

	_, err := h.Stat("../outside")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Stat() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestHostFSRemove(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "file.txt", "content")

	if err := h.Remove("file.txt"); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "file.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("file still exists or unexpected error: %v", err)
	}
}

func TestHostFSRemoveDirectory(t *testing.T) {
	h, root := newTestHostFS(t)

	if err := os.Mkdir(filepath.Join(root, "empty"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := h.Remove("empty"); err != nil {
		t.Fatalf("Remove() directory error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "empty")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("directory still exists or unexpected error: %v", err)
	}
}

func TestHostFSRemoveNonEmptyDirectory(t *testing.T) {
	h, root := newTestHostFS(t)

	writeTestFile(t, root, "dir/file.txt", "content")

	err := h.Remove("dir")

	if err == nil {
		t.Fatal("Remove() expected error for non-empty directory")
	}
}

func TestHostFSRemoveMissingFile(t *testing.T) {
	h, _ := newTestHostFS(t)

	err := h.Remove("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestHostFSRemoveInvalidPath(t *testing.T) {
	h, _ := newTestHostFS(t)

	err := h.Remove("../outside.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestHostFSRemoveAbsolutePath(t *testing.T) {
	h, _ := newTestHostFS(t)

	err := h.Remove(filepath.Join(string(filepath.Separator), "tmp", "file.txt"))

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrInvalid)
	}
}

func TestHostFSIntegration(t *testing.T) {
	h, root := newTestHostFS(t)

	// Create a file.
	f, err := h.Create("docs/readme.txt")
	if err != nil {
		t.Fatal(err)
	}

	if _, err = f.Write([]byte("virtual filesystem")); err != nil {
		t.Fatal(err)
	}

	if err = f.Close(); err != nil {
		t.Fatal(err)
	}

	// Stat the file.
	info, err2 := h.Stat("docs/readme.txt")
	if err2 != nil {
		t.Fatal(err2)
	}

	if info.Size() != int64(len("virtual filesystem")) {
		t.Errorf("unexpected file size: %d", info.Size())
	}

	// Read the file.
	if got := readTestFile(t, h, "docs/readme.txt"); got != "virtual filesystem" {
		t.Errorf("unexpected content: %q", got)
	}

	// List the directory.
	entries, err := h.ReadDir("docs")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Name() != "readme.txt" {
		t.Errorf("unexpected directory entries: %v", entries)
	}

	// Rename the file.
	if err := h.Rename("docs/readme.txt", "docs/guide.txt"); err != nil {
		t.Fatal(err)
	}

	if _, err := h.Stat("docs/readme.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("old file should not exist: %v", err)
	}

	if got := readTestFile(t, h, "docs/guide.txt"); got != "virtual filesystem" {
		t.Errorf("unexpected renamed content: %q", got)
	}

	// Remove the file.
	if err := h.Remove("docs/guide.txt"); err != nil {
		t.Fatal(err)
	}

	if _, err := h.Stat("docs/guide.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("removed file should not exist: %v", err)
	}

	// Verify the host filesystem reflects the operations.
	if _, err := os.Stat(filepath.Join(root, "docs", "guide.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("host file should not exist: %v", err)
	}
}

// Cross-platform path behavior

func TestHostFSResolvePlatformSpecificPaths(t *testing.T) {
	h, root := newTestHostFS(t)

	if runtime.GOOS == "windows" {
		tests := []struct {
			name    string
			wantErr error
		}{
			{`C:\outside.txt`, fs.ErrInvalid},
			{`..\outside.txt`, fs.ErrPermission},
			{`dir\..\file.txt`, nil},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := h.resolve(tt.name)

				if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
					t.Errorf("resolve() error = %v, want %v", err, tt.wantErr)
				}

				if tt.wantErr == nil && err != nil {
					t.Errorf("resolve() unexpected error = %v", err)
				}
			})
		}
	} else {
		got, err := h.resolve("dir/../file.txt")
		if err != nil {
			t.Fatal(err)
		}

		want := filepath.Join(root, "file.txt")
		if got != want {
			t.Errorf("resolve() = %q, want %q", got, want)
		}
	}
}
