## Tools

The **ClipperC** project is included here in `tools` because it's a good, lightweight program suitable for testing shellcode execution-related programs.

To convert a typical executable, including its PE headers, into a position-independent shellcode binary blob, use the **DonutShellcodeBAT** tool `format.bat` with the executable's path as an argument. It will output the generated shellcode as `payload.bin`.