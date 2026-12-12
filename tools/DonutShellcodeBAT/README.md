# Payload Formatter

A simple batch utility that generates a binary payload from an executable using Donut, then applies XOR encoding with a predefined key.

## Requirements

- Windows
- [Donut](https://github.com/TheWover/donut)
- PowerShell

## Usage

Run the batch file from Command Prompt or a terminal, passing the input executable as an argument:

```cmd
format.bat "input.exe"
```

Replace `input.exe` with the name or path of your input executable.

## Output

Upon successful execution, the script generates:

| File | Description |
|---|---|
| `payload.bin` | Final XOR-encoded binary payload |

The temporary `payload_notxor.bin` file is automatically deleted after processing.

## Configuration

| Setting | Value |
|---|---|
| XOR Key | `0x67` |
| Donut Architecture | `2` |
| Donut Type | `-t` |
| Output Filename | `payload.bin` |

## Notes

- Ensure `donut.exe` is included, if not you can download a build from TheWover/donut/releases on github.
- Place your input exe alongside `format.bat`.
- Existing `payload.bin` files may be overwritten.

## Credits

- **[TheWover/Donut](https://github.com/TheWover/donut)** — Shellcode generation tool used by this project.

---

*Payload Formatter*