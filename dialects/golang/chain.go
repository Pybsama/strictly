package golang

import (
	"go/ast"
	"go/token"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// itinerary collects the call chains of a function body, in source order.
type itinerary struct {
	fset     *token.FileSet
	path     string
	packages map[string]bool
	chains   route
}

// route holds the call chains found so far.
type route []artifact.Chain

func (r *route) add(chain artifact.Chain) {
	*r = append(*r, chain)
}

// chainsIn returns every call chain written under a node, including the ones inside the
// arguments of another call and inside function literals.
func chainsIn(fset *token.FileSet, path string, node ast.Node, packages map[string]bool) artifact.Chains {
	travelled := &itinerary{fset: fset, path: path, packages: packages}
	ast.Inspect(node, travelled.visit)
	return artifact.Chains(travelled.chains)
}

func (i *itinerary) visit(node ast.Node) bool {
	call, isCall := node.(*ast.CallExpr)
	if !isCall {
		return true
	}
	i.record(call)
	i.descend(call)
	return false
}

func (i *itinerary) record(call *ast.CallExpr) {
	start, steps := unwindChain(call, nil)
	if start.name == "" || len(steps) == 0 {
		return
	}
	position := i.fset.Position(start.pos)
	i.chains.add(artifact.Chain{
		Initiator:     start.name,
		IsPackageCall: start.isIdentifier && i.packages[start.name],
		Steps:         steps,
		At:            artifact.Location{Path: i.path, Line: position.Line, Column: position.Column},
	})
}

// descend follows the spine of a recorded chain down to its origin. The calls on the spine are
// already part of that chain; only what hangs off it (arguments, indexes, the origin) is visited.
func (i *itinerary) descend(expr ast.Expr) {
	switch node := expr.(type) {
	case *ast.CallExpr:
		i.inspect(node.Args...)
		i.descend(node.Fun)
	case *ast.SelectorExpr:
		i.descend(node.X)
	case *ast.ParenExpr:
		i.descend(node.X)
	case *ast.StarExpr:
		i.descend(node.X)
	case *ast.TypeAssertExpr:
		i.descend(node.X)
	case *ast.IndexExpr:
		i.inspect(node.Index)
		i.descend(node.X)
	default:
		i.inspect(expr)
	}
}

func (i *itinerary) inspect(exprs ...ast.Expr) {
	for _, expr := range exprs {
		ast.Inspect(expr, i.visit)
	}
}

// origin is where a call chain starts.
type origin struct {
	name         string
	pos          token.Pos
	isIdentifier bool // A bare name, the only origin that can be a package
}

// unwindChain walks a call chain from its last step back to its origin. Indexing, slicing,
// dereferencing, parentheses and type assertions are transparent: orders[0].Customer().Wallet()
// starts at orders. A chain that starts anywhere else has no name and is not reported.
func unwindChain(expr ast.Expr, steps []string) (origin, []string) {
	switch node := expr.(type) {
	case *ast.CallExpr:
		return unwindChain(node.Fun, steps)
	case *ast.SelectorExpr:
		return unwindChain(node.X, append([]string{node.Sel.Name}, steps...))
	case *ast.CompositeLit:
		return origin{name: literalName(node), pos: node.Pos()}, steps
	case *ast.Ident:
		return origin{name: node.Name, pos: node.Pos(), isIdentifier: true}, steps
	}
	if wrapped, isWrapper := wrappedBy(expr); isWrapper {
		return unwindChain(wrapped, steps)
	}
	return origin{}, nil
}

// wrappedBy returns the expression inside a form that does not change which value a chain is
// called on: (x), *x, &x, x.(T), x[i], x[i, j] and x[a:b].
func wrappedBy(expr ast.Expr) (ast.Expr, bool) {
	switch node := expr.(type) {
	case *ast.ParenExpr:
		return node.X, true
	case *ast.StarExpr:
		return node.X, true
	case *ast.UnaryExpr:
		return node.X, true
	case *ast.TypeAssertExpr:
		return node.X, true
	case *ast.IndexExpr:
		return node.X, true
	case *ast.IndexListExpr:
		return node.X, true
	case *ast.SliceExpr:
		return node.X, true
	}
	return nil, false
}

// literalName names the type built by a composite literal (Cart{} => Cart, shop.Cart{} => Cart).
func literalName(lit *ast.CompositeLit) string {
	if qualified, ok := lit.Type.(*ast.SelectorExpr); ok {
		return qualified.Sel.Name
	}
	if lit.Type == nil {
		return ""
	}
	return unwrapTypeName(lit.Type)
}
