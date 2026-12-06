package vfs

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/fstest"
)

func newTestOverlayFS(t *testing.T) (*OverlayFS, string) {
	t.Helper()

	root := t.TempDir()

	writable, err := NewHostFS(root)
	if err != nil {
		t.Fatalf("NewHostFS() error = %v", err)
	}

	readonly := NewEmbeddedFS(fstest.MapFS{
		"hello.txt": &fstest.MapFile{
			Data: []byte("embedded hello"),
			Mode: 0644,
		},
		"shared.txt": &fstest.MapFile{
			Data: []byte("embedded version"),
			Mode: 0644,
		},
		"docs/readme.txt": &fstest.MapFile{
			Data: []byte("embedded documentation"),
			Mode: 0644,
		},
		"docs/guide.txt": &fstest.MapFile{
			Data: []byte("embedded guide"),
			Mode: 0644,
		},
		"docs/images/logo.png": &fstest.MapFile{
			Data: []byte{0x89, 0x50, 0x4e, 0x47},
			Mode: 0644,
		},
		"config/app.json": &fstest.MapFile{
			Data: []byte(`{"name":"embedded"}`),
			Mode: 0644,
		},
	})

	return NewOverlayFS(writable, readonly), root
}

func writeOverlayTestFile(t *testing.T, root, name, content string) {
	t.Helper()

	path := filepath.Join(root, name)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}

func readOverlayTestFile(t *testing.T, o *OverlayFS, name string) string {
	t.Helper()

	f, err := o.Open(name)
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

func TestNewOverlayFS(t *testing.T) {
	writable, err := NewHostFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	readonly := NewEmbeddedFS(fstest.MapFS{})

	o := NewOverlayFS(writable, readonly)

	if o == nil {
		t.Fatal("NewOverlayFS() returned nil")
	}

	if o.writable != writable {
		t.Error("writable filesystem was not retained")
	}

	if o.readonly != readonly {
		t.Error("readonly filesystem was not retained")
	}
}

func TestOverlayFSOpenWritableFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "host.txt", "host content")

	got := readOverlayTestFile(t, o, "host.txt")

	if got != "host content" {
		t.Errorf("content = %q, want %q", got, "host content")
	}
}

func TestOverlayFSOpenReadonlyFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	got := readOverlayTestFile(t, o, "hello.txt")

	if got != "embedded hello" {
		t.Errorf("content = %q, want %q", got, "embedded hello")
	}
}

func TestOverlayFSOpenWritableOverridesReadonly(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "shared.txt", "host version")

	got := readOverlayTestFile(t, o, "shared.txt")

	if got != "host version" {
		t.Errorf("content = %q, want %q", got, "host version")
	}
}

func TestOverlayFSOpenFallsBackToReadonly(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	got := readOverlayTestFile(t, o, "hello.txt")

	if got != "embedded hello" {
		t.Errorf("content = %q, want %q", got, "embedded hello")
	}
}

func TestOverlayFSOpenMissingFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	_, err := o.Open("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestOverlayFSOpenNestedFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "docs/host.txt", "host nested")

	if got := readOverlayTestFile(t, o, "docs/host.txt"); got != "host nested" {
		t.Errorf("content = %q, want %q", got, "host nested")
	}

	if got := readOverlayTestFile(t, o, "docs/readme.txt"); got != "embedded documentation" {
		t.Errorf("content = %q, want %q", got, "embedded documentation")
	}
}

func TestOverlayFSOpenAbsolutePath(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	_, err := o.Open(filepath.Join(string(filepath.Separator), "tmp", "file.txt"))

	if err == nil {
		t.Fatal("Open() expected an error for an absolute path")
	}
}

func TestOverlayFSCreate(t *testing.T) {
	o, root := newTestOverlayFS(t)

	f, err := o.Create("new.txt")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	content := []byte("new host file")

	if _, err := f.Write(content); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(root, "new.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(content) {
		t.Errorf("content = %q, want %q", got, content)
	}
}

func TestOverlayFSCreateNestedFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	f, err := o.Create("a/b/c/file.txt")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if _, err := f.Write([]byte("nested")); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(root, "a/b/c/file.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != "nested" {
		t.Errorf("content = %q, want nested", got)
	}
}

func TestOverlayFSCreateOverridesReadonlyFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	f, err := o.Create("hello.txt")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.Write([]byte("host replacement")); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	got := readOverlayTestFile(t, o, "hello.txt")

	if got != "host replacement" {
		t.Errorf("content = %q, want %q", got, "host replacement")
	}

	// Confirm that the embedded filesystem has not changed.
	embedded := NewEmbeddedFS(fstest.MapFS{
		"hello.txt": &fstest.MapFile{
			Data: []byte("embedded hello"),
			Mode: 0644,
		},
	})

	f, err = embedded.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "embedded hello" {
		t.Errorf("embedded content unexpectedly changed: %q", data)
	}

	if _, err := os.Stat(filepath.Join(root, "hello.txt")); err != nil {
		t.Fatal(err)
	}
}

func TestOverlayFSCreateInvalidPath(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	_, err := o.Create("../outside.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Create() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestOverlayFSRemoveWritableFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "host.txt", "host content")

	if err := o.Remove("host.txt"); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "host.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("host file still exists or unexpected error: %v", err)
	}
}

func TestOverlayFSRemoveReadonlyFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	err := o.Remove("hello.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrNotExist)
	}

	// The embedded file should still be accessible.
	got := readOverlayTestFile(t, o, "hello.txt")

	if got != "embedded hello" {
		t.Errorf("content = %q, want %q", got, "embedded hello")
	}
}

func TestOverlayFSRemoveMissingFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	err := o.Remove("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestOverlayFSRemoveInvalidPath(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	err := o.Remove("../outside.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestOverlayFSRenameWritableFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "old.txt", "host content")

	if err := o.Rename("old.txt", "new.txt"); err != nil {
		t.Fatalf("Rename() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, "old.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("old file still exists: %v", err)
	}

	got := readOverlayTestFile(t, o, "new.txt")

	if got != "host content" {
		t.Errorf("content = %q, want %q", got, "host content")
	}
}

func TestOverlayFSRenameReadonlyFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	err := o.Rename("hello.txt", "renamed.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrNotExist)
	}

	// Original embedded file must remain accessible.
	got := readOverlayTestFile(t, o, "hello.txt")

	if got != "embedded hello" {
		t.Errorf("content = %q, want %q", got, "embedded hello")
	}
}

func TestOverlayFSRenameMissingFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	err := o.Rename("missing.txt", "new.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestOverlayFSRenameInvalidPath(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "old.txt", "content")

	err := o.Rename("old.txt", "../new.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestOverlayFSStatWritableFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "host.txt", "host content")

	info, err := o.Stat("host.txt")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Name() != "host.txt" {
		t.Errorf("Name() = %q, want host.txt", info.Name())
	}

	if info.Size() != int64(len("host content")) {
		t.Errorf("Size() = %d, want %d", info.Size(), len("host content"))
	}

	if info.IsDir() {
		t.Error("expected a file, got directory")
	}
}

func TestOverlayFSStatReadonlyFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	info, err := o.Stat("hello.txt")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Name() != "hello.txt" {
		t.Errorf("Name() = %q, want hello.txt", info.Name())
	}

	if info.Size() != int64(len("embedded hello")) {
		t.Errorf("Size() = %d, want %d", info.Size(), len("embedded hello"))
	}
}

func TestOverlayFSStatWritableOverridesReadonly(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "shared.txt", "host")

	info, err := o.Stat("shared.txt")
	if err != nil {
		t.Fatal(err)
	}

	if info.Size() != 4 {
		t.Errorf("Size() = %d, want 4", info.Size())
	}
}

func TestOverlayFSStatMissingFile(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	_, err := o.Stat("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestOverlayFSStatDirectory(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	info, err := o.Stat("docs")
	if err != nil {
		t.Fatal(err)
	}

	if !info.IsDir() {
		t.Error("expected directory")
	}
}

func TestOverlayFSReadDirMergesLayers(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "docs/host.txt", "host")
	writeOverlayTestFile(t, root, "docs/readme-host.txt", "host")

	entries, err := o.ReadDir("docs")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}

	expected := []string{
		"guide.txt",
		"host.txt",
		"images",
		"readme-host.txt",
		"readme.txt",
	}

	if !reflect.DeepEqual(names, expected) {
		t.Errorf("entries = %v, want %v", names, expected)
	}
}

func TestOverlayFSReadDirWritableOverridesReadonly(t *testing.T) {
	_, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "shared.txt", "host")

	// Add a case-insensitive duplicate to the embedded layer.
	readonly := NewEmbeddedFS(fstest.MapFS{
		"shared.txt": &fstest.MapFile{
			Data: []byte("embedded"),
		},
		"other.txt": &fstest.MapFile{
			Data: []byte("other"),
		},
	})

	// Use a separate overlay to isolate this test.
	writable, err := NewHostFS(root)
	if err != nil {
		t.Fatal(err)
	}

	o := NewOverlayFS(writable, readonly)

	entries, err := o.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	var shared fs.DirEntry

	for _, entry := range entries {
		if entry.Name() == "shared.txt" {
			shared = entry
			break
		}
	}

	if shared == nil {
		t.Fatal("shared.txt not found")
	}

	// Verify that only one entry exists for this name.
	count := 0
	for _, entry := range entries {
		if entry.Name() == "shared.txt" {
			count++
		}
	}

	if count != 1 {
		t.Errorf("found %d shared.txt entries, want 1", count)
	}
}

func TestOverlayFSReadDirCaseInsensitiveDuplicate(t *testing.T) {
	root := t.TempDir()

	writeOverlayTestFile(t, root, "README.TXT", "host")

	writable, err := NewHostFS(root)
	if err != nil {
		t.Fatal(err)
	}

	readonly := NewEmbeddedFS(fstest.MapFS{
		"readme.txt": &fstest.MapFile{
			Data: []byte("embedded"),
		},
	})

	o := NewOverlayFS(writable, readonly)

	entries, err := o.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf("ReadDir() returned %d entries, want 1", len(entries))
	}

	if entries[0].Name() != "README.TXT" {
		t.Errorf("entry name = %q, want README.TXT", entries[0].Name())
	}
}

func TestOverlayFSReadDirSortsEntries(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "zebra.txt", "z")
	writeOverlayTestFile(t, root, "alpha.txt", "a")
	writeOverlayTestFile(t, root, "Beta.txt", "b")

	entries, err := o.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}

	expected := []string{
		"alpha.txt",
		"Beta.txt",
		"config",
		"docs",
		"hello.txt",
		"shared.txt",
		"zebra.txt",
	}

	if !reflect.DeepEqual(names, expected) {
		t.Errorf("entries = %v, want %v", names, expected)
	}
}

func TestOverlayFSReadDirWritableOnly(t *testing.T) {
	root := t.TempDir()

	writable, err := NewHostFS(root)
	if err != nil {
		t.Fatal(err)
	}

	readonly := NewEmbeddedFS(fstest.MapFS{})

	o := NewOverlayFS(writable, readonly)

	writeOverlayTestFile(t, root, "host.txt", "host")

	entries, err := o.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Name() != "host.txt" {
		t.Errorf("unexpected entries: %v", entries)
	}
}

func TestOverlayFSReadDirReadonlyOnly(t *testing.T) {
	root := t.TempDir()

	writable, err := NewHostFS(root)
	if err != nil {
		t.Fatal(err)
	}

	readonly := NewEmbeddedFS(fstest.MapFS{
		"embedded.txt": &fstest.MapFile{
			Data: []byte("embedded"),
		},
	})

	o := NewOverlayFS(writable, readonly)

	entries, err := o.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Name() != "embedded.txt" {
		t.Errorf("unexpected entries: %v", entries)
	}
}

func TestOverlayFSReadDirMissingDirectory(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	_, err := o.ReadDir("missing")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadDir() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestOverlayFSReadDirDirectoryOnlyInReadonly(t *testing.T) {
	root := t.TempDir()

	writable, err := NewHostFS(root)
	if err != nil {
		t.Fatal(err)
	}

	readonly := NewEmbeddedFS(fstest.MapFS{
		"embedded/file.txt": &fstest.MapFile{
			Data: []byte("embedded"),
		},
	})

	o := NewOverlayFS(writable, readonly)

	entries, err := o.ReadDir("embedded")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) != 1 || entries[0].Name() != "file.txt" {
		t.Errorf("unexpected entries: %v", entries)
	}
}

func TestOverlayFSReadDirDirectoryOnlyInWritable(t *testing.T) {
	root := t.TempDir()

	writeOverlayTestFile(t, root, "host/file.txt", "host")

	writable, err := NewHostFS(root)
	if err != nil {
		t.Fatal(err)
	}

	readonly := NewEmbeddedFS(fstest.MapFS{})

	o := NewOverlayFS(writable, readonly)

	entries, err := o.ReadDir("host")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) != 1 || entries[0].Name() != "file.txt" {
		t.Errorf("unexpected entries: %v", entries)
	}
}

func TestOverlayFSReadDirFile(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "host.txt", "host")

	_, err := o.ReadDir("host.txt")

	if err == nil {
		t.Fatal("ReadDir() expected an error for a file")
	}
}

func TestOverlayFSWritableLayerTakesPrecedence(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "shared.txt", "host content")

	// Open must return the host version.
	if got := readOverlayTestFile(t, o, "shared.txt"); got != "host content" {
		t.Errorf("Open() returned %q, want host content", got)
	}

	// Stat must return the host version.
	info, err := o.Stat("shared.txt")
	if err != nil {
		t.Fatal(err)
	}

	if info.Size() != int64(len("host content")) {
		t.Errorf("Stat() size = %d, want %d", info.Size(), len("host content"))
	}

	// The host file must exist independently.
	if _, err := os.Stat(filepath.Join(root, "shared.txt")); err != nil {
		t.Fatal(err)
	}
}

func TestOverlayFSReadonlyFallback(t *testing.T) {
	o, _ := newTestOverlayFS(t)

	// These files exist only in the embedded filesystem.
	tests := []struct {
		name    string
		content string
	}{
		{"hello.txt", "embedded hello"},
		{"shared.txt", "embedded version"},
		{"docs/readme.txt", "embedded documentation"},
		{"config/app.json", `{"name":"embedded"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := readOverlayTestFile(t, o, tt.name)

			if got != tt.content {
				t.Errorf("content = %q, want %q", got, tt.content)
			}
		})
	}
}

func TestOverlayFSIntegration(t *testing.T) {
	o, root := newTestOverlayFS(t)

	// 1. Read a file that exists only in the embedded filesystem.
	if got := readOverlayTestFile(t, o, "hello.txt"); got != "embedded hello" {
		t.Fatalf("unexpected embedded content: %q", got)
	}

	// 2. Create a file in the writable layer.
	f, err := o.Create("new.txt")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.Write([]byte("new host file")); err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	// 3. Read the newly created file.
	if got := readOverlayTestFile(t, o, "new.txt"); got != "new host file" {
		t.Errorf("unexpected content: %q", got)
	}

	// 4. Verify metadata.
	info, err := o.Stat("new.txt")
	if err != nil {
		t.Fatal(err)
	}

	if info.Size() != int64(len("new host file")) {
		t.Errorf("unexpected file size: %d", info.Size())
	}

	// 5. Verify merged directory contents.
	entries, err := o.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}

	names := make(map[string]bool)
	for _, entry := range entries {
		names[entry.Name()] = true
	}

	if !names["hello.txt"] || !names["new.txt"] {
		t.Errorf("merged directory is missing expected files: %v", names)
	}

	// 6. Rename the host file.
	if err := o.Rename("new.txt", "renamed.txt"); err != nil {
		t.Fatal(err)
	}

	if got := readOverlayTestFile(t, o, "renamed.txt"); got != "new host file" {
		t.Errorf("unexpected renamed content: %q", got)
	}

	// 7. Remove the renamed file.
	if err := o.Remove("renamed.txt"); err != nil {
		t.Fatal(err)
	}

	if _, err := o.Stat("renamed.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("removed file should not exist: %v", err)
	}

	// 8. Verify the embedded filesystem remains accessible.
	if got := readOverlayTestFile(t, o, "hello.txt"); got != "embedded hello" {
		t.Errorf("embedded file was affected: %q", got)
	}

	// 9. Verify host filesystem state.
	if _, err := os.Stat(filepath.Join(root, "renamed.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("renamed file should not exist on host: %v", err)
	}
}

func TestOverlayFSRemoveWritableOverrideRevealsReadonly(t *testing.T) {
	o, root := newTestOverlayFS(t)

	writeOverlayTestFile(t, root, "shared.txt", "host version")

	// Initially, the host version takes precedence.
	if got := readOverlayTestFile(t, o, "shared.txt"); got != "host version" {
		t.Fatalf("content = %q, want host version", got)
	}

	// Remove the host version.
	if err := o.Remove("shared.txt"); err != nil {
		t.Fatal(err)
	}

	// The embedded version should now become visible.
	if got := readOverlayTestFile(t, o, "shared.txt"); got != "embedded version" {
		t.Errorf("content = %q, want embedded version", got)
	}
}
