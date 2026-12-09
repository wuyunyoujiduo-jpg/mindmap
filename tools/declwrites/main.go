// Command declwrites says, at the head of each function of the app's that
// writes its state, the parts of it that it writes: defer wrote(inLib|inMap)
// (state.go). Run it from the repository's root after a change:
//
//	go run ./tools/declwrites
//
// It writes in too the parts each region follows, what its view reads:
// region(inLib|inCfg, …) (reads.go).
//
// With -check it changes nothing and fails where a function's line is not
// what it writes, or a region's parts what it reads (CI's test job). -v
// lists the writes it could not place.
//
// A write is an assignment, ++ or --, delete or clear, & taken, or a
// method of another package's called with a pointer, on what is reached
// from a field of the app's that is not hot (statemark.go's hotFields) or
// from the views' maps (inViews), or on what is of a type found in them,
// as their prints reach it. A function literal is a function of its own:
// a handler made in a view says what it writes as it runs.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/build"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var (
	check   = flag.Bool("check", false, "change nothing: fail where a function's line is not what it writes")
	verbose = flag.Bool("v", false, "list the writes that could not be placed")
	whyAt   = flag.String("why-at", "", "with -why, how a region reaches the call at file:line")
	why     = flag.Bool("why", false, "list, of each region, the calls of functions kept somewhere that make it follow every part")
)

func main() {
	flag.Parse()
	dir := "."
	fset := token.NewFileSet()
	parsed := map[string]*ast.File{}
	parse := func(name string) *ast.File {
		if f := parsed[name]; f != nil {
			return f
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			fail(err)
		}
		parsed[name] = f
		return f
	}
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		fail(err)
	}
	imp := importer.ForCompiler(fset, "source", nil)
	// What each function writes, by where its body begins, of every
	// system's build: a file of one is looked at in its own.
	writes := map[token.Pos]uint32{}
	bodies := map[token.Pos]*ast.BlockStmt{}
	var st *stateInfo
	unplaced := map[string]bool{}
	noAt := map[token.Pos]string{}
	methodValues := map[token.Pos]string{}
	// What each region's view reads (reads.go), of every system's build.
	follows := map[token.Pos]uint32{}
	regionCalls := map[token.Pos]*ast.CallExpr{}
	for _, goos := range []string{"linux", "darwin", "windows", "android"} {
		ctx := build.Default
		ctx.GOOS, ctx.CgoEnabled = goos, true
		var files []*ast.File
		for _, n := range names {
			base := filepath.Base(n)
			if strings.HasSuffix(base, "_test.go") {
				continue
			}
			if ok, err := ctx.MatchFile(dir, base); err != nil || !ok {
				continue
			}
			files = append(files, parse(base))
		}
		info := &types.Info{
			Types:      map[ast.Expr]types.TypeAndValue{},
			Uses:       map[*ast.Ident]types.Object{},
			Defs:       map[*ast.Ident]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		conf := types.Config{Importer: imp, Error: func(error) {}, FakeImportC: true}
		pkg, _ := conf.Check("main", fset, files, info)
		s := readState(pkg, files, info)
		if st == nil {
			st = s
		}
		w := &walker{info: info, pkg: pkg, st: s, unplaced: unplaced, fset: fset, fresh: map[types.Object]bool{}, alias: map[types.Object]uint32{}, noAt: noAt, methodValues: methodValues}
		for _, f := range files {
			if filepath.Base(fset.File(f.Pos()).Name()) == "state.go" {
				continue // the parts' own: what they print and follow
			}
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				w.body(fd.Body, writes, bodies)
			}
		}
		newReader(fset, info, pkg, s, files).regionSites(files, follows, regionCalls)
	}
	if *why {
		count := map[string]int{}
		for _, us := range whys {
			seen := map[string]bool{}
			for _, u := range us {
				p := fset.Position(u)
				k := fmt.Sprintf("%s:%d", filepath.Base(p.Filename), p.Line)
				if !seen[k] {
					seen[k] = true
					count[k]++
				}
			}
		}
		var ks []string
		for k := range count {
			ks = append(ks, k)
		}
		sort.Slice(ks, func(i, j int) bool {
			return count[ks[i]] > count[ks[j]] || count[ks[i]] == count[ks[j]] && ks[i] < ks[j]
		})
		for _, k := range ks {
			fmt.Printf("%3d regions: %s\n", count[k], k)
		}
	}
	if *verbose {
		var us []string
		for u := range unplaced {
			us = append(us, u)
		}
		sort.Strings(us)
		for _, u := range us {
			fmt.Println("not placed:", u)
		}
	}
	// The lines, file by file.
	byFile := map[string][]token.Pos{}
	for pos := range bodies {
		name := fset.File(pos).Name()
		byFile[name] = append(byFile[name], pos)
	}
	regionsIn := map[string][]token.Pos{}
	for pos := range regionCalls {
		name := fset.File(pos).Name()
		regionsIn[name] = append(regionsIn[name], pos)
		if _, ok := byFile[name]; !ok {
			byFile[name] = nil
		}
	}
	all := uint32(1)<<len(st.parts) - 1
	var wrong []string
	changed := 0
	for name, poss := range byFile {
		src, err := os.ReadFile(name)
		if err != nil {
			fail(err)
		}
		type edit struct {
			from, to int
			text     string
		}
		var edits []edit
		for _, pos := range poss {
			body := bodies[pos]
			want := st.expr(writes[pos])
			have, from, to := declared(fset, body)
			if have == want {
				continue
			}
			p := fset.Position(body.Lbrace)
			wrong = append(wrong, fmt.Sprintf("%s:%d: says %q, writes %q", name, p.Line, have, want))
			switch {
			case from >= 0 && want == "":
				edits = append(edits, edit{from, to, ""})
			case from >= 0:
				edits = append(edits, edit{from, to, "defer wrote(" + want + ")"})
			default:
				at := fset.Position(body.Lbrace).Offset + 1
				edits = append(edits, edit{at, at, "defer wrote(" + want + ");"})
			}
		}
		for _, pos := range regionsIn[name] {
			c := regionCalls[pos]
			want := st.expr(follows[pos])
			switch m := follows[pos]; {
			case m == all:
				want = "allParts"
			case m == 0:
				want = "0"
			case bits.OnesCount32(m) > len(st.parts)/2: // what it does not follow, the shorter
				if out := all &^ m; bits.OnesCount32(out) == 1 {
					want = "allParts &^ " + st.expr(out)
				} else {
					want = "allParts &^ (" + st.expr(out) + ")"
				}
			}
			from, to := fset.Position(c.Args[0].Pos()).Offset, fset.Position(c.Args[0].End()).Offset
			have := string(src[from:to])
			if strings.ReplaceAll(have, " ", "") == strings.ReplaceAll(want, " ", "") {
				continue
			}
			wrong = append(wrong, fmt.Sprintf("%s:%d: the region follows %q, its view reads %q", name, fset.Position(pos).Line, have, want))
			edits = append(edits, edit{from, to, want})
		}
		if len(edits) == 0 || *check {
			continue
		}
		sort.Slice(edits, func(i, j int) bool { return edits[i].from > edits[j].from })
		out := slices.Clone(src)
		for _, e := range edits {
			out = append(out[:e.from], append([]byte(e.text), out[e.to:]...)...)
		}
		out, err = format.Source(out)
		if err != nil {
			fail(fmt.Errorf("%s: %v", name, err))
		}
		if !bytes.Equal(out, src) {
			if err := os.WriteFile(name, out, 0o644); err != nil {
				fail(err)
			}
			changed++
		}
	}
	for pos, ptr := range noAt {
		p := fset.Position(pos)
		wrong = append(wrong, fmt.Sprintf("%s:%d:%d: writes through a pointer and does not say where: defer wroteAt(%s)", p.Filename, p.Line, p.Column, ptr))
	}
	for pos, v := range methodValues {
		p := fset.Position(pos)
		wrong = append(wrong, fmt.Sprintf("%s:%d:%d: %s writes the state where it is called: give it in a function literal", p.Filename, p.Line, p.Column, v))
	}
	sort.Strings(wrong)
	if *check {
		if len(wrong) > 0 {
			for _, w := range wrong {
				fmt.Println(w)
			}
			fmt.Printf("%d functions do not say what they write: go run ./tools/declwrites, and wroteAt by hand\n", len(wrong))
			os.Exit(1)
		}
		return
	}
	fmt.Printf("%d functions said anew, in %d files\n", len(wrong), changed)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "declwrites:", err)
	os.Exit(2)
}

// declared is what body's first line says it writes, and where that line
// is (-1 when there is none).
func declared(fset *token.FileSet, body *ast.BlockStmt) (string, int, int) {
	if len(body.List) == 0 {
		return "", -1, -1
	}
	d, ok := body.List[0].(*ast.DeferStmt)
	if !ok {
		return "", -1, -1
	}
	id, ok := d.Call.Fun.(*ast.Ident)
	if !ok || id.Name != "wrote" || len(d.Call.Args) != 1 {
		return "", -1, -1
	}
	var parts []string
	var flat func(e ast.Expr)
	flat = func(e ast.Expr) {
		switch e := e.(type) {
		case *ast.BinaryExpr:
			flat(e.X)
			flat(e.Y)
		case *ast.Ident:
			parts = append(parts, e.Name)
		}
	}
	flat(d.Call.Args[0])
	from, to := fset.Position(d.Pos()).Offset, fset.Position(d.End()).Offset
	return strings.Join(parts, " | "), from, to
}

// stateInfo is what state.go and statemark.go say of the state.
type stateInfo struct {
	app      *types.Named
	parts    []string          // the parts' names, by their bit
	field    map[string]uint32 // the app's fields' parts
	hot      map[string]bool
	globals  map[types.Object]uint32 // inViews's maps
	typeOf   []typePart              // what is reached from the fields, and of which parts
	element  types.Type
	heavy    []types.Type
	pkgScope *types.Scope
}

type typePart struct {
	t     types.Type
	parts uint32
}

func (s *stateInfo) expr(m uint32) string {
	var out []string
	for b, n := range s.parts {
		if m&(1<<b) != 0 {
			out = append(out, n)
		}
	}
	return strings.Join(out, " | ")
}

// readState reads the parts from state.go's partFields and the hot
// fields from statemark.go's hotFields, and works out the types their
// prints reach.
func readState(pkg *types.Package, files []*ast.File, info *types.Info) *stateInfo {
	s := &stateInfo{field: map[string]uint32{}, hot: map[string]bool{}, globals: map[types.Object]uint32{}, pkgScope: pkg.Scope()}
	s.app = pkg.Scope().Lookup("app").Type().(*types.Named)
	bit := map[string]int{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			vs, ok := n.(*ast.ValueSpec)
			if !ok || len(vs.Names) == 0 || len(vs.Values) == 0 {
				return true
			}
			switch vs.Names[0].Name {
			case "partFields":
				for _, el := range vs.Values[0].(*ast.CompositeLit).Elts {
					kv := el.(*ast.KeyValueExpr)
					name := kv.Key.(*ast.Ident).Name
					c := pkg.Scope().Lookup(name).(*types.Const)
					v, _ := strconv.ParseUint(c.Val().ExactString(), 10, 64)
					b := 0
					for v > 1 {
						v >>= 1
						b++
					}
					bit[name] = b
					for len(s.parts) <= b {
						s.parts = append(s.parts, "")
					}
					s.parts[b] = name
					words, _ := strconv.Unquote(kv.Value.(*ast.BasicLit).Value)
					for _, w := range strings.Fields(words) {
						if name == "inViews" {
							s.globals[pkg.Scope().Lookup(w)] = 1 << b
						} else {
							s.field[w] = 1 << b
						}
					}
				}
			case "heavy": // the types the prints do not go into: reflect.TypeFor[T]()
				for _, el := range vs.Values[0].(*ast.CompositeLit).Elts {
					call := el.(*ast.KeyValueExpr).Key.(*ast.CallExpr)
					t := info.Types[call.Fun.(*ast.IndexExpr).Index].Type
					if !types.Identical(t, s.app) { // another app (main) is followed by itself
						s.heavy = append(s.heavy, t)
					}
				}
			case "hotFields":
				for _, el := range vs.Values[0].(*ast.CompositeLit).Elts {
					kv := el.(*ast.KeyValueExpr)
					name, _ := strconv.Unquote(kv.Key.(*ast.BasicLit).Value)
					s.hot[name] = true
				}
			}
			return true
		})
	}
	for _, n := range s.parts {
		if n == "" {
			fail(fmt.Errorf("a part without a name"))
		}
	}
	// The element's type.
	s.element = importedPkg(pkg, "github.com/egoist/mygo/ui").Scope().Lookup("Element").Type()
	// What each field's print reaches, as printValue goes: two steps in.
	st := s.app.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		p := s.field[f.Name()]
		if p == 0 {
			continue
		}
		s.reach(f.Type(), 2, p, pkg, map[string]int{})
	}
	for obj, p := range s.globals {
		s.reach(obj.Type(), 2, p, pkg, map[string]int{})
	}
	return s
}

// bare tells that t is a word, a number, a flag, or the standard
// library's (a time): what a pointer to is a field's bound (wroteAt).
func bare(t types.Type) bool {
	if _, ok := t.(*types.TypeParam); ok {
		return true // anything's: bind's
	}
	if _, ok := t.Underlying().(*types.Basic); ok {
		return true
	}
	if n, ok := t.(*types.Named); ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() != "main" && !strings.Contains(n.Obj().Pkg().Path(), ".") {
		return true
	}
	return false
}

func importedPkg(pkg *types.Package, path string) *types.Package {
	for _, p := range pkg.Imports() {
		if p.Path() == path {
			return p
		}
	}
	fail(fmt.Errorf("%s not imported", path))
	return nil
}

func (s *stateInfo) isHeavy(t types.Type) bool {
	for _, h := range s.heavy {
		if types.Identical(t, h) {
			return true
		}
	}
	return false
}

// reach notes that t, reached by a print with depth steps left, is of
// the parts p, and goes on into what the print goes into.
func (s *stateInfo) reach(t types.Type, depth int, p uint32, pkg *types.Package, seen map[string]int) {
	if s.isHeavy(t) || types.Identical(t, s.app) { // another app's (main) is its own
		return
	}
	key := types.TypeString(t, nil)
	if d, ok := seen[key]; ok && d >= depth {
		return
	}
	seen[key] = depth
	s.note(t, p)
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		if depth > 0 {
			s.reach(u.Elem(), depth-1, p, pkg, seen)
		}
	case *types.Map:
		if depth > 0 {
			s.reach(u.Elem(), depth-1, p, pkg, seen)
		}
	case *types.Struct:
		for i := range u.NumFields() {
			s.reach(u.Field(i).Type(), depth, p, pkg, seen)
		}
	case *types.Array:
		s.reach(u.Elem(), depth, p, pkg, seen)
	case *types.Interface:
		if depth > 0 { // what of the app's own is put in it
			for _, n := range pkg.Scope().Names() {
				tn, ok := pkg.Scope().Lookup(n).(*types.TypeName)
				if !ok || tn.IsAlias() {
					continue
				}
				for _, c := range []types.Type{tn.Type(), types.NewPointer(tn.Type())} {
					if _, isIface := tn.Type().Underlying().(*types.Interface); !isIface && types.Implements(c, u) {
						s.reach(c, depth-1, p, pkg, seen)
					}
				}
			}
		}
	}
}

func (s *stateInfo) note(t types.Type, p uint32) {
	for i := range s.typeOf {
		if types.Identical(s.typeOf[i].t, t) {
			s.typeOf[i].parts |= p
			return
		}
	}
	s.typeOf = append(s.typeOf, typePart{t, p})
}

// partsOfType are the parts in whose prints what is of t is. A word, a
// number or a flag written through a pointer is a field's bound to what
// shows it (bound, switchRow), which says the field it is (wroteAt).
func (s *stateInfo) partsOfType(t types.Type) uint32 {
	if bare(t) {
		return 0
	}
	for _, tp := range s.typeOf {
		if types.Identical(tp.t, t) {
			return tp.parts
		}
	}
	return 0
}

type walker struct {
	fresh map[types.Object]bool // the variables made new where they are declared
	// throughPtr is whether the body being looked at writes a word, a
	// number, a flag or a time through a pointer: a field bound, which it
	// says by its address (wroteAt).
	throughPtr string
	alias      map[types.Object]uint32 // those declared as what of the state's they point to
	info       *types.Info
	pkg        *types.Package
	st         *stateInfo
	fset       *token.FileSet
	unplaced   map[string]bool
	noAt       map[token.Pos]string // the bodies that write through a pointer and do not say where (wroteAt), and the pointer
	// methodValues are the methods that write the state given as values.
	methodValues map[token.Pos]string
}

// body works out what body writes, its function literals each by itself.
func (w *walker) body(body *ast.BlockStmt, writes map[token.Pos]uint32, bodies map[token.Pos]*ast.BlockStmt) {
	var m uint32
	called := map[*ast.SelectorExpr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if sx, ok := c.Fun.(*ast.SelectorExpr); ok {
				called[sx] = true
			}
		}
		return true
	})
	wasPtr := w.throughPtr
	w.throughPtr = ""
	says := false
	defer func() {
		if w.throughPtr != "" && !says {
			w.noAt[body.Lbrace] = w.throughPtr
		}
		w.throughPtr = wasPtr
	}()
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			ptr := w.throughPtr
			w.body(n.Body, writes, bodies)
			w.throughPtr = ptr
			return false
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				if len(n.Lhs) == len(n.Rhs) {
					for i, l := range n.Lhs {
						if id, ok := l.(*ast.Ident); ok {
							w.declare(w.info.Defs[id], n.Rhs[i])
						}
					}
				}
				return true
			}
			for _, l := range n.Lhs {
				m |= w.target(l)
			}
		case *ast.ValueSpec:
			for i, id := range n.Names {
				switch {
				case len(n.Values) == 0:
					if o := w.info.Defs[id]; o != nil {
						w.fresh[o] = true
					}
				case i < len(n.Values) && len(n.Values) == len(n.Names):
					w.declare(w.info.Defs[id], n.Values[i])
				}
			}
		case *ast.IncDecStmt:
			m |= w.target(n.X)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				m |= w.target(n.X)
			}
		case *ast.SelectorExpr:
			// A method of the state's that writes, given as a value: it
			// writes where it is called, which says nothing (a.plat.SetClipKey
			// as a field's func). Put in a function literal, it says it.
			if sel := w.info.Selections[n]; sel != nil && sel.Kind() == types.MethodVal && !called[n] {
				if w.method(n, sel) != 0 {
					w.methodValues[n.Pos()] = types.ExprString(n)
				}
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "wroteAt" {
				says = true
			}
			m |= w.call(n)
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				if id, ok := n.Value.(*ast.Ident); ok {
					was := w.throughPtr
					m, via := w.reached(n.X)
					w.throughPtr = was
					if via {
						if o := w.info.Defs[id]; o != nil {
							w.alias[o] = m
						}
					}
				}
			}
			if n.Tok == token.ASSIGN {
				if n.Key != nil {
					m |= w.target(n.Key)
				}
				if n.Value != nil {
					m |= w.target(n.Value)
				}
			}
		}
		return true
	})
	writes[body.Lbrace] |= m
	bodies[body.Lbrace] = body
}

// declare notes what the variable o is declared as: something new, or
// what it points to of the state's.
func (w *walker) declare(o types.Object, e ast.Expr) {
	if o == nil {
		return
	}
	if isFresh(e) || w.stdCall(e) {
		w.fresh[o] = true
		return
	}
	was := w.throughPtr // what is read here is not written
	defer func() { w.throughPtr = was }()
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		if m, via := w.reached(u.X); via {
			w.alias[o] = m
		}
		return
	}
	if m, via := w.reached(e); via {
		w.alias[o] = m
	}
}

// isFresh tells that e makes something new: make, a composite literal.
func isFresh(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.CompositeLit:
		return true
	case *ast.UnaryExpr:
		_, ok := e.X.(*ast.CompositeLit)
		return ok && e.Op == token.AND
	case *ast.CallExpr:
		id, ok := e.Fun.(*ast.Ident)
		return ok && (id.Name == "make" || id.Name == "new")
	}
	return false
}

// stdCall tells that e is a call of the standard library's, which gives
// nothing of the state's (flag.String).
func (w *walker) stdCall(e ast.Expr) bool {
	c, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	var id *ast.Ident
	switch f := c.Fun.(type) {
	case *ast.SelectorExpr:
		id = f.Sel
	case *ast.Ident:
		id = f
	default:
		return false
	}
	fn, ok := w.info.Uses[id].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg() != w.pkg && !strings.Contains(fn.Pkg().Path(), ".")
}

func (w *walker) typeOf(e ast.Expr) types.Type {
	if tv, ok := w.info.Types[e]; ok {
		return tv.Type
	}
	if id, ok := e.(*ast.Ident); ok {
		if o := w.info.Uses[id]; o != nil {
			return o.Type()
		}
	}
	return nil
}

// target is what writing e writes of the state.
func (w *walker) target(e ast.Expr) uint32 {
	m, _ := w.reached(e)
	return m
}

// reached is what of the state e is in: the parts, and whether it is
// reached from the state itself (a field of the app's, a view's map) and
// not only by its type.
func (w *walker) reached(e ast.Expr) (uint32, bool) {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return w.reached(x.X)
	case *ast.Ident:
		o := w.info.Uses[x]
		if o == nil {
			return 0, false
		}
		if v, ok := o.(*types.Var); ok && v.Parent() == w.pkg.Scope() {
			return w.st.globals[o], true // the package's: a view's map, or the bridge's own
		}
		if w.fresh[o] {
			return 0, true // made here (make, {…}): no state's
		}
		if m, ok := w.alias[o]; ok {
			return m, true // declared as what it points to of the state's
		}
		return 0, false // a variable of the function's: written is no state written
	case *ast.SelectorExpr:
		sel := w.info.Selections[x]
		if sel == nil || sel.Kind() != types.FieldVal {
			return 0, false // a package's variable, or a method
		}
		recv := sel.Recv()
		ptr := false
		if p, ok := recv.Underlying().(*types.Pointer); ok {
			recv, ptr = p.Elem(), true
		}
		if w.st.isHeavy(recv) {
			return 0, true // in the map's tree, which no print goes into
		}
		if len(sel.Index()) == 1 && types.Identical(recv, w.st.app) {
			name := x.Sel.Name
			ft := w.typeOf(x)
			if w.st.hot[name] || (ft != nil && types.Identical(ft, w.st.element)) {
				return 0, true
			}
			p, ok := w.st.field[name]
			if !ok {
				w.unplaced[w.pos(x)+" field "+name+" of no part"] = true
			}
			return p, true
		}
		inner, viaState := w.reached(x.X)
		if viaState {
			if ptr { // what it points to may be another part's too (memo holding the library)
				inner |= w.st.partsOfType(recv)
			}
			return inner, true
		}
		// An embedded field reached through others: the selection's path.
		if ptr || len(sel.Index()) > 1 {
			if p := w.st.partsOfType(recv); p != 0 {
				return p, false
			}
			if ptr {
				w.noteUnplaced(x, recv)
			}
		}
		return inner, false
	case *ast.IndexExpr:
		t := w.typeOf(x.X)
		inner, viaState := w.reached(x.X)
		if viaState || inner != 0 || t == nil {
			return inner, viaState
		}
		switch u := t.Underlying().(type) {
		case *types.Map, *types.Slice:
			if _, named := t.(*types.Named); named { // a map of no name given: of no state's but by a field (aliases)
				if p := w.st.partsOfType(t); p != 0 {
					return p, false
				}
			}
			if _, isMap := u.(*types.Map); isMap {
				w.noteUnplaced(x, t)
			}
		case *types.Pointer: // to an array
			if p := w.st.partsOfType(u.Elem()); p != 0 {
				return p, false
			}
		}
		return inner, false
	case *ast.StarExpr:
		inner, viaState := w.reached(x.X)
		if viaState {
			if t := w.typeOf(x.X); t != nil {
				if p, ok := t.Underlying().(*types.Pointer); ok {
					inner |= w.st.partsOfType(p.Elem()) // another part's too, maybe
				}
			}
			return inner, true
		}
		if t := w.typeOf(x.X); t != nil {
			if p, ok := t.Underlying().(*types.Pointer); ok {
				if w.st.isHeavy(p.Elem()) {
					return 0, true
				}
				if m := w.st.partsOfType(p.Elem()); m != 0 {
					return m, false
				}
				if bare(p.Elem()) && w.throughPtr == "" {
					w.throughPtr = types.ExprString(x.X)
				}
				w.noteUnplaced(x, p.Elem())
			}
		}
		return inner, false
	case *ast.CallExpr:
		// What a call gives: by its type, if it points into the state.
		t := w.typeOf(x)
		if t == nil {
			return 0, false
		}
		if p, ok := t.Underlying().(*types.Pointer); ok {
			if w.st.isHeavy(p.Elem()) {
				return 0, true
			}
			return w.st.partsOfType(p.Elem()), false
		}
		return w.st.partsOfType(t), false
	}
	return 0, false
}

// call is what a call writes of the state, besides what the function
// called says itself: delete and clear, and a method of another
// package's called on the state with a pointer, or through an interface.
func (w *walker) call(c *ast.CallExpr) uint32 {
	if id, ok := c.Fun.(*ast.Ident); ok {
		if b, ok := w.info.Uses[id].(*types.Builtin); ok && (b.Name() == "delete" || b.Name() == "clear") && len(c.Args) > 0 {
			return w.target(c.Args[0])
		}
		return 0
	}
	sx, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return 0
	}
	sel := w.info.Selections[sx]
	if sel == nil || sel.Kind() != types.MethodVal {
		// A function of another package's given what is of the state's,
		// a map or what points into it: maps.Copy, json.Unmarshal.
		if fn, ok := w.info.Uses[sx.Sel].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg() != w.pkg {
			var m uint32
			for _, a := range c.Args {
				if t := w.typeOf(a); t != nil {
					switch t.Underlying().(type) {
					case *types.Map:
						m |= w.target(a)
					}
				}
			}
			return m
		}
		return 0
	}
	return w.method(sx, sel)
}

// method is what calling the method sx may write of the state: one of
// another package's with a pointer, or through an interface.
func (w *walker) method(sx *ast.SelectorExpr, sel *types.Selection) uint32 {
	fn := sel.Obj().(*types.Func)
	if fn.Pkg() == nil {
		return 0 // error's Error
	}
	rt := sel.Recv()
	_, iface := rt.Underlying().(*types.Interface)
	if fn.Pkg() == w.pkg && !iface {
		return 0 // the app's own method: it says what it writes
	}
	if iface { // what is behind it may be anything's, a test's too (fakePlatform)
		m, _ := w.reached(sx.X)
		return m
	}
	sig := fn.Type().(*types.Signature)
	_, ptrRecv := sig.Recv().Type().(*types.Pointer)
	_, mapRecv := rt.Underlying().(*types.Map)
	if !iface && !ptrRecv && !mapRecv {
		return 0
	}
	if isPure(fn) {
		return 0
	}
	t := rt
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	if w.st.isHeavy(t) {
		return 0 // the map's tree, which no print goes into
	}
	m, _ := w.reached(sx.X)
	return m | w.st.partsOfType(t) | w.st.partsOfType(rt) // what it points to may be another part's too
}

// isPure tells, of a method of another package's, that it changes nothing
// of what it is called on: what it reads of it, or the time's.
func isPure(fn *types.Func) bool {
	pkg := fn.Pkg().Path()
	switch {
	case pkg == "time", pkg == "strings" && fn.Name() == "String", pkg == "bytes" && fn.Name() == "String":
		return true
	case pkg == "sync" || pkg == "sync/atomic", pkg == "context":
		return true // a lock taken, a count: no print reads them
	case strings.HasPrefix(pkg, "github.com/egoist/mygo/ui"): // what the views hold: signals, scrolls, elements, rich texts
		return true
	}
	return false
}

func (w *walker) pos(n ast.Node) string {
	p := w.fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", filepath.Base(p.Filename), p.Line)
}

func (w *walker) noteUnplaced(n ast.Node, t types.Type) {
	if !*verbose {
		return
	}
	if b, ok := t.Underlying().(*types.Basic); ok && b.Kind() == types.String {
		return
	}
	w.unplaced[w.pos(n)+" "+types.TypeString(t, types.RelativeTo(w.pkg))] = true
}
