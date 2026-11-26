package jinja

import (
	"sort"
	"strings"
)

// pyPformat implements pprint.pformat with width 80, indent 1 and
// sort_dicts=True, for the values a template can hold.
func pyPformat(v Value, width, indentPerLevel, sortDicts int) string {
	p := &ppPrinter{width: width, indentPerLevel: indentPerLevel, sortDicts: sortDicts,
		seen: map[Value]bool{}}
	var b strings.Builder
	p.format(v, &b, 0, 0, 0)
	return b.String()
}

type ppPrinter struct {
	width          int
	indentPerLevel int
	sortDicts      int
	seen           map[Value]bool
}

// seenAt reports whether the value is on the formatting stack. Only
// values held by reference can take part in a cycle, so by-value types
// are never tracked; the original identifies objects by id.
func (p *ppPrinter) seenAt(v Value) bool {
	switch v.(type) {
	case *Dict, *listT:
		return p.seen[v]
	}
	return false
}

// seenAdd marks a value as being formatted.
func (p *ppPrinter) seenAdd(v Value) {
	switch v.(type) {
	case *Dict, *listT:
		p.seen[v] = true
	}
}

// seenDel unmarks a value after it was formatted.
func (p *ppPrinter) seenDel(v Value) {
	switch v.(type) {
	case *Dict, *listT:
		delete(p.seen, v)
	}
}

// safeRepr implements _safe_repr.
func (p *ppPrinter) safeRepr(v Value, level int) (string, bool) {
	switch x := v.(type) {
	case *Dict:
		if x.Len() == 0 {
			return "{}", true
		}
		if p.seenAt(v) {
			return ppRecursion(v), false
		}
		p.seenAdd(v)
		defer p.seenDel(v)
		pairs := x.pairs()
		if p.sortDicts == 1 {
			pairs = ppSortedItems(pairs)
		}
		readable := true
		parts := make([]string, 0, len(pairs))
		for _, pr := range pairs {
			kr, kread := p.safeRepr(pr.key, level+1)
			vr, vread := p.safeRepr(pr.val, level+1)
			parts = append(parts, kr+": "+vr)
			readable = readable && kread && vread
		}
		return "{" + strings.Join(parts, ", ") + "}", readable
	case *listT:
		if len(x.items) == 0 {
			return "[]", true
		}
		if p.seenAt(v) {
			return ppRecursion(v), false
		}
		p.seenAdd(v)
		defer p.seenDel(v)
		readable := true
		parts := make([]string, 0, len(x.items))
		for _, item := range x.items {
			r, rd := p.safeRepr(item, level+1)
			parts = append(parts, r)
			readable = readable && rd
		}
		return "[" + strings.Join(parts, ", ") + "]", readable
	case tupleT:
		if len(x.items) == 0 {
			return "()", true
		}
		if p.seenAt(v) {
			return ppRecursion(v), false
		}
		p.seenAdd(v)
		defer p.seenDel(v)
		readable := true
		parts := make([]string, 0, len(x.items))
		for _, item := range x.items {
			r, rd := p.safeRepr(item, level+1)
			parts = append(parts, r)
			readable = readable && rd
		}
		if len(x.items) == 1 {
			return "(" + parts[0] + ",)", readable
		}
		return "(" + strings.Join(parts, ", ") + ")", readable
	}
	return Repr(v), true
}

func ppRecursion(v Value) string {
	return "<Recursion on " + TypeName(v) + " with id=...>"
}

// ppSortedItems sorts dict items the way _safe_tuple does, falling
// back to the type name when the keys do not order.
func ppSortedItems(pairs []dictEntry) []dictEntry {
	out := make([]dictEntry, len(pairs))
	copy(out, pairs)
	sort.SliceStable(out, func(a, b int) bool {
		cmp, ok, err := cmpValues(out[a].key, out[b].key)
		if err == nil && ok {
			return cmp < 0
		}
		ta, tb := TypeName(out[a].key), TypeName(out[b].key)
		if ta != tb {
			return ta < tb
		}
		return Repr(out[a].key) < Repr(out[b].key)
	})
	return out
}

// format implements PrettyPrinter._format.
func (p *ppPrinter) format(v Value, b *strings.Builder, indent, allowance, level int) {
	if p.seenAt(v) {
		b.WriteString(ppRecursion(v))
		return
	}
	rep, _ := p.safeRepr(v, level)
	maxWidth := p.width - indent - allowance
	if len(rep) > maxWidth {
		switch x := v.(type) {
		case *Dict:
			p.seenAdd(v)
			p.pprintDict(x, b, indent, allowance+1, level)
			p.seenDel(v)
			return
		case *listT:
			p.seenAdd(v)
			b.WriteByte('[')
			p.formatItems(x.items, b, indent, allowance+1, level)
			b.WriteByte(']')
			p.seenDel(v)
			return
		case tupleT:
			p.seenAdd(v)
			endchar := ")"
			if len(x.items) == 1 {
				endchar = ",)"
			}
			b.WriteByte('(')
			p.formatItems(x.items, b, indent, allowance+len(endchar), level)
			b.WriteString(endchar)
			p.seenDel(v)
			return
		}
	}
	b.WriteString(rep)
}

func (p *ppPrinter) pprintDict(d *Dict, b *strings.Builder, indent, allowance, level int) {
	b.WriteByte('{')
	length := d.Len()
	if length > 0 {
		pairs := d.pairs()
		if p.sortDicts == 1 {
			pairs = ppSortedItems(pairs)
		}
		p.formatDictItems(pairs, b, indent, allowance+1, level)
	}
	b.WriteByte('}')
}

func (p *ppPrinter) formatDictItems(pairs []dictEntry, b *strings.Builder, indent, allowance, level int) {
	indent += p.indentPerLevel
	delimnl := ",\n" + strings.Repeat(" ", indent)
	lastIndex := len(pairs) - 1
	for i, pr := range pairs {
		last := i == lastIndex
		rep, _ := p.safeRepr(pr.key, level)
		b.WriteString(rep)
		b.WriteString(": ")
		allow := 1
		if last {
			allow = allowance
		}
		p.format(pr.val, b, indent+len(rep)+2, allow, level)
		if !last {
			b.WriteString(delimnl)
		}
	}
}

func (p *ppPrinter) formatItems(items []Value, b *strings.Builder, indent, allowance, level int) {
	indent += p.indentPerLevel
	delimnl := ",\n" + strings.Repeat(" ", indent)
	delim := ""
	for i, ent := range items {
		last := i == len(items)-1
		b.WriteString(delim)
		delim = delimnl
		allow := 1
		if last {
			allow = allowance
		}
		p.format(ent, b, indent, allow, level)
	}
}
