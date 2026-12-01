//go:build js && wasm

package cpm

var (
	// DefaultInputDriver contains the name of the default console input driver.
	DefaultInputDriver string = "browser"

	// DefaultOutputDriver contains the name of the default console output driver.
	DefaultOutputDriver string = "ansi"
)
