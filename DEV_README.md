# Developer Guide: `win-mpstat`

This document provides technical documentation, codebase architecture details, build instructions, and developer workflows for `win-mpstat`.

---

## Prerequisites for Developers

- **Go**: Version 1.22+ installed on Windows.
- **Git**: Installed on Windows.
- **Inno Setup 6** *(Optional)*: Required only if you want to build the `.exe` Windows installer. Download from [jrsoftware.org](https://jrsoftware.org/isinfo.php).

---

## Getting Started

### 1. Clone Repository

```powershell
git clone https://github.com/Psr-mathur/win-mpstat.git
cd win-mpstat
```

### 2. Download Dependencies

```powershell
go mod download
```

---

## Building & Running Locally

### Run without building

You can run `main.go` directly using `go run`:

```powershell
# Run with default 1s interval (aggregate 'all')
go run main.go 1

# Run with -P ALL for all cores for 3 counts
go run main.go -P ALL 1 3
```

### Build Standalone Executable

To compile a lightweight Windows binary with debug symbols stripped:

```powershell
$env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o win-mpstat.exe main.go
```

Verify execution:
```powershell
.\win-mpstat.exe 1 3
```

### Build Installer (`mpstat-installer.exe`)

To build the Inno Setup installer installer executable:

1. Ensure `win-mpstat.exe` is built first.
2. Run the Inno Setup Compiler (`ISCC.exe`):

```powershell
# Build binary
$env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o win-mpstat.exe main.go

# Compile Inno Setup installer script
& "C:\Program Files (x86)\Inno Setup 6\ISCC.exe" installer.iss
```

This generates `mpstat-installer.exe` in the root directory.

---

## Architecture & Code Structure

```text
win-mpstat/
├── main.go               # CLI flag parsing, ticker loop, signal handling
├── go.mod                # Go module definition
├── installer.iss         # Inno Setup installer compilation script
├── pkg/
│   ├── sysinfo/
│   │   └── cpu.go        # Windows NT API bindings (NtQuerySystemInformation) & math calculations
│   └── output/
│       └── formatter.go  # ANSI color styling, VT mode setup, table & summary rendering
├── README.md             # End-user documentation
└── DEV_README.md         # Developer documentation (this file)
```

### Technical Highlights

1. **Win32 / NT API Integration (`pkg/sysinfo/cpu.go`)**:
   - Uses `NtQuerySystemInformation` with `SystemProcessorPerformanceInformation` (Class 8).
   - Fetches atomic performance structures (`SystemProcessorPerformanceInfo`, 48 bytes per core) for all processor cores in a single microsecond kernel syscall.
   - Pure Go implementation (`CGO_ENABLED=0`) with zero CGO dependencies.

2. **Zero-Allocation Sampling**:
   - Pre-allocates `prevBuf` and `currBuf` slices once during collector initialization.
   - Reuses buffer memory across ticks to ensure zero memory allocations during polling loops.

3. **Metric Calculations**:
   - Total elapsed CPU ticks per core = $\Delta\text{KernelTime} + \Delta\text{UserTime}$ (since `KernelTime` includes `IdleTime`, `DpcTime`, and `InterruptTime` in Windows kernel structures).
   - `%usr` = $(\Delta\text{User} / \Delta\text{Total}) \times 100$
   - `%idle` = $(\Delta\text{Idle} / \Delta\text{Total}) \times 100$
   - `%dpc` = $(\Delta\text{Dpc} / \Delta\text{Total}) \times 100$
   - `%irq` = $(\Delta\text{Interrupt} / \Delta\text{Total}) \times 100$
   - `%sys` (pure kernel execution) = $((\Delta\text{Kernel} - \Delta\text{Idle} - \Delta\text{Dpc} - \Delta\text{Interrupt}) / \Delta\text{Total}) \times 100$

4. **Terminal Formatting (`pkg/output/formatter.go`)**:
   - Configures Windows Console Virtual Terminal Processing mode (`ENABLE_VIRTUAL_TERMINAL_PROCESSING`) via `windows.SetConsoleMode`.
   - Supports ANSI color coding based on total CPU load:
     - **Green**: Load < 50%
     - **Yellow**: 50% $\le$ Load < 85%
     - **Red**: Load $\ge$ 85%
   - Handles `-P` flag filtering (`ALL`, single IDs, comma lists, or ranges like `0-3`).

---

## Testing & Quality Assurance

### Manual CLI Testing Commands

```powershell
# Test default aggregate 'all' output
go run main.go 1 3

# Test -P ALL output
go run main.go -P ALL 1 3

# Test single core filtering
go run main.go -P 0 1 3

# Test multi-core filtering
go run main.go -P 0,2 1 3

# Test range filtering
go run main.go -P 0-3 1 3

# Test no-color flag
go run main.go -n 1 3
```

---

## License

MIT License.
