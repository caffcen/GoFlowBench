package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/caffcen/toolir-benchmark/internal/parser"
	"github.com/caffcen/toolir-benchmark/internal/types"
)

func main() {
	http.HandleFunc("/parse", handleParse)
	fmt.Println("parse-service listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func handleParse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req types.ParseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.SourceCode == "" {
		http.Error(w, "source_code is required", http.StatusBadRequest)
		return
	}

	resp, err := parser.ParseSource(req.SourceCode, req.Filename)
	if err != nil {
		http.Error(w, "parse error: "+err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
