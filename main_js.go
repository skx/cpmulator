//go:build js && wasm

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/skx/cpmulator/ccp"
	"github.com/skx/cpmulator/cpm"
	"github.com/skx/cpmulator/static"
	cpmver "github.com/skx/cpmulator/version"
	"github.com/skx/cpmulator/vfs"
)

// Print writes a message through our configured output writer
func Print(obj *cpm.CPM, s string) {
	drv := obj.GetOutputDriver()
	for _, chr := range s {
		drv.PutCharacter(byte(chr))
	}
}

func main() {

	logger := NewBrowserLogger()

	slog.SetDefault(logger)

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

		// Pair that with a modifyable RAM-backed filesystem
		ram := vfs.NewRAMFS()
		ram.SetLog(logger)

		// Now create a union of the two.
		o := vfs.NewOverlayFS(ram, vfs.NewEmbeddedFS(static))
		o.SetLog(logger)

		// Now mount it in the appropriate directory.
		v.Mount(byte(d[0]), o)
	}

	// Create a new emulator object.
	obj, err := cpm.New(
		cpm.WithInputDriver("browser"),
		cpm.WithOutputDriver("browser"),
		cpm.WithCCP("ccpz"),
		cpm.WithVFS(v),
	)
	if err != nil {
		Print(obj, fmt.Sprintf("\r\nError creating emulator: %s\r\n", err))
		return
	}

	if err := obj.IOSetup(); err != nil {
		Print(obj, fmt.Sprintf("\r\nInput initialisation failed: %s\r\n", err))
		return
	}

	// cleanup on termination
	defer obj.IOTearDown()

	// Show the startup banner.
	Print(obj, fmt.Sprintf("\ncpmulator %s\r\nConsole input:%s Console output:%s CCP:0x%04X BDOS:0x%04X BIOS:0x%04X\r\n", cpmver.GetVersionString(), obj.GetInputDriver().GetName(), obj.GetOutputDriver().GetName(), ccp.CCPStart, obj.GetBDOSAddress(), obj.GetBIOSAddress()))
	Print(obj, fmt.Sprintf("\r\nThis interactive console is serving embedded binaries.\r\n\r\nPerhaps you should enter 'G:LIHOUSE'\r\n"))

	// Run the CCP repeatedly.
	for {
		if err := obj.LoadCCP(); err != nil {
			Print(obj, fmt.Sprintf("\r\nError loading CCP: %s\r\n", err))
			return
		}

		err := obj.Execute(nil)

		// These are normal "errors"
		if errors.Is(err, cpm.ErrHalt) || errors.Is(err, cpm.ErrBoot) {
			continue
		}

		// But if we get an unexpected error we'll halt.
		if err != nil {
			Print(obj, fmt.Sprintf("\r\nEmulator error: %s\r\n", err))
			return
		}
	}
}
