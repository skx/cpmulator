package vfs

import (
	"io/fs"
	"log/slog"
	"slices"
	"strings"
)

// OverlayFS allows merging two filesystems.
//
// In our case this allows merging the contents of a host filesystem
// (via HostFS) with a static embedded filesystem (via EmbeddedFS).
//
// Because this object implements the FS interface it can be used in
// multiple locations.
//
// The important thing is that we decide that there is a "top" layer
// which is writeable, and a "bottom" layer which is read-only.
type OverlayFS struct {

	// writable holds the writeable layer
	writable FS

	// readonly holds the read only layer
	readonly FS

	// log is our log handle
	log *slog.Logger
}

// NewOverlayFS creates a new union filesystem, using the two
// implementations.
func NewOverlayFS(writable FS, readonly FS) *OverlayFS {
	return &OverlayFS{
		writable: writable,
		readonly: readonly,
	}
}

// SetLog ensures we can log our operations
func (o *OverlayFS) SetLog(l *slog.Logger) {
	o.log = l.With(slog.Group("vfs",
		slog.String("instance", "overlayfs")))
}

// Open allows opening a file.
func (o *OverlayFS) Open(name string) (File, error) {

	if o.log != nil {
		o.log.Info("Open",
			slog.String("name", name))
	}

	file, err := o.writable.Open(name)
	if err == nil {
		return file, nil
	}

	return o.readonly.Open(name)
}

// Create creates on the writable layer.
func (o *OverlayFS) Create(name string) (File, error) {
	if o.log != nil {
		o.log.Info("Create",
			slog.String("name", name))
	}

	return o.writable.Create(name)
}

// Remove removes only on the writable layer.
func (o *OverlayFS) Remove(name string) error {

	if o.log != nil {
		o.log.Info("Remove",
			slog.String("name", name))
	}

	// Try to remove from the writable layer
	err := o.writable.Remove(name)

	// Error?  Try the other layer.
	if err != nil {
		return o.readonly.Remove(name)
	}

	return err
}

// Rename should rename a file.
func (o *OverlayFS) Rename(oldName, newName string) error {
	if o.log != nil {
		o.log.Info("Rename",
			slog.String("old", oldName),
			slog.String("new", newName))
	}
	return o.writable.Rename(oldName, newName)
}

// Stat returns the size of the writeable filesystem first, then falls
// back to the read-only version.
func (o *OverlayFS) Stat(name string) (fs.FileInfo, error) {

	if o.log != nil {
		o.log.Info("Stat",
			slog.String("name", name))
	}

	info, err := o.writable.Stat(name)
	if err == nil {
		return info, nil
	}

	return o.readonly.Stat(name)
}

// ReadDir merges the contents of the two layers.
func (o *OverlayFS) ReadDir(name string) ([]fs.DirEntry, error) {

	if o.log != nil {
		o.log.Info("ReadDir",
			slog.String("name", name))
	}

	host, hostErr := o.writable.ReadDir(name)
	embedded, embeddedErr := o.readonly.ReadDir(name)

	if hostErr != nil && embeddedErr != nil {
		return nil, hostErr
	}

	entries := make(map[string]fs.DirEntry)

	// Embedded first.
	for _, entry := range embedded {
		entries[strings.ToUpper(entry.Name())] = entry
	}

	// Host entries override embedded entries.
	for _, entry := range host {
		entries[strings.ToUpper(entry.Name())] = entry
	}

	names := []string{}
	result := make([]fs.DirEntry, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry)
		names = append(names, entry.Name())
	}

	slices.SortFunc(result, func(a, b fs.DirEntry) int {
		return strings.Compare(
			strings.ToUpper(a.Name()),
			strings.ToUpper(b.Name()),
		)
	})

	if o.log != nil {
		o.log.Info("ReadDir",
			slog.String("name", name),
			slog.Any("result", names),
		)
	}

	return result, nil
}

// Layers returns both parts of the overlay, the first part will
// be writeable, the second the read-only version
func (o *OverlayFS) Layers() (FS, FS) {
	return o.writable, o.readonly
}
