###
##  Hacky makefile which does too much recompilation.
##
##  "go build" / "go install" will do the right thing, unless
## you're changing the CCP or modifying the static binaries we
## added.
##
###


ALL: ccp static cpmulator wasm


#
# CCP is fast to build.
#
.PHONY: ccp
ccp: $(wildcard ccp/*.ASM)
	cd ccp && make

#
# Cleanup
#
.PHONY: clean
clean:
	rm -f cpmulator web/cpmulator.wasm web/wasm_exec.js


#
# Static helpers are fast to build.
#
.PHONY: static
static: $(wildcard ccp/*.z80)
	cd static && make


#
# Run the end to end tests
#
.PHONY: test
test:
	./test/run-tests.sh


#
# Run the golang tests
#
.PHONY: tests
tests:
	rm test/*.out
	go test ./...


#
# cpmulator is fast to build.
#
cpmulator: $(wildcard *.go */*.go) ccp
	go build .


#
# WASM: Build the executable, and copy the runtime.
#
wasm: $(wildcard *.go */*.go) ccp
	GOOS=js GOARCH=wasm go build -o web/cpmulator.wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
