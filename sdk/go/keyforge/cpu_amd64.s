//go:build amd64 && (linux || windows)

#include "textflag.h"

// CPUID leaf 1 ECX bit 30 (RDRAND), leaf 7 EBX bit 18 (RDSEED).
TEXT ·cpuFlags(SB),NOSPLIT,$0-4
 XORL AX, AX
 CPUID
 MOVL AX, R8
 XORL R9, R9
 CMPL R8, $1
 JB done
 MOVL $1, AX
 CPUID
 BTL $30, CX
 JNC leaf7
 ORL $2, R9
leaf7:
 CMPL R8, $7
 JB done
 MOVL $7, AX
 XORL CX, CX
 CPUID
 BTL $18, BX
 JNC done
 ORL $1, R9
done:
 MOVL R9, ret+0(FP)
 RET

TEXT ·rdseedWord(SB),NOSPLIT,$0-9
 // RDSEED RAX; encoded explicitly for the Go assembler.
 BYTE $0x48; BYTE $0x0f; BYTE $0xc7; BYTE $0xf8
 MOVQ AX, value+0(FP)
 SETCS ok+8(FP)
 RET

TEXT ·rdrandWord(SB),NOSPLIT,$0-9
 RDRANDQ AX
 MOVQ AX, value+0(FP)
 SETCS ok+8(FP)
 RET
