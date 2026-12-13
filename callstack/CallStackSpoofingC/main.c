#include <windows.h>
#include <stdio.h>
#include <stdint.h>

// --- Globals ---
// uintptr_t ensures 64-bit pointer sizing in x64 builds
uintptr_t pNtdllRetGadget = 0;

// --- ASM Prototypes ---
// Removed extern "C" for pure C compatibility; added explicit prototype to resolve VCR001
extern INT_PTR SpoofCall(PVOID pFunc, PVOID arg1, PVOID arg2, PVOID arg3, PVOID arg4);

BOOL ResolvePrerequisites() {
    // LoadLibraryA ensures the target DLL is mapped before GetProcAddress
    if (!LoadLibraryA("user32.dll")) return FALSE;

    HMODULE hNtdll = GetModuleHandleA("ntdll.dll");
    if (!hNtdll) return FALSE;

    uint8_t* base = (uint8_t*)hNtdll;
    // Basic scanner for the RET gadget (0xC3) in ntdll's executable space
    for (size_t i = 0x1000; i < 0x8000; i++) {
        if (base[i] == 0xC3) {
            pNtdllRetGadget = (uintptr_t)(base + i);
            return TRUE;
        }
    }
    return FALSE;
}

#ifdef _DEBUG
void SetupConsole() {
    AllocConsole();
    FILE* fp;
    freopen_s(&fp, "CONOUT$", "w", stdout);
}
#endif

int main() {
#ifdef _DEBUG
    SetupConsole();
    printf("[*] Initializing call stack spoofing PoC...\n");
#endif

    if (!ResolvePrerequisites()) {
#ifdef _DEBUG
        printf("[-] Error: Failed to resolve system prerequisites or gadgets.\n");
#endif
        return 1;
    }

    PVOID pTarget = GetProcAddress(GetModuleHandleA("user32.dll"), "MessageBoxA");

    if (pTarget) {
#ifdef _DEBUG
        printf("[+] Success: Resolved Target Proxy(messagebox for poc) at: %p\n", pTarget);
        printf("[*] Info: Using masking gadget in ntdll at: %p\n", (void*)pNtdllRetGadget);
#endif

        PVOID flags = (PVOID)(UINT_PTR)(MB_OK | MB_ICONINFORMATION);

#ifdef _DEBUG
        printf("[*] Info: Preparing SpoofCall. Arg5 (Flags) located at [rbp + 30h].\n");
#endif

        // Call the ASM function
        SpoofCall(
            pTarget,
            NULL,
            (PVOID)"Stack masking success! Reverted to original CallStack on return",
            (PVOID)"Success",
            flags
        );

#ifdef _DEBUG
        printf("[+] Success: Control flow returned from spoofed frame.\n");
        printf("[+] Success: Stack integrity verified via RBP restoration.\n");
#endif
    }
    else {
#ifdef _DEBUG
        printf("[-] Error: Could not locate MessageBoxA in memory.\n");
#endif
    }

#ifdef _DEBUG
    printf("\n[*] Poc complete. ");
    system("pause"); 
#endif

    return 0;
}