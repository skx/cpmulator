//go:build js && wasm

package consoleout

import (
	"io"
	"syscall/js"
)

type BrowserOutput struct {
	callback js.Value
}

// PutCharacter writes a character to the browser.
func (b *BrowserOutput) PutCharacter(c byte) {
	b.callback.Invoke(string([]byte{c}))
}

// GetName returns the driver name.
func (b *BrowserOutput) GetName() string {
	return "browser"
}

// SetWriter will update the writer.
//
// This is used for testing.
func (b *BrowserOutput) SetWriter(w io.Writer) {
}

func init() {
	Register("browser", func() ConsoleOutput {
		return &BrowserOutput{
			callback: js.Global().Get("cpmulatorWrite"),
		}
	})
}

// Ensure our concrete implementations match our interfaces.
var (
	_ ConsoleOutput = (*BrowserOutput)(nil)
)
