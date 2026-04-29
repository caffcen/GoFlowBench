# GoFlowBench

A benchmark for evaluating cross-service optimization techniques in tool-based workflows, built for CSC 766 (Code Optimization) at NC State University.

GoFlowBench implements a **Go Code Analysis Pipeline** as independently deployed HTTP microservices.

## Repository Structure

```
├── cmd/
│   ├── client/             # Client that drives both pipelines
│   ├── parse-service/      # Go source → AST + symbols
│   ├── lint-service/       # AST + source → lint issues
│   ├── docgen-service/     # AST + issues → documentation
│   └── pipeline-service/   # Fused optimized service
├── internal/
│   ├── parser/             # Go source parsing (go/parser, go/ast)
│   ├── linter/             # Lint rule engine
│   ├── docgen/             # Markdown documentation generator
│   ├── profiler/           # EXEC_OP JSONL profiling utilities
│   └── types/              # Shared request/response types
├── testdata/               # Input Go source files (4 files, 25–370 lines)
├── scripts/
│   ├── run_basic.sh        # Run Basic pipeline
│   ├── run_optimized.sh    # Run Optimized pipeline
│   └── measure.sh          # Performance measurement (5+ runs)
└── profiler_logs/          # EXEC_OP JSONL output (generated)
```

## Prerequisites

- **Go 1.22+** (no external dependencies — stdlib only)
- `curl` (for service health checks in scripts)
- `python3` (for measurement statistics in `measure.sh`)

## How to Run

```bash
# Run Basic (unoptimized) pipeline
bash scripts/run_basic.sh

# Run Optimized (fused) pipeline
bash scripts/run_optimized.sh

# Run performance measurement (5 runs each, mean ± std)
bash scripts/measure.sh
# Optionally specify number of runs: bash scripts/measure.sh 10
```

## Workflow Diagrams

### Basic Pipeline (3 separate services, 3 RPCs per file)

```
Client                  parse-service :8081    lint-service :8082    docgen-service :8083
  │                            │                      │                      │
  │── POST /parse ────────────►│                      │                      │
  │   {source_code, filename}  │                      │                      │
  │◄── {ast_json,              │                      │                      │
  │     symbol_table,          │                      │                      │
  │     tokens*,               │                      │                      │
  │     complexity_metrics*}   │                      │                      │
  │                            │                      │                      │
  │── POST /lint ────────────────────────────────────►│                      │
  │   {source_code†, ast_json†}│                      │                      │
  │◄── {issues,                │                      │                      │
  │     suggestions,           │                      │                      │
  │     auto_fix_patches*}     │                      │                      │
  │                            │                      │                      │
  │── POST /docgen ─────────────────────────────────────────────────────────►│
  │   {ast_json†, issues}      │                      │                      │
  │◄── {documentation,         │                      │                      │
  │     symbol_summaries}      │                      │                      │

  * = dead output (never consumed downstream)
  † = unnecessary round-trip (data traverses client when a server-side consumer exists)
```

### Optimized Pipeline (1 fused service, 1 RPC per file)

```
Client                  pipeline-service :8084
  │                            │
  │── POST /analyze ──────────►│
  │   {source_code, filename}  │  (server-side: parse → lint → docgen)
  │◄── {documentation,         │
  │     issues,                │
  │     symbol_summaries}      │

  No dead outputs. No unnecessary round-trips. No redundant uploads.
```

## Optimizations Applied

| # | Optimization | Basic Behavior | Optimized Behavior |
|---|-------------|----------------|-------------------|
| 1 | **Operator Fusion** (3→1 RPC) | Client makes 3 sequential HTTP calls | Single `/analyze` call; parse→lint→docgen execute server-side |
| 2 | **Dead Output Elimination** | `tokens`, `complexity_metrics`, `auto_fix_patches` returned but never used | Not produced — fused service only returns what's needed |
| 3 | **Redundant Upload Elimination** | `source_code` sent to both parse and lint; `ast_json` downloaded to client then re-uploaded to lint and docgen | `source_code` sent once; `ast_json` stays in server memory |

## Performance Results

Measured on the hardware described below, 5 runs per mode, 4 test files (25–370 lines each).

### End-to-End Latency

| Mode | Mean (ms) | Std (ms) |
|------|-----------|----------|
| Basic | 70.69 | 49.90 |
| Optimized | 38.91 | 1.81 |
| **Speedup** | **1.82x** | |

### RPC Invocation Count (per file)

| Mode | RPCs per file | Total RPCs (4 files) |
|------|--------------|---------------------|
| Basic | 3 | 12 |
| Optimized | 1 | 4 |

### Data Transferred Across Client-Server Boundary

| Mode | Bytes In | Bytes Out | Total Bytes |
|------|----------|-----------|-------------|
| Basic | 57,399 | 215,894 | 273,293 |
| Optimized | 18,323 | 9,105 | 27,428 |
| **Reduction** | | | **~10x** |

### Per-Optimization Speedup Breakdown

| Optimization Applied | RPCs | Total Bytes | Latency Effect |
|---------------------|------|-------------|----------------|
| Baseline (Basic) | 12 | 273,293 | 70.69 ms |
| + Operator Fusion (3→1 RPC) | 4 | ~27,000 | Eliminates 2 round-trips per file |
| + Dead Output Elimination | 4 | ~27,000 | Reduces response payload (no tokens/complexity/patches) |
| + Redundant Upload Elimination | 4 | 27,428 | source_code sent once, AST never leaves server |
| **All optimizations** | **4** | **27,428** | **38.91 ms (1.82x speedup)** |

## Hardware Configuration

- **Machine**: MacBook (Apple Silicon)
- **OS**: macOS (Darwin 23.4.0)
- **Go version**: 1.22+
- **CPU-only** (no GPU required — this benchmark uses Go AST parsing, not ML models)

## Test Inputs

| File | Lines | Description |
|------|-------|-------------|
| `testdata/small.go` | 25 | Simple main package with greeting function |
| `testdata/medium.go` | 175 | Calculator with arithmetic, statistics, and utility functions |
| `testdata/large.go` | 370 | Concurrent task queue with priority scheduling and batch operations |
| `testdata/concurrency.go` | 115 | Pipeline pattern with fan-out, merge, and generator |

## EXEC_OP Trace Format

Each service invocation emits one JSONL record conforming to the ToolIR profiling schema:

```json
{
  "kind": "EXEC_OP",
  "trace_id": "trace-basic-1745901234567",
  "node_id": "trace-basic-1745901234567:parse",
  "op": "parse",
  "t_start_ms": 1745901234567,
  "t_end_ms": 1745901234571,
  "latency_ms": 4,
  "payload_in_bytes": 4163,
  "payload_out_bytes": 46808,
  "inputs_meta": {
    "source_code": {"id": "obj:txt:ab3f1c2d9e8b7a06", "type": "text/x-go", "bytes": 4096}
  },
  "outputs_meta": {
    "ast_json": {"id": "obj:b64json:cd12ef34ab567890", "type": "application/json", "bytes": 2834}
  },
  "error": null,
  "side_effects": {"external_read": false, "file_write": false, "network_call": true}
}
```

Object IDs use `SHA-256(content)[:16 hex]` with format `obj:<type>:<hash>`, enabling ToolIR to automatically infer data-flow edges between tool invocations.
