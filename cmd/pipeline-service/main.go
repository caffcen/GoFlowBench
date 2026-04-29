package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/caffcen/toolir-benchmark/internal/docgen"
	"github.com/caffcen/toolir-benchmark/internal/linter"
	"github.com/caffcen/toolir-benchmark/internal/parser"
	"github.com/caffcen/toolir-benchmark/internal/types"
)

func main() {
	http.HandleFunc("/analyze", handleAnalyze)
	fmt.Println("pipeline-service listening on :8084")
	log.Fatal(http.ListenAndServe(":8084", nil))
}

// handleAnalyze fuses parse → lint → docgen server-side.
// Optimizations applied:
//  1. Eliminates 2 unnecessary client round-trips (AST and issues stay server-side)
//  2. Eliminates dead outputs (tokens, complexity_metrics, auto_fix_patches not produced)
//  3. Eliminates redundant source_code upload to lint (source stays server-side)
func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req types.AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.SourceCode == "" {
		http.Error(w, "source_code is required", http.StatusBadRequest)
		return
	}

	// Step 1: Parse (server-side, no network hop)
	parseResp, err := parser.ParseSource(req.SourceCode, req.Filename)
	if err != nil {
		http.Error(w, "parse error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Step 2: Lint (server-side, AST stays in memory — no round-trip)
	lintResp, err := linter.LintAST(parseResp.ASTJson, req.SourceCode)
	if err != nil {
		http.Error(w, "lint error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Step 3: Docgen (server-side, AST + issues stay in memory)
	docResp, err := docgen.GenerateDocs(parseResp.ASTJson, lintResp.Issues)
	if err != nil {
		http.Error(w, "docgen error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := types.AnalyzeResponse{
		Documentation:   docResp.Documentation,
		Issues:          lintResp.Issues,
		SymbolSummaries: docResp.SymbolSummaries,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
