	extrn	.begin,.chl,.swt
	extrn	csave,cret,.move
	PUBLIC main_
main_:	lxi d,.2
	call csave
	LXI H,0
	XCHG
	LXI H,-2-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,6
	XCHG
	LXI H,2-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,255
	XCHG
	LXI H,0-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.3:
	LXI H,255
	PUSH H
	LXI H,6
	PUSH H
	CALL bdos_
	POP D
	POP D
	XCHG
	LXI H,-2-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-2-.2
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .5
	LXI H,-2-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,2
	PUSH H
	CALL bdos_
	POP D
	POP D
.5:
	LXI H,-2-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,0-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,.1+0
	PUSH H
	CALL printf_
	POP D
	POP D
	POP D
	LXI H,-2-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,3
	CALL .eq
	JNZ .4
	JMP .3
.4:
	RET
.2 EQU -6
.1:
	DB 80,114,101,115,115,101,100,58,32,37,99,32,37,100,10
	DB 0
	extrn	printf_
	extrn	bdos_
	extrn	.eq
	END
