package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

// The parts each region reads (0.120): its first argument,
// region(inLib|inCfg, "card:"+id, key, view), is what of the state it
// follows, made anew only as one of them changes. What it reads is what
// its view reads, and what the functions it calls read, as they run as
// it is made: what a handler reads (OnClick's) is not, nor what a region
// in it reads, which follows its own.
//
// A function given to a function of another package's runs as the view
// is made, but when the name begins with On (or is After): a handler. A
// function given to one of the app's runs as it is made but where that
// one only hands it on to a handler or keeps it (deferredParam). A
// function called that is neither the app's nor one given (a field's, a
// map's) may read anything: allParts.

// reader works out what the functions of one system's build read.
type reader struct {
	info  *types.Info
	pkg   *types.Package
	st    *stateInfo
	all   uint32
	decls map[*types.Func]*ast.FuncDecl
	// deferred tells, of each function's parameters that are functions,
	// those it only hands to a handler or keeps.
	deferred map[any][]bool // by *types.Func, or *ast.FuncLit put in a variable
	// lits are the variables set only to a function literal: a helper
	// made in a function (part := func(…, click func()) {…}).
	lits     map[types.Object]*ast.FuncLit
	nodes    map[any]*readNode // by *types.Func, or *ast.FuncLit (a region's view)
	region   types.Object      // the package's region and regionOn
	regionOn types.Object
	fset     *token.FileSet
	why      map[token.Pos]bool // the calls of functions kept somewhere reached (-why)
	via      map[*readNode]*readNode
	told     bool
	// kept are what each field or package variable that is a function is
	// set to in the app (not its tests): a field never set is nil, a
	// variable never set a test's hook.
	kept     map[types.Object][]ast.Expr
	visiting map[types.Object]bool
}

type readNode struct {
	label   string // the function's name, or a literal's place (-why)
	direct  uint32
	unknown []token.Pos  // the calls of functions kept somewhere (-why)
	callees map[any]bool // *types.Func, or *ast.FuncLit kept in a field or variable and called
	reads   uint32
	done    bool
}

func newReader(fset *token.FileSet, info *types.Info, pkg *types.Package, st *stateInfo, files []*ast.File) *reader {
	r := &reader{fset: fset, why: map[token.Pos]bool{}, via: map[*readNode]*readNode{}, kept: map[types.Object][]ast.Expr{}, visiting: map[types.Object]bool{}, info: info, pkg: pkg, st: st, decls: map[*types.Func]*ast.FuncDecl{}, deferred: map[any][]bool{}, lits: map[types.Object]*ast.FuncLit{}, nodes: map[any]*readNode{}}
	r.all = 1<<len(st.parts) - 1
	r.region = pkg.Scope().Lookup("region")
	r.regionOn = pkg.Scope().Lookup("regionOn")
	for _, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil {
				if fn, ok := info.Defs[fd.Name].(*types.Func); ok {
					r.decls[fn] = fd
				}
			}
		}
	}
	r.findKept(files)
	for o, es := range r.kept {
		if len(es) != 1 {
			continue
		}
		if lit, ok := es[0].(*ast.FuncLit); ok {
			if v, ok := o.(*types.Var); ok && !v.IsField() && v.Parent() != pkg.Scope() {
				r.lits[o] = lit
			}
		}
	}
	r.workOutDeferred()
	return r
}

// findKept notes what each field and package variable that is a function
// is set to: by =, in a literal, or as it is declared.
func (r *reader) findKept(files []*ast.File) {
	isFunc := func(o types.Object) bool {
		if o == nil {
			return false
		}
		_, ok := o.Type().Underlying().(*types.Signature)
		return ok
	}
	keptOf := func(e ast.Expr) types.Object {
		switch x := e.(type) {
		case *ast.Ident:
			if v, ok := r.info.ObjectOf(x).(*types.Var); ok {
				return v // the package's, or a function's own
			}
		case *ast.SelectorExpr:
			if sel := r.info.Selections[x]; sel != nil && sel.Kind() == types.FieldVal {
				return sel.Obj()
			}
		}
		return nil
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				if len(x.Lhs) != len(x.Rhs) {
					return true
				}
				for i, l := range x.Lhs {
					if o := keptOf(l); isFunc(o) {
						r.kept[o] = append(r.kept[o], x.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				for i, id := range x.Names {
					if o := r.info.Defs[id]; isFunc(o) && i < len(x.Values) && len(x.Values) == len(x.Names) {
						r.kept[o] = append(r.kept[o], x.Values[i])
					}
				}
			case *ast.KeyValueExpr:
				if id, ok := x.Key.(*ast.Ident); ok {
					if o, ok := r.info.Uses[id].(*types.Var); ok && o.IsField() && isFunc(o) {
						r.kept[o] = append(r.kept[o], x.Value)
					}
				}
			case *ast.CompositeLit: // paletteItem{…, func() {…}, nil}: by place
				t := r.typeOf(x)
				if t == nil {
					break
				}
				st, ok := t.Underlying().(*types.Struct)
				if !ok {
					break
				}
				for i, el := range x.Elts {
					if _, keyed := el.(*ast.KeyValueExpr); keyed || i >= st.NumFields() {
						break
					}
					if f := st.Field(i); isFunc(f) {
						r.kept[f] = append(r.kept[f], el)
					}
				}
			}
			return true
		})
	}
	// A function given as a value may be called with anything: its
	// parameters' functions are not known by its calls (open).
	given := map[any]bool{}
	for _, f := range files {
		called := map[ast.Expr]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				called[x.Fun] = true
			case *ast.Ident, *ast.SelectorExpr:
				e := x.(ast.Expr)
				if called[e] {
					return true
				}
				if sx, ok := x.(*ast.SelectorExpr); ok {
					if fn := r.funcOf(sx); fn != nil && fn.Pkg() == r.pkg {
						given[fn] = true
					}
					return true
				}
				id := x.(*ast.Ident)
				switch o := r.info.Uses[id].(type) {
				case *types.Func:
					if o.Pkg() == r.pkg {
						given[o.Origin()] = true
					}
				case *types.Var:
					given[o] = true // a helper in a variable, given on
				}
			}
			return true
		})
	}
	// A parameter is what its callers give it: of the app's functions,
	// and of the helpers made in one (lits, once they are known).
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			var ft *ast.FuncType
			open := false
			if fn := r.funcOf(c.Fun); fn != nil && fn.Pkg() == r.pkg {
				if fd := r.decls[fn]; fd != nil {
					ft, open = fd.Type, given[fn]
				}
			} else if id, ok := c.Fun.(*ast.Ident); ok {
				if es := r.kept[r.info.Uses[id]]; len(es) == 1 {
					if lit, ok := es[0].(*ast.FuncLit); ok {
						ft, open = lit.Type, given[r.info.Uses[id]]
					}
				}
			}
			if ft == nil {
				return true
			}
			var names []*ast.Ident
			for _, fl := range ft.Params.List {
				if len(fl.Names) == 0 {
					names = append(names, nil)
				}
				names = append(names, fl.Names...)
			}
			for i, name := range names {
				o := r.info.Defs[name]
				if name == nil || !isFunc(o) {
					continue
				}
				switch {
				case open || c.Ellipsis.IsValid() || i >= len(c.Args):
					r.kept[o] = append(r.kept[o], &ast.BadExpr{}) // given by what is not seen
				default:
					r.kept[o] = append(r.kept[o], c.Args[i])
				}
			}
			return true
		})
	}
}

// keptCallees adds to n what the field or variable o, called, may be:
// false if one of them is not known.
func (r *reader) keptCallees(o types.Object, n *readNode) bool {
	if r.visiting[o] {
		return true // set to itself, in a loop
	}
	r.visiting[o] = true
	defer delete(r.visiting, o)
	if v, ok := o.(*types.Var); ok && !v.IsField() && v.Parent() != r.pkg.Scope() && len(r.kept[o]) == 0 {
		return false // a parameter no call of the app's gives, or set by a range: whatever it was given
	}
	for _, e := range r.kept[o] {
		switch x := e.(type) {
		case *ast.FuncLit:
			n.callees[x] = true
			continue
		case *ast.Ident:
			if fn, ok := r.info.Uses[x].(*types.Func); ok {
				if fn.Pkg() == r.pkg {
					n.callees[fn.Origin()] = true
				}
				continue
			}
			if x.Name == "nil" {
				continue
			}
			if v, ok := r.info.Uses[x].(*types.Var); ok && !v.IsField() {
				if r.keptCallees(v, n) { // another variable's: clock, set
					continue
				}
			}
		case *ast.SelectorExpr:
			if fn := r.funcOf(x); fn != nil {
				if fn.Pkg() == r.pkg {
					n.callees[fn] = true
				}
				continue
			}
		case *ast.CallExpr: // what a function gives back: made in it, read with it
			if fn := r.funcOf(x.Fun); fn != nil {
				if fn.Pkg() == r.pkg {
					n.callees[fn] = true
				}
				continue
			}
		}
		return false
	}
	return true
}

// funcOf is the function of the app's that e names, called or given.
func (r *reader) funcOf(e ast.Expr) *types.Func {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return r.funcOf(x.X)
	case *ast.IndexExpr: // a generic one, instantiated
		return r.funcOf(x.X)
	case *ast.IndexListExpr:
		return r.funcOf(x.X)
	case *ast.Ident:
		if fn, ok := r.info.Uses[x].(*types.Func); ok {
			return fn.Origin()
		}
	case *ast.SelectorExpr:
		if sel := r.info.Selections[x]; sel != nil {
			if fn, ok := sel.Obj().(*types.Func); ok {
				return fn.Origin()
			}
			return nil
		}
		if fn, ok := r.info.Uses[x.Sel].(*types.Func); ok {
			return fn.Origin()
		}
	}
	return nil
}

// laterNames are the functions of other packages', besides On…, that
// keep a function to run later: on input, after a time, when a drag
// begins, when a list's end is reached, when the clipboard is written.
var laterNames = map[string]bool{
	"After": true, "AfterFunc": true, "ObserveInput": true, "Post": true,
	"OpenURLThen": true, "WriteClipboardThen": true, "Accept": true,
	"DragDataFrom": true, "DragFrom": true, "HitTest": true, "EndReached": true,
	"PullToRefresh": true, "ToastAction": true, "CopyData": true,
	"WriteData": true, "Validate": true, "Shortcut": true, "OverlayShortcut": true,
}

// argDeferred tells that the i-th argument of the call c is run later,
// not as the view is made, or is a region's own (region, regionOn).
func (r *reader) argDeferred(c *ast.CallExpr, i int) bool {
	if id, ok := c.Fun.(*ast.Ident); ok {
		if o := r.info.Uses[id]; o != nil && (o == r.region || o == r.regionOn) {
			return true
		}
	}
	if id, ok := c.Fun.(*ast.Ident); ok {
		if b, ok := r.info.Uses[id].(*types.Builtin); ok && b.Name() == "append" {
			return i > 0 // kept in a list: called from it is anything (a variable's)
		}
	}
	var key any
	if id, ok := c.Fun.(*ast.Ident); ok {
		if lit := r.lits[r.info.Uses[id]]; lit != nil {
			key = lit
		}
	}
	if key == nil {
		fn := r.funcOf(c.Fun)
		if fn == nil {
			// A field's or a variable's (a.async): run later if by all it is
			// set to.
			o := r.keptObject(c.Fun)
			if o == nil || len(r.kept[o]) == 0 {
				return false
			}
			for _, e := range r.kept[o] {
				var k any
				if lit, ok := e.(*ast.FuncLit); ok {
					k = lit
				} else if f := r.funcOf(e); f != nil && f.Pkg() == r.pkg {
					k = f
				}
				d := r.deferred[k]
				if k == nil || len(d) == 0 || !d[min(i, len(d)-1)] {
					return false
				}
			}
			return true
		}
		if fn.Pkg() == nil {
			return false
		}
		if fn.Pkg() != r.pkg {
			n := fn.Name()
			return strings.HasPrefix(n, "On") || laterNames[n]
		}
		key = fn
	}
	d := r.deferred[key]
	if len(d) == 0 {
		return false
	}
	return d[min(i, len(d)-1)]
}

// workOutDeferred finds, of each of the app's functions, the parameters
// that are functions and are only handed on to a handler or kept: from
// all such, those used otherwise (called, given to what runs it, put in
// a variable, given back) are taken out until none is.
func (r *reader) workOutDeferred() {
	type param struct {
		fn any
		i  int
	}
	params := map[types.Object]param{}
	bodies := map[any]*ast.BlockStmt{}
	add := func(fn any, ft *ast.FuncType, body *ast.BlockStmt) {
		var d []bool
		any := false
		for _, f := range ft.Params.List {
			isFunc := false
			if t := r.typeOf(f.Type); t != nil {
				_, isFunc = t.Underlying().(*types.Signature)
			}
			n := max(len(f.Names), 1)
			for k := range n {
				if isFunc {
					any = true
					if k < len(f.Names) {
						if o := r.info.Defs[f.Names[k]]; o != nil {
							params[o] = param{fn, len(d)}
						}
					}
				}
				d = append(d, isFunc)
			}
		}
		if any {
			r.deferred[fn] = d
			bodies[fn] = body
		}
	}
	for fn, fd := range r.decls {
		add(fn, fd.Type, fd.Body)
	}
	for _, es := range r.kept { // the helpers made in a function, the functions kept in fields
		for _, e := range es {
			if lit, ok := e.(*ast.FuncLit); ok {
				add(lit, lit.Type, lit.Body)
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for fn, body := range bodies {
			var stack []ast.Node
			skip := map[ast.Node]bool{}
			ast.Inspect(body, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				if skip[n] || r.later(n, skip) {
					return false // a use in a handler is no run as the view is made
				}
				stack = append(stack, n)
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				p, ok := params[r.info.Uses[id]]
				if !ok || p.fn != fn || !r.deferred[fn][p.i] {
					return true
				}
				if !r.handedOn(stack) {
					r.deferred[fn][p.i] = false
					changed = true
				}
				return true
			})
		}
	}
}

// handedOn tells that the identifier at the top of stack is handed to a
// handler (an argument run later) or kept (in a field, a map, a literal),
// or only looked at (nil or not): no run of it as the view is made.
func (r *reader) handedOn(stack []ast.Node) bool {
	id := stack[len(stack)-1]
	if len(stack) < 2 {
		return false
	}
	switch p := stack[len(stack)-2].(type) {
	case *ast.CallExpr:
		if p.Fun == id {
			return false // called
		}
		for i, a := range p.Args {
			if a == id {
				return r.argDeferred(p, i)
			}
		}
	case *ast.BinaryExpr:
		return true // f != nil
	case *ast.KeyValueExpr, *ast.CompositeLit:
		return true // kept in what is made
	case *ast.AssignStmt:
		for _, l := range p.Lhs {
			if l == id {
				return true
			}
		}
		for _, l := range p.Lhs {
			if _, local := l.(*ast.Ident); local {
				return false // in a variable, which may be called
			}
		}
		return true // in a field, a map
	case *ast.GoStmt:
		return true
	}
	return false
}

// node is what the function fn reads by itself, and calls.
func (r *reader) node(key any) *readNode {
	if n := r.nodes[key]; n != nil {
		return n
	}
	n := &readNode{callees: map[any]bool{}}
	r.nodes[key] = n
	switch k := key.(type) {
	case *types.Func:
		n.label = k.FullName()
	case *ast.FuncLit:
		n.label = "func literal at " + r.fset.Position(k.Pos()).String()
	}
	switch k := key.(type) {
	case *types.Func:
		fd := r.decls[k]
		if fd == nil {
			if k.Pkg() == r.pkg && k.Type().(*types.Signature).Recv() != nil {
				// An interface's method: what each of the app's types under
				// it reads.
				r.interfaceCallees(k, n)
			}
			return n
		}
		r.walk(fd.Type, fd.Body, n)
	case *ast.FuncLit:
		r.walk(k.Type, k.Body, n)
	}
	return n
}

// interfaceCallees adds the methods of the app's types that may be
// behind a call of the interface method m.
func (r *reader) interfaceCallees(m *types.Func, n *readNode) {
	recv := m.Type().(*types.Signature).Recv().Type()
	iface, ok := recv.Underlying().(*types.Interface)
	if !ok {
		return
	}
	for _, name := range r.pkg.Scope().Names() {
		tn, ok := r.pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		if _, isIface := tn.Type().Underlying().(*types.Interface); isIface {
			continue
		}
		for _, t := range []types.Type{tn.Type(), types.NewPointer(tn.Type())} {
			if !types.Implements(t, iface) {
				continue
			}
			if o, _, _ := types.LookupFieldOrMethod(t, true, r.pkg, m.Name()); o != nil {
				if fn, ok := o.(*types.Func); ok {
					n.callees[fn.Origin()] = true
				}
			}
			break
		}
	}
}

// walk notes what body reads and calls, its function literals with it
// but those run later (argDeferred).
func (r *reader) walk(ft *ast.FuncType, body *ast.BlockStmt, n *readNode) {
	skip := map[ast.Node]bool{}
	params := map[types.Object]bool{}
	locals := map[types.Object][]ast.Expr{} // what each variable is set to
	addParams := func(ft *ast.FuncType) {
		for _, f := range ft.Params.List {
			for _, id := range f.Names {
				if o := r.info.Defs[id]; o != nil {
					params[o] = true
				}
			}
		}
	}
	// The function's own parameters: a function given is read where it
	// is given.
	addParams(ft)
	ast.Inspect(body, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.FuncLit:
			addParams(x.Type)
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				id, ok := l.(*ast.Ident)
				if !ok {
					continue
				}
				o := r.info.ObjectOf(id)
				switch {
				case o == nil:
				case len(x.Lhs) == len(x.Rhs):
					locals[o] = append(locals[o], x.Rhs[i])
				case len(x.Rhs) == 1: // hue, part := lensTint(…): what the call gives
					locals[o] = append(locals[o], x.Rhs[0])
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if o := r.info.Defs[id]; o != nil && i < len(x.Values) && len(x.Values) == len(x.Names) {
					locals[o] = append(locals[o], x.Values[i])
				}
			}
		}
		return true
	})
	// The variables that are functions and are used, but as handlers or
	// kept, as the view is made: what is put in the others is not read.
	lhs := map[*ast.Ident]bool{}
	ast.Inspect(body, func(x ast.Node) bool {
		if as, ok := x.(*ast.AssignStmt); ok {
			for _, l := range as.Lhs {
				if id, ok := l.(*ast.Ident); ok {
					lhs[id] = true
				}
			}
		}
		return true
	})
	usedNow := map[types.Object]bool{}
	pre := map[ast.Node]bool{}
	ast.Inspect(body, func(x ast.Node) bool {
		if x == nil || pre[x] || r.later(x, pre) {
			return false
		}
		if id, ok := x.(*ast.Ident); ok && !lhs[id] {
			if o := r.info.Uses[id]; o != nil && locals[o] != nil {
				usedNow[o] = true
			}
		}
		return true
	})
	notNow := func(id ast.Expr, v ast.Expr) {
		i, ok := id.(*ast.Ident)
		if !ok {
			return
		}
		o := r.info.ObjectOf(i)
		if o == nil || usedNow[o] {
			return
		}
		if _, ok := o.Type().Underlying().(*types.Signature); ok && r.isFuncValue(v) {
			skip[v] = true
		}
	}
	ast.Inspect(body, func(x ast.Node) bool {
		if x == nil || skip[x] {
			return false
		}
		if r.later(x, skip) {
			return false // runs by itself
		}
		switch x := x.(type) {
		case *ast.AssignStmt:
			if len(x.Lhs) == len(x.Rhs) {
				for i := range x.Lhs {
					notNow(x.Lhs[i], x.Rhs[i])
				}
			}
		case *ast.ValueSpec:
			if len(x.Names) == len(x.Values) {
				for i := range x.Names {
					notNow(x.Names[i], x.Values[i])
				}
			}
		case *ast.CallExpr:
			if tv, ok := r.info.Types[x.Fun]; ok && tv.IsType() {
				return true // a conversion
			}
			if fn := r.funcOf(x.Fun); fn != nil {
				if fn == r.region || fn == r.regionOn {
					return false // a region in it follows its own
				}
				if fn.Pkg() == r.pkg {
					n.callees[fn] = true
				}
				return true
			}
			switch f := x.Fun.(type) {
			case *ast.Ident:
				if _, builtin := r.info.Uses[f].(*types.Builtin); builtin {
					return true
				}
			case *ast.SelectorExpr:
				if _, builtin := r.info.Uses[f.Sel].(*types.Builtin); builtin {
					return true // unsafe.Sizeof
				}
			}
			if !r.knownFunc(x.Fun, params, locals, n) && !r.keptCall(x.Fun, n) {
				n.direct |= r.all // a function kept somewhere: anything
				n.unknown = append(n.unknown, x.Lparen)
			}
		case *ast.SelectorExpr:
			sel := r.info.Selections[x]
			if sel == nil {
				return true
			}
			switch sel.Kind() {
			case types.FieldVal:
				n.direct |= r.fieldRead(x, sel)
			case types.MethodVal:
				if fn, ok := sel.Obj().(*types.Func); ok && fn.Pkg() == r.pkg {
					n.callees[fn.Origin()] = true // called, or given as a value that will be
				}
			}
		case *ast.Ident:
			switch o := r.info.Uses[x].(type) {
			case *types.Var:
				if o.Parent() == r.pkg.Scope() {
					n.direct |= r.st.globals[o]
				}
			case *types.Func:
				if o.Pkg() == r.pkg {
					n.callees[o.Origin()] = true
				}
			}
		case *ast.StarExpr:
			if t := r.typeOf(x.X); t != nil {
				if p, ok := t.Underlying().(*types.Pointer); ok && !bare(p.Elem()) {
					n.direct |= r.st.partsOfType(p.Elem())
				}
			}
		}
		return true
	})
}

// later marks in skip what in n runs later, not as the view is made:
// the functions handed to handlers or kept. It tells that n itself does
// (a go statement).
func (r *reader) later(n ast.Node, skip map[ast.Node]bool) bool {
	switch x := n.(type) {
	case *ast.GoStmt:
		return true
	case *ast.IfStmt:
		// if !building { … }: a handler's way, never as a view is made
		// (later's: what is asked as one is made waits for it to be).
		if u, ok := x.Cond.(*ast.UnaryExpr); ok && u.Op == token.NOT {
			if id, ok := u.X.(*ast.Ident); ok && id.Name == "building" && r.info.Uses[id] != nil && r.info.Uses[id].Parent() == r.pkg.Scope() {
				skip[x.Body] = true
			}
		}
	case *ast.CallExpr:
		for i, a := range x.Args {
			if r.argDeferred(x, i) {
				skip[a] = true
			}
		}
	case *ast.CompositeLit:
		// A function kept in what is made: the app's own struct's is
		// read where it is called (keptCall); another package's runs
		// later when named On….
		t := r.typeOf(x)
		if t == nil {
			return false
		}
		if p, ok := t.Underlying().(*types.Pointer); ok {
			t = p.Elem()
		}
		named, _ := t.(*types.Named)
		own := named != nil && named.Obj().Pkg() == r.pkg
		if _, isStruct := t.Underlying().(*types.Struct); !isStruct {
			return false // a list's, a map's: what is in it may be called as it is made
		}
		for _, el := range x.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				if own && r.isFuncValue(el) { // paletteItem{…, func() {…}, nil}
					skip[el] = true
				}
				continue
			}
			if !r.isFuncValue(kv.Value) {
				continue
			}
			if id, ok := kv.Key.(*ast.Ident); ok && (own || strings.HasPrefix(id.Name, "On")) {
				skip[kv.Value] = true
			}
		}
	case *ast.AssignStmt:
		// Kept in a field, a map or the package's: read where called.
		if len(x.Lhs) == len(x.Rhs) {
			for i, l := range x.Lhs {
				if _, local := l.(*ast.Ident); !local && r.isFuncValue(x.Rhs[i]) {
					skip[x.Rhs[i]] = true
				}
			}
		}
	}
	return false
}

// isFuncValue tells that e is a function given, not called: a literal,
// or one of the app's named.
func (r *reader) isFuncValue(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.FuncLit:
		return true
	case *ast.SelectorExpr, *ast.Ident:
		if fn := r.funcOf(x); fn != nil && fn.Pkg() == r.pkg {
			return true
		}
	}
	return false
}

// keptObject is the field or variable fun names, as findKept notes them.
func (r *reader) keptObject(fun ast.Expr) types.Object {
	switch x := fun.(type) {
	case *ast.ParenExpr:
		return r.keptObject(x.X)
	case *ast.Ident:
		if v, ok := r.info.Uses[x].(*types.Var); ok {
			return v
		}
	case *ast.SelectorExpr:
		if sel := r.info.Selections[x]; sel != nil && sel.Kind() == types.FieldVal {
			return sel.Obj()
		}
	}
	return nil
}

// keptCall tells that the function called by fun is a field's or a
// package variable's whose settings are all known, and adds them.
func (r *reader) keptCall(fun ast.Expr, n *readNode) bool {
	switch x := fun.(type) {
	case *ast.ParenExpr:
		return r.keptCall(x.X, n)
	case *ast.Ident:
		if v, ok := r.info.Uses[x].(*types.Var); ok {
			return r.keptCallees(v, n) // the package's, or a function's own (hasDoc)
		}
	case *ast.SelectorExpr:
		if sel := r.info.Selections[x]; sel != nil && sel.Kind() == types.FieldVal {
			if v := sel.Obj(); v.Pkg() == r.pkg {
				return r.keptCallees(v, n)
			}
		}
	}
	return false
}

// knownFunc tells that the function value e, called, is one whose reads
// are counted where it is made: a literal here, the app's function given
// as a value, a parameter (counted where given), or a variable set only
// to those, or to what one of the app's functions gives back.
func (r *reader) knownFunc(e ast.Expr, params map[types.Object]bool, locals map[types.Object][]ast.Expr, n *readNode) bool {
	return r.known(e, params, locals, map[types.Object]bool{}, n)
}

func (r *reader) known(e ast.Expr, params map[types.Object]bool, locals map[types.Object][]ast.Expr, seen map[types.Object]bool, n *readNode) bool {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return r.known(x.X, params, locals, seen, n)
	case *ast.FuncLit:
		return true
	case *ast.CallExpr:
		// What the app's function gives back is made in it; another
		// package's reads nothing of the app's (context.WithCancel's).
		return r.funcOf(x.Fun) != nil
	case *ast.SelectorExpr:
		if sel := r.info.Selections[x]; sel != nil && sel.Kind() == types.MethodVal {
			return true
		}
		if fn := r.funcOf(x); fn != nil {
			if fn.Pkg() == r.pkg {
				n.callees[fn] = true
			}
			return true // line := ui.Row
		}
		return r.keptCall(x, n) // a field's: now := a.boxNow
	case *ast.Ident:
		o := r.info.Uses[x]
		if o == nil {
			o = r.info.Defs[x]
		}
		if o == nil {
			return false
		}
		if _, ok := o.(*types.Func); ok {
			return true
		}
		if params[o] {
			return true
		}
		if seen[o] {
			return true
		}
		seen[o] = true
		srcs, ok := locals[o]
		if !ok || len(srcs) == 0 {
			return r.keptCall(x, n) // the package's
		}
		for _, s := range srcs {
			if !r.known(s, params, locals, seen, n) {
				return false
			}
		}
		return true
	}
	return false
}

func (r *reader) typeOf(e ast.Expr) types.Type {
	if tv, ok := r.info.Types[e]; ok {
		return tv.Type
	}
	return nil
}

// fieldRead is the part a field read reads: the app's field's, or, of
// what a pointer points to, the parts that hold its type.
func (r *reader) fieldRead(x *ast.SelectorExpr, sel *types.Selection) uint32 {
	recv := sel.Recv()
	ptr := false
	if p, ok := recv.Underlying().(*types.Pointer); ok {
		recv, ptr = p.Elem(), true
	}
	if types.Identical(recv, r.st.app) {
		f := r.st.app.Underlying().(*types.Struct).Field(sel.Index()[0])
		if r.st.hot[f.Name()] || types.Identical(f.Type(), r.st.element) {
			return 0 // a key's: the part's key names it
		}
		return r.st.field[f.Name()]
	}
	if ptr && !r.st.isHeavy(recv) {
		return r.st.partsOfType(recv)
	}
	return 0
}

// reads is what the function or region view key reads, with what it
// calls.
func (r *reader) reads(key any) uint32 {
	// Each node's own, then all it reaches, by a walk of the calls.
	start := r.node(key)
	if start.done {
		return start.reads
	}
	seen := map[*readNode]bool{start: true}
	queue := []*readNode{start}
	m := uint32(0)
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if n.done && !*why {
			m |= n.reads
			continue
		}
		m |= n.direct
		for _, u := range n.unknown {
			r.why[u] = true
			if p := r.fset.Position(u); *whyAt != "" && fmt.Sprintf("%s:%d", filepath.Base(p.Filename), p.Line) == *whyAt && !r.told {
				r.told = true
				fmt.Println("reached by:")
				for c := n; c != nil; c = r.via[c] {
					fmt.Println("  ", c.label)
				}
			}
		}
		for fn := range n.callees {
			c := r.node(fn)
			if *why && !seen[c] {
				r.via[c] = n
			}
			if !seen[c] {
				seen[c] = true
				queue = append(queue, c)
			}
		}
	}
	start.reads, start.done = m, true
	return m
}

// viewReads is what the view given to region at the call c reads.
func (r *reader) viewReads(view ast.Expr) uint32 {
	switch v := view.(type) {
	case *ast.FuncLit:
		return r.reads(v)
	case *ast.ParenExpr:
		return r.viewReads(v.X)
	}
	if fn := r.funcOf(view); fn != nil && fn.Pkg() == r.pkg {
		return r.reads(fn)
	}
	return r.all // given from elsewhere: anything
}

// whys are, of each region, the calls of functions kept somewhere its
// view reaches (-why).
var whys = map[token.Pos][]token.Pos{}

// regionSites are the calls of region in files, with what each view
// reads.
func (r *reader) regionSites(files []*ast.File, out map[token.Pos]uint32, calls map[token.Pos]*ast.CallExpr) {
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := c.Fun.(*ast.Ident)
			if !ok || r.info.Uses[id] != r.region || len(c.Args) != 4 {
				return true
			}
			clear(r.why)
			out[c.Lparen] |= r.viewReads(c.Args[3])
			calls[c.Lparen] = c
			if *why {
				for u := range r.why {
					whys[c.Lparen] = append(whys[c.Lparen], u)
				}
			}
			return true
		})
	}
}
