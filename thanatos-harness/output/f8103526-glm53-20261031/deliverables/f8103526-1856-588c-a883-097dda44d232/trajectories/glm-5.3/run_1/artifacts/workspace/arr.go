package nunjucks

import (
	"sort"
	"strings"
)

// Arr is a JavaScript array.
type Arr struct {
	Items []Value
	// execIndex is the index of the match of r/../.exec(), which JavaScript
	// stores on the result array. It is nil for other arrays.
	execIndex *int
}

// NewArr returns an array holding the given values.
func NewArr(items ...Value) *Arr {
	return &Arr{Items: items}
}

// Get returns the value at index i of the array, or nil when out of range.
func (a *Arr) Get(i int) (Value, bool) {
	if a == nil || i < 0 || i >= len(a.Items) {
		return nil, false
	}
	return a.Items[i], true
}

// Append adds a value to the end of the array.
func (a *Arr) Append(v Value) {
	a.Items = append(a.Items, v)
}

// arrIndex converts a value to an array index, or -1 if it is not one.
func arrIndex(v Value) int {
	n, ok := toNumber(v)
	if !ok || n != float64(int(n)) {
		// Only canonical integer indexes address array elements.
		switch t := v.(type) {
		case Str:
			if i := objKey(string(t)); i >= 0 {
				return i
			}
		case Num:
			return -1
		}
		return -1
	}
	i := int(n)
	if i < 0 {
		return -1
	}
	return i
}

// defaultSortCompare is the default Array.prototype.sort comparison, which
// converts elements to strings and compares them by code unit.
func defaultSortCompare(a, b Value) int {
	sa := sortKey(a)
	sb := sortKey(b)
	if sa < sb {
		return -1
	}
	if sa > sb {
		return 1
	}
	return 0
}

// sortKey renders a value for default sorting. Undefined sorts last.
func sortKey(v Value) string {
	if isUndefined(v) {
		return "\ufeffundefined"
	}
	return toString(v)
}

// sortArray sorts the array in place using the default comparison.
func sortArray(a *Arr) {
	sort.SliceStable(a.Items, func(i, j int) bool {
		if isUndefined(a.Items[i]) {
			return false
		}
		if isUndefined(a.Items[j]) {
			return true
		}
		return defaultSortCompare(a.Items[i], a.Items[j]) < 0
	})
}

// arrayMembers holds the Array.prototype methods reachable from templates.
// Callback based methods are not provided because templates cannot build the
// callbacks they would need.
var arrayMembers = map[string]func(recv *Arr, args []Value) (Value, *jsError){
	"join":          arrJoin,
	"toString":      arrToString,
	"pop":           arrPop,
	"push":          arrPush,
	"shift":         arrShift,
	"unshift":       arrUnshift,
	"reverse":       arrReverse,
	"slice":         arrSlice,
	"splice":        arrSplice,
	"concat":        arrConcat,
	"indexOf":       arrIndexOf,
	"lastIndexOf":   arrLastIndexOf,
	"includes":      arrIncludes,
	"sort":          arrSort,
	"fill":          arrFill,
	"copyWithin":    arrCopyWithin,
	"flat":          arrFlat,
	"at":            arrAt,
	"findIndex":     arrFindIndex,
	"findLast":      arrFindLast,
	"findLastIndex": arrFindLastIndex,
	"keys":          arrKeys,
	"entries":       arrEntries,
	"toString2":     arrToString,
}

func arrJoin(a *Arr, args []Value) (Value, *jsError) {
	sep := ","
	if len(args) > 0 && !isUndefined(args[0]) {
		sep = toString(args[0])
	}
	var b strings.Builder
	for i, item := range a.Items {
		if i > 0 {
			b.WriteString(sep)
		}
		if !isNullOrUndefined(item) {
			b.WriteString(toString(item))
		}
	}
	return Str(b.String()), nil
}

func arrToString(a *Arr, args []Value) (Value, *jsError) { return arrJoin(a, nil) }

func arrPop(a *Arr, args []Value) (Value, *jsError) {
	if len(a.Items) == 0 {
		return Undefined{}, nil
	}
	v := a.Items[len(a.Items)-1]
	a.Items = a.Items[:len(a.Items)-1]
	return v, nil
}

func arrPush(a *Arr, args []Value) (Value, *jsError) {
	a.Items = append(a.Items, args...)
	return Num(float64(len(a.Items))), nil
}

func arrShift(a *Arr, args []Value) (Value, *jsError) {
	if len(a.Items) == 0 {
		return Undefined{}, nil
	}
	v := a.Items[0]
	a.Items = a.Items[1:]
	return v, nil
}

func arrUnshift(a *Arr, args []Value) (Value, *jsError) {
	a.Items = append(append([]Value{}, args...), a.Items...)
	return Num(float64(len(a.Items))), nil
}

func arrReverse(a *Arr, args []Value) (Value, *jsError) {
	for i, j := 0, len(a.Items)-1; i < j; i, j = i+1, j-1 {
		a.Items[i], a.Items[j] = a.Items[j], a.Items[i]
	}
	return a, nil
}

func arrSlice(a *Arr, args []Value) (Value, *jsError) {
	start, end := sliceArgs(args, len(a.Items))
	out := &Arr{}
	out.Items = append(out.Items, a.Items[start:end]...)
	return out, nil
}

// sliceArgs resolves the start and end arguments of slice-like methods.
func sliceArgs(args []Value, n int) (int, int) {
	start := 0
	if len(args) > 0 && !isUndefined(args[0]) {
		v := toNumeric(args[0])
		start = int(v)
		if start < 0 {
			start += n
		}
		if start < 0 {
			start = 0
		}
		if start > n {
			start = n
		}
	}
	end := n
	if len(args) > 1 && !isUndefined(args[1]) {
		v := toNumeric(args[1])
		end = int(v)
		if end < 0 {
			end += n
		}
		if end < 0 {
			end = 0
		}
		if end > n {
			end = n
		}
	}
	if start > end {
		return end, end
	}
	return start, end
}

func arrSplice(a *Arr, args []Value) (Value, *jsError) {
	n := len(a.Items)
	var removed []Value
	if len(args) == 0 {
		removed = a.Items[:]
		a.Items = nil
		return &Arr{Items: removed}, nil
	}
	startF := toNumeric(args[0])
	start := int(startF)
	if start < 0 {
		start += n
	}
	if start < 0 {
		start = 0
	}
	if start > n {
		start = n
	}
	deleteCount := 0
	if len(args) > 1 {
		deleteCount = int(toNumeric(args[1]))
		if deleteCount < 0 {
			deleteCount = 0
		}
		if deleteCount > n-start {
			deleteCount = n - start
		}
	} else {
		deleteCount = n - start
	}
	removed = append([]Value{}, a.Items[start:start+deleteCount]...)
	tail := append([]Value{}, a.Items[start+deleteCount:]...)
	a.Items = append(a.Items[:start:start], args[minInt(2, len(args)):]...)
	a.Items = append(a.Items, tail...)
	return &Arr{Items: removed}, nil
}

func arrConcat(a *Arr, args []Value) (Value, *jsError) {
	out := &Arr{}
	out.Items = append(out.Items, a.Items...)
	for _, arg := range args {
		if other, ok := arg.(*Arr); ok {
			out.Items = append(out.Items, other.Items...)
		} else {
			out.Items = append(out.Items, arg)
		}
	}
	return out, nil
}

func arrIndexOf(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Num(-1), nil
	}
	from := 0
	if len(args) > 1 {
		from = maxInt(int(toNumeric(args[1])), 0)
	}
	for i := from; i < len(a.Items); i++ {
		if strictEqual(a.Items[i], args[0]) {
			return Num(float64(i)), nil
		}
	}
	return Num(-1), nil
}

func arrLastIndexOf(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Num(-1), nil
	}
	from := len(a.Items) - 1
	if len(args) > 1 && !isUndefined(args[1]) {
		f := int(toNumeric(args[1]))
		if f < len(a.Items) {
			from = f
		}
	}
	for i := from; i >= 0; i-- {
		if strictEqual(a.Items[i], args[0]) {
			return Num(float64(i)), nil
		}
	}
	return Num(-1), nil
}

func arrIncludes(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Bool(false), nil
	}
	for _, item := range a.Items {
		if looseEqual(item, args[0]) {
			return Bool(true), nil
		}
	}
	return Bool(false), nil
}

func arrSort(a *Arr, args []Value) (Value, *jsError) {
	sortArray(a)
	return a, nil
}

func arrFill(a *Arr, args []Value) (Value, *jsError) {
	var v Value = Undefined{}
	if len(args) > 0 {
		v = args[0]
	}
	start, end := fillArgs(args, len(a.Items))
	for i := start; i < end; i++ {
		a.Items[i] = v
	}
	return a, nil
}

// fillArgs resolves the start and end arguments of fill and copyWithin, which
// treat missing values differently from slice.
func fillArgs(args []Value, n int) (int, int) {
	start, end := 0, n
	if len(args) > 1 && !isUndefined(args[1]) {
		start = int(toNumeric(args[1]))
		if start < 0 {
			start += n
		}
		if start < 0 {
			start = 0
		}
	}
	if len(args) > 2 && !isUndefined(args[2]) {
		end = int(toNumeric(args[2]))
		if end < 0 {
			end += n
		}
		if end < 0 {
			end = 0
		}
		if end > n {
			end = n
		}
	}
	if start > n {
		start = n
	}
	if end < start {
		end = start
	}
	return start, end
}

func arrCopyWithin(a *Arr, args []Value) (Value, *jsError) {
	n := len(a.Items)
	target, start, end := copyWithinArgs(args, n)
	src := append([]Value{}, a.Items[start:end]...)
	for i, v := range src {
		if target+i >= n {
			break
		}
		a.Items[target+i] = v
	}
	return a, nil
}

func copyWithinArgs(args []Value, n int) (int, int, int) {
	resolve := func(idx int, def int) int {
		if len(args) <= idx || isUndefined(args[idx]) {
			return def
		}
		v := int(toNumeric(args[idx]))
		if v < 0 {
			v += n
		}
		if v < 0 {
			return 0
		}
		if v > n {
			return n
		}
		return v
	}
	target := resolve(0, 0)
	start := resolve(1, 0)
	end := resolve(2, n)
	return target, start, end
}

func arrFlat(a *Arr, args []Value) (Value, *jsError) {
	depth := 1.0
	if len(args) > 0 && !isUndefined(args[0]) {
		depth = toNumeric(args[0])
	}
	return flatten(a, depth), nil
}

func flatten(a *Arr, depth float64) Value {
	if depth < 0 {
		return a
	}
	out := &Arr{}
	for _, item := range a.Items {
		if child, ok := item.(*Arr); ok && depth >= 1 {
			inner := flatten(child, depth-1)
			out.Items = append(out.Items, inner.(*Arr).Items...)
			continue
		}
		out.Items = append(out.Items, item)
	}
	return out
}

func arrAt(a *Arr, args []Value) (Value, *jsError) {
	if len(args) == 0 {
		return Undefined{}, nil
	}
	i := int(toNumeric(args[0]))
	if i < 0 {
		i += len(a.Items)
	}
	if i < 0 || i >= len(a.Items) {
		return Undefined{}, nil
	}
	return a.Items[i], nil
}

func arrFindIndex(a *Arr, args []Value) (Value, *jsError) {
	return Num(-1), nil
}

func arrFindLast(a *Arr, args []Value) (Value, *jsError) {
	return Undefined{}, nil
}

func arrFindLastIndex(a *Arr, args []Value) (Value, *jsError) {
	return Num(-1), nil
}

func arrKeys(a *Arr, args []Value) (Value, *jsError) {
	out := &Arr{}
	for i := range a.Items {
		out.Items = append(out.Items, Num(float64(i)))
	}
	return out, nil
}

func arrEntries(a *Arr, args []Value) (Value, *jsError) {
	out := &Arr{}
	for i, v := range a.Items {
		out.Items = append(out.Items, &Arr{Items: []Value{Num(float64(i)), v}})
	}
	return out, nil
}
