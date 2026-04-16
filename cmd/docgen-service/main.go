package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/caffcen/toolir-benchmark/internal/docgen"
	"github.com/caffcen/toolir-benchmark/internal/types"
)

func main() {
	http.HandleFunc("/docgen", handleDocgen)
	fmt.Println("docgen-service listening on :8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}

func handleDocgen(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req types.DocgenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.ASTJson == "" {
		http.Error(w, "ast_json is required", http.StatusBadRequest)
		return
	}

	resp, err := docgen.GenerateDocs(req.ASTJson, req.Issues)
	if err != nil {
		http.Error(w, "docgen error: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
