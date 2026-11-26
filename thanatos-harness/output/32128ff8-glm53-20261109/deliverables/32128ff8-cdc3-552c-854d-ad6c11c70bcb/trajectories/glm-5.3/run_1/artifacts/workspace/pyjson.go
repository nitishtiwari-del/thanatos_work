package jinja

import (
	"math"
	"sort"
	"strings"
)

// pyJSONDumps implements json.dumps(obj, indent, sort_keys) the way the
// tojson filter and its policies configure it. A nil indent is
// json.dumps's indent=None; otherwise it is the indent string the
// encoder derives from the indent argument.
func pyJSONDumps(v Value, indent string, hasIndent bool, sortKeys bool) (string, *Error) {
	w := &jsonWriter{indent: indent, hasIndent: hasIndent, sortKeys: sortKeys, seen: map[Value]bool{}}
	s, err := w.encode(v, 0)
	if err != nil {
		return "", err
	}
	return s, nil
}

type jsonWriter struct {
	indent    string
	hasIndent bool
	sortKeys  bool
	seen      map[Value]bool
}

func (w *jsonWriter) encode(v Value, depth int) (string, *Error) {
	switch x := v.(type) {
	case noneT:
		return "null", nil
	case boolT:
		if bool(x) {
			return "true", nil
		}
		return "false", nil
	case intT:
		return x.n.String(), nil
	case floatT:
		f := float64(x)
		if math.IsInf(f, 1) {
			return "Infinity", nil
		}
		if math.IsInf(f, -1) {
			return "-Infinity", nil
		}
		if math.IsNaN(f) {
			return "NaN", nil
		}
		return formatFloatRepr(f), nil
	case strT:
		return jsonEncodeString(x.s), nil
	case *Dict:
		if w.seen[v] {
			return "", valueError("Circular reference detected")
		}
		w.seen[v] = true
		defer delete(w.seen, v)
		return w.encodeDict(x, depth)
	case *listT:
		if w.seen[v] {
			return "", valueError("Circular reference detected")
		}
		w.seen[v] = true
		defer delete(w.seen, v)
		return w.encodeSeq(x.items, depth)
	case tupleT:
		if w.seen[v] {
			return "", valueError("Circular reference detected")
		}
		w.seen[v] = true
		defer delete(w.seen, v)
		return w.encodeSeq(x.items, depth)
	}
	return "", typeError("Object of type %s is not JSON serializable", TypeName(v))
}

// jsonKeyString converts a dict key the way the json module does.
func jsonKeyString(v Value) (string, bool, *Error) {
	switch x := v.(type) {
	case strT:
		return x.s, true, nil
	case intT:
		return x.n.String(), true, nil
	case boolT:
		if bool(x) {
			return "true", true, nil
		}
		return "false", true, nil
	case noneT:
		return "null", true, nil
	case floatT:
		f := float64(x)
		if math.IsInf(f, 1) {
			return "Infinity", true, nil
		}
		if math.IsInf(f, -1) {
			return "-Infinity", true, nil
		}
		if math.IsNaN(f) {
			return "NaN", true, nil
		}
		return formatFloatRepr(f), true, nil
	}
	return "", false, nil
}

// sortDictPairs sorts a dict's (key, value) pairs the way sorted(d.items())
// does, raising on unorderable key types.
func sortDictPairs(pairs []dictEntry) ([]dictEntry, *Error) {
	for i := 0; i+1 < len(pairs); i++ {
		a := tupleOf(pairs[i+1].key, pairs[i+1].val)
		b := tupleOf(pairs[i].key, pairs[i].val)
		_, ok, err := cmpValues(a, b)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, typeError("'<' not supported between instances of '%s' and '%s'",
				TypeName(pairs[i+1].key), TypeName(pairs[i].key))
		}
	}
	idx := make([]int, len(pairs))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		cmp, ok, err := cmpValues(tupleOf(pairs[idx[a]].key, pairs[idx[a]].val),
			tupleOf(pairs[idx[b]].key, pairs[idx[b]].val))
		return err == nil && ok && cmp < 0
	})
	sorted := make([]dictEntry, len(pairs))
	for i, ix := range idx {
		sorted[i] = pairs[ix]
	}
	return sorted, nil
}

// encodeDict implements _iterencode_dict with the item separator ", "
// (or "," plus a newline when indenting) and the key separator ": ".
func (w *jsonWriter) encodeDict(d *Dict, depth int) (string, *Error) {
	pairs := d.pairs()
	if w.sortKeys {
		var err *Error
		pairs, err = sortDictPairs(pairs)
		if err != nil {
			return "", err
		}
	}
	if len(pairs) == 0 {
		return "{}", nil
	}
	var b strings.Builder
	b.WriteByte('{')
	if w.hasIndent {
		b.WriteString("\n" + strings.Repeat(w.indent, depth+1))
	}
	itemSep := ", "
	if w.hasIndent {
		itemSep = ",\n" + strings.Repeat(w.indent, depth+1)
	}
	for i, p := range pairs {
		if i > 0 {
			b.WriteString(itemSep)
		}
		ks, ok, err := jsonKeyString(p.key)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", typeError("keys must be str, int, float, bool or None, not %s",
				TypeName(p.key))
		}
		b.WriteString(jsonEncodeString(ks))
		b.WriteString(": ")
		vs, err := w.encode(p.val, depth+1)
		if err != nil {
			return "", err
		}
		b.WriteString(vs)
	}
	if w.hasIndent {
		b.WriteString("\n" + strings.Repeat(w.indent, depth))
	}
	b.WriteByte('}')
	return b.String(), nil
}

func (w *jsonWriter) encodeSeq(items []Value, depth int) (string, *Error) {
	if len(items) == 0 {
		return "[]", nil
	}
	var b strings.Builder
	b.WriteByte('[')
	if w.hasIndent {
		b.WriteString("\n" + strings.Repeat(w.indent, depth+1))
	}
	itemSep := ", "
	if w.hasIndent {
		itemSep = ",\n" + strings.Repeat(w.indent, depth+1)
	}
	for i, item := range items {
		if i > 0 {
			b.WriteString(itemSep)
		}
		s, err := w.encode(item, depth+1)
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	if w.hasIndent {
		b.WriteString("\n" + strings.Repeat(w.indent, depth))
	}
	b.WriteByte(']')
	return b.String(), nil
}

// jsonEncodeString implements py_encode_basestring_ascii.
func jsonEncodeString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r >= 0x20 && r <= 0x7e {
				b.WriteRune(r)
			} else if r < 0x10000 {
				b.WriteString(`\u` + hex4(r))
			} else {
				n := r - 0x10000
				b.WriteString(`\u` + hex4((n>>10)+0xd800) + `\u` + hex4((n&0x3ff)+0xdc00))
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
