package ast

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/mozilla/nunjucks/internal/jsval"
)

// Dump returns the tree as indented text, one node per line, with the fields
// that are not nodes written next to their node. It replaces the tree printer
// of the original and is used to inspect a parse.
func Dump(n Node) string {
	var b strings.Builder
	dumpNode(&b, n, 0)
	return b.String()
}

func dumpNode(b *strings.Builder, n Node, depth int) {
	indent := strings.Repeat("  ", depth)
	if n == nil {
		b.WriteString(indent + "nil\n")
		return
	}

	b.WriteString(indent + n.Typename())
	for _, part := range dumpFields(n) {
		b.WriteString(" " + part)
	}
	b.WriteString("\n")

	v := reflect.ValueOf(n).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fv := v.Field(i)
		switch {
		case fv.Type() == nodeType:
			if fv.IsNil() {
				continue
			}
			b.WriteString(indent + "  [" + strings.ToLower(field.Name) + "]\n")
			dumpNode(b, fv.Interface().(Node), depth+2)
		case fv.Type() == nodeSliceType:
			for j := 0; j < fv.Len(); j++ {
				if fv.Index(j).IsNil() {
					continue
				}
				dumpNode(b, fv.Index(j).Interface().(Node), depth+1)
			}
		}
	}
}

// dumpFields returns the values of the fields of a node that are not nodes.
func dumpFields(n Node) []string {
	var parts []string
	switch node := n.(type) {
	case *Symbol:
		parts = append(parts, node.Value)
	case *Literal:
		parts = append(parts, fmt.Sprintf("%q", jsval.ToString(node.Value)))
	case *CompareOperand:
		parts = append(parts, node.Type)
	case *Import:
		parts = append(parts, "withContext="+dumpValue(node.WithContext))
	case *FromImport:
		parts = append(parts, "withContext="+dumpValue(node.WithContext))
	case *Include:
		parts = append(parts, "ignoreMissing="+dumpValue(node.IgnoreMissing))
	}
	return parts
}

// dumpValue writes a value that is not a node.
func dumpValue(v jsval.Value) string {
	if v == nil {
		return "unset"
	}
	return jsval.ToString(v)
}
