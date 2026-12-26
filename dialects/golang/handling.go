package golang

import (
	"go/ast"
	"go/token"
	"maps"
	"slices"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// mutatingTools lists the functions of slices, maps and sort that change the collection they receive.
// Every other function of those packages counts as an aggregation.
var mutatingTools = map[string]bool{
	"Sort": true, "SortFunc": true, "SortStableFunc": true, "Stable": true,
	"Slice": true, "SliceStable": true, "Strings": true, "Ints": true, "Float64s": true,
	"Reverse": true, "Insert": true, "Delete": true, "DeleteFunc": true,
	"Compact": true, "CompactFunc": true, "Replace": true, "Grow": true, "Clip": true, "Copy": true,
}

// mutatingBuiltins are the builtins that change the collection given as their first argument.
var mutatingBuiltins = map[string]bool{"append": true, "delete": true, "clear": true, "copy": true}

// bindings remembers which variables stand for a value of known type, or for a field reached from one.
type bindings map[string]artifact.Access

func (b bindings) bind(name string, access artifact.Access) {
	if name == "" || name == "_" {
		return
	}
	b[name] = access
}

func (b bindings) release(name string) {
	delete(b, name)
}

func (b bindings) clone() bindings {
	return maps.Clone(b)
}

// testimony collects the Handlings observed in one function.
type testimony []artifact.Handling

func (t *testimony) record(handling artifact.Handling) {
	*t = append(*t, handling)
}

// toolkits holds the local names under which slices, maps and sort are imported in a file.
type toolkits map[string]bool

func (t toolkits) admit(imported artifact.Import) {
	if imported.Path != "slices" && imported.Path != "maps" && imported.Path != "sort" {
		return
	}
	if imported.Alias != "" {
		t[imported.Alias] = true
		return
	}
	t[imported.Path] = true
}

// scope is what every function of a file starts out knowing: package-level variables and toolkits.
type scope struct {
	globals  bindings
	toolkits toolkits
}

func surveyScope(file *ast.File) scope {
	kits := toolkits{}
	for _, imported := range extractImports(file) {
		kits.admit(imported)
	}
	survey := &witness{known: bindings{}, toolkits: kits}
	for _, decl := range file.Decls {
		survey.admitDeclaration(decl)
	}
	return scope{globals: survey.known, toolkits: kits}
}

// handlingsIn reports every collection-style operation a function applies to a field.
func (s scope) handlingsIn(fset *token.FileSet, path string, fn *ast.FuncDecl) artifact.Handlings {
	if fn.Body == nil {
		return nil
	}
	w := &witness{fset: fset, path: path, known: s.globals.clone(), toolkits: s.toolkits}
	w.admitFields(fn.Recv)
	w.admitFields(fn.Type.Params)
	w.admitFields(fn.Type.Results)
	ast.Inspect(fn.Body, w.visit)
	return artifact.Handlings(w.handlings)
}

// witness walks one function body in source order, following simple aliases,
// and records the mutations, iterations and aggregations applied to fields.
type witness struct {
	fset      *token.FileSet
	path      string
	known     bindings
	toolkits  toolkits
	handlings testimony
}

func (w *witness) visit(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.AssignStmt:
		w.assign(n)
		return false
	case *ast.DeclStmt:
		w.admitDeclaration(n.Decl)
		return false
	case *ast.IncDecStmt:
		w.noteElementWrite(n.X)
	case *ast.RangeStmt:
		w.rangeOver(n)
	case *ast.ForStmt:
		w.countedLoop(n)
	case *ast.CallExpr:
		w.call(n)
	case *ast.FuncLit:
		w.admitFields(n.Type.Params)
	}
	return true
}

func (w *witness) note(kind artifact.HandlingKind, subject artifact.Access, pos token.Pos) {
	handling := artifact.Handling{Kind: kind, Subject: subject}
	if w.fset != nil {
		at := w.fset.Position(pos)
		handling.At = artifact.Location{Path: w.path, Line: at.Line, Column: at.Column}
	}
	w.handlings.record(handling)
}

// --- Variables: what each name stands for ---

func (w *witness) admitFields(list *ast.FieldList) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		w.admitField(field)
	}
}

func (w *witness) admitField(field *ast.Field) {
	ref := referenceOf(field.Type)
	for _, name := range field.Names {
		w.declare(name.Name, ref)
	}
}

func (w *witness) declare(name string, ref artifact.Reference) {
	if !ref.IsNamed() {
		w.known.release(name)
		return
	}
	w.known.bind(name, artifact.Access{Root: ref})
}

func (w *witness) admitDeclaration(decl ast.Decl) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR {
		return
	}
	for _, spec := range gen.Specs {
		w.admitVariables(spec.(*ast.ValueSpec))
	}
}

func (w *witness) admitVariables(spec *ast.ValueSpec) {
	for _, value := range spec.Values {
		ast.Inspect(value, w.visit)
	}
	for i, name := range spec.Names {
		w.admitVariable(spec, i, name.Name)
	}
}

func (w *witness) admitVariable(spec *ast.ValueSpec, index int, name string) {
	if spec.Type != nil {
		w.declare(name, referenceOf(spec.Type))
		return
	}
	if len(spec.Values) != len(spec.Names) {
		w.known.release(name)
		return
	}
	w.rebind(name, spec.Values[index])
}

// rebind updates what a variable stands for after it receives a value.
func (w *witness) rebind(name string, value ast.Expr) {
	if access, ok := w.access(value); ok {
		w.known.bind(name, access)
		return
	}
	if ref, ok := constructedType(value); ok {
		w.known.bind(name, artifact.Access{Root: ref})
		return
	}
	if derivesFrom(name, value) {
		return
	}
	w.known.release(name)
}

func (w *witness) releaseTarget(target ast.Expr) {
	if ident, ok := target.(*ast.Ident); ok {
		w.known.release(ident.Name)
	}
}

// access resolves an expression to the variable or field it denotes, when that is known.
func (w *witness) access(expr ast.Expr) (artifact.Access, bool) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return w.access(e.X)
	case *ast.StarExpr:
		return w.access(e.X)
	case *ast.UnaryExpr:
		return w.addressed(e)
	case *ast.Ident:
		access, known := w.known[e.Name]
		return access, known
	case *ast.SelectorExpr:
		return w.selected(e)
	}
	return artifact.Access{}, false
}

func (w *witness) addressed(e *ast.UnaryExpr) (artifact.Access, bool) {
	if e.Op != token.AND {
		return artifact.Access{}, false
	}
	return w.access(e.X)
}

func (w *witness) selected(e *ast.SelectorExpr) (artifact.Access, bool) {
	base, known := w.access(e.X)
	if !known {
		return artifact.Access{}, false
	}
	return base.Reaching(e.Sel.Name), true
}

// subject resolves an expression to a field, looking through slicing (f[a:b]).
func (w *witness) subject(expr ast.Expr) (artifact.Access, bool) {
	access, known := w.access(unsliced(expr))
	return access, known && access.ReachesField()
}

// measured resolves len(f) to the field f.
func (w *witness) measured(expr ast.Expr) (artifact.Access, bool) {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || !callsBuiltin(call, "len") {
		return artifact.Access{}, false
	}
	return w.subject(call.Args[0])
}

// --- Statements and calls: what is done to a field ---

func (w *witness) assign(stmt *ast.AssignStmt) {
	for _, value := range stmt.Rhs {
		ast.Inspect(value, w.visit)
	}
	for _, target := range stmt.Lhs {
		ast.Inspect(target, w.visit)
		w.noteElementWrite(target)
	}
	if len(stmt.Lhs) != len(stmt.Rhs) {
		w.releaseTargets(stmt)
		return
	}
	for i, target := range stmt.Lhs {
		w.settle(stmt.Tok, target, stmt.Rhs[i])
	}
}

func (w *witness) releaseTargets(stmt *ast.AssignStmt) {
	for _, target := range stmt.Lhs {
		w.releaseTarget(target)
	}
}

func (w *witness) settle(tok token.Token, target, value ast.Expr) {
	w.noteTruncation(target, value)
	ident, ok := target.(*ast.Ident)
	if !ok || (tok != token.ASSIGN && tok != token.DEFINE) {
		return
	}
	w.rebind(ident.Name, value)
}

// noteElementWrite records f[k] = v, f[k] += v and f[k]++.
func (w *witness) noteElementWrite(target ast.Expr) {
	index, ok := target.(*ast.IndexExpr)
	if !ok {
		return
	}
	if subject, found := w.subject(unindexed(index.X)); found {
		w.note(artifact.HandlingMutation, subject, target.Pos())
	}
}

// noteTruncation records f = f[a:b], the idiom for dropping elements in place.
func (w *witness) noteTruncation(target, value ast.Expr) {
	if _, isVariable := target.(*ast.Ident); isVariable {
		return
	}
	if _, isSlicing := value.(*ast.SliceExpr); !isSlicing {
		return
	}
	written, known := w.subject(target)
	read, found := w.subject(value)
	if known && found && written.Matches(read) {
		w.note(artifact.HandlingMutation, written, target.Pos())
	}
}

func (w *witness) rangeOver(stmt *ast.RangeStmt) {
	subject, found := w.subject(stmt.X)
	if !found {
		subject, found = w.measured(stmt.X)
	}
	if found {
		w.note(artifact.HandlingIteration, subject, stmt.For)
	}
	if stmt.Tok != token.DEFINE {
		return
	}
	w.releaseLoopVariable(stmt.Key)
	w.releaseLoopVariable(stmt.Value)
}

func (w *witness) releaseLoopVariable(variable ast.Expr) {
	if variable != nil {
		w.releaseTarget(variable)
	}
}

// countedLoop records for i := 0; i < len(f); i++.
func (w *witness) countedLoop(stmt *ast.ForStmt) {
	if stmt.Cond == nil {
		return
	}
	noted := false
	ast.Inspect(stmt.Cond, func(node ast.Node) bool {
		expr, ok := node.(ast.Expr)
		if !ok || noted {
			return !noted
		}
		subject, found := w.measured(expr)
		if found {
			w.note(artifact.HandlingIteration, subject, stmt.For)
			noted = true
		}
		return !noted
	})
}

func (w *witness) call(call *ast.CallExpr) {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		w.builtinCall(fun.Name, call)
	case *ast.SelectorExpr:
		w.toolkitCall(fun, call)
	}
}

func (w *witness) builtinCall(name string, call *ast.CallExpr) {
	if !mutatingBuiltins[name] || len(call.Args) == 0 {
		return
	}
	if subject, found := w.subject(call.Args[0]); found {
		w.note(artifact.HandlingMutation, subject, call.Pos())
	}
}

func (w *witness) toolkitCall(fun *ast.SelectorExpr, call *ast.CallExpr) {
	pkg, ok := fun.X.(*ast.Ident)
	if !ok || !w.toolkits[pkg.Name] {
		return
	}
	if _, shadowed := w.known[pkg.Name]; shadowed {
		return
	}
	kind := artifact.HandlingAggregation
	if mutatingTools[fun.Sel.Name] {
		kind = artifact.HandlingMutation
	}
	w.noteFirstSubject(kind, call)
}

func (w *witness) noteFirstSubject(kind artifact.HandlingKind, call *ast.CallExpr) {
	first := slices.IndexFunc(call.Args, func(arg ast.Expr) bool {
		_, found := w.subject(arg)
		return found
	})
	if first < 0 {
		return
	}
	subject, _ := w.subject(call.Args[first])
	w.note(kind, subject, call.Pos())
}

// --- Syntax shapes ---

// unsliced strips parentheses and slicing: (f[a:b])[c:] => f.
func unsliced(expr ast.Expr) ast.Expr {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return unsliced(e.X)
	case *ast.SliceExpr:
		return unsliced(e.X)
	}
	return expr
}

// unindexed strips element access: f[i][j] => f.
func unindexed(expr ast.Expr) ast.Expr {
	index, ok := expr.(*ast.IndexExpr)
	if !ok {
		return expr
	}
	return unindexed(index.X)
}

func callsBuiltin(call *ast.CallExpr, name string) bool {
	fun, ok := call.Fun.(*ast.Ident)
	return ok && fun.Name == name
}

// constructedType recognizes T{...}, &T{...} and new(T).
func constructedType(value ast.Expr) (artifact.Reference, bool) {
	if unary, ok := value.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		value = unary.X
	}
	ref := artifact.Reference{}
	switch v := value.(type) {
	case *ast.CompositeLit:
		ref = literalType(v)
	case *ast.CallExpr:
		ref = allocatedType(v)
	}
	return ref, ref.IsNamed()
}

func literalType(lit *ast.CompositeLit) artifact.Reference {
	if lit.Type == nil {
		return artifact.Reference{}
	}
	return referenceOf(lit.Type)
}

func allocatedType(call *ast.CallExpr) artifact.Reference {
	if len(call.Args) != 1 || !callsBuiltin(call, "new") {
		return artifact.Reference{}
	}
	return referenceOf(call.Args[0])
}

// derivesFrom recognizes x = append(x, ...) and x = x[a:b], which keep x standing for the same field.
func derivesFrom(name string, value ast.Expr) bool {
	if call, ok := value.(*ast.CallExpr); ok && callsBuiltin(call, "append") && len(call.Args) > 0 {
		value = call.Args[0]
	}
	ident, ok := unsliced(value).(*ast.Ident)
	return ok && ident.Name == name
}
