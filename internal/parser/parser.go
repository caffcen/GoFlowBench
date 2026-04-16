package parser

import (
	"encoding/json"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/scanner"
	"go/token"
	"strings"

	"github.com/caffcen/toolir-benchmark/internal/types"
)

// ParseSource parses Go source code and returns a full ParseResponse
// including dead outputs (tokens, complexity_metrics).
func ParseSource(sourceCode, filename string) (types.ParseResponse, error) {
	fset := token.NewFileSet()
	f, err := goparser.ParseFile(fset, filename, sourceCode, goparser.ParseComments)
	if err != nil {
		return types.ParseResponse{}, fmt.Errorf("parse: %w", err)
	}

	astJSON, err := serializeAST(f, fset)
	if err != nil {
		return types.ParseResponse{}, fmt.Errorf("serialize AST: %w", err)
	}

	return types.ParseResponse{
		ASTJson:           astJSON,
		SymbolTable:       extractSymbolTable(f, fset),
		Imports:           extractImports(f),
		Tokens:            extractTokens(sourceCode),
		ComplexityMetrics: computeComplexity(f, sourceCode),
	}, nil
}

func serializeAST(f *ast.File, fset *token.FileSet) (string, error) {
	node := astToMap(f, fset)
	data, err := json.Marshal(node)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func astToMap(f *ast.File, fset *token.FileSet) map[string]interface{} {
	result := map[string]interface{}{
		"package": f.Name.Name,
	}

	var decls []map[string]interface{}
	for _, d := range f.Decls {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			fd := map[string]interface{}{
				"kind":       "func",
				"name":       decl.Name.Name,
				"start_line": fset.Position(decl.Pos()).Line,
				"end_line":   fset.Position(decl.End()).Line,
			}
			if decl.Doc != nil {
				fd["doc"] = decl.Doc.Text()
			}
			if decl.Recv != nil && len(decl.Recv.List) > 0 {
				fd["receiver"] = true
			}
			decls = append(decls, fd)
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					td := map[string]interface{}{
						"kind": "type",
						"name": s.Name.Name,
					}
					if decl.Doc != nil {
						td["doc"] = decl.Doc.Text()
					}
					decls = append(decls, td)
				case *ast.ValueSpec:
					for _, name := range s.Names {
						decls = append(decls, map[string]interface{}{
							"kind": "var",
							"name": name.Name,
						})
					}
				}
			}
		}
	}
	result["decls"] = decls

	var imports []string
	for _, imp := range f.Imports {
		imports = append(imports, strings.Trim(imp.Path.Value, `"`))
	}
	result["imports"] = imports

	return result
}

func extractSymbolTable(f *ast.File, fset *token.FileSet) types.SymbolTable {
	var st types.SymbolTable
	for _, d := range f.Decls {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			fi := types.FunctionInfo{
				Name:      decl.Name.Name,
				StartLine: fset.Position(decl.Pos()).Line,
				EndLine:   fset.Position(decl.End()).Line,
			}
			if decl.Doc != nil {
				fi.DocComment = decl.Doc.Text()
			}
			if decl.Type.Params != nil {
				for _, p := range decl.Type.Params.List {
					fi.Params = append(fi.Params, formatFieldType(p))
				}
			}
			if decl.Type.Results != nil {
				for _, r := range decl.Type.Results.List {
					fi.Returns = append(fi.Returns, formatFieldType(r))
				}
			}
			st.Functions = append(st.Functions, fi)
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					ti := types.TypeInfo{
						Name: s.Name.Name,
						Kind: fmt.Sprintf("%T", s.Type),
					}
					if decl.Doc != nil {
						ti.DocComment = decl.Doc.Text()
					}
					st.Types = append(st.Types, ti)
				case *ast.ValueSpec:
					for _, name := range s.Names {
						vi := types.VarInfo{Name: name.Name}
						if s.Type != nil {
							vi.TypeHint = fmt.Sprintf("%T", s.Type)
						}
						st.Vars = append(st.Vars, vi)
					}
				}
			}
		}
	}
	return st
}

func formatFieldType(field *ast.Field) string {
	if field.Type == nil {
		return "unknown"
	}
	switch t := field.Type.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return "*" + id.Name
		}
		return "*unknown"
	case *ast.ArrayType:
		if id, ok := t.Elt.(*ast.Ident); ok {
			return "[]" + id.Name
		}
		return "[]unknown"
	case *ast.SelectorExpr:
		if x, ok := t.X.(*ast.Ident); ok {
			return x.Name + "." + t.Sel.Name
		}
		return t.Sel.Name
	default:
		return fmt.Sprintf("%T", field.Type)
	}
}

func extractImports(f *ast.File) []string {
	var imports []string
	for _, imp := range f.Imports {
		imports = append(imports, strings.Trim(imp.Path.Value, `"`))
	}
	return imports
}

func extractTokens(sourceCode string) []types.Token {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(sourceCode))

	var s scanner.Scanner
	s.Init(file, []byte(sourceCode), nil, scanner.ScanComments)

	var tokens []types.Token
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		tokens = append(tokens, types.Token{
			Type:     tok.String(),
			Value:    lit,
			Position: int(pos),
		})
	}
	return tokens
}

func computeComplexity(f *ast.File, sourceCode string) types.ComplexityMetrics {
	lines := strings.Count(sourceCode, "\n") + 1
	cyclomatic := 1

	ast.Inspect(f, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt,
			*ast.CaseClause, *ast.CommClause:
			cyclomatic++
		}
		if bin, ok := n.(*ast.BinaryExpr); ok {
			if bin.Op == token.LAND || bin.Op == token.LOR {
				cyclomatic++
			}
		}
		return true
	})

	return types.ComplexityMetrics{
		Cyclomatic: cyclomatic,
		Lines:      lines,
	}
}
