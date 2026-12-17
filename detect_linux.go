package device

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

const kibPerGiB = 1024 * 1024

// Detect reads the host's logical CPU count (the browser's own answer is frontend.Detect) and current RAM (total and available) from /proc/meminfo.
func Detect() (Profile, error) {
	p := Profile{
		Secure: true,
		Cores:  runtime.NumCPU(),
	}
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return p, err
	}
	var totalKiB, availKiB, freeKiB uint64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalKiB = v
		case "MemAvailable:":
			availKiB = v
		case "MemFree:":
			freeKiB = v
		}
	}
	if totalKiB > 0 {
		p.MemoryGB = float64(totalKiB) / kibPerGiB
	}
	if availKiB == 0 {
		availKiB = freeKiB
	}
	if availKiB > 0 {
		p.AvailableMemoryGB = float64(availKiB) / kibPerGiB
	}
	return p, nil
}
