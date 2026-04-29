#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

PIDS=()

cleanup() {
    echo "Cleaning up services..."
    for pid in "${PIDS[@]}"; do
        kill "$pid" 2>/dev/null || true
    done
    wait 2>/dev/null || true
}
trap cleanup EXIT

echo "=== GoFlowBench: Optimized Pipeline ==="

# Build
echo "Building services..."
go build -o bin/pipeline-service ./cmd/pipeline-service
go build -o bin/client ./cmd/client

# Start fused service
echo "Starting pipeline-service on :8084..."
./bin/pipeline-service &
PIDS+=($!)

# Wait for service to be ready
echo "Waiting for service..."
for i in $(seq 1 30); do
    if curl -s "http://localhost:8084" >/dev/null 2>&1 || [ $i -eq 30 ]; then
        break
    fi
    sleep 0.1
done
sleep 0.5

# Clear previous logs
mkdir -p profiler_logs
rm -f profiler_logs/optimized_exec_ops.jsonl

# Run client in optimized mode
echo ""
echo "Running client in optimized mode..."
./bin/client -mode optimized -testdata testdata -logdir profiler_logs

echo ""
echo "=== Optimized Pipeline Complete ==="
echo "Logs: profiler_logs/optimized_exec_ops.jsonl"
