# GoFlowBench

A benchmark for evaluating cross-service optimization techniques in tool-based AI workflows.

GoFlowBench implements a **Go Code Analysis Pipeline** as three independently deployed HTTP microservices. The Basic (unoptimized) version intentionally exhibits common API inefficiency patterns; the Optimized version applies ToolIR-style transformations to eliminate them.

## Workflow

```
source_code
    │
    ▼
[parse-service :8081]  ──→  AST, symbol table, tokens*, complexity*
    │
    ▼  (client re-uploads AST)
[lint-service :8082]   ──→  issues, suggestions, auto-fix patches*
    │
    ▼  (client re-uploads AST + issues)
[docgen-service :8083] ──→  Markdown documentation

* = dead output (never consumed downstream)
```

## Quick Start

**Prerequisites**: Go 1.22+

```bash
# Run the Basic (unoptimized) pipeline
bash scripts/run_basic.sh

# Inspect EXEC_OP profiling logs
cat profiler_logs/basic_exec_ops.jsonl | python3 -m json.tool
```

## EXEC_OP Trace Format

Each service invocation emits one JSONL record:

```json
{
  "kind": "EXEC_OP",
  "trace_id": "trace-basic-...",
  "op": "parse",
  "latency_ms": 4,
  "payload_in_bytes": 4163,
  "payload_out_bytes": 46808,
  "inputs_meta": {
    "source_code": {"id": "obj:txt:ab3f...", "type": "text/x-go", "bytes": 4096}
  },
  "outputs_meta": {
    "ast_json": {"id": "obj:b64json:cd12...", "type": "application/json", "bytes": 2834},
    "tokens": {"id": "obj:b64json:ef56...", "type": "application/json", "bytes": 41280}
  }
}
```

Object IDs use `SHA-256(content)[:16]`, enabling data-flow edge inference across invocations.
