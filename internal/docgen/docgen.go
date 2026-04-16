package docgen

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/caffcen/toolir-benchmark/internal/types"
)

// GenerateDocs generates Markdown documentation from AST JSON,
// annotated with lint issue counts per symbol.
func GenerateDocs(astJSON string, issues []types.LintIssue) (types.DocgenResponse, error) {
	var astData map[string]interface{}
	if err := json.Unmarshal([]byte(astJSON), &astData); err != nil {
		return types.DocgenResponse{}, fmt.Errorf("unmarshal AST: %w", err)
	}

	pkgName, _ := astData["package"].(string)

	var doc strings.Builder
	doc.WriteString(fmt.Sprintf("# Package %s\n\n", pkgName))

	issuesByLine := make(map[int]int)
	for _, issue := range issues {
		issuesByLine[issue.Line]++
	}

	var summaries []types.SymbolSummary

	decls, _ := astData["decls"].([]interface{})
	for _, d := range decls {
		decl, ok := d.(map[string]interface{})
		if !ok {
			continue
		}
		kind, _ := decl["kind"].(string)
		name, _ := decl["name"].(string)
		if name == "" {
			continue
		}

		startLine := 0
		endLine := 0
		if l, ok := decl["start_line"].(float64); ok {
			startLine = int(l)
		}
		if l, ok := decl["end_line"].(float64); ok {
			endLine = int(l)
		}

		issueCount := 0
		for line := startLine; line <= endLine; line++ {
			issueCount += issuesByLine[line]
		}

		switch kind {
		case "func":
			docComment, _ := decl["doc"].(string)
			doc.WriteString(fmt.Sprintf("## func %s\n\n", name))
			if docComment != "" {
				doc.WriteString(fmt.Sprintf("%s\n", strings.TrimSpace(docComment)))
			}
			if issueCount > 0 {
				doc.WriteString(fmt.Sprintf("**Lint issues**: %d\n", issueCount))
			}
			doc.WriteString("\n")
		case "type":
			docComment, _ := decl["doc"].(string)
			doc.WriteString(fmt.Sprintf("## type %s\n\n", name))
			if docComment != "" {
				doc.WriteString(fmt.Sprintf("%s\n", strings.TrimSpace(docComment)))
			}
			doc.WriteString("\n")
		}

		summaries = append(summaries, types.SymbolSummary{
			Name:       name,
			Kind:       kind,
			IssueCount: issueCount,
		})
	}

	return types.DocgenResponse{
		Documentation:   doc.String(),
		SymbolSummaries: summaries,
	}, nil
}
