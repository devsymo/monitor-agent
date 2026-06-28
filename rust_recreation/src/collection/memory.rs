use sysinfo::System;

use crate::collection::types::MemoryStats;

/// Reads virtual memory footprints.
pub fn get_memory_details() -> anyhow::Result<MemoryStats> {
    let mut sys = System::new();
    sys.refresh_memory();

    Ok(MemoryStats {
        total: sys.total_memory(),
        used: sys.used_memory(),
        available: sys.available_memory(),
    })
}
