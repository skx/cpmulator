package static

import (
	"strings"
	"testing"
)

// TestStatic just ensures we have some files.
func TestStatic(t *testing.T) {

	// Read the subdirectory
	files, err := GetContent().ReadDir("cli/A")
	if err != nil {
		t.Fatalf("error reading contents")
	}

	// Ensure that we have _some_ .COM files.
	//
	// We might have .DAT files, or even the .empty
	// markers.
	count := 0

	for _, entry := range files {
		name := entry.Name()
		if strings.HasSuffix(name, ".COM") {
			count++
		}
	}

	if count < 5 {
		t.Fatalf("We only found %d .COM files", count)
	}

}
