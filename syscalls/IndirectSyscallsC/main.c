#include <windows.h>
#include <stdio.h>
#include <stdint.h>

// --- Globals for ASM ---
// These must be defined here to be accessible by the linker for assembly.asm
uint32_t wNtAllocateVirtualMemory = 0;
uintptr_t pNtAllocateVirtualMemory = 0;

uint32_t wNtProtectVirtualMemory = 0;
uintptr_t pNtProtectVirtualMemory = 0;

uint32_t wNtWriteVirtualMemory = 0;
uintptr_t pNtWriteVirtualMemory = 0;

uint32_t wNtCreateThreadEx = 0;
uintptr_t pNtCreateThreadEx = 0;

// --- ASM Prototypes ---
// Ensure these names match the PROC names in your .asm file
extern NTSTATUS CustomAllocateVirtualMemory(HANDLE, PVOID*, ULONG_PTR, PSIZE_T, ULONG, ULONG);
extern NTSTATUS CustomProtectVirtualMemory(HANDLE, PVOID*, PSIZE_T, ULONG, PULONG);
extern NTSTATUS CustomWriteVirtualMemory(HANDLE, PVOID, PVOID, SIZE_T, PSIZE_T);
extern NTSTATUS CustomCreateThreadEx(PHANDLE, ACCESS_MASK, PVOID, HANDLE, PVOID, PVOID, ULONG, SIZE_T, SIZE_T, SIZE_T, PVOID);

// --- Resolver ---
BOOL ResolveIndirect(const char* functionName, uint32_t* pSsn, uintptr_t* pJumpAddr) {
    HMODULE hNtdll = GetModuleHandleA("ntdll.dll");
    if (!hNtdll) return FALSE;

    uint8_t* funcAddr = (uint8_t*)GetProcAddress(hNtdll, functionName);
    if (!funcAddr) return FALSE;

    // Standard SSN extraction (the value after 'mov eax, SSN')
    // Opcode for 'mov eax, [value]' is B8, value is at offset +4
    *pSsn = *(uint32_t*)(funcAddr + 4);

    // Scan for syscall; ret (0x0F 0x05) to use as the jump target
    for (int i = 0; i < 32; i++) {
        if (funcAddr[i] == 0x0F && funcAddr[i + 1] == 0x05) {
            *pJumpAddr = (uintptr_t)(funcAddr + i);
            return TRUE;
        }
    }
    return FALSE;
}

int main() {
#ifdef _DEBUG
    AllocConsole();
    FILE* fp;
    freopen_s(&fp, "CONOUT$", "w", stdout);
    printf("[*] DEBUG MODE: Console Allocated\n");
#endif

    // Resolving all functions defined in the ASM
    if (!ResolveIndirect("NtAllocateVirtualMemory", &wNtAllocateVirtualMemory, &pNtAllocateVirtualMemory) ||
        !ResolveIndirect("NtProtectVirtualMemory", &wNtProtectVirtualMemory, &pNtProtectVirtualMemory) ||
        !ResolveIndirect("NtWriteVirtualMemory", &wNtWriteVirtualMemory, &pNtWriteVirtualMemory) ||
        !ResolveIndirect("NtCreateThreadEx", &wNtCreateThreadEx, &pNtCreateThreadEx)) {
#ifdef _DEBUG
        printf("[-] Failed to resolve syscalls.\n");
        system("pause");
#endif
        return 1;
    }

#ifdef _DEBUG
    printf("[+] Indirect Syscalls Resolved Successfully.\n");
    printf("[*] NtAllocate SSN: 0x%04X | Jmp: 0x%p\n", wNtAllocateVirtualMemory, (void*)pNtAllocateVirtualMemory);
    printf("[*] NtProtect  SSN: 0x%04X | Jmp: 0x%p\n", wNtProtectVirtualMemory, (void*)pNtProtectVirtualMemory);
    printf("[*] NtWrite    SSN: 0x%04X | Jmp: 0x%p\n", wNtWriteVirtualMemory, (void*)pNtWriteVirtualMemory);
    printf("[*] NtCreate   SSN: 0x%04X | Jmp: 0x%p\n", wNtCreateThreadEx, (void*)pNtCreateThreadEx);

    printf("\n[*] Testing logic: Attempting to allocate 4096 bytes...\n");

    PVOID baseAddress = NULL;
    SIZE_T regionSize = 4096;
    NTSTATUS status = CustomAllocateVirtualMemory(GetCurrentProcess(), &baseAddress, 0, &regionSize, MEM_COMMIT | MEM_RESERVE, PAGE_READWRITE);

    if (status == 0) { // STATUS_SUCCESS
        printf("[+] Success! Memory allocated at: 0x%p\n", baseAddress);
    }
    else {
        printf("[-] Failed. NTSTATUS: 0x%08X\n", status);
    }

    printf("\n[+] Tester finished. Press any key to exit.\n");
    system("pause");
#endif

    return 0;
}