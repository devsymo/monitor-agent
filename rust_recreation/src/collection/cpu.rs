use std::collections::HashMap;
use std::thread::sleep;
use std::time::Duration;

use sysinfo::System;

use crate::collection::types::CpuUtilization;

/// Samples CPU utilization over 200ms and returns per-core values.
pub fn get_cpu_details() -> anyhow::Result<HashMap<String, CpuUtilization>> {
    let mut sys = System::new();

    // First snapshot establishes the baseline.
    sys.refresh_cpu_usage();

    sleep(Duration::from_millis(200));

    // Second snapshot gives us the delta utilisation over the interval.
    sys.refresh_cpu_usage();

    Ok(sys
        .cpus()
        .iter()
        .enumerate()
        .map(|(i, c)| {
            (
                i.to_string(),
                CpuUtilization {
                    utilization: c.cpu_usage() as f64,
                },
            )
        })
        .collect())
}
