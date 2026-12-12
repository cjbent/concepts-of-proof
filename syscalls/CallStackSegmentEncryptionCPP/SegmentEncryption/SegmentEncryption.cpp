#include <Windows.h>
#include <iostream>
#include <string>
#include "SED.h"

// =====================================================================
// FORWARD DECLARATIONS (Fixes C2065/E0020)
// =====================================================================
__declspec(noinline) void* ProtectedFactorial(void* args);
__declspec(noinline) void* ProtectedFibonacci(void* args);
__declspec(noinline) void* ProtectedSwap(void* args);
__declspec(noinline) void* ProtectedBubbleSort(void* args);
__declspec(noinline) void* ExecuteApplicationFlow(void* args);

// =====================================================================
// PROTECTED UTILITY LAYER (Fixed Calling Convention)
// =====================================================================

__declspec(noinline) void* ProtectedFactorial(void* args) {
    va_list va = (va_list)args;
    int n = va_arg(va, int);

    int res = 1;
    for (int i = 2; i <= n; i++) res *= i;
    return EndSED((void*)(uintptr_t)res);
}

__declspec(noinline) void* ProtectedFibonacci(void* args) {
    va_list va = (va_list)args;
    int n = va_arg(va, int);

    if (n <= 1) return EndSED((void*)(uintptr_t)n);
    int a = 0, b = 1, c;
    for (int i = 2; i <= n; i++) {
        c = a + b; a = b; b = c;
    }
    return EndSED((void*)(uintptr_t)b);
}

__declspec(noinline) void* ProtectedSwap(void* args) {
    va_list va = (va_list)args;
    int* xp = va_arg(va, int*);
    int* yp = va_arg(va, int*);

    int temp = *xp;
    *xp = *yp;
    *yp = temp;
    return EndSED(NULL);
}

__declspec(noinline) void* ProtectedBubbleSort(void* args) {
    va_list va = (va_list)args;
    int* arr = va_arg(va, int*);
    int n = va_arg(va, int);

    for (int i = 0; i < n - 1; i++) {
        for (int j = 0; j < n - i - 1; j++) {
            if (arr[j] > arr[j + 1]) {
                CallFunction(ProtectedSwap, &arr[j], &arr[j + 1]);
            }
        }
    }
    return EndSED(NULL);
}

// =====================================================================
// PROTECTED MAIN APPLICATION LOGIC
// =====================================================================

__declspec(noinline) void* ExecuteApplicationFlow(void* args) {
    printf("[obfuscated] starting math demo...\n");

    int fact = (int)(uintptr_t)CallFunction(ProtectedFactorial, 5);
    printf(" -> factorial(5): %d\n", fact);

    int fib = (int)(uintptr_t)CallFunction(ProtectedFibonacci, 10);
    printf(" -> fibonacci(10): %d\n", fib);

    int sortArr[] = { 64, 34, 25, 12, 22, 11, 90 };
    printf("[obfuscated] sorting internal dataset...\n");
    CallFunction(ProtectedBubbleSort, sortArr, 7);

    printf(" -> data: ");
    for (int i = 0; i < 7; i++) printf("%d ", sortArr[i]);
    printf("\n");

    return EndSED(NULL);
}

// =====================================================================
// ENTRY POINT (Skeletal Loader)
// =====================================================================

int main() {
    printf("[*] initializing SED engine...\n");

    // Encrypt segments
    EncryptFunction((uintptr_t)ProtectedFactorial);
    EncryptFunction((uintptr_t)ProtectedFibonacci);
    EncryptFunction((uintptr_t)ProtectedSwap);
    EncryptFunction((uintptr_t)ProtectedBubbleSort);
    EncryptFunction((uintptr_t)ExecuteApplicationFlow);


    printf("[+] memory segments are now 0x1F (exception/trap) bytes.\n");

    system("pause");

    printf("[*] Triggering ExecuteApplicationFlow trap...\n");
    CallFunction(ExecuteApplicationFlow);

    printf("\n[*] segment encryption complete.\n");
    system("pause");
    return 0;
}