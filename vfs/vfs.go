// Package vfs defines an interface for virtual filesystem usage.
//
// Our emulator operates upon a couple of different filesystem types,
// the most obvious are those on "the host", and those which are embedded
// inside our emulator.
//
// However we also implement a couple more to allow filesystem unions
// and an in-RAM filesystem which allows us to pretend our WASM based
// emulator has the ability to modify files.
package vfs

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
)

var (
	// ErrNotExist is returned when no filesystem is found.
	ErrNotExist error = errors.New("FS_NOT_FOUND")
)

// File represents an opened virtual filesystem file.
type File interface {
	// Reader interface allows reading file content.
	io.Reader

	// Writer interface allows writing to the file.
	io.Writer

	// Seeker interface allows seeking within the file.
	io.Seeker

	// Closer allows closing files.
	io.Closer

	// Stat returns file-size information about the file.
	Stat() (fs.FileInfo, error)

	// Truncate allows truncation of the file.
	Truncate(size int64) error
}

// FS represents a filesystem used by the emulator.
//
// The intention is that all CPM BDOS functions will use this interface for making
// file operations, which will allow pluggable interfaces without being coupled to
// a specific thing.
type FS interface {

	// SetLog ensures we have a log of our VFS operations
	SetLog(l *slog.Logger)

	// Open opens an existing file.
	Open(name string) (File, error)

	// Create creates a file.
	Create(name string) (File, error)

	// ReadDir lists the contents of a directory.
	ReadDir(name string) ([]fs.DirEntry, error)

	// Rename should allow renaming a file
	Rename(oldName, newName string) error

	// Stat returns information about a file.
	Stat(name string) (fs.FileInfo, error)

	// Remove deletes a file.
	Remove(name string) error
}

// VFS allows a different filesystem to be mounted for every drive.
//
// This is setup by the main.go driver.
type VFS struct {
	drives map[byte]FS
}

// New creates a new virtual filesystem instance
func New() *VFS {
	return &VFS{
		drives: make(map[byte]FS),
	}
}

// Mount the given FS interface at the given drive letter.
func (v *VFS) Mount(drive byte, fs FS) {
	v.drives[drive] = fs
}

// Drive allows getting the appropriate filesystem for the specified drive.
func (v *VFS) Drive(drive byte) (FS, error) {
	fs, ok := v.drives[drive]
	if !ok {
		return nil, ErrNotExist
	}
	return fs, nil
}

// Ensure our concrete implementations match our interfaces.
var (
	_ FS = (*EmbeddedFS)(nil)
	_ FS = (*HostFS)(nil)
	_ FS = (*NullFS)(nil)
	_ FS = (*OverlayFS)(nil)
	_ FS = (*RAMFS)(nil)

	_ File = (*embeddedFile)(nil)
)
