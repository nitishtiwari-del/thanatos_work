// Template runtime values: the econtext Scope, repeat dictionaries,
// deques for slots, markers, Markup, and the special regex helpers the
// generated code uses.
//
// Copyright (c) 2001, 2002 Zope Foundation and Contributors.
// All Rights Reserved.
//
// This software is subject to the provisions of the Zope Public License,
// Version 2.1 (ZPL).  A copy of the ZPL should accompany this distribution.
// THIS SOFTWARE IS PROVIDED "AS IS" AND ANY AND ALL EXPRESS OR IMPLIED
// WARRANTIES ARE DISCLAIMED, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
// WARRANTIES OF TITLE, MERCHANTABILITY, AGAINST INFRINGEMENT, AND FITNESS
// FOR A PARTICULAR PURPOSE.
//
// Modified 2026-11-10 as part of the migration of Chameleon to Go.

package chameleon

import "strings"

// pyScopeT is chameleon.utils.Scope: a dict subclass with a shared root.
type pyScopeT struct {
	own  map[string]Value
	keys []string
	root *pyScopeT
}

func (*pyScopeT) pyval() {}

func newScope() *pyScopeT { return &pyScopeT{own: map[string]Value{}} }

// get looks up a name in own entries, then the root chain.
func (s *pyScopeT) get(key string) (Value, bool) {
	if s.own == nil {
		return nil, false
	}
	if v, ok := s.own[key]; ok {
		return v, true
	}
	if s.root != nil {
		return s.root.get(key)
	}
	return nil, false
}

// setLocal is dict.__setitem__ on the own mapping.
func (s *pyScopeT) setLocal(key string, v Value) {
	if s.own == nil {
		s.own = map[string]Value{}
	}
	if _, ok := s.own[key]; !ok {
		s.keys = append(s.keys, key)
	}
	s.own[key] = v
}

// setGlobal sets a value on the root scope.
func (s *pyScopeT) setGlobal(key string, v Value) {
	if s.root != nil {
		s.root.setLocal(key, v)
		return
	}
	s.setLocal(key, v)
}

// getItem mirrors Scope.__getitem__ (raises KeyError when missing).
func (s *pyScopeT) getItem(key string) (Value, error) {
	if v, ok := s.get(key); ok {
		return v, nil
	}
	return nil, raiseKeyErr(strVal(key))
}

// contains mirrors Scope.__contains__.
func (s *pyScopeT) contains(key string) bool {
	_, ok := s.get(key)
	return ok
}

// del removes an own entry (KeyError if missing).
func (s *pyScopeT) del(key string) error {
	if _, ok := s.own[key]; !ok {
		return raiseKeyErr(strVal(key))
	}
	delete(s.own, key)
	for i, k := range s.keys {
		if k == key {
			s.keys = append(s.keys[:i], s.keys[i+1:]...)
			break
		}
	}
	return nil
}

// iterKeys yields own keys then root keys not present in own.
func (s *pyScopeT) iterKeys() []string {
	out := make([]string, 0, len(s.keys))
	out = append(out, s.keys...)
	if s.root != nil {
		for _, k := range s.root.iterKeys() {
			if _, ok := s.own[k]; !ok {
				out = append(out, k)
			}
		}
	}
	return out
}

// len is the number of own entries (dict.__len__).
func (s *pyScopeT) len() int { return len(s.keys) }

// copy mirrors Scope.copy: a new scope sharing the root.
func (s *pyScopeT) copy() *pyScopeT {
	inst := &pyScopeT{own: map[string]Value{}, root: s.root}
	for _, k := range s.keys {
		inst.own[k] = s.own[k]
		inst.keys = append(inst.keys, k)
	}
	return inst
}

// scopeRepr mirrors repr() of a dict subclass.
func (s *pyScopeT) repr() string {
	var b strings.Builder
	b.WriteString("{")
	for i, k := range s.keys {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(mustRepr(strVal(k)))
		b.WriteString(": ")
		b.WriteString(mustRepr(s.own[k]))
	}
	b.WriteString("}")
	return b.String()
}

// ---------------------------------------------------------------- deque

// pyDequeT is collections.deque over a Python list value.
type pyDequeT struct {
	items []Value
}

func (*pyDequeT) pyval() {}

func (d *pyDequeT) appendleft(v Value) {
	d.items = append([]Value{v}, d.items...)
}

func (d *pyDequeT) append(v Value) {
	d.items = append(d.items, v)
}

func (d *pyDequeT) pop() (Value, error) {
	if len(d.items) == 0 {
		return nil, raiseErr(newExc("IndexError", strVal("pop from an empty deque")))
	}
	v := d.items[len(d.items)-1]
	d.items = d.items[:len(d.items)-1]
	return v, nil
}

func (d *pyDequeT) len() int { return len(d.items) }

// ---------------------------------------------------------------- Markup

// markupVal is a Markup string (a str subclass with __html__).
type markupVal struct {
	s *pyStrT
}

func (*markupVal) pyval() {}

func newMarkup(s string) *markupVal {
	return &markupVal{s: strVal(s)}
}

// ---------------------------------------------------------------- regex helpers

// reNeedsEscapeT is the bound .search method of re.compile(r'[&<>\"\']').
type reNeedsEscapeT struct{}

func (*reNeedsEscapeT) pyval() {}

// reWhitespaceT is functools.partial(re.compile(r'\s+').sub, ' ').
type reWhitespaceT struct{}

func (*reWhitespaceT) pyval() {}

// matchVal stands in for a re.Match object (only identity-checked).
type matchVal struct{}

func (*matchVal) pyval() {}

// ---------------------------------------------------------------- repeat

// repeatItemT is tal.RepeatItem.
type repeatItemT struct {
	length    int
	remaining *int
}

func (*repeatItemT) pyval() {}

// repeatDictT is tal.RepeatDict.
type repeatDictT struct {
	d    *pyDictT
	keys []string
}

func (*repeatDictT) pyval() {}

// ---------------------------------------------------------------- callable str

// callableStrT is a str subclass that returns itself when called.
type callableStrT struct{ s *pyStrT }

func (*callableStrT) pyval() {}

// callableIntT is an int subclass that returns itself when called.
type callableIntT struct{ i Value }

func (*callableIntT) pyval() {}

// tokenStrip strips whitespace from both ends, mirroring str.strip on a
// Token (the position advances past stripped characters on the left).
func tokenStrip(t *Token) *Token {
	s := t.s
	start := 0
	for start < len(s) && isSpaceRune(rune(s[start])) {
		start++
	}
	end := len(s)
	for end > start && isSpaceRune(rune(s[end-1])) {
		end--
	}
	return newToken(s[start:end], t.pos+start, t.source, t.filename)
}

// parsePythonExpr parses a Python expression, returning the expr or a
// SyntaxError.
func parsePythonExpr(s string) (expr, error) {
	return ParseExpression(s)
}

// zraiseExprError raises an ExpressionError with the given message.
func zraiseExprError(msg string, tok *Token) error {
	return raiseErr(newTemplateError("ExpressionError", msg, tok))
}

// zraiseLangError raises a LanguageError with the given message.
func zraiseLangError(msg string, tok *Token) error {
	return raiseErr(newTemplateError("LanguageError", msg, tok))
}

// attr returns a template attribute value as a Python value.
func (t *Template) attr(attr string) (Value, error) {
	switch attr {
	case "filename", "content_type", "content_encoding":
		switch attr {
		case "filename":
			return strVal(t.filename), nil
		case "content_type":
			return strVal(t.contentType), nil
		default:
			return strVal(t.contentEncoding), nil
		}
	case "macros":
		return &pyMacrosT{t: t}, nil
	case "render", "include":
		return Func("render", func(args []Value, kwargs []Keyword) (Value, error) {
			s, err := t.Render()
			if err != nil {
				return nil, err
			}
			return strVal(s), nil
		}), nil
	}
	return nil, raiseErr(newExc("AttributeError", strVal(
		"'PageTemplate' object has no attribute '"+attr+"'")))
}

// macroValue returns a macro by its (mangled) name.
func (t *Template) macroValue(name string) (Value, error) {
	if err := t.compile(); err != nil {
		return nil, err
	}
	mangled := strings.ReplaceAll(strings.ReplaceAll(name, ".", "_"), "-", "_")
	found := false
	for _, m := range t.macros {
		if m == mangled {
			found = true
			break
		}
	}
	if !found {
		return nil, raiseErr(newExc("KeyError", strVal(
			"Macro does not exist: '"+name+"'.")))
	}
	return newMarkup(""), nil
}

// lookupAttrSymbol is the Python value of utils.lookup_attr.
var lookupAttrSymbol = Func("lookup_attr", func(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) != 2 {
		return nil, raiseTypeErr("lookup_attr expected 2 arguments, got %d", len(args))
	}
	o, ok1 := args[0].(Value)
	k, ok2 := args[1].(*pyStrT)
	if !ok1 || !ok2 {
		return nil, raiseTypeErr("lookup_attr() argument must be str")
	}
	return lookupAttr(o, k.v)
})

// markupClassSymbol is the Python value of utils.Markup.
var markupClassSymbol = Func("Markup", func(args []Value, kwargs []Keyword) (Value, error) {
	if len(args) == 1 {
		if s, ok := args[0].(*pyStrT); ok {
			return newMarkup(s.v), nil
		}
	}
	if len(args) == 0 {
		return newMarkup(""), nil
	}
	return nil, raiseTypeErr("Markup() argument must be str, not %s", typeName(args[0]))
})
