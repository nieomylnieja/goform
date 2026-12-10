package lint

import (
	"fmt"
	"go/ast"
	"go/types"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

var receiverNamesAnalyzer = &analysis.Analyzer{
	Name: "receivernames",
	Doc:  "require short receiver names derived from the receiver type",
	Run:  runReceiverNames,
}

func runReceiverNames(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		for _, declaration := range file.Decls {
			method, ok := declaration.(*ast.FuncDecl)
			if !ok || method.Recv == nil {
				continue
			}
			for _, receiver := range method.Recv.List {
				typeName := receiverTypeName(pass.TypesInfo, receiver.Type)
				if typeName == "" {
					continue
				}
				for _, name := range receiver.Names {
					if validReceiverName(name.Name, typeName) {
						continue
					}
					pass.Report(analysis.Diagnostic{
						Pos: name.Pos(),
						End: name.End(),
						Message: fmt.Sprintf(
							"receiver name %q must be a one- or two-letter lowercase abbreviation of %s",
							name.Name, typeName,
						),
					})
				}
			}
		}
	}
	return nil, nil
}

func receiverTypeName(info *types.Info, expression ast.Expr) string {
	switch expression := expression.(type) {
	case *ast.Ident:
		if object, ok := info.Uses[expression].(*types.TypeName); ok {
			return object.Name()
		}
	case *ast.StarExpr:
		return receiverTypeName(info, expression.X)
	case *ast.ParenExpr:
		return receiverTypeName(info, expression.X)
	case *ast.IndexExpr:
		return receiverTypeName(info, expression.X)
	case *ast.IndexListExpr:
		return receiverTypeName(info, expression.X)
	}
	return ""
}

func validReceiverName(name, typeName string) bool {
	letters := []rune(name)
	if len(letters) == 0 || len(letters) > 2 {
		return false
	}
	for _, letter := range letters {
		if !unicode.IsLetter(letter) || unicode.IsUpper(letter) || unicode.IsTitle(letter) {
			return false
		}
	}

	typeLetters := []rune(typeName)
	for i, letter := range typeLetters {
		if !receiverWordStart(typeLetters, i) || letters[0] != unicode.ToLower(letter) {
			continue
		}
		if len(letters) == 1 || i+1 < len(typeLetters) && letters[1] == unicode.ToLower(typeLetters[i+1]) {
			return true
		}
		for j := i + 1; j < len(typeLetters); j++ {
			if receiverWordStart(typeLetters, j) {
				if letters[1] == unicode.ToLower(typeLetters[j]) {
					return true
				}
				break
			}
		}
	}
	return false
}

// An uppercase run forms one word, except its final letter can start the next word.
func receiverWordStart(letters []rune, i int) bool {
	if i == 0 || letters[i-1] == '_' {
		return unicode.IsLetter(letters[i])
	}
	capital := unicode.IsUpper(letters[i]) || unicode.IsTitle(letters[i])
	previousCapital := unicode.IsUpper(letters[i-1]) || unicode.IsTitle(letters[i-1])
	return capital && (!previousCapital || i+1 < len(letters) && unicode.IsLower(letters[i+1]))
}
