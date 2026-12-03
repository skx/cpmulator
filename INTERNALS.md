# Internal Details




# Implemented Syscalls


You can see the list of implemented syscalls, along with a mention of how complete their implementation is, by running:

```
$ cpmulator -list-syscalls
BDOS
    00 P_TERMCPM
    01 C_READ
    02 C_WRITE
    03 A_READ
..snip..
BIOS
    00  BOOT
    01  WBOOT
..snip..
```

Items marked "FAKE" return "appropriate" values, rather than real values.  Or are otherwise incomplete.

> The only functions with significantly different behaviour are those which should send a single character to the printer (BDOS "L_WRITE" / BIOS "LIST"), they actually send their output to the file `print.log` in the current-directory, creating it if necessary.  (The path may be altered via the `-prn-path` command-line argument.)

The implementation of the syscalls is the core of our emulator, and they can be found here:

* [cpm/cpm_bdos.go](cpm/cpm_bdos.go) - BDOS functions.
  * https://www.seasip.info/Cpm/bdos.html
* [cpm/cpm_bios.go](cpm/cpm_bios.go) - BIOS functions.
  * https://www.seasip.info/Cpm/bios.html




# Portability

The CP/M input handlers need to disable echoing when reading (single) characters from STDIN.  There isn't a simple and portable solution for this in golang, although the appropriate primitives exist so building such support isn't impossible, it just relies upon writing per-environment support, using something like the [ReadPassword](https://pkg.go.dev/golang.org/x/term#ReadPassword) function from the standard-library.

I sidestepped this whole problem initially, just invoking the `stty` binary to enable/disable the echoing of characters on-demand, but that only works on Linux, BSD, and Mac hosts.  To be properly portable I had to use the [termbox](https://github.com/nsf/termbox-go) library for all input, but that means we get no scrollback/history so there's a tradeoff to be made.

By default input will be read via `termbox` but you may you specify a different driver via the CLI arguments:

* `cpmulator -input xxx`
  * Use the input-driver named `xxx`.
* `cpmulator -list-input-drivers`
  * List all available input-drivers.

(Remember you can change this at run-time too, by running "`A:!INPUT stty`", for example.)
