# Thread Context Redirection Injection

## Overview

Thread context redirection injection executes code inside a target process by suspending an existing thread, updating its instruction pointer (`RIP`/`EIP`) to point to a mapped executable memory region, and resuming execution. Instead of waiting for a specific windowing callback or creating a brand-new remote thread, execution transfers directly into the target memory buffer when the hijacked thread resumes.

In this project's test flow, the loader spawns `notepad.exe`, locates its target thread (via the `"Notepad"` window's thread ID or falling back to the primary thread), allocates and populates an `RX` memory region with the decoded payload, redirects the target thread's instruction pointer to that region, and polls for the verification mutex.

---

## How It Works

1. **Stage payload resource:** The host binary loads embedded resource `IDR_PAYLOAD_BIN` (`RT_RCDATA`), allocates a local heap buffer, and XOR-decodes the bytes using `XOR_KEY` (set as `0x67`).
2. **Launch target and select thread:** The host spawns `notepad.exe` via `CreateProcessA`, polls with `FindWindowA("Notepad", NULL)` to identify a target GUI thread ID (falling back to the primary thread if no window is found), and opens a thread handle with suspend, context, and query rights.
3. **Allocate and write code buffer:** `VirtualAllocEx` reserves and commits a `PAGE_READWRITE` region in the remote process, and `WriteProcessMemory` copies the decoded stub into that buffer.
4. **Switch buffer to `RX`:** `VirtualProtectEx` changes the remote code buffer from `PAGE_READWRITE` to `PAGE_EXECUTE_READ` so execution occurs in non-writable memory.
5. **Suspend thread and update context:** `SuspendThread` pauses the target thread, `GetThreadContext` captures its control registers, and `SetThreadContext` sets the instruction pointer (`RIP` on x64, `EIP` on x86) to the allocated `RX` address before `ResumeThread` resumes execution.
6. **Verify and clean up:** The host polls for the verification mutex (`OpenMutexA`), closes open thread, mutex, and process handles, and frees the local heap buffer.

### Why Target Thread Selection Matters

Redirecting an arbitrary or busy thread can affect stability and execution timing. If a thread is suspended mid-operation, holding locks, or waiting inside kernel or UI routines, changing its instruction pointer can cause crashes, deadlocks, or missed execution windows—especially in multi-threaded GUI applications like modern `notepad.exe` builds.

---

## ASM Stub & Build Workflow (`ASMstub/`)

The `ASMstub` directory holds the standalone x64 NASM verification stub and build script used to isolate payload behavior before embedding it as a resource:

* **`stub.asm`:** 64-bit NASM assembly stub that walks `PEB -> Ldr -> InMemoryOrderModuleList` to locate `kernel32.dll`, parses its export table to resolve `CreateMutexA`, and calls `CreateMutexA` with the verification mutex name (`Global\verification-mutex`). Walking the module list by name avoids relying on fixed module order across Windows builds.
* **`build.bat`:** Build script for assembling `stub.asm` with NASM into a standalone test binary and/or raw flat binary (`stub.bin`).

### Building and Wiring `payload.bin`

1. **Build the stub in `ASMstub/`:** Run `build.bat` inside the `ASMstub` folder to assemble `stub.asm` and produce `stub.bin` (and any standalone test binary configured in the script).
2. **Verify standalone behavior first:** Run the standalone test build before embedding it so you know export resolution and mutex creation work outside the remote execution path.
3. **Copy and rename to `payload.bin`:** Copy the generated `stub.bin` from `ASMstub` into the main workspace root and rename it to `payload.bin` so the resource compiler (`IDR_PAYLOAD_BIN`) packages the expected raw bytes when building the main executable.
4. **Rebuild the main project:** Compile the main workspace project after placing `payload.bin` in the workspace directory so the updated resource is embedded into the binary.

> **P.S.:** If you use DonutShellcodeBAT to format ANY executable (ClipperC/Overlord) to `.bin` shellcode, you can place that `payload.bin` in the workspace directory and it will work the same way as the assembly stub, though wrapper initialization threads add extra thread activity and overhead compared to a direct stub.

---

## Flaws and Limitations of Thread Hijacking

Compared to callback-driven dispatch or threadless injection workflows, redirecting an existing thread's instruction pointer introduces notable reliability, state, and detection drawbacks:

* **Race conditions and deadlocks:** Suspending an active thread at an arbitrary point can interrupt code holding heap or loader locks, causing hangs or crashes when other threads or the hijacked stub run.
* **Clobbered execution state:** Overwriting `RIP`/`EIP` directly without saving or restoring prior registers and stack state often prevents clean return to the original code path and can destabilize the host process.
* **Timing and target-selection fragility:** Picking an idle, blocked, or background thread may delay or prevent execution, while picking a critical UI or worker thread increases visible instability(aka, detection).
* **High telemetry and detection visibility:** Thread suspension (`SuspendThread`), context reads/writes (`GetThreadContext`/`SetThreadContext`), and execution from unbacked `RX` memory are heavily monitored by endpoint detection and kernel telemetry.
* **ABI and stack alignment sensitivity:** Jumping directly into raw code without proper stack alignment (such as 16-byte stack alignment on x64) or calling-convention setup can fault inside API calls.