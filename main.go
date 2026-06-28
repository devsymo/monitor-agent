package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/devsymo/monitor_agent/collection"
)

func main() {
	// Get device hostname
	hostname, err := os.Hostname()
	if err != nil {
		log.Fatalf("Error getting hostname: %v", err)
	}

	// Gather metrics using gopsutil
	hostData, err := collection.CollectHostMetrics()
	if err != nil {
		log.Fatalf("Error collecting metrics: %v", err)
	}

	// Assign the gathered stats to a specific hostname key in your map
	metricsPayload := collection.HostMetrics{
		hostname:             hostData,
	}

	// Marshal to JSON to prove it matches your desired schema perfectly
	jsonBytes, err := json.MarshalIndent(metricsPayload, "", "  ")
	if err != nil {
		log.Fatalf("JSON marshaling failed: %v", err)
	}

	fmt.Println(string(jsonBytes))
}
