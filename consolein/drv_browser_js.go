//go:build js && wasm

package consolein

import (
	"syscall/js"
)

var (
	// BrowserInputName contains the name of this driver
	BrowserInputName = "browser"
)

// BrowserInput is our input-driver, for use via javascript.
type BrowserInput struct {

	// input is the channel for receiving input
	input chan byte

	// callback is the function we expose to receive input
	callback js.Func
}

// NewBrowserInput creates a new instance of this object.
func NewBrowserInput() *BrowserInput {
	return &BrowserInput{
		input: make(chan byte, 4096),
	}
}

// Setup configures the callback to receive input.
func (b *BrowserInput) Setup() error {
	// Expose a function to JavaScript which accepts keyboard input.
	b.callback = js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}

		data := args[0].String()

		for i := 0; i < len(data); i++ {
			select {
			case b.input <- data[i]:
			default:
				// Don't block the JavaScript event handler.
			}
		}

		return nil
	})

	js.Global().Set("cpmulatorInput", b.callback)

	return nil
}

// TearDown cleans up the calllback we've added.
func (b *BrowserInput) TearDown() error {
	js.Global().Set("cpmulatorInput", js.Undefined())
	b.callback.Release()
	return nil
}

// PendingInput returns true if there is pending input from the browser.
func (b *BrowserInput) PendingInput() bool {
	return len(b.input) > 0
}

// BlockForCharacterNoEcho returns the next input character available, blocking until
// one is available.
//
// NOTE: This function should not echo keystrokes which are entered.
func (b *BrowserInput) BlockForCharacterNoEcho() (byte, error) {
	c := <-b.input
	return c, nil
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
