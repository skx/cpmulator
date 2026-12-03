# cpmulator

cpmulator is a modern and user-friendly emulator for running CP/M binaries, it comes complete with an integrated CCP ("Console Command Processor", i.e. shell) and can be distributed as a single binary.

If you compile from source you can also easily include an arbitrary number of CP/M binaries within the program, allowing you to ship a portable environment of related binaries.

**This project is largely complete** as we've reached a point where all the binaries I expect to execute work as expected.  If you find a program that _doesn't_ work please [open an issue](https://github.com/skx/cpmulator/issues).



## Purpose

The emulator was designed to run z80 CP/M binaries without a lot of fuss, for example software such as:

* BASIC
  * BBC BASIC
  * Microsoft BASIC
* Borland Turbo Pascal.
* Many Infocom games:
  * Zork 1, 2, & 3.
  * Planetfall.
  * etc.
* Various C-compilers such as the Aztec C-Compiler and HiSoft C
* Wordstar.

A companion repository contains a collection of vintage CP/M software you can use with this, or any other, CP/M emulator:

* https://github.com/skx/cpm-dist

[David Lee](https://github.com/davidly) has also put together a great repository containing various vintage CP/M compilers:

* https://github.com/davidly/cpm_compilers




# Quick Start



## Installation

This emulator is written using golang, so if you have a working golang toolchain you can install in the standard way:

```
go install github.com/skx/cpmulator@latest
```

If you prefer you can clone the repository and build the CLI as well as the WASM version by running `make`.



## Docker-based Quick Start

If you've got docker installed you can run the emulator by executing the following command:

```sh
docker run --pull=always -t -i ghcr.io/skx/cpmulator:master
```

**NOTE** You must run with the `-t` and `-i` flags, otherwise the console will be broken.

Once launched you can explore, for example to run Zork type:

* `G:`
  * This will change to the G:-drive, which is where I've placed games.
* `ZORK1`
  * This will launch the Zork1 binary.



## Local Quick Start

* Build/Install this application.
* Clone the associated repository of binaries:
  * `git clone https://github.com/skx/cpm-dist.git /tmp/cpm-dist`
* Launch the emulator, pointing at the binaries:
  * `cpmulator -cd /tmp/cpm-dist -directories`
* Start something:
  * "B:", then "MBASIC" - to run BASIC.  (Type "SYSTEM" to exit.)
  * "G:", then "ZORK1" - to play zork1.
  * "P:", then "TURBO" - to run turbo pascal.
  * "E:", then "WS" - to run wordstar.




# Usage

If you launch `cpmulator` with no arguments then the default CCP will be launched, dropping you into a shell:

```sh
$ cpmulator
A>dir

A: LICENSE .    | README  .MD  | CPMULATO.    | GO      .MOD
A: GO      .SUM | MAIN    .GO  | RET     .COM

A>TYPE LICENSE
The MIT License (MIT)
..
A>
```

You can terminate the CCP by typing `EXIT`.  The following built-in commands are available:

<details>
<summary>Show the standard built-in commands of the default CCP:</summary>

* `CLS`
  * Clear the screen.
* `DIR`
  * Try "`DIR *.COM`" if you want to see only executables, for example.
* `EXIT` / `HALT` / `QUIT`
  * Terminate the CCP.
* `ERA`
  * Erase the named files, wildcards are permitted.
* `TYPE`
  * View the contents of the named file - wildcards are not permitted.
* `REN`
  * Rename files, so "`REN NEW=OLD`" - again note that wildcards are not permitted, nor is cross-drive renaming.

</details>

There are a pair of CCP implementations included within the emulator, and they can be selected via the `-ccp` command-line flag, or changed at runtime by executing `A:!CCP CCPZ`, or `A:!CCP CCP`:

* "ccp"
  * The original CCP from Digital Research.
  * Launch the emulator via `cpmulator -ccp=ccp ..`, or use `A:!CCP CCP` to change to it at run-time.
* "ccpz"
  * An enhanced CCP, which is the default
  * "`GET 0100 FOO.COM`" will load a binary into RAM, at address 0x100.  Then "`JUMP 0100`" will launch it.
  * There are also built-in `PEEK` and `POKE` commands which can show/set memory contents.
  * `LIST file.ext` will "print" the contents of `file.ext`, but see the note later about printer-output (TLDR; We write it to `print.log`.)
  * The prompt will show the currently-selected user-number, for example if you run "`USER 3`".
  * If a command isn't found in the current drive A: will be searched instead, which is handy.
  * Finally any line beginning with the comment-character (`#`) will be ignored, which is useful for commenting purposes inside SUBMIT files.

You can also launch a binary directly by specifying it's path upon the command-line, followed by any optional arguments that the binary accepts or requires:

```
$ cpmulator /path/to/binary [optional-args]
```



## Configuration

There are many available command-line options, which are shown in the output of `cpmulator -help`, but the following summary shows the most important/useful options:

* `-cd /path/to/directory`
  * Change to the given directory before running.
* `-directories`
  * Use directories on the host for drive-contents, discussed later in this document.
* `-embed`
  * Enable/Disable the embedded binaries we unconditionally add to the A:-drive.  (The utilities to change the output driver, toggle debugging, etc.)
* `-log-path /path/to/file`
  * Output debug-logs to the given file, creating it if necessary.
* `-version`
  * Show the version number of the emulator, and exit.



## Startup Processing

There is support for running commands when the emulator starts, automatically:

* If `SUBMIT.COM` **and** `AUTOEXEC.SUB` exist on A:
* Then the contents of `AUTOEXEC.SUB` will be executed.

We secretly run "`SUBMIT AUTOEXEC`" to achieve this, as you might expect.  This allows you to customize the emulator, or perform other "one-time" setup via the options described in the next section.



## Runtime Behaviour Changes

There are a small number of [extensions](EXTENSIONS.md) added to the BIOS functionality we provide, and these extensions allow changing some aspects of the emulator at runtime.

The behaviour changing is achieved by having a small number of .COM files invoke the extension functions, and these binaries are embedded within our emulator to improve ease of use, via the [static/](static/) directory in our source-tree.  This means no matter what you'll always find some binaries installed on A:, despite not being present in reality - you can disable the appearance of these binaries via the `-embed=false` command-line flag, and of course you can disable this behaviour at runtime using the runtime mechanism!  Run `A:!DISABLE` with no arguments to see usage-information.


> **NOTE** To avoid naming collisions all our embedded binaries are named with a `!` prefix, except for `#.COM` which is designed to be used as a comment-binary.


### CCP Handling

We default to loading the enhanced CCP, but allow the original from Digital Research to be used via the `-ccp` command-line flag.   The binary `A:!CCP.COM` lets you change CCP at runtime.


### Ctrl-C Handling

Traditionally pressing `Ctrl-C` would reload the CCP, via a soft boot.  I think that combination is likely to be entered by accident, so in `cpmulator` we default to requiring you to press Ctrl-C _twice_ in a row to reboot the CCP.

The binary `A:!CTRLC.COM` which lets you change this at runtime.  Run `A:!CTRLC 0` to disable the Ctrl-C behaviour, or `A:!CTRLC N` to require N consecutive Ctrl-C keystrokes to trigger the restart-behaviour (max: 9).


### Console Input

We default to using the portable `termbox-go`-based input-handler, this can be changed via the `-input` command-line flag at startup.  Additionally it can be changed at runtime via `A:!INPUT.COM`.

Run `A:!INPUT stty` to use the non-portable Unix-centric approach which provides a scrollback, and uses the system's `stty` binary to enable/disable character echoing.


### Console Output

We default to pretending our output device is an ADM-3A terminal, this can be changed via the `-output` command-line flag at startup.  Additionally it can be changed at runtime via `A:!OUTPUT.COM`.

Run `A:!OUTPUT ansi` to disable the output emulation, or `A:!OUTPUT adm-3a` to restore it.

You'll see that the [cpm-dist](https://github.com/skx/cpm-dist) repository contains a version of Wordstar, and that behaves differently depending on the selected output handler.  Changing the handler at run-time is a neat bit of behaviour.

There are some options which can change/improve newline handling, I prefer to run `A:!OUTPUT :CR=NONE;LF=BOTH` but you can experiment with "CR" and "LF" separately with the various options (ALL, BOTH, CR, & LF) as you prefer.


### Version Reporting

`A:!VERSION.COM` will show you the version of the emulator you're running.




# Drives vs. Directories

By default when you launch `cpmulator` with no arguments you'll be presented with the CCP interface, with A: as the current drive.   In this mode A:, B:, C:, and all other drives, will refer to the current-working directory.

This means that files are _repeated_ across directories, for example "`A:FOO`" is the same as "`B:FOO`", "`C:FOO`"  .. "`P:FOO`".

If you prefer you may configure drives to be distinct, sourced from a specific sub-directory upon the host system (i.e. the machine you're running on).  You can explicitly configure paths like so:

```
cpmulator -drive-a /tmp/a-drive \
          -drive-b $HOME/B-drive \
          -drive-c $HOME/cpm/common \
          ..
```

Or instead just add `-directories` flag which will look for directories named `A/`, `B/`, ... `O/`, and `P/`.

A companion repository contains a larger collection of vintage CP/M software you can use with this emulator:

* [https://github.com/skx/cpm-dist](https://github.com/skx/cpm-dist)

This is arranged into subdirectories, on the assumption you'll run with the `-directories` flag, and the drives are thus used as a means of organization.  For example you might want to look at games, on the `G:` drive, or the BASIC interpreters on the `B:` drive:

```
frodo ~/Repos/github.com/skx/cpm-dist $ cpmulator  -directories
A>g:
G>dir *.com
G: HITCH   .COM | LEATHER .COM | LIHOUSE .COM | PLANET  .COM
G: ZORK1   .COM | ZORK2   .COM | ZORK3   .COM

G>dir b:*.com
B: MBASIC  .COM | OBASIC  .COM | TBASIC  .COM
```




# WASM Option

There is now support for running cpmulator in a browser, but it has to be said that it is not as  useful as it might be, as there is no real support for a writeable filesystem.

That said our emulator *does* allow binaries to be embedded within it, as our build process will automatically include files located within the [static/](static/) directory in our source tree.  This will allow you to ship an application with embedded commands, etc, although the big caveat is that the WASM version of the emulator cannot delete files, create new files, or edit files.

To build the WASM version of the emulator, and setup the output you can use the included `Makefile`:

```
make wasm
```

Once you've built it then you can serve the contents of `web/` over HTTP/HTTPS and interact with it as you'd expect.  **NOTE**: As we use a SharedArrayBuffer we need to ensure we serve two headers:

* `Cross-Origin-Opener-Policy: same-origin`
* `Cross-Origin-Embedder-Policy: require-corp`

To ease this I've placed a trivial HTTP server alongside the client code:

```
cd web
python3 index.py
```

Run that, then open http://127.0.0.1:8000/ in your browser and you'll be presented with a command-prompt.  As there is a a simple text-based adventure game included beneath `static/G` you'll be able to run that by entering:

```
G:LIHOUSE
```




# Credits and References


* Much of the functionality of this repository comes from the [excellent Z80 emulator library](https://github.com/koron-go/z80) it is using, written by [@koron-go](https://github.com/koron-go).
* The default CCP comes from [my fork](https://github.com/skx/z80-playground-cpm-fat/) of the original [cpm-fat](https://github.com/z80playground/cpm-fat/)
  * However this is largely unchanged from the [original CCP](http://www.cpm.z80.de/source.html) from Digital Research, although I did add the `CLS`, `EXIT`, `HALT` & `QUIT` built-in commands.
* Reference Documentation
  * [CP/M BDOS function reference](https://www.seasip.info/Cpm/bdos.html).
  * [CP/M BIOS function reference](https://www.seasip.info/Cpm/bios.html).
  * [CP/M Operating System Manual](http://www.gaby.de/cpm/manuals/archive/cpm22htm/)
    * Contains an assembler reference, DDT commands, etc, etc.
* Other emulators which were useful resources when some functionality was unclear:
  * [https://github.com/ivanizag/iz-cpm](https://github.com/ivanizag/iz-cpm)
    * Portable CP/M emulation to run CP/M 2.2 binaries for Z80.
    * Has a handy "download" script to fetch some CP/M binaries, including BASIC, Turbo Pascal, and WordStar.
    * Written in Rust.
  * [https://github.com/jhallen/cpm](https://github.com/jhallen/cpm)
    * Run CP/M commands in Linux/Cygwin with this Z80 / BDOS / ADM-3A emulator.
    * Written in C.



## Bugs?

Let me know by filing an issue.

Steve
