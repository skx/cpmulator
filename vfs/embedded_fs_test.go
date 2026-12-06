package vfs

import (
	"errors"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"
	"time"
)

// Test helpers

func newTestEmbeddedFS() *EmbeddedFS {
	filesystem := fstest.MapFS{
		"hello.txt": &fstest.MapFile{
			Data:    []byte("hello world"),
			Mode:    0644,
			ModTime: time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
		},
		"empty.txt": &fstest.MapFile{
			Data: []byte{},
			Mode: 0644,
		},
		"docs/readme.txt": &fstest.MapFile{
			Data: []byte("embedded filesystem documentation"),
			Mode: 0644,
		},
		"docs/guide.txt": &fstest.MapFile{
			Data: []byte("usage guide"),
			Mode: 0644,
		},
		"docs/images/logo.png": &fstest.MapFile{
			Data: []byte{0x89, 0x50, 0x4e, 0x47},
			Mode: 0644,
		},
		"config/app.json": &fstest.MapFile{
			Data: []byte(`{"name":"test"}`),
			Mode: 0644,
		},
	}

	return NewEmbeddedFS(filesystem)
}

func TestNewEmbeddedFS(t *testing.T) {
	filesystem := fstest.MapFS{
		"file.txt": &fstest.MapFile{
			Data: []byte("hello"),
		},
	}

	e := NewEmbeddedFS(filesystem)

	if e == nil {
		t.Fatal("NewEmbeddedFS() returned nil")
	}

	if e.filesystem == nil {
		t.Fatal("NewEmbeddedFS() did not retain the filesystem")
	}
}

func TestNewEmbeddedFSWithEmptyFilesystem(t *testing.T) {
	e := NewEmbeddedFS(fstest.MapFS{})

	if e == nil {
		t.Fatal("NewEmbeddedFS() returned nil")
	}

	if e.filesystem == nil {
		t.Fatal("filesystem should not be nil")
	}

	entries, err := e.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("ReadDir() returned %d entries, want 0", len(entries))
	}
}

func TestEmbeddedFSOpen(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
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

func TestEmbeddedFSOpenNestedFile(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("docs/readme.txt")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	want := "embedded filesystem documentation"

	if string(data) != want {
		t.Errorf("content = %q, want %q", data, want)
	}
}

func TestEmbeddedFSOpenEmptyFile(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("empty.txt")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if len(data) != 0 {
		t.Errorf("content length = %d, want 0", len(data))
	}
}

func TestEmbeddedFSOpenMissingFile(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.Open("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestEmbeddedFSOpenDirectory(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.Open("docs")

	if err == nil {
		t.Fatal("Open() expected an error when opening a directory")
	}

	if !errors.Is(err, fs.ErrInvalid) {
		t.Errorf("Open() error = %v, want %v", err, fs.ErrInvalid)
	}
}

func TestEmbeddedFSOpenInvalidPath(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.Open("../outside.txt")

	if err == nil {
		t.Errorf("expected error, got none")
	}
}

func TestEmbeddedFSOpenAbsolutePath(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.Open("/etc/passwd")

	if err == nil {
		t.Errorf("expected error, got none")
	}
}

func TestEmbeddedFSOpenReturnsIndependentReaders(t *testing.T) {
	e := newTestEmbeddedFS()

	first, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()

	second, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()

	buf := make([]byte, 5)

	if _, err := first.Read(buf); err != nil {
		t.Fatal(err)
	}

	if string(buf) != "hello" {
		t.Errorf("first reader returned %q, want hello", buf)
	}

	data, err := io.ReadAll(second)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "hello world" {
		t.Errorf("second reader returned %q, want hello world", data)
	}
}

func TestEmbeddedFSCreate(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Create("new.txt")

	if f != nil {
		t.Error("Create() returned a file, want nil")
	}

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Create() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSCreateNestedFile(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Create("docs/new.txt")

	if f != nil {
		t.Error("Create() returned a file, want nil")
	}

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Create() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSCreateExistingFile(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Create("hello.txt")

	if f != nil {
		t.Error("Create() returned a file, want nil")
	}

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Create() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSReadDir(t *testing.T) {
	e := newTestEmbeddedFS()

	entries, err := e.ReadDir("docs")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) != 3 {
		t.Fatalf("ReadDir() returned %d entries, want 3", len(entries))
	}

	// fs.ReadDir returns entries sorted by filename.
	expected := []string{
		"guide.txt",
		"images",
		"readme.txt",
	}

	for i, entry := range entries {
		if entry.Name() != expected[i] {
			t.Errorf("entry[%d] = %q, want %q", i, entry.Name(), expected[i])
		}
	}

	if !entries[1].IsDir() {
		t.Error("expected images entry to be a directory")
	}
}

func TestEmbeddedFSReadDirRoot(t *testing.T) {
	e := newTestEmbeddedFS()

	entries, err := e.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	expected := []string{
		"config",
		"docs",
		"empty.txt",
		"hello.txt",
	}

	if len(entries) != len(expected) {
		t.Fatalf("ReadDir() returned %d entries, want %d", len(entries), len(expected))
	}

	for i, entry := range entries {
		if entry.Name() != expected[i] {
			t.Errorf("entry[%d] = %q, want %q", i, entry.Name(), expected[i])
		}
	}
}

func TestEmbeddedFSReadDirNestedDirectory(t *testing.T) {
	e := newTestEmbeddedFS()

	entries, err := e.ReadDir("docs/images")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("ReadDir() returned %d entries, want 1", len(entries))
	}

	if entries[0].Name() != "logo.png" {
		t.Errorf("entry name = %q, want logo.png", entries[0].Name())
	}
}

func TestEmbeddedFSReadDirMissingDirectory(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.ReadDir("missing")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadDir() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestEmbeddedFSReadDirFile(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.ReadDir("hello.txt")

	if err == nil {
		t.Fatal("ReadDir() expected an error when reading a file")
	}
}

func TestEmbeddedFSReadDirInvalidPath(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.ReadDir("../outside")

	if err == nil {
		t.Errorf("expected error, got none")
	}
}

func TestEmbeddedFSRename(t *testing.T) {
	e := newTestEmbeddedFS()

	err := e.Rename("hello.txt", "renamed.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSRenameMissingFile(t *testing.T) {
	e := newTestEmbeddedFS()

	err := e.Rename("missing.txt", "new.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSRenameSameName(t *testing.T) {
	e := newTestEmbeddedFS()

	err := e.Rename("hello.txt", "hello.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSRenameInvalidPaths(t *testing.T) {
	e := newTestEmbeddedFS()

	tests := []struct {
		name    string
		oldName string
		newName string
	}{
		{
			name:    "invalid old path",
			oldName: "../outside.txt",
			newName: "new.txt",
		},
		{
			name:    "invalid new path",
			oldName: "hello.txt",
			newName: "../outside.txt",
		},
		{
			name:    "absolute old path",
			oldName: "/etc/passwd",
			newName: "new.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := e.Rename(tt.oldName, tt.newName)

			if !errors.Is(err, fs.ErrPermission) {
				t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
			}
		})
	}
}

func TestEmbeddedFSStatFile(t *testing.T) {
	e := newTestEmbeddedFS()

	info, err := e.Stat("hello.txt")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Name() != "hello.txt" {
		t.Errorf("Name() = %q, want hello.txt", info.Name())
	}

	if info.Size() != 11 {
		t.Errorf("Size() = %d, want 11", info.Size())
	}

	if info.IsDir() {
		t.Error("expected a file, got directory")
	}

	if !info.Mode().IsRegular() {
		t.Error("expected regular file")
	}

	if info.Mode().Perm() != 0644 {
		t.Errorf("Mode() = %v, want 0644", info.Mode().Perm())
	}
}

func TestEmbeddedFSStatDirectory(t *testing.T) {
	e := newTestEmbeddedFS()

	info, err := e.Stat("docs")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if !info.IsDir() {
		t.Error("expected directory")
	}

	if info.Name() != "docs" {
		t.Errorf("Name() = %q, want docs", info.Name())
	}
}

func TestEmbeddedFSStatRoot(t *testing.T) {
	e := newTestEmbeddedFS()

	info, err := e.Stat(".")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if !info.IsDir() {
		t.Error("root should be a directory")
	}
}

func TestEmbeddedFSStatMissingFile(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.Stat("missing.txt")

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Stat() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestEmbeddedFSStatInvalidPath(t *testing.T) {
	e := newTestEmbeddedFS()

	_, err := e.Stat("../outside.txt")

	if err == nil {
		t.Errorf("expected error, got none")
	}
}

func TestEmbeddedFSRemove(t *testing.T) {
	e := newTestEmbeddedFS()

	err := e.Remove("hello.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSRemoveMissingFile(t *testing.T) {
	e := newTestEmbeddedFS()

	err := e.Remove("missing.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSRemoveDirectory(t *testing.T) {
	e := newTestEmbeddedFS()

	err := e.Remove("docs")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFSRemoveInvalidPath(t *testing.T) {
	e := newTestEmbeddedFS()

	err := e.Remove("../outside.txt")

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFileRead(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	buf := make([]byte, 5)

	n, err := f.Read(buf)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}

	if n != 5 {
		t.Errorf("Read() returned %d bytes, want 5", n)
	}

	if string(buf) != "hello" {
		t.Errorf("Read() returned %q, want hello", buf)
	}
}

func TestEmbeddedFileReadMultipleTimes(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	buf := make([]byte, 5)

	n, err := f.Read(buf)
	if err != nil {
		t.Fatal(err)
	}

	if n != 5 || string(buf) != "hello" {
		t.Fatalf("first read = %q (%d bytes)", buf, n)
	}

	n, err = f.Read(buf)
	if err != nil {
		t.Fatal(err)
	}

	if n != 5 || string(buf) != " worl" {
		t.Errorf("second read = %q (%d bytes)", buf, n)
	}
}

func TestEmbeddedFileReadEOF(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "hello world" {
		t.Errorf("content = %q, want hello world", data)
	}

	buf := make([]byte, 10)

	n, err := f.Read(buf)

	if n != 0 {
		t.Errorf("Read() returned %d bytes at EOF, want 0", n)
	}

	if !errors.Is(err, io.EOF) {
		t.Errorf("Read() error = %v, want EOF", err)
	}
}

func TestEmbeddedFileReadEmptyFile(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("empty.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	buf := make([]byte, 10)

	n, err := f.Read(buf)

	if n != 0 {
		t.Errorf("Read() returned %d bytes, want 0", n)
	}

	if !errors.Is(err, io.EOF) {
		t.Errorf("Read() error = %v, want EOF", err)
	}
}

func TestEmbeddedFileReadZeroLengthBuffer(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	n, err := f.Read([]byte{})

	if n != 0 {
		t.Errorf("Read() returned %d bytes, want 0", n)
	}

	if err != nil {
		t.Errorf("Read() error = %v, want nil", err)
	}
}

func TestEmbeddedFileWrite(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	n, err := f.Write([]byte("new content"))

	if n != 0 {
		t.Errorf("Write() returned %d bytes, want 0", n)
	}

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Write() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFileWriteEmptyBuffer(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	n, err := f.Write([]byte{})

	if n != 0 {
		t.Errorf("Write() returned %d bytes, want 0", n)
	}

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Write() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFileSeekStart(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	pos, err := f.Seek(6, io.SeekStart)
	if err != nil {
		t.Fatalf("Seek() error = %v", err)
	}

	if pos != 6 {
		t.Errorf("Seek() position = %d, want 6", pos)
	}

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "world" {
		t.Errorf("content after seek = %q, want world", data)
	}
}

func TestEmbeddedFileSeekCurrent(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	buf := make([]byte, 5)

	if _, err := f.Read(buf); err != nil {
		t.Fatal(err)
	}

	pos, err := f.Seek(1, io.SeekCurrent)
	if err != nil {
		t.Fatal(err)
	}

	if pos != 6 {
		t.Errorf("Seek() position = %d, want 6", pos)
	}

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "world" {
		t.Errorf("content after seek = %q, want world", data)
	}
}

func TestEmbeddedFileSeekEnd(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	pos, err := f.Seek(-5, io.SeekEnd)
	if err != nil {
		t.Fatal(err)
	}

	if pos != 6 {
		t.Errorf("Seek() position = %d, want 6", pos)
	}

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "world" {
		t.Errorf("content after seek = %q, want world", data)
	}
}

func TestEmbeddedFileSeekInvalidWhence(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	_, err = f.Seek(0, 123)

	if err == nil {
		t.Errorf("expected error, got none")
	}
}

func TestEmbeddedFileSeekNegativePosition(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	_, err = f.Seek(-1, io.SeekStart)

	if err == nil {
		t.Errorf("expected error, got none")
	}
}

func TestEmbeddedFileSeekBeyondEnd(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	pos, err := f.Seek(100, io.SeekStart)
	if err != nil {
		t.Fatalf("Seek() error = %v", err)
	}

	if pos != 100 {
		t.Errorf("Seek() position = %d, want 100", pos)
	}

	buf := make([]byte, 10)

	n, err := f.Read(buf)

	if n != 0 {
		t.Errorf("Read() returned %d bytes, want 0", n)
	}

	if !errors.Is(err, io.EOF) {
		t.Errorf("Read() error = %v, want EOF", err)
	}
}

func TestEmbeddedFileClose(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Errorf("Close() error = %v, want nil", err)
	}
}

func TestEmbeddedFileCloseMultipleTimes(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 3; i++ {
		if err := f.Close(); err != nil {
			t.Errorf("Close() iteration %d error = %v", i, err)
		}
	}
}

func TestEmbeddedFileReadAfterClose(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	// Close is intentionally a no-op for this implementation.
	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("Read() after Close() error = %v", err)
	}

	if string(data) != "hello world" {
		t.Errorf("content = %q, want hello world", data)
	}
}

func TestEmbeddedFileStat(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}

	if info.Name() != "hello.txt" {
		t.Errorf("Name() = %q, want hello.txt", info.Name())
	}

	if info.Size() != 11 {
		t.Errorf("Size() = %d, want 11", info.Size())
	}

	if info.IsDir() {
		t.Error("expected regular file")
	}

	if info.Mode().Perm() != 0644 {
		t.Errorf("Mode() = %v, want 0644", info.Mode().Perm())
	}
}

func TestEmbeddedFileStatMatchesFilesystem(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("docs/readme.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}

	fsInfo, err := e.Stat("docs/readme.txt")
	if err != nil {
		t.Fatal(err)
	}

	if fileInfo.Name() != fsInfo.Name() {
		t.Errorf("names differ: %q != %q", fileInfo.Name(), fsInfo.Name())
	}

	if fileInfo.Size() != fsInfo.Size() {
		t.Errorf("sizes differ: %d != %d", fileInfo.Size(), fsInfo.Size())
	}

	if !fileInfo.ModTime().Equal(fsInfo.ModTime()) {
		t.Errorf("modification times differ: %v != %v", fileInfo.ModTime(), fsInfo.ModTime())
	}

	if fileInfo.Mode() != fsInfo.Mode() {
		t.Errorf("modes differ: %v != %v", fileInfo.Mode(), fsInfo.Mode())
	}
}

func TestEmbeddedFileTruncate(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	err = f.Truncate(0)

	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Truncate() error = %v, want %v", err, fs.ErrPermission)
	}
}

func TestEmbeddedFileTruncateDifferentSizes(t *testing.T) {
	e := newTestEmbeddedFS()

	f, err := e.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sizes := []int64{-1, 0, 1, 5, 100}

	for _, size := range sizes {
		t.Run(string(rune('0'+len(sizes))), func(t *testing.T) {
			err := f.Truncate(size)

			if !errors.Is(err, fs.ErrPermission) {
				t.Errorf("Truncate(%d) error = %v, want %v", size, err, fs.ErrPermission)
			}
		})
	}
}

func TestEmbeddedFSIntegration(t *testing.T) {
	e := newTestEmbeddedFS()

	// Open and read a file.
	f, err := e.Open("docs/readme.txt")
	if err != nil {
		t.Fatal(err)
	}

	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	if string(data) != "embedded filesystem documentation" {
		t.Errorf("unexpected content: %q", data)
	}

	// Inspect file metadata.
	info, err := e.Stat("docs/readme.txt")
	if err != nil {
		t.Fatal(err)
	}

	if info.Size() != int64(len(data)) {
		t.Errorf("unexpected size: %d", info.Size())
	}

	// List directory contents.
	entries, err := e.ReadDir("docs")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 3 {
		t.Errorf("ReadDir() returned %d entries, want 3", len(entries))
	}

	// Verify writes are forbidden.
	f, err = e.Open("docs/readme.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if _, err := f.Write([]byte("modified")); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Write() error = %v, want %v", err, fs.ErrPermission)
	}

	if err := f.Truncate(0); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Truncate() error = %v, want %v", err, fs.ErrPermission)
	}

	// Verify filesystem-level modifications are forbidden.
	if _, err := e.Create("new.txt"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Create() error = %v, want %v", err, fs.ErrPermission)
	}

	if err := e.Rename("docs/readme.txt", "new.txt"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename() error = %v, want %v", err, fs.ErrPermission)
	}

	if err := e.Remove("docs/readme.txt"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove() error = %v, want %v", err, fs.ErrPermission)
	}

	// Verify original contents remain unchanged.
	f, err = e.Open("docs/readme.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	data, err = io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "embedded filesystem documentation" {
		t.Errorf("original file was modified: %q", data)
	}
}
