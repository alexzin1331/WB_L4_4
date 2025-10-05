package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	pprof "net/http/pprof"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// formatPrometheusMetric formats a single Prometheus metric line with optional labels.
func formatPrometheusMetric(name string, value interface{}, labels map[string]string) string {
	var valueStr string
	switch v := value.(type) {
	case int:
		valueStr = fmt.Sprintf("%d", v)
	case int64:
		valueStr = fmt.Sprintf("%d", v)
	case uint64:
		valueStr = fmt.Sprintf("%d", v)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		valueStr = strconv.FormatFloat(v, 'f', -1, 64)
	default:
		valueStr = fmt.Sprintf("%v", v)
	}

	if len(labels) == 0 {
		return fmt.Sprintf("%s %s\n", name, valueStr)
	}
	// Build labels in a stable order (sort by key)
	type kv struct{ k, v string }
	ordered := make([]kv, 0, len(labels))
	for k, v := range labels {
		ordered = append(ordered, kv{k: k, v: v})
	}
	// simple selection sort to avoid importing sort
	for i := 0; i < len(ordered); i++ {
		min := i
		for j := i + 1; j < len(ordered); j++ {
			if ordered[j].k < ordered[min].k {
				min = j
			}
		}
		ordered[i], ordered[min] = ordered[min], ordered[i]
	}
	var b strings.Builder
	b.WriteString(name)
	b.WriteString("{")
	for i, p := range ordered {
		if i > 0 {
			b.WriteString(",")
		}
		// Escape quotes and backslashes in label values
		escaped := strings.ReplaceAll(p.v, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
		b.WriteString(p.k)
		b.WriteString("=\"")
		b.WriteString(escaped)
		b.WriteString("\"")
	}
	b.WriteString("}")
	b.WriteString(" ")
	b.WriteString(valueStr)
	b.WriteString("\n")
	return b.String()
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Prometheus exposition format
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")

	// Uptime metric
	up := time.Since(startTime).Seconds()
	fmt.Fprint(w, "# HELP app_uptime_seconds Uptime of the process in seconds\n")
	fmt.Fprint(w, "# TYPE app_uptime_seconds counter\n")
	fmt.Fprint(w, formatPrometheusMetric("app_uptime_seconds", up, nil))

	// GC percent configured
	gcPercent := debug.SetGCPercent(-1)
	debug.SetGCPercent(gcPercent) // restore
	fmt.Fprint(w, "# HELP go_gc_percent Current GOGC percentage setting\n")
	fmt.Fprint(w, "# TYPE go_gc_percent gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_gc_percent", float64(gcPercent), nil))

	// Core MemStats
	fmt.Fprint(w, "# HELP go_mem_alloc_bytes Bytes of allocated heap objects\n")
	fmt.Fprint(w, "# TYPE go_mem_alloc_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mem_alloc_bytes", float64(m.Alloc), nil))

	fmt.Fprint(w, "# HELP go_mem_total_alloc_bytes Cumulative bytes allocated for heap objects\n")
	fmt.Fprint(w, "# TYPE go_mem_total_alloc_bytes counter\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mem_total_alloc_bytes", float64(m.TotalAlloc), nil))

	fmt.Fprint(w, "# HELP go_mem_sys_bytes Total bytes of memory obtained from the OS\n")
	fmt.Fprint(w, "# TYPE go_mem_sys_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mem_sys_bytes", float64(m.Sys), nil))

	fmt.Fprint(w, "# HELP go_mem_lookups Number of pointer lookups performed by the runtime\n")
	fmt.Fprint(w, "# TYPE go_mem_lookups counter\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mem_lookups", float64(m.Lookups), nil))

	fmt.Fprint(w, "# HELP go_mem_mallocs Number of heap object allocations\n")
	fmt.Fprint(w, "# TYPE go_mem_mallocs counter\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mem_mallocs", float64(m.Mallocs), nil))

	fmt.Fprint(w, "# HELP go_mem_frees Number of heap object frees\n")
	fmt.Fprint(w, "# TYPE go_mem_frees counter\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mem_frees", float64(m.Frees), nil))

	fmt.Fprint(w, "# HELP go_heap_alloc_bytes Bytes of allocated heap objects\n")
	fmt.Fprint(w, "# TYPE go_heap_alloc_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_heap_alloc_bytes", float64(m.HeapAlloc), nil))

	fmt.Fprint(w, "# HELP go_heap_sys_bytes Bytes of heap memory obtained from the OS\n")
	fmt.Fprint(w, "# TYPE go_heap_sys_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_heap_sys_bytes", float64(m.HeapSys), nil))

	fmt.Fprint(w, "# HELP go_heap_idle_bytes Bytes in idle (unused) spans\n")
	fmt.Fprint(w, "# TYPE go_heap_idle_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_heap_idle_bytes", float64(m.HeapIdle), nil))

	fmt.Fprint(w, "# HELP go_heap_inuse_bytes Bytes in in-use spans\n")
	fmt.Fprint(w, "# TYPE go_heap_inuse_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_heap_inuse_bytes", float64(m.HeapInuse), nil))

	fmt.Fprint(w, "# HELP go_heap_released_bytes Bytes of physical memory returned to the OS\n")
	fmt.Fprint(w, "# TYPE go_heap_released_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_heap_released_bytes", float64(m.HeapReleased), nil))

	fmt.Fprint(w, "# HELP go_heap_objects Number of allocated heap objects\n")
	fmt.Fprint(w, "# TYPE go_heap_objects gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_heap_objects", float64(m.HeapObjects), nil))

	fmt.Fprint(w, "# HELP go_stack_inuse_bytes Bytes in stack spans (in-use)\n")
	fmt.Fprint(w, "# TYPE go_stack_inuse_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_stack_inuse_bytes", float64(m.StackInuse), nil))

	fmt.Fprint(w, "# HELP go_stack_sys_bytes Bytes of stack memory obtained from the OS\n")
	fmt.Fprint(w, "# TYPE go_stack_sys_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_stack_sys_bytes", float64(m.StackSys), nil))

	fmt.Fprint(w, "# HELP go_mspan_inuse_bytes Bytes of allocated mspan structures\n")
	fmt.Fprint(w, "# TYPE go_mspan_inuse_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mspan_inuse_bytes", float64(m.MSpanInuse), nil))

	fmt.Fprint(w, "# HELP go_mcache_inuse_bytes Bytes of allocated mcache structures\n")
	fmt.Fprint(w, "# TYPE go_mcache_inuse_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_mcache_inuse_bytes", float64(m.MCacheInuse), nil))

	fmt.Fprint(w, "# HELP go_gc_next_bytes Target heap size of the next GC cycle\n")
	fmt.Fprint(w, "# TYPE go_gc_next_bytes gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_gc_next_bytes", float64(m.NextGC), nil))

	fmt.Fprint(w, "# HELP go_gc_cpu_fraction The fraction of CPU time used by GC\n")
	fmt.Fprint(w, "# TYPE go_gc_cpu_fraction gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_gc_cpu_fraction", m.GCCPUFraction, nil))

	fmt.Fprint(w, "# HELP go_gc_cycles_total Number of completed GC cycles\n")
	fmt.Fprint(w, "# TYPE go_gc_cycles_total counter\n")
	fmt.Fprint(w, formatPrometheusMetric("go_gc_cycles_total", float64(m.NumGC), nil))

	// Last GC end time
	lastGCUnix := float64(0)
	if m.LastGC != 0 {
		// LastGC is nanoseconds since epoch
		lastGCUnix = float64(time.Unix(0, int64(m.LastGC)).UnixNano()) / 1e9
	}
	fmt.Fprint(w, "# HELP go_last_gc_time_seconds Number of seconds since 1970 of last GC end\n")
	fmt.Fprint(w, "# TYPE go_last_gc_time_seconds gauge\n")
	fmt.Fprint(w, formatPrometheusMetric("go_last_gc_time_seconds", lastGCUnix, nil))
}

// gcPercentHandler allows setting GC percent via query ?percent=100
func gcPercentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "method not allowed\n")
		return
	}
	percentStr := r.URL.Query().Get("percent")
	if percentStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "missing percent query param\n")
		return
	}
	p, err := strconv.Atoi(percentStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "invalid percent\n")
		return
	}
	prev := debug.SetGCPercent(p)
	res := map[string]int{"previous": prev, "current": p}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

var startTime = time.Now()

func main() {
	addr := getEnv("ADDR", ":8080")

	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", metricsHandler)
	// pprof under /debug/pprof/
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	mux.HandleFunc("/gc/percent", gcPercentHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") })

	srv := &http.Server{Addr: addr, Handler: mux}

	go func() {
		log.Printf("serving on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Shutdown on SIGINT/SIGTERM
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
