package lint

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

var structReturn = &analysis.Analyzer{
	Name: "structReturn",
	Doc:  "check for functions returning structs with three or more fields by value",
	Run:  runStructReturn,
}

func runStructReturn(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if fileIsGenerated(pass, file) {
			continue
		}
		for node := range ast.Preorder(file) {
			switch node := node.(type) {
			case *ast.FuncDecl:
				//nolint:revive // A type-checked function declaration always has a signature.
				sig := pass.TypesInfo.Defs[node.Name].Type().(*types.Signature)
				checkStructReturns(pass, node.Type, sig.Recv())
			case *ast.FuncLit:
				checkStructReturns(pass, node.Type, nil)
			}
		}
	}
	return nil, nil
}

func checkStructReturns(pass *analysis.Pass, fn *ast.FuncType, receiver *types.Var) {
	if fn.Results == nil {
		return
	}

	var receiverType types.Type
	if receiver != nil {
		receiverType = types.Unalias(receiver.Type())
		if pointer, ok := receiverType.(*types.Pointer); ok {
			receiverType = pointer.Elem()
		}
	}

	const minFields = 3
	for _, result := range fn.Results.List {
		typ := pass.TypesInfo.TypeOf(result.Type)
		structure, ok := typ.Underlying().(*types.Struct)
		if !ok || structure.NumFields() < minFields {
			continue
		}
		if receiverType != nil && types.Identical(typ, receiverType) {
			continue
		}
		pass.Report(analysis.Diagnostic{
			Pos: result.Type.Pos(),
			End: result.Type.End(),
			Message: fmt.Sprintf(
				"consider returning a pointer instead of a struct value with %d fields",
				structure.NumFields(),
			),
		})
	}
}
