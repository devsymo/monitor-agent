package collection

import (
	"fmt"
	"strings"

	"github.com/shirou/gopsutil/v4/disk"
)

// GetDiskDetails auto-discovers physical user partitions and drives (Cross-Platform).
func GetDiskDetails() (map[string]DiskStats, error) {
	// all=false tells gopsutil to ignore virtual filesystems at the OS API level
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch system partitions: %w", err)
	}

	// fmt.Printf("partitions: %+v", partitions)

	diskMap := make(map[string]DiskStats)

	for _, p := range partitions {
		fs := strings.ToLower(p.Fstype)
		
		// Cross-platform check: skip known virtual/pseudo filesystems and CD drives.
		// Windows partitions (NTFS, FAT32) pass through this filter naturally.
		if fs == "tmpfs" || fs == "devtmpfs" || fs == "proc" || fs == "sysfs" || 
			fs == "overlay" || fs == "squashfs" || fs == "cdfs" {
			continue
		}

		usage, err := disk.Usage(p.Mountpoint)
		if err != nil {
			// Skip unreadable drives (e.g., empty SD card slots or locked volumes)
			continue
		}

		// On Windows, p.Mountpoint will be "C:", "D:", etc.
		// On Linux/Mac, it will be "/", "/var", etc.
		diskMap[p.Mountpoint] = DiskStats{
			Total: usage.Total,
			Free:  usage.Free,
			Used:  usage.Used,
		}
	}

	return diskMap, nil
}
