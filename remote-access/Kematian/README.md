# Kematian

A multi-component Windows-focused browser credential recovery and data collection project built with Go, Rust, C/C++, and JavaScript.

## Get Started

1) Build the project.
2) Drop the generated plugin into `https://<yourip>:5173/plugins`.
3) Add the plugin's signing key to **Trusted Signing Keys**.
4) Enable the plugin for use.

stock signing key: `89e7ff7ea822edf38fd1df6b837f95d7e91c39fa0aaf050ea28cfab7829b0dbe`
## Overview

Kematian is a modular native plugin project consisting of a Go-based recovery engine, a Rust-based native component, a C bootstrap layer, and a JavaScript server responsible for handling collected data.

The project is organized around a native plugin architecture. The native component communicates with its host through an exported callback interface, allowing the JavaScript side to request operations and receive structured results through an event-based communication system.

The Go recovery engine acts as the central coordinator for the different collection modules. It contains platform-specific implementations for browser discovery, cryptographic operations, database handling, application discovery, and system fingerprinting.

The JavaScript server receives events from the native component, validates incoming records, stores results in SQLite, and exposes the collected information through a browser-based management interface.

The project also includes a separate Rust library, native Windows components, and a frontend for displaying and organizing the available data.

## Architecture

Kematian is divided into four primary components:

### 1. Native Plugin Layer

The native plugin layer provides the interface between the host application and the Go recovery engine.

`native/exports_windows.go` implements the exported C-compatible functions used by the host:

- `PluginOnLoad` — Initializes the plugin and receives host information and the communication callback.
- `PluginSetCallback` — Registers the callback used for sending events back to the host.
- `PluginOnEvent` — Receives incoming events and forwards them to the appropriate Go handler.
- `PluginOnUnload` — Handles plugin shutdown.

The callback interface allows the native component to communicate with the host without directly depending on the frontend implementation.

The plugin uses JSON serialization for structured event payloads, making communication between the native and JavaScript components consistent.

### 2. Go Recovery Engine

The Go implementation is the central coordination layer of the project.

Located in `native/`, it manages incoming requests, initializes the recovery modules, coordinates concurrent operations, and returns structured results.

The main entry point is `native/main.go`.

Its responsibilities include:

- Processing initialization information.
- Registering and handling incoming plugin events.
- Dispatching requests to individual recovery modules.
- Coordinating concurrent collection operations.
- Managing collection timeouts.
- Handling errors and unexpected panics.
- Serializing results into JSON.
- Sending results and status updates back to the host.

Collection operations are managed asynchronously, allowing different modules to operate without blocking the main event handler.

The collection process also uses synchronization primitives to prevent duplicate collection requests and coordinate concurrent workers.

A 90-second collection deadline prevents an individual collection operation from running indefinitely.

#### Event Handling

The native engine supports several event categories:

| Event | Responsibility |
|---|---|
| `collect` | Starts the main collection process. |
| `scan_files` | Requests file discovery. |
| `scan_extensions` | Requests browser extension discovery. |
| `scan_wallets` | Requests wallet discovery. |
| `scan_telegram` | Requests Telegram-related discovery. |
| `scan_keys` | Requests key and configuration discovery. |
| `scan_apps` | Requests application credential discovery. |
| `scan_programs` | Requests installed program discovery. |
| `scan_gaming` | Requests gaming-related discovery. |
| `scan_vpn` | Requests VPN-related discovery. |
| `fingerprint` | Requests native system fingerprint information. |
| `fingerprint_js` | Requests JavaScript-based fingerprint information. |
| `ping` | Checks plugin communication status. |

Results are returned using separate event types, allowing the frontend and server to distinguish between collection results, status messages, errors, and other information.

### 3. Recovery Modules

The `native/recovery/` directory contains the individual subsystems used by the Go engine.

Each subsystem is separated into its own package, keeping platform-specific functionality and shared data structures organized.

#### Browser Discovery

`native/recovery/browser/`

Contains browser configuration and profile discovery functionality.

The package includes separate implementations for:

- Windows
- Linux
- macOS

Browser configurations describe browser names, profile locations, process names, and platform-specific directory layouts.

Profile discovery provides the information required by the other browser-related modules.

#### Chromium Support

`native/recovery/chromium/`

Contains Chromium-family browser data handling.

The module works with browser profile data and the associated database formats.

Its supported data categories include:

- Password records
- Cookies
- Local storage
- Autofill information
- Browsing history
- Bookmarks
- Saved payment information

Results are represented using the shared recovery data structures.

#### Firefox Support

`native/recovery/firefox/`

Provides Firefox-specific browser support.

Unlike Chromium-based browsers, Firefox uses its own profile organization and storage formats.

The module includes platform-specific NSS-related components and Firefox profile handling.

#### Cryptography

`native/recovery/crypto/`

Contains platform-specific cryptographic functionality.

Separate implementations exist for Windows, Linux, and macOS.

The package is responsible for the cryptographic operations used by the browser-related recovery components.

#### Database Handling

`native/recovery/db/`

Contains database-related utilities.

The package includes SQLite and LevelDB support, as well as database cloning functionality.

This provides a shared location for database operations used throughout the recovery engine.

#### File and Application Discovery

`native/recovery/scanner/`

Contains several independent discovery modules.

These include:

- File discovery and classification.
- Browser extension identification.
- Application and configuration discovery.
- Installed program enumeration.
- Wallet-related discovery.
- Telegram-related discovery.
- Key and configuration discovery.
- Seed-related data classification.

The scanner package separates discovery functionality from the browser-specific recovery implementations.

#### Discord Support

`native/recovery/discord/`

Contains platform-specific Discord-related functionality.

The package is separated into Windows and Unix implementations, with shared functionality maintained independently.

#### Gaming and VPN Modules

Additional recovery modules handle gaming and VPN-related application data.

Relevant files include:

- `gaming_windows.go`
- `gaming_stub.go`
- `vpn_windows.go`
- `vpn_stub.go`
- `mullvad.go`
- `roblox/roblox.go`

Windows-specific functionality is separated from stub implementations used for unsupported platforms.

#### System Fingerprinting

`native/recovery/fingerprint/`

Provides system and browser fingerprinting functionality.

The package contains separate native and JavaScript-oriented fingerprint implementations.

Its result structures are defined independently, allowing fingerprint information to be processed separately from the other collection results.

#### Shared Data Structures

`native/recovery/types/`

Defines the common structures used throughout the recovery engine.

These include:

- `CollectOptions`
- `CollectionResult`
- `BrowserConfig`
- `ProfileInfo`
- `ResolvedKeys`
- `PasswordResult`
- `CookieResult`
- `HistoryResult`
- `BookmarkResult`
- `WalletResult`
- `TelegramResult`
- `FingerprintResult`

Using shared structures ensures that different modules return data in a consistent format.

### 4. JavaScript Server

`server.src.js` is the backend responsible for receiving, validating, organizing, and persisting information received from the native plugin.

It uses Bun and SQLite.

The server provides the data management layer between the native plugin and the frontend.

#### Event Processing

The server receives events associated with individual clients and processes their payloads according to their event type.

Incoming information is validated before being inserted into the database.

The implementation includes:

- Input type validation.
- Maximum payload size restrictions.
- Collection-specific record limits.
- Duplicate record handling.
- Client-specific data organization.
- Error record handling.
- Blob storage management.

This allows the server to process large collections while maintaining limits on individual records and batches.

#### SQLite Storage

The server initializes its database schema during setup.

Separate tables are maintained for different categories of information, including:

- Passwords
- Cookies
- Local storage
- Autofill
- Browsing history
- Bookmarks
- Credit cards
- Discord tokens
- Discord profiles
- Browser extensions
- Files
- Wallet information
- Telegram sessions
- Application credentials
- Cloud keys
- Seed records
- Gaming information
- VPN information
- Installed programs
- Fingerprints
- Collection errors
- Client collection history

Most collection tables include a `client_id` field, allowing information to be associated with its originating client.

Indexes are used for client-based lookups, while unique indexes help prevent duplicate records.

The database also uses SQLite performance settings, including write-ahead logging.

#### Blob Storage

Some collected information is stored separately from ordinary database records.

The server includes disk-backed storage functionality for larger wallet and Telegram-related data.

Database records maintain references to the associated files.

The implementation also includes:

- Base64 validation.
- Blob size restrictions.
- Per-client storage limits.
- Safe filename handling.
- Path containment checks.
- Blob cleanup functionality.

This separates larger stored objects from the regular relational database records.

#### Data Management

The server includes functionality for retrieving and organizing stored information.

Collection data can be queried by client and category.

Additional functionality includes:

- Pagination.
- Record limits.
- Duplicate prevention.
- Collection summaries.
- Client-specific statistics.
- Data export.
- Database cleanup.
- Configurable settings.

The server also contains cryptocurrency-related address derivation and balance-checking utilities.

#### Security and Input Validation

`server.security.test.js` contains tests for server-side storage protections.

The tests cover:

- Limiting oversized collection batches.
- Rejecting structurally invalid records.
- Bounding fingerprint JSON payloads.
- Limiting disk-backed records per client.
- Rejecting malformed Base64 data.
- Preventing path traversal in blob storage.

These tests help verify that malformed or oversized event payloads do not bypass the server's storage restrictions.

## Frontend Interface

The frontend is implemented using HTML, CSS, and JavaScript.

It provides the interface for interacting with the server and displaying information associated with connected clients.

### Interface Files

| File | Description |
|---|---|
| `kematian.html` | Defines the frontend layout and interface components. |
| `kematian.css` | Contains the interface styling and visual layout. |
| `kematian.js` | Handles frontend behavior, events, and data presentation. |
| `gen-icons.mjs` | Generates icon assets. |
| `icons.fallback.json` | Contains fallback icon definitions. |

### Client Management

The interface includes client connection information and communication status.

It provides controls for requesting different operations and displaying the corresponding results.

### Data Presentation

The frontend organizes information into separate categories.

It includes:

- Collection summaries.
- Category-specific data views.
- Client statistics.
- Search and pagination controls.
- Export functionality.
- Activity logs.
- Fingerprint information.
- Settings and configuration controls.

Sensitive information can also be hidden or revealed through the interface.

### Export Functionality

The interface includes export controls for individual client data and global data.

The server maintains the underlying records and associated files used by the export functionality.

## Rust Native Component

`rust-extractor/` contains a separate Rust library.

It is configured as a Windows x64 dynamic library and contains three primary source files:

| File | Description |
|---|---|
| `src/lib.rs` | Library entry point and exported functionality. |
| `src/abi.rs` | Native ABI definitions and interoperability structures. |
| `src/payload.rs` | Native payload-related functionality. |
| `src/reflective.rs` | Reflective loading implementation. |

The Rust component provides native functionality alongside the Go implementation.

It is built as a separate library rather than being part of the regular Go package.

## Native Windows Components

The project also includes C and C++ source files for Windows-specific functionality.

| File | Description |
|---|---|
| `bootstrap.c` | Native bootstrap implementation. |
| `key_extractor.cpp` | Native key extraction component. |
| `vendor/injection/ReflectiveLoader.c` | Reflective loading implementation. |
| `vendor/injection/ReflectiveLoader.h` | Reflective loader declarations. |
| `vendor/injection/ReflectiveDLLInjection.h` | Native injection-related definitions. |

These components provide lower-level Windows functionality that is separate from the higher-level Go recovery modules.

## Project Structure

| File / Directory | Description |
|---|---|
| `bootstrap.c` | Native Windows bootstrap component. |
| `build.bat` | Windows build orchestration script. |
| `build.sh` | Cross-platform build orchestration script. |
| `devtool.bat` | Development utility script. |
| `update.bat` | Update utility script. |
| `config.json` | Plugin metadata and configuration. |
| `package.json` | JavaScript dependencies and project metadata. |
| `server.src.js` | JavaScript backend and database management. |
| `server.security.test.js` | Server-side security and validation tests. |
| `kematian.html` | Frontend HTML. |
| `kematian.css` | Frontend styling. |
| `kematian.js` | Frontend application logic. |
| `gen-icons.mjs` | Icon generation utility. |
| `icons.fallback.json` | Fallback icon definitions. |
| `key_extractor.cpp` | Native C++ component. |
| `native/main.go` | Main Go plugin implementation. |
| `native/exports_windows.go` | Windows plugin exports and callback interface. |
| `native/recovery/` | Main recovery subsystem. |
| `native/recovery/browser/` | Browser configuration and profile discovery. |
| `native/recovery/chromium/` | Chromium-family browser support. |
| `native/recovery/firefox/` | Firefox-specific support. |
| `native/recovery/crypto/` | Platform-specific cryptographic functionality. |
| `native/recovery/db/` | Database utilities. |
| `native/recovery/discord/` | Discord-related functionality. |
| `native/recovery/fingerprint/` | System and browser fingerprinting. |
| `native/recovery/platform/` | Platform-specific native functionality. |
| `native/recovery/scanner/` | File, application, wallet, and configuration discovery. |
| `native/recovery/roblox/` | Roblox-related functionality. |
| `native/recovery/types/` | Shared data structures. |
| `native/recovery/ziputil/` | ZIP archive utilities. |
| `native/cmd/devtool/` | Go development utility. |
| `rust-extractor/` | Rust native library. |
| `vendor/injection/` | Native reflective loading components. |
| `to-do.txt` | Project development notes. |

## Technologies

| Technology | Purpose |
|---|---|
| Go | Main native plugin and recovery engine. |
| Rust | Separate native Windows library. |
| C | Native bootstrap functionality. |
| C++ | Additional Windows-specific native functionality. |
| JavaScript | Server-side processing and frontend logic. |
| Bun | JavaScript runtime and build tooling. |
| SQLite | Persistent structured data storage. |
| LevelDB | Database support. |
| HTML / CSS | Frontend interface. |
| Cargo | Rust dependency and build management. |
| Go Modules | Go dependency management. |

## Build System

The repository includes separate build scripts for Windows and Unix-like environments.

The build system coordinates the native and JavaScript components.

The scripts contain build stages for:

- Rust library compilation.
- Go shared-library compilation.
- Platform-specific compiler selection.
- JavaScript server bundling.
- Native dependency integration.

The Go component is configured to produce a C-compatible shared library, while the JavaScript server is bundled separately using Bun.

The Rust component has its own Cargo project and Windows x64 target configuration.

## Security Notice

Kematian contains security-sensitive functionality involving browser credentials, authentication data, application secrets, cryptocurrency wallet information, and native Windows loading mechanisms.

This software should only be examined or operated in isolated environments with explicit authorization. Accessing or collecting credentials, tokens, or private data belonging to other users or systems without permission is not appropriate.

---

*Kematian — Modular Native Recovery and Data Processing Framework.*