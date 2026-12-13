; assembly.asm (x64)
EXTERN pNtdllRetGadget : QWORD

.CODE

SpoofCall PROC
    ; 1. Standard Prologue: Save the caller's frame pointer
    push rbp
    mov rbp, rsp
    
    ; 2. Align stack and create shadow space
    ; sub 30h (48 bytes) = 32 shadow + 8 for alignment + 8 for return address slot
    sub rsp, 30h 
    
    ; 3. Setup the Mask: Place the ntdll gadget as the fake return address
    mov rax, pNtdllRetGadget
    mov [rsp + 30h], rax    
    
    ; 4. Shift Arguments
    mov rax, rcx            ; Target Function into RAX
    mov rcx, rdx            ; Arg 1 -> RCX
    mov rdx, r8             ; Arg 2 -> RDX
    mov r8, r9              ; Arg 3 -> R8
    
    ; 5. Recover Arg 4 (MB_OK) using RBP
    ; [rbp] = saved rbp
    ; [rbp + 8] = real return address to main.c
    ; [rbp + 10h...] = Shadow space of SpoofCall
    ; The 5th parameter passed to SpoofCall is at [rbp + 30h]
    mov r9, [rbp + 30h]     
    
    ; 6. Perform the call
    call rax                
    
    ; 7. Epilogue: Use the frame pointer to reset the stack exactly as it was
    mov rsp, rbp
    pop rbp
    ret
SpoofCall ENDP

END