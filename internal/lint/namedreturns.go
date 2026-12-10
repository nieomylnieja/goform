package lint

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var namedReturnsAnalyzer = &analysis.Analyzer{
	Name: "namedreturns",
	Doc:  "require named results in signatures with three or more results",
	Run:  runNamedReturns,
}

func runNamedReturns(pass *analysis.Pass) (any, error) {
	const minResults = 3
	for _, file := range pass.Files {
		for node := range ast.Preorder(file) {
			signature, ok := node.(*ast.FuncType)
			if !ok || signature.Results == nil || signature.Results.NumFields() < minResults {
				continue
			}
			if hasUnnamedResult(signature.Results) {
				pass.Report(analysis.Diagnostic{
					Pos:     signature.Results.Pos(),
					End:     signature.Results.End(),
					Message: "signatures with three or more results must name each result",
				})
			}
		}
	}
	return nil, nil
}

func hasUnnamedResult(results *ast.FieldList) bool {
	for _, field := range results.List {
		if len(field.Names) == 0 {
			return true
		}
		for _, name := range field.Names {
			if name.Name == "_" {
				return true
			}
		}
	}
	return false
}
