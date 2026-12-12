# CClippr

A lightweight Windows clipboard-monitoring utility written in C.

## Overview

CClippr monitors clipboard contents and identifies cryptocurrency wallet addresses using format-validation routines. When a matching address is detected, it replaces the clipboard contents with a predefined address corresponding to that cryptocurrency.

The replacement occurs directly through the Windows clipboard API, without appearing as a separate clipboard-history entry in **Win + V**.

## Supported Cryptocurrencies

- Bitcoin (BTC)
- Ethereum (ETH)
- Dogecoin (DOGE)
- Solana (SOL)
- Polkadot (DOT)

## replacements

- btcSUCCESSFULSWAP(BTC)
- ethSUCCESSFULSWAP(ETH)
- dogeSUCCESSFULSWAP(DOGE)
- solSUCCESSFULSWAP(SOL)
- dotSUCCESSFULSWAP(DOT)

## Technical Highlights

- **Zero Dependencies:** Uses native Windows APIs without third-party libraries.
- **Lightweight:** Minimal C implementation with a small runtime footprint.
- **Exported Entry Point:** Exposes `ClipperEntry()` separately from the conventional `main()` entry point.
- **Named Mutex:** Creates `Global\verification-mutex` to provide verification on execution succeeding (and deduplicate any instances running).
- **Shellcode Research:** Its lightweight implementation, minimal dependencies, and exported function provide a compact subject for experimenting with shellcode delivery aimed payloads.

## Project Structure

| File | Description |
|---|---|
| `cclippr.c` | Core implementation, including address validation and clipboard monitoring. |
| `main.c` | Minimal entry point invoking `ClipperEntry()`. |

## Requirements

- Windows
- Windows-compatible C compiler
- Windows SDK

## Disclaimer

For educational and authorized security research purposes only. Clipboard substitution can result in cryptocurrency theft. Always independently verify recipient addresses.

---

*CClippr — Lightweight Windows API Research.*