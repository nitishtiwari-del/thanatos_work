package jinja

import (
	"sort"
)

// EvalContext mirrors nodes.EvalContext.
type EvalContext struct {
	env       *Environment
	name      string
	autoesc   bool
	volatileV bool
}

func newEvalContext(env *Environment, name string) *EvalContext {
	return &EvalContext{env: env, name: name, autoesc: env.autoescapeFor(name)}
}

func (e *EvalContext) autoescape() bool { return e.autoesc }

func (e *EvalContext) save() map[string]any {
	return map[string]any{"autoescape": e.autoesc, "volatile": e.volatileV}
}

func (e *EvalContext) revert(old map[string]any) {
	if v, ok := old["autoescape"]; ok {
		e.autoesc = v.(bool)
	}
	if v, ok := old["volatile"]; ok {
		e.volatileV = v.(bool)
	}
}

// frame mirrors compiler.Frame.
type frame struct {
	symbols            *Symbols
	parent             *frame
	requireOutputCheck bool
	bufferRef          refKey // buffer slot; zero for none
	block              string
	toplevel           bool
	rootlevel          bool
	loopFrame          bool
	blockFrame         bool
	softFrame          bool
	funcBoundary       bool
}

func newFrame(parent *frame, level int) *frame {
	if parent == nil {
		return &frame{symbols: newSymbols(nil, level)}
	}
	return &frame{
		symbols:            newSymbols(parent.symbols, level),
		parent:             parent,
		requireOutputCheck: parent.requireOutputCheck,
		bufferRef:          parent.bufferRef,
		block:              parent.block,
	}
}

func (f *frame) inner() *frame { return newFrame(f, f.symbols.level+1) }

func (f *frame) innerIsolated() *frame {
	return newFrame(nil, f.symbols.level+1)
}

func (f *frame) soft() *frame {
	rv := *f
	rv.symbols = f.symbols.copy()
	rv.rootlevel = false
	rv.softFrame = true
	return &rv
}

func (f *frame) copyFrame() *frame {
	rv := *f
	rv.symbols = f.symbols.copy()
	return &rv
}

// frameInst is one invocation of a compiled function.
type frameInst struct {
	level  int
	slots  map[string]Value
	parent *frameInst
	ctx    *Context
}

// slotGet reads a slot, walking the invocation chain: the nearest
// invocation holding the key owns it, exactly like Python closures
// resolve names to the nearest enclosing scope.
func slotGet(fr *frameInst, ref refKey) Value {
	for inst := fr; inst != nil; inst = inst.parent {
		if v, ok := inst.slots[ref.key]; ok {
			return v
		}
	}
	return missingV
}

func slotSet(fr *frameInst, ref refKey, v Value) {
	for inst := fr; inst != nil; inst = inst.parent {
		if _, ok := inst.slots[ref.key]; ok {
			inst.slots[ref.key] = v
			return
		}
	}
	fr.slots[ref.key] = v
}

// execFn executes one lowered statement.
type execFn func(fr *frameInst, out *[]Value) *Error

// valFn evaluates a lowered expression.
type valFn func(fr *frameInst) (Value, *Error)

// compiledFunc is a lowered template function (root, block, macro or
// loop helper).
type compiledFunc struct {
	level int
	slots map[string]Value // initial values
	pre   []execFn         // setup: slot inits, loads, dependency checks
	body  []execFn
}

// run invokes the function like the generated Python code.
func (cf *compiledFunc) run(ctx *Context, parent *frameInst) ([]Value, *Error) {
	out := []Value{}
	fr := &frameInst{level: cf.level, slots: map[string]Value{}, parent: parent, ctx: ctx}
	for k, v := range cf.slots {
		fr.slots[k] = v
	}
	for _, p := range cf.pre {
		if err := p(fr, &out); err != nil {
			if isFuncSignal(err) {
				return out, nil
			}
			return nil, err
		}
	}
	for _, st := range cf.body {
		if err := st(fr, &out); err != nil {
			if isFuncSignal(err) {
				return out, nil
			}
			return nil, err
		}
	}
	return out, nil
}

// macroFn is the compiled body of a macro.
type macroFn struct {
	fn             *compiledFunc
	name           string
	args           []string
	paramSlots     []refKey
	catchKwargs    bool
	catchVarargs   bool
	caller         bool
	explicitCaller bool
}

// lowerer mirrors compiler.CodeGenerator.
type lowerer struct {
	env               *Environment
	name              string
	source            string
	importAliases     map[string]string
	blocks            map[string]*Block
	extendsSoFar      int
	hasKnownExtends   bool
	failErr           *Error
	lastIdent         int
	assignStack       []map[string]bool
	paramDefBlock     []map[string]bool
	contextRefStack   []*ctxRefHolder
	funcSlots         map[*frame]map[string]refKey
	compiled          *templateCode
	rootFrame         *frame
	parentTemplateRef refKey
	exitBlocks        bool
	allFrames         []*frame
	children          map[*frame][]*frame
	loopDepth         int
}

type ctxRefHolder struct {
	slot refKey
}

func newLowerer(env *Environment, name, source string) *lowerer {
	return &lowerer{
		env:             env,
		name:            name,
		source:          source,
		importAliases:   map[string]string{},
		blocks:          map[string]*Block{},
		contextRefStack: []*ctxRefHolder{nil},
		funcSlots:       map[*frame]map[string]refKey{},
		children:        map[*frame][]*frame{},
	}
}

// funcSlot allocates (or finds) a slot owned by a function frame.
func (l *lowerer) funcSlot(ff *frame, name string) refKey {
	if m, ok := l.funcSlots[ff]; ok {
		if r, ok := m[name]; ok {
			return r
		}
		m[name] = ff.symbols.defineRef(name, nil)
		return m[name]
	}
	m := map[string]refKey{}
	l.funcSlots[ff] = m
	m[name] = ff.symbols.defineRef(name, nil)
	return m[name]
}

// buffer mirrors CodeGenerator.buffer: it enables buffering for f, the
// slot living in the emitting function's frame ff.
func (l *lowerer) buffer(f *frame, ff *frame) refKey {
	ref := l.funcSlot(ff, l.temporaryIdent())
	f.bufferRef = ref
	return ref
}

// bufferInit returns the closure that empties the buffer.
func (l *lowerer) bufferInit(ref refKey) execFn {
	return func(fr *frameInst, out *[]Value) *Error {
		slotSet(fr, ref, &bufT{})
		return nil
	}
}

// bufT is the value held in a buffer slot.
type bufT struct{ items []Value }

func (*bufT) value() {}

// appendOut writes one output item either to the output list or to the
// frame's buffer.
func appendOut(fr *frameInst, out *[]Value, buf refKey, v Value) {
	if buf.key == "" {
		*out = append(*out, v)
		return
	}
	if b := slotGet(fr, buf); b != nil {
		if buf, ok := b.(*bufT); ok {
			buf.items = append(buf.items, v)
			return
		}
	}
	*out = append(*out, v)
}

// readBuffer collects the buffer's items.
func readBuffer(fr *frameInst, buf refKey) []Value {
	if b := slotGet(fr, buf); b != nil {
		if b2, ok := b.(*bufT); ok {
			return b2.items
		}
	}
	return nil
}

func (l *lowerer) fail(msg string, lineno int) bool {
	if l.failErr == nil {
		l.failErr = assertionError(msg, lineno, l.name, l.source)
	}
	return false
}

// failSyntax records a SyntaxError like the original's code generation.
func (l *lowerer) failSyntax(msg string) {
	if l.failErr == nil {
		l.failErr = &Error{Class: "SyntaxError", Message: msg}
	}
}

func (l *lowerer) temporaryIdent() string {
	l.lastIdent++
	return "t_" + itoa(l.lastIdent)
}

// currentCtx resolves the current context reference: the function's
// context, or a derived context held in a slot.
func (l *lowerer) currentCtx(fr *frameInst) *Context {
	holder := l.contextRefStack[len(l.contextRefStack)-1]
	if holder == nil {
		return fr.ctx
	}
	v := slotGet(fr, holder.slot)
	if c, ok := v.(*Context); ok {
		return c
	}
	return fr.ctx
}

// deriveContextRef returns the context the current reference points to,
// like get_context_ref().
func (l *lowerer) getCtxRef() *ctxRefHolder {
	return l.contextRefStack[len(l.contextRefStack)-1]
}

// dumpLocalContext builds the locals map for a derived context.
func (l *lowerer) dumpLocalContext(f *frame) []localEntry {
	var out []localEntry
	for name, ref := range f.symbols.dumpStores() {
		out = append(out, localEntry{name: name, ref: ref})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

type localEntry struct {
	name string
	ref  refKey
}

func (l *lowerer) buildLocals(fr *frameInst, entries []localEntry) map[string]Value {
	locals := map[string]Value{}
	for _, e := range entries {
		if v := slotGet(fr, e.ref); v != missingV {
			locals[e.name] = v
		}
	}
	return locals
}

// contextDerived evaluates {ctx_ref}.derived({dump_local_context(frame)}).
func (l *lowerer) contextDerived(f *frame) valFn {
	entries := l.dumpLocalContext(f)
	return func(fr *frameInst) (Value, *Error) {
		ctx := l.currentCtx(fr)
		derived := ctx.derived(l.buildLocals(fr, entries))
		return derived, nil
	}
}

// enterFrame builds the load steps for a frame as closures, so that they
// can run at a function's entry or inside a loop body.
func (l *lowerer) enterFrame(f *frame) []execFn {
	holder := l.getCtxRef()
	var steps []execFn
	for _, target := range sortedRefKeys(f.symbols.loads) {
		load := f.symbols.loads[target]
		switch load.action {
		case varLoadParameter:
			// Parameters are bound by the caller; entering the frame
			// must not reset them.
		case varLoadUndefined:
			steps = append(steps, func(fr *frameInst, out *[]Value) *Error {
				fr.slots[target] = missingV
				return nil
			})
		case varLoadResolve:
			steps = append(steps, func(fr *frameInst, out *[]Value) *Error {
				fr.slots[target] = resolveCtxOf(fr, holder).resolveOrMissing(load.name)
				return nil
			})
		case varLoadAlias:
			alias := load.alias
			steps = append(steps, func(fr *frameInst, out *[]Value) *Error {
				fr.slots[target] = slotGet(fr, alias)
				return nil
			})
		}
	}
	return steps
}

// resolveCtxOf returns the context the current reference points to.
func resolveCtxOf(fr *frameInst, holder *ctxRefHolder) *Context {
	if holder == nil {
		return fr.ctx
	}
	if c, ok := slotGet(fr, holder.slot).(*Context); ok {
		return c
	}
	return fr.ctx
}

// leaveFrame resets the frame's slots to missing.
func (l *lowerer) leaveFrame(f *frame) execFn {
	refs := sortedRefKeys(f.symbols.loads)
	return func(fr *frameInst, out *[]Value) *Error {
		for _, k := range refs {
			fr.slots[k] = missingV
		}
		return nil
	}
}

func sortedRefKeys(m map[string]loadInstr) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// pushAssignTracking mirrors push_assign_tracking.
func (l *lowerer) pushAssignTracking() {
	l.assignStack = append(l.assignStack, map[string]bool{})
}
