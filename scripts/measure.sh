#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

RUNS=${1:-5}
echo "=== GoFlowBench Performance Measurement ==="
echo "Runs per mode: $RUNS"
echo ""

# Build all binaries once
echo "Building all binaries..."
go build -o bin/parse-service ./cmd/parse-service
go build -o bin/lint-service ./cmd/lint-service
go build -o bin/docgen-service ./cmd/docgen-service
go build -o bin/pipeline-service ./cmd/pipeline-service
go build -o bin/client ./cmd/client
echo ""

mkdir -p profiler_logs

BASIC_TIMES=()
OPTIMIZED_TIMES=()

wait_for_port() {
    local port=$1
    for i in $(seq 1 50); do
        if curl -s "http://localhost:$port" >/dev/null 2>&1; then
            return 0
        fi
        sleep 0.1
    done
    return 0
}

#--- Measure Basic Pipeline ---
echo "--- Basic Pipeline ($RUNS runs) ---"
for run in $(seq 1 "$RUNS"); do
    PIDS=()

    # Start 3 services
    ./bin/parse-service &
    PIDS+=($!)
    ./bin/lint-service &
    PIDS+=($!)
    ./bin/docgen-service &
    PIDS+=($!)

    for port in 8081 8082 8083; do
        wait_for_port "$port"
    done
    sleep 0.3

    rm -f profiler_logs/basic_exec_ops.jsonl

    START_NS=$(python3 -c "import time; print(int(time.time()*1e9))")
    ./bin/client -mode basic -testdata testdata -logdir profiler_logs > /dev/null 2>&1
    END_NS=$(python3 -c "import time; print(int(time.time()*1e9))")

    ELAPSED_MS=$(python3 -c "print(($END_NS - $START_NS) / 1e6)")
    BASIC_TIMES+=("$ELAPSED_MS")
    echo "  Run $run: ${ELAPSED_MS}ms"

    # Stop services
    for pid in "${PIDS[@]}"; do
        kill "$pid" 2>/dev/null || true
    done
    wait 2>/dev/null || true
    sleep 0.3
done

#--- Measure Optimized Pipeline ---
echo ""
echo "--- Optimized Pipeline ($RUNS runs) ---"
for run in $(seq 1 "$RUNS"); do
    PIDS=()

    ./bin/pipeline-service &
    PIDS+=($!)

    wait_for_port 8084
    sleep 0.3

    rm -f profiler_logs/optimized_exec_ops.jsonl

    START_NS=$(python3 -c "import time; print(int(time.time()*1e9))")
    ./bin/client -mode optimized -testdata testdata -logdir profiler_logs > /dev/null 2>&1
    END_NS=$(python3 -c "import time; print(int(time.time()*1e9))")

    ELAPSED_MS=$(python3 -c "print(($END_NS - $START_NS) / 1e6)")
    OPTIMIZED_TIMES+=("$ELAPSED_MS")
    echo "  Run $run: ${ELAPSED_MS}ms"

    for pid in "${PIDS[@]}"; do
        kill "$pid" 2>/dev/null || true
    done
    wait 2>/dev/null || true
    sleep 0.3
done

echo ""
echo "=== Summary ==="

# Compute stats with python
python3 - "${BASIC_TIMES[@]}" -- "${OPTIMIZED_TIMES[@]}" <<'PYEOF'
import sys, math

args = sys.argv[1:]
sep = args.index("--")
basic = [float(x) for x in args[:sep]]
optimized = [float(x) for x in args[sep+1:]]

def stats(vals):
    n = len(vals)
    mean = sum(vals) / n
    if n > 1:
        std = math.sqrt(sum((x - mean)**2 for x in vals) / (n - 1))
    else:
        std = 0.0
    return mean, std

bm, bs = stats(basic)
om, os_ = stats(optimized)

print(f"Basic:     {bm:.2f} ± {bs:.2f} ms")
print(f"Optimized: {om:.2f} ± {os_:.2f} ms")
if om > 0:
    speedup = bm / om
    print(f"Speedup:   {speedup:.2f}x")
print()

# RPC counts
basic_rpc = len(basic) // len(basic) * 3  # 3 RPCs per file, per run (count for one run)
opt_rpc = 1
print("Per-file RPC invocations:")
print(f"  Basic:     3 (parse + lint + docgen)")
print(f"  Optimized: 1 (analyze)")
print()
print("Optimization Breakdown:")
print(f"  {'Optimization':<40} {'Effect'}")
print(f"  {'─'*40} {'─'*30}")
print(f"  {'Operator fusion (3→1 RPC)':<40} {'Eliminates 2 round-trips'}")
print(f"  {'Dead output elimination':<40} {'No tokens, complexity, patches'}")
print(f"  {'Redundant upload elimination':<40} {'source_code sent once, not twice'}")
PYEOF

echo ""
echo "=== Profiler logs saved to profiler_logs/ ==="
