	extrn	.begin,.chl,.swt
	extrn	csave,cret,.move
	DSEG
	public	drive_
drive_:
	DB 0
	CSEG
	DSEG
	public	files_
files_:
	DB 0
	ds 599
	CSEG
	DSEG
	public	files_co_
files_co_:
	DB 0
	CSEG
	DSEG
	public	offset_
offset_:
	DW 0
	CSEG
	PUBLIC find_fil_
find_fil_:	lxi d,.2
	call csave
	LXI H,92
	XCHG
	LXI H,2-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	MOV A,L
	STA files_co_
	LXI H,0
	PUSH H
	LXI H,4-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	POP D
	MOV M,E
	LXI H,.1+0
	PUSH H
	LXI H,4-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	INX H
	PUSH H
	CALL strcpy_
	POP D
	POP D
	LXI H,92
	PUSH H
	LXI H,17
	PUSH H
	CALL bdos_
	POP D
	POP D
	XCHG
	LXI H,0-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,255
	CALL .ne
	JZ .3
.6:
	LXI H,0-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	DAD H
	DAD H
	DAD H
	DAD H
	DAD H
	LXI D,128
	DAD D
	XCHG
	LXI H,-4-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	XCHG
	LXI H,-2-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .8
.7:
	LXI H,-2-.2
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	INX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
.8:
	LXI H,-2-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .9
	LXI H,-4-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-2-.2
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	INX H
	MOV E,M
	MVI	D,0
	LXI H,127
	CALL .an
	PUSH H
	LDA files_co_
	MOV L,A
	MVI	H,0
	LXI D,12
	CALL .ml
	XCHG
	LXI H,0-.2
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	LXI D,files_
	DAD D
	POP D
	MOV M,E
	JMP .7
.9:
	LDA files_co_
	MOV L,A
	MVI	H,0
	INX H
	MOV A,L
	STA files_co_
.4:
	LXI H,92
	PUSH H
	LXI H,18
	PUSH H
	CALL bdos_
	POP D
	POP D
	XCHG
	LXI H,0-.2
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,255
	CALL .ne
	JNZ .6
.5:
.3:
	RET
.2 EQU -8
.1:
	DB 63,63,63,63,63,63,63,63,63,63,63,0
	PUBLIC set_driv_
set_driv_:	lxi d,.11
	call csave
	LXI H,8-.11
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-65
	DAD D
	MOV A,L
	STA drive_
	LDA drive_
	MOV L,A
	MVI	H,0
	PUSH H
	CALL setDR_
	POP D
	LXI H,0
	SHLD offset_
	RET
.11 EQU 0
	PUBLIC draw_ui_
draw_ui_:	lxi d,.12
	call csave
	LXI H,1
	XCHG
	LXI H,-2-.12
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,8-.12
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,0
	CALL .gt
	JZ .13
	LXI H,27
	PUSH H
	LXI H,27
	PUSH H
	LXI H,.10+0
	PUSH H
	CALL printf_
	POP D
	POP D
	POP D
	LXI H,.10+13
	PUSH H
	CALL printf_
	POP D
	LXI H,.10+95
	PUSH H
	CALL printf_
	POP D
	LDA drive_
	MOV L,A
	MVI	H,0
	LXI D,65
	DAD D
	PUSH H
	LXI H,.10+177
	PUSH H
	CALL printf_
	POP D
	POP D
	LXI H,.10+260
	PUSH H
	CALL printf_
	POP D
	LXI H,.10+342
	PUSH H
	CALL printf_
	POP D
	LXI H,0
	XCHG
	LXI H,2-.12
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .15
.14:
	LXI H,2-.12
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	INX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
.15:
	LXI H,2-.12
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,20
	CALL .lt
	JZ .16
	LXI H,.10+424
	PUSH H
	CALL printf_
	POP D
	JMP .14
.16:
	LXI H,.10+506
	PUSH H
	CALL printf_
	POP D
.13:
	LXI H,0
	XCHG
	LXI H,2-.12
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .18
.17:
	LXI H,2-.12
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	INX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
.18:
	LXI H,2-.12
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,20
	CALL .lt
	JZ .19
	LXI H,2-.12
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,6
	DAD D
	PUSH H
	LXI H,27
	PUSH H
	LXI H,.10+588
	PUSH H
	CALL printf_
	POP D
	POP D
	POP D
	LDA files_co_
	MOV L,A
	MVI	H,0
	PUSH H
	LXI H,4-.12
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LHLD offset_
	DAD D
	POP D
	XCHG
	CALL .lt
	JZ .20
	LXI H,-2-.12
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .21
	LXI H,27
	PUSH H
	LXI H,.10+597
	PUSH H
	CALL printf_
	POP D
	POP D
.21:
	LXI H,0
	XCHG
	LXI H,0-.12
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .23
.22:
	LXI H,0-.12
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	INX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
.23:
	LXI H,0-.12
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .24
	LXI H,2-.12
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LHLD offset_
	DAD D
	LXI D,12
	CALL .ml
	XCHG
	LXI H,0-.12
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	LXI D,files_
	DAD D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,.10+603
	PUSH H
	CALL printf_
	POP D
	POP D
	JMP .22
.24:
	LXI H,-2-.12
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .25
	LXI H,27
	PUSH H
	LXI H,.10+606
	PUSH H
	CALL printf_
	POP D
	POP D
	LXI H,0
	XCHG
	LXI H,-2-.12
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.25:
	JMP .26
.20:
	LXI H,.10+611
	PUSH H
	CALL printf_
	POP D
.26:
	JMP .17
.19:
	RET
.12 EQU -6
.10:
	DB 37,99,91,50,74,37,99,91,48,59,48,72,0,43,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,43,10,0,124,32,70,105,108,101,32,77,97,110
	DB 97,103,101,114,32,118,48,46,49,32,45,32,104,116,116
	DB 112,115,58,47,47,103,105,116,104,117,98,46,99,111,109
	DB 47,115,107,120,47,99,112,109,45,100,105,115,116,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,124,10,0,124,32,67
	DB 117,114,114,101,110,116,32,68,114,105,118,101,32,60,37
	DB 99,58,62,32,45,32,67,104,97,110,103,101,32,68,114
	DB 105,118,101,58,32,67,116,114,108,45,65,32,45,32,67
	DB 116,114,108,45,80,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,124,10,0,124,32,74,32,45,32,68,111,119,110
	DB 44,32,75,32,45,32,32,85,112,44,32,40,69,41,101
	DB 120,101,99,117,116,101,44,32,32,40,68,41,101,108,101
	DB 116,101,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,124,10,0,43,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,43,10,0,124,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,124,10,0,43,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 43,10,0,37,99,91,37,100,59,52,72,0,37,99,91
	DB 55,109,0,37,99,0,37,99,91,109,0,32,32,32,32
	DB 32,32,32,32,32,32,32,0
	PUBLIC main_
main_:	lxi d,.28
	call csave
	LXI H,1
	XCHG
	LXI H,0-.28
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,65
	PUSH H
	CALL set_driv_
	POP D
.29:
	LXI H,1
	MOV A,H
	ORA L
	JZ .30
	CALL find_fil_
	LXI H,0-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL draw_ui_
	POP D
	LXI H,0
	XCHG
	LXI H,0-.28
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	CALL keyPress_
	XCHG
	LXI H,-2-.28
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,1
	CALL .ge
	JZ .31
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,16
	CALL .le
	JZ .31
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,64
	DAD D
	PUSH H
	CALL set_driv_
	POP D
	LXI H,1
	XCHG
	LXI H,0-.28
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .32
.31:
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,113
	CALL .eq
	JNZ .34
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,81
	CALL .eq
	JNZ .34
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,27
	CALL .eq
	JZ .33
.34:
	LXI H,27
	PUSH H
	LXI H,27
	PUSH H
	LXI H,.27+0
	PUSH H
	CALL printf_
	POP D
	POP D
	POP D
	LXI H,0
	RET
.33:
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,106
	CALL .eq
	JNZ .36
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,74
	CALL .eq
	JZ .35
.36:
	LDA files_co_
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD offset_
	POP D
	XCHG
	CALL .lt
	JZ .37
	LHLD offset_
	INX H
	SHLD offset_
	JMP .38
.37:
	LXI H,0
	SHLD offset_
.38:
	JMP .39
.35:
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,107
	CALL .eq
	JNZ .41
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,75
	CALL .eq
	JZ .40
.41:
	LHLD offset_
	LXI D,0
	XCHG
	CALL .gt
	JZ .42
	LHLD offset_
	DCX H
	SHLD offset_
	JMP .43
.42:
	LDA files_co_
	MOV L,A
	MVI	H,0
	SHLD offset_
.43:
	JMP .44
.40:
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,101
	CALL .eq
	JNZ .46
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,69
	CALL .eq
	JZ .45
.46:
	LXI H,0
	XCHG
	LXI H,2-.28
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .48
.47:
	LXI H,2-.28
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	INX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
.48:
	LXI H,2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .49
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LXI H,2-.28
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	LXI D,files_
	DAD D
	MOV E,M
	PUSH D
	LXI H,4-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-12-.28
	DAD SP
	DAD D
	POP D
	MOV M,E
	JMP .47
.49:
	LXI H,0
	XCHG
	LXI H,-2-.28
	DAD SP
	MOV M,E
	LXI H,0
	PUSH H
	LXI H,-12-.28
	DAD SP
	PUSH H
	CALL execl_
	POP D
	POP D
	JMP .50
.45:
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,100
	CALL .eq
	JNZ .52
	LXI H,-2-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,68
	CALL .eq
	JZ .51
.52:
	LXI H,92
	XCHG
	LXI H,-16-.28
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	XCHG
	LXI H,-18-.28
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .54
.53:
	LXI H,-18-.28
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	INX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
.54:
	LXI H,-18-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .55
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LXI H,-18-.28
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	LXI D,files_
	DAD D
	MOV E,M
	PUSH D
	LXI H,-16-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-12-.28
	DAD SP
	DAD D
	POP D
	MOV M,E
	JMP .53
.55:
	LXI H,0
	XCHG
	LXI H,-2-.28
	DAD SP
	MOV M,E
	LXI H,0
	PUSH H
	LXI H,-14-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	POP D
	MOV M,E
	LXI H,-14-.28
	DAD SP
	PUSH H
	LXI H,-14-.28
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	INX H
	PUSH H
	CALL strcpy_
	POP D
	POP D
	LXI H,92
	PUSH H
	LXI H,19
	PUSH H
	CALL bdos_
	POP D
	POP D
.51:
.50:
.44:
.39:
.32:
	JMP .29
.30:
	RET
.28 EQU -22
.27:
	DB 37,99,91,50,74,37,99,91,48,59,48,72,0

; int keyPressed(void);
    public keyPressed
keyPressed:
    lxi d,253
    mvi c,6
    call 5
    mvi h,0
    mov l,a
    ret


; void setDR(int);
    public setDR_
    public setDR
setDR:
setDR_:
     lxi h, 2
     dad sp
     mov e , m
     mvi c,14
     call 5
     ret

	extrn	execl_
	extrn	keyPress_
	extrn	printf_
	extrn	setDR_
	extrn	bdos_
	extrn	strcpy_
	extrn	.an
	extrn	.eq
	extrn	.ne
	extrn	.lt
	extrn	.le
	extrn	.gt
	extrn	.ge
	extrn	.ml
	END
