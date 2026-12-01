package vfs

import (
	"testing"
)

func TestVFS(t *testing.T) {

	x := New()

	_, err := x.Drive(byte('X'))
	if err == nil {
		t.Fatalf("expected error, got none")
	}

	// set a value
	fs, err2 := NewHostFS(".")
	if err2 != nil {
		t.Fatalf("failed to create HostFS")
	}
	x.Mount(byte('X'), fs)

	// get
	_, err = x.Drive(byte('X'))
	if err != nil {
		t.Fatalf("unexpected error %s", err)
	}
}
