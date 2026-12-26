package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Inspect translates a Go source file into a language-agnostic artifact.Artifact.
func Inspect(path string, src []byte) (*artifact.Artifact, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return nil, err
	}

	importedPkgs := extractPackageNames(file)
	scope := surveyScope(file)

	var types artifact.Types
	var behaviors artifact.Behaviors
	for _, decl := range file.Decls {
		types = append(types, typesDeclaredBy(fset, path, decl)...)
		behaviors = append(behaviors, behaviorsDeclaredBy(fset, path, decl, importedPkgs, scope)...)
	}

	return &artifact.Artifact{
		Path:        path,
		Dialect:     "go",
		PackageName: file.Name.Name,
		Imports:     extractImports(file),
		Types:       types,
		Behaviors:   behaviors,
	}, nil
}

// typesDeclaredBy returns the types of a type declaration, and nothing for any other declaration.
func typesDeclaredBy(fset *token.FileSet, path string, decl ast.Decl) artifact.Types {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.TYPE {
		return nil
	}
	return extractTypes(fset, path, gen)
}

// behaviorsDeclaredBy returns the behavior of a function declaration, and nothing for any other declaration.
func behaviorsDeclaredBy(
	fset *token.FileSet,
	path string,
	decl ast.Decl,
	importedPkgs map[string]bool,
	scope scope,
) artifact.Behaviors {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok {
		return nil
	}
	behavior := extractBehavior(fset, path, fn, importedPkgs)
	behavior.Handlings = scope.handlingsIn(fset, path, fn)
	return artifact.Behaviors{behavior}
}

func extractImports(file *ast.File) artifact.Imports {
	imports := make(artifact.Imports, 0, len(file.Imports))
	for _, imp := range file.Imports {
		imports = append(imports, importOf(imp))
	}
	return imports
}

func importOf(imp *ast.ImportSpec) artifact.Import {
	declared := artifact.Import{Path: strings.Trim(imp.Path.Value, "`\"")}
	if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
		declared.Alias = imp.Name.Name
	}
	return declared
}

func extractPackageNames(file *ast.File) map[string]bool {
	pkgs := make(map[string]bool, len(file.Imports))
	for _, imp := range file.Imports {
		pkgs[localPackageName(imp)] = true
	}
	return pkgs
}

// localPackageName is the name an import is cited by: its alias, or the last element of its path.
func localPackageName(imp *ast.ImportSpec) string {
	if imp.Name != nil && imp.Name.Name != "_" && imp.Name.Name != "." {
		return imp.Name.Name
	}
	return filepath.Base(strings.Trim(imp.Path.Value, `"`))
}

func extractTypes(fset *token.FileSet, path string, gen *ast.GenDecl) artifact.Types {
	var specs artifact.Types
	for _, spec := range gen.Specs {
		specs = append(specs, extractType(fset, path, spec.(*ast.TypeSpec)))
	}
	return specs
}

func extractType(fset *token.FileSet, path string, ts *ast.TypeSpec) artifact.TypeSpec {
	start := fset.Position(ts.Pos())
	end := fset.Position(ts.End())
	return artifact.TypeSpec{
		Name:       ts.Name.Name,
		Underlying: referenceOf(ts.Type),
		IsAlias:    ts.Assign != token.NoPos,
		Fields:     extractFields(fset, path, ts.Type),
		LineCount:  end.Line - start.Line + 1,
		At:         artifact.Location{Path: path, Line: start.Line, Column: start.Column},
	}
}

func extractFields(fset *token.FileSet, path string, expr ast.Expr) artifact.Fields {
	st, ok := expr.(*ast.StructType)
	if !ok || st.Fields == nil {
		return nil
	}
	var fields artifact.Fields
	for _, f := range st.Fields.List {
		fields = append(fields, fieldsDeclaredBy(fset, path, f)...)
	}
	return fields
}

// fieldsDeclaredBy expands one struct field declaration (a, b T) into one FieldSpec per name.
// An embedded field has no name of its own and is known by its type name.
func fieldsDeclaredBy(fset *token.FileSet, path string, f *ast.Field) []artifact.FieldSpec {
	typeName, isPrim, _ := classifyFieldType(f.Type)
	ref := referenceOf(f.Type)
	spec := artifact.FieldSpec{
		TypeName:     typeName,
		Type:         ref,
		IsPrimitive:  isPrim,
		IsCollection: ref.Shape == artifact.ShapeCollection,
	}
	if len(f.Names) == 0 {
		pos := fset.Position(f.Type.Pos())
		spec.Name = ref.Name
		spec.IsEmbedded = true
		spec.At = artifact.Location{Path: path, Line: pos.Line, Column: pos.Column}
		return []artifact.FieldSpec{spec}
	}
	fields := make([]artifact.FieldSpec, 0, len(f.Names))
	for _, name := range f.Names {
		pos := fset.Position(name.Pos())
		spec.Name = name.Name
		spec.At = artifact.Location{Path: path, Line: pos.Line, Column: pos.Column}
		fields = append(fields, spec)
	}
	return fields
}

// referenceOf translates a Go type expression into the structural shape the axioms reason about.
// Pointers and generic instantiations are transparent; []byte and []rune are raw text, not collections.
func referenceOf(expr ast.Expr) artifact.Reference {
	switch t := expr.(type) {
	case *ast.ParenExpr:
		return referenceOf(t.X)
	case *ast.StarExpr:
		return referenceOf(t.X)
	case *ast.IndexExpr:
		return referenceOf(t.X)
	case *ast.IndexListExpr:
		return referenceOf(t.X)
	case *ast.ArrayType:
		return sequenceReference(t)
	case *ast.MapType:
		return artifact.Reference{Shape: artifact.ShapeCollection}
	case *ast.StructType:
		return artifact.Reference{Shape: artifact.ShapeStruct}
	case *ast.Ident:
		return artifact.Named("", t.Name)
	case *ast.SelectorExpr:
		return qualifiedReference(t)
	}
	return artifact.Reference{Shape: artifact.ShapeOpaque}
}

func sequenceReference(t *ast.ArrayType) artifact.Reference {
	if elem, ok := t.Elt.(*ast.Ident); ok && (elem.Name == "byte" || elem.Name == "rune") {
		return artifact.Reference{Shape: artifact.ShapeOpaque}
	}
	return artifact.Reference{Shape: artifact.ShapeCollection}
}

func qualifiedReference(t *ast.SelectorExpr) artifact.Reference {
	pkg, ok := t.X.(*ast.Ident)
	if !ok {
		return artifact.Reference{Shape: artifact.ShapeOpaque}
	}
	return artifact.Named(pkg.Name, t.Sel.Name)
}

func classifyFieldType(expr ast.Expr) (typeName string, isPrimitive bool, isCollection bool) {
	switch t := expr.(type) {
	case *ast.ArrayType:
		return "slice/array", false, true
	case *ast.MapType:
		return "map", false, true
	case *ast.Ident:
		return t.Name, isGoPrimitive(t.Name), false
	case *ast.StarExpr:
		inner, _, _ := classifyFieldType(t.X)
		return "*" + inner, false, false
	default:
		return "complex", false, false
	}
}

func isGoPrimitive(name string) bool {
	switch name {
	case "string", "bool", "byte", "rune",
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		"float32", "float64", "complex64", "complex128":
		return true
	default:
		return false
	}
}

func extractBehavior(fset *token.FileSet, path string, fn *ast.FuncDecl, importedPkgs map[string]bool) artifact.Behavior {
	b := artifact.Behavior{
		Name: fn.Name.Name,
	}

	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		b.OwnerAlias, b.OwnerType = receiverOf(fn.Recv.List[0])
	}

	if fn.Type != nil && fn.Type.Results != nil && len(fn.Type.Results.List) > 0 {
		b.ReturnType = unwrapTypeName(fn.Type.Results.List[0].Type)
	}

	if fn.Body != nil {
		b.Blocks, b.Chains = inspectStmtList(fset, path, fn.Body.List, importedPkgs)
	}

	return b
}

// receiverOf returns the alias and the type name of a method receiver.
func receiverOf(recv *ast.Field) (alias, typeName string) {
	if len(recv.Names) > 0 {
		alias = recv.Names[0].Name
	}
	return alias, unwrapTypeName(recv.Type)
}

func inspectStmtList(
	fset *token.FileSet,
	path string,
	stmts []ast.Stmt,
	importedPkgs map[string]bool,
) ([]artifact.Block, artifact.Chains) {
	var blocks []artifact.Block
	var chains artifact.Chains

	for _, stmt := range stmts {
		chains = append(chains, chainsIn(fset, path, stmt, importedPkgs)...)
		blocks = append(blocks, controlBlocksIn(fset, path, stmt, importedPkgs)...)
	}

	return blocks, chains
}

// chainsIn collects all call chains present anywhere inside a statement.
func chainsIn(fset *token.FileSet, path string, stmt ast.Stmt, importedPkgs map[string]bool) artifact.Chains {
	var chains artifact.Chains
	ast.Inspect(stmt, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if chain, ok := buildChain(fset, path, call, importedPkgs); ok {
			chains = append(chains, chain)
		}
		return false // Avoid double-counting inner calls already captured in the chain
	})
	return chains
}

// controlBlocksIn returns the control block a statement opens, and nothing for any other statement.
func controlBlocksIn(fset *token.FileSet, path string, stmt ast.Stmt, importedPkgs map[string]bool) []artifact.Block {
	block, ok := extractControlBlock(fset, path, stmt, importedPkgs)
	if !ok {
		return nil
	}
	return []artifact.Block{block}
}

func extractControlBlock(
	fset *token.FileSet,
	path string,
	stmt ast.Stmt,
	importedPkgs map[string]bool,
) (artifact.Block, bool) {
	switch s := stmt.(type) {
	case *ast.IfStmt:
		pos := fset.Position(s.If)
		children, _ := inspectStmtList(fset, path, s.Body.List, importedPkgs)
		blk := artifact.Block{
			Kind:     artifact.BlockIf,
			At:       artifact.Location{Path: path, Line: pos.Line, Column: pos.Column},
			Children: children,
		}
		if s.Else != nil {
			elsePos := fset.Position(s.Else.Pos())
			blk.HasElse = true
			blk.ElseAt = artifact.Location{Path: path, Line: elsePos.Line, Column: elsePos.Column}

			switch e := s.Else.(type) {
			case *ast.BlockStmt:
				elseChildren, _ := inspectStmtList(fset, path, e.List, importedPkgs)
				blk.ElseBranch = &artifact.Block{
					Kind:     artifact.BlockIf,
					At:       blk.ElseAt,
					Children: elseChildren,
				}
			case *ast.IfStmt:
				if nestedIf, ok := extractControlBlock(fset, path, e, importedPkgs); ok {
					blk.ElseBranch = &nestedIf
				}
			}
		}
		return blk, true

	case *ast.ForStmt:
		pos := fset.Position(s.For)
		children, _ := inspectStmtList(fset, path, s.Body.List, importedPkgs)
		return artifact.Block{
			Kind:     artifact.BlockLoop,
			At:       artifact.Location{Path: path, Line: pos.Line, Column: pos.Column},
			Children: children,
		}, true

	case *ast.RangeStmt:
		pos := fset.Position(s.For)
		children, _ := inspectStmtList(fset, path, s.Body.List, importedPkgs)
		return artifact.Block{
			Kind:     artifact.BlockLoop,
			At:       artifact.Location{Path: path, Line: pos.Line, Column: pos.Column},
			Children: children,
		}, true

	case *ast.SwitchStmt:
		pos := fset.Position(s.Switch)
		children, _ := inspectStmtList(fset, path, s.Body.List, importedPkgs)
		return artifact.Block{
			Kind:     artifact.BlockSwitch,
			At:       artifact.Location{Path: path, Line: pos.Line, Column: pos.Column},
			Children: children,
		}, true

	case *ast.TypeSwitchStmt:
		pos := fset.Position(s.Switch)
		children, _ := inspectStmtList(fset, path, s.Body.List, importedPkgs)
		return artifact.Block{
			Kind:     artifact.BlockSwitch,
			At:       artifact.Location{Path: path, Line: pos.Line, Column: pos.Column},
			Children: children,
		}, true
	}

	return artifact.Block{}, false
}

func buildChain(fset *token.FileSet, path string, expr ast.Expr, importedPkgs map[string]bool) (artifact.Chain, bool) {
	initiator, steps := unwindChain(expr, nil)
	if initiator == nil || len(steps) == 0 {
		return artifact.Chain{}, false
	}
	pos := fset.Position(initiator.Pos())
	return artifact.Chain{
		Initiator:     initiator.Name,
		IsPackageCall: importedPkgs[initiator.Name],
		Steps:         steps,
		At:            artifact.Location{Path: path, Line: pos.Line, Column: pos.Column},
	}, true
}

// unwindChain walks a call chain from its last step back to the identifier that starts it.
// It returns no initiator when the chain starts at anything other than an identifier.
func unwindChain(expr ast.Expr, steps []string) (*ast.Ident, []string) {
	switch node := expr.(type) {
	case *ast.CallExpr:
		return unwindChain(node.Fun, steps)
	case *ast.SelectorExpr:
		return unwindChain(node.X, append([]string{node.Sel.Name}, steps...))
	case *ast.Ident:
		return node, steps
	}
	return nil, nil
}

func unwrapTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return unwrapTypeName(t.X)
	case *ast.IndexExpr:
		return unwrapTypeName(t.X)
	case *ast.IndexListExpr:
		return unwrapTypeName(t.X)
	case *ast.Ident:
		return t.Name
	default:
		return ""
	}
}
