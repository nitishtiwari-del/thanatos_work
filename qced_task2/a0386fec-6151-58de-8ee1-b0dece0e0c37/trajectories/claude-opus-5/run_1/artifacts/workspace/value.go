package twig

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// jsValue is a JavaScript value as the original implementation manipulates it.
//
// The Go representations are:
//
//	nil         JavaScript null
//	undefinedT  JavaScript undefined
//	bool        boolean
//	float64     number
//	string      string primitive
//	*jsArr      Array
//	*jsObj      plain Object
//	*jsMarkup   String object carrying a twigMarkup property
//	*jsDate     Date
//	*jsFunc     function (macros)
//	*Template   a compiled template passed around as a value
type jsValue interface{}

type undefinedT struct{}

var undefined jsValue = undefinedT{}

func isUndef(v jsValue) bool {
	_, ok := v.(undefinedT)
	return ok
}

// isNullish reports whether v is null or undefined.
func isNullish(v jsValue) bool {
	return v == nil || isUndef(v)
}

// jsArr is a JavaScript array.
type jsArr struct {
	items []jsValue
}

func newArr(items ...jsValue) *jsArr {
	if items == nil {
		items = []jsValue{}
	}
	return &jsArr{items: items}
}

func (a *jsArr) Len() int { return len(a.items) }

func (a *jsArr) At(i int) jsValue {
	if i < 0 || i >= len(a.items) {
		return undefined
	}
	return a.items[i]
}

func (a *jsArr) Push(v jsValue) { a.items = append(a.items, v) }

// jsObj is a JavaScript plain object, preserving the property order the
// JavaScript engine uses: array index keys in ascending numeric order first,
// then the remaining keys in insertion order.
type jsObj struct {
	keys []string
	m    map[string]jsValue
}

func newObj() *jsObj {
	return &jsObj{m: map[string]jsValue{}}
}

// arrayIndex returns the numeric value of key when it is a canonical array
// index, as JavaScript defines it.
func arrayIndex(key string) (uint32, bool) {
	if key == "" || len(key) > 10 {
		return 0, false
	}
	if key == "0" {
		return 0, true
	}
	if key[0] < '1' || key[0] > '9' {
		return 0, false
	}
	for i := 0; i < len(key); i++ {
		if key[i] < '0' || key[i] > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseUint(key, 10, 64)
	if err != nil || n >= 1<<32-1 {
		return 0, false
	}
	return uint32(n), true
}

func (o *jsObj) Has(key string) bool {
	_, ok := o.m[key]
	return ok
}

func (o *jsObj) Get(key string) jsValue {
	if v, ok := o.m[key]; ok {
		return v
	}
	return undefined
}

func (o *jsObj) GetOk(key string) (jsValue, bool) {
	v, ok := o.m[key]
	return v, ok
}

func (o *jsObj) Set(key string, v jsValue) {
	if _, ok := o.m[key]; !ok {
		o.insertKey(key)
	}
	o.m[key] = v
}

func (o *jsObj) insertKey(key string) {
	idx, isIdx := arrayIndex(key)
	if !isIdx {
		o.keys = append(o.keys, key)
		return
	}
	pos := 0
	for pos < len(o.keys) {
		other, otherIsIdx := arrayIndex(o.keys[pos])
		if !otherIsIdx || other > idx {
			break
		}
		pos++
	}
	o.keys = append(o.keys, "")
	copy(o.keys[pos+1:], o.keys[pos:])
	o.keys[pos] = key
}

func (o *jsObj) Delete(key string) {
	if _, ok := o.m[key]; !ok {
		return
	}
	delete(o.m, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

// Keys returns the own enumerable keys in JavaScript order.
func (o *jsObj) Keys() []string {
	out := make([]string, len(o.keys))
	copy(out, o.keys)
	return out
}

func (o *jsObj) Len() int { return len(o.keys) }

// clone copies the object, as the object spread operator does.
func (o *jsObj) clone() *jsObj {
	c := &jsObj{keys: make([]string, len(o.keys)), m: make(map[string]jsValue, len(o.m))}
	copy(c.keys, o.keys)
	for k, v := range o.m {
		c.m[k] = v
	}
	return c
}

// jsMarkup is a String object with a twigMarkup property, used to flag content
// that should not be escaped again.
type jsMarkup struct {
	s        string
	strategy jsValue
}

// markup mirrors Twig.jsMarkup: non string content is returned unchanged.
func markup(content jsValue, strategy jsValue) jsValue {
	s, ok := content.(string)
	if !ok {
		return content
	}
	if strategy == nil {
		strategy = true
	}
	return &jsMarkup{s: s, strategy: strategy}
}

// jsFunc is a JavaScript function value.
type jsFunc struct {
	name string
	call func(args []jsValue) jsValue
}

// toStringValue implements String(value).
func toStringValue(v jsValue) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case undefinedT:
		return "undefined"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return numberToString(t)
	case string:
		return t
	case *jsMarkup:
		return t.s
	case *jsArr:
		return arrayJoin(t, ",")
	case *jsObj:
		return "[object Object]"
	case *jsDate:
		return t.String()
	case *jsFunc:
		return "function " + t.name + "() { [native code] }"
	case *Template:
		return "[object Object]"
	}
	return "[object Object]"
}

func arrayJoin(a *jsArr, sep string) string {
	var b strings.Builder
	for i, item := range a.items {
		if i > 0 {
			b.WriteString(sep)
		}
		if isNullish(item) {
			continue
		}
		b.WriteString(toStringValue(item))
	}
	return b.String()
}

// toNumber implements Number(value).
func toNumber(v jsValue) float64 {
	switch t := v.(type) {
	case nil:
		return 0
	case undefinedT:
		return math.NaN()
	case bool:
		if t {
			return 1
		}
		return 0
	case float64:
		return t
	case string:
		return stringToNumber(t)
	case *jsMarkup:
		return stringToNumber(t.s)
	case *jsArr:
		return stringToNumber(arrayJoin(t, ","))
	case *jsDate:
		return t.ms
	}
	return math.NaN()
}

// toPrimitive implements ToPrimitive. When numberHint is false the default
// hint is used, which only changes the result for dates.
func toPrimitive(v jsValue, numberHint bool) jsValue {
	switch t := v.(type) {
	case *jsMarkup:
		return t.s
	case *jsArr:
		return arrayJoin(t, ",")
	case *jsObj:
		return "[object Object]"
	case *jsDate:
		if numberHint {
			return t.ms
		}
		return t.String()
	case *jsFunc:
		return toStringValue(t)
	case *Template:
		return "[object Object]"
	}
	return v
}

// truthy implements JavaScript truthiness.
func truthy(v jsValue) bool {
	switch t := v.(type) {
	case nil:
		return false
	case undefinedT:
		return false
	case bool:
		return t
	case float64:
		return t != 0 && !math.IsNaN(t)
	case string:
		return t != ""
	}
	return true
}

// strictEquals implements the === operator.
func strictEquals(a, b jsValue) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case undefinedT:
		return isUndef(b)
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case float64:
		y, ok := b.(float64)
		return ok && x == y
	case string:
		y, ok := b.(string)
		return ok && x == y
	}
	return sameRef(a, b)
}

func sameRef(a, b jsValue) bool {
	switch x := a.(type) {
	case *jsArr:
		y, ok := b.(*jsArr)
		return ok && x == y
	case *jsObj:
		y, ok := b.(*jsObj)
		return ok && x == y
	case *jsMarkup:
		y, ok := b.(*jsMarkup)
		return ok && x == y
	case *jsDate:
		y, ok := b.(*jsDate)
		return ok && x == y
	case *jsFunc:
		y, ok := b.(*jsFunc)
		return ok && x == y
	case *Template:
		y, ok := b.(*Template)
		return ok && x == y
	}
	return false
}

func isObjectValue(v jsValue) bool {
	switch v.(type) {
	case *jsArr, *jsObj, *jsMarkup, *jsDate, *jsFunc, *Template:
		return true
	}
	return false
}

// looseEquals implements the == operator.
func looseEquals(a, b jsValue) bool {
	if isNullish(a) || isNullish(b) {
		return isNullish(a) && isNullish(b)
	}
	aObj, bObj := isObjectValue(a), isObjectValue(b)
	if aObj && bObj {
		return sameRef(a, b)
	}
	if aObj {
		return looseEquals(toPrimitive(a, false), b)
	}
	if bObj {
		return looseEquals(a, toPrimitive(b, false))
	}
	as, aIsStr := a.(string)
	bs, bIsStr := b.(string)
	if aIsStr && bIsStr {
		return as == bs
	}
	ab, aIsBool := a.(bool)
	if aIsBool {
		return looseEquals(boolToNumber(ab), b)
	}
	bb, bIsBool := b.(bool)
	if bIsBool {
		return looseEquals(a, boolToNumber(bb))
	}
	an, bn := toNumber(a), toNumber(b)
	if math.IsNaN(an) || math.IsNaN(bn) {
		return false
	}
	return an == bn
}

func boolToNumber(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// lessThan implements the abstract relational comparison. The returned
// undefined flag mirrors the NaN case where every comparison is false.
func lessThan(a, b jsValue) (result bool, undef bool) {
	pa := toPrimitive(a, true)
	pb := toPrimitive(b, true)
	sa, aIsStr := pa.(string)
	sb, bIsStr := pb.(string)
	if aIsStr && bIsStr {
		return compareUTF16(sa, sb) < 0, false
	}
	na, nb := toNumber(pa), toNumber(pb)
	if math.IsNaN(na) || math.IsNaN(nb) {
		return false, true
	}
	return na < nb, false
}

func jsLess(a, b jsValue) bool {
	r, undef := lessThan(a, b)
	return r && !undef
}

func jsGreater(a, b jsValue) bool {
	r, undef := lessThan(b, a)
	return r && !undef
}

func jsLessEqual(a, b jsValue) bool {
	r, undef := lessThan(b, a)
	if undef {
		return false
	}
	return !r
}

func jsGreaterEqual(a, b jsValue) bool {
	r, undef := lessThan(a, b)
	if undef {
		return false
	}
	return !r
}

// toInt32 implements ToInt32.
func toInt32(v jsValue) int32 {
	n := toNumber(v)
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0
	}
	n = math.Trunc(n)
	m := math.Mod(n, 4294967296)
	if m < 0 {
		m += 4294967296
	}
	if m >= 2147483648 {
		m -= 4294967296
	}
	return int32(m)
}

// toUint16 implements ToUint16, which String.fromCharCode uses.
func toUint16(n float64) uint16 {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0
	}
	m := math.Mod(math.Trunc(n), 65536)
	if m < 0 {
		m += 65536
	}
	return uint16(m)
}

// jsParseFloat implements the global parseFloat function.
func jsParseFloat(v jsValue) float64 {
	return parseFloatString(toStringValue(v))
}

// jsParseInt implements parseInt(value, 10).
func jsParseInt(v jsValue) float64 {
	return parseIntString(toStringValue(v))
}

// propertyKey converts a value used as a property key into its string form.
func propertyKey(v jsValue) string {
	return toStringValue(v)
}

// hasOwn implements Object.prototype.hasOwnProperty.call(obj, key).
func hasOwn(v jsValue, key string) bool {
	switch t := v.(type) {
	case *jsObj:
		return t.Has(key)
	case *jsArr:
		if key == "length" {
			return true
		}
		idx, ok := arrayIndex(key)
		return ok && int(idx) < t.Len()
	case *jsMarkup:
		if key == "length" || key == "twigMarkup" {
			return true
		}
		idx, ok := arrayIndex(key)
		return ok && int(idx) < utf16Len(t.s)
	case *Template:
		return containsString(templatePropertyNames, key)
	case string:
		if key == "length" {
			return true
		}
		idx, ok := arrayIndex(key)
		return ok && int(idx) < utf16Len(t)
	}
	return false
}

// jsObjectKeys implements Object.keys.
func jsObjectKeys(v jsValue) []string {
	switch t := v.(type) {
	case *jsObj:
		return t.Keys()
	case *jsArr:
		out := make([]string, t.Len())
		for i := range out {
			out[i] = strconv.Itoa(i)
		}
		return out
	case *jsMarkup:
		// The twigMarkup property is an own enumerable property.
		return append(indexKeys(utf16Len(t.s)), "twigMarkup")
	case string:
		return indexKeys(utf16Len(t))
	case *Template:
		return templatePropertyNames
	}
	return nil
}

// templatePropertyNames are the own properties of a template object, in the
// order the constructor of the original assigns them.
var templatePropertyNames = []string{
	"base", "blocks", "id", "method", "name", "options", "parentTemplate",
	"path", "url", "tokens",
}

func indexKeys(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = strconv.Itoa(i)
	}
	return out
}

// getMember reads a property, following the prototype chain for the few
// properties twig.js relies on. The second result reports whether the
// property exists at all ("key in object").
func getMember(v jsValue, key string) (jsValue, bool) {
	switch t := v.(type) {
	case *jsObj:
		if val, ok := t.GetOk(key); ok {
			return val, true
		}
		return undefined, false
	case *jsArr:
		if key == "length" {
			return float64(t.Len()), true
		}
		if idx, ok := arrayIndex(key); ok && int(idx) < t.Len() {
			return t.items[idx], true
		}
		return undefined, false
	case *jsMarkup:
		if key == "length" {
			return float64(utf16Len(t.s)), true
		}
		if key == "twigMarkup" {
			return t.strategy, true
		}
		if idx, ok := arrayIndex(key); ok && int(idx) < utf16Len(t.s) {
			return utf16Slice(t.s, int(idx), int(idx)+1), true
		}
		return undefined, false
	case string:
		if key == "length" {
			return float64(utf16Len(t)), true
		}
		if idx, ok := arrayIndex(key); ok && int(idx) < utf16Len(t) {
			return utf16Slice(t, int(idx), int(idx)+1), true
		}
		return undefined, false
	}
	return undefined, false
}

// typeofObject reports whether typeof value === 'object'.
func typeofObject(v jsValue) bool {
	switch v.(type) {
	case *jsObj, *jsArr, *jsMarkup, *jsDate, *Template:
		return true
	case nil:
		return true
	}
	return false
}

// isPlainObject mirrors the local is('Object', value) helper, which compares
// Object.prototype.toString.
func isPlainObject(v jsValue) bool {
	_, ok := v.(*jsObj)
	return ok
}

// isArrayValue mirrors Array.isArray.
func isArrayValue(v jsValue) bool {
	_, ok := v.(*jsArr)
	return ok
}

// isStringLike mirrors is('String', value): primitive strings and String
// objects.
func isStringLike(v jsValue) bool {
	switch v.(type) {
	case string, *jsMarkup:
		return true
	}
	return false
}

func stringValue(v jsValue) (string, bool) {
	switch t := v.(type) {
	case string:
		return t, true
	case *jsMarkup:
		return t.s, true
	}
	return "", false
}

// isInstanceOfObject mirrors Twig.lib.is('Object', value), which tests
// `value instanceof Object` and is therefore true for arrays and dates too.
func isInstanceOfObject(v jsValue) bool {
	return isObjectValue(v)
}

// sortDefault sorts like Array.prototype.sort with no comparator.
func sortDefault(items []jsValue) {
	defined := make([]jsValue, 0, len(items))
	undefCount := 0
	for _, it := range items {
		if isUndef(it) {
			undefCount++
			continue
		}
		defined = append(defined, it)
	}
	keys := make([]string, len(defined))
	for i, it := range defined {
		keys[i] = toStringValue(it)
	}
	idx := make([]int, len(defined))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		return compareUTF16(keys[idx[a]], keys[idx[b]]) < 0
	})
	for i, j := range idx {
		items[i] = defined[j]
	}
	for i := len(defined); i < len(items); i++ {
		items[i] = undefined
	}
}
