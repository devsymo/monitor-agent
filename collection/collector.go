package collection

// CollectHostMetrics acts as the central router, combining all component calculations.
func CollectHostMetrics() (HostData, error) {
	var data HostData
	var err error

	data.CPU, err = GetCPUDetails()
	if err != nil {
		return data, err
	}

	data.Memory, err = GetMemoryDetails()
	if err != nil {
		return data, err
	}

	data.Disk, err = GetDiskDetails()
	if err != nil {
		return data, err
	}

	data.Interface, err = GetInterfaceDetails()
	if err != nil {
		return data, err
	}

	return data, nil
}
