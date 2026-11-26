package jinja

import "sort"

const (
	varLoadParameter = "param"
	varLoadResolve   = "resolve"
	varLoadAlias     = "alias"
	varLoadUndefined = "undefined"
)

type loadInstr struct {
	action string
	param  string
}

type symbols struct {
	level  int
	parent *symbols
	refs   map[string]string
	loads  map[string]loadInstr
	stores map[string]bool
}

func newSymbols(parent *symbols, level int, hasLevel bool) *symbols {
	l := level
	if !hasLevel {
		if parent == nil {
			l = 0
		} else {
			l = parent.level + 1
		}
	}
	return &symbols{level: l, parent: parent, refs: map[string]string{},
		loads: map[string]loadInstr{}, stores: map[string]bool{}}
}

func (s *symbols) defineRef(name string, load *loadInstr) string {
	ident := "l_" + itoa(s.level) + "_" + name
	s.refs[name] = ident
	if load != nil {
		s.loads[ident] = *load
	}
	return ident
}

func (s *symbols) findLoad(target string) (loadInstr, bool) {
	if l, ok := s.loads[target]; ok {
		return l, true
	}
	if s.parent != nil {
		return s.parent.findLoad(target)
	}
	return loadInstr{}, false
}

func (s *symbols) findRef(name string) (string, bool) {
	if r, ok := s.refs[name]; ok {
		return r, true
	}
	if s.parent != nil {
		return s.parent.findRef(name)
	}
	return "", false
}

func (s *symbols) ref(name string) string {
	r, _ := s.findRef(name)
	return r
}

func (s *symbols) store(name string) {
	s.stores[name] = true
	if _, ok := s.refs[name]; ok {
		return
	}
	if s.parent != nil {
		if outer, ok := s.parent.findRef(name); ok {
			s.defineRef(name, &loadInstr{varLoadAlias, outer})
			return
		}
	}
	s.defineRef(name, &loadInstr{varLoadUndefined, ""})
}

func (s *symbols) declareParameter(name string) string {
	s.stores[name] = true
	return s.defineRef(name, &loadInstr{varLoadParameter, ""})
}

func (s *symbols) load(name string) {
	if _, ok := s.findRef(name); !ok {
		s.defineRef(name, &loadInstr{varLoadResolve, name})
	}
}

func (s *symbols) copy() *symbols {
	n := &symbols{level: s.level, parent: s.parent, refs: map[string]string{},
		loads: map[string]loadInstr{}, stores: map[string]bool{}}
	for k, v := range s.refs {
		n.refs[k] = v
	}
	for k, v := range s.loads {
		n.loads[k] = v
	}
	for k := range s.stores {
		n.stores[k] = true
	}
	return n
}

func (s *symbols) branchUpdate(branches []*symbols) {
	stores := map[string]bool{}
	for _, b := range branches {
		for name := range b.stores {
			stores[name] = true
		}
	}
	for name := range s.stores {
		delete(stores, name)
	}
	for _, b := range branches {
		for k, v := range b.refs {
			s.refs[k] = v
		}
		for k, v := range b.loads {
			s.loads[k] = v
		}
		for k := range b.stores {
			s.stores[k] = true
		}
	}
	for _, name := range sortedNames(stores) {
		target, ok := s.findRef(name)
		if !ok {
			continue
		}
		if s.parent != nil {
			if outer, ok := s.parent.findRef(name); ok {
				s.loads[target] = loadInstr{varLoadAlias, outer}
				continue
			}
		}
		s.loads[target] = loadInstr{varLoadResolve, name}
	}
}

// dumpStores mirrors Symbols.dump_stores.
func (s *symbols) dumpStores() []struct {
	Name  string
	Ident string
} {
	type entry = struct {
		Name  string
		Ident string
	}
	var out []entry
	seen := map[string]bool{}
	node := s
	for node != nil {
		names := make([]string, 0, len(node.stores))
		for n := range node.stores {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, name := range names {
			if !seen[name] {
				seen[name] = true
				if ident, ok := s.findRef(name); ok {
					out = append(out, entry{name, ident})
				}
			}
		}
		node = node.parent
	}
	return out
}

// analyzeNode is Symbols.analyze_node: the root visitor.
func (s *symbols) analyzeNode(n node, forBranch string) {
	v := &frameSymbolVisitor{symbols: s}
	switch t := n.(type) {
	case *nTemplate, *nBlock, *nMacro, *nFilterBlock, *nScope, *nIf, *nScopedEvalCtxModifier:
		for _, c := range children(n) {
			v.visit(c, false)
		}
		_ = t
	case *nAssignBlock:
		for _, c := range t.body {
			v.visit(c, false)
		}
	case *nCallBlock:
		for _, c := range children(t) {
			if c == node(t.call) {
				continue
			}
			v.visit(c, false)
		}
	case *nOverlayScope:
		for _, c := range t.body {
			v.visit(c, false)
		}
	case *nFor:
		switch forBranch {
		case "body":
			v.visit(t.target, true)
			for _, item := range t.body {
				v.visit(item, false)
			}
		case "else":
			for _, item := range t.elseBody {
				v.visit(item, false)
			}
		case "test":
			v.visit(t.target, true)
			if t.test != nil {
				v.visit(t.test, false)
			}
		}
	case *nWith:
		for _, target := range t.targets {
			v.visit(target, false)
		}
		for _, c := range t.body {
			v.visit(c, false)
		}
	}
}

type frameSymbolVisitor struct {
	symbols *symbols
}

func (v *frameSymbolVisitor) visit(n node, storeAsParam bool) {
	if n == nil {
		return
	}
	switch t := n.(type) {
	case *nName:
		if storeAsParam || t.ctx == "param" {
			v.symbols.declareParameter(t.name)
		} else if t.ctx == "store" {
			v.symbols.store(t.name)
		} else if t.ctx == "load" {
			v.symbols.load(t.name)
		}
	case *nNSRef:
		v.symbols.load(t.name)
	case *nIf:
		v.visit(t.test, storeAsParam)
		original := v.symbols
		inner := func(nodes []node) *symbols {
			rv := original.copy()
			v.symbols = rv
			for _, sub := range nodes {
				v.visit(sub, storeAsParam)
			}
			v.symbols = original
			return rv
		}
		bodySyms := inner(t.body)
		elifNodes := make([]node, 0, len(t.elifs))
		for _, e := range t.elifs {
			elifNodes = append(elifNodes, e)
		}
		elifSyms := inner(elifNodes)
		elseSyms := inner(t.elseBody)
		v.symbols.branchUpdate([]*symbols{bodySyms, elifSyms, elseSyms})
	case *nMacro:
		v.symbols.store(t.name)
	case *nImport:
		v.visit(t.template, storeAsParam)
		v.symbols.store(t.target)
	case *nFromImport:
		v.visit(t.template, storeAsParam)
		for _, name := range t.names {
			v.symbols.store(name.alias)
		}
	case *nAssign:
		v.visit(t.value, storeAsParam)
		v.visit(t.target, storeAsParam)
	case *nFor:
		v.visit(t.iter, storeAsParam)
	case *nCallBlock:
		v.visit(t.call, storeAsParam)
	case *nFilterBlock:
		if t.filter != nil {
			v.visit(t.filter, storeAsParam)
		}
	case *nWith:
		for _, value := range t.values {
			v.visit(value, false)
		}
	case *nAssignBlock:
		v.visit(t.target, storeAsParam)
	case *nScope, *nBlock, *nOverlayScope:
		// stop visiting
	default:
		for _, c := range children(n) {
			v.visit(c, storeAsParam)
		}
	}
}

// findUndeclared mirrors compiler.find_undeclared.
func findUndeclared(nodes []node, names []string) map[string]bool {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	undeclared := map[string]bool{}
	var visit func(n node) bool
	visit = func(n node) bool {
		switch t := n.(type) {
		case *nName:
			if t.ctx == "load" && want[t.name] {
				undeclared[t.name] = true
				if len(undeclared) == len(want) {
					return false
				}
			} else {
				delete(want, t.name)
			}
			return true
		case *nBlock:
			return true // stop visiting blocks
		default:
			for _, c := range children(n) {
				if !visit(c) {
					return false
				}
			}
		}
		return true
	}
	for _, n := range nodes {
		if !visit(n) {
			break
		}
	}
	return undeclared
}
