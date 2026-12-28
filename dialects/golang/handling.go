package golang

import (
	"go/ast"
	"go/token"
	"maps"
	"slices"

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
	access  artifact.Access
	known   bool
	seat    seat               // The parameter or the receiver of the function the name stands for; none otherwise
	via     artifact.Reference // The type that parameter was converted to (sorted := byPrice(items)); zero otherwise
	returns artifact.Access    // What calling the name gives, when it holds a function; zero otherwise
}

// seat is the parameter of the function being walked that a name stands for: none, the
// receiver, or a parameter by its 1-based position.
type seat int

const (
	unseated     seat = 0
	receiverSeat seat = -1
)

// parameterSeat is the seat of the parameter at a 0-based position.
func parameterSeat(position int) seat {
	return seat(position + 1)
}

// taken reports whether the name stands for a parameter or the receiver.
func (s seat) taken() bool {
	return s != unseated
}

// position is the position the Project gives the parameter: from 0, without the receiver,
// which has a position of its own.
func (s seat) position() int {
	if s == receiverSeat {
		return artifact.ReceiverPosition
	}
	return int(s) - 1
}

// calling is what a name that holds a function stands for: nothing by itself, and a value of
// the type the function returns when it is called.
func calling(signature *ast.FuncType) binding {
	return binding{returns: artifact.Access{Root: firstResult(signature)}}
}

// declaredAs is what a variable declared with a type stands for. A function type that is not an
// iterator gives, when the variable is called, the first value it returns.
func declaredAs(declared ast.Expr) binding {
	signature, isFunction := declared.(*ast.FuncType)
	ref := referenceOf(declared)
	if isFunction && ref.Shape == artifact.ShapeFunction {
		return calling(signature)
	}
	return typed(ref)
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
	globals := frame{}
	survey := &witness{
		locator:   locator{fset: fset, path: path},
		names:     lexicon{known: scopes{globals}, packages: packages, toolkits: kits},
		variables: &declared{},
	}
	for _, decl := range file.Decls {
		survey.admitDeclaration(decl)
	}
	return scope{
		globals:   globals,
		packages:  packages,
		toolkits:  kits,
		variables: artifact.Variables(*survey.variables),
	}
}

// observed is what a function does with collections (to fields, to its own parameters, by
// handing fields over to other functions and by returning them as they are) and the types the
// variables its chains start at were given.
type observed struct {
	traffic artifact.Traffic
	origins origins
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
	seen := origins{}
	w := &witness{
		locator: locator{fset: fset, path: path},
		names: lexicon{
			known:    scopes{s.globals.clone(), frame{}},
			packages: s.packages,
			toolkits: s.toolkits,
			origins:  seen,
		},
	}
	w.admitSignature(function)
	for _, node := range nodes {
		ast.Inspect(node, w.visit)
	}
	return observed{traffic: w.traffic(), origins: seen}
}

// admitSignature declares what a function declaration brings into scope.
func (w *witness) admitSignature(function *ast.FuncDecl) {
	if function == nil {
		return
	}
	w.names.admitFields(function.Recv, receiverSeat)
	w.names.admitParameters(function.Type.Params)
	w.names.admitFields(function.Type.Results, unseated)
}

// witness walks one function body in source order, following simple aliases,
// and records the mutations, iterations and aggregations applied to fields.
type witness struct {
	locator   locator
	names     lexicon
	record    transcript
	variables *declared // The package-level variables, while surveying the declarations of a file; nil in a function
	closures  int       // Function literals currently open; their returns are not the function's
}

// surveying reports whether the witness walks the package-level declarations of a file, where a
// var is a package variable.
func (w *witness) surveying() bool {
	return w.variables != nil
}

// traffic is everything the witness saw the function do with collections.
func (w *witness) traffic() artifact.Traffic {
	return w.record.traffic()
}

// locator tells where a position of the file being read lies.
type locator struct {
	fset *token.FileSet
	path string
}

func (l locator) at(pos token.Pos) artifact.Location {
	if l.fset == nil {
		return artifact.Location{}
	}
	position := l.fset.Position(pos)
	return artifact.Location{Path: l.path, Line: position.Line, Column: position.Column}
}

// lexicon is what every name stands for at the point of a function being walked: the lexical
// scopes open there, the imported packages with their toolkits, and what each expression stood
// for where it was written.
type lexicon struct {
	known    scopes
	walked   nesting
	packages map[string]bool // Local names of the imported packages
	toolkits toolkits
	origins  origins // What each name, call and literal stands for where it is written; nil while surveying
}

// held returns what a name stands for; the zero binding when nothing declares it.
func (l *lexicon) held(name string) binding {
	return l.known.held(name)
}

// declare introduces a name in the innermost scope.
func (l *lexicon) declare(name string, held binding) {
	l.known.declare(name, held)
}

// transcript is the Traffic observed in one function, as it is recorded.
type transcript struct {
	handlings testimony
	intakes   absorbed
	handovers delivered
	forwards  passed
	yields    artifact.Access
}

func (t *transcript) note(handling artifact.Handling) {
	t.handlings.record(handling)
}

func (t *transcript) absorb(intake artifact.Intake) {
	t.intakes.record(intake)
}

func (t *transcript) deliver(handover artifact.Handover) {
	t.handovers.record(handover)
}

func (t *transcript) forward(forward artifact.Forward) {
	t.forwards.record(forward)
}

// yield records the field or package variable a function returns as it is. The first such
// return is the one remembered; anything else returned yields nothing.
func (t *transcript) yield(returned artifact.Access) {
	if t.yields.IsSubject() || !returned.IsSubject() {
		return
	}
	t.yields = returned
}

func (t *transcript) traffic() artifact.Traffic {
	return artifact.Traffic{
		Handlings: artifact.Handlings(t.handlings),
		Handovers: artifact.Handovers(t.handovers),
		Intakes:   artifact.Intakes(t.intakes),
		Forwards:  artifact.Forwards(t.forwards),
		Yields:    t.yields,
	}
}

// visit keeps the lexical scopes in step with the walk: ast.Inspect announces the end of a node
// with nil, which is when the scope that node opened is closed.
func (w *witness) visit(node ast.Node) bool {
	if node == nil {
		w.names.leave()
		return false
	}
	w.names.enter(node)
	if w.observe(node) {
		return true
	}
	w.names.leave()
	return false
}

func (l *lexicon) enter(node ast.Node) {
	opened := opensScope(node)
	l.walked.push(opened)
	if opened {
		l.known = l.known.opened()
	}
}

func (l *lexicon) leave() {
	if l.walked.pop() {
		l.known = l.known.closed()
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
		w.names.mark(n.(ast.Expr))
	}
	return true
}

// mark remembers what an expression stands for at this point of the function, so that a chain
// that starts at it knows the type its first hop is asked of.
func (l *lexicon) mark(expr ast.Expr) {
	if l.origins == nil {
		return
	}
	if stood, known := l.standsFor(expr); known {
		l.origins.note(expr, stood)
	}
}

func (l *lexicon) standsFor(expr ast.Expr) (artifact.Access, bool) {
	if literal, isLiteral := expr.(*ast.CompositeLit); isLiteral {
		built, known := constructedType(literal)
		return artifact.Access{Root: built}, known
	}
	return l.access(expr)
}

// enclose walks a function literal as part of the function that holds it, except for its
// returns, which are the literal's own.
func (w *witness) enclose(literal *ast.FuncLit) {
	w.names.admitFields(literal.Type.Params, unseated)
	w.closures++
	ast.Inspect(literal.Body, w.visit)
	w.closures--
}

// yield records the field or package variable a function returns as it is. The first such
// return is the one remembered; a returned copy resolves to nothing and yields nothing.
func (w *witness) yield(stmt *ast.ReturnStmt) {
	if w.closures > 0 || len(stmt.Results) == 0 {
		return
	}
	if returned, known := w.names.returnedAsIs(stmt.Results[0]); known {
		w.record.yield(returned)
	}
}

// returnedAsIs resolves a returned expression to what it stands for, looking through a conversion
// (return byPrice(c.items)), which keeps the value it converts.
func (l *lexicon) returnedAsIs(result ast.Expr) (artifact.Access, bool) {
	if converted, isConversion := l.converted(result); isConversion {
		return converted, true
	}
	return l.access(result)
}

func (w *witness) note(kind artifact.HandlingKind, subject artifact.Access, pos token.Pos) {
	w.record.note(artifact.Handling{Kind: kind, Subject: subject, At: w.locator.at(pos)})
}

// handle records an operation applied to an expression, when the expression is a field or a
// parameter of the function. It reports whether there was something to record.
func (w *witness) handle(kind artifact.HandlingKind, expr ast.Expr, pos token.Pos) bool {
	w.absorbConverted(kind, expr)
	absorbed := w.absorb(kind, expr)
	if subject, found := w.names.subject(expr); found {
		w.note(kind, subject, pos)
		return true
	}
	return absorbed
}

// absorb records an operation applied to a parameter itself, through slicing, pointers and
// aliases. The caller that passes a field in that position is the one that answers for it.
func (w *witness) absorb(kind artifact.HandlingKind, expr ast.Expr) bool {
	held, via := w.names.parameterOf(expr)
	if !held.taken() {
		return false
	}
	w.record.absorb(artifact.Intake{Position: held.position(), Kind: kind, Via: via})
	return true
}

// absorbConverted records an operation applied to a parameter converted to another type
// (sort.Sort(byPrice(items))): it counts only when the Project knows the type.
func (w *witness) absorbConverted(kind artifact.HandlingKind, expr ast.Expr) {
	if held, target, converted := w.names.convertedParameter(expr); converted {
		w.record.absorb(artifact.Intake{Position: held.position(), Kind: kind, Via: target})
	}
}

// seatOf returns the parameter or the receiver an expression stands for; none otherwise.
func (l *lexicon) seatOf(expr ast.Expr) seat {
	held, _ := l.parameterOf(expr)
	return held
}

// parameterOf returns the parameter or the receiver an expression stands for, with the type it
// was converted to on the way (sorted := byPrice(items)); none otherwise.
func (l *lexicon) parameterOf(expr ast.Expr) (seat, artifact.Reference) {
	name, isName := unwrapped(expr).(*ast.Ident)
	if !isName {
		return unseated, artifact.Reference{}
	}
	held := l.known.held(name.Name)
	return held.seat, held.via
}

// conversion recognizes T(x): a call of one argument to a name that may be a type. Only the
// Project can tell it from a call to a function named T.
func (l *lexicon) conversion(expr ast.Expr) (ast.Expr, artifact.Reference, bool) {
	call, isCall := unsliced(expr).(*ast.CallExpr)
	if !isCall || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil, artifact.Reference{}, false
	}
	target, named := l.functionNamed(call.Fun)
	return call.Args[0], artifact.Named(target.Qualifier, target.Name), named
}

// converted resolves T(x) to x converted to T, when x may hold a collection: a field, a package
// variable or an element.
func (l *lexicon) converted(expr ast.Expr) (artifact.Access, bool) {
	value, target, isConversion := l.conversion(expr)
	if !isConversion {
		return artifact.Access{}, false
	}
	stood, known := l.access(unsliced(value))
	return stood.Converted(target), known && stood.IsSubject()
}

// convertedParameter resolves T(p) to the parameter or the receiver p, converted to T.
func (l *lexicon) convertedParameter(expr ast.Expr) (seat, artifact.Reference, bool) {
	value, target, isConversion := l.conversion(expr)
	if !isConversion {
		return unseated, artifact.Reference{}, false
	}
	held := l.seatOf(value)
	return held, target, held.taken()
}

// --- Variables: what each name stands for ---

// admitFields declares the names of a receiver, of the results or of the parameters of a
// function literal, all in the same seat.
func (l *lexicon) admitFields(list *ast.FieldList, held seat) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		l.admitField(field, held)
	}
}

// admitParameters declares the parameters of the function, each with its position.
// A parameter without a name still takes a position.
func (l *lexicon) admitParameters(list *ast.FieldList) {
	position := 0
	for _, field := range list.List {
		position = l.admitParameter(field, position)
	}
}

// admitParameter declares the names of one parameter declaration (a, b T) and returns the
// position after them.
func (l *lexicon) admitParameter(field *ast.Field, position int) int {
	held := declaredAs(field.Type)
	for offset, name := range field.Names {
		held.seat = parameterSeat(position + offset)
		l.known.declare(name.Name, held)
	}
	return position + max(len(field.Names), 1)
}

func (l *lexicon) admitField(field *ast.Field, sitting seat) {
	held := declaredAs(field.Type)
	held.seat = sitting
	for _, name := range field.Names {
		l.known.declare(name.Name, held)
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
		w.admitVariable(name, w.variable(spec, i), writtenType(spec, i))
	}
}

// admitVariable declares one name of a var declaration. A package-level variable is recorded
// with its type and stands for itself, so the Project can tell which variable is handled. A
// collection written in the declaration is recorded as such whatever its elements, like a field.
func (w *witness) admitVariable(name *ast.Ident, held binding, written artifact.Reference) {
	if !w.surveying() || name.Name == "_" {
		w.names.declare(name.Name, held)
		return
	}
	recorded := typeOf(held)
	if written.Shape == artifact.ShapeCollection {
		recorded = written
	}
	w.variables.record(artifact.VariableSpec{Name: name.Name, Type: recorded, At: w.locator.at(name.Pos())})
	itself := standingFor(artifact.Access{Root: artifact.Variable("", name.Name)})
	itself.returns = held.returns
	w.names.declare(name.Name, itself)
}

// typeOf is the type a binding gives a variable: known only when the variable stands for a whole
// value, not for a field reached from one.
func typeOf(held binding) artifact.Reference {
	if !held.known || len(held.access.Path) > 0 {
		return artifact.Reference{Shape: artifact.ShapeOpaque}
	}
	return held.access.Root
}

// writtenType is the type the i-th name of a var declaration is given in writing: by the
// declaration (var hooks []func()) or by the value it is built with (make([]func(), n)).
func writtenType(spec *ast.ValueSpec, index int) artifact.Reference {
	if spec.Type != nil {
		return referenceOf(spec.Type)
	}
	if len(spec.Values) != len(spec.Names) {
		return artifact.Reference{}
	}
	return builtType(spec.Values[index])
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

// valued is what a name stands for after it receives a value. A name that receives a function
// or a method (load := repo.Load) gives, when it is called, what that function or method returns.
func (w *witness) valued(name string, value ast.Expr) binding {
	if literal, isFunction := value.(*ast.FuncLit); isFunction {
		return w.holding(name, literal)
	}
	if held := w.names.seatOf(value); held.taken() {
		return w.names.held(unwrapped(value).(*ast.Ident).Name)
	}
	if alias, isName := value.(*ast.Ident); isName && w.names.declares(alias.Name) {
		return w.names.held(alias.Name)
	}
	if held, converted := w.names.heldConverted(value); converted {
		return held
	}
	if access, ok := w.names.access(value); ok {
		held := standingFor(access)
		held.returns, _ = w.names.calledThrough(value)
		return held
	}
	if ref, ok := constructedType(value); ok {
		return standingFor(artifact.Access{Root: ref})
	}
	if derivesFrom(name, value) {
		return w.names.held(name)
	}
	return binding{}
}

// heldConverted is what a name stands for after it receives T(x), a conversion to a type that may
// be of the Project: x itself, converted to T, when x is a field, a package variable, an element
// or a parameter. The name is an alias of x until it is assigned something else.
func (l *lexicon) heldConverted(value ast.Expr) (binding, bool) {
	if converted, isConversion := l.converted(value); isConversion {
		return standingFor(converted), true
	}
	held, target, isParameter := l.convertedParameter(value)
	if !isParameter {
		return binding{}, false
	}
	converted := standingFor(artifact.Access{Root: artifact.Result(target.Qualifier, target.Name)})
	converted.seat, converted.via = held, target
	return converted, true
}

// holding is what a name stands for after it receives a function literal. A package-level
// variable is called like the function it holds, which the Project knows by the variable's name.
func (w *witness) holding(name string, literal *ast.FuncLit) binding {
	if w.surveying() {
		return binding{returns: artifact.Access{Root: artifact.Result("", name)}}
	}
	return calling(literal.Type)
}

// declares reports whether the function or the file declares a name.
func (l *lexicon) declares(name string) bool {
	_, declared := l.known.frameOf(name)
	return declared
}

// give records that a target receives a value; only plain variables are tracked.
func (l *lexicon) give(target ast.Expr, held binding, declares bool) {
	if ident, ok := target.(*ast.Ident); ok {
		l.known.set(ident.Name, held, declares)
	}
}

// access resolves an expression to the variable, field, element or result it denotes, when known.
func (l *lexicon) access(expr ast.Expr) (artifact.Access, bool) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return l.access(e.X)
	case *ast.StarExpr:
		return l.access(e.X)
	case *ast.UnaryExpr:
		return l.addressed(e)
	case *ast.TypeAssertExpr:
		return asserted(e)
	case *ast.Ident:
		return l.named(e)
	case *ast.SelectorExpr:
		return l.selected(e)
	case *ast.IndexExpr:
		return l.indexed(e)
	case *ast.CallExpr:
		return l.returned(e)
	}
	return artifact.Access{}, false
}

// named resolves a name. One that nothing in the function or the file declares, and that is
// not an imported package, may be a package-level variable declared in another file.
func (l *lexicon) named(name *ast.Ident) (artifact.Access, bool) {
	if _, declaredHere := l.known.frameOf(name.Name); declaredHere {
		return l.known.lookup(name.Name)
	}
	if l.packages[name.Name] || builtins[name.Name] || predeclared[name.Name] {
		return artifact.Access{}, false
	}
	return artifact.Access{Root: artifact.Variable("", name.Name)}, true
}

// addressed resolves &x to x, and <-ch to what the channel delivers.
func (l *lexicon) addressed(unary *ast.UnaryExpr) (artifact.Access, bool) {
	if unary.Op == token.AND {
		return l.access(unary.X)
	}
	if unary.Op == token.ARROW {
		return l.received(unary.X)
	}
	return artifact.Access{}, false
}

// received resolves a receive from a channel to the value it delivers.
func (l *lexicon) received(channel ast.Expr) (artifact.Access, bool) {
	source, known := l.access(channel)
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

func (l *lexicon) selected(selector *ast.SelectorExpr) (artifact.Access, bool) {
	if base, known := l.access(selector.X); known {
		return base.Reaching(selector.Sel.Name), true
	}
	if pkg, ok := selector.X.(*ast.Ident); ok && l.imports(pkg.Name) {
		return artifact.Access{Root: artifact.Variable(pkg.Name, selector.Sel.Name)}, true
	}
	return artifact.Access{}, false
}

// imports reports whether a name is an imported package, and not a variable that shadows it.
func (l *lexicon) imports(name string) bool {
	_, shadowed := l.known.frameOf(name)
	return l.packages[name] && !shadowed
}

// indexed resolves f[i] to an element of f.
func (l *lexicon) indexed(index *ast.IndexExpr) (artifact.Access, bool) {
	base, known := l.access(index.X)
	if !known {
		return artifact.Access{}, false
	}
	return base.Element(), true
}

// returned resolves a call to what it returns: the result of a method of a known value
// (repo.Cart()), of a function of this package (load()) or of an imported one (shop.Load()), of
// a generic function (Map[Order](xs)) or of a variable that holds a function. The types of the
// arguments go with the call of a function, so that the Project can infer its type parameters.
func (l *lexicon) returned(call *ast.CallExpr) (artifact.Access, bool) {
	called, known := l.calledThrough(call.Fun)
	return called.Passing(l.typesOf(call.Args)...), known
}

// calledThrough resolves what calling an expression gives. Anything that is neither a name, a
// selector nor a generic function written with its type arguments is a value of a function type
// (loaders["db"](), makeLoader(r)()), which gives what its type returns.
func (l *lexicon) calledThrough(fun ast.Expr) (artifact.Access, bool) {
	switch f := fun.(type) {
	case *ast.Ident:
		return l.returnedByFunction(f)
	case *ast.SelectorExpr:
		return l.returnedByMember(f)
	case *ast.IndexExpr:
		return l.indexedCall(f)
	case *ast.IndexListExpr:
		return l.instantiating(f.X, f.Indices...)
	}
	return l.invoked(fun)
}

// indexedCall resolves a call of x[i]: a generic function written with its type argument
// (First[Cart](xs)) or an element of a collection of functions (loaders["db"]()).
func (l *lexicon) indexedCall(index *ast.IndexExpr) (artifact.Access, bool) {
	if generic, isGeneric := l.instantiating(index.X, index.Index); isGeneric {
		return generic, true
	}
	return l.invoked(index)
}

// invoked resolves the call of a value of a function type to what the type returns.
func (l *lexicon) invoked(fun ast.Expr) (artifact.Access, bool) {
	value, known := l.access(fun)
	return value.Invoking(), known && value.IsTraceable()
}

// typesOf lists the types of the first arguments of a call, as far as the function knows them:
// a variable whose type is written in it, or a value built with its type. Anything else has no
// type the Project could infer from.
func (l *lexicon) typesOf(arguments []ast.Expr) []artifact.Reference {
	types := make([]artifact.Reference, 0, len(arguments))
	for _, argument := range arguments {
		types = append(types, l.typeOf(argument))
	}
	return types
}

func (l *lexicon) typeOf(argument ast.Expr) artifact.Reference {
	if built, known := constructedType(argument); known {
		return built
	}
	stood, known := l.access(argument)
	if !known || len(stood.Path) > 0 {
		return artifact.Reference{}
	}
	return stood.Root
}

// instantiating resolves a call to a generic function written with its type arguments
// (Map[Order](xs)). An index on a variable (handlers[kind](x)), or by a value that cannot be a
// type (loaders["db"]()), is not such a call.
func (l *lexicon) instantiating(generic ast.Expr, arguments ...ast.Expr) (artifact.Access, bool) {
	function, named := l.functionNamed(generic)
	if !named || slices.ContainsFunc(arguments, isValue) {
		return artifact.Access{}, false
	}
	written := make([]artifact.Reference, 0, len(arguments))
	for _, argument := range arguments {
		written = append(written, referenceOf(argument))
	}
	function.Arguments = artifact.ArgumentsOf(written...)
	return artifact.Access{Root: function}, true
}

// isValue reports whether an expression written in brackets cannot be a type: a literal, a call or
// an operation is a value, which the brackets index.
func isValue(index ast.Expr) bool {
	switch index.(type) {
	case *ast.Ident, *ast.SelectorExpr, *ast.StarExpr, *ast.ParenExpr, *ast.IndexExpr, *ast.IndexListExpr,
		*ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.FuncType, *ast.StructType, *ast.InterfaceType:
		return false
	}
	return true
}

// functionNamed resolves what names a function of the package (load) or of an imported one
// (shop.Load), never a variable, a builtin or a method. The same name may be that of a type,
// when the call is a conversion.
func (l *lexicon) functionNamed(fun ast.Expr) (artifact.Reference, bool) {
	switch f := fun.(type) {
	case *ast.Ident:
		return artifact.Result("", f.Name), !l.declares(f.Name) && !builtins[f.Name] && !predeclared[f.Name]
	case *ast.SelectorExpr:
		return l.importedFunction(f)
	}
	return artifact.Reference{}, false
}

// importedFunction resolves pkg.Name to a function of an imported package, when pkg is not a
// variable that shadows the package.
func (l *lexicon) importedFunction(selector *ast.SelectorExpr) (artifact.Reference, bool) {
	pkg, isName := selector.X.(*ast.Ident)
	if !isName || !l.imports(pkg.Name) {
		return artifact.Reference{}, false
	}
	return artifact.Result(pkg.Name, selector.Sel.Name), true
}

func (l *lexicon) returnedByFunction(fun *ast.Ident) (artifact.Access, bool) {
	if l.declares(fun.Name) {
		return l.returnedByVariable(fun.Name)
	}
	function, named := l.functionNamed(fun)
	return artifact.Access{Root: function}, named
}

// returnedByVariable resolves a call through a variable that holds a function: what the function
// or the method it was given returns (load := repo.Load), the result of the function a
// package-level variable holds, or a value of the type its function type returns, written where
// the variable is declared (load func() *Cart) or where its value comes from (load := loaders["db"]).
func (l *lexicon) returnedByVariable(name string) (artifact.Access, bool) {
	held := l.known.held(name)
	if held.returns.IsTraceable() {
		return held.returns, true
	}
	return held.access.Invoking(), held.known && held.access.IsTraceable()
}

func (l *lexicon) returnedByMember(fun *ast.SelectorExpr) (artifact.Access, bool) {
	if receiver, known := l.access(fun.X); known {
		return receiver.Calling(fun.Sel.Name), true
	}
	pkg, isName := fun.X.(*ast.Ident)
	if !isName {
		return artifact.Access{}, false
	}
	if _, isVariable := l.known.frameOf(pkg.Name); isVariable {
		return artifact.Access{}, false
	}
	return artifact.Access{Root: artifact.Result(pkg.Name, fun.Sel.Name)}, true
}

// subject resolves an expression to what may hold a collection (a field, a package variable or
// the result of a call), looking through slicing (f[a:b]) and conversions (byPrice(c.items)).
func (l *lexicon) subject(expr ast.Expr) (artifact.Access, bool) {
	if converted, isConversion := l.converted(expr); isConversion {
		return converted, true
	}
	access, known := l.access(unsliced(expr))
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
		w.names.give(target, binding{}, declares)
	}
}

func (w *witness) settle(target, value ast.Expr, declares bool) {
	w.noteTruncation(target, value)
	ident, ok := target.(*ast.Ident)
	if !ok {
		return
	}
	w.names.give(ident, w.valued(ident.Name, value), declares)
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
	written, known := w.names.subject(target)
	read, found := w.names.subject(value)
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
	w.giveLoopVariable(stmt.Key, w.names.leadingOf(stmt.X), declares)
	w.giveLoopVariable(stmt.Value, w.names.elementOf(stmt.X), declares)
}

func (w *witness) giveLoopVariable(variable ast.Expr, held binding, declares bool) {
	if variable != nil {
		w.names.give(variable, held, declares)
	}
}

// elementOf is what an element of a ranged collection stands for.
func (l *lexicon) elementOf(ranged ast.Expr) binding {
	collection, known := l.access(unsliced(ranged))
	if !known {
		return binding{}
	}
	return standingFor(collection.Element())
}

// leadingOf is what the first variable of a range stands for: the element, when the range is
// over an iterator that delivers one value at a time. The Project tells that case apart.
func (l *lexicon) leadingOf(ranged ast.Expr) binding {
	source, known := l.access(unsliced(ranged))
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
	w.names.mark(call)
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
	through, traceable := w.names.returned(call)
	if !traceable {
		return
	}
	w.handOverReceiver(call, through)
	for position, arg := range call.Args {
		w.handOverArgument(through, position, arg)
	}
}

func (w *witness) handOverArgument(through artifact.Access, position int, arg ast.Expr) {
	if held, via := w.names.parameterOf(arg); held.taken() {
		w.record.forward(artifact.Forward{Position: held.position(), Through: through, To: position, Via: via})
		return
	}
	w.passOnConverted(through, position, arg)
	subject, isField := w.names.subject(arg)
	if !isField {
		return
	}
	w.deliver(subject, through, position, arg)
}

// handOverReceiver records the value a method is called on, when it is a conversion or a
// variable given one: byPrice(c.items).Swap(0, 1) hands c.items over to Swap, as its receiver.
func (w *witness) handOverReceiver(call *ast.CallExpr, through artifact.Access) {
	method, isMethod := call.Fun.(*ast.SelectorExpr)
	if !isMethod {
		return
	}
	if held, via := w.names.parameterOf(method.X); held.taken() && via.IsNamed() {
		w.record.forward(artifact.Forward{Position: held.position(), Through: through, To: artifact.ReceiverPosition, Via: via})
	}
	w.passOnConverted(through, artifact.ReceiverPosition, method.X)
	if subject, found := w.names.subject(method.X); found && subject.IsConverted() {
		w.deliver(subject, through, artifact.ReceiverPosition, method.X)
	}
}

// passOnConverted records a parameter converted to another type and passed on
// (sortAll(byPrice(items))): it is followed only when the Project knows the type.
func (w *witness) passOnConverted(through artifact.Access, position int, expr ast.Expr) {
	if held, target, converted := w.names.convertedParameter(expr); converted {
		w.record.forward(artifact.Forward{Position: held.position(), Through: through, To: position, Via: target})
	}
}

func (w *witness) deliver(subject, through artifact.Access, position int, arg ast.Expr) {
	w.record.deliver(artifact.Handover{Subject: subject, Through: through, Position: position, At: w.locator.at(arg.Pos())})
}

func (w *witness) builtinCall(name string, call *ast.CallExpr) {
	if !mutatingBuiltins[name] || len(call.Args) == 0 {
		return
	}
	w.handle(artifact.HandlingMutation, call.Args[0], call.Pos())
}

// toolkitCall records what a function of a toolkit does to each Collection it receives.
func (w *witness) toolkitCall(call *ast.CallExpr) {
	kit, function := w.names.tool(call.Fun)
	if !kit.handles(function) {
		return
	}
	for position, arg := range call.Args {
		w.handle(kit.kindAt(function, position), w.names.behind(arg), call.Pos())
	}
}

// tool resolves what a call names to a function of a toolkit; to the empty toolkit otherwise.
func (l *lexicon) tool(fun ast.Expr) (toolkit, string) {
	selector, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return toolkit{}, ""
	}
	pkg, ok := selector.X.(*ast.Ident)
	if !ok || !l.imports(pkg.Name) {
		return toolkit{}, ""
	}
	return l.toolkits[pkg.Name], selector.Sel.Name
}

// behind looks through the wrappers of a toolkit: sort.Reverse(sort.IntSlice(f)) => f.
func (l *lexicon) behind(arg ast.Expr) ast.Expr {
	call, ok := arg.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return arg
	}
	if kit, function := l.tool(call.Fun); !kit.wraps(function) {
		return arg
	}
	return l.behind(call.Args[0])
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
	ref := builtType(value)
	return ref, ref.IsTraceable()
}

// builtType is the type of a value built with it (T{}, &T{}, new(T), make(T, n)), whether or not
// it leads to a declared type; zero for any other value.
func builtType(value ast.Expr) artifact.Reference {
	if unary, ok := value.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		value = unary.X
	}
	switch v := value.(type) {
	case *ast.CompositeLit:
		return literalType(v)
	case *ast.CallExpr:
		return allocatedType(v)
	}
	return artifact.Reference{}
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
