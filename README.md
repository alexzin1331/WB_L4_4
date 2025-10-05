## Go Memory and GC Metrics Server

HTTP server exposing Go runtime memory and GC metrics in Prometheus format, with pprof and a GC percent tuner.

### Features
- `/metrics`: Prometheus exposition of `runtime.MemStats`
- `/gc/percent`: Set GC percent via `debug.SetGCPercent` (POST/PUT `?percent=100`)
- `/debug/pprof/`: Standard pprof endpoints
- `/healthz`: Liveness probe

### Build and Run
```bash
cd /Users/v/GolandProjects/L4_4
GO111MODULE=on go build -o bin/metrics-server ./cmd/metrics-server
./bin/metrics-server # listens on :8080
```

Env:
- `ADDR` e.g. `ADDR=127.0.0.1:9090`

### Example Queries
```bash
# metrics
curl -s http://localhost:8080/metrics | head -n 40

# set GC percent
curl -s -X POST 'http://localhost:8080/gc/percent?percent=100'

# pprof index
curl -s http://localhost:8080/debug/pprof/

# CPU profile (30s)
curl -s 'http://localhost:8080/debug/pprof/profile?seconds=30' -o cpu.pprof
go tool pprof cpu.pprof

# heap profile
curl -s http://localhost:8080/debug/pprof/heap -o heap.pprof
go tool pprof heap.pprof
```

### Notable Metrics
- `app_uptime_seconds`
- `go_gc_percent`
- `go_mem_alloc_bytes`, `go_mem_total_alloc_bytes`, `go_mem_sys_bytes`
- `go_mem_mallocs`, `go_mem_frees`
- `go_heap_alloc_bytes`, `go_heap_sys_bytes`, `go_heap_idle_bytes`, `go_heap_inuse_bytes`, `go_heap_released_bytes`, `go_heap_objects`
- `go_stack_inuse_bytes`, `go_stack_sys_bytes`
- `go_mspan_inuse_bytes`, `go_mcache_inuse_bytes`
- `go_gc_next_bytes`, `go_gc_cpu_fraction`, `go_gc_cycles_total`, `go_last_gc_time_seconds`

### Prometheus Scrape Example
```yaml
scrape_configs:
  - job_name: go-mem-metrics
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: /metrics
```

### Notes
- Uses only the standard library.
- pprof handlers are available under `/debug/pprof/`.

