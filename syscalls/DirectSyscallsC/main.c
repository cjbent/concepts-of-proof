#include <windows.h>
#include <stdio.h>
#include <stdint.h>

// --- Globals for ASM ---
// For direct syscalls, we only technically need the SSNs (wNt...)
uint32_t wNtAllocateVirtualMemory = 0;
uint32_t wNtProtectVirtualMemory = 0;
uint32_t wNtWriteVirtualMemory = 0;
uint32_t wNtCreateThreadEx = 0;

// Pointers kept for compatibility with previous structure, but unused in direct ASM
uintptr_t pNtAllocateVirtualMemory = 0;
uintptr_t pNtProtectVirtualMemory = 0;
uintptr_t pNtWriteVirtualMemory = 0;
uintptr_t pNtCreateThreadEx = 0;

// --- ASM Prototypes ---
extern NTSTATUS CustomAllocateVirtualMemory(HANDLE, PVOID*, ULONG_PTR, PSIZE_T, ULONG, ULONG);
extern NTSTATUS CustomProtectVirtualMemory(HANDLE, PVOID*, PSIZE_T, ULONG, PULONG);
extern NTSTATUS CustomWriteVirtualMemory(HANDLE, PVOID, PVOID, SIZE_T, PSIZE_T);
extern NTSTATUS CustomCreateThreadEx(PHANDLE, ACCESS_MASK, PVOID, HANDLE, PVOID, PVOID, ULONG, SIZE_T, SIZE_T, SIZE_T, PVOID);

// --- Resolver ---
BOOL ResolveDirect(const char* functionName, uint32_t* pSsn) {
    HMODULE hNtdll = GetModuleHandleA("ntdll.dll");
    if (!hNtdll) return FALSE;

    uint8_t* funcAddr = (uint8_t*)GetProcAddress(hNtdll, functionName);
    if (!funcAddr) return FALSE;

    // Standard SSN extraction (mov eax, SSN)
    // Opcode B8 is at offset 0, SSN starts at offset +4
    *pSsn = *(uint32_t*)(funcAddr + 4);

    return TRUE;
}

int main() {
#ifdef _DEBUG
    AllocConsole();
    FILE* fp;
    freopen_s(&fp, "CONOUT$", "w", stdout);
    printf("[*] DEBUG MODE: Console Allocated\n");
#endif

    // Resolving SSNs for Direct Syscalls
    if (!ResolveDirect("NtAllocateVirtualMemory", &wNtAllocateVirtualMemory) ||
        !ResolveDirect("NtProtectVirtualMemory", &wNtProtectVirtualMemory) ||
        !ResolveDirect("NtWriteVirtualMemory", &wNtWriteVirtualMemory) ||
        !ResolveDirect("NtCreateThreadEx", &wNtCreateThreadEx)) {
#ifdef _DEBUG
        printf("[-] Failed to resolve syscall SSNs.\n");
        system("pause");
#endif
        return 1;
    }

#ifdef _DEBUG
    printf("[+] Direct Syscalls Resolved Successfully.\n");
    printf("[*] NtAllocate SSN: 0x%04X | Execution: Direct Syscall\n", wNtAllocateVirtualMemory);
    printf("[*] NtProtect  SSN: 0x%04X | Execution: Direct Syscall\n", wNtProtectVirtualMemory);
    printf("[*] NtWrite    SSN: 0x%04X | Execution: Direct Syscall\n", wNtWriteVirtualMemory);
    printf("[*] NtCreate   SSN: 0x%04X | Execution: Direct Syscall\n", wNtCreateThreadEx);

    printf("\n[*] Testing logic: Attempting direct syscall allocation (4096 bytes)...\n");

    PVOID baseAddress = NULL;
    SIZE_T regionSize = 4096;
    NTSTATUS status = CustomAllocateVirtualMemory(GetCurrentProcess(), &baseAddress, 0, &regionSize, MEM_COMMIT | MEM_RESERVE, PAGE_READWRITE);

    if (status == 0) { // STATUS_SUCCESS
        printf("[+] Success! Memory allocated via direct syscall at: 0x%p\n", baseAddress);
    }
    else {
        printf("[-] Failed. NTSTATUS: 0x%08X\n", status);
    }

    printf("\n[+] Tester finished. Press any key to exit.\n");
    system("pause");
#endif

    return 0;
}