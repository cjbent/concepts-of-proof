# Callback Table Overwrite Injection

## Overview

Callback table overwrite injection redirects execution in a GUI process by modifying a function pointer inside its `KernelCallbackTable` rather than creating a remote thread or queuing an APC. Each GUI process stores a pointer to its `KernelCallbackTable` in its Process Environment Block (`PEB`). When the windowing subsystem dispatches specific user-mode callbacks, it indexes into that table and calls the stored function pointer on an existing thread in the target process.

In this project's test flow, the loader targets a spawned `notepad.exe` window, patches callback slot `3` (`__fnCOPYDATA`), and dispatches `WM_COPYDATA` via `SendMessageTimeoutA` to trigger execution on the target's GUI thread before restoring the original pointer.

---

## How It Works

1. **Stage payload resource:** The host binary loads embedded resource `IDR_PAYLOAD_BIN` (`RT_RCDATA`), allocates a local heap buffer, and XOR-decodes the bytes using `XOR_KEY`. (set as 0x67)
2. **Launch target and locate window:** The host spawns `notepad.exe` via `CreateProcessA` and polls with `FindWindowA("Notepad", NULL)` until a target `HWND` is available.
3. **Locate `KernelCallbackTable`:** The host calls `NtQueryInformationProcess` (`ProcessBasicInformation`) to obtain `PebBaseAddress`, then reads the `KernelCallbackTable` base pointer from the remote PEB using `ReadProcessMemory`.
4. **Inspect original callback slot:** The host computes the address of index `3` (`__fnCOPYDATA`) in `KernelCallbackTable` and reads the original callback pointer so it can be restored afterward.
5. **Allocate and write code buffer:** `VirtualAllocEx` reserves and commits a `PAGE_READWRITE` region in the remote process, and `WriteProcessMemory` copies the decoded stub into that buffer.
6. **Switch buffer to `RX`:** `VirtualProtectEx` changes the remote code buffer from `PAGE_READWRITE` to `PAGE_EXECUTE_READ` so execution occurs in non-writable memory.
7. **Patch callback entry and dispatch message:** `VirtualProtectEx` marks the target callback table entry writable (`PAGE_READWRITE`), `WriteProcessMemory` replaces the entry with the remote buffer address, and `SendMessageTimeoutA` sends `WM_COPYDATA` to the target window.
8. **Verify and restore:** The host polls for the verification mutex (`OpenMutexA`), writes the original callback pointer back to the table entry, restores page protection, and cleans up local handles.

### Why Window and Message Selection Matters

`KernelCallbackTable` index `3` (`__fnCOPYDATA`) is only invoked when a message takes the `WM_COPYDATA` dispatch path for a window handle that routes through that callback. Modern Windows 11 GUI applications—including updated `notepad.exe` builds—can structure windows, child controls, and message loops differently than classic Win32 `Edit` windows. If `WM_COPYDATA` is sent to a top-level or host `HWND` that does not invoke `__fnCOPYDATA`, the patched slot never runs even when memory allocation and table patching succeed.

---

## ASM Stub & Build Workflow (`ASMstub/`)

The `ASMstub` directory holds the standalone x64 NASM verification stub and build script used to isolate payload behavior before embedding it as a resource:

* **`stub.asm`:** 64-bit NASM assembly stub that walks `PEB -> Ldr -> InMemoryOrderModuleList` to locate `kernel32.dll`, parses its export table to resolve `CreateMutexA`, and calls `CreateMutexA` with the verification mutex name (`Global\verification-mutex`). Walking the module list by name avoids relying on fixed module order across Windows builds.
* **`build.bat`:** Build script for assembling `stub.asm` with NASM into a standalone test binary and/or raw flat binary (`stub.bin`).

### Building and Wiring `payload.bin`

1. **Build the stub in `ASMstub/`:** Run `build.bat` inside the `ASMstub` folder to assemble `stub.asm` and produce `stub.bin` (and any standalone test binary configured in the script).
2. **Verify standalone behavior first:** Run the standalone test build before embedding it so you know export resolution and mutex creation work outside the remote callback path.
3. **Copy and rename to `payload.bin`:** Copy the generated `stub.bin` from `ASMstub` into the main workspace root and rename it to `payload.bin` so the resource compiler (`IDR_PAYLOAD_BIN`) packages the expected raw bytes when building the main executable.
4. **Rebuild the main project:** Compile the main workspace project after placing `payload.bin` in the workspace directory so the updated resource is embedded into the binary.

> **P.S.:** If you use DonutShellcodeBAT to format ANY executable (ClipperC/Overlord) to `.bin` shellcode, you can place that `payload.bin` in the workspace directory and it will work the same way as the assembly stub, the only issue is donut shellcode wrapper uses new threads for runtime initalization, which ruins the entire point of having threadless injection in the first place.

---

## Advantages Over Traditional Injection Methods

Unlike conventional injection techniques, callback table injection does not rely on creating a remote thread or hijacking an existing thread's execution context. Instead, execution takes place within an existing GUI thread through its normal message-handling flow.

- **No remote thread creation:** Avoids `CreateRemoteThread` and similar thread creation APIs.
- **No thread hijacking:** Does not require suspending threads, modifying their contexts, or redirecting their instruction pointers.
- **Unmodified thread stack:** Avoids directly manipulating existing thread stacks or rewriting their call-stack frames, preserving the normal stack structure.
- **Existing execution context:** Uses an existing GUI thread rather than introducing a separate thread of execution.
- **Alternative execution mechanism:** Leverages GUI callback dispatch rather than conventional remote thread execution.