package vfs

import (
	"io/fs"
	"os"
	"path/filepath"
)

// HostFS implements the FS interface which delegates operations
// to the host filesystem.
type HostFS struct {
	root string
}

// NewHostFS creates a new instance of this virtual filesystem,
// wrapping the given (host) filesystem path.
func NewHostFS(root string) (*HostFS, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}

	return &HostFS{root: abs}, nil
}

// resolve converts a filesystem-relative name into a host path.
//
// It attempts to reject absolute paths and paths that escape
// the configured root.
func (h *HostFS) resolve(name string) (string, error) {

	if filepath.IsAbs(name) {
		return "", fs.ErrInvalid
	}

	clean := filepath.Clean(name)
	if clean == "." || clean == "" {
		return h.root, nil
	}

	if clean == ".." ||
		len(clean) >= 3 && clean[:3] == ".."+string(filepath.Separator) {
		return "", fs.ErrPermission
	}

	return filepath.Join(h.root, clean), nil
}

// Open opens a file from within the filesystem.
func (h *HostFS) Open(name string) (File, error) {

	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}

	return f, nil
}

// Create should create a file.
func (h *HostFS) Create(name string) (File, error) {

	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	f, err2 := os.OpenFile(
		path,
		os.O_RDWR|os.O_CREATE|os.O_TRUNC,
		0644,
	)
	if err2 != nil {
		return nil, err2
	}

	return f, nil
}

// ReadDir returns details of the files within our filesystem.
func (h *HostFS) ReadDir(name string) ([]fs.DirEntry, error) {

	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	return os.ReadDir(path)
}

// Rename renames a file.
func (h *HostFS) Rename(oldName, newName string) error {

	oldPath, err := h.resolve(oldName)
	if err != nil {
		return err
	}

	newPath, err2 := h.resolve(newName)
	if err2 != nil {
		return err2
	}

	return os.Rename(oldPath, newPath)
}

// Stat returns details
func (h *HostFS) Stat(name string) (fs.FileInfo, error) {

	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	return os.Stat(path)
}

// Remove deletes a file
func (h *HostFS) Remove(name string) error {

	path, err := h.resolve(name)
	if err != nil {
		return err
	}

	return os.Remove(path)
}
