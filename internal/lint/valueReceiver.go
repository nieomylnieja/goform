package lint

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

var valueReceiver = &analysis.Analyzer{
	Name: "valueReceiver",
	Doc:  "prefer value receivers for small read-only structs",
	Run:  runValueReceiver,
}

type valueReceiverMethod struct {
	declaration  *ast.FuncDecl
	receiverType *types.Named
}

func runValueReceiver(pass *analysis.Pass) (any, error) {
	var methods []valueReceiverMethod
	needsPointer := make(map[*types.Named]bool)
	for _, file := range pass.Files {
		generated := fileIsGenerated(pass, file)
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil {
				continue
			}
			//nolint:revive // A type-checked method declaration always has a signature.
			signature := pass.TypesInfo.Defs[method.Name].Type().(*types.Signature)
			receiver := signature.Recv()
			named, pointer := receiverNamedType(receiver.Type())
			if named == nil || !receiverTypeIsCopyable(pass, named) {
				continue
			}
			if method.Body == nil || !receiverMethodIsReadOnly(pass, method, receiver) {
				needsPointer[named] = true
				continue
			}
			if pointer && !generated {
				methods = append(methods, valueReceiverMethod{
					declaration:  method,
					receiverType: named,
				})
			}
		}
	}
	for _, method := range methods {
		if needsPointer[method.receiverType] {
			continue
		}
		receiverType := method.declaration.Recv.List[0].Type
		description := "read-only"
		if method.receiverType.Underlying().(*types.Struct).NumFields() == 0 {
			description = "empty"
		}
		pass.Report(analysis.Diagnostic{
			Pos:     receiverType.Pos(),
			End:     receiverType.End(),
			Message: "use a value receiver for " + description + " struct " + method.receiverType.Obj().Name(),
		})
	}
	return nil, nil
}

func receiverNamedType(typ types.Type) (*types.Named, bool) {
	typ = types.Unalias(typ)
	pointer, isPointer := typ.(*types.Pointer)
	if isPointer {
		typ = types.Unalias(pointer.Elem())
	}
	if named, ok := typ.(*types.Named); ok {
		return named.Origin(), isPointer
	}
	return nil, isPointer
}

func receiverTypeIsCopyable(pass *analysis.Pass, named *types.Named) bool {
	_, ok := named.Underlying().(*types.Struct)
	if !ok || !receiverFieldsAreCopyable(named, pass.Pkg) {
		return false
	}
	const maxBytes = 128
	if pass.TypesSizes == nil {
		return false
	}
	size := pass.TypesSizes.Sizeof(named)
	return size >= 0 && size <= maxBytes
}

func receiverFieldsAreCopyable(typ types.Type, pkg *types.Package) bool {
	typ = types.Unalias(typ)
	if named, ok := typ.(*types.Named); ok {
		methods := types.NewMethodSet(types.NewPointer(named))
		if methods.Lookup(nil, "Lock") != nil && methods.Lookup(nil, "Unlock") != nil {
			return false
		}
		if structure, ok := named.Underlying().(*types.Struct); ok {
			// Imported structs can have copy restrictions that are not visible in their fields.
			// Nonempty generic structs can have an unresolved copy size.
			if named.Obj().Pkg() != pkg || (structure.NumFields() > 0 && named.TypeParams().Len() > 0) {
				return false
			}
		}
	}
	switch typ := typ.Underlying().(type) {
	case *types.Basic:
		return typ.Kind() != types.UnsafePointer
	case *types.Array:
		return receiverFieldsAreCopyable(typ.Elem(), pkg)
	case *types.Struct:
		for field := range typ.Fields() {
			if !receiverFieldsAreCopyable(field.Type(), pkg) {
				return false
			}
		}
		return true
	case *types.Pointer, *types.Slice, *types.Map, *types.Chan, *types.Signature, *types.Interface:
		return true
	default:
		return false
	}
}

func receiverMethodIsReadOnly(pass *analysis.Pass, method *ast.FuncDecl, receiver *types.Var) bool {
	named, _ := receiverNamedType(receiver.Type())
	hasFields := named.Underlying().(*types.Struct).NumFields() > 0
	readOnly := true
	ast.PreorderStack(method.Body, nil, func(node ast.Node, stack []ast.Node) bool {
		if !readOnly {
			return false
		}
		// Empty structs have no field snapshot for another alias to change.
		if hasFields && !receiverOperationIsReadOnly(pass, method, receiver, node) {
			readOnly = false
			return false
		}
		if ident, ok := node.(*ast.Ident); ok && pass.TypesInfo.Uses[ident] == receiver {
			readOnly = receiverUseIsReadOnly(pass, ident, stack)
		}
		return readOnly
	})
	return readOnly
}

func receiverOperationIsReadOnly(pass *analysis.Pass, method *ast.FuncDecl, receiver *types.Var, node ast.Node) bool {
	switch node := node.(type) {
	case *ast.CallExpr:
		return receiverCallIsReadOnly(pass, receiver, node)
	case *ast.AssignStmt:
		for _, lhs := range node.Lhs {
			if !receiverWritesLocalValue(pass, method, lhs) {
				return false
			}
		}
	case *ast.IncDecStmt:
		return receiverWritesLocalValue(pass, method, node.X)
	case *ast.RangeStmt:
		switch pass.TypesInfo.TypeOf(node.X).Underlying().(type) {
		case *types.Signature, *types.Chan:
			// Ranges can call an iterator or receive without an explicit call or receive expression.
			return false
		}
		return (node.Key == nil || receiverWritesLocalValue(pass, method, node.Key)) &&
			(node.Value == nil || receiverWritesLocalValue(pass, method, node.Value))
	case *ast.UnaryExpr:
		return node.Op != token.ARROW
	case *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt:
		return false
	}
	return true
}

func receiverCallIsReadOnly(pass *analysis.Pass, receiver *types.Var, call *ast.CallExpr) bool {
	if pass.TypesInfo.Types[call.Fun].IsType() {
		return true
	}
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		if builtin, ok := pass.TypesInfo.Uses[fun].(*types.Builtin); ok {
			switch builtin.Name() {
			case "len", "cap", "min", "max", "complex", "real", "imag", "new", "make":
				return true
			}
		}
	case *ast.SelectorExpr:
		ident, ok := ast.Unparen(fun.X).(*ast.Ident)
		selection := pass.TypesInfo.Selections[fun]
		// Receiver-use checks also require this to target a method on the same type.
		return ok && pass.TypesInfo.Uses[ident] == receiver && selection != nil && selection.Kind() == types.MethodVal
	}
	// An unknown call could modify the receiver through a callback or a global alias.
	return false
}

func receiverWritesLocalValue(pass *analysis.Pass, method *ast.FuncDecl, expr ast.Expr) bool {
	indirect := false
	for {
		switch node := ast.Unparen(expr).(type) {
		case *ast.SelectorExpr:
			expr, indirect = node.X, true
		case *ast.IndexExpr:
			expr, indirect = node.X, true
		case *ast.Ident:
			if node.Name == "_" {
				return true
			}
			variable, ok := pass.TypesInfo.ObjectOf(node).(*types.Var)
			return ok &&
				variable.Pos() >= method.Pos() &&
				variable.Pos() < method.End() &&
				(!indirect || receiverValueIsDetached(variable.Type()))
		default:
			return false
		}
	}
}

func receiverUseIsReadOnly(pass *analysis.Pass, receiver *ast.Ident, stack []ast.Node) bool {
	for _, node := range stack {
		switch node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		}
	}
	var expr ast.Expr = receiver
	field := false
	for i, node := range slices.Backward(stack) {
		switch parent := node.(type) {
		case *ast.ParenExpr:
			expr = parent
			continue
		case *ast.StarExpr:
			expr = parent
			continue
		case *ast.SelectorExpr:
			if parent.X == expr {
				selection := pass.TypesInfo.Selections[parent]
				if selection == nil {
					return false
				}
				if selection.Kind() != types.FieldVal {
					return !field && receiverCallsOwnMethod(pass, receiver, parent, stack[:i])
				}
				field, expr = true, parent
				continue
			}
		case *ast.IndexExpr:
			if parent.X == expr {
				expr = parent
				continue
			}
		case *ast.SliceExpr:
			if parent.X == expr {
				expr = parent
				continue
			}
		}
		return field && receiverFieldUseIsReadOnly(pass, expr, node)
	}
	return false
}

func receiverCallsOwnMethod(pass *analysis.Pass, receiver *ast.Ident, method *ast.SelectorExpr, stack []ast.Node) bool {
	for len(stack) > 0 {
		parent := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, paren := parent.(*ast.ParenExpr); paren {
			continue
		}
		call, ok := parent.(*ast.CallExpr)
		if !ok || ast.Unparen(call.Fun) != method {
			return false
		}
		selection := pass.TypesInfo.Selections[method]
		//nolint:revive // The caller excludes fields, so this selection refers to a method.
		signature := selection.Obj().Type().(*types.Signature)
		target, _ := receiverNamedType(signature.Recv().Type())
		source, _ := receiverNamedType(pass.TypesInfo.TypeOf(receiver))
		return target == source
	}
	return false
}

func receiverFieldUseIsReadOnly(pass *analysis.Pass, expr ast.Expr, parent ast.Node) bool {
	switch parent := parent.(type) {
	case *ast.AssignStmt:
		if slices.Contains(parent.Lhs, expr) {
			return false
		}
	case *ast.IncDecStmt, *ast.SendStmt:
		return false
	case *ast.UnaryExpr:
		if parent.Op == token.AND || parent.Op == token.ARROW {
			return false
		}
	case *ast.RangeStmt:
		if parent.X != expr {
			return false
		}
		return receiverRangeCopiesValues(pass.TypesInfo.TypeOf(expr))
	case *ast.CallExpr:
		if parent.Fun == expr {
			return false
		}
		if ident, ok := ast.Unparen(parent.Fun).(*ast.Ident); ok {
			if builtin, ok := pass.TypesInfo.Uses[ident].(*types.Builtin); ok &&
				(builtin.Name() == "len" || builtin.Name() == "cap") {
				return true
			}
		}
	case *ast.BinaryExpr:
		if parent.Op == token.EQL || parent.Op == token.NEQ {
			return true
		}
	}
	// Passing or retaining a reference could mutate its target through an alias.
	return receiverValueIsDetached(pass.TypesInfo.TypeOf(expr))
}

func receiverValueIsDetached(typ types.Type) bool {
	switch typ := typ.Underlying().(type) {
	case *types.Basic:
		return typ.Kind() != types.UnsafePointer
	case *types.Array:
		return receiverValueIsDetached(typ.Elem())
	case *types.Struct:
		for field := range typ.Fields() {
			if !receiverValueIsDetached(field.Type()) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func receiverRangeCopiesValues(typ types.Type) bool {
	switch typ := typ.Underlying().(type) {
	case *types.Slice:
		return receiverValueIsDetached(typ.Elem())
	case *types.Map:
		return receiverValueIsDetached(typ.Key()) && receiverValueIsDetached(typ.Elem())
	default:
		return receiverValueIsDetached(typ)
	}
}
