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

// builtins are the predeclared functions of Go. A call to one of them is never a call to a
// function of the Project, so its result is never traced.
var builtins = map[string]bool{
	"append": true, "cap": true, "clear": true, "close": true, "complex": true, "copy": true,
	"delete": true, "imag": true, "len": true, "make": true, "max": true, "min": true, "new": true,
	"panic": true, "print": true, "println": true, "real": true, "recover": true,
}

// binding is what a name stands for: a value of known type, a field reached from one,
// or nothing that can be traced.
type binding struct {
	access artifact.Access
	known  bool
}

func standingFor(access artifact.Access) binding {
	return binding{access: access, known: true}
}

// frame holds the names declared in one lexical scope.
type frame map[string]binding

func (f frame) clone() frame {
	return maps.Clone(f)
}

// scopes is the stack of lexical scopes open at a point of a function, innermost last.
// A name declared in an inner scope shadows the outer one only until that scope closes.
type scopes []frame

// opened returns the stack with a new innermost scope.
func (s scopes) opened() scopes {
	return append(s, frame{})
}

// closed returns the stack without its innermost scope.
func (s scopes) closed() scopes {
	return s[:len(s)-1]
}

// frameOf finds the innermost scope that declares a name.
func (s scopes) frameOf(name string) (frame, bool) {
	if len(s) == 0 {
		return nil, false
	}
	innermost := s[len(s)-1]
	if _, declared := innermost[name]; declared {
		return innermost, true
	}
	return s[:len(s)-1].frameOf(name)
}

func (s scopes) lookup(name string) (artifact.Access, bool) {
	declaring, _ := s.frameOf(name)
	held := declaring[name]
	return held.access, held.known
}

// declare introduces a name in the innermost scope (parameters, var and :=).
func (s scopes) declare(name string, held binding) {
	if name == "" || name == "_" {
		return
	}
	s[len(s)-1][name] = held
}

// assign changes what an existing name stands for, in the scope that declares it.
func (s scopes) assign(name string, held binding) {
	declaring, declared := s.frameOf(name)
	if !declared {
		s.declare(name, held)
		return
	}
	declaring[name] = held
}

// set declares or assigns, as the statement that gives the name its value does.
func (s scopes) set(name string, held binding, declares bool) {
	if declares {
		s.declare(name, held)
		return
	}
	s.assign(name, held)
}

// nesting remembers, for each node being walked, whether it opened a lexical scope.
type nesting []bool

func (n *nesting) push(opened bool) {
	*n = append(*n, opened)
}

func (n *nesting) pop() bool {
	last := len(*n) - 1
	opened := (*n)[last]
	*n = (*n)[:last]
	return opened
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
	globals  frame
	toolkits toolkits
}

func surveyScope(file *ast.File) scope {
	kits := toolkits{}
	for _, imported := range extractImports(file) {
		kits.admit(imported)
	}
	survey := &witness{known: scopes{frame{}}, toolkits: kits}
	for _, decl := range file.Decls {
		survey.admitDeclaration(decl)
	}
	return scope{globals: survey.known[0], toolkits: kits}
}

// handlingsIn reports every collection-style operation a function applies to a field.
func (s scope) handlingsIn(fset *token.FileSet, path string, fn *ast.FuncDecl) artifact.Handlings {
	if fn.Body == nil {
		return nil
	}
	w := &witness{fset: fset, path: path, known: scopes{s.globals.clone(), frame{}}, toolkits: s.toolkits}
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
	known     scopes
	walked    nesting
	toolkits  toolkits
	handlings testimony
}

// visit keeps the lexical scopes in step with the walk: ast.Inspect announces the end of a node
// with nil, which is when the scope that node opened is closed.
func (w *witness) visit(node ast.Node) bool {
	if node == nil {
		w.leave()
		return false
	}
	w.enter(node)
	if w.observe(node) {
		return true
	}
	w.leave()
	return false
}

func (w *witness) enter(node ast.Node) {
	opened := opensScope(node)
	w.walked.push(opened)
	if opened {
		w.known = w.known.opened()
	}
}

func (w *witness) leave() {
	if w.walked.pop() {
		w.known = w.known.closed()
	}
}

// opensScope reports whether names declared under a node stop existing when the node ends.
func opensScope(node ast.Node) bool {
	switch node.(type) {
	case *ast.BlockStmt, *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt,
		*ast.TypeSwitchStmt, *ast.SelectStmt, *ast.CaseClause, *ast.CommClause, *ast.FuncLit:
		return true
	}
	return false
}

// observe records what a node does and reports whether its children are still to be walked.
func (w *witness) observe(node ast.Node) bool {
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
		w.known.declare(name.Name, typed(ref))
	}
}

// typed is what a variable of a declared type stands for: nothing, unless the type can be traced.
func typed(ref artifact.Reference) binding {
	if !ref.IsTraceable() {
		return binding{}
	}
	return standingFor(artifact.Access{Root: ref})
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
		w.known.declare(name.Name, w.variable(spec, i))
	}
}

// variable is what the i-th name of a var declaration stands for.
func (w *witness) variable(spec *ast.ValueSpec, index int) binding {
	if spec.Type != nil {
		return typed(referenceOf(spec.Type))
	}
	if len(spec.Values) != len(spec.Names) {
		return binding{}
	}
	return w.valued(spec.Names[index].Name, spec.Values[index])
}

// valued is what a name stands for after it receives a value.
func (w *witness) valued(name string, value ast.Expr) binding {
	if access, ok := w.access(value); ok {
		return standingFor(access)
	}
	if ref, ok := constructedType(value); ok {
		return standingFor(artifact.Access{Root: ref})
	}
	if derivesFrom(name, value) {
		access, known := w.known.lookup(name)
		return binding{access: access, known: known}
	}
	return binding{}
}

// give records that a target receives a value; only plain variables are tracked.
func (w *witness) give(target ast.Expr, held binding, declares bool) {
	if ident, ok := target.(*ast.Ident); ok {
		w.known.set(ident.Name, held, declares)
	}
}

// access resolves an expression to the variable, field, element or result it denotes, when known.
func (w *witness) access(expr ast.Expr) (artifact.Access, bool) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return w.access(e.X)
	case *ast.StarExpr:
		return w.access(e.X)
	case *ast.UnaryExpr:
		return w.addressed(e)
	case *ast.Ident:
		return w.known.lookup(e.Name)
	case *ast.SelectorExpr:
		return w.selected(e)
	case *ast.IndexExpr:
		return w.indexed(e)
	case *ast.CallExpr:
		return w.returned(e)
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

// indexed resolves f[i] to an element of f.
func (w *witness) indexed(e *ast.IndexExpr) (artifact.Access, bool) {
	base, known := w.access(e.X)
	if !known {
		return artifact.Access{}, false
	}
	return base.Element(), true
}

// returned resolves a call to what it returns: the result of a method of a known value
// (repo.Cart()), of a function of this package (load()) or of an imported one (shop.Load()).
func (w *witness) returned(call *ast.CallExpr) (artifact.Access, bool) {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return w.returnedByFunction(fun)
	case *ast.SelectorExpr:
		return w.returnedByMember(fun)
	}
	return artifact.Access{}, false
}

func (w *witness) returnedByFunction(fun *ast.Ident) (artifact.Access, bool) {
	if _, isVariable := w.known.frameOf(fun.Name); isVariable || builtins[fun.Name] {
		return artifact.Access{}, false
	}
	return artifact.Access{Root: artifact.Result("", fun.Name)}, true
}

func (w *witness) returnedByMember(fun *ast.SelectorExpr) (artifact.Access, bool) {
	if receiver, known := w.access(fun.X); known {
		return receiver.Calling(fun.Sel.Name), true
	}
	pkg, isName := fun.X.(*ast.Ident)
	if !isName {
		return artifact.Access{}, false
	}
	if _, isVariable := w.known.frameOf(pkg.Name); isVariable {
		return artifact.Access{}, false
	}
	return artifact.Access{Root: artifact.Result(pkg.Name, fun.Sel.Name)}, true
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
	if stmt.Tok != token.ASSIGN && stmt.Tok != token.DEFINE {
		return
	}
	declares := stmt.Tok == token.DEFINE
	if len(stmt.Lhs) != len(stmt.Rhs) {
		w.spread(stmt, declares)
		return
	}
	for i, target := range stmt.Lhs {
		w.settle(target, stmt.Rhs[i], declares)
	}
}

// spread handles one value given to several targets (cart, err := repo.Cart(); v, ok := m[k]):
// the first target stands for the value, the others for nothing that can be traced.
func (w *witness) spread(stmt *ast.AssignStmt, declares bool) {
	w.settle(stmt.Lhs[0], stmt.Rhs[0], declares)
	for _, target := range stmt.Lhs[1:] {
		w.give(target, binding{}, declares)
	}
}

func (w *witness) settle(target, value ast.Expr, declares bool) {
	w.noteTruncation(target, value)
	ident, ok := target.(*ast.Ident)
	if !ok {
		return
	}
	w.known.set(ident.Name, w.valued(ident.Name, value), declares)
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

// rangeOver records the iteration of a field and learns what the loop variables stand for:
// the value variable is an element of the collection being ranged over.
func (w *witness) rangeOver(stmt *ast.RangeStmt) {
	subject, found := w.subject(stmt.X)
	if !found {
		subject, found = w.measured(stmt.X)
	}
	if found {
		w.note(artifact.HandlingIteration, subject, stmt.For)
	}
	if stmt.Tok != token.DEFINE && stmt.Tok != token.ASSIGN {
		return
	}
	declares := stmt.Tok == token.DEFINE
	w.giveLoopVariable(stmt.Key, binding{}, declares)
	w.giveLoopVariable(stmt.Value, w.elementOf(stmt.X), declares)
}

func (w *witness) giveLoopVariable(variable ast.Expr, held binding, declares bool) {
	if variable != nil {
		w.give(variable, held, declares)
	}
}

// elementOf is what an element of a ranged collection stands for.
func (w *witness) elementOf(ranged ast.Expr) binding {
	collection, known := w.access(unsliced(ranged))
	if !known {
		return binding{}
	}
	return standingFor(collection.Element())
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
	if _, shadowed := w.known.frameOf(pkg.Name); shadowed {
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

// constructedType recognizes T{...}, &T{...}, new(T) and make(T, ...).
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
	return ref, ref.IsTraceable()
}

func literalType(lit *ast.CompositeLit) artifact.Reference {
	if lit.Type == nil {
		return artifact.Reference{}
	}
	return referenceOf(lit.Type)
}

func allocatedType(call *ast.CallExpr) artifact.Reference {
	if len(call.Args) == 0 || (!callsBuiltin(call, "new") && !callsBuiltin(call, "make")) {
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
