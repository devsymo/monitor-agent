package collection

// HostMetrics represents the top-level structure mapping hostnames to their metrics.
type HostMetrics map[string]HostData

// HostData holds all collected metrics for a specific machine.
type HostData struct {
	CPU       map[string]CPUUtilization `json:"cpu"`
	Disk      map[string]DiskStats      `json:"disk"`
	Interface map[string]InterfaceStats `json:"interface"`
	Memory    MemoryStats               `json:"memory"`
}

type CPUUtilization struct {
	Utilization float64 `json:"utilization"`
}

type DiskStats struct {
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
	Used  uint64 `json:"used"`
}

type InterfaceStats struct {
	In  uint64 `json:"in"`
	Out uint64 `json:"out"`
}

type MemoryStats struct {
	Total     uint64 `json:"total"`
	Used      uint64 `json:"used"`
	Available uint64 `json:"available"`
}
