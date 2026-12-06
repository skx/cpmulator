#
# The files we wish to generate.
#
all: cli/A/\#.COM cli/A/!CCP.COM cli/A/!CTRLC.COM cli/A/!DISABLE.COM cli/A/!HOSTCMD.COM cli/A/!INPUT.COM cli/A/!OUTPUT.COM cli/A/!PRNPATH.COM cli/A/!VERSION.COM

# cleanup
clean:
	rm cli/A/*.COM

#
# How to build them all - repetitive.
#
cli/A/\#.COM: comment.z80
	pasmo comment.z80 cli/A/#.COM

cli/A/!CCP.COM: ccp.z80 common.inc
	pasmo ccp.z80 cli/A/!CCP.COM

cli/A/!CTRLC.COM: ctrlc.z80 common.inc
	pasmo ctrlc.z80 cli/A/!CTRLC.COM

cli/A/!DISABLE.COM: disable.z80 common.inc
	pasmo disable.z80 cli/A/!DISABLE.COM

cli/A/!HOSTCMD.COM: hostcmd.z80 common.inc
	pasmo hostcmd.z80 cli/A/!HOSTCMD.COM

cli/A/!INPUT.COM: input.z80 common.inc
	pasmo input.z80 cli/A/!INPUT.COM

cli/A/!OUTPUT.COM: output.z80 common.inc
	pasmo output.z80 cli/A/!OUTPUT.COM

cli/A/!PRNPATH.COM: prnpath.z80 common.inc
	pasmo prnpath.z80 cli/A/!PRNPATH.COM

cli/A/!VERSION.COM: version.z80 common.inc
	pasmo version.z80 cli/A/!VERSION.COM
