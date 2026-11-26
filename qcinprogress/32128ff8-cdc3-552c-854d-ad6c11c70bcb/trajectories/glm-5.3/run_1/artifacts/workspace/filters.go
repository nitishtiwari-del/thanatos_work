package jinja

import (
	"math"
	"math/big"
	"strings"
)

// registerBuiltinFilters installs the built-in filters the way
// defaults.py builds the FILTERS mapping.
func registerBuiltinFilters(e *Environment) {
	f := func(name string, impl func(c *Context, pos []Value, kw *Dict) (Value, *Error), sigSpec *pySignature) {
		e.filters[name] = &builtinFunc{name: name, impl: impl, sig: sigSpec}
	}
	oneArg := func(name, param string) *pySignature { return sig(name, required(param)) }
	f("abs", filterAbs, cSig("abs", "onearg", required("value")))
	f("attr", filterAttr, sigI("do_attr", "environment", required("obj"), required("name")))
	f("batch", filterBatch, sig("do_batch", required("value"), required("linecount"), opt("fill_with", nil)))
	f("capitalize", filterCapitalize, oneArg("do_capitalize", "s"))
	f("center", filterCenter, sig("do_center", required("value"), opt("width", newInt(80))))
	f("count", filterLength, cSig("len", "onearg", required("value")))
	f("d", filterDefault, sig("do_default", required("value"), opt("default_value", mkStr("")), opt("boolean", boolT(false))))
	f("default", filterDefault, sig("do_default", required("value"), opt("default_value", mkStr("")), opt("boolean", boolT(false))))
	f("dictsort", filterDictsort, sig("do_dictsort", required("value"),
		opt("case_sensitive", boolT(false)), opt("by", mkStr("key")), opt("reverse", boolT(false))))
	f("e", filterEscape, oneArg("escape", "value"))
	f("escape", filterEscape, oneArg("escape", "value"))
	f("filesizeformat", filterFilesizeformat, sig("do_filesizeformat", required("value"), opt("binary", boolT(false))))
	f("first", filterFirst, sigI("sync_do_first", "environment", required("seq")))
	f("float", filterFloat, sig("do_float", required("value"), opt("default", Float(0))))
	f("forceescape", filterForceescape, oneArg("do_forceescape", "value"))
	f("format", filterFormat, sigVar("do_format", "value", false))
	f("groupby", filterGroupby, sigI("sync_do_groupby", "environment", required("value"), required("attribute"),
		opt("default", nil), opt("case_sensitive", boolT(false))))
	f("indent", filterIndent, sig("do_indent", required("s"), opt("width", newInt(4)),
		opt("first", boolT(false)), opt("blank", boolT(false))))
	f("int", filterInt, sig("do_int", required("value"), opt("default", newInt(0)), opt("base", newInt(10))))
	f("items", filterItems, oneArg("do_items", "value"))
	f("join", filterJoin, sigI("sync_do_join", "eval_ctx", required("value"), opt("d", mkStr("")), opt("attribute", nil)))
	f("last", filterLast, sigI("do_last", "environment", required("seq")))
	f("length", filterLength, cSig("len", "onearg", required("value")))
	f("list", filterList, oneArg("sync_do_list", "value"))
	f("lower", filterLower, oneArg("do_lower", "s"))
	f("map", filterMap, sigVarI("sync_do_map", "context", "value"))
	f("max", filterMax, sigI("do_max", "environment", required("value"), opt("case_sensitive", boolT(false)), opt("attribute", nil)))
	f("min", filterMin, sigI("do_min", "environment", required("value"), opt("case_sensitive", boolT(false)), opt("attribute", nil)))
	f("pprint", filterPprint, oneArg("do_pprint", "value"))
	f("reject", filterReject, sigVarI("sync_do_reject", "context", "value"))
	f("rejectattr", filterRejectattr, sigVarI("sync_do_rejectattr", "context", "value"))
	f("replace", filterReplace, sigI("do_replace", "eval_ctx", required("s"), required("old"), required("new"), opt("count", nil)))
	f("reverse", filterReverse, oneArg("do_reverse", "value"))
	f("round", filterRound, sig("do_round", required("value"), opt("precision", newInt(0)), opt("method", mkStr("common"))))
	f("safe", filterSafe, oneArg("do_mark_safe", "value"))
	f("select", filterSelect, sigVarI("sync_do_select", "context", "value"))
	f("selectattr", filterSelectattr, sigVarI("sync_do_selectattr", "context", "value"))
	f("slice", filterSlice, sig("sync_do_slice", required("value"), required("slices"), opt("fill_with", nil)))
	f("sort", filterSort, sigI("do_sort", "environment", required("value"), opt("reverse", boolT(false)),
		opt("case_sensitive", boolT(false)), opt("attribute", nil)))
	f("string", filterString, oneArg("soft_str", "value"))
	f("striptags", filterStriptags, oneArg("do_striptags", "value"))
	f("sum", filterSum, sigI("sync_do_sum", "environment", required("iterable"), opt("attribute", nil), opt("start", newInt(0))))
	f("title", filterTitle, oneArg("do_title", "s"))
	f("tojson", filterTojson, sigI("do_tojson", "eval_ctx", required("value"), opt("indent", nil)))
	f("trim", filterTrim, sig("do_trim", required("value"), opt("chars", nil)))
	f("truncate", filterTruncate, sigI("do_truncate", "env", required("s"), opt("length", newInt(255)),
		opt("killwords", boolT(false)), opt("end", mkStr("...")), opt("leeway", nil)))
	f("unique", filterUnique, sigI("sync_do_unique", "environment", required("value"),
		opt("case_sensitive", boolT(false)), opt("attribute", nil)))
	f("upper", filterUpper, oneArg("do_upper", "s"))
	f("urlencode", filterUrlencode, oneArg("do_urlencode", "value"))
	f("urlize", filterUrlize, sigI("do_urlize", "eval_ctx", required("value"), opt("trim_url_limit", nil),
		opt("nofollow", boolT(false)), opt("target", nil), opt("rel", nil), opt("extra_schemes", nil)))
	f("wordcount", filterWordcount, oneArg("do_wordcount", "s"))
	f("wordwrap", filterWordwrap, sigI("do_wordwrap", "environment", required("s"), opt("width", newInt(79)),
		opt("break_long_words", boolT(true)), opt("wrapstring", nil), opt("break_on_hyphens", boolT(true))))
	f("xmlattr", filterXmlattr, sigI("do_xmlattr", "eval_ctx", required("d"), opt("autospace", boolT(true))))
}

// sigI builds a signature whose first implicit parameter is bound
// by the template machinery, like pass_environment filters.
func sigI(name, implicitParam string, params ...paramSpec) *pySignature {
	s := sig(name, append([]paramSpec{required(implicitParam)}, params...)...)
	s.implicit = 1
	return s
}

// sigVar builds a signature with *args and **kwargs.
func sigVar(name, valueParam string, noKw bool) *pySignature {
	s := &pySignature{name: name, params: []paramSpec{required(valueParam)},
		hasVarargs: true, hasVarkw: !noKw}
	return s
}

// sigVarI builds a signature with *args, **kwargs and an implicit
// leading parameter, like pass_context filters.
func sigVarI(name, implicitParam, valueParam string) *pySignature {
	s := sigVar(name, valueParam, false)
	s.params = append([]paramSpec{required(implicitParam)}, s.params...)
	s.implicit = 1
	return s
}

// softStrOf implements markupsafe.soft_str.
func softStrValue(v Value) (Value, *Error) {
	if s, ok := v.(strT); ok {
		return s, nil
	}
	s, err := strOfErr(v)
	if err != nil {
		return nil, err
	}
	esc := false
	if mk, ok := v.(strT); ok && mk.esc {
		esc = true
	}
	return strT{s: s, esc: esc}, nil
}

func filterAbs(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	if isUndefined(v) {
		return nil, v.(*undefinedT).fail(nil)
	}
	switch x := v.(type) {
	case intT:
		return mkInt(new(big.Int).Abs(x.n)), nil
	case boolT:
		return mkInt(big.NewInt(b2i(bool(x)))), nil
	case floatT:
		return Float(math.Abs(float64(x))), nil
	}
	return nil, typeError("bad operand type for abs(): '%s'", TypeName(v))
}

func filterLower(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	x := s.(strT)
	return strWrap(x.esc, pyLower(x.s)), nil
}

func filterUpper(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	x := s.(strT)
	return strWrap(x.esc, pyUpper(x.s)), nil
}

func filterCapitalize(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	x := s.(strT)
	return strWrap(x.esc, pyCapitalize(x.s)), nil
}

func filterTitle(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	// do_title splits on runs of "-", whitespace, "(", "{", "[" and "<"
	// and uppercases the first character of every remaining part.
	var b strings.Builder
	for _, item := range wordBeginningSplit(s.(strT).s) {
		if item == "" {
			continue
		}
		r, size := decodeRune(item)
		b.WriteString(pyUpperRune(r))
		b.WriteString(pyLower(item[size:]))
	}
	return mkStr(b.String()), nil
}

// wordBeginningSplit splits the way do_title's regex does, keeping the
// separators the way re.split with a capturing group does.
func wordBeginningSplit(s string) []string {
	var out []string
	start := 0
	i := 0
	for i < len(s) {
		r, size := decodeRune(s[i:])
		if isWordBeginningSep(r) {
			j := i
			for j < len(s) {
				r2, size2 := decodeRune(s[j:])
				if !isWordBeginningSep(r2) {
					break
				}
				j += size2
			}
			out = append(out, s[start:i], s[i:j])
			start = j
			i = j
			continue
		}
		i += size
	}
	out = append(out, s[start:])
	return out
}

func isWordBeginningSep(r rune) bool {
	if r == '-' || r == '(' || r == '{' || r == '[' || r == '<' {
		return true
	}
	return isPySpaceRune(r)
}

func filterString(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return softStrValue(pos[0])
}

func filterSafe(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	x := s.(strT)
	return mkMk(x.s), nil
}

func filterEscape(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	return escapeValue(pos[0])
}

func filterForceescape(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	if hasHTML(v) {
		if mk, ok := v.(strT); ok {
			v = mkStr(mk.s)
		}
	}
	s, err := strOfErr(v)
	if err != nil {
		return nil, err
	}
	return mkMk(escapeHTML(s)), nil
}

func filterLength(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	if isUndefined(pos[0]) {
		if err := pos[0].(*undefinedT).failIfStrict(); err != nil {
			return nil, err
		}
		return newInt(0), nil
	}
	n, err := lengthOf(pos[0])
	if err != nil {
		return nil, err
	}
	return mkInt(big.NewInt(n)), nil
}

func filterTrim(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	s, err := softStrValue(pos[0])
	if err != nil {
		return nil, err
	}
	x := s.(strT)
	chars, hasChars := "", false
	if v, ok := kw.Get(mkStr("chars")); ok && !isNone(v) && v != nil {
		if sv, isStr := v.(strT); isStr {
			chars = sv.s
			hasChars = true
		}
	}
	out := x.s
	if hasChars {
		out = stripChars2(x.s, chars, true, true)
	} else {
		out = pyStrip(x.s, "strip")
	}
	return strWrap(x.esc, out), nil
}

// stripChars2 implements str.strip(chars) and friends for filter use.
func stripChars2(s, chars string, left, right bool) string {
	inSet := func(r rune) bool {
		return strings.ContainsRune(chars, r)
	}
	if left {
		s = strings.TrimLeftFunc(s, inSet)
	}
	if right {
		s = strings.TrimRightFunc(s, inSet)
	}
	return s
}

func filterInt(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	def := newInt(0)
	base := 10
	if v2, ok := kw.Get(mkStr("default")); ok {
		def = v2
	}
	if v2, ok := kw.Get(mkStr("base")); ok {
		if n, err2 := indexValue(v2); err2 == nil {
			base = int(n)
		}
	}
	if s, ok := v.(strT); ok {
		n, err := parseIntBase(s.s, base)
		if err == nil {
			return n, nil
		}
	} else if n, err := toIntValue(v); err == nil {
		return n, nil
	}
	// the quirk: fall back to int(float(value))
	if n, err := intOfFloat(v); err == nil {
		return n, nil
	}
	return def, nil
}

func filterFloat(c *Context, pos []Value, kw *Dict) (Value, *Error) {
	v := pos[0]
	def := Float(0)
	if v2, ok := kw.Get(mkStr("default")); ok {
		def = v2
	}
	if f, err := toFloatValue(v); err == nil {
		return f, nil
	}
	return def, nil
}
