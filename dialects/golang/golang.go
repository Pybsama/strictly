package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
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
	scope := surveyScope(fset, path, file, importedPkgs)

	var types artifact.Types
	var behaviors artifact.Behaviors
	for _, decl := range file.Decls {
		types = append(types, typesDeclaredBy(fset, path, decl)...)
		behaviors = append(behaviors, behaviorsDeclaredBy(fset, path, decl, importedPkgs, scope)...)
	}

	return &artifact.Artifact{
		Path:        path,
		Dialect:     "go",
		Generated:   isGenerated(src[:fset.Position(file.Package).Offset]),
		PackageName: file.Name.Name,
		Imports:     extractImports(file),
		Types:       types,
		Variables:   scope.variables,
		Behaviors:   behaviors,
	}, nil
}

// generatedMarker is the line the Go tools agree on to mark a file as written by a program
// (https://go.dev/s/generatedcode).
var generatedMarker = regexp.MustCompile(`(?m)^// Code generated .* DO NOT EDIT\.\r?$`)

// isGenerated reports whether the text before the package clause carries the marker.
func isGenerated(preamble []byte) bool {
	return generatedMarker.Match(preamble)
}

// typesDeclaredBy returns the types of a type declaration, and nothing for any other declaration.
func typesDeclaredBy(fset *token.FileSet, path string, decl ast.Decl) artifact.Types {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.TYPE {
		return nil
	}
	return extractTypes(fset, path, gen)
}

// behaviorsDeclaredBy returns the behavior of a function declaration and the behaviors written
// in the initializers of package-level variables, and nothing for any other declaration.
func behaviorsDeclaredBy(
	fset *token.FileSet,
	path string,
	decl ast.Decl,
	importedPkgs map[string]bool,
	scope scope,
) artifact.Behaviors {
	if gen, ok := decl.(*ast.GenDecl); ok {
		return initializing{fset: fset, path: path, packages: importedPkgs, scope: scope}.behaviorsOf(gen)
	}
	fn, ok := decl.(*ast.FuncDecl)
	if !ok {
		return nil
	}
	behavior := extractBehavior(fset, path, fn)
	seen := scope.observe(fset, path, fn)
	behavior.Handlings, behavior.Intakes, behavior.Handovers = seen.handlings, seen.intakes, seen.handovers
	behavior.Forwards, behavior.Yields = seen.forwards, seen.yields
	if fn.Body != nil {
		behavior.Chains = chainsIn(fset, path, fn.Body, importedPkgs, seen.origins)
	}
	return artifact.Behaviors{behavior}
}

// initializing reads the code written where package-level variables are initialized: the
// function literals and the chains of `var handle = func() { ... }` or of a table of handlers.
// That code runs like any function body, so it is a Behavior named after the variable.
type initializing struct {
	fset     *token.FileSet
	path     string
	packages map[string]bool
	scope    scope
}

// behaviorsOf returns one Behavior for each variable of the declaration whose initializer does something.
func (i initializing) behaviorsOf(gen *ast.GenDecl) artifact.Behaviors {
	if gen.Tok != token.VAR {
		return nil
	}
	var behaviors artifact.Behaviors
	for _, spec := range gen.Specs {
		behaviors = append(behaviors, i.behaviorOf(spec.(*ast.ValueSpec))...)
	}
	return behaviors
}

// behaviorOf returns the Behavior of one initializer, or nothing when it holds no control block,
// no chain and no handling of a collection.
func (i initializing) behaviorOf(spec *ast.ValueSpec) artifact.Behaviors {
	if len(spec.Values) == 0 {
		return nil
	}
	written := make([]ast.Node, 0, len(spec.Values))
	for _, value := range spec.Values {
		written = append(written, value)
	}
	seen := i.scope.witnessing(i.fset, i.path, nil, written...)
	var chains artifact.Chains
	for _, value := range written {
		chains = append(chains, chainsIn(i.fset, i.path, value, i.packages, seen.origins)...)
	}
	behavior := artifact.Behavior{
		Name:      spec.Names[0].Name,
		Blocks:    blocksIn(i.fset, i.path, written...),
		Chains:    chains,
		Handlings: seen.handlings,
		Handovers: seen.handovers,
	}
	if behavior.IsIdle() {
		return nil
	}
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
	specs := make(artifact.Types, 0, len(gen.Specs))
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
		Methods:    extractMethods(ts.Type),
		LineCount:  end.Line - start.Line + 1,
		At:         artifact.Location{Path: path, Line: start.Line, Column: start.Column},
	}
}

// extractMethods lists the methods an interface declares, each with what it returns.
func extractMethods(expr ast.Expr) artifact.Methods {
	declared, ok := expr.(*ast.InterfaceType)
	if !ok || declared.Methods == nil {
		return nil
	}
	var methods artifact.Methods
	for _, member := range declared.Methods.List {
		methods = append(methods, methodsDeclaredBy(member)...)
	}
	return methods
}

// methodsDeclaredBy returns the methods of one interface member; an embedded interface or a
// type constraint declares none.
func methodsDeclaredBy(member *ast.Field) artifact.Methods {
	signature, ok := member.Type.(*ast.FuncType)
	if !ok {
		return nil
	}
	methods := make(artifact.Methods, 0, len(member.Names))
	for _, name := range member.Names {
		methods = append(methods, artifact.MethodSpec{Name: name.Name, Result: firstResult(signature)})
	}
	return methods
}

// firstResult is the shape of the first value a function returns; opaque when it returns nothing.
func firstResult(signature *ast.FuncType) artifact.Reference {
	if signature.Results == nil || len(signature.Results.List) == 0 {
		return artifact.Reference{}
	}
	return referenceOf(signature.Results.List[0].Type)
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
	typeName, isPrim := classifyFieldType(f.Type)
	ref := referenceOf(f.Type)
	spec := artifact.FieldSpec{
		TypeName:     typeName,
		Type:         ref,
		IsPrimitive:  isPrim,
		IsCollection: ref.Shape == artifact.ShapeCollection,
	}
	if len(f.Names) == 0 {
		pos := fset.Position(f.Pos())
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
		return instantiated(t.X, t.Index)
	case *ast.IndexListExpr:
		return instantiated(t.X, t.Indices...)
	case *ast.ArrayType:
		return sequenceReference(t)
	case *ast.MapType:
		return artifact.CollectionOf(referenceOf(t.Value))
	case *ast.StructType:
		return artifact.Reference{Shape: artifact.ShapeStruct}
	case *ast.Ident:
		return artifact.Named("", t.Name)
	case *ast.SelectorExpr:
		return qualifiedReference(t)
	}
	return artifact.Reference{Shape: artifact.ShapeOpaque}
}

// instantiated translates a generic instantiation. The iterators of the standard library are
// known by what they deliver (iter.Seq[T], iter.Seq2[K, V]); any other generic type is known by
// its own name, and its type arguments are dropped.
func instantiated(generic ast.Expr, arguments ...ast.Expr) artifact.Reference {
	if isIterator(generic, "Seq") && len(arguments) == 1 {
		return artifact.SequenceOf(referenceOf(arguments[0]))
	}
	if isIterator(generic, "Seq2") && len(arguments) == 2 {
		return artifact.PairsOf(referenceOf(arguments[1]))
	}
	return referenceOf(generic)
}

func isIterator(generic ast.Expr, name string) bool {
	qualified, ok := generic.(*ast.SelectorExpr)
	if !ok || qualified.Sel.Name != name {
		return false
	}
	pkg, ok := qualified.X.(*ast.Ident)
	return ok && pkg.Name == "iter"
}

func sequenceReference(t *ast.ArrayType) artifact.Reference {
	if elem, ok := t.Elt.(*ast.Ident); ok && (elem.Name == "byte" || elem.Name == "rune") {
		return artifact.Reference{Shape: artifact.ShapeOpaque}
	}
	return artifact.CollectionOf(referenceOf(t.Elt))
}

func qualifiedReference(t *ast.SelectorExpr) artifact.Reference {
	pkg, ok := t.X.(*ast.Ident)
	if !ok {
		return artifact.Reference{Shape: artifact.ShapeOpaque}
	}
	return artifact.Named(pkg.Name, t.Sel.Name)
}

func classifyFieldType(expr ast.Expr) (typeName string, isPrimitive bool) {
	switch t := expr.(type) {
	case *ast.ArrayType:
		return "slice/array", false
	case *ast.MapType:
		return "map", false
	case *ast.Ident:
		return t.Name, isGoPrimitive(t.Name)
	case *ast.StarExpr:
		inner, _ := classifyFieldType(t.X)
		return "*" + inner, false
	default:
		return "complex", false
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

func extractBehavior(fset *token.FileSet, path string, fn *ast.FuncDecl) artifact.Behavior {
	b := artifact.Behavior{
		Name: fn.Name.Name,
	}

	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		b.OwnerAlias, b.OwnerType = receiverOf(fn.Recv.List[0])
	}

	if fn.Type != nil && fn.Type.Results != nil && len(fn.Type.Results.List) > 0 {
		b.ReturnType = unwrapTypeName(fn.Type.Results.List[0].Type)
		b.Result = referenceOf(fn.Type.Results.List[0].Type)
	}

	if fn.Body != nil {
		b.Blocks = blocksIn(fset, path, fn.Body)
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
