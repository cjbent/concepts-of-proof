# Payload Formatter

A simple batch utility that generates a binary payload from an executable using Donut, then applies XOR encoding with a predefined key. Existing Donut-generated `.bin` payloads can also be XOR-encoded directly without running Donut again.

## Requirements

- Windows
- [Donut](https://github.com/TheWover/donut)
- PowerShell

## Usage

Run the batch file from Command Prompt or a terminal, passing an input executable or binary payload as an argument:

```cmd
format.bat "input.exe"
format.bat "input.bin"
```

Replace the filename with the name or path of your input file.

### Example Usage

```cmd
format.bat "program.exe"
format.bat "shellcode.bin"
```

- `.exe` — Generates a Donut payload, then applies XOR encoding. The non-xor shellcode is deleted.
- `.bin` — Skips Donut generation and applies XOR encoding directly. The original input file is preserved.

## Output

Upon successful execution, the script generates:

| File | Description |
|---|---|
| `payload.bin` | Final XOR-encoded binary payload |

The temporary `payload_notxor.bin` file is automatically deleted after processing when generated from an executable. Original `.bin` input files are never deleted.

## Configuration

| Setting | Value |
|---|---|
| XOR Key | `0x67` |
| Donut Architecture | `2` |
| Donut Type | `-t` |
| Output Filename | `payload.bin` |

## Notes

- Download a Donut build from [TheWover/Donut Releases](https://github.com/TheWover/donut/releases) and put the executable in this folder or set up `PATH`.
- Place your input file alongside `format.bat`, or provide its path.
- Existing `payload.bin` files may be overwritten.
- Donut is only required when using executable (`.exe`) input.

## Credits

- **[TheWover/Donut](https://github.com/TheWover/donut)** — Shellcode generation tool used by this project.

---

*Payload Formatter*