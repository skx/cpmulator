//go:build js && wasm

// A small collection of functions to ensure that slog.Log
// output gets sent to the browser console.

package main

import (
	"log/slog"
	"syscall/js"
)

type ConsoleWriter struct{}

func (w *ConsoleWriter) Write(p []byte) (int, error) {
	console := js.Global().Get("console")

	console.Call("log", string(p))

	return len(p), nil
}

func NewBrowserLogger() *slog.Logger {
	writer := &ConsoleWriter{}

	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	return slog.New(handler)
}
