use std::collections::HashMap;

use serde::Serialize;

/// Top-level structure mapping hostnames to their metrics.
pub type HostMetrics = HashMap<String, HostData>;

/// All collected metrics for a specific machine.
#[derive(Serialize)]
pub struct HostData {
    pub cpu: HashMap<String, CpuUtilization>,
    pub disk: HashMap<String, DiskStats>,
    pub interface: HashMap<String, InterfaceStats>,
    pub memory: MemoryStats,
}

#[derive(Serialize)]
pub struct CpuUtilization {
    pub utilization: f64,
}

#[derive(Serialize)]
pub struct DiskStats {
    pub total: u64,
    pub free: u64,
    pub used: u64,
}

#[derive(Serialize)]
pub struct InterfaceStats {
    #[serde(rename = "in")]
    pub in_bytes: u64,
    #[serde(rename = "out")]
    pub out_bytes: u64,
}

#[derive(Serialize)]
pub struct MemoryStats {
    pub total: u64,
    pub used: u64,
    pub available: u64,
}
