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

echo "=== ToolIR Benchmark: Basic Pipeline ==="

# Build all binaries
echo "Building services..."
go build -o bin/parse-service ./cmd/parse-service
go build -o bin/lint-service ./cmd/lint-service
go build -o bin/docgen-service ./cmd/docgen-service
go build -o bin/client ./cmd/client

# Start services
echo "Starting parse-service on :8081..."
./bin/parse-service &
PIDS+=($!)

echo "Starting lint-service on :8082..."
./bin/lint-service &
PIDS+=($!)

echo "Starting docgen-service on :8083..."
./bin/docgen-service &
PIDS+=($!)

# Wait for services to be ready
echo "Waiting for services..."
for port in 8081 8082 8083; do
    for i in $(seq 1 30); do
        if curl -s "http://localhost:$port" >/dev/null 2>&1 || [ $i -eq 30 ]; then
            break
        fi
        sleep 0.1
    done
done
sleep 0.5

# Clear previous logs
mkdir -p profiler_logs
rm -f profiler_logs/basic_exec_ops.jsonl

# Run client in basic mode
echo ""
echo "Running client in basic mode..."
./bin/client -mode basic -testdata testdata -logdir profiler_logs

echo ""
echo "=== Basic Pipeline Complete ==="
echo "Logs: profiler_logs/basic_exec_ops.jsonl"
