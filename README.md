# win-mpstat

A lightweight, superfast, zero-dependency CLI tool in Go for Windows that acts as a modern alternative to the Linux `mpstat` utility.

## Features

- **Ultra Low Overhead**: Sub-millisecond polling using direct NT API syscalls (`NtQuerySystemInformation`).
- **No WMI / No CGO**: Pure Go (`CGO_ENABLED=0`) zero-dependency implementation.
- **Detailed Core Metrics**: Tracks `%usr`, `%sys`, `%dpc`, `%irq`, and `%idle` for individual cores and total CPU `all`.
- **Standard mpstat CLI Syntax**: Works with `win-mpstat [interval] [count]` and `-P` flags.
- **ANSI Terminal Colors**: Color-coded CPU load indicators (Green / Yellow / Red) with Windows Virtual Terminal support.
- **Average Statistics**: Calculates and prints average performance metrics when run with a target count or interrupted via `Ctrl+C`.

---

## Installation & Build

### Prerequisites
- Go 1.22+ installed on Windows.

### Build Executable
To produce a lightweight, standalone Windows binary with symbols stripped:

```powershell
$env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o win-mpstat.exe main.go
```

---

## Usage Syntax

```text
win-mpstat [options] [interval_seconds] [count]
```

### Options

| Flag | Description |
| --- | --- |
| `-P <cpu>` | Specify CPU core(s) to monitor (`ALL`, `0`, `0,1`, `0-3`). Default: `ALL`. |
| `-n`, `--no-color` | Disable ANSI color output (also respects `NO_COLOR` env var). |
| `-h`, `--help` | Display help menu. |
| `-v`, `--version` | Display version information. |

---

## Examples

```powershell
# Poll all CPU cores every 1 second indefinitely
.\win-mpstat.exe

# Poll every 2 seconds indefinitely
.\win-mpstat.exe 2

# Poll every 1 second, 5 times, then print summary averages
.\win-mpstat.exe 1 5

# Monitor only CPU Core 0 every 1 second for 5 counts
.\win-mpstat.exe -P 0 1 5

# Monitor cores 0 and 2 without ANSI colors
.\win-mpstat.exe -P 0,2 -n 1 10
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

## License

MIT License.
