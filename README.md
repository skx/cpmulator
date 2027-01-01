# cpmulator

`cpmulator` is a modern and user-friendly emulator for running CP/M binaries, it comes complete with an integrated CCP ("Console Command Processor", i.e. shell) and can be distributed as a single binary.

If you compile from source you can also easily embed an arbitrary number of CP/M binaries within the program, allowing you to ship a portable environment of related binaries.

**This project is largely complete** as we've reached a point where all the binaries I expect to execute work as expected.  If you find a program that _doesn't_ work please [open an issue](https://github.com/skx/cpmulator/issues).



## Purpose

The emulator was designed to allow users to easily run z80 CP/M binaries, for example software such as:

* BASIC
  * BBC BASIC.
  * Microsoft BASIC.
  * etc.
* Borland Turbo Pascal.
* Infocom games:
  * Zork 1, 2, & 3.
  * Planetfall.
  * etc.
* Various C-compilers such as the Aztec C-Compiler and HiSoft C
* Wordstar.



## Modern?

One of the reasons this is a _modern_ emulator is that it eschews the use of disks, instead normal files and directories are used by the emulator.

Early CP/M versions don't have a notion of directories, instead they use "drives" as a means of storing/grouping/filing things.  Traditionally all systems had an `A:` drive, but there might be as many as 16 (`A:`-`P:`).

To make things more ergonomic we try to hide case-distinctions when handling filenames; so for example once you've launched the emulator you can run the binary `example.com` by typing `EXAMPLE` (CP/M traditionally used upper-case for filenames, because the shell converts input into upper-case).

As another ergonomic improvement, within the shell, command-history is available.  You can press `Ctrl-p` to recall the (p)revious entry, or `Ctrl-n` to get the (n)ext.  Finally to allow you to automate initial setup the emulator will execute file `A:AUTOEXEC.SUB` on startup, if both `A:SUBMIT.COM` and `A:AUTOEXEC.SUB` are present.  (Secretly we run "SUBMIT AUTOEXEC\n" on startup; you can perform similar automation via the use of the `-stuff=".."` command-line argument if you wish, which essentially stuffs text into the input-buffer.)



## Software?

A companion repository contains a collection of vintage CP/M software you can use with this, or any other, CP/M emulator:

* https://github.com/skx/cpm-dist

And in a related repository [David Lee](https://github.com/davidly) has put together very complete collection of various vintage CP/M compilers:

* https://github.com/davidly/cpm_compilers



## WASM

As of the most recent release it is also possible to compile the emulator to WASM, which allows you to bundle the emulator, and a set of embedded binaries, and serve them over the internet.  Open the result in your browser and you have a real working system!




# Quick Start



## Installation

This emulator is written using golang, so if you have a working golang toolchain you can download and install in the standard way:

```
go install github.com/skx/cpmulator@latest
```

If you prefer you can clone the repository and build the CLI as well as the WASM version by running `make`.



## Docker-based Quick Start

If you've got docker installed you can run the emulator by executing the following command (note that you **must** run with the `-t` and `-i` flags):

```sh
docker run --pull=always -t -i ghcr.io/skx/cpmulator:master
```

Once launched you can explore, for example to run Zork type:

* `G:`
  * This will change to the G:-drive, which is where I've placed games.
* `ZORK1`
  * This will launch the Zork1 binary.

I don't expect anybody to run from Docker, but as a simple distribution mechanism it is a great way to bundle the emulator as well as a collection of binaries.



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

If you launch `cpmulator` with no arguments then the default CCP will be executed, dropping you into the standard CP/M shell:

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
  * The prompt will show the currently-selected user-number, for example if you run "USER 3".
  * If a command isn't found in the current drive A: will be searched instead, which is handy.
  * Finally any line beginning with the comment-character (`#`) will be ignored, which is useful for commenting purposes inside SUBMIT files.

You can also launch a binary directly by specifying it's path upon the command-line, followed by any optional arguments that the binary accepts or requires:

```
$ cpmulator /path/to/binary [optional-args]
```



## Command Line Flags

There are many available command-line options, which are shown in the output of `cpmulator -help`, but the following summary shows the most important/useful options:

* `-cd /path/to/directory`
  * Change to the given directory before running.
* `-directories`
  * Use directories on the host for drive-contents, rather than the current working directory, discussed later in this document.
* `-embed`
  * Enable/Disable the included binaries which are embedded within the emulator at build-time.
* `-log-path /path/to/file`
  * Output debug-logs to the given file, creating it if necessary.
* `-version`
  * Show the version number of the emulator, and exit.




# Implementation

Internally the emulator consists of several "plugin-based" packages.  Although these plugins are not external we allow a lot of things to be changed:

* We have a notion of input-plugins.
  * [`consolein/`](consolein/)
  * These are used to read keyboard input from the console, or from your web-browser in the case of the WASM version.
* We have a notion of output-plugins.
  * [`consoleout/`](consoleout/)
  * These are used to write output, to emulate different systems.
* We have a notion of filesystem plugins.
  * [`vfs/`](vfs/)
  * These allow all I/O operations to be routed to different handlers.
  * For example we have a filesystem driver that works on our embedded binaries, and another that works on the host filesystem.

The core of our application is of course the implementation of the BIOS and BDOS syscalls, all of which are implemented as accurately as possible (with the exception of those methods which relate to disk-drives).  You can see a complete list of our implemented syscalls by running `cpmulator -list-syscalls`.

One of the reasons for the I/O abstraction is that we need to disable echoing when reading (single) characters from STDIN.  There isn't a simple and portable solution for this in golang, although the appropriate primitives exist so building such support isn't impossible, it just relies upon writing per-environment support, using something like the [ReadPassword](https://pkg.go.dev/golang.org/x/term#ReadPassword) function from the standard-library.

I sidestepped this whole problem initially, just invoking the `stty` binary to enable/disable the echoing of characters on-demand, but that only works on Linux, BSD, and Mac hosts.  To be properly portable I had to use the [termbox](https://github.com/nsf/termbox-go) library for all input, but that means we get no scrollback/history so there's a tradeoff to be made.

By default input will be read via `termbox` but you may you specify a different driver via the CLI arguments:

* `cpmulator -input xxx`
  * Use the input-driver named `xxx`.
* `cpmulator -list-input-drivers`
  * List all available input-drivers.

(Remember you can change this at run-time too, by running "`A:!INPUT stty`", for example.)



## BIOS Extensions

In addition to implementing the standards BDOS and BIOS system-calls I've added a small number of [BIOS extensions](EXTENSIONS.md), these additions allow changing the behaviour of the emulator at runtime.

Of course making system-calls available is pointless unless something exists to call them, so to that end the CLI emulator embeds a bunch of binaries upon the `A:` which will invoke them.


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


### Disabling Extensions

The `A:!DISABLE` binary allows you to disable the contents of the embedded filesystem which is bundled with our compiled binary, or disable the BIOS extensions, or both.  Run it with no arguments to see the options.


### Host Command Setup

You can define a prefix which will send input to the host-system to be executed with the `A:!HOSTCMD` binary, for example here we define the prefix as "`!!`", and that means any input which begins with that prefix will be treated as a command to execute upon the host:

```
A>!hostcmd !!

A>!!id
uid=1000(skx) gid=1000(skx) groups=1000(skx),24(cdrom),25(floppy),27(sudo),..1002(microk8s)

A>!hostcmd /clear
A>!!ls
!!LS?
```


### Printer Path

When CP/M binaries attempt to send output to a printer this output will be written to a file instead, the `-prn-path` command-line flag can change the path, which otherwise defaults to `print.log`.  The `A:!PRNPATH` binary will also allow you to view/change the path.


### Version Reporting

`A:!VERSION.COM` will show you the version of the emulator you're running.




# Drives vs. Directories

By default when you launch `cpmulator` with no arguments you'll be presented with the CCP interface, with `A:` as the current drive.   In this mode `A:`, `B:`, `C:`, and all other drives, will refer to the working directory from which you launched the emulator.  This is perhaps the most practical way to get started, but it means that files are repeated across drives:

* i.e. "`A:FOO`" is the same as "`B:FOO`", is the same as "`D:FOO`", and is the same as "`O:FOO`", etc, etc.

You may point specific drives to particular paths via the `-drive-X` command-line arguments.  For example the following would have A: and B: pointed to custom paths, and `C:`-`P:` using the current working directory:

```
$ cpmulator -drive-a /tmp -drive-b ~/Repos/github.com/skx/cpm-dist/G/
```

To avoid having to specify "-drive-a ... -drive-p" there is command-line flag `-directories` which will bind each drive to the appropriate named sub-directory:

* `A:` is mapped to `A/`
* `B:` is mapped to `B/`
* ..
* `O:` is mapped to `O/`
* `P:` is mapped to `P/`




# WASM

There is now support for running cpmulator in a browser!  But it has to be said that it is not as useful as it might be, as there is no easy way to gain access to your computer's filesystem.  So to ease that we embed a series of binaries beneath the [static/wasm/](static/wasm) directory in our source repository.  This gives you something to play with, and use, without the need for significant effort.

We use our `vfs/` package to handle a filesystem which is a union of an in-RAM filesystem and the contents of the [`static/wasm`](static/wasm) directory tree.  The end result of this is that some binaries are available and files can be created, written, and updated.

To build the WASM version of the emulator just run `make`.  Once compiled you may then serve the contents of `web/` over HTTP/HTTPS and interact with it as you'd expect.  **NOTE**: As we use a SharedArrayBuffer we need to ensure we serve two headers:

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
* Finally I put together some simple CP/M test-cases, to compare various emulators:
    * [https://github.com/skx/cpm-test](https://github.com/skx/cpm-test)



## Bugs?

Let me know by filing an issue.

Steve
