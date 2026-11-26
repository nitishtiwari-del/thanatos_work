package jinja

import (
	"math"
	"strconv"
	"strings"
)

// newGenerator builds a generator value, like the generator functions
// and generator expressions the original's filters return.
func newGenerator(next func() (Value, bool, *Error)) Value {
	return &genT{next: next, typeName: "generator"}
}

// iterableOf collects the items of an iterable value eagerly.
func iterableOf(c *Context, v Value) ([]Value, *Error) {
	items, ok, err := iterableItems(v, true)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, typeError("'%s' object is not iterable", TypeName(v))
	}
	return items, nil
}

// toFloatValue implements the float() conversion.
func toFloatValue(v Value) (Value, *Error) {
	return pyFloat(v)
}

// toIntValue implements the int() conversion without a base.
func toIntValue(v Value) (Value, *Error) {
	return pyInt(v, 10)
}

// indexValue reads an index argument the way slicing and filters do.
func indexValue(v Value) (int64, *Error) {
	i, err := toIndex(v)
	if err != nil {
		return 0, err
	}
	return int64(i), nil
}

// intOfFloat implements int(float(value)).
// intOfFloat implements int(value): truncating a float towards zero.
func intOfFloat(v Value) (Value, *Error) {
	f, err := pyFloat(v)
	if err != nil {
		return nil, err
	}
	return floatTruncToInt(float64(f.(floatT)))
}

// floatTruncToInt truncates a float towards zero, like int().
func floatTruncToInt(f float64) (Value, *Error) {
	if math.IsNaN(f) {
		return nil, valueError("cannot convert float NaN to integer")
	}
	if math.IsInf(f, 0) {
		return nil, overflowError("cannot convert float infinity to integer")
	}
	return mkInt(bigFromFloat(math.Trunc(f))), nil
}

// parseIntBase parses an integer with a base for the int filter.
func parseIntBase(s string, base int) (Value, *Error) {
	return parsePyInt(s, base)
}

// pyCenter implements str.center.
func pyCenter(s string, width int64) string {
	n := int64(len([]rune(s)))
	if n >= width {
		return s
	}
	total := width - n
	left := total / 2
	right := total - left
	return strings.Repeat(" ", int(left)) + s + strings.Repeat(" ", int(right))
}

// decodeRune decodes one rune from a byte position.
func decodeRune(s string) (rune, int) {
	r := []rune(s)
	if len(r) == 0 {
		return 0, 1
	}
	return r[0], len(string(r[0]))
}

// goFormatFloat wraps strconv.FormatFloat.
func goFormatFloat(f float64, fmt byte, prec, size int) string {
	return strconvFormat(f, fmt, prec, size)
}

// strconvFormat formats a float like Python's float formatting.
func strconvFormat(f float64, fmt byte, prec, size int) string {
	return strconv.FormatFloat(f, fmt, prec, 64)
}

// strconvParseFloat wraps strconv.ParseFloat.
func strconvParseFloat(s string) (float64, *Error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, valueError("could not convert string to float: %s", s)
	}
	return f, nil
}

// pyRoundFloat implements round(value, precision) for floats.
func pyRoundFloat(f float64, nd int) (float64, *Error) {
	v, err := floatRoundDigits(f, nd)
	if err != nil {
		return 0, err
	}
	ft, ok := v.(floatT)
	if !ok {
		return 0, nil
	}
	return float64(ft), nil
}

// escapeValue implements markupsafe.escape.
func escapeValue(v Value) (Value, *Error) {
	if s, ok := v.(strT); ok {
		if s.esc {
			return s, nil
		}
		return mkMk(escapeHTML(s.s)), nil
	}
	if hasHTML(v) {
		return softStr(v), nil
	}
	s, err := strOfErr(v)
	if err != nil {
		return nil, err
	}
	return mkMk(escapeHTML(s)), nil
}

// reversedOf builds a reversed view for the last filter.
func reversedOf(v Value) (Value, *Error) {
	items, ok, err := iterableItems(v, true)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, typeError("argument to reversed() must be a sequence")
	}
	out := make([]Value, 0, len(items))
	for i := len(items) - 1; i >= 0; i-- {
		out = append(out, items[i])
	}
	return &listT{items: out}, nil
}

// hasBuiltinAttr reports whether getattr finds the name on the value.
func hasBuiltinAttr(obj Value, name string) bool {
	if _, isLoop := obj.(*loopT); isLoop && hasLoopAttrName(name) {
		return true
	}
	_, ok, _ := builtinGetattr(obj, name)
	return ok
}

// hasLoopAttrName reports whether the name is a LoopContext property.
func hasLoopAttrName(name string) bool {
	switch name {
	case "index", "index0", "revindex", "revindex0", "first", "last",
		"length", "depth", "depth0", "previtem", "nextitem":
		return true
	}
	return false
}

var _ = math.Abs
