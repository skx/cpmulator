// worker to avoid hogging the main thread.

// load the magic.
importScripts("wasm_exec.js");

const INPUT_SIZE = 4096;

// Shared buffer: two 32-bit indexes plus character storage.
const inputBuffer = new SharedArrayBuffer(8 + INPUT_SIZE);

const inputState = new Int32Array(inputBuffer, 0, 2);
const inputData = new Uint8Array(inputBuffer, 8, INPUT_SIZE);

// Make it available to Go through syscall/js.
self.cpmulatorInputBuffer = inputBuffer;

// Forward emulator output to the main thread.
self.cpmulatorWrite = function(text) {
    self.postMessage({
	type: "output",
	text: text
    });
};

// Tell the main thread that the input buffer is ready.
self.postMessage({
    type: "ready",
    inputBuffer: inputBuffer
});

async function start() {
    const go = new Go();

    const response = await fetch("cpmulator.wasm");

    if (!response.ok) {
	throw new Error("Unable to load cpmulator.wasm");
    }

    const result = await WebAssembly.instantiateStreaming(
	response,
	go.importObject
    );

    await go.run(result.instance);
}

start().catch(function(err) {
    self.postMessage({
	type: "error",
	text: String(err)
    });
});
