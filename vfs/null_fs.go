package vfs

import (
	"errors"
	"io/fs"
	"log/slog"
)

var (
	// ErrNull is the error all operations return on our filesystem.
	ErrNull = errors.New("ERR_NULL_FS")
)

// NullFS is a filesystem implementation which denies all
// operations, and contains no files.
type NullFS struct {
	// log is our log handle
	log *slog.Logger
}

// NewNullFS creates a new instance of this object,
// wrapping the given filesystem.
func NewNullFS() *NullFS {
	return &NullFS{}
}

// SetLog ensures we can log our operations
func (n *NullFS) SetLog(l *slog.Logger) {
	n.log = l.With(slog.Group("vfs",
		slog.String("instance", "nullfs")))
}

// Open should open a file from within the filesystem.
func (n *NullFS) Open(name string) (File, error) {

	if n.log != nil {
		n.log.Info("Open",
			slog.String("name", name))
	}

	return nil, ErrNull
}

// Create should create a file.
func (n *NullFS) Create(name string) (File, error) {

	if n.log != nil {
		n.log.Info("Create",
			slog.String("name", name))
	}

	return nil, ErrNull
}

// ReadDir should returns details of the files within our filesystem.
func (n *NullFS) ReadDir(name string) ([]fs.DirEntry, error) {

	if n.log != nil {
		n.log.Info("ReadDir",
			slog.String("name", name))
	}

	return nil, ErrNull
}

// Rename should rename a file.
func (n *NullFS) Rename(oldName, newName string) error {

	if n.log != nil {
		n.log.Info("Rename",
			slog.String("old", oldName),
			slog.String("new", newName))
	}

	return ErrNull
}

// Stat returns details of the given file.
func (n *NullFS) Stat(name string) (fs.FileInfo, error) {

	if n.log != nil {
		n.log.Info("State",
			slog.String("name", name))
	}

	return nil, ErrNull
}

// Remove should delete the given file.
func (n *NullFS) Remove(name string) error {

	if n.log != nil {
		n.log.Info("Remove",
			slog.String("name", name))
	}

	return ErrNull
}
