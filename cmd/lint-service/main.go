package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/caffcen/toolir-benchmark/internal/linter"
	"github.com/caffcen/toolir-benchmark/internal/types"
)

func main() {
	http.HandleFunc("/lint", handleLint)
	fmt.Println("lint-service listening on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func handleLint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req types.LintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.ASTJson == "" {
		http.Error(w, "ast_json is required", http.StatusBadRequest)
		return
	}

	resp, err := linter.LintAST(req.ASTJson, req.SourceCode)
	if err != nil {
		http.Error(w, "lint error: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
