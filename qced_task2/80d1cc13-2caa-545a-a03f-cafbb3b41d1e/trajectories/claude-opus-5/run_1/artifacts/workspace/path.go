package glom

import (
	"strings"
)

var (
	clsTType = newType("TType", "glom.core", clsObject)
	clsPath  = newType("Path", "glom.core", clsObject)
)

// TExpr is a T, S or A expression: glom's TType. ops is its __ops__ tuple:
// the root (T, S or A) followed by operation and argument pairs, where an
// operation is one of '.', '[', 'P', '(', 'x', 'X', '+', '-', '*', '#', '/',
// '%', ':', '&', '|', '^', '~' and '_'. A Path slice can leave an odd or
// misaligned tuple, which glom only trips over when it is used.
type TExpr struct {
	ops []Value
}

func (t *TExpr) typ() *pyType { return clsTType }

// T, S and A are glom's T (the target), S (the scope) and A (assignment to
// the scope).
var (
	T = newTRoot()
	S = newTRoot()
	A = newTRoot()
)

func newTRoot() *TExpr {
	t := &TExpr{}
	t.ops = []Value{t}
	return t
}

var tStar = tChild(T, "x", None())
var tStarStar = tChild(T, "X", None())

func tChild(parent *TExpr, op string, arg Value) *TExpr {
	if parent.ops[0] == A && op != "." && op != "[" && op != "P" {
		raiseExc(&pyExc{cls: clsBadSpec, args: []Value{str("operation not allowed on A assignment path")}})
	}
	ops := make([]Value, 0, len(parent.ops)+2)
	ops = append(ops, parent.ops...)
	ops = append(ops, str(op), arg)
	return &TExpr{ops: ops}
}

func opOf(v Value) (string, bool) {
	s, ok := v.(*pyStr)
	if !ok {
		return "", false
	}
	return s.s, true
}

func (t *TExpr) stars() int {
	n := 0
	for i := 1; i < len(t.ops); i += 2 {
		if op, ok := opOf(t.ops[i]); ok && (op == "x" || op == "X") {
			n++
		}
	}
	return n
}

func (t *TExpr) reprStr() string {
	return formatT(t.ops[1:], t.ops[0])
}

// ---------------------------------------------------------------- Path

// Path is glom's Path.
type Path struct {
	pathT *TExpr
}

func (p *Path) typ() *pyType { return clsPath }

func newPath(parts ...Value) *Path {
	if len(parts) == 0 {
		return &Path{pathT: T}
	}
	pathT := T
	offset := 0
	if t, ok := parts[0].(*TExpr); ok {
		pathT = t
		offset = 1
	}
	for _, part := range parts[offset:] {
		if p, ok := part.(*Path); ok {
			part = p.pathT
		}
		if t, ok := part.(*TExpr); ok {
			sub := t.ops
			if sub[0] != T {
				raiseExc(valueErr("path segment must be path from T, not %s", pyRepr(sub[0])))
			}
			for i := 1; i < len(sub); i += 2 {
				op, _ := opOf(sub[i])
				pathT = tChild(pathT, op, sub[i+1])
			}
		} else {
			pathT = tChild(pathT, "P", part)
		}
	}
	return &Path{pathT: pathT}
}

var pathCache = map[string]*Path{}

const pathMaxCache = 10000

// pathFromText is Path.from_text.
func pathFromText(text string) *Path {
	if p, ok := pathCache[text]; ok {
		return p
	}
	create := func() *Path {
		segs := strings.Split(text, ".")
		parts := make([]Value, len(segs))
		for i, s := range segs {
			switch s {
			case "*":
				parts[i] = tStar
			case "**":
				parts[i] = tStarStar
			default:
				parts[i] = str(s)
			}
		}
		return newPath(parts...)
	}
	if len(pathCache) > pathMaxCache {
		return create()
	}
	p := create()
	pathCache[text] = p
	return p
}

func (p *Path) glomit(target Value, scope *pyScope) Value {
	return tEval(target, p.pathT, scope)
}

// Len is len(path).
func (p *Path) Len() int { return (len(p.pathT.ops) - 1) / 2 }

func (p *Path) eqOp(other Value) Value {
	switch o := other.(type) {
	case *Path:
		return Bool(seqEq(p.pathT.ops, o.pathT.ops))
	case *TExpr:
		return Bool(seqEq(p.pathT.ops, o.ops))
	}
	return Bool(false)
}

func (p *Path) values() *pyTuple {
	ops := p.pathT.ops
	var out []Value
	for i := 2; i < len(ops); i += 2 {
		out = append(out, ops[i])
	}
	return newTuple(out)
}

func (p *Path) itemsTuple() *pyTuple {
	ops := p.pathT.ops
	var out []Value
	for i := 1; i+1 < len(ops); i += 2 {
		out = append(out, newTuple([]Value{ops[i], ops[i+1]}))
	}
	return newTuple(out)
}

func (p *Path) startsWith(other Value) bool {
	if s, ok := other.(*pyStr); ok {
		other = newPath(s)
	}
	if pp, ok := other.(*Path); ok {
		other = pp.pathT
	}
	t, ok := other.(*TExpr)
	if !ok {
		raiseExc(typeErr("can only check if Path starts with string, Path or T"))
	}
	o := t.ops
	if len(o) > len(p.pathT.ops) {
		return false
	}
	return seqEq(p.pathT.ops[:len(o)], o)
}

func (p *Path) fromT() *Path {
	ops := p.pathT.ops
	if ops[0] == S {
		newOps := make([]Value, 0, len(ops))
		newOps = append(newOps, T)
		newOps = append(newOps, ops[1:]...)
		return newPath(&TExpr{ops: newOps})
	}
	return p
}

// index is path[i] for an integer i.
func (p *Path) index(i int) *Path {
	cur := p.pathT.ops
	var start int
	if i >= 0 {
		start = i*2 + 1
	} else {
		start = i*2 + len(cur)
	}
	if start < 0 || start >= len(cur) {
		raiseExc(newExc(clsIndexError, "Path index "+itoa(i)+" out of range for Path of length "+itoa((len(cur)-1)/2)))
	}
	var stop int
	if i >= 0 {
		stop = (i+1)*2 + 1
	} else {
		stop = (i+1)*2 + len(cur)
	}
	return p.sliceOps(start, stop, 1, true)
}

func (p *Path) sliceRange(startV, stopV, stepV Value) *Path {
	cur := p.pathT.ops
	step := 1
	hasStep := false
	if _, isNone := stepV.(*pyNone); !isNone && stepV != nil {
		step = asIndex(stepV, "slice")
		hasStep = true
	}
	start := 0
	if _, isNone := startV.(*pyNone); !isNone && startV != nil {
		start = asIndex(startV, "slice")
	}
	if start >= 0 {
		start = start*2 + 1
	} else {
		start = start*2 + len(cur)
	}
	stop := -1
	hasStop := false
	if _, isNone := stopV.(*pyNone); !isNone && stopV != nil {
		hasStop = true
		stop = asIndex(stopV, "slice")
		if stop >= 0 {
			stop = stop*2 + 1
		} else {
			stop = stop*2 + len(cur)
		}
	}
	if !hasStep {
		step = 1
	}
	return p.sliceOpsFull(start, stop, hasStop, step)
}

func (p *Path) sliceOps(start, stop, step int, hasStop bool) *Path {
	return p.sliceOpsFull(start, stop, hasStop, step)
}

func (p *Path) sliceOpsFull(start, stop int, hasStop bool, step int) *Path {
	cur := p.pathT.ops
	lo := start
	if lo < 0 {
		lo = 0
	}
	if lo > len(cur) {
		lo = len(cur)
	}
	hi := len(cur)
	if hasStop {
		hi = stop
		if hi < 0 {
			hi = 0
		}
		if hi > len(cur) {
			hi = len(cur)
		}
	}
	var newPathOps []Value
	if hi > lo {
		newPathOps = append(newPathOps, cur[lo:hi]...)
	}
	if step != 1 {
		if step == 0 {
			raiseExc(valueErr("slice step cannot be zero"))
		}
		// zip the ops into pairs, reverse/step them, then flatten
		var pairs [][2]Value
		for i := 0; i+1 < len(newPathOps); i += 2 {
			pairs = append(pairs, [2]Value{newPathOps[i], newPathOps[i+1]})
		}
		var picked [][2]Value
		if step > 0 {
			for i := 0; i < len(pairs); i += step {
				picked = append(picked, pairs[i])
			}
		} else {
			for i := len(pairs) - 1; i >= 0; i += step {
				picked = append(picked, pairs[i])
			}
		}
		newPathOps = nil
		for _, pr := range picked {
			newPathOps = append(newPathOps, pr[0], pr[1])
		}
	}
	ops := make([]Value, 0, len(newPathOps)+1)
	ops = append(ops, cur[0])
	ops = append(ops, newPathOps...)
	return newPath(&TExpr{ops: ops})
}

func (p *Path) reprStr() string {
	return formatPath(p.pathT.ops[1:])
}

func itoa(i int) string {
	return intRepr(bigFromInt(i))
}

// ---------------------------------------------------------------- formatting

func formatPath(tPath []Value) string {
	var pathParts []any
	var curTPath []Value
	i := 0
	for i+1 < len(tPath) {
		op, arg := tPath[i], tPath[i+1]
		i += 2
		if s, ok := opOf(op); ok && s == "P" {
			if len(curTPath) > 0 {
				pathParts = append(pathParts, curTPath)
				curTPath = nil
			}
			pathParts = append(pathParts, arg)
		} else {
			curTPath = append(curTPath, op, arg)
		}
	}
	if len(pathParts) > 0 && len(curTPath) > 0 {
		pathParts = append(pathParts, curTPath)
	}
	if len(pathParts) > 0 || len(curTPath) == 0 {
		parts := make([]string, 0, len(pathParts))
		for _, part := range pathParts {
			if sub, ok := part.([]Value); ok {
				parts = append(parts, formatT(sub, T))
			} else {
				parts = append(parts, pyRepr(part.(Value)))
			}
		}
		return "Path(" + strings.Join(parts, ", ") + ")"
	}
	return formatT(curTPath, T)
}

func formatSlice(x Value) string {
	s, ok := x.(*pySlice)
	if !ok {
		return bbrepr(x)
	}
	fmtv := func(v Value) string {
		if _, isNone := v.(*pyNone); isNone {
			return ""
		}
		return bbrepr(v)
	}
	if _, isNone := s.step.(*pyNone); isNone {
		return fmtv(s.start) + ":" + fmtv(s.stop)
	}
	return fmtv(s.start) + ":" + fmtv(s.stop) + ":" + fmtv(s.step)
}

const arithOps = "+-/%:&|^~_"

func formatT(path []Value, root Value) string {
	rootName := "T"
	switch root {
	case Value(S):
		rootName = "S"
	case Value(A):
		rootName = "A"
	}
	prepr := []string{rootName}
	i := 0
	for i+1 < len(path) {
		opv, arg := path[i], path[i+1]
		op, isStr := opOf(opv)
		if !isStr {
			// glom concatenates the operation into the repr; a non-str trips up
			raiseExc(typeErr("can only concatenate str (not \"%s\") to str", opv.typ().Name))
		}
		switch op {
		case ".":
			name, ok := arg.(*pyStr)
			if !ok {
				// glom concatenates the attribute name onto '.'
				raiseExc(typeErr("can only concatenate str (not \"%s\") to str", arg.typ().Name))
			}
			prepr = append(prepr, "."+name.s)
		case "[":
			if tup, ok := arg.(*pyTuple); ok {
				parts := make([]string, len(tup.items))
				for k, x := range tup.items {
					parts[k] = formatSlice(x)
				}
				prepr = append(prepr, "["+strings.Join(parts, ", ")+"]")
			} else {
				prepr = append(prepr, "["+formatSlice(arg)+"]")
			}
		case "(":
			args, kwargs := callArgs(arg)
			prepr = append(prepr, formatInvocationSorted("", args, kwargs))
		case "P":
			return formatPath(path)
		case "x":
			prepr = append(prepr, ".__star__()")
		case "X":
			prepr = append(prepr, ".__starstar__()")
		case "_", "~":
			hasArith := false
			for k := 0; k < i; k++ {
				if o, ok := opOf(path[k]); ok && len(o) == 1 && strings.Contains(arithOps, o) {
					hasArith = true
					break
				}
			}
			if hasArith {
				prepr = append([]string{"("}, append(prepr, ")")...)
			}
			sym := op
			if op == "_" {
				sym = "-"
			}
			prepr = append([]string{sym}, prepr...)
		default:
			formattedArg := bbrepr(arg)
			if t, ok := arg.(*TExpr); ok {
				for _, o := range t.ops {
					if s, ok := opOf(o); ok && len(s) == 1 && strings.Contains(arithOps, s) {
						formattedArg = "(" + formattedArg + ")"
						break
					}
				}
			}
			sym := op
			if op == ":" {
				sym = "**"
			}
			prepr = append(prepr, " "+sym+" ", formattedArg)
		}
		i += 2
	}
	return strings.Join(prepr, "")
}

// callArgs unpacks the (args, kwargs) pair stored by T(...).
func callArgs(arg Value) ([]Value, []KW) {
	tup, ok := arg.(*pyTuple)
	if !ok || len(tup.items) != 2 {
		return nil, nil
	}
	var args []Value
	if a, ok := tup.items[0].(*pyTuple); ok {
		args = a.items
	}
	var kws []KW
	if d, ok := tup.items[1].(*pyDict); ok {
		for _, e := range d.items() {
			if ks, ok := e.key.(*pyStr); ok {
				kws = append(kws, KW{Name: ks.s, Value: e.val})
			}
		}
	}
	return args, kws
}

// ---------------------------------------------------------------- evaluation

func sFirstMagic(scope *pyScope, key Value, t *TExpr) Value {
	v, ok := scope.getOK(key)
	if !ok {
		raiseExc(newPathAccessError(newKeyError(key), newPath(t), 0))
	}
	return v
}

func tEval(target Value, t *TExpr, scope *pyScope) Value {
	tPath := t.ops
	i := 1
	fetchTill := len(tPath)
	root := tPath[0]
	var cur Value
	switch root {
	case Value(T):
		cur = target
	case Value(S), Value(A):
		if root == Value(A) {
			fetchTill -= 2
			if fetchTill < 1 {
				raiseExc(&pyExc{cls: clsBadSpec, args: []Value{str("cannot assign without destination")}})
			}
		}
		cur = scope
		if fetchTill > 1 {
			op, _ := opOf(tPath[1])
			if op == "." || op == "P" {
				cur = sFirstMagic(scope, tPath[2], t)
				i += 2
			} else if root == Value(S) && op == "(" {
				_, kwargs := callArgs(tPath[2])
				for _, kw := range kwargs {
					scope.setItem(str(kw.Name), argVal(target, kw.Value, scope))
				}
				return target
			}
		}
	default:
		raiseExc(valueErr("TType instance with invalid root"))
	}
	var pae Value
	for i < fetchTill {
		if i+1 >= len(tPath) {
			raiseExc(newExc(clsIndexError, "tuple index out of range"))
		}
		opv, arg := tPath[i], tPath[i+1]
		op, _ := opOf(opv)
		arg = argVal(target, arg, scope)
		switch op {
		case ".":
			name, ok := arg.(*pyStr)
			if !ok {
				raiseExc(typeErr("attribute name must be string, not '%s'", arg.typ().Name))
			}
			v, found := pyGetAttrOK(cur, name.s)
			if !found {
				pae = newPathAccessError(attrError(cur, name.s), newPath(t), i/2)
			} else {
				cur = v
			}
		case "[":
			var res Value
			e := catchPy(func() { res = pyGetItem(cur, arg) })
			if e != nil {
				if isExcInstance(e, clsKeyError) || isExcInstance(e, clsIndexError) || isExcInstance(e, clsTypeError) {
					pae = newPathAccessError(e, newPath(t), i/2)
				} else {
					raiseExc(e)
				}
			} else {
				cur = res
			}
		case "P":
			var segs []Value
			for k := 2; k < i+2 && k < len(tPath); k += 2 {
				segs = append(segs, tPath[k])
			}
			get := registryOf(scope).getHandler("get", cur, newTuple(segs), true)
			var res Value
			e := catchPy(func() { res = pyCall(get, []Value{cur, arg}, nil) })
			if e != nil {
				pae = newPathAccessError(e, newPath(t), i/2)
			} else {
				cur = res
			}
		case "x", "X":
			var nxt []Value
			reg := registryOf(scope)
			if op == "x" {
				nxt = extendChildren(nxt, cur, reg)
			} else {
				sofar := map[int64]bool{}
				nxt = extendChildren(nxt, cur, reg)
				for k := 0; k < len(nxt); k++ {
					item := nxt[k]
					if !sofar[objID(item)] {
						sofar[objID(item)] = true
						nxt = extendChildren(nxt, item, reg)
					}
				}
				nxt = append([]Value{cur}, nxt...)
			}
			out := []Value{}
			todoOps := make([]Value, 0, len(tPath))
			todoOps = append(todoOps, root)
			todoOps = append(todoOps, tPath[i+2:]...)
			todo := &TExpr{ops: todoOps}
			for _, child := range nxt {
				var res Value
				e := catchPy(func() { res = tEval(child, todo, scope) })
				if e != nil {
					if isExcInstance(e, clsPathAccessError) {
						continue
					}
					raiseExc(e)
				}
				out = append(out, res)
			}
			return newList(out)
		case "(":
			args, kwargs := callArgs(arg)
			var segs []Value
			for k := 2; k < i+2 && k < len(tPath); k += 2 {
				segs = append(segs, tPath[k])
			}
			pathList := scope.getItem(clsPath).(*pyList)
			pathList.items = append(pathList.items, segs...)
			scope.setItem(clsPath, pathList)
			cur = scopeGlom(scope)(target, newCall(cur, newTuple(args), kwargsDict(kwargs)), scope)
		default:
			var res Value
			e := catchPy(func() {
				switch op {
				case "+":
					res = pyAdd(cur, arg)
				case "-":
					res = pySub(cur, arg)
				case "*":
					res = pyMul(cur, arg)
				case "/":
					res = pyTrueDiv(cur, arg)
				case "%":
					res = pyMod(cur, arg)
				case ":":
					res = pyPow(cur, arg)
				case "&":
					res = bitOp("&", cur, arg)
				case "|":
					res = bitOp("|", cur, arg)
				case "^":
					res = bitOp("^", cur, arg)
				case "~":
					res = pyInvert(cur)
				case "_":
					res = pyNeg(cur)
				default:
					res = cur
				}
			})
			if e != nil {
				if isExcInstance(e, clsTypeError) || isExcInstance(e, clsZeroDiv) {
					pae = newPathAccessError(e, newPath(t), i/2)
				} else {
					raiseExc(e)
				}
			} else {
				cur = res
			}
		}
		if pae != nil {
			raiseExc(pae)
		}
		i += 2
	}
	if root == Value(A) {
		opv, arg := tPath[len(tPath)-2], tPath[len(tPath)-1]
		op, _ := opOf(opv)
		if cur == Value(scope) {
			op = "["
		}
		assignOp(cur, op, arg, target, t, scope)
		return target
	}
	return cur
}

func kwargsDict(kws []KW) *pyDict {
	d := newDict()
	for _, kw := range kws {
		d.setItem(str(kw.Name), kw.Value)
	}
	return d
}

func assignOp(dest Value, op string, arg Value, val Value, path Value, scope *pyScope) {
	switch op {
	case "[":
		pySetItem(dest, arg, val)
	case ".":
		name, ok := arg.(*pyStr)
		if !ok {
			raiseExc(typeErr("attribute name must be string, not '%s'", arg.typ().Name))
		}
		pySetAttr(dest, name.s, val)
	case "P":
		assign := registryOf(scope).getHandler("assign", dest, nil, true)
		e := catchPy(func() { pyCall(assign, []Value{dest, arg, val}, nil) })
		if e != nil {
			raiseExc(newPathAssignError(e, path, arg, false))
		}
	default:
		raiseExc(valueErr("unsupported T operation for assignment"))
	}
}

func extendChildren(children []Value, item Value, reg *targetRegistry) []Value {
	var keys, get Value
	unreg := catchPy(func() {
		keys = reg.getHandler("keys", item, nil, true)
		get = reg.getHandler("get", item, nil, true)
	})
	if unreg != nil {
		if !isExcInstance(unreg, clsUnregisteredTarget) {
			raiseExc(unreg)
		}
		var iterate Value
		e := catchPy(func() { iterate = reg.getHandler("iterate", item, nil, true) })
		if e != nil {
			if !isExcInstance(e, clsUnregisteredTarget) {
				raiseExc(e)
			}
			return children
		}
		var items []Value
		e = catchPy(func() { items = drain(pyIterate(pyCall(iterate, []Value{item}, nil))) })
		if e != nil {
			return children
		}
		return append(children, items...)
	}
	var keyList []Value
	e := catchPy(func() {
		kv := pyCall(keys, []Value{item}, nil)
		keyList = drain(pyIterate(kv))
	})
	if e != nil {
		return children
	}
	for _, k := range keyList {
		var v Value
		e := catchPy(func() { v = pyCall(get, []Value{item, k}, nil) })
		if e == nil {
			children = append(children, v)
		}
	}
	return children
}
