// The files contains read/write/delete/create/rename functions.
//
// We've grouped these here as these are the functions that use the
// VFS layer.

package cpm

import (
	"fmt"
	"io"
	"log/slog"
	"sort"
	"strings"

	"github.com/skx/cpmulator/fcb"
)

//
// Constants
//

// blkSize is the size of block-based I/O operations
const blkSize = 128

// maxRC is the maximum read count
const maxRC = 128

// extentSize is the number of bytes covered by a single logical extent
// (Ex/S2 pair) - 128 records of 128 bytes each.
const extentSize = maxRC * blkSize

//
// helpers
//

// data2String is a simple helper that is designed to dump a small
// array of data to a string.
//
// It is used to write FCB values and I/O records to logs.
func data2String(data []uint8) (string, string) {

	// Ensure we're only dumping a single record
	if len(data) > 128 {
		panic("too big")
	}

	// copy into a record just to deal with short reads or writes.
	t := make([]uint8, 128)
	copy(t, data)

	// HEX and ASCII results
	var hex strings.Builder
	var asc strings.Builder

	// Process each one
	for _, e := range t {

		hex.WriteString(fmt.Sprintf("%02X ", e))
		if e > 32 && e < 128 {
			asc.WriteString(string(e))
		} else {
			asc.WriteString(".")
		}
	}

	// Return
	return hex.String(), asc.String()
}

// driveIsReadOnly tests to see if the destination FCB points to a read-only drive.
func driveIsReadOnly(cpm *CPM, fcbPtr fcb.FCB) bool {

	drv := cpm.currentDrive
	if fcbPtr.Drive != 0 {
		drv = fcbPtr.Drive - 1
	}

	// test the read-only bitset
	return cpm.roDrives&(uint16(1)<<drv) != 0
}

// findDrive is a helper to get the crurent drive.
func findDrive(cpm *CPM, fcbDrive byte) byte {

	// A zero drive in the FCB means the currently selected drive.
	if fcbDrive == 0 {
		return cpm.currentDrive + 'A'
	}

	// Explicit FCB drives are numbered 1-16 (A-P).
	return fcbDrive - 1 + 'A'
}

// findMatches finds the matches for a given FCB and drive.
func findMatches(cpm *CPM, fcbPtr fcb.FCB, drive byte) ([]fcb.Find, error) {

	filesystem, err := cpm.vfs.Drive(drive)
	if err != nil {
		return nil, err
	}

	entries, err := filesystem.ReadDir(".")
	if err != nil {
		return nil, err
	}

	var results []fcb.Find

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if !fcbPtr.DoesMatch(name) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return nil, err
		}

		results = append(results, fcb.Find{
			Name: name,
			Size: info.Size(),
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})

	return results, nil
}

// recordCountForExtent returns the value the FCB's RC field should hold
// for the extent identified by ex/s2, given the file's current size on
// the host.
func recordCountForExtent(fileSize int64, ex uint8, s2 uint8) uint8 {

	extentStart := int64(s2)*524288 + int64(ex)*extentSize

	remaining := fileSize - extentStart
	if remaining <= 0 {
		return 0
	}

	recs := remaining / blkSize
	if remaining%blkSize != 0 {
		recs++
	}
	if recs > maxRC {
		recs = maxRC
	}
	return uint8(recs)
}

// returnFindResult handles the (successful) return result
// from our FindFirst and FindNext functions.
func returnFindResult(cpm *CPM, result fcb.Find) {

	x := fcb.FromString(result.Name)

	// Calculate the number of allocation blocks.
	x.RC = uint8(result.Size / blkSize)

	if result.Size > int64(x.RC)*blkSize {
		x.RC++
	}

	cpm.log = cpm.log.With(
		slog.Group("returning",
			slog.String("name", x.GetFileName()),
			slog.String("RecordCount", fmt.Sprintf("%d", x.RC)),
		),
	)

	data := x.AsBytes()
	cpm.Memory.SetRange(cpm.dma, data...)

	setResult(cpm, 0x00)
}

//
// BDOS system Calls
//

// BdosSysCallFileClose closes an open file.
//
// We also delete the filehandle cache object.
func BdosSysCallFileClose(cpm *CPM) error {

	ptr := cpm.CPU.States.DE.U16()
	data := cpm.Memory.GetRange(ptr, fcb.SIZE)
	fcbPtr := fcb.FromBytes(data)

	key := fcbPtr.GetCacheKey()

	// Get the file handle from our cache.
	obj, ok := cpm.fileHandles[key]
	if !ok {
		setResult(cpm, 0xFF)
		return nil
	}

	// Remove it from the cache.
	delete(cpm.fileHandles, key)

	// Handle SUBMIT file truncation.
	if strings.HasSuffix(strings.ToUpper(obj.name), "$$$.SUB") {
		hostSize, err := obj.handle.Seek(0, io.SeekEnd)
		if err == nil {
			hostExtent := int(hostSize / 16384)

			seqEXT := int(fcbPtr.Ex)*32 + int(0x3F&fcbPtr.S2)

			seqCR := func(n int64) int {
				return int((n % 16384) / 128)
			}

			if hostExtent == seqEXT {
				if int(fcbPtr.RC) < seqCR(hostSize) {
					newSize := int64(16384*seqEXT + 128*int(fcbPtr.RC))

					if err := obj.handle.Truncate(newSize); err != nil {
						setResult(cpm, 0xFF)
						return nil
					}
				}
			}
		}
	}

	// Close the file.
	if err := obj.handle.Close(); err != nil {
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallDeleteFile deletes the filename(s) matching the pattern specified by the FCB in DE.
func BdosSysCallDeleteFile(cpm *CPM) error {

	// The pointer to the FCB.
	ptr := cpm.CPU.States.DE.U16()

	// Get the bytes which make up the FCB entry.
	xxx := cpm.Memory.GetRange(ptr, fcb.SIZE)

	// Create a structure with the contents.
	fcbPtr := fcb.FromBytes(xxx)

	// Log the FCB.
	cpm.log = cpm.log.With(
		slog.Group("fcb",
			slog.String("drive", fmt.Sprintf("%02X", fcbPtr.Drive)),
			slog.String("name", fcbPtr.GetName()),
			slog.String("type", fcbPtr.GetType()),
			slog.String("seq", fmt.Sprintf("%d", fcbPtr.GetSequentialOffset())),
			slog.String("rand", fmt.Sprintf("%d", fcbPtr.GetRandomOffset()*128)),
			slog.String("Ex", fmt.Sprintf("%02X", fcbPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", fcbPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", fcbPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", fcbPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", fcbPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	// Deleting a file from a read-only drive is not permitted.
	if driveIsReadOnly(cpm, fcbPtr) {
		setResult(cpm, 0xFF)
		return nil
	}

	// Resolve the drive.
	drive := findDrive(cpm, fcbPtr.Drive)

	// Get the filesystem for this drive.
	filesystem, err := cpm.vfs.Drive(drive)
	if err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// Read the directory entries.
	entries, err := filesystem.ReadDir(".")
	if err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// Find entries matching the FCB pattern.
	var matches []string

	for _, entry := range entries {
		if fcbPtr.DoesMatch(entry.Name()) {
			matches = append(matches, entry.Name())
		}
	}

	// No matches means failure.
	if len(matches) == 0 {
		setResult(cpm, 0xFF)
		return nil
	}

	// Delete each matching file.
	for _, name := range matches {
		// Build an FCB for the matched filename so we can
		// find any cached handle associated with it.
		matchFCB := fcb.FromString(name)
		cacheKey := matchFCB.GetCacheKey()

		// Close and remove any cached handle.
		if obj, ok := cpm.fileHandles[cacheKey]; ok {
			if obj.handle != nil {
				if err := obj.handle.Close(); err != nil {
					cpm.log = cpm.log.With(
						slog.Group("error", slog.String("message", err.Error())),
					)
				}
			}
			delete(cpm.fileHandles, cacheKey)
		}

		// Remove the file through the VFS.
		if err := filesystem.Remove(name); err != nil {
			cpm.log = cpm.log.With(
				slog.Group("error", slog.String("message", err.Error())),
			)
			setResult(cpm, 0xFF)
			return nil
		}
	}

	// Build up the results for logging.
	tmpn := []any{}
	for i, name := range matches {
		tmpn = append(tmpn, slog.String(fmt.Sprintf("match_%d", i), name))
	}

	cpm.log = cpm.log.With(
		slog.Group("deleted", tmpn...),
	)

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallFileOpen opens the file which is pointed to by the
// given FCB entry.
//
// Note that a file that does not exist cannot be opened.
func BdosSysCallFileOpen(cpm *CPM) error {

	ptr := cpm.CPU.States.DE.U16()
	data := cpm.Memory.GetRange(ptr, fcb.SIZE)
	fcbPtr := fcb.FromBytes(data)

	// Reset the offset.
	fcbPtr.Ex = 0
	fcbPtr.S1 = 0
	fcbPtr.S2 = 0
	fcbPtr.RC = 0
	fcbPtr.Cr = 0

	fileName := fcbPtr.GetFileName()
	if fileName == "" {
		setResult(cpm, 0xFF)
		return nil
	}

	// Resolve the drive.
	drive := findDrive(cpm, fcbPtr.Drive)

	// Get the filesystem for this drive.
	filesystem, err := cpm.vfs.Drive(drive)
	if err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// Open the file.
	file, err := filesystem.Open(fileName)
	if err != nil {
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	// Get file information.
	fi, err := file.Stat()
	if err != nil {
		_ = file.Close()
		setResult(cpm, 0xFF)
		return nil
	}

	// Cache the open file.
	key := fcbPtr.GetCacheKey()
	cpm.fileHandles[key] = FileCache{
		name:   fileName,
		handle: file,
	}

	// Set record count for this extent.
	fcbPtr.RC = recordCountForExtent(fi.Size(), fcbPtr.Ex, fcbPtr.S2)

	// Update the FCB in memory.
	cpm.Memory.SetRange(ptr, fcbPtr.AsBytes()...)

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallFileSize finds the size of the file in the given FCB.
func BdosSysCallFileSize(cpm *CPM) error {

	ptr := cpm.CPU.States.DE.U16()
	data := cpm.Memory.GetRange(ptr, fcb.SIZE)
	fcbPtr := fcb.FromBytes(data)

	fileName := fcbPtr.GetFileName()
	if fileName == "" {
		setResult(cpm, 0xFF)
		return nil
	}

	drive := findDrive(cpm, fcbPtr.Drive)

	filesystem, err := cpm.vfs.Drive(drive)
	if err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	fi, err := filesystem.Stat(fileName)
	if err != nil {
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	// Convert the file size into 128-byte records, rounding up.
	fileSize := fi.Size()
	records := (fileSize + 127) / 128

	fcbPtr.SetRandomOffset(records)

	cpm.log = cpm.log.With(
		slog.Group("filesize",
			slog.String("records", fmt.Sprintf("%d", records)),
			slog.String("size", fmt.Sprintf("%d", fileSize)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	cpm.Memory.SetRange(ptr, fcbPtr.AsBytes()...)

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallFindFirst finds the first filename, on disk, that
// matches the glob in the FCB supplied in DE.
func BdosSysCallFindFirst(cpm *CPM) error {

	// The pointer to the FCB.
	ptr := cpm.CPU.States.DE.U16()

	// Get the bytes which make up the FCB entry.
	data := cpm.Memory.GetRange(ptr, fcb.SIZE)

	// Previous results are now invalidated.
	cpm.findFirstResults = []fcb.Find{}

	// Create a structure with the contents.
	fcbPtr := fcb.FromBytes(data)

	// Log the FCB.
	cpm.log = cpm.log.With(
		slog.Group("fcb",
			slog.String("drive", fmt.Sprintf("%02X", fcbPtr.Drive)),
			slog.String("name", fcbPtr.GetName()),
			slog.String("type", fcbPtr.GetType()),
			slog.String("seq", fmt.Sprintf("%d", fcbPtr.GetSequentialOffset())),
			slog.String("rand", fmt.Sprintf("%d", fcbPtr.GetRandomOffset()*128)),
			slog.String("Ex", fmt.Sprintf("%02X", fcbPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", fcbPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", fcbPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", fcbPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", fcbPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	// Resolve the drive.
	drive := findDrive(cpm, fcbPtr.Drive)

	// Find matching files through the VFS.
	res, err := findMatches(cpm, fcbPtr, drive)
	if err != nil {
		cpm.log.Error("FindFirst: unable to read directory",
			slog.String("drive", string(drive)),
			slog.Any("error", err),
		)

		setResult(cpm, 0xFF)
		return nil
	}

	// No matches?
	if len(res) == 0 {
		setResult(cpm, 0xFF)
		return nil
	}

	cpm.log = cpm.log.With(
		slog.Group("glob",
			slog.String("pattern", fcbPtr.GetFileName()),
			slog.Int("matches", len(res)),
		),
	)

	// Build up all the results for logging.
	tmpn := []any{}
	for i, e := range res {
		tmpn = append(tmpn,
			slog.String(fmt.Sprintf("match_%d", i), e.Name),
		)
	}

	cpm.log = cpm.log.With(
		slog.Group("matches", tmpn...),
	)

	// Save the remaining results for FindNext.
	cpm.findFirstResults = res[1:]

	// Return the first result.
	returnFindResult(cpm, res[0])

	return nil
}

// BdosSysCallFindNext finds the next filename that matches the glob set in the FCB in DE.
func BdosSysCallFindNext(cpm *CPM) error {

	// Assume we've been called with FindFirst before.
	if len(cpm.findFirstResults) == 0 {
		setResult(cpm, 0xFF)
		return nil
	}

	// Get the first pending result.
	res := cpm.findFirstResults[0]

	// Remove it from the pending results.
	cpm.findFirstResults = cpm.findFirstResults[1:]

	// Return the result.
	returnFindResult(cpm, res)

	return nil
}

// BdosSysCallMakeFile creates the file named in the FCB given in DE.
func BdosSysCallMakeFile(cpm *CPM) error {

	// The pointer to the FCB.
	ptr := cpm.CPU.States.DE.U16()

	// Get the bytes which make up the FCB entry.
	xxx := cpm.Memory.GetRange(ptr, fcb.SIZE)

	// Create a structure with the contents.
	fcbPtr := fcb.FromBytes(xxx)

	// Log the FCB.
	cpm.log = cpm.log.With(
		slog.Group("fcb_in",
			slog.String("drive", fmt.Sprintf("%02X", fcbPtr.Drive)),
			slog.String("name", fcbPtr.GetName()),
			slog.String("type", fcbPtr.GetType()),
			slog.String("seq", fmt.Sprintf("%d", fcbPtr.GetSequentialOffset())),
			slog.String("rand", fmt.Sprintf("%d", fcbPtr.GetRandomOffset()*128)),
			slog.String("Ex", fmt.Sprintf("%02X", fcbPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", fcbPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", fcbPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", fcbPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", fcbPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	// Get the actual name.
	fileName := fcbPtr.GetFileName()

	// No filename? That's an error.
	if fileName == "" {
		setResult(cpm, 0xFF)
		return nil
	}

	// Creating a file on a read-only drive is not permitted.
	if driveIsReadOnly(cpm, fcbPtr) {
		setResult(cpm, 0xFF)
		return nil
	}

	// Resolve the drive.
	drive := findDrive(cpm, fcbPtr.Drive)

	// Get the filesystem for this drive.
	filesystem, err := cpm.vfs.Drive(drive)
	if err != nil {
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	// Close an existing cached handle, if present.
	cacheKey := fcbPtr.GetCacheKey()
	if obj, ok := cpm.fileHandles[cacheKey]; ok {
		if obj.handle != nil {
			if err = obj.handle.Close(); err != nil {
				cpm.log = cpm.log.With(
					slog.Group("error", slog.String("message", err.Error())),
				)
			}
		}
		delete(cpm.fileHandles, cacheKey)
	}

	// Create the file. The VFS backend is responsible for creating
	// or truncating the file as appropriate.
	file, err := filesystem.Create(fileName)
	if err != nil {
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	// Ensure the file is empty and positioned at the beginning.
	if err := file.Truncate(0); err != nil {
		_ = file.Close()
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		_ = file.Close()
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	// Reset the FCB extent and record fields.
	fcbPtr.RC = 0
	fcbPtr.Cr = 0
	fcbPtr.Ex = 0
	fcbPtr.S2 = 0

	// Save the file handle.
	cpm.fileHandles[cacheKey] = FileCache{
		name:   fileName,
		handle: file,
	}

	// Update the FCB in memory.
	cpm.Memory.SetRange(ptr, fcbPtr.AsBytes()...)

	// Log the updated FCB.
	cpm.log = cpm.log.With(
		slog.Group("fcb_out",
			slog.String("drive", fmt.Sprintf("%02X", fcbPtr.Drive)),
			slog.String("name", fcbPtr.GetName()),
			slog.String("type", fcbPtr.GetType()),
			slog.String("seq", fmt.Sprintf("%d", fcbPtr.GetSequentialOffset())),
			slog.String("rand", fmt.Sprintf("%d", fcbPtr.GetRandomOffset()*128)),
			slog.String("Ex", fmt.Sprintf("%02X", fcbPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", fcbPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", fcbPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", fcbPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", fcbPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallRead reads a record from the file named in the FCB given in DE.
func BdosSysCallRead(cpm *CPM) error {

	// The pointer to the FCB.
	ptr := cpm.CPU.States.DE.U16()

	// Get the bytes which make up the FCB entry.
	xxx := cpm.Memory.GetRange(ptr, fcb.SIZE)

	// Create a structure with the contents.
	fcbPtr := fcb.FromBytes(xxx)

	// Log the FCB.
	cpm.log = cpm.log.With(
		slog.Group("fcb_in",
			slog.String("drive", fmt.Sprintf("%02X", fcbPtr.Drive)),
			slog.String("name", fcbPtr.GetName()),
			slog.String("type", fcbPtr.GetType()),
			slog.String("seq", fmt.Sprintf("%d", fcbPtr.GetSequentialOffset())),
			slog.String("rand", fmt.Sprintf("%d", fcbPtr.GetRandomOffset()*128)),
			slog.String("Ex", fmt.Sprintf("%02X", fcbPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", fcbPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", fcbPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", fcbPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", fcbPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	// Get the file handle in our cache.
	obj, ok := cpm.fileHandles[fcbPtr.GetCacheKey()]
	if !ok {
		setResult(cpm, 0xFF)
		return nil
	}

	// Get the next read position.
	offset := fcbPtr.GetSequentialOffset()

	// Get the file size.
	fi, err := obj.handle.Stat()
	if err != nil {
		setResult(cpm, 0xFF)
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		return nil
	}

	fileSize := fi.Size()

	// If the offset is at or beyond the end of the file, return EOF.
	if int64(offset) >= fileSize {
		setResult(cpm, 0x01)
		return nil
	}

	// Seek to the correct position.
	_, err = obj.handle.Seek(int64(offset), io.SeekStart)
	if err != nil {
		setResult(cpm, 0xFF)
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		return nil
	}

	// Temporary area to read into, padded with CP/M EOF characters.
	data := make([]byte, blkSize)
	for i := range data {
		data[i] = 0x1A
	}

	// Read the record.
	n, readErr := obj.handle.Read(data)

	if readErr != nil && readErr != io.EOF {
		setResult(cpm, 0xFF)
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", readErr.Error())),
		)
		return nil
	}

	// Copy the data to the DMA area.
	cpm.Memory.SetRange(cpm.dma, data...)

	// Log the data we read.
	hex, ascii := data2String(data)
	cpm.log = cpm.log.With(
		slog.Group("record",
			slog.String("offset", fmt.Sprintf("%d", offset)),
			slog.String("size", fmt.Sprintf("%d", fileSize)),
			slog.String("dump_hex", hex),
			slog.String("dump_str", ascii),
		),
	)

	// Update the next read position.
	fcbPtr.SetSequentialOffset(offset + 128)

	// Calculate the correct RC to set.
	fcbPtr.RC = recordCountForExtent(fileSize, fcbPtr.Ex, fcbPtr.S2)

	// Log the updated FCB.
	cpm.log = cpm.log.With(
		slog.Group("fcb_out",
			slog.String("drive", fmt.Sprintf("%02X", fcbPtr.Drive)),
			slog.String("name", fcbPtr.GetName()),
			slog.String("type", fcbPtr.GetType()),
			slog.String("seq", fmt.Sprintf("%d", fcbPtr.GetSequentialOffset())),
			slog.String("rand", fmt.Sprintf("%d", fcbPtr.GetRandomOffset()*128)),
			slog.String("Ex", fmt.Sprintf("%02X", fcbPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", fcbPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", fcbPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", fcbPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", fcbPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	// Update the fields in RAM.
	cpm.Memory.Set(ptr+fcb.OffsetEx, fcbPtr.Ex)
	cpm.Memory.Set(ptr+fcb.OffsetS2, fcbPtr.S2)
	cpm.Memory.Set(ptr+fcb.OffsetRC, fcbPtr.RC)
	cpm.Memory.Set(ptr+fcb.OffsetCr, fcbPtr.Cr)

	// Return the appropriate CP/M result.
	if readErr == io.EOF || n == 0 {
		setResult(cpm, 0x01)
	} else {
		setResult(cpm, 0x00)
	}

	return nil
}

// BdosSysCallReadRand reads a record to the file in the given FCB,
// using the random-record as the location.
func BdosSysCallReadRand(cpm *CPM) error {

	ptr := cpm.CPU.States.DE.U16()
	data := cpm.Memory.GetRange(ptr, fcb.SIZE)
	fcbPtr := fcb.FromBytes(data)

	obj, ok := cpm.fileHandles[fcbPtr.GetCacheKey()]
	if !ok {
		setResult(cpm, 0xFF)
		return nil
	}

	// Convert the random record number to a byte offset.
	offset := fcbPtr.GetRandomOffset() * 128

	// Get file size.
	fi, err := obj.handle.Stat()
	if err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// A record starting at or beyond EOF is an unsuccessful read.
	if offset >= fi.Size() {
		setResult(cpm, 0x01)
		return nil
	}

	// Fill the buffer with CP/M EOF characters.
	record := make([]byte, 128)
	for i := range record {
		record[i] = 0x1A
	}

	// Seek to the requested position.
	if _, err = obj.handle.Seek(offset, io.SeekStart); err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// Read as much as possible.
	_, err = io.ReadFull(obj.handle, record)

	// EOF and unexpected EOF are normal for a partial final record.
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		setResult(cpm, 0xFF)
		return nil
	}

	// Copy the record to DMA.
	cpm.Memory.SetRange(cpm.dma, record...)

	// Update the sequential position to match the random read.
	fcbPtr.SetSequentialOffset(offset)

	// Recompute the extent record count.
	if fi2, err2 := obj.handle.Stat(); err2 == nil {
		fcbPtr.RC = recordCountForExtent(fi2.Size(), fcbPtr.Ex, fcbPtr.S2)
	}

	// Update the FCB fields.
	cpm.Memory.Set(ptr+fcb.OffsetEx, fcbPtr.Ex)
	cpm.Memory.Set(ptr+fcb.OffsetS2, fcbPtr.S2)
	cpm.Memory.Set(ptr+fcb.OffsetCr, fcbPtr.Cr)
	cpm.Memory.Set(ptr+fcb.OffsetRC, fcbPtr.RC)

	// Log the record.
	hex, ascii := data2String(record)
	cpm.log = cpm.log.With(
		slog.Group("record",
			slog.String("offset", fmt.Sprintf("%d", offset)),
			slog.String("size", fmt.Sprintf("%d", fi.Size())),
			slog.String("dump_hex", hex),
			slog.String("dump_str", ascii),
		),
	)

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallRenameFile handles a rename operation.
// Note that this does not handle cross-directory renames (i.e. file moving).
//
// TODO: If the destination exists this should return 0xFF.  Or should it?
func BdosSysCallRenameFile(cpm *CPM) error {

	// 1. SRC

	// The pointer to the FCB.
	ptr := cpm.CPU.States.DE.U16()

	// Get the bytes which make up the source FCB.
	xxx := cpm.Memory.GetRange(ptr, fcb.SIZE)

	// Create a structure with the contents.
	fcbPtr := fcb.FromBytes(xxx)

	// Log the source FCB.
	cpm.log = cpm.log.With(
		slog.Group("src",
			slog.String("drive", fmt.Sprintf("%02X", fcbPtr.Drive)),
			slog.String("name", fcbPtr.GetName()),
			slog.String("type", fcbPtr.GetType()),
			slog.String("Ex", fmt.Sprintf("%02X", fcbPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", fcbPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", fcbPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", fcbPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", fcbPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", fcbPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", fcbPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", fcbPtr.R2)),
		),
	)

	// Renaming a file on a read-only drive is not permitted.
	if driveIsReadOnly(cpm, fcbPtr) {
		setResult(cpm, 0xFF)
		return nil
	}

	// Get the source filename.
	srcName := fcbPtr.GetFileName()
	if srcName == "" {
		setResult(cpm, 0xFF)
		return nil
	}

	// Resolve the source drive.
	drive := findDrive(cpm, fcbPtr.Drive)

	// Get the filesystem for this drive.
	filesystem, err := cpm.vfs.Drive(drive)
	if err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// 2. DEST

	// The destination FCB starts 16 bytes after the source FCB.
	xxx2 := cpm.Memory.GetRange(ptr+16, fcb.SIZE)

	// Create a structure with the contents.
	dstPtr := fcb.FromBytes(xxx2)

	// Log the destination FCB.
	cpm.log = cpm.log.With(
		slog.Group("dst",
			slog.String("drive", fmt.Sprintf("%02X", dstPtr.Drive)),
			slog.String("name", dstPtr.GetName()),
			slog.String("type", dstPtr.GetType()),
			slog.String("Ex", fmt.Sprintf("%02X", dstPtr.Ex)),
			slog.String("S1", fmt.Sprintf("%02X", dstPtr.S1)),
			slog.String("S2", fmt.Sprintf("%02X", dstPtr.S2)),
			slog.String("RC", fmt.Sprintf("%02X", dstPtr.RC)),
			slog.String("CR", fmt.Sprintf("%02X", dstPtr.Cr)),
			slog.String("R0", fmt.Sprintf("%02X", dstPtr.R0)),
			slog.String("R1", fmt.Sprintf("%02X", dstPtr.R1)),
			slog.String("R2", fmt.Sprintf("%02X", dstPtr.R2)),
		),
	)

	// Get the destination filename.
	dstName := dstPtr.GetFileName()
	if dstName == "" {
		setResult(cpm, 0xFF)
		return nil
	}

	// A rename must remain on the same drive.
	if dstPtr.Drive != 0 && findDrive(cpm, dstPtr.Drive) != drive {
		setResult(cpm, 0xFF)
		return nil
	}

	// Rename the file through the VFS.
	err = filesystem.Rename(srcName, dstName)
	if err != nil {
		cpm.log = cpm.log.With(
			slog.Group("error", slog.String("message", err.Error())),
		)
		setResult(cpm, 0xFF)
		return nil
	}

	// Update any cached file handle associated with the source.
	cacheKey := fcbPtr.GetCacheKey()
	if obj, ok := cpm.fileHandles[cacheKey]; ok {
		obj.name = dstName
		cpm.fileHandles[cacheKey] = obj
	}

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallWrite writes a block to the file in the specified FCB.
func BdosSysCallWrite(cpm *CPM) error {

	// The pointer to the FCB
	ptr := cpm.CPU.States.DE.U16()
	data := cpm.Memory.GetRange(ptr, fcb.SIZE)
	fcbPtr := fcb.FromBytes(data)

	if driveIsReadOnly(cpm, fcbPtr) {
		setResult(cpm, 0xFF)
		return nil
	}

	obj, ok := cpm.fileHandles[fcbPtr.GetCacheKey()]
	if !ok {
		setResult(cpm, 0xFF)
		return nil
	}

	// Get the next write position, in bytes.
	offset := fcbPtr.GetSequentialOffset()

	// Get the record from DMA.
	record := cpm.Memory.GetRange(cpm.dma, 128)

	// Seek to the correct position.
	if _, err := obj.handle.Seek(offset, io.SeekStart); err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// Write the record.
	n, err := obj.handle.Write(record)
	if err != nil || n != len(record) {
		setResult(cpm, 0xFF)
		return nil
	}

	// Log the record.
	hex, ascii := data2String(record)
	cpm.log = cpm.log.With(
		slog.Group("record",
			slog.String("offset", fmt.Sprintf("%d", offset)),
			slog.String("dump_hex", hex),
			slog.String("dump_str", ascii),
		),
	)

	// Advance the sequential position.
	fcbPtr.SetSequentialOffset(offset + 128)

	// Recompute the record count for this extent.
	if fi, err := obj.handle.Stat(); err == nil {
		fcbPtr.RC = recordCountForExtent(fi.Size(), fcbPtr.Ex, fcbPtr.S2)
	}

	// Update the FCB fields in RAM.
	cpm.Memory.Set(ptr+fcb.OffsetEx, fcbPtr.Ex)
	cpm.Memory.Set(ptr+fcb.OffsetS2, fcbPtr.S2)
	cpm.Memory.Set(ptr+fcb.OffsetRC, fcbPtr.RC)
	cpm.Memory.Set(ptr+fcb.OffsetCr, fcbPtr.Cr)

	setResult(cpm, 0x00)
	return nil
}

// BdosSysCallWriteRand writes a record to the file in the given FCB,
// using the random-record as the location.
func BdosSysCallWriteRand(cpm *CPM) error {

	ptr := cpm.CPU.States.DE.U16()
	data := cpm.Memory.GetRange(ptr, fcb.SIZE)
	fcbPtr := fcb.FromBytes(data)

	// Writing to a read-only drive is not permitted.
	if driveIsReadOnly(cpm, fcbPtr) {
		setResult(cpm, 0xFF)
		return nil
	}

	obj, ok := cpm.fileHandles[fcbPtr.GetCacheKey()]
	if !ok {
		setResult(cpm, 0xFF)
		return nil
	}

	// Get the record from DMA.
	record := cpm.Memory.GetRange(cpm.dma, 128)

	// Convert the random record number to a byte offset.
	offset := fcbPtr.GetRandomOffset() * 128

	// Get the current file size.
	fi, err := obj.handle.Stat()
	if err != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	fileSize := fi.Size()

	// If there is a gap, zero-fill it.
	padding := offset - fileSize

	if padding > 0 {
		if _, err2 := obj.handle.Seek(fileSize, io.SeekStart); err2 != nil {
			setResult(cpm, 0xFF)
			return nil
		}

		zeros := make([]byte, 4096)

		for padding > 0 {
			n := min(padding, int64(len(zeros)))

			written, err3 := obj.handle.Write(zeros[:n])
			if err3 != nil || written != int(n) {
				setResult(cpm, 0xFF)
				return nil
			}

			padding -= n
		}
	}

	// Seek to the requested record.
	if _, err2 := obj.handle.Seek(offset, io.SeekStart); err2 != nil {
		setResult(cpm, 0xFF)
		return nil
	}

	// Write the record.
	n, err := obj.handle.Write(record)
	if err != nil || n != len(record) {
		setResult(cpm, 0xFF)
		return nil
	}

	// Update the sequential position.
	fcbPtr.SetSequentialOffset(offset)

	// Recompute the record count.
	if fi, err := obj.handle.Stat(); err == nil {
		fcbPtr.RC = recordCountForExtent(fi.Size(), fcbPtr.Ex, fcbPtr.S2)
	}

	// Update the FCB fields.
	cpm.Memory.Set(ptr+fcb.OffsetEx, fcbPtr.Ex)
	cpm.Memory.Set(ptr+fcb.OffsetS2, fcbPtr.S2)
	cpm.Memory.Set(ptr+fcb.OffsetRC, fcbPtr.RC)
	cpm.Memory.Set(ptr+fcb.OffsetCr, fcbPtr.Cr)

	// Log the record.
	hex, ascii := data2String(record)
	cpm.log = cpm.log.With(
		slog.Group("record",
			slog.String("offset", fmt.Sprintf("%d", offset)),
			slog.String("size", fmt.Sprintf("%d", fileSize)),
			slog.String("dump_hex", hex),
			slog.String("dump_str", ascii),
		),
	)

	setResult(cpm, 0x00)
	return nil
}
