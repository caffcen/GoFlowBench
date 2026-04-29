package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/caffcen/toolir-benchmark/internal/profiler"
	"github.com/caffcen/toolir-benchmark/internal/types"
)

func main() {
	mode := flag.String("mode", "basic", "Pipeline mode: basic or optimized")
	testdataDir := flag.String("testdata", "testdata", "Directory containing Go source files")
	logDir := flag.String("logdir", "profiler_logs", "Directory for JSONL output")
	flag.Parse()

	if err := os.MkdirAll(*logDir, 0755); err != nil {
		log.Fatalf("create log dir: %v", err)
	}

	logPath := filepath.Join(*logDir, *mode+"_exec_ops.jsonl")
	rec, err := profiler.NewRecorder(logPath)
	if err != nil {
		log.Fatalf("create profiler: %v", err)
	}
	defer rec.Close()

	files, err := filepath.Glob(filepath.Join(*testdataDir, "*.go"))
	if err != nil {
		log.Fatalf("glob testdata: %v", err)
	}
	if len(files) == 0 {
		log.Fatal("no .go files found in testdata/")
	}

	traceID := fmt.Sprintf("trace-%s-%d", *mode, time.Now().UnixMilli())

	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			log.Printf("skip %s: %v", file, err)
			continue
		}
		filename := filepath.Base(file)
		fmt.Printf("Processing %s in %s mode...\n", filename, *mode)

		switch *mode {
		case "basic":
			if err := runBasic(rec, traceID, filename, string(src)); err != nil {
				log.Printf("error processing %s: %v", filename, err)
			}
		case "optimized":
			if err := runOptimized(rec, traceID, filename, string(src)); err != nil {
				log.Printf("error processing %s: %v", filename, err)
			}
		default:
			log.Fatalf("unknown mode: %s", *mode)
		}
	}

	fmt.Printf("Done. Logs written to %s\n", logPath)
}

func runBasic(rec *profiler.Recorder, traceID, filename, sourceCode string) error {
	sourceID := profiler.ObjectID([]byte(sourceCode), "txt")

	// Step 1: Call parse-service
	parseReq := types.ParseRequest{SourceCode: sourceCode, Filename: filename}
	parseReqBody, _ := json.Marshal(parseReq)

	parseStart := time.Now().UnixMilli()
	parseRespBody, err := httpPost("http://localhost:8081/parse", parseReqBody)
	parseEnd := time.Now().UnixMilli()
	if err != nil {
		return fmt.Errorf("parse-service: %w", err)
	}

	var parseResp types.ParseResponse
	if err := json.Unmarshal(parseRespBody, &parseResp); err != nil {
		return fmt.Errorf("decode parse response: %w", err)
	}

	astID := profiler.ObjectID([]byte(parseResp.ASTJson), "b64json")
	tokensJSON, _ := json.Marshal(parseResp.Tokens)
	tokensID := profiler.ObjectID(tokensJSON, "b64json")
	complexityJSON, _ := json.Marshal(parseResp.ComplexityMetrics)
	complexityID := profiler.ObjectID(complexityJSON, "b64json")

	rec.Record(profiler.ExecOPRecord{
		Kind:            "EXEC_OP",
		TraceID:         traceID,
		NodeID:          traceID + ":parse",
		Op:              "parse",
		TStartMs:        parseStart,
		TEndMs:          parseEnd,
		LatencyMs:       parseEnd - parseStart,
		PayloadInBytes:  len(parseReqBody),
		PayloadOutBytes: len(parseRespBody),
		InputsMeta: map[string]profiler.ObjectMeta{
			"source_code": {ID: sourceID, Type: "text/x-go", Bytes: len(sourceCode)},
		},
		OutputsMeta: map[string]profiler.ObjectMeta{
			"ast_json":           {ID: astID, Type: "application/json", Bytes: len(parseResp.ASTJson)},
			"tokens":             {ID: tokensID, Type: "application/json", Bytes: len(tokensJSON)},
			"complexity_metrics": {ID: complexityID, Type: "application/json", Bytes: len(complexityJSON)},
		},
		SideEffects: profiler.SideEffects{NetworkCall: true},
	})

	// Step 2: Call lint-service (redundant source upload + AST round-trip)
	lintReq := types.LintRequest{SourceCode: sourceCode, ASTJson: parseResp.ASTJson}
	lintReqBody, _ := json.Marshal(lintReq)

	lintStart := time.Now().UnixMilli()
	lintRespBody, err := httpPost("http://localhost:8082/lint", lintReqBody)
	lintEnd := time.Now().UnixMilli()
	if err != nil {
		return fmt.Errorf("lint-service: %w", err)
	}

	var lintResp types.LintResponse
	if err := json.Unmarshal(lintRespBody, &lintResp); err != nil {
		return fmt.Errorf("decode lint response: %w", err)
	}

	issuesJSON, _ := json.Marshal(lintResp.Issues)
	issuesID := profiler.ObjectID(issuesJSON, "b64json")
	patchesJSON, _ := json.Marshal(lintResp.AutoFixPatches)
	patchesID := profiler.ObjectID(patchesJSON, "b64json")

	rec.Record(profiler.ExecOPRecord{
		Kind:            "EXEC_OP",
		TraceID:         traceID,
		NodeID:          traceID + ":lint",
		Op:              "lint",
		TStartMs:        lintStart,
		TEndMs:          lintEnd,
		LatencyMs:       lintEnd - lintStart,
		PayloadInBytes:  len(lintReqBody),
		PayloadOutBytes: len(lintRespBody),
		InputsMeta: map[string]profiler.ObjectMeta{
			"source_code": {ID: sourceID, Type: "text/x-go", Bytes: len(sourceCode)},
			"ast_json":    {ID: astID, Type: "application/json", Bytes: len(parseResp.ASTJson)},
		},
		OutputsMeta: map[string]profiler.ObjectMeta{
			"issues":           {ID: issuesID, Type: "application/json", Bytes: len(issuesJSON)},
			"auto_fix_patches": {ID: patchesID, Type: "application/json", Bytes: len(patchesJSON)},
		},
		SideEffects: profiler.SideEffects{NetworkCall: true},
	})

	// Step 3: Call docgen-service (AST round-trip again)
	docReq := types.DocgenRequest{ASTJson: parseResp.ASTJson, Issues: lintResp.Issues}
	docReqBody, _ := json.Marshal(docReq)

	docStart := time.Now().UnixMilli()
	docRespBody, err := httpPost("http://localhost:8083/docgen", docReqBody)
	docEnd := time.Now().UnixMilli()
	if err != nil {
		return fmt.Errorf("docgen-service: %w", err)
	}

	var docResp types.DocgenResponse
	if err := json.Unmarshal(docRespBody, &docResp); err != nil {
		return fmt.Errorf("decode docgen response: %w", err)
	}

	docID := profiler.ObjectID([]byte(docResp.Documentation), "txt")

	rec.Record(profiler.ExecOPRecord{
		Kind:            "EXEC_OP",
		TraceID:         traceID,
		NodeID:          traceID + ":docgen",
		Op:              "docgen",
		TStartMs:        docStart,
		TEndMs:          docEnd,
		LatencyMs:       docEnd - docStart,
		PayloadInBytes:  len(docReqBody),
		PayloadOutBytes: len(docRespBody),
		InputsMeta: map[string]profiler.ObjectMeta{
			"ast_json": {ID: astID, Type: "application/json", Bytes: len(parseResp.ASTJson)},
			"issues":   {ID: issuesID, Type: "application/json", Bytes: len(issuesJSON)},
		},
		OutputsMeta: map[string]profiler.ObjectMeta{
			"documentation": {ID: docID, Type: "text/markdown", Bytes: len(docResp.Documentation)},
		},
		SideEffects: profiler.SideEffects{NetworkCall: true},
	})

	fmt.Printf("  parse: %dms, lint: %dms, docgen: %dms\n",
		parseEnd-parseStart, lintEnd-lintStart, docEnd-docStart)
	fmt.Printf("  issues: %d, doc length: %d bytes\n",
		len(lintResp.Issues), len(docResp.Documentation))

	return nil
}

func runOptimized(rec *profiler.Recorder, traceID, filename, sourceCode string) error {
	sourceID := profiler.ObjectID([]byte(sourceCode), "txt")

	// Single RPC to the fused pipeline-service
	analyzeReq := types.AnalyzeRequest{SourceCode: sourceCode, Filename: filename}
	analyzeReqBody, _ := json.Marshal(analyzeReq)

	analyzeStart := time.Now().UnixMilli()
	analyzeRespBody, err := httpPost("http://localhost:8084/analyze", analyzeReqBody)
	analyzeEnd := time.Now().UnixMilli()
	if err != nil {
		return fmt.Errorf("pipeline-service: %w", err)
	}

	var analyzeResp types.AnalyzeResponse
	if err := json.Unmarshal(analyzeRespBody, &analyzeResp); err != nil {
		return fmt.Errorf("decode analyze response: %w", err)
	}

	docID := profiler.ObjectID([]byte(analyzeResp.Documentation), "txt")
	issuesJSON, _ := json.Marshal(analyzeResp.Issues)
	issuesID := profiler.ObjectID(issuesJSON, "b64json")

	rec.Record(profiler.ExecOPRecord{
		Kind:            "EXEC_OP",
		TraceID:         traceID,
		NodeID:          traceID + ":analyze",
		Op:              "analyze",
		TStartMs:        analyzeStart,
		TEndMs:          analyzeEnd,
		LatencyMs:       analyzeEnd - analyzeStart,
		PayloadInBytes:  len(analyzeReqBody),
		PayloadOutBytes: len(analyzeRespBody),
		InputsMeta: map[string]profiler.ObjectMeta{
			"source_code": {ID: sourceID, Type: "text/x-go", Bytes: len(sourceCode)},
		},
		OutputsMeta: map[string]profiler.ObjectMeta{
			"documentation": {ID: docID, Type: "text/markdown", Bytes: len(analyzeResp.Documentation)},
			"issues":        {ID: issuesID, Type: "application/json", Bytes: len(issuesJSON)},
		},
		SideEffects: profiler.SideEffects{NetworkCall: true},
	})

	fmt.Printf("  analyze: %dms\n", analyzeEnd-analyzeStart)
	fmt.Printf("  issues: %d, doc length: %d bytes\n",
		len(analyzeResp.Issues), len(analyzeResp.Documentation))

	return nil
}

func httpPost(url string, body []byte) ([]byte, error) {
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(data))
	}

	return data, nil
}
