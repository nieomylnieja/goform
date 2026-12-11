package format

import "go/ast"

type wrapFunctions struct{}

func (wf wrapFunctions) edits(s source) []editGroup {
	var groups []editGroup
	ast.PreorderStack(s.tree, nil, func(node ast.Node, stack []ast.Node) bool {
		var changes []edit
		switch n := node.(type) {
		case *ast.FuncDecl:
			changes = wf.wrapSignature(s, n.Type)
		case *ast.FuncLit:
			changes = wf.wrapSignature(s, n.Type)
		case *ast.FuncType:
			switch stack[len(stack)-1].(type) {
			case *ast.FuncDecl, *ast.FuncLit:
				return true
			}
			changes = wf.wrapSignature(s, n)
		case *ast.CallExpr:
			args := wf.callArguments(n)
			if wf.hasLineBreaks(s, args) {
				changes = args.wrap(s)
			}
		}
		if len(changes) == 0 {
			return true
		}
		groups = append(groups, editGroup{
			start: node.Pos(),
			end:   node.End(),
			edits: changes,
		})
		return true
	})
	return groups
}

func (wf wrapFunctions) wrapSignature(s source, sig *ast.FuncType) []edit {
	params := wf.signatureFields(sig.Params)
	results := wf.signatureFields(sig.Results)
	if wf.hasLineBreaks(s, params) {
		if edits := params.wrap(s); len(edits) > 0 {
			return edits
		}
	}
	if wf.hasLineBreaks(s, results) {
		return results.wrap(s)
	}
	return nil
}

func (wrapFunctions) callArguments(call *ast.CallExpr) *delimitedList {
	list := &delimitedList{
		open:  call.Lparen,
		close: call.Rparen,
		items: make([]listItem, len(call.Args)),
	}
	for i, arg := range call.Args {
		list.items[i] = listItem{start: arg.Pos(), end: arg.End()}
	}
	if call.Ellipsis.IsValid() {
		list.items[len(list.items)-1].end = call.Ellipsis + 3
	}
	return list
}

func (wrapFunctions) signatureFields(fields *ast.FieldList) *delimitedList {
	if fields == nil || !fields.Opening.IsValid() {
		return &delimitedList{}
	}
	list := &delimitedList{
		open:  fields.Opening,
		close: fields.Closing,
		items: make([]listItem, 0, fields.NumFields()),
	}
	for _, field := range fields.List {
		for i, name := range field.Names {
			switch {
			case i == len(field.Names)-1:
				list.items = append(list.items, listItem{start: name.Pos(), end: field.End()})
			default:
				list.items = append(list.items, listItem{
					start:      name.Pos(),
					end:        name.End(),
					sharedType: field.Type,
				})
			}
		}
		if len(field.Names) == 0 {
			list.items = append(list.items, listItem{start: field.Pos(), end: field.End()})
		}
	}
	return list
}

func (wrapFunctions) hasLineBreaks(s source, list *delimitedList) bool {
	if len(list.items) == 0 {
		return false
	}
	previous := list.open
	for _, item := range list.items {
		if s.line(previous) != s.line(item.start) {
			return true
		}
		previous = item.end
	}
	return s.line(previous) != s.line(list.close)
}
