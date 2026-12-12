; assembly.asm (x64)

EXTERN wNtAllocateVirtualMemory : DWORD
EXTERN pNtAllocateVirtualMemory : QWORD
EXTERN wNtProtectVirtualMemory : DWORD
EXTERN pNtProtectVirtualMemory : QWORD
EXTERN wNtWriteVirtualMemory : DWORD
EXTERN pNtWriteVirtualMemory : QWORD
EXTERN wNtCreateThreadEx : DWORD
EXTERN pNtCreateThreadEx : QWORD

.CODE

CustomAllocateVirtualMemory PROC
    mov r10, rcx
    mov eax, wNtAllocateVirtualMemory
    jmp QWORD PTR [pNtAllocateVirtualMemory]
CustomAllocateVirtualMemory ENDP

CustomProtectVirtualMemory PROC
    mov r10, rcx
    mov eax, wNtProtectVirtualMemory
    jmp QWORD PTR [pNtProtectVirtualMemory]
CustomProtectVirtualMemory ENDP

CustomWriteVirtualMemory PROC
    mov r10, rcx
    mov eax, wNtWriteVirtualMemory
    jmp QWORD PTR [pNtWriteVirtualMemory]
CustomWriteVirtualMemory ENDP

CustomCreateThreadEx PROC
    mov r10, rcx
    mov eax, wNtCreateThreadEx
    jmp QWORD PTR [pNtCreateThreadEx]
CustomCreateThreadEx ENDP

END