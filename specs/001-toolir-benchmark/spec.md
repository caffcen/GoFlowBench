# Feature Specification: ToolIR Benchmark — Go Code Analysis Pipeline

**Feature Branch**: `001-toolir-benchmark`  
**Created**: 2026-04-16  
**Status**: Draft  
**Input**: User description: "CSC766 Course Project: ToolIR Benchmark — Go Code Analysis Pipeline"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Run Basic (Unoptimized) Pipeline (Priority: P1)

A course grader clones the repository, runs a single shell script (`run_basic.sh`), and observes three independent microservices (parse, lint, docgen) starting up and processing sample Go source files sequentially. The client orchestrator calls each service in turn, passing intermediate results across client-server boundaries. After completion, JSONL profiling logs are written showing per-invocation latency, payload sizes, and object IDs for each stage.

**Why this priority**: The Basic pipeline is the foundation — it demonstrates the unoptimized workflow and produces the baseline EXEC_OP traces that all subsequent analysis depends on.

**Independent Test**: Run `run_basic.sh` with sample Go files in `testdata/`. Verify that 3 EXEC_OP records are emitted per file, each with correct `payload_in_bytes`, `payload_out_bytes`, and matching object IDs across stages.

**Acceptance Scenarios**:

1. **Given** sample Go files exist in `testdata/`, **When** `run_basic.sh` is executed, **Then** parse-service, lint-service, and docgen-service all start on their assigned ports and process each file sequentially.
2. **Given** the Basic pipeline completes, **When** the profiler log is inspected, **Then** each file produces exactly 3 EXEC_OP records with `kind: "EXEC_OP"`, correct `op` names, and SHA-256-based object IDs that enable data-flow edge inference.
3. **Given** the Basic pipeline runs, **When** response payloads are examined, **Then** parse-service output includes `tokens` and `complexity_metrics` fields (dead outputs) and lint-service input includes `source_code` (redundant upload).

---

### User Story 2 - Run Optimized (Fused) Pipeline (Priority: P1)

The grader runs `run_optimized.sh` and observes a single fused pipeline-service handling the entire analysis in one HTTP call. The client sends source code once and receives final documentation and lint issues directly. JSONL logs show reduced RPC count and payload sizes compared to the Basic version.

**Why this priority**: The Optimized pipeline is equally essential — without it there is no comparison to demonstrate optimization effectiveness.

**Independent Test**: Run `run_optimized.sh` with the same sample files. Verify that only 1 EXEC_OP record is emitted per file, with smaller `payload_in_bytes` and `payload_out_bytes` than the sum of Basic pipeline transfers.

**Acceptance Scenarios**:

1. **Given** sample Go files exist in `testdata/`, **When** `run_optimized.sh` is executed, **Then** pipeline-service starts on port 8084 and processes each file in a single HTTP round-trip.
2. **Given** the Optimized pipeline completes, **When** the profiler log is inspected, **Then** each file produces exactly 1 EXEC_OP record with reduced payload sizes compared to Basic.
3. **Given** both Basic and Optimized logs exist, **When** total bytes transferred are compared, **Then** Optimized transfers significantly fewer bytes (no dead outputs, no intermediate round-trips).

---

### User Story 3 - Compare Performance Metrics (Priority: P2)

The grader runs `measure.sh` which executes both Basic and Optimized pipelines for 5 iterations each, then prints a comparison table showing end-to-end latency (mean ± std), RPC invocation count, total bytes transferred, and per-optimization incremental speedup.

**Why this priority**: Quantitative comparison is the deliverable that demonstrates the benchmark's value for evaluating ToolIR optimizations.

**Independent Test**: Run `measure.sh` and verify that the output table contains all required metrics with non-zero values and that Optimized metrics are strictly better than Basic for latency, RPC count, and bytes transferred.

**Acceptance Scenarios**:

1. **Given** both pipeline versions are functional, **When** `measure.sh` is executed, **Then** it runs 5 iterations of each and reports mean ± std latency.
2. **Given** the measurement completes, **When** the incremental optimization table is displayed, **Then** it shows three rows: dead-output elimination, parse-lint fusion, and single-call fusion, each with measurable improvement.

---

### User Story 4 - Inspect EXEC_OP Traces for Inefficiency Detection (Priority: P2)

A researcher analyzing the Basic pipeline's EXEC_OP logs can identify all three inefficiency patterns by examining object IDs and payload sizes: (1) dead outputs visible as large `outputs_meta` entries with IDs not appearing in any subsequent `inputs_meta`, (2) unnecessary round-trips visible as identical object IDs appearing in both a service output and a later service input, (3) redundant source upload visible as the same `source_code` object ID appearing in multiple invocation inputs.

**Why this priority**: The EXEC_OP traces must be rich enough for automated or manual inefficiency detection — this is the core research contribution.

**Independent Test**: Parse the Basic JSONL log, extract all object IDs from `inputs_meta` and `outputs_meta`, and verify that dead outputs, round-trip objects, and redundant inputs are identifiable purely from the trace data.

**Acceptance Scenarios**:

1. **Given** Basic pipeline EXEC_OP logs exist, **When** `outputs_meta` of parse-service is examined, **Then** `tokens` and `complexity_metrics` object IDs never appear in any downstream `inputs_meta`.
2. **Given** Basic pipeline EXEC_OP logs exist, **When** `ast_json` object ID from parse-service output is compared to lint-service and docgen-service inputs, **Then** the same object ID appears in all three, demonstrating unnecessary round-trips.

---

### User Story 5 - Speculative Linting (Bonus) (Priority: P3)

The client runs in speculative mode where, after parsing, it uses a line-count heuristic to predict lint severity. For "simple" files, docgen runs in parallel with linting. If the prediction is wrong, docgen is re-run with corrected input.

**Why this priority**: This is a bonus feature that demonstrates control-flow branching optimization — valuable but not required for the core benchmark.

**Independent Test**: Run the client with `-mode speculative` on both small (<100 lines) and large files. Verify that small files trigger parallel execution, large files run sequentially, and rollback occurs when the heuristic mispredicts.

**Acceptance Scenarios**:

1. **Given** a small Go file (<100 lines) with no critical lint issues, **When** speculative mode runs, **Then** docgen executes in parallel with linting and the total latency is less than sequential execution.
2. **Given** a small Go file with critical lint issues, **When** speculative mode runs, **Then** docgen is rolled back and re-executed with corrected input, and the rollback is recorded in EXEC_OP logs.

---

### Edge Cases

- What happens when the input Go file has syntax errors that prevent AST parsing?
- How does the system handle an empty source file (0 bytes)?
- What happens when a service is unreachable (connection refused)?
- How does the profiler handle concurrent file processing (trace ID collisions)?
- What happens when the input file is extremely large (>10,000 lines)?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST implement three independently deployable HTTP microservices (parse, lint, docgen) each listening on separate ports (8081, 8082, 8083).
- **FR-002**: parse-service MUST accept Go source code and return a serialized AST, symbol table, imports list, token list, and complexity metrics using Go standard library `go/parser` and `go/ast`.
- **FR-003**: lint-service MUST accept source code and AST JSON, and return lint issues with line numbers, severity levels, suggestions, and auto-fix patches.
- **FR-004**: docgen-service MUST accept AST JSON and lint issues, and return generated Markdown documentation with symbol summaries.
- **FR-005**: The Basic version MUST intentionally include dead outputs (`tokens`, `complexity_metrics` from parse-service; `auto_fix_patches` from lint-service), unnecessary data round-trips (AST JSON transferred client→server→client→server), and redundant source upload (source code sent to lint-service despite prior parsing).
- **FR-006**: The Optimized version MUST provide a fused pipeline-service (port 8084) with a `/analyze` endpoint that executes all three stages server-side in a single HTTP call.
- **FR-007**: Every tool invocation MUST emit one EXEC_OP record in JSONL format containing: kind, trace_id, node_id, op, t_start_ms, t_end_ms, latency_ms, payload_in_bytes, payload_out_bytes, inputs_meta, outputs_meta, error, and side_effects.
- **FR-008**: Object IDs in EXEC_OP records MUST use SHA-256 of raw content bytes (first 16 hex chars) with format `obj:txt:<hash>` or `obj:b64json:<hash>` to enable data-flow edge inference.
- **FR-009**: The client orchestrator MUST support `-mode basic` and `-mode optimized` flags to select pipeline version.
- **FR-010**: Shell scripts (`run_basic.sh`, `run_optimized.sh`, `measure.sh`) MUST automate service startup, client execution, and cleanup.
- **FR-011**: `measure.sh` MUST run 5 iterations of each pipeline version and report mean ± standard deviation for end-to-end latency, RPC count, and total bytes transferred.
- **FR-012**: The system MUST process sample Go source files from a `testdata/` directory without requiring any external dependencies beyond Go 1.22+ standard library.

### Key Entities

- **Source File**: A Go source code file to be analyzed; key attributes: filename, content, line count.
- **AST (Abstract Syntax Tree)**: Parsed representation of Go source; serialized as JSON for inter-service transfer.
- **Lint Issue**: A code quality finding; attributes: line number, severity (info/warning/error/critical), message, suggestion.
- **EXEC_OP Record**: A profiling trace entry for one tool invocation; attributes: trace ID, operation name, timing, payload sizes, input/output object metadata.
- **Object Meta**: Metadata about a data artifact flowing between services; attributes: content-hash ID, type, byte size.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Both Basic and Optimized pipelines complete successfully on all provided sample Go files without errors.
- **SC-002**: The Optimized pipeline reduces RPC invocation count from 3 to 1 per file analyzed.
- **SC-003**: The Optimized pipeline transfers fewer total bytes between client and server compared to Basic (measurable from EXEC_OP payload_in_bytes + payload_out_bytes sums).
- **SC-004**: The Optimized pipeline completes end-to-end analysis faster than Basic (measurable from EXEC_OP latency_ms across 5 runs with mean ± std reported).
- **SC-005**: All three inefficiency patterns (dead outputs, unnecessary round-trips, redundant source upload) are identifiable from Basic EXEC_OP traces using only object ID matching and payload size analysis.
- **SC-006**: The incremental optimization table shows measurable improvement at each step: dead-output elimination, parse-lint fusion, and single-call fusion.
- **SC-007**: The benchmark is fully reproducible — running `run_basic.sh` or `run_optimized.sh` on any machine with Go 1.22+ produces identical functional output (same lint issues, same documentation) and consistent performance characteristics.

## Assumptions

- Go 1.22+ is installed on the target machine.
- No external AI models or GPU resources are required — all processing is deterministic Go AST analysis.
- The benchmark runs on a single machine with all services on localhost (no network latency beyond loopback).
- Sample Go files in `testdata/` range from small (~50 lines) to medium (~500 lines) to exercise payload size differences meaningfully.
- Ports 8081–8084 are available on the target machine.
- The profiler logs directory (`profiler_logs/`) is writable.
- The bonus speculative linting feature (P3) is optional and does not affect core benchmark scoring.
