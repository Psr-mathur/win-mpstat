# win-mpstat

A lightweight, superfast CLI tool for Windows that acts as a modern alternative to the Linux `mpstat` utility.

---

## Features

- **Ultra Low Overhead**: Sub-millisecond polling using direct NT API syscalls (`NtQuerySystemInformation`).
- **Zero WMI & Pure Go**: Zero CGO dependencies or WMI latency overhead.
- **Detailed Core Metrics**: Tracks `%usr`, `%sys`, `%dpc`, `%irq`, and `%idle` for individual cores and total CPU aggregate (`all`).
- **Standard mpstat CLI Syntax**: Accepts `win-mpstat [interval] [count]` and `-P` flags.
- **ANSI Terminal Colors**: Color-coded CPU load indicators (Green / Yellow / Red) with Windows Virtual Terminal support.
- **Average Statistics**: Calculates and prints summary average performance metrics when run with a target count or interrupted via `Ctrl+C`.

---

## Installation

### Option 1: Using the Windows Installer (Recommended)

1. Download and run `mpstat-installer.exe` from the latest release.
2. The installer will automatically:
   - Install `win-mpstat.exe` to `%LOCALAPPDATA%\Programs\win-mpstat`.
   - Create an `mpstat.cmd` shim so both `win-mpstat` and `mpstat` work in your terminal.
   - Add the installation directory to your User `PATH`.
3. Open a **new** PowerShell or CMD window and run:
   ```powershell
   mpstat 1
   ```

---

### Option 2: Go Global Install

If you have Go installed on Windows, you can install directly to your `%GOPATH%\bin`:

```powershell
go install -ldflags="-s -w" github.com/Psr-mathur/win-mpstat@latest
Copy-Item "$env:GOPATH\bin\win-mpstat.exe" "$env:GOPATH\bin\mpstat.exe" -Force
```

---

## Usage Syntax

After installation, you can invoke the utility using either `mpstat` or `win-mpstat`:

```text
mpstat [options] [interval_seconds] [count]
# or
win-mpstat [options] [interval_seconds] [count]
```

### Options

| Flag | Description |
| --- | --- |
| `-P <cpu>` | Specify CPU core(s) to monitor (`ALL`, `0`, `0,1`, `0-3`). Default: reports aggregate `all` CPU. |
| `-n`, `--no-color` | Disable ANSI color output (also respects `NO_COLOR` env var). |
| `-h`, `--help` | Display help menu. |
| `-v`, `--version` | Display version information. |

---

## Examples

```powershell
# Report overall CPU 'all' every 1 second indefinitely
mpstat 1

# Report overall CPU 'all' every 2 seconds for 5 iterations
mpstat 2 5

# Report ALL individual CPU cores + 'all' aggregate every 1 second, 3 times
mpstat -P ALL 1 3

# Monitor only CPU Core 0 every 1 second for 5 iterations
mpstat -P 0 1 5

# Monitor cores 0 and 2 every 1 second without ANSI colors
mpstat -P 0,2 -n 1 10
```

---

## Metric Definitions

| Metric | Description |
| --- | --- |
| `%usr` | Percentage of CPU utilization spent at the user level (application level). |
| `%sys` | Percentage of CPU utilization spent at the system (kernel) level. |
| `%dpc` | Percentage of CPU time spent processing Deferred Procedure Calls (DPC). |
| `%irq` | Percentage of CPU time spent servicing hardware interrupts. |
| `%idle` | Percentage of time that the CPU core was idle. |

---

## Uninstallation

If installed via `mpstat-installer.exe`:
- Go to **Windows Settings** > **Apps** > **Installed Apps**.
- Search for `win-mpstat` and click **Uninstall**.
- The uninstaller cleans up files, shims, and removes the entry from User `PATH`.

---

## License

MIT License.
