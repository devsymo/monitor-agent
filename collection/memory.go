package collection

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"
)

// GetMemoryDetails reads virtual memory footprints.
func GetMemoryDetails() (MemoryStats, error) {
	vMem, err := mem.VirtualMemory()
	if err != nil {
		return MemoryStats{}, fmt.Errorf("failed to gather memory metrics: %w", err)
	}

	return MemoryStats{
		Total:     vMem.Total,
		Used:      vMem.Used,
		Available: vMem.Available,
	}, nil
}
