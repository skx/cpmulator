//go:build js && wasm

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"syscall/js"

	"github.com/skx/cpmulator/consolein"
	"github.com/skx/cpmulator/cpm"
	"github.com/skx/cpmulator/static"
	cpmver "github.com/skx/cpmulator/version"
	"github.com/skx/cpmulator/vfs"
)

// browserWriter is a structure describing an output write.
//
// It implements the io.Writer method to allow output to be
// sent to the xterm.js instance on the browser.
type browserWriter struct{}

// Write forwards writes to the terminal, via the javascript magic.
func (w browserWriter) Write(p []byte) (int, error) {
	fn := js.Global().Get("cpmulatorWrite")

	if fn.Type() != js.TypeFunction {
		return 0, fmt.Errorf("cpmulatorWrite JavaScript function not found")
	}

	fn.Invoke(string(p))

	return len(p), nil
}

func main() {

	// create a holder for our virtual filesystems
	v := vfs.New()

	// Since we're WASM we have no real access to the host OS.
	//
	// We'll just serve the contents of the static/embedded directories.
	for _, d := range []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P"} {

		// Create a FS with the prefix removed
		static, err := fs.Sub(static.GetContent(), "wasm/"+d)
		if err != nil {
			fmt.Printf("failed to setup static directory %s\n", d)
		}

		// Now mount it in the appropriate directory.
		v.Mount(byte(d[0]), vfs.NewEmbeddedFS(static))
	}

	// create an instance of the output writer which will proxy STDOUT to
	// the javascript "cpmulatorWrite" method.
	output := browserWriter{}

	// Create a new emulator object.
	obj, err := cpm.New(
		cpm.WithInputDriver("browser"),
		cpm.WithCCP("ccpz"),
		cpm.WithVFS(v),
		cpm.WithOutputDriver("ansi"),
	)
	if err != nil {
		fmt.Fprintf(output, "\r\nError creating emulator: %s\r\n", err)
		return
	}

	//
	// So we have two plugins in our system:
	//
	// consoleinput - Which handles reading input from the user.
	//
	// consoleoutput - Which handles the display of text which the
	// system has generated.
	//
	// Confusingly the input driver needs to read from the keyboard
	// or "thing" AND ALSO OUTPUT.  i.e. You need to echo the characters
	// the user types in.
	//
	// So here we're creating an instance of hte fake io.Writer we defined
	// above which will be used for INPUT.  Even though it is a writer, and
	// even though it is ensuring OUTPUT is displayed.
	//
	consolein.SetWriter(output)

	//
	// Redirect the ANSI output driver to our browser writer.
	//
	// Here we're explicitly configuring the OUTPUT plugin to
	// write our output to the javascript-controlled xterm.js
	// thing.
	//
	// This is the other half of the output pair, after the
	// echo()ing of the input read from the console input system.
	//
	obj.SetOutputWriter(output)
	if err := obj.IOSetup(); err != nil {
		fmt.Fprintf(output, "\r\nInput initialisation failed: %s\r\n", err)
		return
	}

	// cleanup on termination
	defer obj.IOTearDown()

	// Show the startup banner.
	fmt.Fprintf(output, "\ncpmulator %s\r\nConsole input:%s Console output:%s BIOS:0x%04X BDOS:0x%04X CCP:%s\r\n", cpmver.GetVersionString(), obj.GetInputDriver().GetName(), obj.GetOutputDriver().GetName(), obj.GetBIOSAddress(), obj.GetBDOSAddress(), obj.GetCCPName())

	fmt.Fprintf(output, "\r\nThis interactive console is serving embedded binaries.\r\n\r\nPerhaps you should enter 'G:LIHOUSE'\r\n")

	// Run the CCP repeatedly.
	for {
		if err := obj.LoadCCP(); err != nil {
			fmt.Fprintf(output, "\r\nError loading CCP: %s\r\n", err)
			return
		}

		err := obj.Execute(nil)

		// These are normal "errors"
		if errors.Is(err, cpm.ErrHalt) || errors.Is(err, cpm.ErrBoot) {
			continue
		}

		// But if we get an unexpected error we'll halt.
		if err != nil {
			fmt.Fprintf(output, "\r\nEmulator error: %s\r\n", err)
			return
		}
	}
}
