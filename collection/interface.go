package collection

import (
	"fmt"
	"strings"

	"github.com/shirou/gopsutil/v4/net"
)

// GetInterfaceDetails grabs network metrics, ignoring loopbacks and tunnels,
// but keeping idle/dead interfaces as they are critical for outage monitoring.
func GetInterfaceDetails() (map[string]InterfaceStats, error) {
	netIO, err := net.IOCounters(true)
	if err != nil {
		return nil, fmt.Errorf("failed to gather network metrics: %w", err)
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to gather network metrics: %w", err)
	}
	
	// fmt.Printf("%+v", netIO)

	interfaceMap := make(map[string]InterfaceStats)
	for _, io := range netIO {
		name := strings.ToLower(io.Name)

		// Cross-platform noise filter. 
		// Windows loopbacks often contain "loopback" or "isatap".
		// Linux/Mac use "lo", "lo0", "utun", etc.
		if strings.Contains(name, "lo") ||
			strings.Contains(name, "loop") || 
			strings.HasPrefix(name, "v") {
			continue
		}

		// Save the interface regardless of its current traffic state
		interfaceMap[io.Name] = InterfaceStats{
			In:  io.BytesRecv,
			Out: io.BytesSent,
		}
	}

	return interfaceMap, nil
}
