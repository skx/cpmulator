	extrn	.begin,.chl,.swt
	extrn	csave,cret,.move
	global	cpu_,13
	DSEG
g_State_:
	DB 0
	CSEG
	PUBLIC end_emul_
end_emul_:	lxi d,.2
	call csave
	LXI H,2
	XCHG
	LDA g_State_
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA g_State_
	RET
.2 EQU 0
	PUBLIC soft_res_
soft_res_:	lxi d,.3
	call csave
	LXI H,4
	XCHG
	LDA g_State_
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA g_State_
	RET
.3 EQU 0
	bss	m_0000_,16384
	bss	m_4000_,16384
	PUBLIC get_mem_
get_mem_:	lxi d,.4
	call csave
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,16384
	CALL .ul
	JZ .5
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,m_0000_
	DAD D
	RET
.5:
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-8192
	CALL .uf
	JZ .6
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-4096
	CALL .ul
	JZ .6
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,m_e000_+8192
	DAD D
	RET
.6:
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-256
	CALL .uf
	JZ .7
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,m_ff00_+256
	DAD D
	RET
.7:
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-12288
	CALL .uf
	JZ .8
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-12269
	CALL .ue
	JZ .8
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,m_d000_+12288
	DAD D
	RET
.8:
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-32768
	CALL .ul
	JZ .9
	LXI H,8-.4
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,m_4000_+-16384
	DAD D
	RET
.9:
	LXI H,8-.4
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
	LXI H,1
	PUSH H
	CALL exit_
	POP D
	LXI H,0
	RET
.4 EQU 0
.1:
	DB 105,110,118,97,108,105,100,32,109,101,109,111,114,121,32
	DB 97,99,99,101,115,115,58,32,37,48,52,120,10,0
	PUBLIC power_on_
power_on_:	lxi d,.11
	call csave
	LXI H,-4
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	XCHG
	SHLD cpu_+4
	LXI H,1
	MOV A,L
	STA cpu_+10
	RET
.11 EQU 0
	DSEG
ins_len__:
	DB 2
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 2
	DB 1
	DB 0
	DB 0
	DB 3
	DB 3
	DB 1
	DB 2
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 0
	DB 0
	DB 0
	DB 3
	DB 3
	DB 0
	DB 3
	DB 2
	DB 0
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 1
	DB 2
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 0
	DB 0
	DB 0
	DB 3
	DB 3
	DB 0
	DB 1
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 2
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 0
	DB 0
	DB 0
	DB 3
	DB 3
	DB 0
	DB 1
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 2
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 0
	DB 0
	DB 0
	DB 3
	DB 3
	DB 0
	DB 0
	DB 2
	DB 0
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 1
	DB 0
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 1
	DB 0
	DB 0
	DB 3
	DB 0
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 1
	DB 2
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 1
	DB 2
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 0
	DB 0
	DB 0
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 2
	DB 2
	DB 2
	DB 0
	DB 1
	DB 2
	DB 1
	DB 0
	DB 3
	DB 3
	DB 3
	DB 0
	DB 2
	DB 2
	DB 0
	DB 0
	DB 0
	DB 2
	DB 2
	DB 0
	DB 1
	DB 3
	DB 0
	DB 0
	DB 0
	DB 3
	DB 3
	DB 1
	CSEG
	PUBLIC op_rotat_
op_rotat_:	lxi d,.12
	call csave
	LXI H,8-.12
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,5
	CALL .ur
	XCHG
	LXI H,2-.12
	DAD SP
	MOV M,E
	LXI H,2-.12
	DAD SP
	mov a,m
	ora a
	JNZ .13
	LXI H,10-.12
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .an
	JNZ .14
	LXI H,0
	JMP .15
.14:
	LXI H,1
.15:
	MOV A,L
	STA cpu_+12
	LXI H,1
	XCHG
	LXI H,10-.12
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	XCHG
	CALL .ls
	XCHG
	POP H
	MOV M,E
	JMP .16
.13:
	LXI H,2-.12
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,1
	POP D
	CALL .eq
	JZ .17
	LDA cpu_+12
	MOV L,A
	XCHG
	LXI H,3-.12
	DAD SP
	MOV M,E
	LXI H,10-.12
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .an
	JNZ .18
	LXI H,0
	JMP .19
.18:
	LXI H,1
.19:
	MOV A,L
	STA cpu_+12
	LXI H,1
	XCHG
	LXI H,10-.12
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	XCHG
	CALL .ls
	XCHG
	POP H
	MOV M,E
	LXI H,3-.12
	DAD SP
	mov a,m
	ora a
	JZ .20
	LXI H,1
	XCHG
	LXI H,10-.12
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	CALL .or
	XCHG
	POP H
	MOV M,E
.20:
	JMP .21
.17:
	LXI H,2-.12
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,2
	POP D
	CALL .eq
	JZ .22
	LXI H,10-.12
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,1
	CALL .an
	MOV A,L
	STA cpu_+12
	LXI H,1
	XCHG
	LXI H,10-.12
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	XCHG
	CALL .ur
	XCHG
	POP H
	MOV M,E
	JMP .23
.22:
	LDA cpu_+12
	MOV L,A
	XCHG
	LXI H,3-.12
	DAD SP
	MOV M,E
	LXI H,10-.12
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,1
	CALL .an
	MOV A,L
	STA cpu_+12
	LXI H,1
	XCHG
	LXI H,10-.12
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	XCHG
	CALL .ur
	XCHG
	POP H
	MOV M,E
	LXI H,3-.12
	DAD SP
	mov a,m
	ora a
	JZ .24
	LXI H,128
	XCHG
	LXI H,10-.12
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	CALL .or
	XCHG
	POP H
	MOV M,E
.24:
.23:
.21:
.16:
	LXI H,10-.12
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .an
	JNZ .25
	LXI H,0
	JMP .26
.25:
	LXI H,1
.26:
	MOV A,L
	STA cpu_+7
	LXI H,10-.12
	DAD SP
	mov a,m
	ora a
	JZ .27
	LXI H,0
	JMP .28
.27:
	LXI H,1
.28:
	MOV A,L
	STA cpu_+11
	LXI H,10-.12
	DAD SP
	MOV E,M
	MVI	D,0
	XCHG
	RET
.12 EQU -2
	PUBLIC op_cmp_
op_cmp_:	lxi d,.29
	call csave
	LXI H,10-.29
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,10-.29
	DAD SP
	MOV E,M
	MVI	D,0
	POP H
	CALL .sb
	XCHG
	LXI H,3-.29
	DAD SP
	MOV M,E
	LXI H,3-.29
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .an
	JNZ .30
	LXI H,0
	JMP .31
.30:
	LXI H,1
.31:
	MOV A,L
	STA cpu_+7
	LXI H,3-.29
	DAD SP
	mov a,m
	ora a
	JZ .32
	LXI H,0
	JMP .33
.32:
	LXI H,1
.33:
	MOV A,L
	STA cpu_+11
	LXI H,10-.29
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,10-.29
	DAD SP
	MOV E,M
	MVI	D,0
	POP H
	CALL .uf
	MOV A,L
	STA cpu_+12
	RET
.29 EQU -1
	PUBLIC op_bit_
op_bit_:	lxi d,.34
	call csave
	LXI H,8-.34
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .an
	JNZ .35
	LXI H,0
	JMP .36
.35:
	LXI H,1
.36:
	MOV A,L
	STA cpu_+7
	LXI H,8-.34
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,64
	CALL .an
	JNZ .37
	LXI H,0
	JMP .38
.37:
	LXI H,1
.38:
	MOV A,L
	STA cpu_+8
	LXI H,8-.34
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_
	MOV L,A
	MVI	H,0
	POP D
	CALL .an
	JZ .39
	LXI H,0
	JMP .40
.39:
	LXI H,1
.40:
	MOV A,L
	STA cpu_+11
	RET
.34 EQU 0
	PUBLIC op_bcd_m_
op_bcd_m_:	lxi d,.41
	call csave
	LDA cpu_
	MOV L,A
	MVI	H,0
	LXI D,15
	CALL .an
	XCHG
	LXI H,3-.41
	DAD SP
	MOV M,E
	LDA cpu_
	MOV L,A
	MVI	H,0
	LXI D,4
	XCHG
	CALL .ur
	XCHG
	LXI H,2-.41
	DAD SP
	MOV M,E
	LXI H,10-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,15
	CALL .an
	XCHG
	LXI H,1-.41
	DAD SP
	MOV M,E
	LXI H,10-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,4
	CALL .ur
	XCHG
	LXI H,0-.41
	DAD SP
	MOV M,E
	LXI H,0
	MOV A,L
	STA cpu_+11
	LXI H,3-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,9
	CALL .ug
	JNZ .43
	LXI H,2-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,9
	CALL .ug
	JNZ .43
	LXI H,1-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,9
	CALL .ug
	JNZ .43
	LXI H,0-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,9
	CALL .ug
	JZ .42
.43:
	RET
.42:
	LXI H,3-.41
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,4-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,10
	CALL .ml
	POP D
	DAD D
	XCHG
	LXI H,-1-.41
	DAD SP
	MOV M,E
	LXI H,1-.41
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,2-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,10
	CALL .ml
	POP D
	DAD D
	XCHG
	LXI H,-2-.41
	DAD SP
	MOV M,E
	LXI H,8-.41
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,7
	POP D
	CALL .eq
	JZ .44
	lda cpu_+12
	ora a
	JNZ .45
	LXI H,1
	XCHG
	LXI H,-2-.41
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	DAD D
	XCHG
	POP H
	MOV M,E
.45:
	LXI H,-2-.41
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,1-.41
	DAD SP
	MOV E,M
	MVI	D,0
	POP H
	CALL .uf
	JZ .46
	LXI H,-2-.41
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,1-.41
	DAD SP
	MOV E,M
	MVI	D,0
	POP H
	CALL .sb
	XCHG
	LXI H,-3-.41
	DAD SP
	MOV M,E
	LXI H,1
	MOV A,L
	STA cpu_+12
	JMP .47
.46:
	LXI H,-2-.41
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,1-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,100
	DAD D
	POP D
	XCHG
	CALL .sb
	XCHG
	LXI H,-3-.41
	DAD SP
	MOV M,E
	LXI H,0
	MOV A,L
	STA cpu_+12
.47:
	JMP .48
.44:
	LDA cpu_+12
	MOV L,A
	MVI	H,0
	PUSH H
	LXI H,0-.41
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,3-.41
	DAD SP
	MOV E,M
	MVI	D,0
	POP H
	DAD D
	POP D
	DAD D
	XCHG
	LXI H,-3-.41
	DAD SP
	MOV M,E
	LXI H,-3-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,99
	CALL .ug
	JZ .49
	LXI H,100
	XCHG
	LXI H,-3-.41
	DAD SP
	PUSH H
	MOV L,M
	mvi	h,0
	XCHG
	CALL .sb
	XCHG
	POP H
	MOV M,E
	LXI H,1
	MOV A,L
	STA cpu_+12
	JMP .50
.49:
	LXI H,0
	MOV A,L
	STA cpu_+12
.50:
.48:
	LXI H,-3-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,10
	CALL .um
	PUSH H
	LXI H,-1-.41
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,10
	CALL .ud
	DAD H
	DAD H
	DAD H
	DAD H
	POP D
	DAD D
	MOV A,L
	STA cpu_
	RET
.41 EQU -7
	PUBLIC op_math_
op_math_:	lxi d,.51
	call csave
	LXI H,8-.51
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,5
	CALL .ur
	XCHG
	LXI H,0-.51
	DAD SP
	MOV M,E
	LXI H,0-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,6
	POP D
	CALL .eq
	JZ .52
	LXI H,10-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_
	MOV L,A
	MVI	H,0
	PUSH H
	CALL op_cmp_
	POP D
	POP D
	RET
.52:
	lda cpu_+9
	ora a
	JZ .53
	LXI H,0-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,7
	POP D
	CALL .eq
	JNZ .54
	LXI H,0-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,3
	POP D
	CALL .eq
	JZ .53
.54:
	LXI H,10-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,2-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_bcd_m_
	POP D
	POP D
	RET
.53:
	LXI H,0-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,7
	POP D
	CALL .eq
	JZ .55
	LXI H,10-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,255
	POP D
	XCHG
	CALL .sb
	XCHG
	LXI H,10-.51
	DAD SP
	MOV M,E
	LXI H,3
	XCHG
	LXI H,0-.51
	DAD SP
	MOV M,E
.55:
	LXI H,0-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,3
	POP D
	CALL .eq
	JZ .56
	LDA cpu_+12
	MOV L,A
	MVI	H,0
	PUSH H
	LXI H,12-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	POP D
	DAD D
	XCHG
	LXI H,2-.51
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,2-.51
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,1-.51
	DAD SP
	MOV M,E
	LXI H,2-.51
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-256
	CALL .an
	PUSH H
	LXI H,0
	POP D
	CALL .ne
	MOV A,L
	STA cpu_+12
	LXI H,10-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_
	MOV L,A
	MVI	H,0
	POP D
	CALL .xr
	LXI D,128
	CALL .an
	JNZ .58
	LXI H,1-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_
	MOV L,A
	MVI	H,0
	POP D
	CALL .xr
	LXI D,128
	CALL .an
	JNZ .57
.58:
	LXI H,0
	JMP .59
.57:
	LXI H,1
.59:
	MOV A,L
	STA cpu_+8
	LXI H,1-.51
	DAD SP
	MOV E,M
	XCHG
	MOV A,L
	STA cpu_
	JMP .60
.56:
	LXI H,0-.51
	DAD SP
	mov a,m
	ora a
	JNZ .61
	LXI H,10-.51
	DAD SP
	MOV E,M
	MVI	D,0
	LDA cpu_
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA cpu_
	JMP .62
.61:
	LXI H,0-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,1
	POP D
	CALL .eq
	JZ .63
	LXI H,10-.51
	DAD SP
	MOV E,M
	MVI	D,0
	LDA cpu_
	MOV L,A
	mvi	h,0
	CALL .an
	MOV A,L
	STA cpu_
	JMP .64
.63:
	LXI H,0-.51
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,2
	POP D
	CALL .eq
	JZ .65
	LXI H,10-.51
	DAD SP
	MOV E,M
	MVI	D,0
	LDA cpu_
	MOV L,A
	mvi	h,0
	CALL .xr
	MOV A,L
	STA cpu_
.65:
.64:
.62:
.60:
	LDA cpu_
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .66
	LXI H,0
	JMP .67
.66:
	LXI H,1
.67:
	MOV A,L
	STA cpu_+7
	lda cpu_
	ora a
	JZ .68
	LXI H,0
	JMP .69
.68:
	LXI H,1
.69:
	MOV A,L
	STA cpu_+11
	RET
.51 EQU -4
	PUBLIC op_pop_p_
op_pop_p_:	lxi d,.70
	call csave
	LDA cpu_+3
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	MOV E,M
	XCHG
	MOV A,L
	STA cpu_+6
	LDA cpu_+6
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .71
	LXI H,0
	JMP .72
.71:
	LXI H,1
.72:
	MOV A,L
	STA cpu_+7
	LDA cpu_+6
	MOV L,A
	MVI	H,0
	LXI D,64
	CALL .an
	JNZ .73
	LXI H,0
	JMP .74
.73:
	LXI H,1
.74:
	MOV A,L
	STA cpu_+8
	LDA cpu_+6
	MOV L,A
	MVI	H,0
	LXI D,8
	CALL .an
	JNZ .75
	LXI H,0
	JMP .76
.75:
	LXI H,1
.76:
	MOV A,L
	STA cpu_+9
	LDA cpu_+6
	MOV L,A
	MVI	H,0
	LXI D,4
	CALL .an
	JNZ .77
	LXI H,0
	JMP .78
.77:
	LXI H,1
.78:
	MOV A,L
	STA cpu_+10
	LDA cpu_+6
	MOV L,A
	MVI	H,0
	LXI D,2
	CALL .an
	JNZ .79
	LXI H,0
	JMP .80
.79:
	LXI H,1
.80:
	MOV A,L
	STA cpu_+11
	LDA cpu_+6
	MOV L,A
	MVI	H,0
	LXI D,1
	CALL .an
	MOV A,L
	STA cpu_+12
	RET
.70 EQU 0
	PUBLIC op_php_
op_php_:	lxi d,.81
	call csave
	LXI H,48
	MOV A,L
	STA cpu_+6
	lda cpu_+7
	ora a
	JZ .82
	LXI H,128
	XCHG
	LDA cpu_+6
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA cpu_+6
.82:
	lda cpu_+8
	ora a
	JZ .83
	LXI H,64
	XCHG
	LDA cpu_+6
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA cpu_+6
.83:
	lda cpu_+9
	ora a
	JZ .84
	LXI H,8
	XCHG
	LDA cpu_+6
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA cpu_+6
.84:
	lda cpu_+10
	ora a
	JZ .85
	LXI H,4
	XCHG
	LDA cpu_+6
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA cpu_+6
.85:
	lda cpu_+11
	ora a
	JZ .86
	LXI H,2
	XCHG
	LDA cpu_+6
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA cpu_+6
.86:
	lda cpu_+12
	ora a
	JZ .87
	LXI H,1
	XCHG
	LDA cpu_+6
	MOV L,A
	mvi	h,0
	CALL .or
	MOV A,L
	STA cpu_+6
.87:
	LDA cpu_+6
	MOV L,A
	PUSH H
	LDA cpu_+3
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+3
	INX H
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	POP D
	MOV M,E
	RET
.81 EQU 0
	PUBLIC emulate_
emulate_:	lxi d,.88
	call csave
.89:
	lda g_State_
	ora a
	JZ .91
	LDA g_State_
	MOV L,A
	MVI	H,0
	LXI D,2
	CALL .an
	JZ .92
	LXI H,-3
	XCHG
	LDA g_State_
	MOV L,A
	mvi	h,0
	CALL .an
	MOV A,L
	STA g_State_
	JMP .90
.92:
	LDA g_State_
	MOV L,A
	MVI	H,0
	LXI D,4
	CALL .an
	JZ .93
	LXI H,-5
	XCHG
	LDA g_State_
	MOV L,A
	mvi	h,0
	CALL .an
	MOV A,L
	STA g_State_
	LXI H,-4
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	XCHG
	SHLD cpu_+4
	JMP .89
.93:
.91:
	LHLD cpu_+4
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	LXI H,3-.88
	DAD SP
	MOV M,E
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	XCHG
	JMP .94
.96:
	LHLD cpu_+4
	INX H
	INX H
	PUSH H
	LDA cpu_+3
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	POP D
	MOV M,E
	INX H
	MOV M,D
	LDA cpu_+3
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+3
	INX H
	CALL op_php_
	LXI H,1
	MOV A,L
	STA cpu_+10
	LXI H,-2
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	XCHG
	SHLD cpu_+4
	JMP .89
.97:
.98:
.99:
.100:
.101:
.102:
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	POP H
	DAD D
	XCHG
	LXI H,2-.88
	DAD SP
	MOV M,E
	LXI H,2-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.103:
.104:
.105:
.106:
.107:
.108:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.109:
.110:
.111:
.112:
.113:
.114:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.115:
.116:
.117:
.118:
.119:
.120:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.121:
.122:
.123:
.124:
.125:
.126:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	LXI H,2-.88
	DAD SP
	MOV M,E
	LXI H,2-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.127:
.128:
.129:
.130:
.131:
.132:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	MVI	H,0
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.133:
.134:
.135:
.136:
.137:
.138:
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	POP H
	DAD D
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.139:
.140:
.141:
.142:
.143:
.144:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_math_
	POP D
	POP D
	JMP .95
.145:
.146:
.147:
.148:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .149
.150:
.151:
.152:
.153:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .149
.154:
.155:
.156:
.157:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .149
.158:
.159:
.160:
.161:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.149:
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	XCHG
	LXI H,-2-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,-2-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_rotat_
	POP D
	POP D
	PUSH H
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	POP D
	MOV M,E
	JMP .95
.162:
	CALL op_php_
	JMP .95
.163:
	CALL m_hook_
	XCHG
	LXI H,3-.88
	DAD SP
	MOV M,E
	JMP .164
.165:
	lda cpu_+7
	ora a
	JZ .166
	JMP .95
.167:
	lda cpu_+7
	ora a
	JNZ .166
	JMP .95
.168:
	lda cpu_+8
	ora a
	JZ .166
	JMP .95
.169:
	lda cpu_+8
	ora a
	JNZ .166
	JMP .95
.170:
	lda cpu_+12
	ora a
	JZ .166
	JMP .95
.171:
	lda cpu_+12
	ora a
	JNZ .166
	JMP .95
.172:
	lda cpu_+11
	ora a
	JZ .166
	JMP .95
.173:
	lda cpu_+11
	ora a
	JZ .95
.166:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .xr
	INX H
	INX H
	LXI D,-128
	DAD D
	XCHG
	LHLD cpu_+4
	DAD D
	SHLD cpu_+4
	JMP .89
.174:
	LXI H,0
	MOV A,L
	STA cpu_+12
	JMP .95
.175:
	LHLD cpu_+4
	INX H
	INX H
	PUSH H
	LDA cpu_+3
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	POP D
	MOV M,E
	INX H
	MOV M,D
	LDA cpu_+3
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+3
	INX H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	XCHG
	SHLD cpu_+4
	JMP .89
.176:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_bit_
	POP D
	JMP .95
.177:
	CALL op_pop_p_
	JMP .95
.178:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_bit_
	POP D
	JMP .95
.179:
	LXI H,1
	MOV A,L
	STA cpu_+12
	JMP .95
.180:
	CALL op_pop_p_
	LDA cpu_+3
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	MOV E,M
	MVI	D,0
	XCHG
	SHLD cpu_+4
	LDA cpu_+3
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	MOV E,M
	MVI	D,0
	LXI H,8
	CALL .ls
	XCHG
	LHLD cpu_+4
	CALL .or
	SHLD cpu_+4
	JMP .89
.181:
	LDA cpu_
	MOV L,A
	PUSH H
	LDA cpu_+3
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+3
	INX H
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	POP D
	MOV M,E
	JMP .95
.182:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	XCHG
	SHLD cpu_+4
	JMP .89
.183:
	LXI H,0
	MOV A,L
	STA cpu_+10
	JMP .95
.184:
.164:
	LDA cpu_+3
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	MOV E,M
	MVI	D,0
	XCHG
	SHLD cpu_+4
	LDA cpu_+3
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	MOV E,M
	MVI	D,0
	LXI H,8
	CALL .ls
	XCHG
	LHLD cpu_+4
	CALL .or
	INX H
	SHLD cpu_+4
	JMP .89
.185:
	LDA cpu_+3
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+3
	MVI	H,0
	LXI D,m_0000_+256
	DAD D
	MOV E,M
	XCHG
	MOV A,L
	STA cpu_
	LDA cpu_
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .186
	LXI H,0
	JMP .187
.186:
	LXI H,1
.187:
	MOV A,L
	STA cpu_+7
	lda cpu_
	ora a
	JZ .188
	LXI H,0
	JMP .189
.188:
	LXI H,1
.189:
	MOV A,L
	STA cpu_+11
	JMP .95
.190:
.191:
.192:
.193:
	LDA cpu_
	MOV L,A
	MVI	H,0
	PUSH H
	LXI H,5-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	CALL op_rotat_
	POP D
	POP D
	MOV A,L
	STA cpu_
	JMP .95
.194:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	XCHG
	SHLD cpu_+4
	JMP .89
.195:
	LXI H,1
	MOV A,L
	STA cpu_+10
	JMP .95
.196:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	MVI	H,0
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .197
.198:
.199:
.200:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .197
.201:
.202:
.203:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .197
.204:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .197
.205:
.206:
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	POP H
	DAD D
	MVI	H,0
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .197
.207:
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	POP H
	DAD D
	MVI	H,0
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .197
.208:
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	POP H
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .197
.209:
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	POP H
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.197:
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,1
	CALL .an
	JZ .210
	LDA cpu_
	MOV L,A
	MVI	H,0
	JMP .211
.210:
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,2
	CALL .an
	JZ .212
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	JMP .213
.212:
	LDA cpu_+2
	MOV L,A
	MVI	H,0
.213:
.211:
	PUSH H
	LXI H,2-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	POP D
	MOV M,E
	LXI H,-12270
	XCHG
	LXI H,0-.88
	DAD SP
	MOV A,M
	INX H
	MOV H,M
	MOV L,A
	CALL .eq
	JZ .214
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL m_store_
	POP D
.214:
	JMP .95
.215:
	LDA cpu_+2
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+2
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .216
	LXI H,0
	JMP .217
.216:
	LXI H,1
.217:
	MOV A,L
	STA cpu_+7
	lda cpu_+2
	ora a
	JZ .218
	LXI H,0
	JMP .219
.218:
	LXI H,1
.219:
	MOV A,L
	STA cpu_+11
	JMP .95
.220:
	LDA cpu_+1
	MOV L,A
	MOV A,L
	STA cpu_
	LDA cpu_
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .221
	LXI H,0
	JMP .222
.221:
	LXI H,1
.222:
	MOV A,L
	STA cpu_+7
	lda cpu_
	ora a
	JZ .223
	LXI H,0
	JMP .224
.223:
	LXI H,1
.224:
	MOV A,L
	STA cpu_+11
	JMP .95
.225:
	LDA cpu_+2
	MOV L,A
	MOV A,L
	STA cpu_
	LDA cpu_
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .226
	LXI H,0
	JMP .227
.226:
	LXI H,1
.227:
	MOV A,L
	STA cpu_+7
	lda cpu_
	ora a
	JZ .228
	LXI H,0
	JMP .229
.228:
	LXI H,1
.229:
	MOV A,L
	STA cpu_+11
	JMP .95
.230:
	LDA cpu_+1
	MOV L,A
	MOV A,L
	STA cpu_+3
	JMP .95
.231:
.232:
.233:
	LHLD cpu_+4
	INX H
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .234
.235:
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	POP H
	DAD D
	MVI	H,0
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .234
.236:
.237:
.238:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .239
.240:
.241:
.242:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .234
.243:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .234
.244:
.245:
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	POP H
	DAD D
	MVI	H,0
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .239
.246:
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	POP H
	DAD D
	MVI	H,0
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .239
.247:
.248:
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	POP H
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .234
.249:
.250:
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	POP H
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.234:
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-12272
	CALL .uf
	JZ .251
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	LXI H,-12270
	CALL .ue
	JZ .251
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL m_load_
	POP D
	PUSH H
	LXI H,2-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	POP D
	MOV M,E
.251:
.239:
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	LXI H,2-.88
	DAD SP
	MOV M,E
	LXI H,2-.88
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .an
	JNZ .252
	LXI H,0
	JMP .253
.252:
	LXI H,1
.253:
	MOV A,L
	STA cpu_+7
	LXI H,2-.88
	DAD SP
	mov a,m
	ora a
	JZ .254
	LXI H,0
	JMP .255
.254:
	LXI H,1
.255:
	MOV A,L
	STA cpu_+11
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,1
	CALL .an
	JZ .256
	LXI H,2-.88
	DAD SP
	MOV E,M
	XCHG
	MOV A,L
	STA cpu_
	JMP .257
.256:
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,2
	CALL .an
	JZ .258
	LXI H,2-.88
	DAD SP
	MOV E,M
	XCHG
	MOV A,L
	STA cpu_+1
	JMP .259
.258:
	LXI H,2-.88
	DAD SP
	MOV E,M
	XCHG
	MOV A,L
	STA cpu_+2
.259:
.257:
	JMP .95
.260:
	LDA cpu_
	MOV L,A
	MOV A,L
	STA cpu_+2
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .261
	LXI H,0
	JMP .262
.261:
	LXI H,1
.262:
	MOV A,L
	STA cpu_+7
	lda cpu_+2
	ora a
	JZ .263
	LXI H,0
	JMP .264
.263:
	LXI H,1
.264:
	MOV A,L
	STA cpu_+11
	JMP .95
.265:
	LDA cpu_
	MOV L,A
	MOV A,L
	STA cpu_+1
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .266
	LXI H,0
	JMP .267
.266:
	LXI H,1
.267:
	MOV A,L
	STA cpu_+7
	lda cpu_+1
	ora a
	JZ .268
	LXI H,0
	JMP .269
.268:
	LXI H,1
.269:
	MOV A,L
	STA cpu_+11
	JMP .95
.270:
	LXI H,0
	MOV A,L
	STA cpu_+8
	JMP .95
.271:
	LDA cpu_+3
	MOV L,A
	MOV A,L
	STA cpu_+1
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .272
	LXI H,0
	JMP .273
.272:
	LXI H,1
.273:
	MOV A,L
	STA cpu_+7
	lda cpu_+1
	ora a
	JZ .274
	LXI H,0
	JMP .275
.274:
	LXI H,1
.275:
	MOV A,L
	STA cpu_+11
	JMP .95
.276:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	CALL op_cmp_
	POP D
	POP D
	JMP .95
.277:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	CALL op_cmp_
	POP D
	POP D
	JMP .95
.278:
.279:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .280
.281:
.282:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .280
.283:
.284:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	MVI	H,0
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	JMP .280
.285:
.286:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	POP D
	DAD D
	XCHG
	LXI H,0-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
.280:
	LXI H,0-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	XCHG
	LXI H,-2-.88
	DAD SP
	MOV M,E
	INX H
	MOV M,D
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,230
	CALL .uf
	JZ .287
	LXI H,-2-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	PUSH H
	MOV L,M
	INX H
	XCHG
	POP H
	MOV M,E
	JMP .288
.287:
	LXI H,-2-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	PUSH H
	MOV L,M
	DCX H
	XCHG
	POP H
	MOV M,E
.288:
	LXI H,-2-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	MOV E,M
	MVI	D,0
	LXI H,128
	CALL .an
	JNZ .289
	LXI H,0
	JMP .290
.289:
	LXI H,1
.290:
	MOV A,L
	STA cpu_+7
	LXI H,-2-.88
	DAD SP
	MOV E,M
	INX H
	MOV D,M
	XCHG
	mov a,m
	ora a
	JZ .291
	LXI H,0
	JMP .292
.291:
	LXI H,1
.292:
	MOV A,L
	STA cpu_+11
	JMP .95
.293:
	LDA cpu_+2
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+2
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .294
	LXI H,0
	JMP .295
.294:
	LXI H,1
.295:
	MOV A,L
	STA cpu_+7
	lda cpu_+2
	ora a
	JZ .296
	LXI H,0
	JMP .297
.296:
	LXI H,1
.297:
	MOV A,L
	STA cpu_+11
	JMP .95
.298:
	LDA cpu_+1
	MOV L,A
	DCX H
	MOV A,L
	STA cpu_+1
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .299
	LXI H,0
	JMP .300
.299:
	LXI H,1
.300:
	MOV A,L
	STA cpu_+7
	lda cpu_+1
	ora a
	JZ .301
	LXI H,0
	JMP .302
.301:
	LXI H,1
.302:
	MOV A,L
	STA cpu_+11
	JMP .95
.303:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+2
	MOV L,A
	MVI	H,0
	PUSH H
	CALL op_cmp_
	POP D
	POP D
	JMP .95
.304:
	LXI H,0
	MOV A,L
	STA cpu_+9
	JMP .95
.305:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	CALL op_cmp_
	POP D
	POP D
	JMP .95
.306:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	CALL op_cmp_
	POP D
	POP D
	JMP .95
.307:
	LDA cpu_+1
	MOV L,A
	INX H
	MOV A,L
	STA cpu_+1
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	LXI D,128
	CALL .an
	JNZ .308
	LXI H,0
	JMP .309
.308:
	LXI H,1
.309:
	MOV A,L
	STA cpu_+7
	lda cpu_+1
	ora a
	JZ .310
	LXI H,0
	JMP .311
.310:
	LXI H,1
.311:
	MOV A,L
	STA cpu_+11
	JMP .95
.312:
	JMP .95
.313:
	LHLD cpu_+4
	INX H
	PUSH H
	CALL get_mem_
	POP D
	MOV E,M
	INX H
	MOV D,M
	PUSH D
	CALL get_mem_
	POP D
	MOV E,M
	MVI	D,0
	PUSH D
	LDA cpu_+1
	MOV L,A
	MVI	H,0
	PUSH H
	CALL op_cmp_
	POP D
	POP D
	JMP .95
.314:
	LXI H,1
	MOV A,L
	STA cpu_+9
	JMP .95
.315:
	CALL m_halt_
	JMP .316
.317:
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	PUSH D
	LXI H,.10+0
	PUSH H
	CALL m_hard_e_
	POP D
	POP D
	JMP .95
.94:
	XCHG
	LXI H,-256
	DAD D
	JC .317
	LXI H,.318
	DAD D
	DAD D
	MOV E,M
	INX H
	MOV D,M
	XCHG
	PCHL
.318:	DW .96
	DW .97
	DW .317
	DW .317
	DW .317
	DW .103
	DW .145
	DW .317
	DW .162
	DW .109
	DW .193
	DW .317
	DW .317
	DW .115
	DW .150
	DW .163
	DW .165
	DW .121
	DW .317
	DW .317
	DW .317
	DW .127
	DW .154
	DW .317
	DW .174
	DW .133
	DW .317
	DW .317
	DW .317
	DW .139
	DW .158
	DW .317
	DW .175
	DW .98
	DW .317
	DW .317
	DW .176
	DW .104
	DW .146
	DW .317
	DW .177
	DW .110
	DW .192
	DW .317
	DW .178
	DW .116
	DW .151
	DW .317
	DW .167
	DW .122
	DW .317
	DW .317
	DW .317
	DW .128
	DW .155
	DW .317
	DW .179
	DW .134
	DW .317
	DW .317
	DW .317
	DW .140
	DW .159
	DW .317
	DW .180
	DW .99
	DW .317
	DW .317
	DW .317
	DW .105
	DW .147
	DW .317
	DW .181
	DW .111
	DW .191
	DW .317
	DW .182
	DW .117
	DW .152
	DW .317
	DW .168
	DW .123
	DW .317
	DW .317
	DW .317
	DW .129
	DW .156
	DW .317
	DW .183
	DW .135
	DW .317
	DW .317
	DW .317
	DW .141
	DW .160
	DW .317
	DW .184
	DW .100
	DW .317
	DW .317
	DW .317
	DW .106
	DW .148
	DW .317
	DW .185
	DW .112
	DW .190
	DW .317
	DW .194
	DW .118
	DW .153
	DW .317
	DW .169
	DW .124
	DW .317
	DW .317
	DW .317
	DW .130
	DW .157
	DW .317
	DW .195
	DW .136
	DW .317
	DW .317
	DW .317
	DW .142
	DW .161
	DW .317
	DW .317
	DW .196
	DW .317
	DW .317
	DW .198
	DW .199
	DW .200
	DW .317
	DW .215
	DW .317
	DW .220
	DW .317
	DW .201
	DW .202
	DW .203
	DW .317
	DW .170
	DW .204
	DW .317
	DW .317
	DW .205
	DW .206
	DW .207
	DW .317
	DW .225
	DW .208
	DW .230
	DW .317
	DW .317
	DW .209
	DW .317
	DW .317
	DW .231
	DW .235
	DW .232
	DW .317
	DW .236
	DW .237
	DW .238
	DW .317
	DW .260
	DW .233
	DW .265
	DW .317
	DW .240
	DW .241
	DW .242
	DW .317
	DW .171
	DW .243
	DW .317
	DW .317
	DW .244
	DW .245
	DW .246
	DW .317
	DW .270
	DW .247
	DW .271
	DW .317
	DW .249
	DW .250
	DW .248
	DW .317
	DW .276
	DW .101
	DW .317
	DW .317
	DW .277
	DW .107
	DW .278
	DW .317
	DW .293
	DW .113
	DW .298
	DW .317
	DW .303
	DW .119
	DW .281
	DW .317
	DW .172
	DW .125
	DW .317
	DW .317
	DW .317
	DW .131
	DW .283
	DW .317
	DW .304
	DW .137
	DW .317
	DW .317
	DW .317
	DW .143
	DW .285
	DW .317
	DW .305
	DW .102
	DW .317
	DW .317
	DW .306
	DW .108
	DW .279
	DW .317
	DW .307
	DW .114
	DW .312
	DW .317
	DW .313
	DW .120
	DW .282
	DW .317
	DW .173
	DW .126
	DW .317
	DW .317
	DW .317
	DW .132
	DW .284
	DW .317
	DW .314
	DW .138
	DW .317
	DW .317
	DW .317
	DW .144
	DW .286
	DW .315
.95:
	LXI H,3-.88
	DAD SP
	MOV E,M
	MVI	D,0
	LXI H,ins_len__
	DAD D
	MOV E,M
	MVI	D,0
	LHLD cpu_+4
	DAD D
	SHLD cpu_+4
	JMP .89
.90:
.316:
	RET
.88 EQU -6
.10:
	DB 117,110,107,110,111,119,110,32,109,111,115,54,53,48,50
	DB 32,111,112,99,111,100,101,32,37,48,50,120,10,0
	extrn	exit_
	extrn	printf_
	extrn	m_hard_e_
	extrn	m_store_
	extrn	m_load_
	extrn	m_hook_
	extrn	m_halt_
	extrn	m_ff00_
	extrn	m_e000_
	extrn	m_d000_
	extrn	.or
	extrn	.xr
	extrn	.an
	extrn	.eq
	extrn	.ne
	extrn	.ul
	extrn	.ue
	extrn	.ug
	extrn	.uf
	extrn	.ls
	extrn	.ur
	extrn	.sb
	extrn	.ml
	extrn	.ud
	extrn	.um
	END
