; assembly.asm (x64) - Direct Syscall Version

; We only need the SSNs (DWORDs) for direct syscalls
EXTERN wNtAllocateVirtualMemory : DWORD
EXTERN wNtProtectVirtualMemory : DWORD
EXTERN wNtWriteVirtualMemory : DWORD
EXTERN wNtCreateThreadEx : DWORD

.CODE

CustomAllocateVirtualMemory PROC
    mov r10, rcx
    mov eax, wNtAllocateVirtualMemory
    syscall
    ret
CustomAllocateVirtualMemory ENDP

CustomProtectVirtualMemory PROC
    mov r10, rcx
    mov eax, wNtProtectVirtualMemory
    syscall
    ret
CustomProtectVirtualMemory ENDP

CustomWriteVirtualMemory PROC
    mov r10, rcx
    mov eax, wNtWriteVirtualMemory
    syscall
    ret
CustomWriteVirtualMemory ENDP

CustomCreateThreadEx PROC
    mov r10, rcx
    mov eax, wNtCreateThreadEx
    syscall
    ret
CustomCreateThreadEx ENDP

END