package golang

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// accessorOf recognizes a method whose whole body returns one field of its receiver
// (`return c.owner`) or stores one parameter in it (`c.owner = owner`). Anything else, a function
// without a receiver or a receiver without a name is no accessor.
func accessorOf(function *ast.FuncDecl) artifact.Accessor {
	receiver := receiverName(function)
	if receiver == "" || function.Body == nil || len(function.Body.List) != 1 {
		return artifact.Accessor{}
	}
	switch only := function.Body.List[0].(type) {
	case *ast.ReturnStmt:
		return getterOf(receiver, function.Type, only)
	case *ast.AssignStmt:
		return setterOf(receiver, function.Type, only)
	}
	return artifact.Accessor{}
}

// receiverName is the name a method gives its receiver; empty for a function or an unnamed receiver.
func receiverName(function *ast.FuncDecl) string {
	if function.Recv == nil || len(function.Recv.List) != 1 || len(function.Recv.List[0].Names) != 1 {
		return ""
	}
	return function.Recv.List[0].Names[0].Name
}

// getterOf reads `return c.field` in a method that takes nothing.
func getterOf(receiver string, signature *ast.FuncType, returned *ast.ReturnStmt) artifact.Accessor {
	if signature.Params.NumFields() != 0 || len(returned.Results) != 1 {
		return artifact.Accessor{}
	}
	field, own := ownField(receiver, returned.Results[0])
	if !own {
		return artifact.Accessor{}
	}
	return artifact.Accessor{Kind: artifact.AccessorGetter, Field: field}
}

// setterOf reads `c.field = parameter` in a method.
func setterOf(receiver string, signature *ast.FuncType, assigned *ast.AssignStmt) artifact.Accessor {
	if assigned.Tok != token.ASSIGN || len(assigned.Lhs) != 1 || len(assigned.Rhs) != 1 {
		return artifact.Accessor{}
	}
	field, own := ownField(receiver, assigned.Lhs[0])
	if !own || !isParameter(signature, assigned.Rhs[0]) {
		return artifact.Accessor{}
	}
	return artifact.Accessor{Kind: artifact.AccessorSetter, Field: field}
}

// ownField reads receiver.field, also written as *receiver.field, &receiver.field or in parentheses.
func ownField(receiver string, expr ast.Expr) (string, bool) {
	selected, isSelector := unwrapped(expr).(*ast.SelectorExpr)
	if !isSelector {
		return "", false
	}
	owner, isName := selected.X.(*ast.Ident)
	return selected.Sel.Name, isName && owner.Name == receiver
}

// isParameter reports whether an expression is the bare name of a parameter of the function.
func isParameter(signature *ast.FuncType, expr ast.Expr) bool {
	name, isName := unwrapped(expr).(*ast.Ident)
	if !isName || signature.Params == nil {
		return false
	}
	return slices.ContainsFunc(signature.Params.List, func(declared *ast.Field) bool {
		return slices.ContainsFunc(declared.Names, func(written *ast.Ident) bool { return written.Name == name.Name })
	})
}
