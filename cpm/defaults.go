//go:build !js && !wasm

package cpm

var (
	// DefaultInputDriver contains the name of the default console input driver.
	DefaultInputDriver string = "term"

	// DefaultOutputDriver contains the name of the default console output driver.
	DefaultOutputDriver string = "adm-3a"
)
