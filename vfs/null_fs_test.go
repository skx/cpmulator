package vfs

import (
	"testing"
)

func TestNull(t *testing.T) {

	n := NewNullFS()

	_, err := n.Open("s")
	if err != ErrNull {
		t.Fatalf("expected error, got %v", err)
	}

	_, err = n.Create("s")
	if err != ErrNull {
		t.Fatalf("expected error, got %v", err)
	}

	_, err = n.ReadDir("s")
	if err != ErrNull {
		t.Fatalf("expected error, got %v", err)
	}

	err = n.Rename("old", "new")
	if err != ErrNull {
		t.Fatalf("expected error, got %v", err)
	}
	_, err = n.Stat("x")
	if err != ErrNull {
		t.Fatalf("expected error, got %v", err)
	}

	err = n.Remove("x")
	if err != ErrNull {
		t.Fatalf("expected error, got %v", err)
	}

}
