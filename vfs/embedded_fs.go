package vfs

import (
	"bytes"
	"io/fs"
	"log/slog"
)

// EmbeddedFS is a filesystem implementation which wraps around an
// embedded filesystem - i.e. the collection of files which is embedded
// in our compiled binary.
//
// Embedded filesystems are a little special because files can be
// opened and read, but they cannot be written to, renamed,
// or deleted.
type EmbeddedFS struct {

	// deleted tracks files which have been "deleted".
	//
	// As files are static/embedded they cannot actually be removed, but
	// we can hide them, after the fact.
	deleted map[string]bool

	// filesystem is our embedded filesystem.
	filesystem fs.FS

	// log is our log handle
	log *slog.Logger
}

// NewEmbeddedFS creates a new instance of this object,
// wrapping the given filesystem.
func NewEmbeddedFS(filesystem fs.FS) *EmbeddedFS {
	return &EmbeddedFS{
		deleted:    make(map[string]bool),
		filesystem: filesystem,
	}
}

// SetLog ensures we can log our operations
func (e *EmbeddedFS) SetLog(l *slog.Logger) {
	e.log = l.With(slog.Group("vfs",
		slog.String("instance", "embeddedfs")))
}

// Open opens a file from within the filesystem
func (e *EmbeddedFS) Open(name string) (File, error) {

	if e.log != nil {
		e.log.Info("Open",
			slog.String("name", name))
	}

	// Can't open a deleted file.
	deleted := e.deleted[name]
	if deleted {
		return nil, fs.ErrNotExist
	}

	data, err := fs.ReadFile(e.filesystem, name)
	if err != nil {
		return nil, err
	}

	info, err := fs.Stat(e.filesystem, name)
	if err != nil {
		return nil, err
	}

	return &embeddedFile{
		reader: bytes.NewReader(data),
		info:   info,
	}, nil
}

// Create should create a file, but since this filesystem is
// read-only that is not permitted.
func (e *EmbeddedFS) Create(name string) (File, error) {

	if e.log != nil {
		e.log.Info("Create",
			slog.String("name", name))
	}

	return nil, fs.ErrPermission
}

// ReadDir returns details of the files within our filesystem,
// taking care to remove any deleted files.
func (e *EmbeddedFS) ReadDir(name string) ([]fs.DirEntry, error) {

	if e.log != nil {
		e.log.Info("ReadDir",
			slog.String("name", name))
	}

	entries, err := fs.ReadDir(e.filesystem, name)
	if err != nil {
		return nil, err
	}

	filtered := make([]fs.DirEntry, 0, len(entries))
	names := []string{}

	for _, entry := range entries {
		filename := entry.Name()

		fullName := filename
		if name != "." {
			fullName = name + "/" + filename
		}

		// Skip the deleted entry.
		if e.deleted[fullName] {
			continue
		}

		filtered = append(filtered, entry)
		names = append(names, filename)
	}

	if e.log != nil {
		e.log.Info("ReadDir",
			slog.String("name", name),
			slog.Any("result", names),
		)
	}

	return filtered, nil
}

// Rename should rename a file, but since this filesystem is read-only
// that is not permitted.
func (e *EmbeddedFS) Rename(oldName, newName string) error {

	if e.log != nil {
		e.log.Info("Rename",
			slog.String("old", oldName),
			slog.String("new", newName))
	}

	return fs.ErrPermission
}

// Stat returns details of the given file.
func (e *EmbeddedFS) Stat(name string) (fs.FileInfo, error) {

	if e.log != nil {
		e.log.Info("Stat",
			slog.String("name", name))
	}

	// Can't stat a deleted file.
	deleted := e.deleted[name]
	if deleted {
		return nil, fs.ErrNotExist
	}

	return fs.Stat(e.filesystem, name)
}

// Remove should delete the given file.  We host embedded files
// within our binary which are setup at build-time, so we cannot
// actually delete them, but we fake it by tracking files in an
// internal "deleted" map.  These are later filtered out.
func (e *EmbeddedFS) Remove(name string) error {

	// Can't delete something that doesn't exist
	if _, err := fs.Stat(e.filesystem, name); err != nil {
		return fs.ErrNotExist
	}

	// Mark as deleted
	e.deleted[name] = true
	return nil
}

// embeddedFile implements the File interface for a filesystem entry.
type embeddedFile struct {

	// reader is our embedded reader
	reader *bytes.Reader

	// info contains the details of the file
	info fs.FileInfo
}

// Read implements the Reader interface.
func (f *embeddedFile) Read(p []byte) (int, error) {
	return f.reader.Read(p)
}

// Write implemenets the Writer interface.
func (f *embeddedFile) Write(p []byte) (int, error) {
	return 0, fs.ErrPermission
}

// Seek implements the Seeker interface
func (f *embeddedFile) Seek(offset int64, whence int) (int64, error) {
	return f.reader.Seek(offset, whence)
}

// Close implements the Closer interface
func (f *embeddedFile) Close() error {
	return nil
}

// Stat returns details
func (f *embeddedFile) Stat() (fs.FileInfo, error) {
	return f.info, nil
}

// Truncate should remove the given file, but we're read-only
// so that is not permitted.
func (f *embeddedFile) Truncate(size int64) error {
	return fs.ErrPermission
}
