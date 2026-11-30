// worker to avoid hogging the main thread.

// load the magic.
importScripts("wasm_exec.js");

// when we get a message handle it
self.onmessage = function(event) {
    const message = event.data;

    if (message.type === "input") {
	if (self.cpmulatorInput) {
	    self.cpmulatorInput(message.data);
	}
    }
};

// Run this asyncly.
async function start() {
    const go = new Go();

    // Send console output to the main browser thread.
    self.cpmulatorWrite = function(text) {
	self.postMessage({
	    type: "output",
	    data: text
	});
    };

    const response = await fetch("cpmulator.wasm");

    const result = await WebAssembly.instantiateStreaming(
	response,
	go.importObject
    );

    await go.run(result.instance);
}

// I think at this point we're at game-over, but we can show it at least.
start().catch(function(err) {
    self.postMessage({
	type: "error",
	data: String(err)
    });
});
