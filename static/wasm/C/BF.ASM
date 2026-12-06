	extrn	.begin,.chl,.swt
	extrn	csave,cret,.move
	global	stack_,2
	global	sp_,2
	global	src_,2
	global	src_char_,2
	global	src_eof_,2
	global	prog_,2
	global	prog_siz_,2
	global	prog_idx_,2
	PUBLIC load_
load_:	lxi d,.2
	call csave
	LXI H,.1+0
	PUSH H
	LXI H,10-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL fopen_
	POP D
	POP D
	SHLD src_
	LHLD src_
	MOV A,H
	ORA L
	JNZ .3
	LXI H,8-.2
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,.1+2
	PUSH H
	LXI H,Cbuffs_+22
	PUSH H
	CALL fprintf_
	POP D
	POP D
	POP D
	LXI H,1
	PUSH H
	CALL exit_
	POP D
.3:
	LXI H,-1
	SHLD src_char_
	LXI H,0
	SHLD src_eof_
	RET
.2 EQU 0
.1:
	DB 114,0,101,114,114,111,114,58,32,99,97,110,39,116,32
	DB 114,101,97,100,32,37,115,10,0
	PUBLIC save_
save_:	lxi d,.5
	call csave
	LXI H,.4+0
	PUSH H
	LXI H,10-.5
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL fopen_
	POP D
	POP D
	XCHG
	LXI H,2-.5
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	MOV A,D
	ORA E
	JNZ .6
	LXI H,8-.5
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,.4+3
	PUSH H
	LXI H,Cbuffs_+22
	PUSH H
	CALL fprintf_
	POP D
	POP D
	POP D
	LXI H,1
	PUSH H
	CALL exit_
	POP D
.6:
	LXI H,2-.5
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LHLD prog_siz_
	PUSH H
	LXI H,1
	PUSH H
	LHLD prog_
	PUSH H
	CALL fwrite_
	XCHG
	LXI H,8
	DAD SP
	SPHL
	LXI H,0-.5
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,0-.5
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LHLD prog_siz_
	CALL .ne
	JZ .7
	LHLD prog_siz_
	PUSH H
	LXI H,2-.5
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,.4+26
	PUSH H
	LXI H,Cbuffs_+22
	PUSH H
	CALL fprintf_
	XCHG
	LXI H,8
	DAD SP
	SPHL
	LXI H,1
	PUSH H
	CALL exit_
	POP D
.7:
	LXI H,2-.5
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL fclose_
	POP D
	RET
.5 EQU -4
.4:
	DB 119,98,0,101,114,114,111,114,58,32,99,97,110,39,116
	DB 32,119,114,105,116,101,32,37,115,10,0,101,114,114,111
	DB 114,58,32,102,97,105,108,101,100,32,116,111,32,119,114
	DB 105,116,101,32,102,117,108,108,32,111,117,116,112,117,116
	DB 32,40,111,110,108,121,32,119,114,111,116,101,32,37,100
	DB 32,111,102,32,37,100,32,98,121,116,101,115,41,10,0
	PUBLIC emit_
emit_:	lxi d,.9
	call csave
	LHLD prog_idx_
	XCHG
	LHLD prog_siz_
	CALL .ge
	JZ .10
	LXI H,128
	XCHG
	LHLD prog_siz_
	DAD D
	SHLD prog_siz_
	LHLD prog_siz_
	PUSH H
	LHLD prog_
	PUSH H
	CALL realloc_
	POP D
	POP D
	SHLD prog_
	LXI H,Cbuffs_+11
	PUSH H
	LXI H,43
	PUSH H
	CALL aputc_
	POP D
	POP D
.10:
	LXI H,8-.9
	DAD SP
	MOV E,M
	PUSH D
	LHLD prog_idx_
	INX H
	SHLD prog_idx_
	DCX H
	XCHG
	LHLD prog_
	DAD D
	POP D
	MOV M,E
	RET
.9 EQU 0
	PUBLIC emit_pre_
emit_pre_:	lxi d,.11
	call csave
	LXI H,38
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,46
	PUSH H
	CALL emit_
	POP D
	LXI H,6
	PUSH H
	CALL emit_
	POP D
	LXI H,78
	PUSH H
	CALL emit_
	POP D
	LXI H,35
	PUSH H
	CALL emit_
	POP D
	LXI H,70
	PUSH H
	CALL emit_
	POP D
	LXI H,33
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,54
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,35
	PUSH H
	CALL emit_
	POP D
	LXI H,124
	PUSH H
	CALL emit_
	POP D
	LXI H,144
	PUSH H
	CALL emit_
	POP D
	LXI H,87
	PUSH H
	CALL emit_
	POP D
	LXI H,125
	PUSH H
	CALL emit_
	POP D
	LXI H,145
	PUSH H
	CALL emit_
	POP D
	LXI H,178
	PUSH H
	CALL emit_
	POP D
	LXI H,32
	PUSH H
	CALL emit_
	POP D
	LXI H,245
	PUSH H
	CALL emit_
	POP D
	LXI H,33
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	RET
.11 EQU 0
	PUBLIC emit_pos_
emit_pos_:	lxi d,.12
	call csave
	LXI H,195
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LHLD prog_siz_
	LXI D,255
	CALL .an
	PUSH H
	LHLD prog_
	LXI D,8
	DAD D
	POP D
	MOV M,E
	LHLD prog_siz_
	LXI D,8
	XCHG
	CALL .rs
	INX H
	PUSH H
	LHLD prog_
	LXI D,9
	DAD D
	POP D
	MOV M,E
	LHLD prog_siz_
	LXI D,255
	CALL .an
	PUSH H
	LHLD prog_
	LXI D,22
	DAD D
	POP D
	MOV M,E
	LHLD prog_siz_
	LXI D,8
	XCHG
	CALL .rs
	INX H
	PUSH H
	LHLD prog_
	LXI D,23
	DAD D
	POP D
	MOV M,E
	RET
.12 EQU 0
	PUBLIC emit_inp_
emit_inp_:	lxi d,.13
	call csave
	LXI H,14
	PUSH H
	CALL emit_
	POP D
	LXI H,1
	PUSH H
	CALL emit_
	POP D
	LXI H,229
	PUSH H
	CALL emit_
	POP D
	LXI H,205
	PUSH H
	CALL emit_
	POP D
	LXI H,5
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,225
	PUSH H
	CALL emit_
	POP D
	LXI H,254
	PUSH H
	CALL emit_
	POP D
	LXI H,13
	PUSH H
	CALL emit_
	POP D
	LXI H,32
	PUSH H
	CALL emit_
	POP D
	LXI H,9
	PUSH H
	CALL emit_
	POP D
	LXI H,14
	PUSH H
	CALL emit_
	POP D
	LXI H,1
	PUSH H
	CALL emit_
	POP D
	LXI H,229
	PUSH H
	CALL emit_
	POP D
	LXI H,205
	PUSH H
	CALL emit_
	POP D
	LXI H,5
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,225
	PUSH H
	CALL emit_
	POP D
	LXI H,119
	PUSH H
	CALL emit_
	POP D
	RET
.13 EQU 0
	PUBLIC emit_out_
emit_out_:	lxi d,.14
	call csave
	LXI H,126
	PUSH H
	CALL emit_
	POP D
	LXI H,254
	PUSH H
	CALL emit_
	POP D
	LXI H,10
	PUSH H
	CALL emit_
	POP D
	LXI H,32
	PUSH H
	CALL emit_
	POP D
	LXI H,9
	PUSH H
	CALL emit_
	POP D
	LXI H,30
	PUSH H
	CALL emit_
	POP D
	LXI H,13
	PUSH H
	CALL emit_
	POP D
	LXI H,14
	PUSH H
	CALL emit_
	POP D
	LXI H,2
	PUSH H
	CALL emit_
	POP D
	LXI H,229
	PUSH H
	CALL emit_
	POP D
	LXI H,205
	PUSH H
	CALL emit_
	POP D
	LXI H,5
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,225
	PUSH H
	CALL emit_
	POP D
	LXI H,94
	PUSH H
	CALL emit_
	POP D
	LXI H,14
	PUSH H
	CALL emit_
	POP D
	LXI H,2
	PUSH H
	CALL emit_
	POP D
	LXI H,229
	PUSH H
	CALL emit_
	POP D
	LXI H,205
	PUSH H
	CALL emit_
	POP D
	LXI H,5
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,225
	PUSH H
	CALL emit_
	POP D
	RET
.14 EQU 0
	PUBLIC emit_add_
emit_add_:	lxi d,.15
	call csave
	LXI H,8-.15
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,1
	CALL .eq
	JZ .16
	LXI H,52
	PUSH H
	CALL emit_
	POP D
	JMP .17
.16:
	LXI H,8-.15
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,255
	CALL .eq
	JZ .18
	LXI H,53
	PUSH H
	CALL emit_
	POP D
	JMP .19
.18:
	LXI H,8-.15
	DAD SP
	mov a,m
	ora a
	JZ .20
	LXI H,126
	PUSH H
	CALL emit_
	POP D
	LXI H,198
	PUSH H
	CALL emit_
	POP D
	LXI H,8-.15
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL emit_
	POP D
	LXI H,119
	PUSH H
	CALL emit_
	POP D
.20:
.19:
.17:
	RET
.15 EQU 0
	PUBLIC emit_rig_
emit_rig_:	lxi d,.21
	call csave
	LXI H,8-.21
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-3
	CALL .ge
	JZ .22
	LXI H,8-.21
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,0
	CALL .lt
	JZ .22
.23:
	LXI H,8-.21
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
	XCHG
	DCX H
	MOV A,H
	ORA L
	JZ .24
	LXI H,43
	PUSH H
	CALL emit_
	POP D
	JMP .23
.24:
	JMP .25
.22:
	LXI H,8-.21
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,3
	CALL .le
	JZ .26
	LXI H,8-.21
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,0
	CALL .gt
	JZ .26
.27:
	LXI H,8-.21
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DCX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
	XCHG
	INX H
	MOV A,H
	ORA L
	JZ .28
	LXI H,35
	PUSH H
	CALL emit_
	POP D
	JMP .27
.28:
	JMP .29
.26:
	LXI H,8-.21
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .30
	LXI H,1
	PUSH H
	CALL emit_
	POP D
	LXI H,8-.21
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,255
	CALL .an
	PUSH H
	CALL emit_
	POP D
	LXI H,8-.21
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,8
	CALL .rs
	PUSH H
	CALL emit_
	POP D
	LXI H,9
	PUSH H
	CALL emit_
	POP D
.30:
.29:
.25:
	RET
.21 EQU 0
	PUBLIC emit_loo_
emit_loo_:	lxi d,.31
	call csave
	LHLD prog_idx_
	PUSH H
	LHLD sp_
	INX H
	SHLD sp_
	DCX H
	DAD H
	XCHG
	LHLD stack_
	DAD D
	POP D
	MOV M,E
	INX H
	MOV M,D
	LHLD sp_
	LXI D,1024
	XCHG
	CALL .ge
	JZ .32
	LXI H,.8+0
	PUSH H
	LXI H,Cbuffs_+22
	PUSH H
	CALL fprintf_
	POP D
	POP D
	LXI H,1
	PUSH H
	CALL exit_
	POP D
.32:
	LXI H,126
	PUSH H
	CALL emit_
	POP D
	LXI H,183
	PUSH H
	CALL emit_
	POP D
	LXI H,202
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	LXI H,0
	PUSH H
	CALL emit_
	POP D
	RET
.31 EQU 0
.8:
	DB 101,114,114,111,114,58,32,115,116,97,99,107,32,111,118
	DB 101,114,102,108,111,119,10,0
	PUBLIC emit_len_
emit_len_:	lxi d,.34
	call csave
	LHLD sp_
	LXI D,0
	XCHG
	CALL .le
	JZ .35
	LXI H,.33+0
	PUSH H
	LXI H,Cbuffs_+22
	PUSH H
	CALL fprintf_
	POP D
	POP D
	LXI H,1
	PUSH H
	CALL exit_
	POP D
.35:
	LHLD sp_
	DCX H
	SHLD sp_
	DAD H
	XCHG
	LHLD stack_
	DAD D
	MOV E,M
	INX H
	MOV D,M
	LXI H,2-.34
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,195
	PUSH H
	CALL emit_
	POP D
	LXI H,2-.34
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,255
	CALL .an
	PUSH H
	CALL emit_
	POP D
	LXI H,2-.34
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,8
	CALL .rs
	INX H
	PUSH H
	CALL emit_
	POP D
	LHLD prog_idx_
	LXI D,255
	CALL .an
	PUSH H
	LHLD prog_
	XCHG
	LXI H,4-.34
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	INX H
	INX H
	INX H
	POP D
	MOV M,E
	LHLD prog_idx_
	LXI D,8
	XCHG
	CALL .rs
	INX H
	PUSH H
	LHLD prog_
	XCHG
	LXI H,4-.34
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	LXI D,4
	DAD D
	POP D
	MOV M,E
	RET
.34 EQU -2
.33:
	DB 101,114,114,111,114,58,32,115,116,97,99,107,32,117,110
	DB 100,101,102,108,111,119,10,0
	PUBLIC peek_
peek_:	lxi d,.37
	call csave
	LHLD src_char_
	LXI D,-1
	CALL .eq
	JZ .38
	LHLD src_
	PUSH H
	CALL getc_
	POP D
	SHLD src_char_
	LHLD src_char_
	LXI D,-1
	CALL .eq
	JZ .39
	LXI H,1
	SHLD src_eof_
.39:
.38:
	LHLD src_char_
	RET
.37 EQU 0
	PUBLIC discard_
discard_:	lxi d,.40
	call csave
	LXI H,-1
	SHLD src_char_
	RET
.40 EQU 0
	PUBLIC peek_one_
peek_one_:	lxi d,.41
	call csave
	JMP .43
.42:
	LXI H,8-.41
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
.43:
	LXI H,8-.41
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	mov a,m
	ora a
	JZ .44
	LXI H,8-.41
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	PUSH D
	CALL peek_
	POP D
	CALL .eq
	JZ .45
	LXI H,1
	RET
.45:
	JMP .42
.44:
	LXI H,0
	RET
.41 EQU 0
	PUBLIC consume_
consume_:	lxi d,.46
	call csave
	LXI H,8-.46
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL peek_
	POP D
	CALL .eq
	JZ .47
	CALL discard_
	LXI H,1
	RET
.47:
	LXI H,0
	RET
.46 EQU 0
	PUBLIC main_
main_:	lxi d,.48
	call csave
	LXI H,8-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,2
	CALL .ne
	JZ .49
	LXI H,.36+0
	PUSH H
	LXI H,Cbuffs_+22
	PUSH H
	CALL fprintf_
	POP D
	POP D
	LXI H,1
	PUSH H
	CALL exit_
	POP D
.49:
	LXI H,10-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	INX H
	INX H
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL strlen_
	POP D
	LXI D,5
	DAD D
	PUSH H
	CALL malloc_
	POP D
	XCHG
	LXI H,-3-.48
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,10-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	INX H
	INX H
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LXI H,-1-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL strcpy_
	POP D
	POP D
	LXI H,-3-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL strlen_
	POP D
	DCX H
	XCHG
	LXI H,0-.48
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .51
.50:
	LXI H,0-.48
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DCX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
.51:
	LXI H,0-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,0
	CALL .gt
	JZ .52
	LXI H,-3-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,0-.48
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	MOV E,M
	MVI	D,0
	LXI H,46
	CALL .ne
	JZ .52
	JMP .50
.52:
	LXI H,0-.48
	DAD SP
	mov a,m
	inx h
	ora m
	JZ .53
	LXI H,0
	PUSH H
	LXI H,-1-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,2-.48
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DAD D
	POP D
	MOV M,E
.53:
	LXI H,.36+19
	PUSH H
	LXI H,-1-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL strcat_
	POP D
	POP D
	LXI H,2048
	PUSH H
	CALL malloc_
	POP D
	SHLD stack_
	LXI H,10-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	INX H
	INX H
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL load_
	POP D
	CALL emit_pre_
.54:
	LHLD src_eof_
	MOV A,H
	ORA L
	JNZ .55
	LXI H,0
	XCHG
	LXI H,-1-.48
	DAD SP
	MOV M,E
.56:
	LXI H,43
	PUSH H
	CALL consume_
	POP D
	JZ .57
	LXI H,-1-.48
	DAD SP
	PUSH H
	MOV L,M
	INX H
	XCHG
	POP H
	MOV M,E
	JMP .56
.57:
.58:
	LXI H,45
	PUSH H
	CALL consume_
	POP D
	JZ .59
	LXI H,-1-.48
	DAD SP
	PUSH H
	MOV L,M
	DCX H
	XCHG
	POP H
	MOV M,E
	JMP .58
.59:
	LXI H,-1-.48
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL emit_add_
	POP D
	LXI H,0
	XCHG
	LXI H,2-.48
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.60:
	LXI H,62
	PUSH H
	CALL consume_
	POP D
	JZ .61
	LXI H,2-.48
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
	JMP .60
.61:
.62:
	LXI H,60
	PUSH H
	CALL consume_
	POP D
	JZ .63
	LXI H,2-.48
	DAD SP
	PUSH H
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	DCX H
	XCHG
	POP H
	MOV M,E
	INX H
	MOV M,D
	JMP .62
.63:
	LXI H,2-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL emit_rig_
	POP D
	LXI H,46
	PUSH H
	CALL consume_
	POP D
	JZ .64
	CALL emit_out_
.64:
	LXI H,44
	PUSH H
	CALL consume_
	POP D
	JZ .65
	CALL emit_inp_
.65:
	LXI H,91
	PUSH H
	CALL consume_
	POP D
	JZ .66
	CALL emit_loo_
.66:
	LXI H,93
	PUSH H
	CALL consume_
	POP D
	JZ .67
	CALL emit_len_
.67:
.68:
	LHLD src_eof_
	MOV A,H
	ORA L
	JNZ .69
	LXI H,.36+24
	PUSH H
	CALL peek_one_
	POP D
	JNZ .69
	CALL discard_
	JMP .68
.69:
	JMP .54
.55:
	CALL emit_pos_
	LXI H,-3-.48
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL save_
	POP D
	LXI H,Cbuffs_+11
	PUSH H
	LXI H,10
	PUSH H
	CALL aputc_
	POP D
	POP D
	LXI H,0
	RET
.48 EQU -7
.36:
	DB 117,115,97,103,101,58,32,66,70,67,32,70,79,79,46
	DB 66,70,10,0,46,67,79,77,0,43,45,62,60,46,44
	DB 91,93,0
	extrn	strcat_
	extrn	strcpy_
	extrn	strlen_
	extrn	malloc_
	extrn	getc_
	extrn	aputc_
	extrn	realloc_
	extrn	fclose_
	extrn	fwrite_
	extrn	exit_
	extrn	fprintf_
	extrn	fopen_
	extrn	Cbuffs_
	extrn	.an
	extrn	.eq
	extrn	.ne
	extrn	.lt
	extrn	.le
	extrn	.gt
	extrn	.ge
	extrn	.rs
	END
