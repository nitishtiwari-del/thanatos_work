package jinja

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// filterReplace implements do_replace.
func filterReplace(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	sV, _ := kw.Get(mkStr("s"))
	oldV, _ := kw.Get(mkStr("old"))
	newV, _ := kw.Get(mkStr("new"))
	count := -1
	if v, ok := kw.Get(mkStr("count")); ok && v != nil && !isNone(v) {
		if n, err := indexValue(v); err == nil {
			count = int(n)
		}
	}
	if !c.evalCtx.autoescape() {
		s, err := softStrValue(sV)
		if err != nil {
			return nil, err
		}
		o, err := softStrValue(oldV)
		if err != nil {
			return nil, err
		}
		n, err := softStrValue(newV)
		if err != nil {
			return nil, err
		}
		return strWrap(s.(strT).esc, strings.Replace(s.(strT).s, o.(strT).s, n.(strT).s, count)), nil
	}
	// autoescape: s = escape(s) or soft_str(s)
	sEsc := hasHTML(sV)
	o, err := softStrValue(oldV)
	if err != nil {
		return nil, err
	}
	n, err := softStrValue(newV)
	if err != nil {
		return nil, err
	}
	var sStr strT
	if hasHTML(oldV) || (hasHTML(newV) && !sEsc) {
		// s = escape(s)
		ev, err := escapeValue(sV)
		if err != nil {
			return nil, err
		}
		sStr = ev.(strT)
	} else {
		// s = soft_str(s)
		sv, err := softStrValue(sV)
		if err != nil {
			return nil, err
		}
		sStr = sv.(strT)
	}
	// s.replace(old, new, count); a Markup value escapes the new text
	nw := n.(strT).s
	if sStr.esc && !n.(strT).esc {
		nw = escapeHTML(nw)
	}
	return strWrap(sStr.esc, strings.Replace(sStr.s, o.(strT).s, nw, count)), nil
}

// filterCenter implements do_center.
func filterCenter(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	width := int64(80)
	if v, ok := kw.Get(mkStr("width")); ok && v != nil && !isNone(v) {
		if n, err2 := indexValue(v); err2 == nil {
			width = n
		}
	}
	return strWrap(s.(strT).esc, pyCenter(s.(strT).s, width)), nil
}

// filterWordcount implements do_wordcount.
func filterWordcount(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	count := 0
	for _, w := range splitWords(s.(strT).s) {
		_ = w
		count++
	}
	return mkInt(big.NewInt(int64(count))), nil
}

// splitWords mirrors the \w+ regex findall.
func splitWords(s string) []string {
	var out []string
	i := 0
	for i < len(s) {
		if isWordRune(runeOfAt(s, i)) {
			j := i
			for j < len(s) && isWordRune(runeOfAt(s, j)) {
				j += runeLenAt(s, j)
			}
			out = append(out, s[i:j])
			i = j
		} else {
			i += runeLenAt(s, i)
		}
	}
	return out
}

func runeOfAt(s string, i int) rune {
	if i >= len(s) {
		return 0
	}
	r, _ := decodeRune(s[i:])
	return r
}

func runeLenAt(s string, i int) int {
	if i >= len(s) {
		return 1
	}
	_, size := decodeRune(s[i:])
	return size
}

func isWordRune(r rune) bool {
	return isAlnumRune(r) || r == '_'
}

// filterFilesizeformat implements do_filesizeformat.
func filterFilesizeformat(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	binary := kwBool(kw, "binary")
	fv, err := toFloatValue(pos[0])
	if err != nil {
		return nil, err
	}
	b := 0.0
	switch x := fv.(type) {
	case floatT:
		b = float64(x)
	case intT:
		fl, _ := new(big.Float).SetInt(x.n).Float64()
		b = fl
	default:
		return nil, typeError("float() argument must be a string or a real number, not '%s'", TypeName(pos[0]))
	}
	base := 1000.0
	prefixes := []string{"kB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"}
	if binary {
		base = 1024.0
		prefixes = []string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB", "ZiB", "YiB"}
	}
	if b == 1 {
		return mkStr("1 Byte"), nil
	}
	if b < base {
		return mkStr(itoa(int(b)) + " Bytes"), nil
	}
	unit := base * base
	prefix := prefixes[0]
	for i, p := range prefixes {
		unit = math.Pow(base, float64(i+2))
		if b < unit {
			return mkStr(formatFloat1(base*b/unit) + " " + p), nil
		}
		prefix = p
	}
	return mkStr(formatFloat1(base*b/unit) + " " + prefix), nil
}

// formatFloat1 renders a float with the %.1f conversion.
func formatFloat1(f float64) string {
	return strconv.FormatFloat(f, 'f', 1, 64)
}

// filterRound implements do_round.
func filterRound(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	precision := int64(0)
	if p, ok := kw.Get(mkStr("precision")); ok && p != nil && !isNone(p) {
		if n, err := indexValue(p); err == nil {
			precision = n
		}
	}
	method := "common"
	if m, ok := kw.Get(mkStr("method")); ok && m != nil && !isNone(m) {
		method = strOf(m)
	}
	if method != "common" && method != "ceil" && method != "floor" {
		return nil, filterArgError("method must be common, ceil or floor")
	}
	switch x := v.(type) {
	case intT:
		return roundIntFilter(x, precision, method)
	case boolT:
		return roundIntFilter(intT{n: big.NewInt(b2i(bool(x)))}, precision, method)
	case floatT:
		if method == "common" {
			r, rerr := pyRoundFloat(float64(x), int(precision))
			if rerr != nil {
				return nil, rerr
			}
			return Float(r), nil
		}
		return roundFloatFilter(float64(x), int(precision), method)
	}
	return nil, typeError("type %s doesn't define __round__ method", TypeName(v))
}

// py10Pow mirrors Python's 10**precision as used by do_round: an exact
// int for a nonnegative exponent, a float otherwise (0.0 once it
// underflows, exactly like float pow).
func py10PowFloat(precision int) (float64, *Error) {
	if precision >= 0 {
		f, ok := bigToFloat(pow10Big(precision))
		if !ok {
			return 0, overflowError("int too large to convert to float")
		}
		return f, nil
	}
	p := -precision
	if p > 340 {
		return 0, nil
	}
	f, _ := new(big.Rat).SetFrac(big.NewInt(1), pow10Big(p)).Float64()
	return f, nil
}

// roundFloatFilter implements do_round's ceil and floor methods for a
// float value: func(value * 10**precision) / 10**precision.
func roundFloatFilter(f float64, precision int, method string) (Value, *Error) {
	scale, err := py10PowFloat(precision)
	if err != nil {
		return nil, err
	}
	scaled := f * scale
	var num float64
	if method == "ceil" {
		num = math.Ceil(scaled)
	} else {
		num = math.Floor(scaled)
	}
	if scale == 0 {
		return nil, zeroDiv("float division by zero")
	}
	return floatT(num / scale), nil
}

// roundIntFilter implements do_round for integer values.
func roundIntFilter(n intT, precision int64, method string) (Value, *Error) {
	if method == "common" {
		return bigRoundInt(n.n, int(precision))
	}
	if precision >= 0 {
		// value * 10**precision is an int, ceil and floor of an int are
		// the int, and int / int is true division.
		scaled := new(big.Int).Mul(n.n, pow10Big(int(precision)))
		return trueDivBig(scaled, pow10Big(int(precision)))
	}
	// A negative precision makes 10**precision a float, so the whole
	// expression runs in floats.
	f, ok := bigToFloat(n.n)
	if !ok {
		return nil, overflowError("int too large to convert to float")
	}
	return roundFloatFilter(f, int(precision), method)
}

// filterFormat implements do_format.
func filterFormat(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	args := pos[1:]
	if len(args) > 0 && kw.Len() > 0 {
		return nil, filterArgError("can't handle positional and keyword arguments at the same time")
	}
	var val Value = tupleT{items: args}
	if kw.Len() > 0 {
		val = kw
	}
	out, err2 := pyPercentFormat(s.(strT), val)
	if err2 != nil {
		return nil, err2
	}
	return strWrap(s.(strT).esc, out.(strT).s), nil
}
