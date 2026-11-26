package jsval

import (
	"fmt"
	"strings"
)

// Stringify renders v exactly as JavaScript's JSON.stringify(v, null, indent)
// would. indent is the number of spaces; 0 renders compactly.
func Stringify(v Value, indent int) (string, error) {
	var sb strings.Builder
	if err := writeValue(&sb, v, indent, 0, 0); err != nil {
		return "", err
	}
	return sb.String(), nil
}

// Quote renders s the way JSON.stringify quotes a string: the same escapes,
// without HTML escaping and keeping non-ASCII characters as they are.
func Quote(s string) string {
	var sb strings.Builder
	writeJSONString(&sb, s)
	return sb.String()
}

// MustStringify is Stringify for values that cannot fail to serialize.
func MustStringify(v Value, indent int) string {
	s, err := Stringify(v, indent)
	if err != nil {
		panic("jsval: " + err.Error())
	}
	return s
}

const maxDepth = 256

func writeValue(sb *strings.Builder, v Value, indent, depth int, pos int) error {
	if depth > maxDepth {
		return fmt.Errorf("jsval: value nests too deeply to serialize")
	}
	switch x := v.(type) {
	case nil:
		sb.WriteString("null")
	case bool:
		if x {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
	case float64:
		if IsFinite(x) {
			sb.WriteString(formatNumber(x))
		} else {
			sb.WriteString("null")
		}
	case string:
		writeJSONString(sb, x)
	case *Obj:
		return writeObj(sb, x, indent, depth)
	case *Arr:
		return writeArr(sb, x, indent, depth)
	default:
		return fmt.Errorf("jsval: cannot serialize value of type %T", v)
	}
	return nil
}

func writeObj(sb *strings.Builder, o *Obj, indent, depth int) error {
	if o == nil || len(o.entries) == 0 {
		sb.WriteString("{}")
		return nil
	}
	if indent == 0 {
		sb.WriteString("{")
		for i, e := range o.Entries() {
			if i > 0 {
				sb.WriteString(",")
			}
			writeJSONString(sb, e.Key)
			sb.WriteString(":")
			if err := writeValue(sb, e.Val, indent, depth+1, 0); err != nil {
				return err
			}
		}
		sb.WriteString("}")
		return nil
	}
	sb.WriteString("{\n")
	for i, e := range o.Entries() {
		if i > 0 {
			sb.WriteString(",\n")
		}
		writeIndent(sb, indent, depth+1)
		writeJSONString(sb, e.Key)
		sb.WriteString(": ")
		if err := writeValue(sb, e.Val, indent, depth+1, 0); err != nil {
			return err
		}
	}
	sb.WriteString("\n")
	writeIndent(sb, indent, depth)
	sb.WriteString("}")
	return nil
}

func writeArr(sb *strings.Builder, a *Arr, indent, depth int) error {
	if a == nil || len(a.Items) == 0 {
		sb.WriteString("[]")
		return nil
	}
	if indent == 0 {
		sb.WriteString("[")
		for i, item := range a.Items {
			if i > 0 {
				sb.WriteString(",")
			}
			if err := writeValue(sb, item, indent, depth+1, 0); err != nil {
				return err
			}
		}
		sb.WriteString("]")
		return nil
	}
	sb.WriteString("[\n")
	for i, item := range a.Items {
		if i > 0 {
			sb.WriteString(",\n")
		}
		writeIndent(sb, indent, depth+1)
		if err := writeValue(sb, item, indent, depth+1, 0); err != nil {
			return err
		}
	}
	sb.WriteString("\n")
	writeIndent(sb, indent, depth)
	sb.WriteString("]")
	return nil
}

func writeIndent(sb *strings.Builder, indent, depth int) {
	for i := 0; i < indent*depth; i++ {
		sb.WriteByte(' ')
	}
}

// writeJSONString escapes s the way JSON.stringify does: quote, backslash and
// control characters are escaped, lone surrogates become \udXXX escapes
// (well-formed stringify), and every other character stays literal.
func writeJSONString(sb *strings.Builder, s string) {
	sb.WriteByte('"')
	u := UTF16Of(s)
	for i := 0; i < len(u); i++ {
		c := u[i]
		switch {
		case c == '"':
			sb.WriteString("\\\"")
		case c == '\\':
			sb.WriteString("\\\\")
		case c == '\n':
			sb.WriteString("\\n")
		case c == '\r':
			sb.WriteString("\\r")
		case c == '\t':
			sb.WriteString("\\t")
		case c == '\b':
			sb.WriteString("\\b")
		case c == '\f':
			sb.WriteString("\\f")
		case c < 0x20:
			sb.WriteString(fmt.Sprintf("\\u%04x", c))
		case c >= 0xD800 && c <= 0xDBFF && i+1 < len(u) && u[i+1] >= 0xDC00 && u[i+1] <= 0xDFFF:
			sb.WriteString(wtf8Encode(rune(0x10000 + (rune(c)-0xD800)<<10 + (rune(u[i+1]) - 0xDC00))))
			i++
		case c >= 0xD800 && c <= 0xDFFF:
			sb.WriteString(fmt.Sprintf("\\u%04x", c))
		default:
			sb.WriteString(wtf8Encode(rune(c)))
		}
	}
	sb.WriteByte('"')
}
