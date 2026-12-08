# Brief notes on Debugging



## Logging

The emulator can be configured to log all the syscalls it was asked to perform, along with the associated results.

To enable logging specify the path to a file, with the `-log-path` command-line argument:

```sh
cpmulator -log-path debug.log [args] 2>logs.out
```

You can add `-log-all` to also log the console I/O functions, these are excluded by default as they are typically pretty noisy.

The logging is produced via the golang `slog` package, and will be written in JSON format for ease of processing, you may convert the flat file to a JSON array object using `jq` like so:

```sh
jq --slurp '.' debug.log > debug.json
```

Once you have the logs as a JSON array you can use the `jq` tool to count unique syscalls, or perform further processing like so:

```sh
jq --slurp '.' debug.json  | jq '.[].msg' | sort | grep -v null | uniq --count  | sort --numeric-sort
```
This will give output like this:

```
      1 "F_CLOSE"
      2 "C_READ"
      2 "F_SFIRST"
      2 "P_TERMCPM"
      3 "DRV_ALLRESET"
      4 "DUMP"
      4 "F_OPEN"
      4 "LIHOUSE"
      5 "F_SNEXT"
      8 "DRV_SET"
     14 "C_READSTRING"
     14 "DRV_GET"
     60 "F_USERNUM"
    105 "F_READRAND"
    180 "F_READ"
    293 "F_DMAOFF"
  61728 "C_WRITE"
```



## Memory Map

In brief the emulator's memory map looks like this:

* 0x0000-0x0100 - Zero Page
* 0x0100-0xXXXX - "Transient Program Area", where .COM files are loaded.
* 0xEC00-0xF7FF - CCP - Can be overwritten.
* 0xF800-0xFBFF - BDOS - Must persist.
  * Set the environmental variable `BDOS_ADDRESS` to a hex address (e.g. "0xFE00") to move this to another location.
* 0xFC00-0xFFFF - BIOS - Must persist.
  * Set the environmental variable `BIOS_ADDRESS` to a hex address (e.g. "0xFD00") to move this to another location.

The free area for programs is basically 0xEBFF-0x0100 = 0xEAFF, which is 60,159 bytes, or approximately 58k.



## Notes on Syscalls

There will be two kinds of syscalls BIOS calls and BDOS calls.  We deploy a fake BIOS jump-table and a fake BDOS when the emulator launches:

* The BIOS syscalls jump to some code that stores the syscall number in the A-register
  * Then `OUT 0xFF, A` is executed.
  * This allows the emulator to trigger the appropriate action, as it traps `OUT` instructions.
* The BDOS entrypoint has a tiny piece of code that runs `OUT (C),C` for each possible function.
  * Again the `OUT` instruction is trapped by the emulator and the syscall number can be taken from the C-register.



## Register Values

Register values matter for some calls, for example the `C_RAWIO` function is invoked when the `C` register contains `06`, however the behaviour is modified by the value of the `E` register:

* If `E` is `0xFF`
  * Read a character from STDIN, blocking.
* If `E` is `0xFE`
  * Test if pending input is available, without blocking.
* Finally if no special handling is setup then output the character in `E` to STDOUT.

Most of the other BDOS/BIOS syscalls are more static, but there are examples where a call's behaviour requires seeing the input register such as `F_USERNUM`.  Regardless we log the important register contents when system calls are initiated, and their return values.



## BDOS Handling

BDOS returns 16-bit result-codes and this is required, without this for example BBC BASIC will fail to load/save programs.

We see similar things with the HiSoft C compilers too, the "HL" register is directly tested to determine a syscalls' result.

To handle this all the BDOS system calls set their value in the HL register-pair, and after the code is completed we run:

```
SETMEM(BDOS+2, 0x44) // LD B,H
SETMEM(BDOS+3, 0x7D) // LD A,L
SETMEM(BDOS+4, 0xFE) // CP 0
SETMEM(BDOS+5, 0x00) //    ""
SETMEM(BDOS+6, 0xC9) // RET
```

This ensures the return-code is in both "A" and "L", and B/H are (usually) set to Zero.



## Automated Testing

We have the ability to paste controlled (console) input into the emulator, and this facility is used by the test-script beneath `test/`.

Run `./test/run-tests.sh` or `make test` to run the tests.  Individual tests can be launched via `./test/run-test.sh foo` for example.

Note that you will need to have the cpm-dist repository cloned above this directory.
