#ifndef SED_H
#define SED_H

#include <Windows.h>
#include <stdio.h>

#define USE_XOR_ENCRYPTION TRUE
#define MAX_SCAN_SIZE 4096 // Safety limit to prevent over-scanning and crashes

#if USE_XOR_ENCRYPTION
// Note: In a production scenario, these strings would be obfuscated via a pre-build script
unsigned char xor_key[] = "YwAYwAonvsgH67BVloUdbNfIma912!!n67blUD";
size_t xor_key_size = 0;
#endif

typedef struct {
    uintptr_t FunctionAddress;
    uintptr_t ReturnAddress;
    __int64 functionSize;
    char* originalInstructions;
    BOOL IsJMPReturn;
} EncryptedFunctionList;

static EncryptedFunctionList* EncryptedFunctions = NULL;
static size_t num_EncryptedFunctions = 0;
static BOOL EncryptHandlerInitialized = FALSE;
static CRITICAL_SECTION cs;

#define CALL_FUNCTION_SAFE(ptr, args) ((void*(*)(va_list))(ptr))(args)

#pragma optimize("", off)
__declspec(dllexport) void* EndSED(void* returnValue)
{
    return returnValue;
}
#pragma optimize("", on)

#if USE_XOR_ENCRYPTION
void xor_encrypt(unsigned char* data, size_t data_len, unsigned char* key, size_t key_len)
{
    if (key_len == 0) return;
    for (size_t i = 0; i < data_len; i++)
    {
        data[i] ^= key[i % key_len];
    }
}

void xor_decrypt(unsigned char* data, size_t data_len, unsigned char* key, size_t key_len)
{
    if (key_len == 0) return;
    for (size_t i = 0; i < data_len; i++)
    {
        data[i] ^= key[i % key_len];
    }
}
#endif

__declspec(noinline) void EncryptCodeSection(LPVOID address, char* originalInstructions, int SIZE_OF_FUNCTION)
{
#ifdef _DEBUG
    printf("[DEBUG] Encrypting segment at 0x%p (%d bytes)\n", address, SIZE_OF_FUNCTION);
#endif

    memcpy(originalInstructions, address, SIZE_OF_FUNCTION);
#if USE_XOR_ENCRYPTION
    xor_encrypt((unsigned char*)originalInstructions, SIZE_OF_FUNCTION, xor_key, xor_key_size);
#endif

    DWORD oldProtect;
    VirtualProtect(address, SIZE_OF_FUNCTION, PAGE_EXECUTE_READWRITE, &oldProtect);
    for (int i = 0; i < SIZE_OF_FUNCTION; i++)
    {
#if _WIN64
        * ((unsigned char*)((uintptr_t)address + i)) = 0x1F; // Trap bytes seen in x64dbg
#else
        * ((unsigned char*)((uintptr_t)address + i)) = 0xFE;
#endif
    }
    VirtualProtect(address, SIZE_OF_FUNCTION, oldProtect, &oldProtect);

#ifdef _DEBUG
    printf("[DEBUG] Segment 0x%p is now TRAPPED.\n", address);
#endif
}

__declspec(noinline) BOOL SetBreakpoint(LPVOID address)
{
    DWORD oldProtect;
    if (VirtualProtect(address, 1, PAGE_EXECUTE_READWRITE, &oldProtect))
    {
        *((unsigned char*)address) = 0xCC;
        VirtualProtect(address, 1, oldProtect, &oldProtect);
        return TRUE;
    }
    return FALSE;
}

__declspec(noinline) LONG WINAPI VEHDecryptionHandler(PEXCEPTION_POINTERS exceptions)
{
    if (exceptions->ExceptionRecord->ExceptionCode == EXCEPTION_ILLEGAL_INSTRUCTION)
    {
        uintptr_t faultAddr = (uintptr_t)exceptions->ExceptionRecord->ExceptionAddress;
        for (size_t i = 0; i < num_EncryptedFunctions; i++)
        {
            if (faultAddr == EncryptedFunctions[i].FunctionAddress)
            {
#ifdef _DEBUG
                printf("[EVENT] Trap Hit at 0x%p! Restoring code...\n", (void*)faultAddr);
#endif
                DWORD oldProtect;
                VirtualProtect((LPVOID)EncryptedFunctions[i].FunctionAddress, EncryptedFunctions[i].functionSize, PAGE_EXECUTE_READWRITE, &oldProtect);

#if USE_XOR_ENCRYPTION
                xor_decrypt((unsigned char*)EncryptedFunctions[i].originalInstructions, EncryptedFunctions[i].functionSize, xor_key, xor_key_size);
#endif
                memcpy((LPVOID)EncryptedFunctions[i].FunctionAddress, EncryptedFunctions[i].originalInstructions, EncryptedFunctions[i].functionSize);
                VirtualProtect((LPVOID)EncryptedFunctions[i].FunctionAddress, EncryptedFunctions[i].functionSize, oldProtect, &oldProtect);

#ifdef _DEBUG
                printf("[DEBUG] Placing re-encryption breakpoint at 0x%p\n", (void*)EncryptedFunctions[i].ReturnAddress);
#endif
                SetBreakpoint((LPVOID)EncryptedFunctions[i].ReturnAddress);
                return EXCEPTION_CONTINUE_EXECUTION;
            }
        }
    }
    else if (exceptions->ExceptionRecord->ExceptionCode == EXCEPTION_BREAKPOINT)
    {
        uintptr_t bpAddr = (uintptr_t)exceptions->ExceptionRecord->ExceptionAddress;
        for (size_t i = 0; i < num_EncryptedFunctions; i++)
        {
            if (bpAddr == EncryptedFunctions[i].ReturnAddress)
            {
#ifdef _DEBUG
                printf("[EVENT] EndSED reached at 0x%p. Re-locking segment...\n", (void*)bpAddr);
#endif
                DWORD oldProtect;
                VirtualProtect(exceptions->ExceptionRecord->ExceptionAddress, 5, PAGE_EXECUTE_READWRITE, &oldProtect);

                if (EncryptedFunctions[i].IsJMPReturn)
                    *((unsigned char*)exceptions->ExceptionRecord->ExceptionAddress) = 0xE9;
                else
                    *((unsigned char*)exceptions->ExceptionRecord->ExceptionAddress) = 0xE8;

                VirtualProtect(exceptions->ExceptionRecord->ExceptionAddress, 5, oldProtect, &oldProtect);

                EncryptCodeSection((LPVOID)EncryptedFunctions[i].FunctionAddress, EncryptedFunctions[i].originalInstructions, (int)EncryptedFunctions[i].functionSize);
                return EXCEPTION_CONTINUE_EXECUTION;
            }
        }
    }
    return EXCEPTION_CONTINUE_SEARCH;
}

__declspec(noinline) void EncryptFunction(uintptr_t functionPointer)
{
    if (!EncryptHandlerInitialized)
    {
        InitializeCriticalSection(&cs);
        xor_key_size = strlen((char*)xor_key);
        EncryptHandlerInitialized = TRUE;
        AddVectoredExceptionHandler(1, &VEHDecryptionHandler);
    }

    void* tmp = realloc(EncryptedFunctions, (num_EncryptedFunctions + 1) * sizeof(EncryptedFunctionList));
    if (tmp == NULL) return;
    EncryptedFunctions = (EncryptedFunctionList*)tmp;
    num_EncryptedFunctions++;

    EncryptedFunctionList* currentHookInfo = &EncryptedFunctions[num_EncryptedFunctions - 1];
    int SIZE_OF_FUNCTION = 0;
    unsigned char* current_address = (unsigned char*)functionPointer;
    BOOL found = FALSE;

#ifdef _DEBUG
    printf("[SCAN] Analyzing function at 0x%p... ", (void*)functionPointer);
#endif

    while (SIZE_OF_FUNCTION < MAX_SCAN_SIZE)
    {
        unsigned char* ptr = current_address;
        uintptr_t targetAddr = (uintptr_t)EndSED;
        uintptr_t nextInstAddr = (uintptr_t)current_address + 5;
        DWORD expectedOffset = (DWORD)(targetAddr - nextInstAddr);

        if (ptr[0] == 0xE9 && *((DWORD*)(current_address + 1)) == expectedOffset)
        {
            currentHookInfo->IsJMPReturn = TRUE;
            currentHookInfo->ReturnAddress = (uintptr_t)current_address;
            found = TRUE;
            break;
        }
        else if (ptr[0] == 0xE8 && *((DWORD*)(current_address + 1)) == expectedOffset)
        {
            currentHookInfo->IsJMPReturn = FALSE;
            currentHookInfo->ReturnAddress = (uintptr_t)current_address;
            found = TRUE;
            break;
        }
        current_address++;
        SIZE_OF_FUNCTION++;
    }

    if (!found) {
#ifdef _DEBUG
        printf("FAILED (Size exceeded %d bytes). Check compiler settings.\n", MAX_SCAN_SIZE);
#endif
        num_EncryptedFunctions--; // Rollback the allocation
        return;
    }

#ifdef _DEBUG
    printf("Found EndSED. Size: %d bytes.\n", SIZE_OF_FUNCTION);
#endif

    currentHookInfo->FunctionAddress = functionPointer;
    currentHookInfo->functionSize = SIZE_OF_FUNCTION;
    currentHookInfo->originalInstructions = (char*)malloc(SIZE_OF_FUNCTION);

    if (currentHookInfo->originalInstructions != NULL)
    {
        memcpy(currentHookInfo->originalInstructions, (void*)functionPointer, SIZE_OF_FUNCTION);
        EncryptCodeSection((LPVOID)functionPointer, currentHookInfo->originalInstructions, SIZE_OF_FUNCTION);
    }
}

__declspec(noinline) void* CallFunction(void* ptr, ...)
{
    EnterCriticalSection(&cs);
    va_list args;
    va_start(args, ptr);
    void* returnValue = CALL_FUNCTION_SAFE(ptr, args);
    va_end(args);
    LeaveCriticalSection(&cs);
    return returnValue;
}

#endif