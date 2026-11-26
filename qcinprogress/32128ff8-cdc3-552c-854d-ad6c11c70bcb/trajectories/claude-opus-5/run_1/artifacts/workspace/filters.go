package jinja

import (
	"math"
	"math/big"
	"strings"
)

// fctx carries the runtime information filters and tests may need.
type fctx struct {
	env     *Environment
	st      *state
	fr      *frame
	ctx     *context
	evalCtx *evalContext
}

func (fc *fctx) autoescape() bool {
	if fc.evalCtx != nil {
		return fc.evalCtx.autoescape
	}
	return false
}

type filterFunc func(fc *fctx, args []Value, kwargs *Dict) (Value, error)

// ignoreCase lowercases strings and leaves other values alone.
func ignoreCase(v Value) Value {
	if s, ok := v.(strVal); ok {
		return Str(pyLower(s.s))
	}
	return v
}

func attributeParts(attr Value) ([]Value, error) {
	if attr == nil || attr == Value(noneValue) {
		return nil, nil
	}
	if s, ok := asString(attr); ok {
		pieces := strings.Split(s, ".")
		out := make([]Value, 0, len(pieces))
		for _, p := range pieces {
			if p != "" && strPredicate("isdigit", p) && isASCIIDigits(p) {
				i, _ := parseIntString(p)
				out = append(out, bigOf(i))
			} else {
				out = append(out, Str(p))
			}
		}
		return out, nil
	}
	return []Value{attr}, nil
}

func isASCIIDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// makeAttrGetter mirrors filters.make_attrgetter.
func makeAttrGetter(e *Environment, attr Value, lower bool, def Value) (func(Value) (Value, error), error) {
	parts, err := attributeParts(attr)
	if err != nil {
		return nil, err
	}
	return func(item Value) (Value, error) {
		for _, part := range parts {
			v, err := e.envGetItem(item, part)
			if err != nil {
				return nil, err
			}
			item = v
			if def != nil && def != Value(noneValue) {
				if _, isU := item.(*undefinedVal); isU {
					item = def
				}
			}
		}
		if lower {
			item = ignoreCase(item)
		}
		return item, nil
	}, nil
}

func makeMultiAttrGetter(e *Environment, attr Value, lower bool) (func(Value) (Value, error), error) {
	var splits []Value
	if s, ok := asString(attr); ok {
		for _, piece := range strings.Split(s, ",") {
			splits = append(splits, Str(piece))
		}
	} else {
		splits = []Value{attr}
	}
	getters := make([]func(Value) (Value, error), 0, len(splits))
	for _, s := range splits {
		g, err := makeAttrGetter(e, s, lower, nil)
		if err != nil {
			return nil, err
		}
		getters = append(getters, g)
	}
	return func(item Value) (Value, error) {
		items := make([]Value, 0, len(getters))
		for _, g := range getters {
			v, err := g(item)
			if err != nil {
				return nil, err
			}
			items = append(items, v)
		}
		return newList(items), nil
	}, nil
}

func installFilters(e *Environment) {
	f := e.filters

	f["abs"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) != 1 || kwargs.Len() > 0 {
			return nil, typeErrorf("abs() takes exactly one argument (%d given)", len(args)+kwargs.Len())
		}
		return pyAbs(args[0])
	}
	f["attr"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_attr", inject: 1, names: []string{"obj", "name"}, required: 2}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		name, ok := asString(b.get(1))
		if !ok {
			if u, isU := b.get(1).(*undefinedVal); isU {
				return nil, u.fail()
			}
			return nil, typeErrorf("attribute name must be string, not '%s'", TypeName(b.get(1)))
		}
		v, found, err := getAttrOnValue(b.get(0), name)
		if err != nil {
			return nil, err
		}
		if !found {
			return fc.env.undefined("", false, b.get(0), true, Str(name), true), nil
		}
		if fc.env.sandboxed && !fc.env.isSafeAttribute(b.get(0), name) {
			return fc.env.unsafeUndefined(b.get(0), name), nil
		}
		return v, nil
	}
	f["batch"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_batch", names: []string{"value", "linecount", "fill_with"}, required: 2}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		count, err := argIndex(b.get(1), 0)
		if err != nil {
			return nil, err
		}
		fill := b.get(2)
		var out []Value
		var tmp []Value
		for _, item := range items {
			if len(tmp) == count {
				out = append(out, newList(tmp))
				tmp = nil
			}
			tmp = append(tmp, item)
		}
		if len(tmp) > 0 {
			if fill != nil && fill != Value(noneValue) && len(tmp) < count {
				for i := len(tmp); i < count; i++ {
					tmp = append(tmp, fill)
				}
			}
			out = append(out, newList(tmp))
		}
		return &genVal{items: out, name: "do_batch", kind: "generator"}, nil
	}
	f["capitalize"] = simpleStrFilter("do_capitalize", func(s string) string { return pyCapitalize(s) })
	f["center"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_center", names: []string{"value", "width"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		sv, err := softStr(b.get(0))
		if err != nil {
			return nil, err
		}
		width, err := argIndex(b.get(1), 80)
		if err != nil {
			return nil, err
		}
		s := sv.(strVal)
		out := pyCenter(s.s, width, " ")
		if s.html {
			return Markup(out), nil
		}
		return Str(out), nil
	}
	lenFilter := func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) != 1 || kwargs.Len() > 0 {
			return nil, typeErrorf("len() takes exactly one argument (%d given)", len(args)+kwargs.Len())
		}
		n, err := pyLen(args[0])
		if err != nil {
			return nil, err
		}
		return intOf(n), nil
	}
	f["count"] = lenFilter
	f["length"] = lenFilter
	defaultFilter := func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_default", names: []string{"value", "default_value", "boolean"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		def := b.get(1)
		if def == nil {
			def = Str("")
		}
		if _, isU := b.get(0).(*undefinedVal); isU {
			return def, nil
		}
		boolean, err := argTruthy(b.get(2), false)
		if err != nil {
			return nil, err
		}
		if boolean {
			ok, err := Truthy(b.get(0))
			if err != nil {
				return nil, err
			}
			if !ok {
				return def, nil
			}
		}
		return b.get(0), nil
	}
	f["d"] = defaultFilter
	f["default"] = defaultFilter
	f["dictsort"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_dictsort", names: []string{"value", "case_sensitive", "by", "reverse"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		caseSensitive, err := argTruthy(b.get(1), false)
		if err != nil {
			return nil, err
		}
		by, err := argString(b.get(2), "key")
		if err != nil {
			return nil, err
		}
		pos := 0
		switch by {
		case "key":
			pos = 0
		case "value":
			pos = 1
		default:
			return nil, filterArgErrorf(`You can only sort by either "key" or "value"`)
		}
		reverse, err := argTruthy(b.get(3), false)
		if err != nil {
			return nil, err
		}
		d, ok := b.get(0).(*Dict)
		if !ok {
			return nil, attrErrorf("'%s' object has no attribute 'items'", TypeName(b.get(0)))
		}
		items := d.items()
		err = sortValues(items, func(v Value) (Value, error) {
			pair := v.(*tupleVal)
			out := pair.items[pos]
			if !caseSensitive {
				out = ignoreCase(out)
			}
			return out, nil
		}, reverse)
		if err != nil {
			return nil, err
		}
		return newList(items), nil
	}
	escapeFilter := func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) != 1 || kwargs.Len() > 0 {
			return nil, typeErrorf("escape() takes exactly one argument (%d given)", len(args)+kwargs.Len())
		}
		return escapeValue(args[0])
	}
	f["e"] = escapeFilter
	f["escape"] = escapeFilter
	f["filesizeformat"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_filesizeformat", names: []string{"value", "binary"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		bytesVal, err := filterFloat(b.get(0))
		if err != nil {
			return nil, err
		}
		binary, err := argTruthy(b.get(1), false)
		if err != nil {
			return nil, err
		}
		base := 1000.0
		prefixes := []string{"kB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"}
		if binary {
			base = 1024.0
			prefixes = []string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB", "ZiB", "YiB"}
		}
		if bytesVal == 1 {
			return Str("1 Byte"), nil
		}
		if bytesVal < base {
			return Str(formatFloatFixed(math.Trunc(bytesVal), 0) + " Bytes"), nil
		}
		unit := 0.0
		prefix := ""
		for i, p := range prefixes {
			unit = math.Pow(base, float64(i+2))
			prefix = p
			if bytesVal < unit {
				return Str(formatFloatFixed(base*bytesVal/unit, 1) + " " + p), nil
			}
		}
		return Str(formatFloatFixed(base*bytesVal/unit, 1) + " " + prefix), nil
	}
	f["first"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "sync_do_first", inject: 1, names: []string{"seq"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return fc.env.undefined("No first item, sequence was empty.", true, nil, false, nil, false), nil
		}
		return items[0], nil
	}
	f["float"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_float", names: []string{"value", "default"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		// float(undefined) raises, and do_float only catches TypeError/ValueError.
		if u, isU := b.get(0).(*undefinedVal); isU {
			return nil, u.fail()
		}
		fv, err := filterFloat(b.get(0))
		if err != nil {
			if b.has(1) {
				return b.get(1), nil
			}
			return Float(0), nil
		}
		return Float(fv), nil
	}
	f["forceescape"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_forceescape", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		v := b.get(0)
		if s, ok := v.(strVal); ok && s.html {
			v = Str(s.s)
		}
		s, err := ToString(v)
		if err != nil {
			return nil, err
		}
		return Markup(escapeString(s)), nil
	}
	f["format"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) == 0 {
			return nil, typeErrorf("do_format() missing 1 required positional argument: 'value'")
		}
		if len(args) > 1 && kwargs.Len() > 0 {
			return nil, filterArgErrorf("can't handle positional and keyword arguments at the same time")
		}
		sv, err := softStr(args[0])
		if err != nil {
			return nil, err
		}
		var arg Value
		if kwargs.Len() > 0 {
			arg = kwargs
		} else {
			arg = newTuple(args[1:])
		}
		return formatPercent(sv.(strVal), arg)
	}
	f["groupby"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "sync_do_groupby", inject: 1,
			names: []string{"value", "attribute", "default", "case_sensitive"}, required: 2}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		caseSensitive, err := argTruthy(b.get(3), false)
		if err != nil {
			return nil, err
		}
		expr, err := makeAttrGetter(fc.env, b.get(1), !caseSensitive, b.get(2))
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		sorted := append([]Value{}, items...)
		if err := sortValues(sorted, expr, false); err != nil {
			return nil, err
		}
		var out []Value
		var curKey Value
		var curList []Value
		flush := func() {
			if curList != nil {
				out = append(out, &tupleVal{items: []Value{curKey, newList(curList)}, group: true})
			}
		}
		for _, item := range sorted {
			k, err := expr(item)
			if err != nil {
				return nil, err
			}
			if curList == nil {
				curKey, curList = k, []Value{item}
				continue
			}
			eq, err := pyEq(curKey, k)
			if err != nil {
				return nil, err
			}
			if eq {
				curList = append(curList, item)
				continue
			}
			flush()
			curKey, curList = k, []Value{item}
		}
		flush()
		if !caseSensitive {
			outExpr, err := makeAttrGetter(fc.env, b.get(1), false, b.get(2))
			if err != nil {
				return nil, err
			}
			for i, group := range out {
				g := group.(*tupleVal)
				list := g.items[1].(*listVal)
				k, err := outExpr(list.items[0])
				if err != nil {
					return nil, err
				}
				out[i] = &tupleVal{items: []Value{k, list}, group: true}
			}
		}
		return newList(out), nil
	}
	f["indent"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_indent", names: []string{"s", "width", "first", "blank"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		s, ok := asString(b.get(0))
		if !ok {
			if u, isU := b.get(0).(*undefinedVal); isU {
				return nil, u.fail()
			}
			str, err := ToString(b.get(0))
			if err != nil {
				return nil, err
			}
			s = str
		}
		indention := "    "
		if b.has(1) {
			if w, ok := asString(b.get(1)); ok {
				indention = w
			} else {
				n, err := argIndex(b.get(1), 4)
				if err != nil {
					return nil, err
				}
				indention = strings.Repeat(" ", maxInt(0, n))
			}
		}
		first, err := argTruthy(b.get(2), false)
		if err != nil {
			return nil, err
		}
		blank, err := argTruthy(b.get(3), false)
		if err != nil {
			return nil, err
		}
		markup := isMarkup(b.get(0))
		text := s + "\n"
		lines := pySplitlines(text, false)
		var rv string
		if blank {
			rv = strings.Join(lines, "\n"+indention)
		} else {
			if len(lines) > 0 {
				rv = lines[0]
				rest := lines[1:]
				if len(rest) > 0 {
					parts := make([]string, 0, len(rest))
					for _, line := range rest {
						if line != "" {
							parts = append(parts, indention+line)
						} else {
							parts = append(parts, line)
						}
					}
					rv += "\n" + strings.Join(parts, "\n")
				}
			}
		}
		if first {
			rv = indention + rv
		}
		if markup {
			return Markup(rv), nil
		}
		return Str(rv), nil
	}
	f["int"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_int", names: []string{"value", "default", "base"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		base := 10
		if b.has(2) {
			n, err := argIndex(b.get(2), 10)
			if err != nil {
				return nil, err
			}
			base = n
		}
		var def Value = intOf(0)
		if b.has(1) {
			def = b.get(1)
		}
		v := b.get(0)
		// int(undefined) raises, and do_int only catches TypeError/ValueError.
		if u, isU := v.(*undefinedVal); isU {
			return nil, u.fail()
		}
		if s, ok := asString(v); ok {
			if i, ok := parseIntStringBase(s, base); ok {
				return bigOf(i), nil
			}
			if fv, ok := parseFloatString(s); ok {
				return floatToInt(fv, def)
			}
			return def, nil
		}
		switch t := v.(type) {
		case boolVal:
			if t {
				return intOf(1), nil
			}
			return intOf(0), nil
		case intVal:
			return v, nil
		case floatVal:
			return floatToInt(float64(t), def)
		}
		return def, nil
	}
	f["items"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_items", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		if _, isU := b.get(0).(*undefinedVal); isU {
			return &genVal{name: "do_items", kind: "generator"}, nil
		}
		d, ok := b.get(0).(*Dict)
		if !ok {
			return nil, typeErrorf("Can only get item pairs from a mapping.")
		}
		return &genVal{items: d.items(), name: "do_items", kind: "generator"}, nil
	}
	f["join"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "sync_do_join", inject: 1, names: []string{"value", "d", "attribute"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		if b.has(2) && b.get(2) != Value(noneValue) {
			getter, err := makeAttrGetter(fc.env, b.get(2), false, nil)
			if err != nil {
				return nil, err
			}
			mapped := make([]Value, 0, len(items))
			for _, item := range items {
				v, err := getter(item)
				if err != nil {
					return nil, err
				}
				mapped = append(mapped, v)
			}
			items = mapped
		}
		var d Value = Str("")
		if b.has(1) {
			d = b.get(1)
		}
		if !fc.autoescape() {
			ds, err := ToString(d)
			if err != nil {
				return nil, err
			}
			parts := make([]string, 0, len(items))
			for _, item := range items {
				s, err := ToString(item)
				if err != nil {
					return nil, err
				}
				parts = append(parts, s)
			}
			return Str(strings.Join(parts, ds)), nil
		}
		if !isMarkup(d) {
			doEscape := false
			values := make([]Value, len(items))
			for i, item := range items {
				if isMarkup(item) {
					doEscape = true
					values[i] = item
				} else {
					s, err := ToString(item)
					if err != nil {
						return nil, err
					}
					values[i] = Str(s)
				}
			}
			if doEscape {
				dv, err := escapeValue(d)
				if err != nil {
					return nil, err
				}
				sep, _ := asString(dv)
				parts := make([]string, 0, len(values))
				for _, item := range values {
					ev, err := escapeValue(item)
					if err != nil {
						return nil, err
					}
					s, _ := asString(ev)
					parts = append(parts, s)
				}
				return Markup(strings.Join(parts, sep)), nil
			}
			ds, err := ToString(d)
			if err != nil {
				return nil, err
			}
			parts := make([]string, 0, len(values))
			for _, item := range values {
				s, _ := asString(item)
				parts = append(parts, s)
			}
			return Str(strings.Join(parts, ds)), nil
		}
		sep, _ := asString(d)
		parts := make([]string, 0, len(items))
		for _, item := range items {
			sv, err := softStr(item)
			if err != nil {
				return nil, err
			}
			s := sv.(strVal)
			if !s.html {
				parts = append(parts, escapeString(s.s))
			} else {
				parts = append(parts, s.s)
			}
		}
		return Markup(strings.Join(parts, sep)), nil
	}
	f["last"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_last", inject: 1, names: []string{"seq"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		if _, ok := b.get(0).(*genVal); ok {
			return nil, typeErrorf("argument to reversed() must be a sequence")
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		if len(items) == 0 {
			return fc.env.undefined("No last item, sequence was empty.", true, nil, false, nil, false), nil
		}
		return items[len(items)-1], nil
	}
	f["list"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "sync_do_list", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		return newList(items), nil
	}
	f["lower"] = simpleStrFilter("do_lower", pyLower)
	f["upper"] = simpleStrFilter("do_upper", pyUpper)
	f["map"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) == 0 {
			return nil, typeErrorf("sync_do_map() missing 1 required positional argument: 'value'")
		}
		value := args[0]
		ok, err := Truthy(value)
		if err != nil {
			return nil, err
		}
		if !ok {
			return &genVal{name: "sync_do_map", kind: "generator"}, nil
		}
		items, err := iterate(value)
		if err != nil {
			return nil, err
		}
		fn, err := prepareMap(fc, args[1:], kwargs)
		if err != nil {
			return nil, err
		}
		out := make([]Value, 0, len(items))
		for _, item := range items {
			v, err := fn(item)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return &genVal{items: out, name: "sync_do_map", kind: "generator"}, nil
	}
	minMaxFilter := func(fname string, wantMax bool) filterFunc {
		return func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
			b, err := params{fname: fname, inject: 1, names: []string{"value", "case_sensitive", "attribute"}, required: 1}.bind(args, kwargs)
			if err != nil {
				return nil, err
			}
			caseSensitive, err := argTruthy(b.get(1), false)
			if err != nil {
				return nil, err
			}
			items, err := iterate(b.get(0))
			if err != nil {
				return nil, err
			}
			if len(items) == 0 {
				return fc.env.undefined("No aggregated item, sequence was empty.", true, nil, false, nil, false), nil
			}
			getter, err := makeAttrGetter(fc.env, b.get(2), !caseSensitive, nil)
			if err != nil {
				return nil, err
			}
			v, ok, err := minMax(items, getter, wantMax, fname)
			if err != nil {
				return nil, err
			}
			if !ok {
				return fc.env.undefined("No aggregated item, sequence was empty.", true, nil, false, nil, false), nil
			}
			return v, nil
		}
	}
	f["min"] = minMaxFilter("do_min", false)
	f["max"] = minMaxFilter("do_max", true)
	f["pprint"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_pprint", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		return Str(pformat(b.get(0))), nil
	}
	f["reject"] = selectRejectFilter("sync_do_reject", true, false)
	f["select"] = selectRejectFilter("sync_do_select", false, false)
	f["rejectattr"] = selectRejectFilter("sync_do_rejectattr", true, true)
	f["selectattr"] = selectRejectFilter("sync_do_selectattr", false, true)
	f["replace"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_replace", inject: 1, names: []string{"s", "old", "new", "count"}, required: 3}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		count := -1
		if b.has(3) && b.get(3) != Value(noneValue) {
			n, err := argIndex(b.get(3), -1)
			if err != nil {
				return nil, err
			}
			count = n
		}
		s, old, nw := b.get(0), b.get(1), b.get(2)
		if !fc.autoescape() {
			ss, err := ToString(s)
			if err != nil {
				return nil, err
			}
			os, err := ToString(old)
			if err != nil {
				return nil, err
			}
			ns, err := ToString(nw)
			if err != nil {
				return nil, err
			}
			if count < 0 {
				return Str(strings.ReplaceAll(ss, os, ns)), nil
			}
			return Str(strings.Replace(ss, os, ns, count)), nil
		}
		var sv Value
		if isMarkup(old) || (isMarkup(nw) && !isMarkup(s)) {
			esc, err := escapeValue(s)
			if err != nil {
				return nil, err
			}
			sv = esc
		} else {
			soft, err := softStr(s)
			if err != nil {
				return nil, err
			}
			sv = soft
		}
		oldSoft, err := softStr(old)
		if err != nil {
			return nil, err
		}
		newSoft, err := softStr(nw)
		if err != nil {
			return nil, err
		}
		recv := sv.(strVal)
		return callStrMethod(recv, "replace", []Value{oldSoft, newSoft, intOf(count)}, nil)
	}
	f["reverse"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_reverse", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		if s, ok := b.get(0).(strVal); ok {
			runes := []rune(s.s)
			for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
				runes[i], runes[j] = runes[j], runes[i]
			}
			if s.html {
				return Markup(string(runes)), nil
			}
			return Str(string(runes)), nil
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, filterArgErrorf("argument must be iterable")
		}
		rev := make([]Value, 0, len(items))
		for i := len(items) - 1; i >= 0; i-- {
			rev = append(rev, items[i])
		}
		switch b.get(0).(type) {
		case *listVal:
			return &genVal{items: rev, kind: "list_reverseiterator"}, nil
		case *tupleVal:
			return &genVal{items: rev, kind: "reversed"}, nil
		case *rangeVal:
			return &genVal{items: rev, kind: "range_iterator"}, nil
		case *Dict:
			return &genVal{items: rev, kind: "dict_reversekeyiterator"}, nil
		}
		return newList(rev), nil
	}
	f["round"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_round", names: []string{"value", "precision", "method"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		method, err := argString(b.get(2), "common")
		if err != nil {
			return nil, err
		}
		switch method {
		case "common", "ceil", "floor":
		default:
			return nil, filterArgErrorf("method must be common, ceil or floor")
		}
		precision, err := argIndex(b.get(1), 0)
		if err != nil {
			return nil, err
		}
		if method == "common" {
			return pyRound(b.get(0), precision, true)
		}
		v, err := toFloatForRound(b.get(0))
		if err != nil {
			return nil, err
		}
		p := math.Pow(10, float64(precision))
		if method == "ceil" {
			return Float(math.Ceil(v*p) / p), nil
		}
		return Float(math.Floor(v*p) / p), nil
	}
	f["safe"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_mark_safe", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		s, err := ToString(b.get(0))
		if err != nil {
			return nil, err
		}
		return Markup(s), nil
	}
	f["slice"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "sync_do_slice", names: []string{"value", "slices", "fill_with"}, required: 2}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		seq, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		slices, err := argIndex(b.get(1), 0)
		if err != nil {
			return nil, err
		}
		if slices == 0 {
			return nil, zeroDivErrorf("integer division or modulo by zero")
		}
		fill := b.get(2)
		length := len(seq)
		itemsPerSlice := length / slices
		slicesWithExtra := length % slices
		offset := 0
		var out []Value
		for sliceNumber := 0; sliceNumber < slices; sliceNumber++ {
			start := offset + sliceNumber*itemsPerSlice
			if sliceNumber < slicesWithExtra {
				offset++
			}
			end := offset + (sliceNumber+1)*itemsPerSlice
			if start > length {
				start = length
			}
			if end > length {
				end = length
			}
			tmp := append([]Value{}, seq[start:end]...)
			if fill != nil && fill != Value(noneValue) && sliceNumber >= slicesWithExtra {
				tmp = append(tmp, fill)
			}
			out = append(out, newList(tmp))
		}
		return &genVal{items: out, name: "sync_do_slice", kind: "generator"}, nil
	}
	f["sort"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_sort", inject: 1, names: []string{"value", "reverse", "case_sensitive", "attribute"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		reverse, err := argTruthy(b.get(1), false)
		if err != nil {
			return nil, err
		}
		caseSensitive, err := argTruthy(b.get(2), false)
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		var attr Value = noneValue
		if b.has(3) {
			attr = b.get(3)
		}
		getter, err := makeMultiAttrGetter(fc.env, attr, !caseSensitive)
		if err != nil {
			return nil, err
		}
		out := append([]Value{}, items...)
		if err := sortValues(out, getter, reverse); err != nil {
			return nil, err
		}
		return newList(out), nil
	}
	f["string"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) != 1 || kwargs.Len() > 0 {
			return nil, typeErrorf("soft_str() takes 1 positional argument but %d were given", len(args)+kwargs.Len())
		}
		return softStr(args[0])
	}
	f["striptags"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_striptags", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		s, err := ToString(b.get(0))
		if err != nil {
			return nil, err
		}
		return Str(stripTags(s)), nil
	}
	f["sum"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "sync_do_sum", inject: 1, names: []string{"iterable", "attribute", "start"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		if b.has(1) && b.get(1) != Value(noneValue) {
			getter, err := makeAttrGetter(fc.env, b.get(1), false, nil)
			if err != nil {
				return nil, err
			}
			mapped := make([]Value, 0, len(items))
			for _, item := range items {
				v, err := getter(item)
				if err != nil {
					return nil, err
				}
				mapped = append(mapped, v)
			}
			items = mapped
		}
		var total Value = intOf(0)
		if b.has(2) {
			total = b.get(2)
		}
		if s, ok := total.(strVal); ok && !s.html {
			return nil, typeErrorf("sum() can't sum strings [use ''.join(seq) instead]")
		}
		for _, item := range items {
			v, err := binAdd(total, item)
			if err != nil {
				return nil, err
			}
			total = v
		}
		return total, nil
	}
	f["title"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_title", names: []string{"s"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		sv, err := softStr(b.get(0))
		if err != nil {
			return nil, err
		}
		s := sv.(strVal)
		out := titleFilter(s.s)
		if s.html {
			return Markup(out), nil
		}
		return Str(out), nil
	}
	f["tojson"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_tojson", inject: 1, names: []string{"value", "indent"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		indent := -1
		if b.has(1) && b.get(1) != Value(noneValue) {
			n, err := argIndex(b.get(1), 0)
			if err != nil {
				return nil, err
			}
			indent = n
		}
		s, err := jsonDumps(b.get(0), indent, true)
		if err != nil {
			return nil, err
		}
		s = strings.ReplaceAll(s, "<", "\\u003c")
		s = strings.ReplaceAll(s, ">", "\\u003e")
		s = strings.ReplaceAll(s, "&", "\\u0026")
		s = strings.ReplaceAll(s, "'", "\\u0027")
		return Markup(s), nil
	}
	f["trim"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_trim", names: []string{"value", "chars"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		sv, err := softStr(b.get(0))
		if err != nil {
			return nil, err
		}
		var margs []Value
		if b.has(1) {
			margs = []Value{b.get(1)}
		}
		return callStrMethod(sv.(strVal), "strip", margs, nil)
	}
	f["truncate"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_truncate", inject: 1,
			names: []string{"s", "length", "killwords", "end", "leeway"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		sv, err := softStr(b.get(0))
		if err != nil {
			return nil, err
		}
		s := sv.(strVal)
		length, err := argIndex(b.get(1), 255)
		if err != nil {
			return nil, err
		}
		killwords, err := argTruthy(b.get(2), false)
		if err != nil {
			return nil, err
		}
		end, err := argString(b.get(3), "...")
		if err != nil {
			return nil, err
		}
		leeway := 5
		if b.has(4) && b.get(4) != Value(noneValue) {
			n, err := argIndex(b.get(4), 5)
			if err != nil {
				return nil, err
			}
			leeway = n
		}
		endLen := len([]rune(end))
		if length < endLen {
			return nil, NewError("AssertionError", "expected length >= "+itoa(endLen)+", got "+itoa(length))
		}
		if leeway < 0 {
			return nil, NewError("AssertionError", "expected leeway >= 0, got "+itoa(leeway))
		}
		runes := []rune(s.s)
		if len(runes) <= length+leeway {
			return s, nil
		}
		cut := string(runes[:length-endLen])
		if killwords {
			return wrapLike(s, cut+end), nil
		}
		if idx := strings.LastIndex(cut, " "); idx >= 0 {
			cut = cut[:idx]
		}
		return wrapLike(s, cut+end), nil
	}
	f["unique"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "sync_do_unique", inject: 1, names: []string{"value", "case_sensitive", "attribute"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		caseSensitive, err := argTruthy(b.get(1), false)
		if err != nil {
			return nil, err
		}
		getter, err := makeAttrGetter(fc.env, b.get(2), !caseSensitive, nil)
		if err != nil {
			return nil, err
		}
		items, err := iterate(b.get(0))
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		var out []Value
		for _, item := range items {
			k, err := getter(item)
			if err != nil {
				return nil, err
			}
			h, err := hashKey(k)
			if err != nil {
				return nil, err
			}
			if !seen[h] {
				seen[h] = true
				out = append(out, item)
			}
		}
		return &genVal{items: out, name: "sync_do_unique", kind: "generator"}, nil
	}
	f["urlencode"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_urlencode", names: []string{"value"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		v := b.get(0)
		if s, ok := asString(v); ok {
			return Str(urlQuote(s, false)), nil
		}
		if d, ok := v.(*Dict); ok {
			parts := make([]string, 0, d.Len())
			for i, k := range d.keys {
				ks, err := ToString(k)
				if err != nil {
					return nil, err
				}
				vs, err := ToString(d.values[i])
				if err != nil {
					return nil, err
				}
				parts = append(parts, urlQuote(ks, true)+"="+urlQuote(vs, true))
			}
			return Str(strings.Join(parts, "&")), nil
		}
		if !isIterable(v) {
			s, err := ToString(v)
			if err != nil {
				return nil, err
			}
			return Str(urlQuote(s, false)), nil
		}
		items, err := iterate(v)
		if err != nil {
			return nil, err
		}
		parts := make([]string, 0, len(items))
		for i, item := range items {
			pair, err := iterate(item)
			if err != nil {
				return nil, err
			}
			if len(pair) != 2 {
				return nil, valueErrorf("too many values to unpack (expected 2)")
			}
			_ = i
			ks, err := ToString(pair[0])
			if err != nil {
				return nil, err
			}
			vs, err := ToString(pair[1])
			if err != nil {
				return nil, err
			}
			parts = append(parts, urlQuote(ks, true)+"="+urlQuote(vs, true))
		}
		return Str(strings.Join(parts, "&")), nil
	}
	f["urlize"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_urlize", inject: 1,
			names:    []string{"value", "trim_url_limit", "nofollow", "target", "rel", "extra_schemes"},
			required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		trimLimit := -1
		if b.has(1) && b.get(1) != Value(noneValue) {
			n, err := argIndex(b.get(1), 0)
			if err != nil {
				return nil, err
			}
			trimLimit = n
		}
		nofollow, err := argTruthy(b.get(2), false)
		if err != nil {
			return nil, err
		}
		target, err := argString(b.get(3), "")
		if err != nil {
			return nil, err
		}
		relArg, err := argString(b.get(4), "")
		if err != nil {
			return nil, err
		}
		relParts := map[string]bool{}
		for _, p := range strings.Fields(relArg) {
			relParts[p] = true
		}
		if nofollow {
			relParts["nofollow"] = true
		}
		relParts["noopener"] = true
		rel := strings.Join(sortedNames(relParts), " ")
		var extra []string
		if b.has(5) && b.get(5) != Value(noneValue) {
			items, err := iterate(b.get(5))
			if err != nil {
				return nil, err
			}
			for _, item := range items {
				s, ok := asString(item)
				if !ok {
					return nil, filterArgErrorf("%s is not a valid URI scheme prefix.", Repr(item))
				}
				if !validURIScheme(s) {
					return nil, filterArgErrorf("%s is not a valid URI scheme prefix.", reprStr(s))
				}
				extra = append(extra, s)
			}
		}
		text, err := ToString(b.get(0))
		if err != nil {
			return nil, err
		}
		if isMarkup(b.get(0)) {
			text = b.get(0).(strVal).s
		}
		rv := urlizeText(b.get(0), text, trimLimit, rel, target, extra)
		if fc.autoescape() {
			return Markup(rv), nil
		}
		return Str(rv), nil
	}
	f["wordcount"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_wordcount", names: []string{"s"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		sv, err := softStr(b.get(0))
		if err != nil {
			return nil, err
		}
		return intOf(wordCount(sv.(strVal).s)), nil
	}
	f["wordwrap"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_wordwrap", inject: 1,
			names:    []string{"s", "width", "break_long_words", "wrapstring", "break_on_hyphens"},
			required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		s, err := ToString(b.get(0))
		if err != nil {
			return nil, err
		}
		width, err := argIndex(b.get(1), 79)
		if err != nil {
			return nil, err
		}
		breakLong, err := argTruthy(b.get(2), true)
		if err != nil {
			return nil, err
		}
		wrapstring := fc.env.newlineSequence
		if b.has(3) && b.get(3) != Value(noneValue) {
			ws, err := argString(b.get(3), wrapstring)
			if err != nil {
				return nil, err
			}
			wrapstring = ws
		}
		breakHyphens, err := argTruthy(b.get(4), true)
		if err != nil {
			return nil, err
		}
		var paragraphs []string
		for _, line := range pySplitlines(s, false) {
			wrapped, err := textWrap(line, width, breakLong, breakHyphens)
			if err != nil {
				return nil, err
			}
			paragraphs = append(paragraphs, strings.Join(wrapped, wrapstring))
		}
		return Str(strings.Join(paragraphs, wrapstring)), nil
	}
	f["xmlattr"] = func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		b, err := params{fname: "do_xmlattr", inject: 1, names: []string{"d", "autospace"}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		autospace, err := argTruthy(b.get(1), true)
		if err != nil {
			return nil, err
		}
		d, ok := b.get(0).(*Dict)
		if !ok {
			return nil, attrErrorf("'%s' object has no attribute 'items'", TypeName(b.get(0)))
		}
		var items []string
		for i, k := range d.keys {
			v := d.values[i]
			if v == Value(noneValue) {
				continue
			}
			if _, isU := v.(*undefinedVal); isU {
				continue
			}
			key, ok := asString(k)
			if !ok {
				return nil, typeErrorf("expected string or bytes-like object, got '%s'", TypeName(k))
			}
			if strings.ContainsAny(key, " \t\n\r\f\v/>=") {
				return nil, valueErrorf("Invalid character in attribute name: %s", reprStr(key))
			}
			ek, err := escapeValue(Str(key))
			if err != nil {
				return nil, err
			}
			ev, err := escapeValue(v)
			if err != nil {
				return nil, err
			}
			eks, _ := asString(ek)
			evs, _ := asString(ev)
			items = append(items, eks+`="`+evs+`"`)
		}
		rv := strings.Join(items, " ")
		if autospace && rv != "" {
			rv = " " + rv
		}
		if fc.autoescape() {
			return Markup(rv), nil
		}
		return Str(rv), nil
	}
}

func wrapLike(s strVal, out string) Value {
	if s.html {
		return Markup(out)
	}
	return Str(out)
}

func simpleStrFilter(fname string, fn func(string) string) filterFunc {
	return func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		name := "s"
		if fname == "do_center" {
			name = "value"
		}
		b, err := params{fname: fname, names: []string{name}, required: 1}.bind(args, kwargs)
		if err != nil {
			return nil, err
		}
		sv, err := softStr(b.get(0))
		if err != nil {
			return nil, err
		}
		s := sv.(strVal)
		out := fn(s.s)
		if s.html {
			return Markup(out), nil
		}
		return Str(out), nil
	}
}

// titleFilter is filters.do_title.
func titleFilter(s string) string {
	var b strings.Builder
	for _, item := range splitWordBeginnings(s) {
		if item == "" {
			continue
		}
		runes := []rune(item)
		b.WriteString(pyUpper(string(runes[:1])))
		b.WriteString(pyLower(string(runes[1:])))
	}
	return b.String()
}

// splitWordBeginnings splits on runs of "-\s({[<" keeping the separators.
func splitWordBeginnings(s string) []string {
	isSep := func(r rune) bool {
		switch r {
		case '-', '(', '{', '[', '<':
			return true
		}
		return isPySpaceRune(r)
	}
	var out []string
	runes := []rune(s)
	i := 0
	for i < len(runes) {
		start := i
		if isSep(runes[i]) {
			for i < len(runes) && isSep(runes[i]) {
				i++
			}
		} else {
			for i < len(runes) && !isSep(runes[i]) {
				i++
			}
		}
		out = append(out, string(runes[start:i]))
	}
	return out
}

func filterFloat(v Value) (float64, error) {
	switch t := v.(type) {
	case boolVal:
		if t {
			return 1, nil
		}
		return 0, nil
	case intVal:
		return bigToFloat(t.i)
	case floatVal:
		return float64(t), nil
	case strVal:
		f, ok := parseFloatString(t.s)
		if !ok {
			return 0, valueErrorf("could not convert string to float: %s", reprStr(t.s))
		}
		return f, nil
	case *undefinedVal:
		return 0, t.fail()
	}
	return 0, typeErrorf("float() argument must be a string or a real number, not '%s'", TypeName(v))
}

func toFloatForRound(v Value) (float64, error) {
	switch t := v.(type) {
	case boolVal, intVal, floatVal:
		return filterFloat(v)
	case *undefinedVal:
		return 0, t.fail()
	}
	return 0, typeErrorf("unsupported operand type(s) for *: '%s' and 'int'", TypeName(v))
}

func floatToInt(f float64, def Value) (Value, error) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return def, nil
	}
	bi, _ := big.NewFloat(math.Trunc(f)).Int(nil)
	return bigOf(bi), nil
}

// prepareMap mirrors filters.prepare_map.
func prepareMap(fc *fctx, args []Value, kwargs *Dict) (func(Value) (Value, error), error) {
	if len(args) == 0 {
		if _, ok := kwargs.getStr("attribute"); ok {
			attr, _ := kwargs.getStr("attribute")
			rest := kwargs.copy()
			rest.delete(Str("attribute"))
			var def Value
			if d, ok := rest.getStr("default"); ok {
				def = d
				rest.delete(Str("default"))
			}
			if rest.Len() > 0 {
				key, _ := asString(rest.keys[0])
				return nil, filterArgErrorf("Unexpected keyword argument %s", reprStr(key))
			}
			return makeAttrGetter(fc.env, attr, false, def)
		}
		return nil, filterArgErrorf("map requires a filter argument")
	}
	name, ok := asString(args[0])
	if !ok {
		if u, isU := args[0].(*undefinedVal); isU {
			return nil, runtimeErrorf("No filter named %s. (%s; did you forget to quote the callable name?)",
				Repr(args[0]), u.message())
		}
		return nil, runtimeErrorf("No filter named %s.", Repr(args[0]))
	}
	fn, exists := fc.env.filters[name]
	if !exists {
		return nil, runtimeErrorf("No filter named %s.", reprStr(name))
	}
	rest := append([]Value{}, args[1:]...)
	return func(item Value) (Value, error) {
		all := append([]Value{item}, rest...)
		return fn(fc, all, kwargs)
	}, nil
}

func selectRejectFilter(fname string, reject, lookupAttr bool) filterFunc {
	return func(fc *fctx, args []Value, kwargs *Dict) (Value, error) {
		if len(args) == 0 {
			return nil, typeErrorf("%s() missing 1 required positional argument: 'value'", fname)
		}
		value := args[0]
		ok, err := Truthy(value)
		if err != nil {
			return nil, err
		}
		if !ok {
			return &genVal{name: "select_or_reject", kind: "generator"}, nil
		}
		items, err := iterate(value)
		if err != nil {
			return nil, err
		}
		fn, err := prepareSelectOrReject(fc, args[1:], kwargs, reject, lookupAttr)
		if err != nil {
			return nil, err
		}
		var out []Value
		for _, item := range items {
			keep, err := fn(item)
			if err != nil {
				return nil, err
			}
			if keep {
				out = append(out, item)
			}
		}
		return &genVal{items: out, name: "select_or_reject", kind: "generator"}, nil
	}
}

func prepareSelectOrReject(fc *fctx, args []Value, kwargs *Dict, reject, lookupAttr bool) (func(Value) (bool, error), error) {
	transform := func(v Value) (Value, error) { return v, nil }
	off := 0
	if lookupAttr {
		if len(args) == 0 {
			return nil, filterArgErrorf("Missing parameter for attribute name")
		}
		getter, err := makeAttrGetter(fc.env, args[0], false, nil)
		if err != nil {
			return nil, err
		}
		transform = getter
		off = 1
	}
	var testFn func(Value) (Value, error)
	if len(args) > off {
		name, ok := asString(args[off])
		if !ok {
			if u, isU := args[off].(*undefinedVal); isU {
				return nil, runtimeErrorf("No test named %s. (%s; did you forget to quote the callable name?)",
					Repr(args[off]), u.message())
			}
			return nil, runtimeErrorf("No test named %s.", Repr(args[off]))
		}
		fn, exists := fc.env.tests[name]
		if !exists {
			return nil, runtimeErrorf("No test named %s.", reprStr(name))
		}
		rest := append([]Value{}, args[off+1:]...)
		testFn = func(item Value) (Value, error) {
			all := append([]Value{item}, rest...)
			return fn(fc, all, kwargs)
		}
	}
	return func(item Value) (bool, error) {
		v, err := transform(item)
		if err != nil {
			return false, err
		}
		var res Value
		if testFn != nil {
			r, err := testFn(v)
			if err != nil {
				return false, err
			}
			res = r
		} else {
			res = v
		}
		ok, err := Truthy(res)
		if err != nil {
			return false, err
		}
		if reject {
			return !ok, nil
		}
		return ok, nil
	}, nil
}
