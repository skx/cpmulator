// Create the terminal.
const terminal = new Terminal({
    cols: 80,
    rows: 25,
    cursorBlink: true,
    convertEol: true,
    scrollback: 0,
});

// Make sure it has the focus.
terminal.open(document.getElementById("terminal"));
terminal.focus();

// Start the emulator in a seperate worker.
const worker = new Worker("worker.js");

let inputState = null;
let inputData = null;
let inputSize = 0;

// Receive output from go.
worker.onmessage = function(event) {
    const message = event.data;

    switch (message.type) {
	case "ready":
	    inputState = new Int32Array(message.inputBuffer, 0, 2);
	    inputSize = message.inputBuffer.byteLength - 8;
	    inputData = new Uint8Array(
		message.inputBuffer, 8, inputSize
	    );
	    break;

	case "output":
	    terminal.write(message.text);
	    break;

	case "error":
	    terminal.write(
		"\r\nEmulator error:\r\n" + message.text
	    );
	    break;
    }
};

// send keyboard input to go.
function sendInput(data) {
    if (!inputState) {
	return;
    }

    // Convert terminal input to UTF-8 bytes.
    const bytes = new TextEncoder().encode(data);

    for (const byte of bytes) {
	const read = Atomics.load(inputState, 0);
	const write = Atomics.load(inputState, 1);

	const next = (write + 1) % inputSize;

	// Ring buffer full: discard excess input.
	if (next === read) {
	    break;
	}

	inputData[write] = byte;

	Atomics.store(inputState, 1, next);

	// Wake a worker waiting for input.
	Atomics.notify(inputState, 1, 1);
    }
}

terminal.onData(function(data) {
    sendInput(data);
});

// Purple alert.
worker.onerror = function(err) {
    terminal.write("\r\nWorker error:\r\n");
    terminal.write(String(err.message || err));
};
