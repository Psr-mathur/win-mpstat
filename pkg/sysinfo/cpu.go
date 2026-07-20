package sysinfo

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const systemProcessorPerformanceInformation = 8

// SystemProcessorPerformanceInfo matches the NT API SYSTEM_PROCESSOR_PERFORMANCE_INFORMATION structure.
// Total size: 48 bytes on 64-bit Windows.
type SystemProcessorPerformanceInfo struct {
	IdleTime       int64
	KernelTime     int64
	UserTime       int64
	DpcTime        int64
	InterruptTime  int64
	InterruptCount uint32
	_              uint32 // Padding for 8-byte struct alignment on x64
}

// CPUStats holds percentage metrics for a CPU core or 'all'.
type CPUStats struct {
	CPU    string
	User   float64 // %usr
	System float64 // %sys
	DPC    float64 // %dpc
	IRQ    float64 // %irq
	Idle   float64 // %idle
}

// SystemOverview holds static info about the machine.
type SystemOverview struct {
	Hostname string
	OSInfo   string
	Arch     string
	NumCPUs  int
}

type Collector struct {
	numCPUs                      int
	procNtQuerySystemInformation *windows.LazyProc
	prevBuf                      []SystemProcessorPerformanceInfo
	currBuf                      []SystemProcessorPerformanceInfo
	initialized                  bool
}

func NewCollector() (*Collector, error) {
	if unsafe.Sizeof(SystemProcessorPerformanceInfo{}) != 48 {
		return nil, fmt.Errorf("invalid struct alignment: expected 48 bytes, got %d", unsafe.Sizeof(SystemProcessorPerformanceInfo{}))
	}

	modntdll := windows.NewLazySystemDLL("ntdll.dll")
	procNtQuery := modntdll.NewProc("NtQuerySystemInformation")
	if err := procNtQuery.Find(); err != nil {
		return nil, fmt.Errorf("failed to locate NtQuerySystemInformation: %w", err)
	}

	numCPUs := runtime.NumCPU()
	if numCPUs < 1 {
		numCPUs = 1
	}

	c := &Collector{
		numCPUs:                      numCPUs,
		procNtQuerySystemInformation: procNtQuery,
		prevBuf:                      make([]SystemProcessorPerformanceInfo, numCPUs),
		currBuf:                      make([]SystemProcessorPerformanceInfo, numCPUs),
	}

	// Initial sample to prime buffers
	if err := c.fetchRaw(&c.prevBuf); err != nil {
		return nil, err
	}
	c.initialized = true
	return c, nil
}

func (c *Collector) NumCPUs() int {
	return c.numCPUs
}

func GetSystemOverview() SystemOverview {
	host, err := os.Hostname()
	if err != nil {
		host = "localhost"
	}
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x86_64"
	}
	return SystemOverview{
		Hostname: host,
		OSInfo:   "Windows",
		Arch:     arch,
		NumCPUs:  runtime.NumCPU(),
	}
}

func (c *Collector) fetchRaw(buf *[]SystemProcessorPerformanceInfo) error {
	var returnLen uint32
	expectedSize := uintptr(len(*buf)) * unsafe.Sizeof(SystemProcessorPerformanceInfo{})

	r1, _, err := c.procNtQuerySystemInformation.Call(
		uintptr(systemProcessorPerformanceInformation),
		uintptr(unsafe.Pointer(&(*buf)[0])),
		expectedSize,
		uintptr(unsafe.Pointer(&returnLen)),
	)
	if r1 != 0 {
		return fmt.Errorf("NtQuerySystemInformation failed (status 0x%X): %v", r1, err)
	}

	returnedCores := int(returnLen / uint32(unsafe.Sizeof(SystemProcessorPerformanceInfo{})))
	if returnedCores > c.numCPUs {
		// If system has more cores than runtime.NumCPU(), expand buffers
		c.numCPUs = returnedCores
		*buf = make([]SystemProcessorPerformanceInfo, returnedCores)
		return c.fetchRaw(buf)
	}
	return nil
}

// Collect returns the calculated CPUStats for all cores and the 'all' summary.
func (c *Collector) Collect() ([]CPUStats, error) {
	if err := c.fetchRaw(&c.currBuf); err != nil {
		return nil, err
	}

	stats := make([]CPUStats, 0, c.numCPUs+1)

	var totalIdle, totalKernel, totalUser, totalDpc, totalIrq int64

	for i := 0; i < c.numCPUs; i++ {
		prev := c.prevBuf[i]
		curr := c.currBuf[i]

		idleDelta := curr.IdleTime - prev.IdleTime
		kernelDelta := curr.KernelTime - prev.KernelTime
		userDelta := curr.UserTime - prev.UserTime
		dpcDelta := curr.DpcTime - prev.DpcTime
		irqDelta := curr.InterruptTime - prev.InterruptTime

		totalDelta := kernelDelta + userDelta

		totalIdle += idleDelta
		totalKernel += kernelDelta
		totalUser += userDelta
		totalDpc += dpcDelta
		totalIrq += irqDelta

		coreStat := calcPercentages(fmt.Sprintf("%d", i), idleDelta, kernelDelta, userDelta, dpcDelta, irqDelta, totalDelta)
		stats = append(stats, coreStat)
	}

	// Calculate aggregate 'all'
	allTotalDelta := totalKernel + totalUser
	allStat := calcPercentages("all", totalIdle, totalKernel, totalUser, totalDpc, totalIrq, allTotalDelta)

	// Prepend 'all' summary to output slice
	result := make([]CPUStats, 0, len(stats)+1)
	result = append(result, allStat)
	result = append(result, stats...)

	// Copy currBuf to prevBuf for next iteration without allocations
	copy(c.prevBuf, c.currBuf)

	return result, nil
}

func calcPercentages(name string, idle, kernel, user, dpc, irq, total int64) CPUStats {
	if total <= 0 {
		return CPUStats{
			CPU:    name,
			User:   0.0,
			System: 0.0,
			DPC:    0.0,
			IRQ:    0.0,
			Idle:   100.0,
		}
	}

	t := float64(total)

	// In Windows NT API, KernelTime includes IdleTime, DpcTime, and InterruptTime.
	// Pure system time = kernel - idle - dpc - irq
	pureSys := kernel - idle - dpc - irq
	if pureSys < 0 {
		pureSys = 0
	}

	usrPct := (float64(user) / t) * 100.0
	sysPct := (float64(pureSys) / t) * 100.0
	dpcPct := (float64(dpc) / t) * 100.0
	irqPct := (float64(irq) / t) * 100.0
	idlePct := (float64(idle) / t) * 100.0

	// Clamp values to valid ranges
	usrPct = clamp(usrPct)
	sysPct = clamp(sysPct)
	dpcPct = clamp(dpcPct)
	irqPct = clamp(irqPct)
	idlePct = clamp(idlePct)

	return CPUStats{
		CPU:    name,
		User:   usrPct,
		System: sysPct,
		DPC:    dpcPct,
		IRQ:    irqPct,
		Idle:   idlePct,
	}
}

func clamp(val float64) float64 {
	if val < 0.0 {
		return 0.0
	}
	if val > 100.0 {
		return 100.0
	}
	return val
}
