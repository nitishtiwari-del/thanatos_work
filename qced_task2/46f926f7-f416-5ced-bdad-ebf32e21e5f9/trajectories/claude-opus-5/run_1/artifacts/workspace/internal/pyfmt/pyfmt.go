// Package pyfmt reproduces CPython's `%` operator on str, restricted to the
// argument kinds that pylatexenc ever passes to it: a tuple of strings or a
// mapping from string to string.
//
// What matters for the port is that a format succeeds with exactly the same
// result as in Python, and that it fails with exactly the same exception class
// (latex2text catches TypeError and ValueError but lets a KeyError through).
package pyfmt

import (
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
)

// Args is the right operand of the `%` operator: either a Tuple or a Dict.
type Args interface {
	isArgs()
}

// Tuple is a Python tuple of strings.
type Tuple []string

func (Tuple) isArgs() {}

// Dict is a Python dict mapping strings to strings, in insertion order.
type Dict struct {
	keys []string
	m    map[string]string
}

func (*Dict) isArgs() {}

// NewDict returns an empty ordered dictionary.
func NewDict() *Dict {
	return &Dict{m: map[string]string{}}
}

// Set inserts or replaces a key, preserving the original insertion order.
func (d *Dict) Set(key, value string) {
	if _, ok := d.m[key]; !ok {
		d.keys = append(d.keys, key)
	}
	d.m[key] = value
}

// Repr renders the dictionary the way Python's repr() does.
func (d *Dict) Repr() string {
	parts := make([]string, 0, len(d.keys))
	for _, k := range d.keys {
		parts = append(parts, pystr.Repr(k)+": "+pystr.Repr(d.m[k]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func typeErr(msg string) error {
	return &pylatexenc.BuiltinError{Class: "TypeError", Message: msg}
}

func valueErr(msg string) error {
	return &pylatexenc.BuiltinError{Class: "ValueError", Message: msg}
}

func keyErr(key string) error {
	return &pylatexenc.BuiltinError{Class: "KeyError", Message: pystr.Repr(key)}
}

// value is one argument of the format operation: either a plain string or the
// whole mapping (which is what Python passes when a non-keyed conversion is
// applied to a mapping right operand).
type value struct {
	str    string
	dict   *Dict
	isDict bool
}

// asStr is what Python's str() of the argument yields; for a dict that is the
// same as its repr().
func (v value) asStr() string {
	if v.isDict {
		return v.dict.Repr()
	}
	return v.str
}

// asRepr is what Python's repr() of the argument yields.
func (v value) asRepr() string {
	if v.isDict {
		return v.dict.Repr()
	}
	return pystr.Repr(v.str)
}

func (v value) typeName() string {
	if v.isDict {
		return "dict"
	}
	return "str"
}

// Format implements `format % args`.
func Format(format string, args Args) (string, error) {
	f := []rune(format)
	tuple, isTuple := args.(Tuple)
	dict, isDict := args.(*Dict)

	// CPython tracks the argument index with the sentinels -2/-1 when the right
	// operand is not a tuple, which lets exactly one non-keyed conversion
	// consume the whole object.
	arglen := -1
	argidx := -2
	if isTuple {
		arglen = len(tuple)
		argidx = 0
	}

	nextArg := func() (value, error) {
		if argidx < arglen {
			if arglen < 0 {
				argidx++
				return value{dict: dict, isDict: true}, nil
			}
			v := tuple[argidx]
			argidx++
			return value{str: v}, nil
		}
		return value{}, typeErr("not enough arguments for format string")
	}

	var b strings.Builder
	i := 0
	for i < len(f) {
		if f[i] != '%' {
			b.WriteRune(f[i])
			i++
			continue
		}
		i++
		if i >= len(f) {
			return "", valueErr("incomplete format")
		}

		var arg value
		haveArg := false

		// Mapping key.
		if f[i] == '(' {
			if !isDict {
				return "", typeErr("format requires a mapping")
			}
			depth := 1
			j := i + 1
			start := j
			for j < len(f) && depth > 0 {
				switch f[j] {
				case '(':
					depth++
				case ')':
					depth--
				}
				j++
			}
			if depth > 0 {
				return "", valueErr("incomplete format key")
			}
			key := string(f[start : j-1])
			v, ok := dict.m[key]
			if !ok {
				return "", keyErr(key)
			}
			arg = value{str: v}
			haveArg = true
			i = j
		}

		// Flags.
		flagMinus, flagZero := false, false
	flags:
		for i < len(f) {
			switch f[i] {
			case '-':
				flagMinus = true
			case '+', ' ', '#':
				// Accepted and irrelevant for the conversions we support.
			case '0':
				flagZero = true
			default:
				break flags
			}
			i++
		}

		// Width.
		width := -1
		if i < len(f) && f[i] == '*' {
			i++
			return "", typeErr("* wants int")
		}
		for i < len(f) && f[i] >= '0' && f[i] <= '9' {
			if width < 0 {
				width = 0
			}
			width = width*10 + int(f[i]-'0')
			i++
		}

		// Precision.
		precision := -1
		if i < len(f) && f[i] == '.' {
			i++
			precision = 0
			if i < len(f) && f[i] == '*' {
				return "", typeErr("* wants int")
			}
			for i < len(f) && f[i] >= '0' && f[i] <= '9' {
				precision = precision*10 + int(f[i]-'0')
				i++
			}
		}

		// Length modifier (ignored, as in CPython).
		if i < len(f) && (f[i] == 'h' || f[i] == 'l' || f[i] == 'L') {
			i++
		}

		if i >= len(f) {
			return "", valueErr("incomplete format")
		}
		conv := f[i]
		i++

		if conv == '%' {
			b.WriteByte('%')
			continue
		}

		if !haveArg {
			v, err := nextArg()
			if err != nil {
				return "", err
			}
			arg = v
		}

		switch conv {
		case 's', 'r', 'a':
			var s string
			switch conv {
			case 'r':
				s = arg.asRepr()
			case 'a':
				s = toASCII(arg.asRepr())
			default:
				s = arg.asStr()
			}
			if precision >= 0 {
				s = truncate(s, precision)
			}
			b.WriteString(pad(s, width, flagMinus, flagZero))
		case 'd', 'i', 'u':
			return "", typeErr("%" + string(conv) + " format: a real number is required, not " + arg.typeName())
		case 'e', 'E', 'f', 'F', 'g', 'G':
			return "", typeErr("must be real number, not " + arg.typeName())
		case 'x', 'X', 'o':
			return "", typeErr("%" + string(conv) + " format: an integer is required, not " + arg.typeName())
		case 'c':
			if arg.isDict || pystr.RuneLen(arg.str) != 1 {
				return "", typeErr("%c requires an integer in range(0x110000) or a single character")
			}
			b.WriteString(pad(arg.str, width, flagMinus, flagZero))
		default:
			return "", valueErr("unsupported format character '" + string(conv) +
				"' (0x" + strconv.FormatInt(int64(conv), 16) + ") at index " + strconv.Itoa(i-1))
		}
	}

	if argidx < arglen && !isDict {
		return "", typeErr("not all arguments converted during string formatting")
	}

	return b.String(), nil
}

func truncate(s string, n int) string {
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n])
}

func pad(s string, width int, left, zero bool) string {
	if width < 0 {
		return s
	}
	n := pystr.RuneLen(s)
	if n >= width {
		return s
	}
	fill := " "
	if zero && !left {
		fill = "0"
	}
	padding := strings.Repeat(fill, width-n)
	if left {
		return s + strings.Repeat(" ", width-n)
	}
	return padding + s
}

// toASCII escapes the non-ASCII code points of an already computed repr, which
// is what Python's ascii() does.
func toASCII(r string) string {
	var b strings.Builder
	for _, ch := range r {
		if ch < 0x80 {
			b.WriteRune(ch)
			continue
		}
		if ch <= 0xffff {
			b.WriteString("\\u" + leftPadHex(ch, 4))
		} else {
			b.WriteString("\\U" + leftPadHex(ch, 8))
		}
	}
	return b.String()
}

func leftPadHex(r rune, n int) string {
	h := strconv.FormatInt(int64(r), 16)
	for len(h) < n {
		h = "0" + h
	}
	return h
}
