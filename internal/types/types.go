package types

// ParseRequest is the input to the parse-service.
type ParseRequest struct {
	SourceCode string `json:"source_code"`
	Filename   string `json:"filename"`
}

// FunctionInfo describes a function declaration.
type FunctionInfo struct {
	Name       string   `json:"name"`
	DocComment string   `json:"doc_comment"`
	Params     []string `json:"params"`
	Returns    []string `json:"returns"`
	StartLine  int      `json:"start_line"`
	EndLine    int      `json:"end_line"`
}

// TypeInfo describes a type declaration.
type TypeInfo struct {
	Name       string `json:"name"`
	DocComment string `json:"doc_comment"`
	Kind       string `json:"kind"`
}

// VarInfo describes a variable declaration.
type VarInfo struct {
	Name     string `json:"name"`
	TypeHint string `json:"type_hint"`
}

// SymbolTable contains extracted symbols from Go source.
type SymbolTable struct {
	Functions []FunctionInfo `json:"functions"`
	Types     []TypeInfo     `json:"types"`
	Vars      []VarInfo      `json:"vars"`
}

// Token represents a lexical token.
type Token struct {
	Type     string `json:"type"`
	Value    string `json:"value"`
	Position int    `json:"position"`
}

// ComplexityMetrics holds code complexity data.
type ComplexityMetrics struct {
	Cyclomatic int `json:"cyclomatic"`
	Lines      int `json:"lines"`
}

// ParseResponse is the output of the parse-service.
type ParseResponse struct {
	ASTJson           string            `json:"ast_json"`
	SymbolTable       SymbolTable       `json:"symbol_table"`
	Imports           []string          `json:"imports"`
	Tokens            []Token           `json:"tokens"`
	ComplexityMetrics ComplexityMetrics `json:"complexity_metrics"`
}

// LintRequest is the input to the lint-service.
type LintRequest struct {
	SourceCode string `json:"source_code"`
	ASTJson    string `json:"ast_json"`
}

// LintIssue represents a single lint finding.
type LintIssue struct {
	Line     int    `json:"line"`
	Severity string `json:"severity"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
}

// LintResponse is the output of the lint-service.
type LintResponse struct {
	Issues         []LintIssue `json:"issues"`
	Suggestions    []string    `json:"suggestions"`
	AutoFixPatches []string    `json:"auto_fix_patches"`
}

// DocgenRequest is the input to the docgen-service.
type DocgenRequest struct {
	ASTJson string      `json:"ast_json"`
	Issues  []LintIssue `json:"issues"`
}

// SymbolSummary is a per-symbol summary with lint issue count.
type SymbolSummary struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	IssueCount int    `json:"issue_count"`
}

// DocgenResponse is the output of the docgen-service.
type DocgenResponse struct {
	Documentation   string          `json:"documentation"`
	SymbolSummaries []SymbolSummary `json:"symbol_summaries"`
}

// AnalyzeRequest is the input to the pipeline-service (optimized).
type AnalyzeRequest struct {
	SourceCode string `json:"source_code"`
	Filename   string `json:"filename"`
}

// AnalyzeResponse is the output of the pipeline-service (optimized).
type AnalyzeResponse struct {
	Documentation   string          `json:"documentation"`
	Issues          []LintIssue     `json:"issues"`
	SymbolSummaries []SymbolSummary `json:"symbol_summaries"`
}
