package jinja

import (
	"sort"
	"strconv"
)

// itoa64 formats an int64 the way str does for ints.
func itoa64(i int64) string { return strconv.FormatInt(i, 10) }

// Load instruction kinds, like idtracking.
const (
	varLoadParameter = "param"
	varLoadResolve   = "resolve"
	varLoadAlias     = "alias"
	varLoadUndefined = "undefined"
)

// refKey identifies a local slot: the original names them l_{level}_{name}.
type refKey struct {
	key   string
	level int
}

// loadInstr describes a frame entry load.
type loadInstr struct {
	action string
	name   string // for resolve
	alias  refKey // for alias
}

// Symbols mirrors jinja2.idtracking.Symbols.
type Symbols struct {
	level  int
	parent *Symbols
	refs   map[string]refKey
	loads  map[string]loadInstr
	stores map[string]bool
}

func newSymbols(parent *Symbols, level int) *Symbols {
	if level < 0 {
		if parent == nil {
			level = 0
		} else {
			level = parent.level + 1
		}
	}
	return &Symbols{
		level:  level,
		parent: parent,
		refs:   map[string]refKey{},
		loads:  map[string]loadInstr{},
		stores: map[string]bool{},
	}
}

func refName(level int, name string) string {
	return "l_" + itoa(level) + "_" + name
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(b[pos:])
}

func (s *Symbols) defineRef(name string, load *loadInstr) refKey {
	key := refKey{key: refName(s.level, name), level: s.level}
	s.refs[name] = key
	if load != nil {
		s.loads[key.key] = *load
	}
	return key
}

// findLoad mirrors Symbols.find_load.
func (s *Symbols) findLoad(target refKey) (loadInstr, bool) {
	if l, ok := s.loads[target.key]; ok {
		return l, true
	}
	if s.parent != nil {
		return s.parent.findLoad(target)
	}
	return loadInstr{}, false
}

// findRef mirrors Symbols.find_ref.
func (s *Symbols) findRef(name string) (refKey, bool) {
	if r, ok := s.refs[name]; ok {
		return r, true
	}
	if s.parent != nil {
		return s.parent.findRef(name)
	}
	return refKey{}, false
}

// ref mirrors Symbols.ref.
func (s *Symbols) ref(name string) refKey {
	r, ok := s.findRef(name)
	if !ok {
		// The original raises an AssertionError here; reaching it is an
		// engine bug.  A fresh slot keeps rendering going.
		return refKey{key: refName(s.level, name), level: s.level}
	}
	return r
}

// copy mirrors Symbols.copy.
func (s *Symbols) copy() *Symbols {
	rv := &Symbols{level: s.level, parent: s.parent}
	rv.refs = make(map[string]refKey, len(s.refs))
	for k, v := range s.refs {
		rv.refs[k] = v
	}
	rv.loads = make(map[string]loadInstr, len(s.loads))
	for k, v := range s.loads {
		rv.loads[k] = v
	}
	rv.stores = make(map[string]bool, len(s.stores))
	for k, v := range s.stores {
		rv.stores[k] = v
	}
	return rv
}

// store mirrors Symbols.store.
func (s *Symbols) store(name string) {
	s.stores[name] = true
	if _, ok := s.refs[name]; !ok {
		if s.parent != nil {
			if outer, ok := s.parent.findRef(name); ok {
				s.defineRef(name, &loadInstr{action: varLoadAlias, alias: outer})
				return
			}
		}
		s.defineRef(name, &loadInstr{action: varLoadUndefined})
	}
}

// declareParameter mirrors Symbols.declare_parameter.
func (s *Symbols) declareParameter(name string) refKey {
	s.stores[name] = true
	return s.defineRef(name, &loadInstr{action: varLoadParameter})
}

// load mirrors Symbols.load.
func (s *Symbols) load(name string) {
	if _, ok := s.findRef(name); !ok {
		s.defineRef(name, &loadInstr{action: varLoadResolve, name: name})
	}
}

// branchUpdate mirrors Symbols.branch_update.
func (s *Symbols) branchUpdate(branches []*Symbols) {
	newStores := map[string]bool{}
	for _, b := range branches {
		for name := range b.stores {
			newStores[name] = true
		}
	}
	for name := range s.stores {
		delete(newStores, name)
	}
	for _, b := range branches {
		for k, v := range b.refs {
			s.refs[k] = v
		}
		for k, v := range b.loads {
			s.loads[k] = v
		}
		for k, v := range b.stores {
			s.stores[k] = v
		}
	}
	for _, name := range sortedNames(newStores) {
		target, ok := s.findRef(name)
		if !ok {
			continue
		}
		if s.parent != nil {
			if outer, ok := s.parent.findRef(name); ok {
				s.loads[target.key] = loadInstr{action: varLoadAlias, alias: outer}
				continue
			}
		}
		s.loads[target.key] = loadInstr{action: varLoadResolve, name: name}
	}
}

func sortedNames(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// dumpStores mirrors Symbols.dump_stores.
func (s *Symbols) dumpStores() map[string]refKey {
	rv := map[string]refKey{}
	for node := s; node != nil; node = node.parent {
		for _, name := range sortedNames(node.stores) {
			if _, ok := rv[name]; !ok {
				if r, ok := s.findRef(name); ok {
					rv[name] = r
				}
			}
		}
	}
	return rv
}

// dumpParamTargets mirrors Symbols.dump_param_targets.
func (s *Symbols) dumpParamTargets() map[string]bool {
	rv := map[string]bool{}
	for target, l := range s.loads {
		if l.action == varLoadParameter {
			rv[target] = true
		}
	}
	return rv
}

// findSymbols mirrors idtracking.find_symbols.
func findSymbols(nodes []Node, parent *Symbols) *Symbols {
	level := -1
	if parent != nil {
		level = parent.level + 1
	}
	sym := newSymbols(parent, level)
	v := &frameSymbolVisitor{symbols: sym}
	for _, n := range nodes {
		v.visit(n, false)
	}
	return sym
}

// analyzeNode mirrors Symbols.analyze_node.
func (s *Symbols) analyzeNode(node Node, forBranch string) {
	v := &rootVisitor{sym: &frameSymbolVisitor{symbols: s}}
	v.visit(node, forBranch)
}

// rootVisitor mirrors idtracking.RootVisitor.
type rootVisitor struct {
	sym *frameSymbolVisitor
}

func (r *rootVisitor) visit(node Node, forBranch string) {
	switch x := node.(type) {
	case *TemplateNode, *Block, *Macro, *FilterBlock, *Scope, *If, *ScopedEvalContextModifier:
		for _, child := range childNodes(node) {
			r.sym.visit(child, false)
		}
	case *AssignBlock:
		for _, child := range x.body {
			r.sym.visit(child, false)
		}
	case *CallBlock:
		for _, child := range childNodesExclude(node, "call") {
			r.sym.visit(child, false)
		}
	case *OverlayScope:
		for _, child := range x.body {
			r.sym.visit(child, false)
		}
	case *For:
		switch forBranch {
		case "body":
			r.sym.visit(x.target, true)
			for _, item := range x.body {
				r.sym.visit(item, false)
			}
		case "else":
			for _, item := range x.elseBody {
				r.sym.visit(item, false)
			}
		case "test":
			r.sym.visit(x.target, true)
			if x.test != nil {
				r.sym.visit(x.test, false)
			}
		}
	case *With:
		for _, target := range x.targets {
			r.sym.visit(target, false)
		}
		for _, child := range x.body {
			r.sym.visit(child, false)
		}
	}
}

// frameSymbolVisitor mirrors idtracking.FrameSymbolVisitor.
type frameSymbolVisitor struct {
	symbols *Symbols
}

func (v *frameSymbolVisitor) visit(node Node, storeAsParam bool) {
	switch x := node.(type) {
	case *Name:
		if storeAsParam || x.ctx == "param" {
			v.symbols.declareParameter(x.name)
		} else if x.ctx == "store" {
			v.symbols.store(x.name)
		} else if x.ctx == "load" {
			v.symbols.load(x.name)
		}
	case *NSRef:
		v.symbols.load(x.name)
	case *If:
		v.visit(x.test, storeAsParam)
		original := v.symbols
		bodySymbols := original.copy()
		v.symbols = bodySymbols
		for _, sub := range x.body {
			v.visit(sub, storeAsParam)
		}
		v.symbols = original
		elifSymbols := original.copy()
		v.symbols = elifSymbols
		for _, sub := range x.elifs {
			v.visit(sub, storeAsParam)
		}
		v.symbols = original
		elseSymbols := original.copy()
		v.symbols = elseSymbols
		for _, sub := range x.elseBody {
			v.visit(sub, storeAsParam)
		}
		v.symbols = original
		v.symbols.branchUpdate([]*Symbols{bodySymbols, elifSymbols, elseSymbols})
	case *Macro:
		v.symbols.store(x.name)
	case *Import:
		for _, child := range childNodes(node) {
			v.visit(child, storeAsParam)
		}
		v.symbols.store(x.target)
	case *FromImport:
		for _, child := range childNodes(node) {
			v.visit(child, storeAsParam)
		}
		for _, name := range x.names {
			alias := name.alias
			if alias == "" {
				alias = name.name
			}
			v.symbols.store(alias)
		}
	case *Assign:
		v.visit(x.value, storeAsParam)
		v.visit(x.target, storeAsParam)
	case *For:
		v.visit(x.iter, storeAsParam)
	case *CallBlock:
		v.visit(x.call, storeAsParam)
	case *FilterBlock:
		v.visit(x.filter, storeAsParam)
	case *With:
		for _, value := range x.values {
			v.visit(value, storeAsParam)
		}
	case *AssignBlock:
		v.visit(x.target, storeAsParam)
	case *Scope, *Block, *OverlayScope:
		// stop visiting at scopes
	default:
		for _, child := range childNodes(node) {
			v.visit(child, storeAsParam)
		}
	}
}

// findUndeclared mirrors compiler.find_undeclared.
func findUndeclared(nodes []Node, names []string) map[string]bool {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	undeclared := map[string]bool{}
	v := &undeclaredNameVisitor{names: want, undeclared: undeclared}
	for _, n := range nodes {
		if v.visit(n) {
			break
		}
	}
	return undeclared
}

func sameKeySet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

type undeclaredNameVisitor struct {
	names      map[string]bool
	undeclared map[string]bool
}

// visit returns true when the search should stop.
func (v *undeclaredNameVisitor) visit(node Node) bool {
	switch x := node.(type) {
	case *Name:
		if x.ctx == "load" && v.names[x.name] {
			v.undeclared[x.name] = true
			if sameKeySet(v.undeclared, v.names) {
				return true
			}
		} else {
			delete(v.names, x.name)
		}
		return false
	case *Block:
		return false
	}
	for _, child := range childNodes(node) {
		if v.visit(child) {
			return true
		}
	}
	return false
}

// findAll mirrors Node.find_all.
func findAll(node Node, want func(Node) bool) []Node {
	var out []Node
	if want(node) {
		out = append(out, node)
	}
	for _, child := range childNodes(node) {
		out = append(out, findAll(child, want)...)
	}
	return out
}

// findNode mirrors Node.find.
func findNode(node Node, want func(Node) bool) Node {
	if want(node) {
		return node
	}
	for _, child := range childNodes(node) {
		if found := findNode(child, want); found != nil {
			return found
		}
	}
	return nil
}
