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

// Start the emulator in a separate worker.
const emulator = new Worker("worker.js");

// Receive output from Go.
emulator.onmessage = function(event) {
    const message = event.data;

    switch (message.type) {
    case "output":
	terminal.write(message.data);
	break;

    case "error":
	terminal.write("\r\nEmulator error:\r\n");
	terminal.write(message.data);
	break;
    }
};

// Forward keyboard input to the worker.
terminal.onData(function(data) {
    emulator.postMessage({
	type: "input",
	data: data
    });
});

// Handle worker errors.
emulator.onerror = function(err) {
    terminal.write("\r\nWorker error:\r\n");
    terminal.write(err.message);
};
