# DirectSyscallPoC

A lightweight Windows x64 proof of concept demonstrating direct system call invocation using C and MASM assembly.

## Overview

DirectSyscallPoC resolves system service numbers (SSNs) from `ntdll.dll` and uses custom assembly routines to invoke Windows system calls directly through the `syscall` instruction.

The project demonstrates direct invocation of four NT system services, with a memory allocation test to verify successful execution.

## Technical Highlights

- **Direct Syscalls:** Uses the x64 `syscall` instruction rather than conventional exported NT API calls.
- **SSN Resolution:** Retrieves system service numbers from `ntdll.dll` at runtime.
- **MASM Assembly:** Implements custom syscall wrappers.
- **Lightweight:** Minimal C and assembly implementation without third-party dependencies.
- **Debug Output:** Displays resolved SSNs and memory allocation results in debug builds.

## Supported System Calls

- `NtAllocateVirtualMemory`
- `NtProtectVirtualMemory`
- `NtWriteVirtualMemory`
- `NtCreateThreadEx`

## Project Structure

| File | Description |
|---|---|
| `main.c` | Resolves SSNs and performs the memory allocation test. |
| `assembly.asm` | Contains the direct syscall assembly routines. |

## Requirements

- Windows x64
- Visual Studio with C/C++ tools
- MASM (Microsoft Macro Assembler)
- Windows SDK

## Disclaimer

For educational purposes and authorized security research only. Direct system call techniques are security-sensitive and should only be tested in controlled environments.

---

*DirectSyscallPoC — Windows x64 System Call Research.*