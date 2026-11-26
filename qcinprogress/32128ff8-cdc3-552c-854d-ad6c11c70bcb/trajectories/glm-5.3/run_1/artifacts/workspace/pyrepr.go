package jinja

import (
	"strconv"
	"strings"
)

// escapeHTML implements markupsafe's _escape_inner.
func escapeHTML(s string) string {
	if !strings.ContainsAny(s, "&<>'\"") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 16)
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '>':
			b.WriteString("&gt;")
		case '<':
			b.WriteString("&lt;")
		case '\'':
			b.WriteString("&#39;")
		case '"':
			b.WriteString("&#34;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// escapeV implements markupsafe.escape on a value.
func escapeV(v Value) (Value, *Error) {
	switch x := v.(type) {
	case strT:
		if x.esc {
			return x, nil
		}
		return mkMk(escapeHTML(x.s)), nil
	case *undefinedT:
		// ChainableUndefined defines __html__, others do not.
		if x.cls == "ChainableUndefined" {
			return mkMk(""), nil
		}
		s, err := strOfErr(v)
		if err != nil {
			return nil, err
		}
		return mkMk(escapeHTML(s)), nil
	}
	s, err := strOfErr(v)
	if err != nil {
		return nil, err
	}
	return mkMk(escapeHTML(s)), nil
}

// hasHTML reports whether the value implements __html__.
func hasHTML(v Value) bool {
	if s, ok := v.(strT); ok {
		return s.esc
	}
	if u, ok := v.(*undefinedT); ok {
		return u.cls == "ChainableUndefined"
	}
	return false
}

// htmlOf returns the __html__() result for values that have it.
func htmlOf(v Value) (string, bool) {
	if s, ok := v.(strT); ok {
		if s.esc {
			return s.s, true
		}
		return "", false
	}
	if u, ok := v.(*undefinedT); ok {
		if u.cls == "ChainableUndefined" {
			return "", true
		}
		return "", false
	}
	return "", false
}

// softStr implements markupsafe.soft_str: str values pass through,
// everything else is converted with str().
func softStr(v Value) Value {
	if s, ok := v.(strT); ok {
		return s
	}
	return mkStr(strOf(v))
}

func strOfS(s string) string { return s }

// strOf implements Python str() for values.  It may raise for
// StrictUndefined.
func strOf(v Value) string {
	s, _ := strOfErr(v)
	return s
}

// ToString implements Python str() for a value.
func ToString(v Value) (string, error) {
	s, err := strOfErr(v)
	if err != nil {
		return "", err
	}
	return s, nil
}

func strOfErr(v Value) (string, *Error) {
	switch x := v.(type) {
	case noneT:
		return "None", nil
	case boolT:
		if x {
			return "True", nil
		}
		return "False", nil
	case intT:
		return intToDecimal(x.n), nil
	case floatT:
		return formatFloatRepr(float64(x)), nil
	case complexT:
		return formatComplex(x), nil
	case strT:
		return x.s, nil
	case bytesT:
		return "b" + quoteStr(x.b), nil
	case setT:
		if len(x.items) == 0 {
			return "set()", nil
		}
		return containerStr("{", "}", x.items), nil
	case *listT:
		return containerStr("[", "]", x.items), nil
	case tupleT:
		if len(x.items) == 1 {
			return containerStr("(", ",)", x.items), nil
		}
		return containerStr("(", ")", x.items), nil
	case *Dict:
		var b strings.Builder
		b.WriteByte('{')
		for i, e := range x.entries {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(reprOf(e.key))
			b.WriteString(": ")
			b.WriteString(reprOf(e.val))
		}
		b.WriteByte('}')
		return b.String(), nil
	case *undefinedT:
		// StrictUndefined's __str__ is the failing method.
		if x.cls == "StrictUndefined" {
			return "", x.fail(nil)
		}
		return x.str(), nil
	case rangeT:
		return "range(" + x.reprArgs() + ")", nil
	case viewT:
		return "dict_" + viewKindName(x.kind) + "(" + containerStr("[", "]", x.items()) + ")", nil
	case *lazyJoinT:
		// A pending lazy join is not observable; it is always consumed.
		return "", nil
	}
	return reprOf(v), nil
}

func viewKindName(kind int) string {
	switch kind {
	case viewKeys:
		return "keys"
	case viewValues:
		return "values"
	}
	return "items"
}

func containerStr(open, close string, items []Value) string {
	var b strings.Builder
	b.WriteString(open)
	for i, it := range items {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(reprOf(it))
	}
	b.WriteString(close)
	return b.String()
}

// Repr implements Python repr().
func Repr(v Value) string { return reprOf(v) }

func reprOf(v Value) string {
	switch x := v.(type) {
	case noneT:
		return "None"
	case boolT:
		if x {
			return "True"
		}
		return "False"
	case intT:
		return intToDecimal(x.n)
	case floatT:
		return formatFloatRepr(float64(x))
	case complexT:
		return formatComplex(x)
	case strT:
		if x.esc {
			return "Markup(" + quoteStr(x.s) + ")"
		}
		return quoteStr(x.s)
	case bytesT:
		return "b" + quoteBytes(x.b)
	case setT:
		if len(x.items) == 0 {
			return "set()"
		}
		return containerRepr("{", "}", x.items, x)
	case *listT:
		return containerRepr("[", "]", x.items, x)
	case tupleT:
		if len(x.items) == 1 {
			return containerRepr("(", ",)", x.items, x)
		}
		return containerRepr("(", ")", x.items, x)
	case *Dict:
		var b strings.Builder
		b.WriteString("{")
		for i, e := range x.entries {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(reprOf(e.key))
			b.WriteString(": ")
			b.WriteString(reprOf(e.val))
		}
		b.WriteString("}")
		return b.String()
	case *undefinedT:
		return "Undefined"
	case rangeT:
		return "range(" + x.reprArgs() + ")"
	case viewT:
		return "dict_" + viewKindName(x.kind) + "(" + containerRepr("[", "]", x.items(), x) + ")"
	case *macroT:
		return "<Macro " + macroNameRepr(x) + ">"
	case *loopT:
		length := int64(0)
		n, lerr := x.length()
		if lerr == nil {
			length = n
		} else {
			length = x.index0 + 1
		}
		return "<LoopContext " + itoa64(x.index0+1) + "/" + itoa64(length) + ">"
	case *namespaceT:
		return "<Namespace " + containerRepr("{", "}", x.dictPairs(), x) + ">"
	case *moduleT:
		if x.name == "" {
			return "<TemplateModule memory:" + strconv.FormatUint(uint64(uintptr(0)), 16) + ">"
		}
		return "<TemplateModule " + quoteStr(x.name) + ">"
	case *cyclerT:
		cur := ""
		if x.current != nil {
			cur = reprOf(x.current)
		}
		return "<Cycler " + cur + ">"
	case *joinerT:
		return "<Joiner>"
	case *blockRefT:
		return "<BlockReference " + quoteStr(x.name) + ">"
	case *templateRefT:
		return "<TemplateReference " + quoteStr(x.ctx.name) + ">"
	case *genT:
		return "<" + x.typeName + " object at 0x0>"
	case *classT:
		// builtins print without a module, like <class 'range'>, the
		// original's classes with their module
		if x.module == "" {
			return "<class '" + x.name + "'>"
		}
		return "<class '" + x.module + "." + x.name + "'>"
	case *pyFuncT:
		if x.builtin {
			return "<built-in function " + x.name + ">"
		}
		return "<function " + x.name + " at 0x0>"
	case *sandboxFormatT:
		// update_wrapper copies the method name onto the wrapper function
		return "<function " + sandboxFormatName(x) + " at 0x0>"
	case *boundMethodT:
		if x.recv == "" {
			return "<built-in method " + x.name + ">"
		}
		if x.bound {
			// a method of one of the original classes, whose repr
			// names the class, like LoopContext.cycle
			cls := x.recv[strings.LastIndex(x.recv, ".")+1:]
			return "<bound method " + cls + "." + x.name +
				" of <" + x.recv + " object at 0x0>>"
		}
		return "<built-in method " + x.name + " of " + x.recv + " object at 0x0>"
	case *groupTupleT:
		// _GroupTuple hides its class with the plain tuple repr.
		return containerRepr("(", ")", []Value{x.grouper, x.list}, x)
	}
	return "<" + TypeName(v) + " object>"
}

// reprOfC formats a container's contents with recursion detection.
func containerRepr(open, close string, items []Value, self Value) string {
	return open + containerReprItems(items, self) + close
}

func containerReprItems(items []Value, self Value) string {
	var b strings.Builder
	for i, it := range items {
		if i > 0 {
			b.WriteString(", ")
		}
		if it == self || sameContainer(it, self) {
			b.WriteString("...")
			continue
		}
		b.WriteString(reprOf(it))
	}
	return b.String()
}

func sameContainer(a, b Value) bool {
	switch x := a.(type) {
	case *listT:
		y, ok := b.(*listT)
		return ok && x == y
	case *Dict:
		y, ok := b.(*Dict)
		return ok && x == y
	case tupleT:
		y, ok := b.(tupleT)
		return ok && len(x.items) == len(y.items)
	}
	return false
}
