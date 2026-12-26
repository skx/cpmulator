//go:build js && wasm

// Helper to route log.slog messages to the browser console.
//
// Only used by the WASM version of our emulator.

package main

import (
	"log/slog"
	"syscall/js"
)

// ConsoleWriter is the object which is used to route log.slog
// messages to the browser's console.
type ConsoleWriter struct{}

// Write is used to write all output to the browser console, via
// invocations of the `console.log` method.
func (w *ConsoleWriter) Write(p []byte) (int, error) {
	console := js.Global().Get("console")

	console.Call("log", string(p))

	return len(p), nil
}

// NewBrowserLogger creates a new log.slog Logger which routes
// messages to the ConsoleWriter object, and ultimately the
// Write method of that object.
//
// The end result is that this constructed logger will route messages
// to the console of the browser when running the WASM compiled version
// of our emulator.
func NewBrowserLogger() *slog.Logger {
	writer := &ConsoleWriter{}

	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	})

	return slog.New(handler)
}
