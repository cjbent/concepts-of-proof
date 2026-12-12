# CallStack Segment Encryption

- This is a proof of concept (PoC) for in-memory runtime function obfuscation.

- It works by setting custom VEH (Vectored Exception Handler) breakpoints for every obfuscated function.

- When an obfuscated function is called, its instructions consist of unreadable garbage bytes (`0x1F`), causing the CPU to raise an `EXCEPTION_ILLEGAL_INSTRUCTION` exception.

- The custom exception handler (`SED.h`) intercepts this exception, makes the relevant memory region writable, and decrypts the instructions using the same XOR key that was used to encrypt them.

- Once decrypted, the handler places a breakpoint (`0xCC`) at the beginning of the function and returns `EXCEPTION_CONTINUE_EXECUTION`, instructing the CPU to retry execution.

- The function can now execute normally because its instructions have been temporarily deobfuscated.

- To complete the process, the function is reobfuscated after execution.

- The previously placed breakpoint (`0xCC`) triggers an `EXCEPTION_BREAKPOINT` exception, which is intercepted by the custom handler.

- The handler wipes the decrypted instructions from memory, replaces them with trap bytes (`0x1F`), restores the original instruction flow, and allows the program to continue executing.

- From an antivirus memory-scanning perspective, this makes static memory inspection significantly more difficult because thousands of functions are individually deobfuscated and reobfuscated as needed, rather than remaining decrypted in memory.

- The actual instructions are temporarily visible while a function is executing, meaning runtime extraction is still possible.

- However, reconstructing the complete set of original instructions would require capturing each function during its brief deobfuscated state.


# Pictures

____________________________________________________________
`before pressing enter to fire ExecuteApplicationFlow trap`:
____________________________________________________________

[![Console](Images/before-console.png)](Images/before-console.png)
[![x64dbg](Images/before-x64dbg.png)](Images/before-x64dbg.png)

__________________________
`after the trap is fired`:
__________________________

[![Console](Images/after-console.png)](Images/after-console.png)
[![x64dbg](Images/after-x64dbg.png)](Images/after-x64dbg.png)


# How-To

1) open the visual studio project and ignore all for dependency updates
2) find solution explorer and right click the main sln file, then press build
3) open the build directory with the exe and copy as path so you can open a command prompt in that directory
4) type in SegmentEncryption.exe and enter to start the program, dont "press any key to continue" yet 
5) download x64dbg if you havent already, once u have it go to the top left and press file then attach
6) select the SegmentEncryption.exe process and note how the callstack view shows `readable` syscalls
7) finally you can press any key to continue, then head back to x64dbg and note how most of the syscalls are 0x1F trap bytes and show "???"
8) because x64dbg has a breakpoint and complex (slow) system to comprehensivly see everything in the process, it takes significantly longer to render and load everything
9) since x64dbg slows it down alot i dont expect you to wait through 15 minutes of breakpoint skipping to see the math succeed, if you run the exe without attaching a debugger it will complete the math instantly.
