	extrn	.begin,.chl,.swt
	extrn	csave,cret,.move
	DSEG
	public	drive_
drive_:
	DB 0
	CSEG
	global	files_,2
	global	filter_,12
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
	PUBLIC compare_
compare_:	lxi d,.2
	call csave
.3:
	LXI H,8-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	mov a,m
	ora a
	JZ .4
	LXI H,10-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	mov a,m
	ora a
	JZ .4
	LXI H,10-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,10-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	POP H
	CALL .ne
	JZ .5
	LXI H,0
	RET
.5:
	LXI H,8-.2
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
	LXI H,10-.2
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
	JMP .3
.4:
	LXI H,10-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	LXI H,0
	CALL .eq
	RET
.2 EQU 0
	PUBLIC strstr_
strstr_:	lxi d,.6
	call csave
.7:
	LXI H,8-.6
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	mov a,m
	ora a
	JZ .8
	LXI H,10-.6
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,10-.6
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	POP H
	CALL .eq
	JZ .9
	LXI H,10-.6
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,10-.6
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL compare_
	POP D
	POP D
	JZ .9
	LXI H,8-.6
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	RET
.9:
	LXI H,8-.6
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
	JMP .7
.8:
	LXI H,0
	RET
.6 EQU 0
	PUBLIC get_file_
get_file_:	lxi d,.10
	call csave
	bss	.11,14
	LXI H,0
	XCHG
	LXI H,0-.10
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	XCHG
	LXI H,2-.10
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .13
.12:
	LXI H,2-.10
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
.13:
	LXI H,2-.10
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,14
	CALL .ul
	JZ .14
	LXI H,0
	PUSH H
	LXI H,4-.10
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,.11
	DAD D
	POP D
	MOV M,E
	JMP .12
.14:
	LXI H,0
	XCHG
	LXI H,2-.10
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .16
.15:
	LXI H,2-.10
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
.16:
	LXI H,2-.10
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,8
	CALL .lt
	JZ .17
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	XCHG
	LXI H,2-.10
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV E,M
	MVI	D,0
	LXI H,32
	CALL .ne
	JZ .18
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	XCHG
	LXI H,2-.10
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV E,M
	PUSH D
	LXI H,2-.10
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,.11
	DAD D
	POP D
	MOV M,E
	LXI H,0-.10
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
	JMP .15
.17:
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	LXI D,8
	DAD D
	MOV E,M
	MVI	D,0
	LXI H,32
	CALL .ne
	JZ .19
	LXI H,46
	PUSH H
	LXI H,2-.10
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,.11
	DAD D
	POP D
	MOV M,E
	LXI H,0-.10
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
.19:
	LXI H,8
	XCHG
	LXI H,2-.10
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .21
.20:
	LXI H,2-.10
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
.21:
	LXI H,2-.10
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .22
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	XCHG
	LXI H,2-.10
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV E,M
	MVI	D,0
	LXI H,32
	CALL .ne
	JZ .23
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	XCHG
	LXI H,2-.10
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV E,M
	PUSH D
	LXI H,2-.10
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,.11
	DAD D
	POP D
	MOV M,E
	LXI H,0-.10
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
	JMP .20
.22:
	LXI H,.11
	RET
.10 EQU -4
	PUBLIC cls_
cls_:	lxi d,.24
	call csave
	LXI H,27
	PUSH H
	LXI H,27
	PUSH H
	LXI H,.1+0
	PUSH H
	CALL printf_
	POP D
	POP D
	POP D
	RET
.24 EQU 0
.1:
	DB 37,99,91,50,74,37,99,91,48,59,48,72,0
	PUBLIC find_fil_
find_fil_:	lxi d,.26
	call csave
	LXI H,92
	XCHG
	LXI H,2-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	XCHG
	LXI H,-2-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .28
.27:
	LXI H,-2-.26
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
.28:
	LXI H,-2-.26
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,1800
	CALL .lt
	JZ .29
	LXI H,0
	PUSH H
	LHLD files_
	XCHG
	LXI H,0-.26
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	POP D
	MOV M,E
	JMP .27
.29:
	LXI H,0
	MOV A,L
	STA files_co_
	LXI H,128
	PUSH H
	LXI H,26
	PUSH H
	CALL bdos_
	POP D
	POP D
	LXI H,0
	PUSH H
	LXI H,4-.26
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	POP D
	MOV M,E
	LXI H,.25+0
	PUSH H
	LXI H,4-.26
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
	LXI H,0-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,255
	CALL .ne
	JZ .30
.33:
	LXI H,0-.26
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
	LXI H,-4-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,1
	XCHG
	LXI H,-6-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	XCHG
	LXI H,-2-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .35
.34:
	LXI H,-2-.26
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
.35:
	LXI H,-2-.26
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .36
	LXI H,-4-.26
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-2-.26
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
	LHLD files_
	DAD D
	XCHG
	LXI H,0-.26
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	POP D
	MOV M,E
	JMP .34
.36:
	LXI H,0
	PUSH H
	LDA files_co_
	MOV L,A
	MVI	H,0
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	LXI D,11
	DAD D
	POP D
	MOV M,E
	lda filter_
	ora a
	JZ .37
	LXI H,filter_
	PUSH H
	LDA files_co_
	MOV L,A
	MVI	H,0
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	PUSH H
	CALL strstr_
	POP D
	POP D
	JNZ .38
	LXI H,0
	XCHG
	LXI H,-6-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .39
.38:
	LXI H,1
	XCHG
	LXI H,-6-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.39:
.37:
	LDA files_co_
	MOV L,A
	MVI	H,0
	XCHG
	LXI H,-6-.26
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV A,L
	STA files_co_
.31:
	LXI H,92
	PUSH H
	LXI H,18
	PUSH H
	CALL bdos_
	POP D
	POP D
	XCHG
	LXI H,0-.26
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,255
	CALL .ne
	JNZ .33
.32:
.30:
	RET
.26 EQU -10
.25:
	DB 63,63,63,63,63,63,63,63,63,63,63,0
	PUBLIC set_driv_
set_driv_:	lxi d,.41
	call csave
	LXI H,8-.41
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
.41 EQU 0
	PUBLIC fill_lin_
fill_lin_:	lxi d,.42
	call csave
	LXI H,.40+0
	PUSH H
	CALL printf_
	POP D
	RET
.42 EQU 0
.40:
	DB 43,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,45,45,45,45,45,45,45,45,45,45,45
	DB 45,45,45,45,43,10,0
	PUBLIC draw_ui_
draw_ui_:	lxi d,.44
	call csave
	LXI H,1
	XCHG
	LXI H,-2-.44
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,8-.44
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,0
	CALL .gt
	JZ .45
	CALL cls_
	CALL fill_lin_
	LXI H,.43+81
	PUSH H
	LXI H,.43+0
	PUSH H
	CALL printf_
	POP D
	POP D
	LXI H,filter_
	PUSH H
	LDA drive_
	MOV L,A
	MVI	H,0
	LXI D,65
	DAD D
	PUSH H
	LXI H,.43+85
	PUSH H
	CALL printf_
	POP D
	POP D
	POP D
	LXI H,.43+161
	PUSH H
	CALL printf_
	POP D
	CALL fill_lin_
.45:
	LXI H,0
	XCHG
	LXI H,2-.44
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .47
.46:
	LXI H,2-.44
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
.47:
	LXI H,2-.44
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,20
	CALL .lt
	JZ .48
	LXI H,2-.44
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,6
	DAD D
	PUSH H
	LXI H,27
	PUSH H
	LXI H,.43+243
	PUSH H
	CALL printf_
	POP D
	POP D
	POP D
	LDA files_co_
	MOV L,A
	MVI	H,0
	PUSH H
	LXI H,4-.44
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LHLD offset_
	DAD D
	POP D
	XCHG
	CALL .lt
	JZ .49
	LXI H,-2-.44
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .50
	LXI H,27
	PUSH H
	LXI H,.43+252
	PUSH H
	CALL printf_
	POP D
	POP D
.50:
	LXI H,0
	XCHG
	LXI H,0-.44
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .52
.51:
	LXI H,0-.44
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
.52:
	LXI H,0-.44
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .53
	LXI H,2-.44
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LHLD offset_
	DAD D
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	XCHG
	LXI H,0-.44
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,.43+258
	PUSH H
	CALL printf_
	POP D
	POP D
	JMP .51
.53:
	LXI H,-2-.44
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .54
	LXI H,27
	PUSH H
	LXI H,.43+261
	PUSH H
	CALL printf_
	POP D
	POP D
	LXI H,0
	XCHG
	LXI H,-2-.44
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.54:
	JMP .55
.49:
	LXI H,.43+266
	PUSH H
	CALL printf_
	POP D
.55:
	JMP .46
.48:
	RET
.44 EQU -6
.43:
	DB 124,32,70,105,108,101,32,85,116,105,108,105,116,121,32
	DB 118,37,115,32,45,32,104,116,116,112,115,58,47,47,103
	DB 105,116,104,117,98,46,99,111,109,47,115,107,120,47,99
	DB 112,109,45,100,105,115,116,32,32,32,32,32,32,32,32
	DB 32,32,32,32,32,32,32,32,32,32,32,32,32,32,32
	DB 32,32,32,124,10,0,48,46,54,0,124,32,67,117,114
	DB 114,101,110,116,32,68,114,105,118,101,32,60,37,99,58
	DB 62,32,67,117,114,114,101,110,116,32,70,105,108,116,101
	DB 114,32,37,49,49,115,32,45,32,67,104,97,110,103,101
	DB 32,68,114,105,118,101,58,32,67,116,114,108,45,65,32
	DB 45,32,67,116,114,108,45,80,124,10,0,124,32,74,61
	DB 68,111,119,110,44,32,75,61,85,112,44,32,40,65,41
	DB 108,108,44,32,40,67,41,111,109,44,32,40,68,41,101
	DB 108,101,116,101,44,32,40,69,41,101,120,101,99,117,116
	DB 101,44,32,40,70,41,105,108,116,101,114,44,32,40,86
	DB 41,105,101,119,32,32,32,32,32,32,32,32,32,32,32
	DB 124,10,0,37,99,91,37,100,59,52,72,0,37,99,91
	DB 55,109,0,37,99,0,37,99,91,109,0,32,32,32,32
	DB 32,32,32,32,32,32,32,0
	PUBLIC main_
main_:	lxi d,.57
	call csave
	LXI H,1
	XCHG
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,1800
	PUSH H
	CALL malloc_
	POP D
	SHLD files_
	CALL getDR_
	XCHG
	LXI H,2-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,65
	DAD D
	PUSH H
	CALL set_driv_
	POP D
	LXI H,0
	XCHG
	LXI H,2-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .59
.58:
	LXI H,2-.57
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
.59:
	LXI H,2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .60
	LXI H,0
	PUSH H
	LXI H,4-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,filter_
	DAD D
	POP D
	MOV M,E
	JMP .58
.60:
	LXI H,27
	PUSH H
	LXI H,.56+0
	PUSH H
	CALL printf_
	POP D
	POP D
.61:
	LXI H,1
	MOV A,H
	ORA L
	JZ .62
	CALL find_fil_
	LXI H,0-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL draw_ui_
	POP D
	LXI H,0
	XCHG
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	CALL keyPress_
	XCHG
	LXI H,-2-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,1
	CALL .ge
	JZ .63
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,16
	CALL .le
	JZ .63
	LXI H,-2-.57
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
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .64
.63:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,113
	CALL .eq
	JNZ .66
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,81
	CALL .eq
	JNZ .66
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,27
	CALL .eq
	JZ .65
.66:
	CALL cls_
	LXI H,27
	PUSH H
	LXI H,.56+8
	PUSH H
	CALL printf_
	POP D
	POP D
	LXI H,0
	RET
.65:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,106
	CALL .eq
	JNZ .68
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,74
	CALL .eq
	JZ .67
.68:
	LDA files_co_
	MOV L,A
	MVI	H,0
	DCX H
	PUSH H
	LHLD offset_
	POP D
	XCHG
	CALL .lt
	JZ .69
	LHLD offset_
	INX H
	SHLD offset_
	JMP .70
.69:
	LXI H,0
	SHLD offset_
.70:
	JMP .71
.67:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,97
	CALL .eq
	JNZ .73
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,97
	CALL .eq
	JZ .72
.73:
	LXI H,0
	MOV A,L
	STA filter_
	LXI H,1
	XCHG
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .74
.72:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,99
	CALL .eq
	JNZ .76
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,67
	CALL .eq
	JZ .75
.76:
	LXI H,.56+16
	PUSH H
	LXI H,filter_
	PUSH H
	CALL strcpy_
	POP D
	POP D
	LXI H,1
	XCHG
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .77
.75:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,107
	CALL .eq
	JNZ .79
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,75
	CALL .eq
	JZ .78
.79:
	LHLD offset_
	LXI D,0
	XCHG
	CALL .gt
	JZ .80
	LHLD offset_
	DCX H
	SHLD offset_
	JMP .81
.80:
	LDA files_co_
	MOV L,A
	MVI	H,0
	DCX H
	SHLD offset_
.81:
	JMP .82
.78:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,101
	CALL .eq
	JNZ .84
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,69
	CALL .eq
	JZ .83
.84:
	LXI H,0
	XCHG
	LXI H,2-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .86
.85:
	LXI H,2-.57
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
.86:
	LXI H,2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .87
	LHLD offset_
	LXI D,12
	CALL .ml
	XCHG
	LHLD files_
	DAD D
	XCHG
	LXI H,2-.57
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV E,M
	PUSH D
	LXI H,4-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-12-.57
	DAD SP
	DAD D
	POP D
	MOV M,E
	JMP .85
.87:
	LXI H,0
	XCHG
	LXI H,-2-.57
	DAD SP
	MOV M,E
	LXI H,0
	PUSH H
	LXI H,-12-.57
	DAD SP
	PUSH H
	CALL execl_
	POP D
	POP D
	JMP .88
.83:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,103
	CALL .eq
	JNZ .90
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,71
	CALL .eq
	JZ .89
.90:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,103
	CALL .eq
	JZ .91
	CALL keyPress_
	XCHG
	LXI H,-2-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,103
	CALL .eq
	JZ .92
	LXI H,0
	SHLD offset_
.92:
.91:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,71
	CALL .eq
	JZ .93
	LDA files_co_
	MOV L,A
	MVI	H,0
	DCX H
	SHLD offset_
.93:
	JMP .94
.89:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,118
	CALL .eq
	JNZ .96
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,86
	CALL .eq
	JZ .95
.96:
	LXI H,0
	XCHG
	LXI H,-8-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	CALL cls_
	CALL get_file_
	XCHG
	LXI H,-4-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-4-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,.56+20
	PUSH H
	CALL printf_
	POP D
	POP D
	LXI H,.56+34
	PUSH H
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL fopen_
	POP D
	POP D
	XCHG
	LXI H,-6-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-6-.57
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .97
	LXI H,0
	XCHG
	LXI H,-10-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.98:
	LXI H,-6-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL getc_
	POP D
	XCHG
	LXI H,-8-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-1
	CALL .ne
	JZ .99
	LXI H,127
	XCHG
	LXI H,-8-.57
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	CALL .an
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,10
	CALL .eq
	JNZ .101
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,9
	CALL .eq
	JNZ .101
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,13
	CALL .eq
	JNZ .101
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,32
	CALL .ge
	JZ .100
.101:
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,.56+36
	PUSH H
	CALL printf_
	POP D
	POP D
.100:
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,10
	CALL .eq
	JNZ .103
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,13
	CALL .eq
	JZ .102
.103:
	LXI H,-10-.57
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
.102:
	LXI H,-10-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,20
	CALL .gt
	JZ .104
	LXI H,0
	XCHG
	LXI H,-10-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,.56+39
	PUSH H
	CALL printf_
	POP D
	CALL keyPress_
	XCHG
	LXI H,-8-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-8-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,27
	CALL .eq
	JZ .105
	JMP .106
.105:
	CALL cls_
.104:
	JMP .98
.99:
.106:
	LXI H,-6-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL fclose_
	POP D
.97:
	LXI H,.56+90
	PUSH H
	CALL printf_
	POP D
	CALL keyPress_
	CALL getDR_
	XCHG
	LXI H,-6-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-6-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,65
	DAD D
	PUSH H
	CALL set_driv_
	POP D
	LXI H,0
	SHLD offset_
	LXI H,0
	MOV A,L
	STA files_co_
	LXI H,1
	XCHG
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .107
.95:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,102
	CALL .eq
	JNZ .109
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,70
	CALL .eq
	JZ .108
.109:
	LXI H,0
	XCHG
	LXI H,-4-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	XCHG
	LXI H,-6-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0
	XCHG
	LXI H,2-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .111
.110:
	LXI H,2-.57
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
.111:
	LXI H,2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,11
	CALL .lt
	JZ .112
	LXI H,0
	PUSH H
	LXI H,4-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,filter_
	DAD D
	POP D
	MOV M,E
	JMP .110
.112:
	LXI H,.56+126
	PUSH H
	CALL printf_
	POP D
.113:
	LXI H,Cbuffs_
	PUSH H
	CALL agetc_
	POP D
	XCHG
	LXI H,-6-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-1
	CALL .ne
	JZ .114
	LXI H,-6-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,10
	CALL .eq
	JZ .115
	JMP .114
.115:
	LXI H,-6-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL toupper_
	POP D
	PUSH H
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,filter_
	DAD D
	POP D
	MOV M,E
	LXI H,-4-.57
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
	JMP .113
.114:
	LXI H,1
	XCHG
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .116
.108:
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,100
	CALL .eq
	JNZ .118
	LXI H,-2-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,68
	CALL .eq
	JZ .117
.118:
	CALL get_file_
	XCHG
	LXI H,-5-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-5-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,.56+143
	PUSH H
	CALL printf_
	POP D
	POP D
.119:
	CALL keyPress_
	XCHG
	LXI H,-3-.57
	DAD SP
	MOV M,E
	MVI	D,0
	LXI H,-1
	CALL .ne
	JZ .120
	LXI H,-3-.57
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,110
	CALL .eq
	JNZ .122
	LXI H,-3-.57
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,78
	CALL .eq
	JNZ .122
	LXI H,-3-.57
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,27
	CALL .eq
	JZ .121
.122:
	JMP .120
.121:
	LXI H,-3-.57
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,121
	CALL .eq
	JNZ .124
	LXI H,-3-.57
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,89
	CALL .eq
	JZ .123
.124:
	LXI H,-5-.57
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL unlink_
	POP D
	JMP .120
.123:
	JMP .119
.120:
	LXI H,1
	XCHG
	LXI H,0-.57
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.117:
.116:
.107:
.94:
.88:
.82:
.77:
.74:
.71:
.64:
	JMP .61
.62:
	RET
.57 EQU -18
.56:
	DB 37,99,91,63,50,53,108,0,37,99,91,63,50,53,104
	DB 0,67,79,77,0,82,101,97,100,105,110,103,32,39,37
	DB 115,39,10,0,114,0,37,99,0,80,114,101,115,115,32
	DB 97,110,121,32,107,101,121,32,102,111,114,32,116,104,101
	DB 32,110,101,120,116,32,112,97,103,101,44,32,69,83,67
	DB 65,80,69,32,116,111,32,97,98,111,114,116,46,10,0
	DB 80,114,101,115,115,32,97,110,121,32,107,101,121,32,116
	DB 111,32,114,101,116,117,114,110,32,98,97,99,107,32,116
	DB 111,32,70,85,10,0,32,32,32,69,110,116,101,114,32
	DB 70,105,108,116,101,114,58,0,32,32,32,82,101,97,108
	DB 108,121,32,100,101,108,101,116,101,58,37,115,63,0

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


; int getDR();
    public getDR_
    public getDR
getDR:
getDR_:
     mvi c,25
     call 5
     mvi h,0
     mov l,a
     ret

	extrn	unlink_
	extrn	toupper_
	extrn	agetc_
	extrn	fclose_
	extrn	getc_
	extrn	execl_
	extrn	keyPress_
	extrn	getDR_
	extrn	malloc_
	extrn	setDR_
	extrn	strcpy_
	extrn	bdos_
	extrn	printf_
	extrn	fopen_
	extrn	Cbuffs_
	extrn	.an
	extrn	.eq
	extrn	.ne
	extrn	.lt
	extrn	.ul
	extrn	.le
	extrn	.gt
	extrn	.ge
	extrn	.ml
	END
