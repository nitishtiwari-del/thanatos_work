package jinja

import (
	"math/big"
	"strconv"
	"strings"
)

// undefinedT is one of the four undefined classes.
type undefinedT struct {
	cls   string // Undefined, StrictUndefined, ChainableUndefined, DebugUndefined
	hint  string
	obj   Value
	name  string
	nameV Value
	exc   string // exception class raised when the value is used
}

func (*undefinedT) value() {}

// failMessage implements Undefined._undefined_message.
func (u *undefinedT) failMessage() string {
	if u.hint != "" {
		return u.hint
	}
	if u.obj == missingV || u.obj == nil {
		return quoteStr(u.name) + " is undefined"
	}
	if u.nameV != nil {
		return typeRepr(u.obj) + " has no element " + reprOf(u.nameV)
	}
	return quoteStr(typeRepr(u.obj)) + " has no attribute " + quoteStr(u.name)
}

func (u *undefinedT) fail(cause *Error) *Error {
	if u.exc != "" {
		return exc(u.exc, "%s", u.failMessage())
	}
	return undefinedError(u.failMessage())
}

// failIfStrict raises for the strict undefined class.
// strict reports whether the value is a StrictUndefined, whose
// equality and truthiness fail like every other operation.
func (u *undefinedT) strict() bool {
	return u.cls == "StrictUndefined"
}

func (u *undefinedT) failIfStrict() *Error {
	if u.strict() {
		return u.fail(nil)
	}
	return nil
}

// strictFail is used by Truthy: the strict undefined fails on bool().
func (u *undefinedT) strictFail() error {
	if u.cls == "StrictUndefined" {
		return u.fail(nil)
	}
	return nil
}

// str implements __str__.
func (u *undefinedT) str() string {
	switch u.cls {
	case "DebugUndefined":
		var message string
		switch {
		case u.hint != "":
			message = "undefined value printed: " + u.hint
		case u.obj == missingV || u.obj == nil:
			message = u.name
		default:
			if u.nameV != nil {
				message = "no such element: " + typeRepr(u.obj) + "[" + reprOf(u.nameV) + "]"
			} else {
				message = "no such element: " + typeRepr(u.obj) + "[" + quoteStr(u.name) + "]"
			}
		}
		return "{{ " + message + " }}"
	}
	return ""
}

// attr implements attribute and item access on undefined values.
func (u *undefinedT) attr() (Value, *Error) {
	if u.cls == "ChainableUndefined" {
		return u, nil
	}
	return nil, u.fail(nil)
}

// rangeT is a Python range object.
type rangeT struct {
	start, stop, step int64
}

func (rangeT) value() {}

func (r rangeT) length() int64 {
	if r.step > 0 {
		if r.stop <= r.start {
			return 0
		}
		return (r.stop - r.start + r.step - 1) / r.step
	}
	if r.stop >= r.start {
		return 0
	}
	return (r.start - r.stop + (-r.step) - 1) / (-r.step)
}

func (r rangeT) items() []Value {
	n := r.length()
	out := make([]Value, 0, n)
	for i := int64(0); i < n; i++ {
		out = append(out, mkInt(big.NewInt(r.start+i*r.step)))
	}
	return out
}

func (r rangeT) reprArgs() string {
	if r.step == 1 {
		return strconv.FormatInt(r.start, 10) + ", " + strconv.FormatInt(r.stop, 10)
	}
	return strconv.FormatInt(r.start, 10) + ", " + strconv.FormatInt(r.stop, 10) + ", " + strconv.FormatInt(r.step, 10)
}

func (r rangeT) attr(name string) Value {
	switch name {
	case "start":
		return mkInt(big.NewInt(r.start))
	case "stop":
		return mkInt(big.NewInt(r.stop))
	case "step":
		return mkInt(big.NewInt(r.step))
	}
	return noneV
}

// rangeEq implements range equality: the same length and start.
func rangeEq(a, b rangeT) bool {
	la, lb := a.length(), b.length()
	if la != lb {
		return false
	}
	if la == 0 {
		return true
	}
	if a.start != b.start {
		return false
	}
	if la == 1 {
		return true
	}
	return a.step == b.step
}

// rangeContains implements membership in a range.
func rangeContains(r rangeT, item Value) bool {
	n, ok := asBig(item)
	if !ok {
		return false
	}
	if !n.IsInt64() {
		return false
	}
	v := n.Int64()
	if r.step > 0 {
		if v < r.start || v >= r.stop {
			return false
		}
	} else {
		if v > r.start || v <= r.stop {
			return false
		}
	}
	return (v-r.start)%r.step == 0
}

func (r rangeT) getitem(i int64) (Value, *Error) {
	n := r.length()
	if i < 0 {
		i += n
	}
	if i < 0 || i >= n {
		return nil, indexError("range object index out of range")
	}
	return mkInt(big.NewInt(r.start + i*r.step)), nil
}

// viewT is a dict view (keys/values/items).
type viewT struct {
	d        *Dict
	kind     int
	typeName string
}

func (viewT) value() {}

const (
	viewKeys = iota
	viewValues
	viewItems
)

func (v viewT) items() []Value {
	switch v.kind {
	case viewKeys:
		return v.d.Keys()
	case viewValues:
		return v.d.values()
	}
	out := make([]Value, 0, v.d.Len())
	for _, e := range v.d.entries {
		out = append(out, tupleT{items: []Value{e.key, e.val}})
	}
	return out
}

// genT is a single-use iterator.
type genT struct {
	next     func() (Value, bool, *Error)
	typeName string
}

func (*genT) value() {}

// cyclerT is the cycler global.
type cyclerT struct {
	items   []Value
	pos     int
	current Value
}

func (*cyclerT) value() {}

func newCycler(items []Value) *cyclerT {
	c := &cyclerT{items: items}
	if len(items) > 0 {
		c.current = items[0]
	}
	return c
}

// nextItem implements Cycler.next.
func (c *cyclerT) nextItem() (Value, *Error) {
	if len(c.items) == 0 {
		return nil, typeError("no items for cycling given")
	}
	v := c.items[c.pos%len(c.items)]
	c.pos++
	c.current = v
	return v, nil
}

// reset implements Cycler.reset.
func (c *cyclerT) reset() *Error {
	if len(c.items) == 0 {
		return typeError("no items for cycling given")
	}
	c.pos = 0
	c.current = c.items[0]
	return nil
}

// joinerT is the joiner global.
type joinerT struct {
	sep  string
	used bool
}

func (*joinerT) value() {}

// namespaceT is the Namespace object.
type namespaceT struct {
	attrs *Dict
}

func (*namespaceT) value() {}

func (ns *namespaceT) dictPairs() []Value {
	out := make([]Value, 0, ns.attrs.Len())
	for _, e := range ns.attrs.entries {
		out = append(out, tupleT{items: []Value{e.key, e.val}})
	}
	return out
}

// blockRefT is a reference to a block in a stack.
type blockRefT struct {
	name  string
	ctx   *Context
	stack []*compiledFunc
	depth int
}

func (*blockRefT) value() {}

// call renders the block like BlockReference.__call__.
func (b *blockRefT) call() (Value, *Error) {
	items, err := b.stack[b.depth].run(b.ctx, nil)
	if err != nil {
		return nil, err
	}
	rv := mkStr(concatItems(items))
	if b.ctx.evalCtx.autoescape() {
		return mkMk(concatItems(items)), nil
	}
	return rv, nil
}

// superRef implements BlockReference.super.
func (b *blockRefT) superRef() Value {
	if b.depth+1 >= len(b.stack) {
		return b.ctx.env.undefined2("there is no parent block called "+quoteStr(b.name)+".", nil, false, nil)
	}
	return &blockRefT{name: b.name, ctx: b.ctx, stack: b.stack, depth: b.depth + 1}
}

// templateRefT is the `self` object.
type templateRefT struct {
	ctx *Context
}

func (*templateRefT) value() {}

func (t *templateRefT) getBlock(name string) Value {
	blocks := t.ctx.blocks[name]
	return &blockRefT{name: name, ctx: t.ctx, stack: blocks, depth: 0}
}

// moduleT is a template module.
type moduleT struct {
	bodyStream []Value
	exported   map[string]Value
	name       string
}

func (*moduleT) value() {}

// concatItems joins output items like "".join.
func concatItems(items []Value) string {
	var b strings.Builder
	for _, it := range items {
		if s, ok := it.(strT); ok {
			b.WriteString(s.s)
			continue
		}
		b.WriteString(strOf(it))
	}
	return b.String()
}

// markupJoin implements runtime.markup_join.
func markupJoin(seq []Value) Value {
	var buf []Value
	for i, arg := range seq {
		s := softStr(arg)
		buf = append(buf, s)
		if hasHTML(s) {
			return markupJoinItems(buf, seq[i+1:])
		}
	}
	return mkStr(concatItems(buf))
}

// markupJoinItems joins head+tail escaping non-Markup items, matching
// Markup("").join(chain(...)).
func markupJoinItems(head, tail []Value) Value {
	items := append(append([]Value{}, head...), tail...)
	var b strings.Builder
	for _, it := range items {
		if s, ok := it.(strT); ok {
			if s.esc {
				b.WriteString(s.s)
			} else {
				b.WriteString(escapeHTML(s.s))
			}
			continue
		}
		b.WriteString(escapeHTML(strOf(it)))
	}
	return mkMk(b.String())
}

// strJoin implements runtime.str_join.
func strJoin(seq []Value) Value {
	var b strings.Builder
	for _, it := range seq {
		b.WriteString(strOf(it))
	}
	return mkStr(b.String())
}

// lazyJoinT represents a pending join that the original performs lazily.
type lazyJoinT struct {
	items []Value
	sep   Value
}

func (*lazyJoinT) value() {}

// newContext builds a Context like runtime.new_context.
func newContext(env *Environment, name string, blocks map[string][]*compiledFunc,
	vars map[string]Value, shared bool, globals map[string]Value, locals map[string]Value) *Context {
	parent := map[string]Value{}
	if shared {
		for k, v := range vars {
			parent[k] = v
		}
	} else {
		for k, v := range globals {
			parent[k] = v
		}
		for k, v := range vars {
			parent[k] = v
		}
	}
	if locals != nil {
		for k, v := range locals {
			if v != missingV {
				parent[k] = v
			}
		}
	}
	ctxBlocks := map[string][]*compiledFunc{}
	for k, v := range blocks {
		ctxBlocks[k] = append([]*compiledFunc{}, v...)
	}
	gk := map[string]bool{}
	for k := range globals {
		gk[k] = true
	}
	return &Context{
		env: env, parent: parent, name: name, blocks: ctxBlocks,
		vars:         map[string]Value{},
		exportedVars: map[string]bool{},
		globalsKeys:  gk,
		evalCtx:      newEvalContext(env, name),
	}
}

// Context mirrors jinja2.runtime.Context.
type Context struct {
	env          *Environment
	parent       map[string]Value
	vars         map[string]Value
	exportedVars map[string]bool
	name         string
	blocks       map[string][]*compiledFunc
	globalsKeys  map[string]bool
	evalCtx      *EvalContext
	// depth counts nested template evaluation levels, guarding
	// recursion the way the interpreter it replaces does.
	depth int
}

func (c *Context) resolveOrMissing(key string) Value {
	if v, ok := c.vars[key]; ok {
		return v
	}
	if v, ok := c.parent[key]; ok {
		return v
	}
	return missingV
}

func (c *Context) getExported() map[string]Value {
	out := map[string]Value{}
	for k := range c.exportedVars {
		out[k] = c.vars[k]
	}
	return out
}

// getAll implements Context.get_all.
func (c *Context) getAll() map[string]Value {
	if len(c.vars) == 0 {
		return c.parent
	}
	if len(c.parent) == 0 {
		return c.vars
	}
	out := make(map[string]Value, len(c.parent)+len(c.vars))
	for k, v := range c.parent {
		out[k] = v
	}
	for k, v := range c.vars {
		out[k] = v
	}
	return out
}

// derived implements Context.derived.
func (c *Context) derived(locals map[string]Value) *Context {
	ctx := newContext(c.env, c.name, map[string][]*compiledFunc{}, c.getAll(), true, nil, locals)
	ctx.evalCtx = c.evalCtx
	ctx.depth = c.depth
	for k, v := range c.blocks {
		ctx.blocks[k] = append([]*compiledFunc{}, v...)
	}
	return ctx
}

// enterCall steps into a nested template evaluation, raising the
// recursion error the interpreter of the original raises.
func (c *Context) enterCall() *Error {
	c.depth++
	if c.depth > 2000 {
		return exc("RecursionError",
			"maximum recursion depth exceeded while calling a Python object")
	}
	return nil
}

// getitem implements Context.__getitem__
func (c *Context) getitem(key string) (Value, *Error) {
	if v := c.resolveOrMissing(key); v != missingV {
		return v, nil
	}
	return nil, keyError(mkStr(key))
}

// err2Error converts a Go error into a jinja Error.
func err2Error(err error) *Error {
	if e, ok := err.(*Error); ok {
		return e
	}
	return runtimeError("%s", err.Error())
}

// Context values flow through templates as objects.
func (*Context) value() {}

// templateBlocks wraps each block function as a one item stack the way
// the original builds the context block map.
func templateBlocks(t *Template) map[string][]*compiledFunc {
	out := make(map[string][]*compiledFunc, len(t.code.blocks))
	for k, v := range t.code.blocks {
		out[k] = []*compiledFunc{v}
	}
	return out
}

// call implements Joiner.__call__.
func (j *joinerT) call() string {
	if !j.used {
		j.used = true
		return ""
	}
	return j.sep
}

// index returns the value at position i of the range.
func (r rangeT) index(i int64) int64 { return r.start + i*r.step }
