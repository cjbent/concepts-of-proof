BITS 64
GLOBAL main

section .text
main:
    push    rbx
    push    rsi
    push    rdi
    push    r12
    push    r13
    push    r14
    sub     rsp, 0x28

    ; 1. Walk PEB -> Ldr -> InMemoryOrderModuleList for kernel32.dll
    mov     rax, [gs:0x60]          ; PEB
    mov     rax, [rax + 0x18]         ; PEB_LDR_DATA
    lea     r12, [rax + 0x20]         ; &InMemoryOrderModuleList head
    mov     rsi, [r12]                ; first Flink

mod_loop:
    cmp     rsi, r12                  ; wrapped back to list head?
    je      done

    ; BaseDllName (UNICODE_STRING) is at entry + 0x58 => rsi + 0x48
    mov     cx,  [rsi + 0x48]         ; BaseDllName.Length (bytes)
    mov     rdi, [rsi + 0x50]         ; BaseDllName.Buffer (PWSTR)
    test    rdi, rdi
    jz      next_mod

    ; "kernel32.dll" = 12 WCHARs = 24 bytes
    cmp     cx, 24
    jne     next_mod

    xor     r8d, r8d
wcmp_loop:
    cmp     r8d, 12
    je      found_mod
    lea     rdx, [rel szKernel32]
    movzx   eax, word [rdi + r8*2]
    cmp     al, 'A'
    jb      no_lower
    cmp     al, 'Z'
    ja      no_lower
    add     al, 0x20
no_lower:
    mov     dl,  [rdx + r8]
    cmp     al, dl
    jne     next_mod
    inc     r8d
    jmp     wcmp_loop

next_mod:
    mov     rsi, [rsi]
    jmp     mod_loop

found_mod:
    ; DllBase is at entry + 0x30 => rsi + 0x20
    mov     r12, [rsi + 0x20]

    ; 2. Parse Export Table of kernel32.dll
    mov     eax, [r12 + 0x3c]         ; e_lfanew
    add     rax, r12                  ; NT headers
    mov     ebx, [rax + 0x88]         ; Export Directory RVA
    test    ebx, ebx
    jz      done
    lea     r13, [r12 + rbx]          ; Export Directory VA

    ; Resolve CreateMutexA
    lea     rdi, [rel szCreateMutexA]
    call    resolve_export
    test    rax, rax
    jz      done

    ; 3. Call CreateMutexA(NULL, FALSE, "Global\\verification-mutex")
    xor     ecx, ecx                  ; lpMutexAttributes = NULL
    xor     edx, edx                  ; bInitialOwner = FALSE
    lea     r8,  [rel szMutexName]    ; lpName
    call    rax

done:
    add     rsp, 0x28
    pop     r14
    pop     r13
    pop     r12
    pop     rdi
    pop     rsi
    pop     rbx
    ret

; Helper: r12 = kernel32 DllBase, r13 = Export Dir VA, rdi = target ASCII name VA
; Returns resolved function VA in rax (or 0 if not found)
resolve_export:
    push    rsi
    push    r8
    push    r9
    sub     rsp, 0x20

    mov     ecx, [r13 + 0x18]         ; NumberOfNames
    mov     eax, [r13 + 0x20]         ; AddressOfNames RVA
    lea     r8,  [r12 + rax]          ; Name RVA array
    xor     r9d, r9d                  ; index = 0

re_find_loop:
    cmp     r9d, ecx
    jae     re_not_found
    mov     eax, [r8 + r9*4]
    lea     rsi, [r12 + rax]
    xor     edx, edx

re_cmp_loop:
    mov     al, [rsi + rdx]
    mov     ah, [rdi + rdx]
    cmp     al, ah
    jne     re_next_name
    test    al, al
    jz      re_found_name
    inc     edx
    jmp     re_cmp_loop

re_next_name:
    inc     r9d
    jmp     re_find_loop

re_found_name:
    mov     eax, [r13 + 0x24]         ; AddressOfNameOrdinals RVA
    lea     rax, [r12 + rax]
    movzx   edx, word [rax + r9*2]

    mov     eax, [r13 + 0x1c]         ; AddressOfFunctions RVA
    lea     rax, [r12 + rax]
    mov     eax, [rax + rdx*4]
    add     rax, r12
    jmp     re_exit

re_not_found:
    xor     eax, eax

re_exit:
    add     rsp, 0x20
    pop     r9
    pop     r8
    pop     rsi
    ret

szKernel32:     db "kernel32.dll", 0
szCreateMutexA: db "CreateMutexA", 0
szMutexName:    db "Global\verification-mutex", 0