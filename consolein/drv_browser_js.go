//go:build js && wasm

// Use a shared (circular) buffer for reading keyboard input.

package consolein

import (
	"fmt"
	"syscall/js"
)

var (
	// BrowserInputName contains the name of this driver
	BrowserInputName = "browser"
)

// BrowserInput is our input-driver, for use via javascript.
type BrowserInput struct {
	state   js.Value
	data    js.Value
	atomics js.Value
	size    int
}

// NewBrowserInput creates a new instance of this object.
func NewBrowserInput() *BrowserInput {
	return &BrowserInput{}
}

// Setup configures the callback to receive input.
func (b *BrowserInput) Setup() error {

	// Get the shared buffer we read input from.
	buffer := js.Global().Get("cpmulatorInputBuffer")
	if buffer.IsUndefined() || buffer.IsNull() {
		return fmt.Errorf("shared browser input buffer not found")
	}

	// First two Int32 values are the read/write positions.
	b.state = js.Global().Get("Int32Array").New(buffer)

	// Character data starts after the two Int32 values.
	b.size = buffer.Get("byteLength").Int() - 8
	b.data = js.Global().Get("Uint8Array").New(buffer, 8, b.size)

	b.atomics = js.Global().Get("Atomics")

	return nil
}

// TearDown cleans up the driver.
func (b *BrowserInput) TearDown() error {
	return nil
}

// PendingInput returns true if there is pending input from the browser.
func (b *BrowserInput) PendingInput() bool {
	read := b.atomics.Call("load", b.state, 0).Int()
	write := b.atomics.Call("load", b.state, 1).Int()

	return read != write
}

// BlockForCharacterNoEcho returns the next input character available, blocking until
// one is available.
//
// NOTE: This function should not echo keystrokes which are entered.
func (b *BrowserInput) BlockForCharacterNoEcho() (byte, error) {
	for {
		read := b.atomics.Call("load", b.state, 0).Int()
		write := b.atomics.Call("load", b.state, 1).Int()

		if read != write {
			c := byte(b.data.Index(read).Int())

			next := (read + 1) % b.size
			b.atomics.Call("store", b.state, 0, next)

			return c, nil
		}

		// Wait until the browser writes another character.
		// This is running inside a worker, so blocking is allowed.
		b.atomics.Call("wait", b.state, 1, write)
	}
}

// GetName is part of the module API, and returns the name of this driver.
func (b *BrowserInput) GetName() string {
	return BrowserInputName
}

// init registers our driver, by name.
func init() {
	Register(BrowserInputName, func() ConsoleInput {
		return NewBrowserInput()
	})
}

// Ensure the implementation satisfies the interface.
var _ ConsoleInput = (*BrowserInput)(nil)
