# StackSpoofPoC

A lightweight x64 Windows proof of concept demonstrating call stack spoofing through C and MASM assembly.

## Overview

StackSpoofPoC demonstrates an alternative approach to Windows function invocation by manipulating the call stack and using a return gadget located in `ntdll.dll`.

The project resolves `MessageBoxA` dynamically and invokes it through a custom assembly routine, which temporarily masks the return address before restoring the original stack frame.

## Technical Highlights

- **C & MASM:** Combines native C with x64 assembly.
- **Stack Manipulation:** Uses `RBP` to preserve and restore the original stack frame.
- **Return Gadget:** Locates a `RET` instruction within `ntdll.dll`.
- **Dynamic Resolution:** Resolves `MessageBoxA` using `GetProcAddress()`.
- **Shadow Space:** Accounts for the Windows x64 calling convention.
- **Debug Output:** Provides optional initialization and execution diagnostics through `_DEBUG`.

## Project Structure

| File | Description |
|---|---|
| `main.c` | Prerequisite resolution, gadget scanning, and demonstration entry point. |
| `assembly.asm` | Implements the `SpoofCall` assembly routine. |

## Requirements

- Windows x64
- Visual Studio with C/C++ tools
- MASM (Microsoft Macro Assembler)
- Windows SDK

## Disclaimer

For educational purposes and authorized security research only. This project is a proof of concept and is not intended for production use.

---

*StackSpoofPoC — Windows x64 Call Stack Research.*