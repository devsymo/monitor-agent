pub mod types;
mod cpu;
mod disk;
mod interface;
mod memory;

use crate::collection::types::HostData;

/// Collects all host metrics sequentially, short-circuiting on first error.
pub fn collect_host_metrics() -> anyhow::Result<HostData> {
    Ok(HostData {
        cpu: cpu::get_cpu_details()?,
        memory: memory::get_memory_details()?,
        disk: disk::get_disk_details()?,
        interface: interface::get_interface_details()?,
    })
}
