@echo off
SETLOCAL

SET "ASM_FILE=stub.asm"
SET "RAW_BIN=stub_notxor.bin"
SET "OUT_BIN=stub.bin"
SET "XOR_KEY=0x67"

if not exist "%~dp0%ASM_FILE%" (
    echo [!] Missing %~dp0%ASM_FILE%
    exit /b 1
)

nasm -f bin "%~dp0%ASM_FILE%" -o "%~dp0%RAW_BIN%"
if errorlevel 1 (
    echo [!] NASM assembly failed.
    exit /b 1
)

powershell -NoProfile -ExecutionPolicy Bypass -Command ^
    "$inPath = Join-Path '%~dp0' '%RAW_BIN%';" ^
    "$outPath = Join-Path '%~dp0' '%OUT_BIN%';" ^
    "$bytes = [System.IO.File]::ReadAllBytes($inPath);" ^
    "$key = %XOR_KEY%;" ^
    "[byte[]]$xor = foreach ($b in $bytes) { $b -bxor $key };" ^
    "[System.IO.File]::WriteAllBytes($outPath, $xor);" ^
    "Write-Host ('[+] Wrote {0} ({1} bytes, XOR 0x67)' -f $outPath, $bytes.Count);"

if errorlevel 1 (
    echo [!] XOR step failed.
    exit /b 1
)

del /f /q "%~dp0%RAW_BIN%"
if errorlevel 1 (
    echo [!] Failed to delete %~dp0%RAW_BIN%
    exit /b 1
)

echo [+] Done: %~dp0%OUT_BIN%