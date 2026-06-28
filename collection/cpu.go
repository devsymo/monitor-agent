package collection

import (
	"fmt"
	"strconv"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

// GetCPUDetails queries system cores and calculates utilization over a sampling period.
func GetCPUDetails() (map[string]CPUUtilization, error) {
	// Sample over 200 milliseconds to calculate the active delta
	cpuPercents, err := cpu.Percent(200*time.Millisecond, false)
	if err != nil {
		return nil, fmt.Errorf("failed to gather cpu metrics: %w", err)
	}

	cpuMap := make(map[string]CPUUtilization)
	for coreID, percent := range cpuPercents {
		cpuMap[strconv.Itoa(coreID)] = CPUUtilization{
			Utilization: percent,
		}
	}

	return cpuMap, nil
}
