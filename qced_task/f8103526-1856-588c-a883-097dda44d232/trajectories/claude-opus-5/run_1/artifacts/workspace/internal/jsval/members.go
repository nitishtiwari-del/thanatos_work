package jsval

import (
	"math"
	"strconv"
	"strings"

	"github.com/mozilla/nunjucks/internal/jserr"
)

// GetMember implements the memberLookup of the runtime: it reads a property
// and binds methods to their receiver. Reading a property of null or undefined
// yields undefined instead of raising an error.
func GetMember(obj, key Value) Value {
	if IsNullish(obj) {
		return Undefined
	}
	return GetProp(obj, PropertyKey(key))
}

// GetProp reads the property key of obj, the way obj[key] does in JavaScript.
func GetProp(obj Value, key string) Value {
	switch o := obj.(type) {
	case undefinedType:
		jserr.ThrowType("Cannot read properties of undefined (reading '%s')", key)
	case nullType:
		jserr.ThrowType("Cannot read properties of null (reading '%s')", key)
	case string:
		if v := stringProp(o, key); !IsUndefined(v) {
			return v
		}
	case *SafeString:
		switch key {
		case "val":
			return o.Val
		case "length":
			return float64(U16Len(o.Val))
		}
		if m, ok := stringMethod(o.Val, key); ok {
			return m
		}
	case float64:
		if v := numberProp(o, key); !IsUndefined(v) {
			return v
		}
	case bool:
	case *Array:
		if v := arrayProp(o, key); !IsUndefined(v) {
			return v
		}
	case *Object:
		if o.Has(key) {
			return o.Get(key)
		}
	case *Function:
		if v := functionProp(o, key); !IsUndefined(v) {
			return v
		}
	case *RegExp:
		if v := regexpProp(o, key); !IsUndefined(v) {
			return v
		}
	}
	// Every value inherits the methods of Object.prototype.
	return protoMethod(obj, key)
}

// SetProp writes the property key of obj where the value model allows it.
func SetProp(obj Value, key string, val Value) {
	switch o := obj.(type) {
	case *Object:
		o.Set(key, val)
	case *Array:
		if key == "length" {
			n := ToInteger(val)
			for n > len(o.Items) {
				o.Items = append(o.Items, Undefined)
			}
			if n < len(o.Items) {
				o.Items = o.Items[:n]
			}
			return
		}
		if i, err := strconv.Atoi(key); err == nil && i >= 0 {
			for i >= len(o.Items) {
				o.Items = append(o.Items, Undefined)
			}
			o.Items[i] = val
		}
	}
}

func stringProp(s, key string) Value {
	if key == "length" {
		return float64(U16Len(s))
	}
	if i, ok := arrayIndex(key); ok {
		if c, found := U16At(s, i); found {
			return c
		}
		return Undefined
	}
	if m, ok := stringMethod(s, key); ok {
		return m
	}
	return Undefined
}

func arrayIndex(key string) (int, bool) {
	if key == "" {
		return 0, false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < '0' || key[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(key)
	if err != nil {
		return 0, false
	}
	return n, true
}

func stringMethod(s, name string) (Value, bool) {
	fn := func(f func(args []Value) Value) (Value, bool) {
		return NewFunction(name, func(_ Value, args []Value) Value { return f(args) }), true
	}
	switch name {
	case "toString", "valueOf", "toLocaleString":
		return fn(func([]Value) Value { return s })
	case "charAt":
		return fn(func(args []Value) Value {
			c, ok := U16At(s, ToInteger(Arg(args, 0)))
			if !ok {
				return ""
			}
			return c
		})
	case "charCodeAt":
		return fn(func(args []Value) Value {
			c, ok := U16CodeUnitAt(s, ToInteger(Arg(args, 0)))
			if !ok {
				return math.NaN()
			}
			return float64(c)
		})
	case "codePointAt":
		return fn(func(args []Value) Value {
			r, ok := U16CodePointAt(s, ToInteger(Arg(args, 0)))
			if !ok {
				return Undefined
			}
			return float64(r)
		})
	case "at":
		return fn(func(args []Value) Value {
			i := ToInteger(Arg(args, 0))
			if i < 0 {
				i += U16Len(s)
			}
			c, ok := U16At(s, i)
			if !ok {
				return Undefined
			}
			return c
		})
	case "concat":
		return fn(func(args []Value) Value {
			res := s
			for _, a := range args {
				res += ToString(a)
			}
			return res
		})
	case "indexOf":
		return fn(func(args []Value) Value {
			return float64(U16IndexOf(s, ToString(Arg(args, 0)), ToInteger(Arg(args, 1))))
		})
	case "lastIndexOf":
		return fn(func(args []Value) Value {
			from := -1
			if len(args) > 1 && !IsUndefined(args[1]) {
				from = ToInteger(args[1])
			}
			return float64(U16LastIndexOf(s, ToString(Arg(args, 0)), from))
		})
	case "includes":
		return fn(func(args []Value) Value {
			return U16IndexOf(s, ToString(Arg(args, 0)), ToInteger(Arg(args, 1))) != -1
		})
	case "startsWith":
		return fn(func(args []Value) Value {
			pos := ToInteger(Arg(args, 1))
			return strings.HasPrefix(U16Slice(s, pos, U16Len(s)), ToString(Arg(args, 0)))
		})
	case "endsWith":
		return fn(func(args []Value) Value {
			end := U16Len(s)
			if len(args) > 1 && !IsUndefined(args[1]) {
				end = ToInteger(args[1])
			}
			return strings.HasSuffix(U16Slice(s, 0, end), ToString(Arg(args, 0)))
		})
	case "slice":
		return fn(func(args []Value) Value {
			n := U16Len(s)
			start := relativeIndex(Arg(args, 0), n, 0)
			end := relativeIndex(Arg(args, 1), n, n)
			return U16Slice(s, start, end)
		})
	case "substring":
		return fn(func(args []Value) Value {
			n := U16Len(s)
			start := clamp(ToInteger(Arg(args, 0)), 0, n)
			end := n
			if len(args) > 1 && !IsUndefined(args[1]) {
				end = clamp(ToInteger(args[1]), 0, n)
			}
			if start > end {
				start, end = end, start
			}
			return U16Slice(s, start, end)
		})
	case "substr":
		return fn(func(args []Value) Value {
			n := U16Len(s)
			start := ToInteger(Arg(args, 0))
			if start < 0 {
				start = max(n+start, 0)
			}
			length := n - start
			if len(args) > 1 && !IsUndefined(args[1]) {
				length = ToInteger(args[1])
			}
			if length <= 0 {
				return ""
			}
			return U16Slice(s, start, start+length)
		})
	case "toUpperCase", "toLocaleUpperCase":
		return fn(func([]Value) Value { return ToUpperJS(s) })
	case "toLowerCase", "toLocaleLowerCase":
		return fn(func([]Value) Value { return ToLowerJS(s) })
	case "trim":
		return fn(func([]Value) Value { return strings.Trim(s, jsWhitespace) })
	case "trimStart":
		return fn(func([]Value) Value { return strings.TrimLeft(s, jsWhitespace) })
	case "trimEnd":
		return fn(func([]Value) Value { return strings.TrimRight(s, jsWhitespace) })
	case "repeat":
		return fn(func(args []Value) Value {
			n := ToInteger(Arg(args, 0))
			if n < 0 {
				jserr.Throw(&jserr.Err{Name: "RangeError", Message: "Invalid count value: " + ToString(Arg(args, 0))})
			}
			return strings.Repeat(s, n)
		})
	case "padStart", "padEnd":
		return fn(func(args []Value) Value {
			target := ToInteger(Arg(args, 0))
			pad := " "
			if len(args) > 1 && !IsUndefined(args[1]) {
				pad = ToString(args[1])
			}
			n := U16Len(s)
			if target <= n || pad == "" {
				return s
			}
			fill := strings.Repeat(pad, (target-n)/U16Len(pad)+1)
			fill = U16Slice(fill, 0, target-n)
			if name == "padStart" {
				return fill + s
			}
			return s + fill
		})
	case "split":
		return fn(func(args []Value) Value {
			return NewArray(splitJS(s, Arg(args, 0), Arg(args, 1))...)
		})
	case "replace", "replaceAll":
		return fn(func(args []Value) Value {
			return replaceJS(s, Arg(args, 0), Arg(args, 1), name == "replaceAll")
		})
	case "match":
		return fn(func(args []Value) Value { return matchJS(s, Arg(args, 0)) })
	case "search":
		return fn(func(args []Value) Value {
			re := toRegExp(Arg(args, 0))
			loc := re.Regexp().FindStringIndex(s)
			if loc == nil {
				return float64(-1)
			}
			return float64(U16Len(s[:loc[0]]))
		})
	case "normalize":
		return fn(func([]Value) Value { return s })
	case "localeCompare":
		return fn(func(args []Value) Value {
			return float64(localeCompare(s, ToString(Arg(args, 0))))
		})
	}
	return nil, false
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// relativeIndex resolves an index argument that counts from the end when it is
// negative, as slice does.
func relativeIndex(v Value, length, def int) int {
	if IsUndefined(v) {
		return def
	}
	i := ToInteger(v)
	if i < 0 {
		i += length
	}
	return clamp(i, 0, length)
}

func toRegExp(v Value) *RegExp {
	if re, ok := v.(*RegExp); ok {
		return re
	}
	return NewRegExp(regexpQuote(ToString(v)), "")
}

func regexpQuote(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`\.+*?()|[]{}^$`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func splitJS(s string, sep, limit Value) []Value {
	var parts []Value
	switch sp := sep.(type) {
	case undefinedType:
		parts = []Value{s}
	case *RegExp:
		parts = sp.SplitJS(s)
	default:
		text := ToString(sp)
		if text == "" {
			for _, c := range U16Chars(s) {
				parts = append(parts, c)
			}
		} else {
			for _, p := range strings.Split(s, text) {
				parts = append(parts, p)
			}
		}
	}
	if !IsUndefined(limit) {
		n := ToInteger(limit)
		if n < len(parts) {
			parts = parts[:max(n, 0)]
		}
	}
	return parts
}

func replaceJS(s string, search, replacement Value, all bool) Value {
	if re, ok := search.(*RegExp); ok {
		if fn, isFn := replacement.(*Function); isFn {
			return replaceRegExpFunc(s, re, fn)
		}
		return re.ReplaceAllJS(s, ToString(replacement))
	}
	needle := ToString(search)
	count := 1
	if all {
		count = -1
	}
	if fn, isFn := replacement.(*Function); isFn {
		var b strings.Builder
		pos := 0
		for count != 0 {
			i := strings.Index(s[pos:], needle)
			if i < 0 {
				break
			}
			b.WriteString(s[pos : pos+i])
			b.WriteString(ToString(fn.Call(Undefined, needle, float64(U16Len(s[:pos+i])), s)))
			pos += i + len(needle)
			if needle == "" {
				break
			}
			if count > 0 {
				count--
			}
		}
		b.WriteString(s[pos:])
		return b.String()
	}
	repl := ToString(replacement)
	var b strings.Builder
	pos := 0
	for count != 0 {
		i := strings.Index(s[pos:], needle)
		if i < 0 {
			break
		}
		b.WriteString(s[pos : pos+i])
		m := []int{pos + i, pos + i + len(needle)}
		b.WriteString(expandReplacement(repl, s, 0, m))
		pos += i + len(needle)
		if needle == "" {
			break
		}
		if count > 0 {
			count--
		}
	}
	b.WriteString(s[pos:])
	return b.String()
}

func replaceRegExpFunc(s string, re *RegExp, fn *Function) Value {
	rx := re.Regexp()
	n := 1
	if re.Global() {
		n = -1
	}
	var b strings.Builder
	pos := 0
	for pos <= len(s) && n != 0 {
		m := rx.FindStringSubmatchIndex(s[pos:])
		if m == nil {
			break
		}
		b.WriteString(s[pos : pos+m[0]])
		args := make([]Value, 0, len(m)/2+2)
		for i := 0; i*2 < len(m); i++ {
			if m[i*2] < 0 {
				args = append(args, Undefined)
			} else {
				args = append(args, s[pos+m[i*2]:pos+m[i*2+1]])
			}
		}
		args = append(args, float64(U16Len(s[:pos+m[0]])), s)
		b.WriteString(ToString(fn.Call(Undefined, args...)))
		if m[1] == m[0] {
			if pos+m[0] < len(s) {
				b.WriteByte(s[pos+m[0]])
			}
			pos += m[0] + 1
		} else {
			pos += m[1]
		}
		if n > 0 {
			n--
		}
	}
	if pos < len(s) {
		b.WriteString(s[pos:])
	}
	return b.String()
}

func matchJS(s string, pattern Value) Value {
	re := toRegExp(pattern)
	if !re.Global() {
		return re.Exec(s)
	}
	rx := re.Regexp()
	ms := rx.FindAllString(s, -1)
	if ms == nil {
		return Null
	}
	res := NewArray()
	for _, m := range ms {
		res.Push(m)
	}
	return res
}

func numberProp(f float64, key string) Value {
	switch key {
	case "toFixed":
		return NewFunction("toFixed", func(_ Value, args []Value) Value {
			digits := ToInteger(Arg(args, 0))
			if digits < 0 || digits > 100 {
				jserr.Throw(&jserr.Err{
					Name:    "RangeError",
					Message: "toFixed() digits argument must be between 0 and 100",
				})
			}
			if math.IsNaN(f) {
				return "NaN"
			}
			// Beyond this magnitude the plain string form is used.
			if math.IsInf(f, 0) || math.Abs(f) >= 1e21 {
				return NumberToString(f)
			}
			return strconv.FormatFloat(f, 'f', digits, 64)
		})
	case "toString":
		return NewFunction("toString", func(_ Value, args []Value) Value {
			radix := 10
			if len(args) > 0 && !IsUndefined(args[0]) {
				radix = ToInteger(args[0])
			}
			if radix == 10 {
				return NumberToString(f)
			}
			return formatRadix(f, radix)
		})
	case "toPrecision":
		return NewFunction("toPrecision", func(_ Value, args []Value) Value {
			if len(args) == 0 || IsUndefined(args[0]) {
				return NumberToString(f)
			}
			return toPrecision(f, ToInteger(args[0]))
		})
	case "toExponential":
		return NewFunction("toExponential", func(_ Value, args []Value) Value {
			digits := -1
			if len(args) > 0 && !IsUndefined(args[0]) {
				digits = ToInteger(args[0])
			}
			s := strconv.FormatFloat(f, 'e', digits, 64)
			// JavaScript writes e+21, not e+21 with a padded exponent.
			if i := strings.IndexByte(s, 'e'); i >= 0 {
				mant, exp := s[:i], s[i+1:]
				sign := exp[:1]
				exp = strings.TrimLeft(exp[1:], "0")
				if exp == "" {
					exp = "0"
				}
				s = mant + "e" + sign + exp
			}
			return s
		})
	case "valueOf":
		return NewFunction("valueOf", func(Value, []Value) Value { return f })
	}
	return Undefined
}

// toPrecision implements Number.prototype.toPrecision, which keeps the given
// number of significant digits and pads with zeroes.
func toPrecision(f float64, precision int) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return NumberToString(f)
	}
	if precision < 1 || precision > 100 {
		jserr.Throw(&jserr.Err{
			Name:    "RangeError",
			Message: "toPrecision() argument must be between 1 and 100",
		})
	}
	if f == 0 {
		if precision == 1 {
			return "0"
		}
		return "0." + strings.Repeat("0", precision-1)
	}

	// The exponent of the value, with the digits rounded to the precision.
	repr := strconv.FormatFloat(f, 'e', precision-1, 64)
	_, expPart, _ := strings.Cut(repr, "e")
	exp, err := strconv.Atoi(expPart)
	if err != nil {
		return repr
	}
	if exp < -6 || exp >= precision {
		mant, _, _ := strings.Cut(repr, "e")
		sign := "+"
		if exp < 0 {
			sign = "-"
			exp = -exp
		}
		return mant + "e" + sign + strconv.Itoa(exp)
	}
	return strconv.FormatFloat(f, 'f', precision-1-exp, 64)
}

// formatRadix implements Number.prototype.toString with a radix.
func formatRadix(f float64, radix int) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return NumberToString(f)
	}
	if radix < 2 || radix > 36 {
		jserr.Throw(&jserr.Err{Name: "RangeError", Message: "toString() radix must be between 2 and 36"})
	}
	neg := f < 0
	if neg {
		f = -f
	}
	intPart := math.Floor(f)
	frac := f - intPart
	digits := "0123456789abcdefghijklmnopqrstuvwxyz"
	var ip []byte
	if intPart == 0 {
		ip = []byte{'0'}
	}
	for intPart >= 1 {
		d := int(math.Mod(intPart, float64(radix)))
		ip = append([]byte{digits[d]}, ip...)
		intPart = math.Floor(intPart / float64(radix))
	}
	res := string(ip)
	if frac > 0 {
		res += "."
		for i := 0; i < 32 && frac > 0; i++ {
			frac *= float64(radix)
			d := int(math.Floor(frac))
			res += string(digits[d])
			frac -= float64(d)
		}
	}
	if neg {
		return "-" + res
	}
	return res
}

func arrayProp(a *Array, key string) Value {
	if key == "length" {
		return float64(len(a.Items))
	}
	if i, ok := arrayIndex(key); ok {
		return a.Get(i)
	}
	if m, ok := arrayMethod(a, key); ok {
		return m
	}
	return Undefined
}

func arrayMethod(a *Array, name string) (Value, bool) {
	fn := func(f func(args []Value) Value) (Value, bool) {
		return NewFunction(name, func(_ Value, args []Value) Value { return f(args) }), true
	}
	switch name {
	case "push":
		return fn(func(args []Value) Value {
			a.Items = append(a.Items, args...)
			return float64(len(a.Items))
		})
	case "pop":
		return fn(func([]Value) Value {
			if len(a.Items) == 0 {
				return Undefined
			}
			last := a.Items[len(a.Items)-1]
			a.Items = a.Items[:len(a.Items)-1]
			return last
		})
	case "shift":
		return fn(func([]Value) Value {
			if len(a.Items) == 0 {
				return Undefined
			}
			first := a.Items[0]
			a.Items = a.Items[1:]
			return first
		})
	case "unshift":
		return fn(func(args []Value) Value {
			a.Items = append(append([]Value{}, args...), a.Items...)
			return float64(len(a.Items))
		})
	case "slice":
		return fn(func(args []Value) Value {
			n := len(a.Items)
			start := relativeIndex(Arg(args, 0), n, 0)
			end := relativeIndex(Arg(args, 1), n, n)
			if end < start {
				end = start
			}
			return NewArray(append([]Value{}, a.Items[start:end]...)...)
		})
	case "splice":
		return fn(func(args []Value) Value {
			n := len(a.Items)
			start := relativeIndex(Arg(args, 0), n, 0)
			count := n - start
			if len(args) > 1 {
				count = clamp(ToInteger(args[1]), 0, n-start)
			}
			removed := append([]Value{}, a.Items[start:start+count]...)
			rest := append([]Value{}, a.Items[start+count:]...)
			a.Items = append(a.Items[:start:start], append(append([]Value{}, args[min(len(args), 2):]...), rest...)...)
			return NewArray(removed...)
		})
	case "concat":
		return fn(func(args []Value) Value {
			items := append([]Value{}, a.Items...)
			for _, arg := range args {
				if other, ok := arg.(*Array); ok {
					items = append(items, other.Items...)
				} else {
					items = append(items, arg)
				}
			}
			return NewArray(items...)
		})
	case "join":
		return fn(func(args []Value) Value {
			sep := ","
			if len(args) > 0 && !IsUndefined(args[0]) {
				sep = ToString(args[0])
			}
			return JoinValues(a.Items, sep)
		})
	case "indexOf":
		return fn(func(args []Value) Value {
			return float64(IndexOfValue(a.Items, Arg(args, 0), ToInteger(Arg(args, 1))))
		})
	case "lastIndexOf":
		return fn(func(args []Value) Value {
			for i := len(a.Items) - 1; i >= 0; i-- {
				if StrictEquals(a.Items[i], Arg(args, 0)) {
					return float64(i)
				}
			}
			return float64(-1)
		})
	case "includes":
		return fn(func(args []Value) Value {
			return IndexOfValue(a.Items, Arg(args, 0), 0) != -1
		})
	case "at":
		return fn(func(args []Value) Value {
			i := ToInteger(Arg(args, 0))
			if i < 0 {
				i += len(a.Items)
			}
			return a.Get(i)
		})
	case "fill":
		return fn(func(args []Value) Value {
			n := len(a.Items)
			start := relativeIndex(Arg(args, 1), n, 0)
			end := relativeIndex(Arg(args, 2), n, n)
			for i := start; i < end; i++ {
				a.Items[i] = Arg(args, 0)
			}
			return a
		})
	case "flat":
		return fn(func(args []Value) Value {
			depth := 1
			if len(args) > 0 && !IsUndefined(args[0]) {
				depth = ToInteger(args[0])
			}
			return flatten(a, depth)
		})
	case "reverse":
		return fn(func([]Value) Value {
			for i, j := 0, len(a.Items)-1; i < j; i, j = i+1, j-1 {
				a.Items[i], a.Items[j] = a.Items[j], a.Items[i]
			}
			return a
		})
	case "sort":
		return fn(func(args []Value) Value {
			cmp, _ := Arg(args, 0).(*Function)
			SortValues(a.Items, cmp)
			return a
		})
	case "map":
		return fn(func(args []Value) Value {
			f, _ := Arg(args, 0).(*Function)
			res := NewArray()
			for i, item := range a.Items {
				res.Push(f.Call(Arg(args, 1), item, float64(i), a))
			}
			return res
		})
	case "filter":
		return fn(func(args []Value) Value {
			f, _ := Arg(args, 0).(*Function)
			res := NewArray()
			for i, item := range a.Items {
				if ToBoolean(f.Call(Arg(args, 1), item, float64(i), a)) {
					res.Push(item)
				}
			}
			return res
		})
	case "forEach":
		return fn(func(args []Value) Value {
			f, _ := Arg(args, 0).(*Function)
			for i, item := range a.Items {
				f.Call(Arg(args, 1), item, float64(i), a)
			}
			return Undefined
		})
	case "some", "every":
		return fn(func(args []Value) Value {
			f, _ := Arg(args, 0).(*Function)
			for i, item := range a.Items {
				ok := ToBoolean(f.Call(Arg(args, 1), item, float64(i), a))
				if name == "some" && ok {
					return true
				}
				if name == "every" && !ok {
					return false
				}
			}
			return name == "every"
		})
	case "find", "findIndex":
		return fn(func(args []Value) Value {
			f, _ := Arg(args, 0).(*Function)
			for i, item := range a.Items {
				if ToBoolean(f.Call(Arg(args, 1), item, float64(i), a)) {
					if name == "find" {
						return item
					}
					return float64(i)
				}
			}
			if name == "find" {
				return Undefined
			}
			return float64(-1)
		})
	case "reduce":
		return fn(func(args []Value) Value {
			f, _ := Arg(args, 0).(*Function)
			items := a.Items
			var acc Value
			start := 0
			if len(args) > 1 {
				acc = args[1]
			} else {
				if len(items) == 0 {
					jserr.ThrowType("Reduce of empty array with no initial value")
				}
				acc = items[0]
				start = 1
			}
			for i := start; i < len(items); i++ {
				acc = f.Call(Undefined, acc, items[i], float64(i), a)
			}
			return acc
		})
	case "toString":
		return fn(func([]Value) Value { return ToString(a) })
	}
	return nil, false
}

// flatten implements Array.prototype.flat.
func flatten(a *Array, depth int) *Array {
	res := NewArray()
	for _, item := range a.Items {
		if inner, ok := item.(*Array); ok && depth > 0 {
			res.Push(flatten(inner, depth-1).Items...)
			continue
		}
		res.Push(item)
	}
	return res
}

// JoinValues implements Array.prototype.join, which writes nothing for null
// and undefined elements.
func JoinValues(items []Value, sep string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		if !IsNullish(item) {
			parts[i] = ToString(item)
		}
	}
	return strings.Join(parts, sep)
}

// SortValues sorts items in place with the given comparator, or by their
// string form when cmp is nil, the way Array.prototype.sort does.
func SortValues(items []Value, cmp *Function) {
	if cmp == nil {
		Sort(items, func(a, b Value) float64 {
			return float64(compareStrings(ToString(a), ToString(b)))
		})
		return
	}
	Sort(items, func(a, b Value) float64 {
		return ToNumber(cmp.Call(Undefined, a, b))
	})
}

// protoMethod returns one of the methods every value inherits from
// Object.prototype.
func protoMethod(recv Value, name string) Value {
	switch name {
	case "hasOwnProperty", "propertyIsEnumerable":
		return NewFunction(name, func(_ Value, args []Value) Value {
			return HasOwnProperty(recv, PropertyKey(Arg(args, 0)))
		})
	case "toString", "toLocaleString":
		return NewFunction("toString", func(Value, []Value) Value { return ToString(recv) })
	case "valueOf":
		return NewFunction("valueOf", func(Value, []Value) Value { return recv })
	case "isPrototypeOf":
		return NewFunction("isPrototypeOf", func(Value, []Value) Value { return false })
	}
	return Undefined
}

// HasOwnProperty reports whether a value has an own property of that name,
// the way Object.prototype.hasOwnProperty does. Null and undefined have no
// properties to ask about.
func HasOwnProperty(val Value, key string) bool {
	switch v := val.(type) {
	case undefinedType, nullType:
		jserr.ThrowType("Cannot convert undefined or null to object")
	case *Object:
		return v.Has(key)
	case *Array:
		if key == "length" {
			return true
		}
		i, ok := arrayIndex(key)
		return ok && i < len(v.Items)
	case string:
		if key == "length" {
			return true
		}
		i, ok := arrayIndex(key)
		return ok && i < U16Len(v)
	case *SafeString:
		return key == "val" || key == "length"
	case *RegExp:
		return key == "lastIndex"
	}
	return false
}

func functionProp(f *Function, name string) Value {
	switch name {
	case "name":
		return f.Name
	case "length":
		return float64(f.Length)
	case "call":
		return NewFunction("call", func(_ Value, args []Value) Value {
			if len(args) == 0 {
				return f.Call(Undefined)
			}
			return f.Call(args[0], args[1:]...)
		})
	case "apply":
		return NewFunction("apply", func(_ Value, args []Value) Value {
			var rest []Value
			if arr, ok := Arg(args, 1).(*Array); ok {
				rest = arr.Items
			}
			return f.Call(Arg(args, 0), rest...)
		})
	case "bind":
		return NewFunction("bind", func(_ Value, args []Value) Value {
			this := Arg(args, 0)
			bound := append([]Value{}, args[min(len(args), 1):]...)
			return NewFunction("bound "+f.Name, func(_ Value, callArgs []Value) Value {
				return f.Call(this, append(append([]Value{}, bound...), callArgs...)...)
			})
		})
	case "toString":
		return NewFunction("toString", func(Value, []Value) Value { return ToString(f) })
	}
	return Undefined
}

func regexpProp(r *RegExp, name string) Value {
	switch name {
	case "source":
		return r.Source
	case "flags":
		return r.Flags
	case "global":
		return r.Global()
	case "sticky":
		return r.Sticky()
	case "ignoreCase":
		return strings.ContainsRune(r.Flags, 'i')
	case "multiline":
		return strings.ContainsRune(r.Flags, 'm')
	case "lastIndex":
		return float64(r.LastIndex)
	case "test":
		return NewFunction("test", func(_ Value, args []Value) Value {
			return r.Test(ToString(Arg(args, 0)))
		})
	case "exec":
		return NewFunction("exec", func(_ Value, args []Value) Value {
			return r.Exec(ToString(Arg(args, 0)))
		})
	case "toString":
		return NewFunction("toString", func(Value, []Value) Value { return r.String() })
	}
	return Undefined
}
