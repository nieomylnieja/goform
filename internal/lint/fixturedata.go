package lint

// cspell:ignore Fset

import (
	"encoding/json"
	"go/ast"
	"go/constant"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var fixtureDataAnalyzer = &analysis.Analyzer{
	Name: "fixturedata",
	Doc:  "move large inline JSON test data to testdata files",
	Run:  runFixtureData,
}

func runFixtureData(pass *analysis.Pass) (any, error) {
	const minLines, minBytes = 10, 1024
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") || ast.IsGenerated(file) {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			expr, ok := node.(ast.Expr)
			if !ok {
				return true
			}
			switch expr.(type) {
			case *ast.BasicLit, *ast.BinaryExpr:
			default:
				return true
			}
			value := pass.TypesInfo.Types[expr].Value
			if value == nil || value.Kind() != constant.String {
				return true
			}
			text := strings.Trim(constant.StringVal(value), " \t\r\n")
			if len(text) > 0 && (text[0] == '{' || text[0] == '[') &&
				(len(text) >= minBytes || strings.Count(text, "\n")+1 >= minLines) && json.Valid([]byte(text)) {
				pass.Report(analysis.Diagnostic{
					Pos:     expr.Pos(),
					End:     expr.End(),
					Message: "move large inline JSON test data to a file in testdata and read or embed it",
				})
			}
			// Check the complete constant, without reporting its fragments or repeated references.
			return false
		})
	}
	return nil, nil
}
