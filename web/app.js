// Create a new terminal object.
const terminal = new Terminal({
    cols: 80,
    rows: 25,
    cursorBlink: true,
    convertEol: true,
    scrollback: 0,
});

// Setup focus by defaul.t
terminal.open(document.getElementById("terminal"));
terminal.focus();

// Send output to the javascript terminal.
window.cpmulatorWrite = function(text) {
    terminal.write(text);
};

// Forward input from the javascript terminal to Go.
terminal.onData(function(data) {
    if (window.cpmulatorInput) {
	    window.cpmulatorInput(data);
    }
});

// Start the 1WebAssembly magic
async function start() {
    const go = new Go();

    const response = await fetch("cpmulator.wasm");

    const result = await WebAssembly.instantiateStreaming(
	response,
	go.importObject
    );

    go.run(result.instance);
}

// errors?
start().catch(function(err) {
    terminal.write("\r\nFailed to start cpmulator:\r\n");
    terminal.write(String(err));
});
