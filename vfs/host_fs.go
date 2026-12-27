package vfs

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// HostFS implements the FS interface which delegates operations
// to the host filesystem.
type HostFS struct {
	// root points to the location upon the host upon which
	// all operations are beneath.
	root string

	// logging handle might be null
	log *slog.Logger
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

// SetLog ensures we can log our operations
func (h *HostFS) SetLog(l *slog.Logger) {
	h.log = l.With(slog.Group("vfs",
		slog.String("instance", "hostfs")))
}

// resolve converts a filesystem-relative name into a host path.
//
// It attempts to reject absolute paths and paths that escape
// the configured root.
func (h *HostFS) resolve(name string) (string, error) {

	if filepath.IsAbs(name) {
		if h.log != nil {
			h.log.Info("invalid filesystem",
				slog.String("name", name))
		}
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

	out := filepath.Join(h.root, clean)

	if h.log != nil {
		h.log.Info("resolved path",
			slog.String("in", name),
			slog.String("out", out))
	}

	return out, nil
}

// matchCase tries to match the case of a given file
// with any file on the host.
func (h *HostFS) matchCase(name string) string {

	// Get entries
	entries, err := h.ReadDir(".")
	if err != nil {
		return name
	}

	// upper-case once to save time
	uName := strings.ToUpper(name)

	for _, ent := range entries {
		if strings.ToUpper(ent.Name()) == uName {
			return ent.Name()
		}
	}
	return name
}

// Open opens a file from within the filesystem.
func (h *HostFS) Open(name string) (File, error) {

	name = h.matchCase(name)

	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	if h.log != nil {
		h.log.Info("Open",
			slog.String("name", name),
			slog.String("path", path))
	}

	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}

	return f, nil
}

// Create should create a file.
func (h *HostFS) Create(name string) (File, error) {

	name = h.matchCase(name)

	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	if h.log != nil {
		h.log.Info("Create",
			slog.String("name", name),
			slog.String("path", path))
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

	// Get the path
	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	// Read the entries
	ret, err2 := os.ReadDir(path)

	// Log the result
	if err2 == nil {

		tmpn := []string{}
		for _, e := range ret {
			tmpn = append(tmpn, e.Name())
		}

		if h.log != nil {
			h.log.Info("ReadDir",
				slog.String("name", name),
				slog.String("path", path),
				slog.Any("result", tmpn),
			)
		}
	} else {
		if h.log != nil {
			h.log.Info("ReadDir",
				slog.String("name", name),
				slog.String("path", path),
				slog.String("error", err2.Error()))
		}
	}

	return ret, err2
}

// Rename renames a file.
func (h *HostFS) Rename(oldName, newName string) error {

	oldName = h.matchCase(oldName)

	oldPath, err := h.resolve(oldName)
	if err != nil {
		return err
	}

	newPath, err2 := h.resolve(newName)
	if err2 != nil {
		return err2
	}

	if h.log != nil {
		h.log.Info("Rename",
			slog.String("old", oldPath),
			slog.String("new", newPath))
	}

	return os.Rename(oldPath, newPath)
}

// Stat returns details about the given file.
func (h *HostFS) Stat(name string) (fs.FileInfo, error) {

	name = h.matchCase(name)

	path, err := h.resolve(name)
	if err != nil {
		return nil, err
	}

	if h.log != nil {
		h.log.Info("Stat",
			slog.String("name", name),
			slog.String("path", path))
	}

	return os.Stat(path)
}

// Remove deletes the given file.
func (h *HostFS) Remove(name string) error {

	name = h.matchCase(name)

	path, err := h.resolve(name)
	if err != nil {
		return err
	}

	if h.log != nil {
		h.log.Info("Remove",
			slog.String("name", name),
			slog.String("path", path))
	}

	return os.Remove(path)
}
