mod collection;

use collection::types::HostMetrics;

fn main() -> anyhow::Result<()> {
    let hostname = hostname::get()
        .map_err(|e| anyhow::anyhow!("Error getting hostname: {e}"))?;

    let hostname = hostname.to_string_lossy().to_string();

    let host_data = collection::collect_host_metrics()?;

    let mut payload = HostMetrics::new();
    payload.insert(hostname, host_data);

    println!("{}", serde_json::to_string_pretty(&payload)?);

    Ok(())
}
