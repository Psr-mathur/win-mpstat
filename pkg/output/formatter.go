package output

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"win-mpstat/pkg/sysinfo"
)

// Terminal Color ANSI Constants
const (
	Reset       = "\033[0m"
	Bold        = "\033[1m"
	Dim         = "\033[2m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorRed    = "\033[31;1m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[90m"
)

type Formatter struct {
	noColor      bool
	cpuFilter    map[string]bool
	filterAll    bool
	defaultOnly  bool
	accumStats   map[string]*sysinfo.CPUStats
	sampleCounts map[string]int
}

func NewFormatter(noColor bool, cpuParam string) (*Formatter, error) {
	// Enable Virtual Terminal Processing for Windows ANSI colors
	if !noColor {
		enableVTMode()
	}

	// Check NO_COLOR env var
	if os.Getenv("NO_COLOR") != "" {
		noColor = true
	}

	filterMap := make(map[string]bool)
	filterAll := false
	defaultOnly := false

	param := strings.TrimSpace(strings.ToUpper(cpuParam))
	if param == "" {
		defaultOnly = true
	} else if param == "ALL" {
		filterAll = true
	} else {
		// Support comma-separated IDs or ranges (e.g., "0,1" or "0-3")
		parts := strings.Split(param, ",")
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if strings.Contains(part, "-") {
				rangeParts := strings.Split(part, "-")
				if len(rangeParts) == 2 {
					start, err1 := strconv.Atoi(rangeParts[0])
					end, err2 := strconv.Atoi(rangeParts[1])
					if err1 == nil && err2 == nil && start <= end {
						for i := start; i <= end; i++ {
							filterMap[fmt.Sprintf("%d", i)] = true
						}
						continue
					}
				}
			}
			filterMap[part] = true
		}
	}

	return &Formatter{
		noColor:      noColor,
		cpuFilter:    filterMap,
		filterAll:    filterAll,
		defaultOnly:  defaultOnly,
		accumStats:   make(map[string]*sysinfo.CPUStats),
		sampleCounts: make(map[string]int),
	}, nil
}

func enableVTMode() {
	var handle windows.Handle
	var mode uint32

	handle = windows.Handle(os.Stdout.Fd())
	if err := windows.GetConsoleMode(handle, &mode); err == nil {
		mode |= windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
		_ = windows.SetConsoleMode(handle, mode)
	}
}

func (f *Formatter) PrintHeader(overview sysinfo.SystemOverview) {
	now := time.Now()
	dateStr := now.Format("01/02/2006")
	header := fmt.Sprintf("%s (%s)\t%s\t_%s_\t(%d CPU)",
		overview.OSInfo,
		overview.Hostname,
		dateStr,
		overview.Arch,
		overview.NumCPUs,
	)

	if !f.noColor {
		fmt.Printf("%s%s%s\n\n", ColorCyan, header, Reset)
	} else {
		fmt.Printf("%s\n\n", header)
	}
	f.PrintTableHeader("CPU")
}

func (f *Formatter) PrintTableHeader(firstColLabel string) {
	if !f.noColor {
		fmt.Printf("%s%-11s %-6s %7s %7s %7s %7s %7s%s\n",
			Bold,
			firstColLabel,
			"CPU",
			"%usr",
			"%sys",
			"%dpc",
			"%irq",
			"%idle",
			Reset,
		)
	} else {
		fmt.Printf("%-11s %-6s %7s %7s %7s %7s %7s\n",
			firstColLabel,
			"CPU",
			"%usr",
			"%sys",
			"%dpc",
			"%irq",
			"%idle",
		)
	}
}

func (f *Formatter) PrintRow(timestamp string, stat sysinfo.CPUStats) {
	if !f.shouldDisplay(stat.CPU) {
		return
	}

	f.accumulate(stat)

	load := 100.0 - stat.Idle
	color := f.getLoadColor(load)

	if !f.noColor {
		fmt.Printf("%-11s %s%-6s %7.2f %7.2f %7.2f %7.2f %7.2f%s\n",
			timestamp,
			color,
			stat.CPU,
			stat.User,
			stat.System,
			stat.DPC,
			stat.IRQ,
			stat.Idle,
			Reset,
		)
	} else {
		fmt.Printf("%-11s %-6s %7.2f %7.2f %7.2f %7.2f %7.2f\n",
			timestamp,
			stat.CPU,
			stat.User,
			stat.System,
			stat.DPC,
			stat.IRQ,
			stat.Idle,
		)
	}
}

func (f *Formatter) PrintSummary() {
	if len(f.sampleCounts) == 0 {
		return
	}

	fmt.Println()
	f.PrintTableHeader("Average:")

	// Sort CPUs logically: 'all' first, then numeric cores 0, 1, 2...
	cpus := make([]string, 0, len(f.accumStats))
	for cpu := range f.accumStats {
		cpus = append(cpus, cpu)
	}
	sort.Slice(cpus, func(i, j int) bool {
		if cpus[i] == "all" {
			return true
		}
		if cpus[j] == "all" {
			return false
		}
		ni, err1 := strconv.Atoi(cpus[i])
		nj, err2 := strconv.Atoi(cpus[j])
		if err1 == nil && err2 == nil {
			return ni < nj
		}
		return cpus[i] < cpus[j]
	})

	for _, cpu := range cpus {
		count := float64(f.sampleCounts[cpu])
		if count == 0 {
			continue
		}
		acc := f.accumStats[cpu]
		avgStat := sysinfo.CPUStats{
			CPU:    cpu,
			User:   acc.User / count,
			System: acc.System / count,
			DPC:    acc.DPC / count,
			IRQ:    acc.IRQ / count,
			Idle:   acc.Idle / count,
		}

		load := 100.0 - avgStat.Idle
		color := f.getLoadColor(load)

		if !f.noColor {
			fmt.Printf("%s%-11s %-6s %7.2f %7.2f %7.2f %7.2f %7.2f%s\n",
				Bold,
				"Average:",
				cpu,
				avgStat.User,
				avgStat.System,
				avgStat.DPC,
				avgStat.IRQ,
				avgStat.Idle,
				color, // keep highlight
			)
			fmt.Print(Reset)
		} else {
			fmt.Printf("%-11s %-6s %7.2f %7.2f %7.2f %7.2f %7.2f\n",
				"Average:",
				cpu,
				avgStat.User,
				avgStat.System,
				avgStat.DPC,
				avgStat.IRQ,
				avgStat.Idle,
			)
		}
	}
}

func (f *Formatter) shouldDisplay(cpu string) bool {
	if f.defaultOnly {
		return cpu == "all"
	}
	if f.filterAll {
		return true
	}
	if cpu == "all" {
		return true
	}
	return f.cpuFilter[cpu]
}

func (f *Formatter) accumulate(stat sysinfo.CPUStats) {
	acc, exists := f.accumStats[stat.CPU]
	if !exists {
		acc = &sysinfo.CPUStats{CPU: stat.CPU}
		f.accumStats[stat.CPU] = acc
	}
	acc.User += stat.User
	acc.System += stat.System
	acc.DPC += stat.DPC
	acc.IRQ += stat.IRQ
	acc.Idle += stat.Idle

	f.sampleCounts[stat.CPU]++
}

func (f *Formatter) getLoadColor(load float64) string {
	if f.noColor {
		return ""
	}
	if load >= 85.0 {
		return ColorRed
	} else if load >= 50.0 {
		return ColorYellow
	}
	return ColorGreen
}
