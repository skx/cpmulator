# `static/`

This directory contains some binaries which are embedded into the main `cpmulator` binary, the intention is that these binaries will thus always appear to be present upon the local disc(s).

There are two tress of binaries:

* [`cli/`](cli/)
  * Binaries embedded inside the emulator, which allow changing its behaviour at runtime.
* [`wasm/`](wasm/)
  * A more comprehensive collection of binaries, which is used in the WASM version of our emulator.
  * Adding more binaries here makes sense because the browser-based emulator has no access to the local filesystem.



## Alternatives

Other CP/M code within the repository includes:

* The top-level [dist/](../dist) directory contains a complete program used to test the emulator.
* The top-level [samples/](../samples/) directory contains some code which was useful to me to test my understanding, when writing the emulator.

More significant programs are available within the sister-repository:

* https://github.com/skx/cpm-dist

Along with test-programs used to validate CP/M emulators:

* https://github.com/skx/cpm-test
