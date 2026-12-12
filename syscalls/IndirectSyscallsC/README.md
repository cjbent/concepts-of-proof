# IndirectSyscallPoC

A lightweight Windows x64 proof of concept demonstrating indirect system call invocation using C and MASM assembly.

## Overview

IndirectSyscallPoC resolves system service numbers (SSNs) and syscall instruction addresses from `ntdll.dll` at runtime. Custom assembly routines then load the resolved SSN and jump to the corresponding syscall instruction.

The project demonstrates this technique across four NT system services, with a memory allocation test to verify execution.

## Technical Highlights

- **Indirect Syscalls:** Transfers execution to syscall instructions located in `ntdll.dll`.
- **SSN Resolution:** Extracts system service numbers from exported NT functions.
- **Syscall Address Scanning:** Searches function stubs for the `syscall` instruction.
- **MASM Assembly:** Implements custom assembly wrappers using resolved addresses.
- **Debug Output:** Displays resolved SSNs, jump addresses, and memory allocation results.

## Supported System Calls

- `NtAllocateVirtualMemory`
- `NtProtectVirtualMemory`
- `NtWriteVirtualMemory`
- `NtCreateThreadEx`

## Project Structure

| File | Description |
|---|---|
| `main.c` | Resolves SSNs and syscall addresses, then performs the allocation test. |
| `assembly.asm` | Contains the indirect syscall assembly routines. |

## Requirements

- Windows x64
- Visual Studio with C/C++ tools
- MASM
- Windows SDK

## Disclaimer

For educational purposes and authorized security research only. Indirect syscall techniques are security-sensitive and should only be studied in controlled environments.

---

*IndirectSyscallPoC — Windows x64 System Call Research.*