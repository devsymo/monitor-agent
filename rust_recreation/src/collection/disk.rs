use std::collections::HashMap;

use sysinfo::Disks;

use crate::collection::types::DiskStats;

/// Filesystem types to skip — virtual / pseudo / CD filesystems.
const SKIP_FSTYPES: &[&str] = &[
    "tmpfs", "devtmpfs", "proc", "sysfs", "overlay", "squashfs", "cdfs",
];

/// Auto-discovers physical partitions and returns usage per mountpoint.
pub fn get_disk_details() -> anyhow::Result<HashMap<String, DiskStats>> {
    let disks = Disks::new_with_refreshed_list();

    let disk_map = disks
        .list()
        .iter()
        .filter_map(|d| {
            let fs = d.file_system().to_string_lossy().to_lowercase();

            if SKIP_FSTYPES.contains(&fs.as_str()) {
                return None;
            }

            let mount = d.mount_point().to_string_lossy().to_string();

            Some((
                mount,
                DiskStats {
                    total: d.total_space(),
                    free: d.available_space(),
                    used: d.total_space() - d.available_space(),
                },
            ))
        })
        .collect();

    Ok(disk_map)
}
