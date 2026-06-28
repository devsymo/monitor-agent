use std::collections::HashMap;

use sysinfo::Networks;

use crate::collection::types::InterfaceStats;

/// Grabs network counters, ignoring loopbacks and virtual interfaces.
pub fn get_interface_details() -> anyhow::Result<HashMap<String, InterfaceStats>> {
    let networks = Networks::new_with_refreshed_list();
    // Networks implements Deref<Target = HashMap<String, NetworkData>>.

    let interface_map = networks
        .iter()
        .filter_map(|(name, data)| {
            let lower = name.to_lowercase();
            if lower.contains("lo") || lower.contains("loop") || lower.starts_with('v') {
                return None;
            }
            Some((
                name.clone(),
                InterfaceStats {
                    in_bytes: data.total_received(),
                    out_bytes: data.total_transmitted(),
                },
            ))
        })
        .collect();

    Ok(interface_map)
}
