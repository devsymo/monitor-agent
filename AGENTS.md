
# monitor_agent

Go system metrics collector using `gopsutil/v4`.

## Commands

```sh
go run main.go                 # collect and print host metrics as JSON
go build -o monitor_agent .    # build binary
```

No tests, no lint/formatter config, no makefile.

## Structure

- `main.go` — entrypoint: collects host metrics, wraps in `HostMetrics{hostname: data}`, prints indented JSON
- `collection/` — metric collection package
  - `collector.go` — `CollectHostMetrics()` calls each component getter sequentially
  - `types.go` — data types (`HostMetrics map[string]HostData`, `HostData` with `cpu`/`disk`/`interface`/`memory`)
  - `cpu.go` — `GetCPUDetails()` samples CPU over 200ms via `cpu.Percent`, returns per-core utilization
  - `memory.go` — `GetMemoryDetails()` wraps `mem.VirtualMemory`
  - `disk.go` — `GetDiskDetails()` filters out `tmpfs`/`devtmpfs`/`proc`/`sysfs`/`overlay`/`squashfs`/`cdfs`, skips unreadable mountpoints
  - `interface.go` — `GetInterfaceDetails()` filters loopback (`lo`, `loop`, `v` prefix) interfaces
- `output.json` — example output (brackets don't match — illustrative only)

## Quirks

- `cpu.Percent(200*time.Millisecond, false)` — second arg `false` means per-core=false, but code iterates `cpuPercents` by index anyway, producing one entry per core with the overall average. Likely a bug: should pass `true` for per-core data.
- `output.json` uses `[ ... ]` wrapping JSON with `: ` instead of `: ` — not valid JSON.
- `testing/` at the parent level is a separate empty Go module, unrelated.
- Module path: `github.com/devsymo/monitor_agent`
- Go 1.24.5, no external build tooling required.
