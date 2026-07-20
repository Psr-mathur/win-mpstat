package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"win-mpstat/pkg/output"
	"win-mpstat/pkg/sysinfo"
)

const version = "1.0.0"

func main() {
	var (
		cpuFlag     string
		noColorFlag bool
		helpFlag    bool
		verFlag     bool
	)

	flag.StringVar(&cpuFlag, "P", "ALL", "Specify CPU core(s) to monitor ('ALL', '0', '0,1', '0-3')")
	flag.BoolVar(&noColorFlag, "n", false, "Disable ANSI color output")
	flag.BoolVar(&noColorFlag, "no-color", false, "Disable ANSI color output")
	flag.BoolVar(&helpFlag, "h", false, "Show usage help")
	flag.BoolVar(&helpFlag, "help", false, "Show usage help")
	flag.BoolVar(&verFlag, "v", false, "Show version")
	flag.BoolVar(&verFlag, "version", false, "Show version")

	flag.Usage = func() {
		fmt.Printf("win-mpstat v%s - Fast mpstat alternative for Windows\n\n", version)
		fmt.Println("Usage:")
		fmt.Println("  win-mpstat [options] [interval_seconds] [count]")
		fmt.Println("\nExamples:")
		fmt.Println("  win-mpstat              # Polls every 1 sec indefinitely")
		fmt.Println("  win-mpstat 2            # Polls every 2 sec indefinitely")
		fmt.Println("  win-mpstat 1 5          # Polls every 1 sec, runs 5 times")
		fmt.Println("  win-mpstat -P 0 1 5     # Polls core 0 every 1 sec, 5 times")
		fmt.Println("  win-mpstat -P ALL -n    # Monitor all cores without ANSI color")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
	}

	flag.Parse()

	if helpFlag {
		flag.Usage()
		os.Exit(0)
	}

	if verFlag {
		fmt.Printf("win-mpstat version %s\n", version)
		os.Exit(0)
	}

	// Parse positional interval and count
	intervalSec := 1.0
	count := 0 // 0 means infinite

	posArgs := flag.Args()
	if len(posArgs) >= 1 {
		val, err := strconv.ParseFloat(posArgs[0], 64)
		if err == nil && val > 0 {
			intervalSec = val
		} else {
			fmt.Fprintf(os.Stderr, "Invalid interval '%s': defaulting to 1s\n", posArgs[0])
		}
	}

	if len(posArgs) >= 2 {
		val, err := strconv.Atoi(posArgs[1])
		if err == nil && val > 0 {
			count = val
		} else {
			fmt.Fprintf(os.Stderr, "Invalid count '%s': defaulting to infinite\n", posArgs[1])
		}
	}

	collector, err := sysinfo.NewCollector()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Initialization error: %v\n", err)
		os.Exit(1)
	}

	formatter, err := output.NewFormatter(noColorFlag, cpuFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Formatter error: %v\n", err)
		os.Exit(1)
	}

	// Catch SIGINT / SIGTERM for clean summary output on Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	overview := sysinfo.GetSystemOverview()
	formatter.PrintHeader(overview)

	intervalDuration := time.Duration(intervalSec * float64(time.Second))
	ticker := time.NewTicker(intervalDuration)
	defer ticker.Stop()

	iterations := 0

	for {
		select {
		case <-sigChan:
			formatter.PrintSummary()
			os.Exit(0)
		case <-ticker.C:
			timestamp := time.Now().Format("15:04:05 PM")
			stats, err := collector.Collect()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Collection error: %v\n", err)
				continue
			}

			for _, stat := range stats {
				formatter.PrintRow(timestamp, stat)
			}

			iterations++
			if count > 0 && iterations >= count {
				formatter.PrintSummary()
				os.Exit(0)
			}
		}
	}
}
