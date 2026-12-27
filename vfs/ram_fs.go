package vfs

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"path"
	"sort"
	"sync"
	"time"
)

var (
	// ErrClosed denotes a call to Close on a filehandle
	// which is already closed.
	ErrClosed = errors.New("file already closed")

	// ErrFileNotExist is used to handle an error when
	// a filename doesn't exist.
	ErrFileNotExist = fs.ErrNotExist

	// ErrIsDir is an error returned if something is a
	// directory, which is something we don't support.
	ErrIsDir = fs.ErrInvalid
)

// RAMFS is a filesystem which stores file contents in RAM.
//
// There is no persistance, and also no support for directories.
type RAMFS struct {
	mu    sync.RWMutex
	files map[string]*ramFile

	// log is our log handle
	log *slog.Logger
}

// ramFile stores the state of a single file.
type ramFile struct {
	mu      sync.RWMutex
	name    string
	data    []byte
	modTime time.Time
}

// memHandle saves the state of a file handle to one of our
// fake files.
type memHandle struct {
	file   *ramFile
	pos    int64
	closed bool
	mu     sync.Mutex
}

// NewRAMFS creates a new in-memory filesystem.
func NewRAMFS() *RAMFS {
	return &RAMFS{
		files: make(map[string]*ramFile),
	}
}

// SetLog ensures we can log our operations
func (m *RAMFS) SetLog(l *slog.Logger) {
	m.log = l.With(slog.Group("vfs",
		slog.String("instance", "ramfs")))
}

// cleanName cleans up the name.
func (m *RAMFS) cleanName(name string) string {
	return path.Clean("/" + name)
}

// Open opens an existing file.
func (m *RAMFS) Open(name string) (File, error) {
	name = m.cleanName(name)

	m.mu.RLock()
	f, ok := m.files[name]
	m.mu.RUnlock()

	if !ok {
		return nil, ErrFileNotExist
	}

	return &memHandle{file: f}, nil
}

// Create creates a new file or truncates an existing one.
func (m *RAMFS) Create(name string) (File, error) {
	name = m.cleanName(name)

	m.mu.Lock()
	defer m.mu.Unlock()

	f, ok := m.files[name]
	if !ok {
		f = &ramFile{
			name:    name,
			modTime: time.Now(),
		}
		m.files[name] = f
	} else {
		f.mu.Lock()
		f.data = nil
		f.modTime = time.Now()
		f.mu.Unlock()
	}

	return &memHandle{file: f}, nil
}

// ReadDir lists all files. Directories are not supported so we
// don't have to deal with those.
func (m *RAMFS) ReadDir(name string) ([]fs.DirEntry, error) {
	name = m.cleanName(name)

	m.mu.RLock()
	defer m.mu.RUnlock()

	var names []string
	var entries []fs.DirEntry

	for filename, f := range m.files {
		if path.Dir(filename) == name {
			f.mu.RLock()
			info := ramFileInfo{
				name:    path.Base(filename),
				size:    int64(len(f.data)),
				modTime: f.modTime,
			}
			f.mu.RUnlock()

			entries = append(entries, memDirEntry{info})
			names = append(names, path.Base(filename))
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	if m.log != nil {
		m.log.Info("ReadDir",
			slog.String("name", name),
			slog.Any("result", names),
		)
	}

	return entries, nil
}

// Rename renames a file.
func (m *RAMFS) Rename(oldName, newName string) error {
	oldName = m.cleanName(oldName)
	newName = m.cleanName(newName)

	m.mu.Lock()
	defer m.mu.Unlock()

	f, ok := m.files[oldName]
	if !ok {
		return ErrNotExist
	}

	if oldName == newName {
		return nil
	}

	delete(m.files, oldName)
	f.mu.Lock()
	f.name = newName
	f.modTime = time.Now()
	f.mu.Unlock()

	m.files[newName] = f
	return nil
}

// Stat returns file information.
func (m *RAMFS) Stat(name string) (fs.FileInfo, error) {
	name = m.cleanName(name)

	m.mu.RLock()
	f, ok := m.files[name]
	m.mu.RUnlock()

	if !ok {
		return nil, ErrNotExist
	}

	f.mu.RLock()
	defer f.mu.RUnlock()

	return ramFileInfo{
		name:    path.Base(name),
		size:    int64(len(f.data)),
		modTime: f.modTime,
	}, nil
}

// Remove deletes a file.
func (m *RAMFS) Remove(name string) error {
	name = m.cleanName(name)

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.files[name]; !ok {
		return ErrNotExist
	}

	delete(m.files, name)
	return nil
}

// Read implements io.Reader.
func (h *memHandle) Read(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return 0, ErrClosed
	}

	h.file.mu.RLock()
	defer h.file.mu.RUnlock()

	if h.pos >= int64(len(h.file.data)) {
		return 0, io.EOF
	}

	n := copy(p, h.file.data[h.pos:])
	h.pos += int64(n)

	return n, nil
}

// Write implements io.Writer.
func (h *memHandle) Write(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return 0, ErrClosed
	}

	h.file.mu.Lock()
	defer h.file.mu.Unlock()

	end := h.pos + int64(len(p))

	if end > int64(len(h.file.data)) {
		newData := make([]byte, end)
		copy(newData, h.file.data)
		h.file.data = newData
	}

	n := copy(h.file.data[h.pos:end], p)
	h.pos += int64(n)
	h.file.modTime = time.Now()

	return n, nil
}

// Seek implements io.Seeker.
func (h *memHandle) Seek(offset int64, whence int) (int64, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return 0, ErrClosed
	}

	var base int64

	switch whence {
	case io.SeekStart:
		base = 0
	case io.SeekCurrent:
		base = h.pos
	case io.SeekEnd:
		h.file.mu.RLock()
		base = int64(len(h.file.data))
		h.file.mu.RUnlock()
	default:
		return 0, errors.New("invalid seek whence")
	}

	newPos := base + offset
	if newPos < 0 {
		return 0, errors.New("negative seek position")
	}

	h.pos = newPos
	return newPos, nil
}

// Close implements io.Closer.
func (h *memHandle) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return ErrClosed
	}

	h.closed = true
	return nil
}

// Stat returns information about the opened file.
func (h *memHandle) Stat() (fs.FileInfo, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil, ErrClosed
	}

	h.file.mu.RLock()
	defer h.file.mu.RUnlock()

	return ramFileInfo{
		name:    path.Base(h.file.name),
		size:    int64(len(h.file.data)),
		modTime: h.file.modTime,
	}, nil
}

// Truncate changes the file size.
func (h *memHandle) Truncate(size int64) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return ErrClosed
	}

	if size < 0 {
		return errors.New("negative truncate size")
	}

	h.file.mu.Lock()
	defer h.file.mu.Unlock()

	if size < int64(len(h.file.data)) {
		h.file.data = h.file.data[:size]
	} else if size > int64(len(h.file.data)) {
		newData := make([]byte, size)
		copy(newData, h.file.data)
		h.file.data = newData
	}

	h.file.modTime = time.Now()
	return nil
}

// ramFileInfo implements fs.FileInfo.
type ramFileInfo struct {
	name    string
	size    int64
	modTime time.Time
}

// Name returns the name of this (fake) file.
func (i ramFileInfo) Name() string { return i.name }

// Size returns the size of this (fake) file.
func (i ramFileInfo) Size() int64 { return i.size }

// Mode returns the filesystem-mode of the (fake) file.
func (i ramFileInfo) Mode() fs.FileMode { return 0644 }

// ModTime returns the modification time of the (fake) file.
func (i ramFileInfo) ModTime() time.Time { return i.modTime }

// IsDir returns whether the given (fake) file is a directory,
// it never is.
func (i ramFileInfo) IsDir() bool { return false }

func (i ramFileInfo) Sys() any { return nil }

// memDirEntry implements fs.DirEntry.
type memDirEntry struct {
	info ramFileInfo
}

func (e memDirEntry) Name() string               { return e.info.Name() }
func (e memDirEntry) IsDir() bool                { return false }
func (e memDirEntry) Type() fs.FileMode          { return 0 }
func (e memDirEntry) Info() (fs.FileInfo, error) { return e.info, nil }

// Compile-time interface checks.
var (
	_ FS          = (*RAMFS)(nil)
	_ File        = (*memHandle)(nil)
	_ fs.FileInfo = ramFileInfo{}
	_ fs.DirEntry = memDirEntry{}
)
