# Concepts of proof

A collection of various projects I've created over the years, covering different areas of programming, Windows development, security research, reverse engineering, and experimentation.

## Projects

### Callstack
- **CallStackSpoofingC** — A proof of concept demonstrating call-stack spoofing on Windows x64.
- **CallStackSegmentEncryptionCPP** — A proof of concept for call-stack obfuscation using runtime function encryption and a vectored exception handler.

### Syscalls
- **DirectSyscallsC** — Demonstrates direct system call invocation using custom C and MASM routines.
- **IndirectSyscallsC** — Demonstrates indirect system call invocation using custom C and MASM routines.

### Memory
- **CallbackTableOverwriteInjection** — Demonstrates overwriting a GUI callback pointer to achieve threadless injection, which avoids logging thread events and runs code inside existing window message handling.
- **ThreadContextRedirectionInjection** — Demonstrates suspending an existing target thread and redirecting its instruction pointer, transferring execution to the shellcode directly upon resumption without creating a new remote thread.

### Tools
- **DonutShellcodeBAT** — A batch utility for converting executables into position-independent shellcode.
- **DiscordTokenInfoPY** — A Python utility for retrieving and displaying Discord account information via api.
- **ClipperC** — A lightweight Windows clipboard-monitoring utility, usefull for testing shellcode.

### Remote Access
- **Overlord** — A remote administration platform featuring a server, web-based operator panel, and native agents. Includes my own modifications and additions to the original community project.
- **Kematian** — A modular Windows-focused native plugin project built with Go, Rust, C/C++, and JavaScript, exploring browser data recovery and native plugin architecture.

### Repository Updates
Use update.bat to synchronize your local repository with GitHub:
- **Pull**: update.bat — Pulls the latest repository changes.
- **Push**: update.bat "mycommitmessage" — Stages, commits, pulls, and pushes local changes using the supplied commit message.

### Additional Projects
This repository also contains smaller experiments, utilities, and proof-of-concept projects developed over time. Each project has its own README.md for more information on what it does.

---

*An evolving collection of projects, experiments, and things I've built along the way.*
