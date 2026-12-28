package golang

import (
	"go/ast"
	"go/token"
	"maps"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// mutatingBuiltins are the builtins that change the collection given as their first argument.
var mutatingBuiltins = map[string]bool{"append": true, "delete": true, "clear": true, "copy": true}

// builtins are the predeclared functions of Go. A call to one of them is never a call to a
// function of the Project, so its result is never traced.
var builtins = map[string]bool{
	"append": true, "cap": true, "clear": true, "close": true, "complex": true, "copy": true,
	"delete": true, "imag": true, "len": true, "make": true, "max": true, "min": true, "new": true,
	"panic": true, "print": true, "println": true, "real": true, "recover": true,
}

// predeclared are the predeclared values of Go, which no package declares.
var predeclared = map[string]bool{"nil": true, "true": true, "false": true, "iota": true, "_": true}

// binding is what a name stands for: a value of known type, a field reached from one,
// or nothing that can be traced.
type binding struct {
	access   artifact.Access
	known    bool
	argument int                // 1-based position when the name stands for a parameter of the function; 0 otherwise
	returns  artifact.Reference // What calling the name gives, when it holds a function; zero otherwise
	routine  bool               // A package-level variable initialized with a function literal: called like a function
}

// calling is what a name that holds a function stands for: nothing by itself, and a value of
// the type the function returns when it is called.
func calling(signature *ast.FuncType) binding {
	return binding{returns: firstResult(signature)}
}

// declaredAs is what a variable declared with a type stands for.
func declaredAs(declared ast.Expr) binding {
	signature, isFunction := declared.(*ast.FuncType)
	if isFunction && !referenceOf(declared).IsTraceable() {
		return calling(signature)
	}
	return typed(referenceOf(declared))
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

// held returns what a name stands for; the zero binding when nothing declares it.
func (s scopes) held(name string) binding {
	declaring, _ := s.frameOf(name)
	return declaring[name]
}

func (s scopes) lookup(name string) (artifact.Access, bool) {
	held := s.held(name)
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

// absorbed collects what one function does to its own parameters.
type absorbed []artifact.Intake

func (a *absorbed) record(intake artifact.Intake) {
	*a = append(*a, intake)
}

// passed collects the parameters one function passes on to other functions.
type passed []artifact.Forward

func (p *passed) record(forward artifact.Forward) {
	*p = append(*p, forward)
}

// declared collects the package-level variables of a file.
type declared []artifact.VariableSpec

func (d *declared) record(variable artifact.VariableSpec) {
	*d = append(*d, variable)
}

// delivered collects the fields one function hands over to other functions.
type delivered []artifact.Handover

func (d *delivered) record(handover artifact.Handover) {
	*d = append(*d, handover)
}

// testimony collects the Handlings observed in one function.
type testimony []artifact.Handling

func (t *testimony) record(handling artifact.Handling) {
	*t = append(*t, handling)
}

// scope is what every function of a file starts out knowing: the package-level variables,
// the imported packages and, among them, the toolkits.
type scope struct {
	globals   frame
	packages  map[string]bool
	toolkits  toolkits
	variables artifact.Variables
}

func surveyScope(fset *token.FileSet, path string, file *ast.File, packages map[string]bool) scope {
	kits := toolkits{}
	for _, imported := range extractImports(file) {
		kits.admit(imported)
	}
	survey := &witness{fset: fset, path: path, known: scopes{frame{}}, packages: packages, toolkits: kits, surveying: true}
	for _, decl := range file.Decls {
		survey.admitDeclaration(decl)
	}
	return scope{
		globals:   survey.known[0],
		packages:  packages,
		toolkits:  kits,
		variables: artifact.Variables(survey.variables),
	}
}

// observed is what a function does with collections: to fields, to its own parameters,
// and by handing fields over to other functions.
type observed struct {
	handlings artifact.Handlings
	intakes   artifact.Intakes
	handovers artifact.Handovers
	forwards  artifact.Forwards
	yields    artifact.Access
	origins   origins
}

// observe reports every collection-style operation of a function.
func (s scope) observe(fset *token.FileSet, path string, function *ast.FuncDecl) observed {
	if function.Body == nil {
		return observed{}
	}
	return s.witnessing(fset, path, function, function.Body)
}

// witnessing reports every collection-style operation written under the nodes. The function
// that declares them gives its receiver, parameters and results; the initializer of a
// package-level variable has none.
func (s scope) witnessing(fset *token.FileSet, path string, function *ast.FuncDecl, nodes ...ast.Node) observed {
	w := &witness{
		fset: fset, path: path,
		known:    scopes{s.globals.clone(), frame{}},
		packages: s.packages,
		toolkits: s.toolkits,
		origins:  origins{},
	}
	w.admitSignature(function)
	for _, node := range nodes {
		ast.Inspect(node, w.visit)
	}
	return observed{
		handlings: artifact.Handlings(w.handlings),
		intakes:   artifact.Intakes(w.intakes),
		handovers: artifact.Handovers(w.handovers),
		forwards:  artifact.Forwards(w.forwards),
		yields:    w.yields,
		origins:   w.origins,
	}
}

// admitSignature declares what a function declaration brings into scope.
func (w *witness) admitSignature(function *ast.FuncDecl) {
	if function == nil {
		return
	}
	w.admitFields(function.Recv)
	w.admitParameters(function.Type.Params)
	w.admitFields(function.Type.Results)
}

// witness walks one function body in source order, following simple aliases,
// and records the mutations, iterations and aggregations applied to fields.
type witness struct {
	fset      *token.FileSet
	path      string
	known     scopes
	walked    nesting
	packages  map[string]bool // Local names of the imported packages
	toolkits  toolkits
	handlings testimony
	intakes   absorbed
	handovers delivered
	forwards  passed
	yields    artifact.Access
	variables declared
	origins   origins // What each name, call and literal stands for where it is written
	surveying bool    // Walking the package-level declarations, where a var is a package variable
	closures  int     // Function literals currently open; their returns are not the function's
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
	case *ast.ReturnStmt:
		w.yield(n)
	case *ast.FuncLit:
		w.enclose(n)
		return false
	case *ast.Ident, *ast.CompositeLit, *ast.TypeAssertExpr:
		w.mark(n.(ast.Expr))
	}
	return true
}

// mark remembers what an expression stands for at this point of the function, so that a chain
// that starts at it knows the type its first hop is asked of.
func (w *witness) mark(expr ast.Expr) {
	if w.origins == nil {
		return
	}
	if stood, known := w.standsFor(expr); known {
		w.origins.note(expr, stood)
	}
}

func (w *witness) standsFor(expr ast.Expr) (artifact.Access, bool) {
	if literal, isLiteral := expr.(*ast.CompositeLit); isLiteral {
		built, known := constructedType(literal)
		return artifact.Access{Root: built}, known
	}
	return w.access(expr)
}

// enclose walks a function literal as part of the function that holds it, except for its
// returns, which are the literal's own.
func (w *witness) enclose(literal *ast.FuncLit) {
	w.admitFields(literal.Type.Params)
	w.closures++
	ast.Inspect(literal.Body, w.visit)
	w.closures--
}

// yield records the field or package variable a function returns as it is. The first such
// return is the one remembered; a returned copy resolves to nothing and yields nothing.
func (w *witness) yield(stmt *ast.ReturnStmt) {
	if w.closures > 0 || len(stmt.Results) == 0 || w.yields.IsSubject() {
		return
	}
	if returned, known := w.access(stmt.Results[0]); known && returned.IsSubject() {
		w.yields = returned
	}
}

func (w *witness) note(kind artifact.HandlingKind, subject artifact.Access, pos token.Pos) {
	w.handlings.record(artifact.Handling{Kind: kind, Subject: subject, At: w.at(pos)})
}

func (w *witness) at(pos token.Pos) artifact.Location {
	if w.fset == nil {
		return artifact.Location{}
	}
	position := w.fset.Position(pos)
	return artifact.Location{Path: w.path, Line: position.Line, Column: position.Column}
}

// handle records an operation applied to an expression, when the expression is a field or a
// parameter of the function. It reports whether there was something to record.
func (w *witness) handle(kind artifact.HandlingKind, expr ast.Expr, pos token.Pos) bool {
	if subject, found := w.subject(expr); found {
		w.note(kind, subject, pos)
		return true
	}
	return w.absorb(kind, expr)
}

// absorb records an operation applied to a parameter itself, through slicing, pointers and
// aliases. The caller that passes a field in that position is the one that answers for it.
func (w *witness) absorb(kind artifact.HandlingKind, expr ast.Expr) bool {
	argument := w.argument(expr)
	if argument == 0 {
		return false
	}
	w.intakes.record(artifact.Intake{Position: argument - 1, Kind: kind})
	return true
}

// argument returns the 1-based position of the parameter an expression stands for, or 0.
func (w *witness) argument(expr ast.Expr) int {
	name, isName := unwrapped(expr).(*ast.Ident)
	if !isName {
		return 0
	}
	return w.known.held(name.Name).argument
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

// admitParameters declares the parameters of the function, each with its position.
// A parameter without a name still takes a position.
func (w *witness) admitParameters(list *ast.FieldList) {
	position := 0
	for _, field := range list.List {
		position = w.admitParameter(field, position)
	}
}

// admitParameter declares the names of one parameter declaration (a, b T) and returns the
// position after them.
func (w *witness) admitParameter(field *ast.Field, position int) int {
	held := declaredAs(field.Type)
	for offset, name := range field.Names {
		held.argument = position + offset + 1
		w.known.declare(name.Name, held)
	}
	return position + max(len(field.Names), 1)
}

func (w *witness) admitField(field *ast.Field) {
	held := declaredAs(field.Type)
	for _, name := range field.Names {
		w.known.declare(name.Name, held)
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
		w.admitVariable(name, w.variable(spec, i))
	}
}

// admitVariable declares one name of a var declaration. A package-level variable is recorded
// with its type and stands for itself, so the Project can tell which variable is handled.
func (w *witness) admitVariable(name *ast.Ident, held binding) {
	if !w.surveying || name.Name == "_" {
		w.known.declare(name.Name, held)
		return
	}
	w.variables.record(artifact.VariableSpec{Name: name.Name, Type: typeOf(held), At: w.at(name.Pos())})
	itself := standingFor(artifact.Access{Root: artifact.Variable("", name.Name)})
	itself.returns, itself.routine = held.returns, held.routine
	w.known.declare(name.Name, itself)
}

// typeOf is the type a binding gives a variable: known only when the variable stands for a whole
// value, not for a field reached from one.
func typeOf(held binding) artifact.Reference {
	if !held.known || len(held.access.Path) > 0 {
		return artifact.Reference{Shape: artifact.ShapeOpaque}
	}
	return held.access.Root
}

// variable is what the i-th name of a var declaration stands for.
func (w *witness) variable(spec *ast.ValueSpec, index int) binding {
	if spec.Type != nil {
		return declaredAs(spec.Type)
	}
	if len(spec.Values) != len(spec.Names) {
		return binding{}
	}
	return w.valued(spec.Names[index].Name, spec.Values[index])
}

// valued is what a name stands for after it receives a value.
func (w *witness) valued(name string, value ast.Expr) binding {
	if literal, isFunction := value.(*ast.FuncLit); isFunction {
		held := calling(literal.Type)
		held.routine = w.surveying
		return held
	}
	if w.argument(value) > 0 {
		return w.known.held(unwrapped(value).(*ast.Ident).Name)
	}
	if access, ok := w.access(value); ok {
		return standingFor(access)
	}
	if ref, ok := constructedType(value); ok {
		return standingFor(artifact.Access{Root: ref})
	}
	if derivesFrom(name, value) {
		return w.known.held(name)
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
	case *ast.TypeAssertExpr:
		return asserted(e)
	case *ast.Ident:
		return w.named(e)
	case *ast.SelectorExpr:
		return w.selected(e)
	case *ast.IndexExpr:
		return w.indexed(e)
	case *ast.CallExpr:
		return w.returned(e)
	}
	return artifact.Access{}, false
}

// named resolves a name. One that nothing in the function or the file declares, and that is
// not an imported package, may be a package-level variable declared in another file.
func (w *witness) named(name *ast.Ident) (artifact.Access, bool) {
	if _, declaredHere := w.known.frameOf(name.Name); declaredHere {
		return w.known.lookup(name.Name)
	}
	if w.packages[name.Name] || builtins[name.Name] || predeclared[name.Name] {
		return artifact.Access{}, false
	}
	return artifact.Access{Root: artifact.Variable("", name.Name)}, true
}

// addressed resolves &x to x, and <-ch to what the channel delivers.
func (w *witness) addressed(unary *ast.UnaryExpr) (artifact.Access, bool) {
	if unary.Op == token.AND {
		return w.access(unary.X)
	}
	if unary.Op == token.ARROW {
		return w.received(unary.X)
	}
	return artifact.Access{}, false
}

// received resolves a receive from a channel to the value it delivers.
func (w *witness) received(channel ast.Expr) (artifact.Access, bool) {
	source, known := w.access(channel)
	if !known {
		return artifact.Access{}, false
	}
	return source.Leading(), true
}

// asserted resolves v.(T) to a value of type T; the type switch form v.(type) names no type.
func asserted(assertion *ast.TypeAssertExpr) (artifact.Access, bool) {
	if assertion.Type == nil {
		return artifact.Access{}, false
	}
	asserted := referenceOf(assertion.Type)
	return artifact.Access{Root: asserted}, asserted.IsTraceable()
}

func (w *witness) selected(selector *ast.SelectorExpr) (artifact.Access, bool) {
	if base, known := w.access(selector.X); known {
		return base.Reaching(selector.Sel.Name), true
	}
	if pkg, ok := selector.X.(*ast.Ident); ok && w.imports(pkg.Name) {
		return artifact.Access{Root: artifact.Variable(pkg.Name, selector.Sel.Name)}, true
	}
	return artifact.Access{}, false
}

// imports reports whether a name is an imported package, and not a variable that shadows it.
func (w *witness) imports(name string) bool {
	_, shadowed := w.known.frameOf(name)
	return w.packages[name] && !shadowed
}

// indexed resolves f[i] to an element of f.
func (w *witness) indexed(index *ast.IndexExpr) (artifact.Access, bool) {
	base, known := w.access(index.X)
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
	if _, isVariable := w.known.frameOf(fun.Name); isVariable {
		return w.returnedByVariable(fun.Name)
	}
	if builtins[fun.Name] {
		return artifact.Access{}, false
	}
	return artifact.Access{Root: artifact.Result("", fun.Name)}, true
}

// returnedByVariable resolves a call through a variable that holds a function. A package-level
// variable initialized with a function literal is called like the function it holds; any other
// gives a value of the type its function type returns.
func (w *witness) returnedByVariable(name string) (artifact.Access, bool) {
	held := w.known.held(name)
	if held.routine {
		return artifact.Access{Root: artifact.Result("", name)}, true
	}
	return artifact.Access{Root: held.returns}, held.returns.IsTraceable()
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

// subject resolves an expression to what may hold a collection (a field, a package variable or
// the result of a call), looking through slicing (f[a:b]).
func (w *witness) subject(expr ast.Expr) (artifact.Access, bool) {
	access, known := w.access(unsliced(expr))
	return access, known && access.IsSubject()
}

// handleMeasured records an iteration over what len(...) measures: for range len(f).
func (w *witness) handleMeasured(expr ast.Expr, pos token.Pos) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || !callsBuiltin(call, "len") {
		return false
	}
	return w.handle(artifact.HandlingIteration, call.Args[0], pos)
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
	w.handle(artifact.HandlingMutation, unindexed(index.X), target.Pos())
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
	if !w.handle(artifact.HandlingIteration, stmt.X, stmt.For) {
		w.handleMeasured(stmt.X, stmt.For)
	}
	if stmt.Tok != token.DEFINE && stmt.Tok != token.ASSIGN {
		return
	}
	declares := stmt.Tok == token.DEFINE
	w.giveLoopVariable(stmt.Key, w.leadingOf(stmt.X), declares)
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

// leadingOf is what the first variable of a range stands for: the element, when the range is
// over an iterator that delivers one value at a time. The Project tells that case apart.
func (w *witness) leadingOf(ranged ast.Expr) binding {
	source, known := w.access(unsliced(ranged))
	if !known {
		return binding{}
	}
	return standingFor(source.Leading())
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
		noted = w.handleMeasured(expr, stmt.For)
		return !noted
	})
}

func (w *witness) call(call *ast.CallExpr) {
	w.mark(call)
	w.handOver(call)
	if fun, ok := call.Fun.(*ast.Ident); ok {
		w.builtinCall(fun.Name, call)
		return
	}
	w.toolkitCall(call)
}

// handOver records each field passed as an argument to a call that may be resolved to a
// function or method of the Project.
func (w *witness) handOver(call *ast.CallExpr) {
	through, traceable := w.returned(call)
	if !traceable {
		return
	}
	for position, arg := range call.Args {
		w.handOverArgument(through, position, arg)
	}
}

func (w *witness) handOverArgument(through artifact.Access, position int, arg ast.Expr) {
	if argument := w.argument(arg); argument > 0 {
		w.forwards.record(artifact.Forward{Position: argument - 1, Through: through, To: position})
		return
	}
	subject, isField := w.subject(arg)
	if !isField {
		return
	}
	w.handovers.record(artifact.Handover{Subject: subject, Through: through, Position: position, At: w.at(arg.Pos())})
}

func (w *witness) builtinCall(name string, call *ast.CallExpr) {
	if !mutatingBuiltins[name] || len(call.Args) == 0 {
		return
	}
	w.handle(artifact.HandlingMutation, call.Args[0], call.Pos())
}

// toolkitCall records what a function of a toolkit does to each Collection it receives.
func (w *witness) toolkitCall(call *ast.CallExpr) {
	kit, function := w.tool(call.Fun)
	if !kit.handles(function) {
		return
	}
	for position, arg := range call.Args {
		w.handle(kit.kindAt(function, position), w.behind(arg), call.Pos())
	}
}

// tool resolves what a call names to a function of a toolkit; to the empty toolkit otherwise.
func (w *witness) tool(fun ast.Expr) (toolkit, string) {
	selector, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return toolkit{}, ""
	}
	pkg, ok := selector.X.(*ast.Ident)
	if !ok || !w.imports(pkg.Name) {
		return toolkit{}, ""
	}
	return w.toolkits[pkg.Name], selector.Sel.Name
}

// behind looks through the wrappers of a toolkit: sort.Reverse(sort.IntSlice(f)) => f.
func (w *witness) behind(arg ast.Expr) ast.Expr {
	call, ok := arg.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return arg
	}
	if kit, function := w.tool(call.Fun); !kit.wraps(function) {
		return arg
	}
	return w.behind(call.Args[0])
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

// unwrapped strips what does not change which variable an expression names:
// parentheses, slicing, dereference and address-of.
func unwrapped(expr ast.Expr) ast.Expr {
	bare := unsliced(expr)
	if pointed, ok := bare.(*ast.StarExpr); ok {
		return unwrapped(pointed.X)
	}
	if taken, ok := bare.(*ast.UnaryExpr); ok && taken.Op == token.AND {
		return unwrapped(taken.X)
	}
	return bare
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
