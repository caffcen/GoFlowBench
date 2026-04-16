package linter

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/caffcen/toolir-benchmark/internal/types"
)

// LintAST runs lint rules against the parsed AST JSON and source code.
// Returns issues, suggestions, and auto-fix patches (dead output).
func LintAST(astJSON, sourceCode string) (types.LintResponse, error) {
	var astData map[string]interface{}
	if err := json.Unmarshal([]byte(astJSON), &astData); err != nil {
		return types.LintResponse{}, fmt.Errorf("unmarshal AST: %w", err)
	}

	var issues []types.LintIssue
	var suggestions []string
	var patches []string

	issues = append(issues, checkMissingDocComments(astData)...)
	issues = append(issues, checkEmptyFunctions(astData)...)
	issues = append(issues, checkLongFunctions(astData)...)
	issues = append(issues, checkSourcePatterns(sourceCode)...)

	if len(issues) > 0 {
		suggestions = append(suggestions, "Consider adding documentation to exported functions")
		patches = append(patches, generatePlaceholderPatches(issues)...)
	}

	return types.LintResponse{
		Issues:         issues,
		Suggestions:    suggestions,
		AutoFixPatches: patches,
	}, nil
}

func checkMissingDocComments(astData map[string]interface{}) []types.LintIssue {
	var issues []types.LintIssue
	decls, ok := astData["decls"].([]interface{})
	if !ok {
		return nil
	}
	for _, d := range decls {
		decl, ok := d.(map[string]interface{})
		if !ok {
			continue
		}
		kind, _ := decl["kind"].(string)
		name, _ := decl["name"].(string)
		if kind != "func" || name == "" {
			continue
		}
		// Check exported functions (starts with uppercase)
		if len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z' {
			if _, hasDoc := decl["doc"]; !hasDoc {
				line := 1
				if l, ok := decl["start_line"].(float64); ok {
					line = int(l)
				}
				issues = append(issues, types.LintIssue{
					Line:     line,
					Severity: "warning",
					Rule:     "missing-doc-comment",
					Message:  fmt.Sprintf("exported function %s should have a doc comment", name),
				})
			}
		}
	}
	return issues
}

func checkEmptyFunctions(astData map[string]interface{}) []types.LintIssue {
	var issues []types.LintIssue
	decls, ok := astData["decls"].([]interface{})
	if !ok {
		return nil
	}
	for _, d := range decls {
		decl, ok := d.(map[string]interface{})
		if !ok {
			continue
		}
		kind, _ := decl["kind"].(string)
		if kind != "func" {
			continue
		}
		startLine, _ := decl["start_line"].(float64)
		endLine, _ := decl["end_line"].(float64)
		if endLine-startLine <= 1 && startLine > 0 {
			name, _ := decl["name"].(string)
			issues = append(issues, types.LintIssue{
				Line:     int(startLine),
				Severity: "info",
				Rule:     "empty-function",
				Message:  fmt.Sprintf("function %s has an empty body", name),
			})
		}
	}
	return issues
}

func checkLongFunctions(astData map[string]interface{}) []types.LintIssue {
	var issues []types.LintIssue
	decls, ok := astData["decls"].([]interface{})
	if !ok {
		return nil
	}
	for _, d := range decls {
		decl, ok := d.(map[string]interface{})
		if !ok {
			continue
		}
		kind, _ := decl["kind"].(string)
		if kind != "func" {
			continue
		}
		startLine, _ := decl["start_line"].(float64)
		endLine, _ := decl["end_line"].(float64)
		length := endLine - startLine
		if length > 50 {
			name, _ := decl["name"].(string)
			issues = append(issues, types.LintIssue{
				Line:     int(startLine),
				Severity: "warning",
				Rule:     "long-function",
				Message:  fmt.Sprintf("function %s is %d lines long (>50)", name, int(length)),
			})
		}
	}
	return issues
}

func checkSourcePatterns(sourceCode string) []types.LintIssue {
	var issues []types.LintIssue
	lines := strings.Split(sourceCode, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Check for error suppression pattern
		if strings.Contains(trimmed, "_ = ") || strings.Contains(trimmed, "_ =\t") {
			issues = append(issues, types.LintIssue{
				Line:     i + 1,
				Severity: "error",
				Rule:     "unchecked-error",
				Message:  "error return value is discarded",
			})
		}
	}
	return issues
}

func generatePlaceholderPatches(issues []types.LintIssue) []string {
	var patches []string
	for _, issue := range issues {
		if issue.Rule == "missing-doc-comment" {
			patches = append(patches, fmt.Sprintf(
				"--- a/file.go\n+++ b/file.go\n@@ -%d,0 +%d,1 @@\n+// TODO: add doc comment\n",
				issue.Line, issue.Line,
			))
		}
	}
	return patches
}
