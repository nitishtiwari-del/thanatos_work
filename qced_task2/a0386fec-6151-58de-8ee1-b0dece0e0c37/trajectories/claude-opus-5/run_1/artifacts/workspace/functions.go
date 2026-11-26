package twig

import (
	"math"
	"math/rand"
	"strings"
)

// templateNotFoundMessage mirrors the message of the PHP source() function.
const templateNotFoundMessage = "Template \"{name}\" is not defined."

type functionFn func(st *parseState, args []jsValue) jsValue

var builtinFunctions map[string]functionFn

func init() {
	builtinFunctions = map[string]functionFn{
		"range": func(st *parseState, args []jsValue) jsValue {
			return functionRange(argAt(args, 0), argAt(args, 1), argAt(args, 2))
		},
		"cycle": func(st *parseState, args []jsValue) jsValue {
			arr := argAt(args, 0)
			i := argAt(args, 1)
			pos := math.Mod(toNumber(i), lengthOfOrThrow(arr))
			if math.IsNaN(pos) {
				return undefined
			}
			v, _ := getMember(arr, numberToString(pos))
			return v
		},
		"dump":                 functionDump,
		"date":                 func(st *parseState, args []jsValue) jsValue { return functionDate(argAt(args, 0)) },
		"block":                functionBlock,
		"parent":               functionParent,
		"attribute":            functionAttribute,
		"max":                  func(st *parseState, args []jsValue) jsValue { return functionMinMax("max", args, 1) },
		"min":                  func(st *parseState, args []jsValue) jsValue { return functionMinMax("min", args, -1) },
		"template_from_string": functionTemplateFromString,
		"random":               functionRandom,
		"source":               functionSource,
	}
}

func argAt(args []jsValue, i int) jsValue {
	if i < len(args) {
		return args[i]
	}
	return undefined
}

// functionRange implements the range function. The bounds keep the values they
// are given, which the original only converts as it walks them.
func functionRange(low, high, step jsValue) jsValue {
	matrix := []jsValue{}
	var inival, endval jsValue
	walker := 1.0
	if truthy(step) {
		walker = toNumber(step)
	}
	chars := false

	lowNaN := math.IsNaN(toNumber(low))
	highNaN := math.IsNaN(toNumber(high))

	switch {
	case !lowNaN && !highNaN:
		inival = jsParseInt(low)
		endval = jsParseInt(high)
	case lowNaN && highNaN:
		chars = true
		inival = charCodeAt(low, 0, "low")
		endval = charCodeAt(high, 0, "high")
	default:
		inival = float64(0)
		if !lowNaN {
			inival = low
		}
		endval = float64(0)
		if !highNaN {
			endval = high
		}
	}

	push := func(v jsValue) {
		if chars {
			matrix = append(matrix, fromUTF16([]uint16{toUint16(toNumber(v))}))
		} else {
			matrix = append(matrix, v)
		}
	}

	if !jsGreater(inival, endval) {
		for jsLessEqual(inival, endval) {
			push(inival)
			inival = jsAdd(inival, walker)
		}
	} else {
		for jsGreaterEqual(inival, endval) {
			push(inival)
			inival = toNumber(inival) - walker
		}
	}

	return newArr(matrix...)
}

// charCodeAt mirrors String.prototype.charCodeAt on a value. The name is the
// one the original reads the method from, which its error message names.
func charCodeAt(v jsValue, i int, name string) float64 {
	s, ok := stringValue(v)
	if !ok {
		switch v.(type) {
		case nil:
			panic(typeError("Cannot read properties of null (reading 'charCodeAt')"))
		case undefinedT:
			panic(typeError("Cannot read properties of undefined (reading 'charCodeAt')"))
		}
		panic(typeError(name + ".charCodeAt is not a function"))
	}
	u := utf16CodeUnitAt(s, i)
	if u < 0 {
		return math.NaN()
	}
	return float64(u)
}

func functionDump(st *parseState, args []jsValue) jsValue {
	const eol = "\n"
	const indentChar = "  "
	indentTimes := 0
	var out strings.Builder

	indent := func(times int) string {
		return strings.Repeat(indentChar, times)
	}

	var dumpVar func(variable jsValue)

	displayVar := func(variable jsValue) {
		out.WriteString(indent(indentTimes))
		switch t := variable.(type) {
		case *jsObj, *jsArr, *jsMarkup, *jsDate, *Template, nil:
			dumpVar(variable)
		case *jsFunc:
			out.WriteString("function()" + eol)
		case string:
			out.WriteString("string(" + numberToString(float64(utf16Len(t))) + ") \"" + t + "\"" + eol)
		case float64:
			out.WriteString("number(" + numberToString(t) + ")" + eol)
		case bool:
			out.WriteString("bool(" + toStringValue(t) + ")" + eol)
		}
	}

	dumpVar = func(variable jsValue) {
		switch {
		case variable == nil:
			out.WriteString("NULL" + eol)
		case isUndef(variable):
			out.WriteString("undefined" + eol)
		case typeofObject(variable):
			out.WriteString(indent(indentTimes) + "object")
			indentTimes++
			keys := jsObjectKeys(variable)
			out.WriteString("(" + numberToString(float64(len(keys))) + ") {" + eol)
			for _, key := range keys {
				out.WriteString(indent(indentTimes) + "[" + key + "]=> " + eol)
				v, _ := getMember(variable, key)
				displayVar(v)
			}
			indentTimes--
			out.WriteString(indent(indentTimes) + "}" + eol)
		default:
			displayVar(variable)
		}
	}

	argsCopy := append([]jsValue{}, args...)
	if len(argsCopy) == 0 {
		argsCopy = append(argsCopy, st.require("context").context)
	}

	for _, variable := range argsCopy {
		dumpVar(variable)
	}

	return out.String()
}

// functionDate implements the date function.
func functionDate(date jsValue) jsValue {
	switch {
	case isNullish(date) || isEmptyString(date):
		return newDateFromMS(float64(nowMillis()))
	}

	if d, ok := date.(*jsDate); ok {
		return d
	}

	if s, ok := stringValue(date); ok {
		if isAllDigits(s) {
			return newDateFromMS(toNumber(date) * 1000)
		}
		t, _ := strtotime(s, 0, false)
		return newDateFromMS(t * 1000)
	}

	if n, ok := date.(float64); ok {
		return newDateFromMS(n * 1000)
	}

	throwTwig("Unable to parse date " + toStringValue(date))
	return nil
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigitByte(s[i]) {
			return false
		}
	}
	return true
}

func functionBlock(st *parseState, args []jsValue) jsValue {
	blockName := propertyKey(argAt(args, 0))
	block := st.require("getBlock").getBlock(blockName, false)
	if block != nil {
		return block.render(st, st.context)
	}
	return undefined
}

func functionParent(st *parseState, args []jsValue) jsValue {
	token := st.require("getNestingStackToken").getNestingStackToken(ltBlock)
	if token == nil {
		panic(typeError("Cannot read properties of undefined (reading 'blockName')"))
	}
	block := st.getBlock(token.blockName, true)
	if block == nil {
		panic(typeError("Cannot read properties of undefined (reading 'render')"))
	}
	return block.render(st, st.context)
}

func functionAttribute(st *parseState, args []jsValue) jsValue {
	object := argAt(args, 0)
	method := argAt(args, 1)
	params := argAt(args, 2)

	if isInstanceOfObject(object) {
		key := propertyKey(method)
		if hasOwn(object, key) {
			v, _ := getMember(object, key)
			if fn, ok := v.(*jsFunc); ok {
				var callArgs []jsValue
				if arr, isArr := params.(*jsArr); isArr {
					callArgs = arr.items
				}
				return fn.call(callArgs)
			}
			return v
		}
	}

	if !truthy(object) {
		return undefined
	}
	v, _ := getMember(object, propertyKey(method))
	if !truthy(v) {
		return undefined
	}
	return v
}

func functionMinMax(name string, args []jsValue, wanted int) jsValue {
	values := argAt(args, 0)
	if isInstanceOfObject(values) {
		if o, ok := values.(*jsObj); ok {
			o.Delete("_keys")
		}
		return phpMinMax(name, []jsValue{values}, wanted)
	}
	// The first parameter is always passed on, even when it is missing.
	all := append([]jsValue{values}, args[min(1, len(args)):]...)
	return phpMinMax(name, all, wanted)
}

func functionTemplateFromString(st *parseState, args []jsValue) jsValue {
	template := argAt(args, 0)
	if isUndef(template) {
		template = ""
	}
	return newTemplate(st.require("template").template.env, templateParams{
		data:    toStringValue(template),
		hasData: true,
		options: st.template.options,
	})
}

const limitInt31 = 0x80000000

func functionRandom(st *parseState, args []jsValue) jsValue {
	value := argAt(args, 0)

	getRandomNumber := func(n float64) float64 {
		r := math.Floor(rand.Float64() * limitInt31)
		minV := math.Min(0, n)
		maxV := math.Max(0, n)
		return minV + math.Floor((maxV-minV+1)*r/limitInt31)
	}

	switch t := value.(type) {
	case float64:
		return getRandomNumber(t)
	case string:
		idx := getRandomNumber(float64(utf16Len(t)) - 1)
		return utf16CharAt(t, int(idx))
	case *jsMarkup:
		idx := getRandomNumber(float64(utf16Len(t.s)) - 1)
		return utf16CharAt(t.s, int(idx))
	case *jsArr:
		idx := getRandomNumber(float64(t.Len()) - 1)
		return t.At(int(idx))
	}

	if isInstanceOfObject(value) {
		keys := jsObjectKeys(value)
		idx := int(getRandomNumber(float64(len(keys)) - 1))
		if idx < 0 || idx >= len(keys) {
			return undefined
		}
		v, _ := getMember(value, keys[idx])
		return v
	}

	return getRandomNumber(limitInt31 - 1)
}

// functionSource returns the content of a template without rendering it.
func functionSource(st *parseState, args []jsValue) jsValue {
	name := argAt(args, 0)
	ignoreMissing := argAt(args, 1)

	namespaces := st.require("template").template.options.namespaces
	path := toStringValue(name)
	if namespaces != nil {
		path = expandNamespace(namespaces, path)
	}

	var templateSource jsValue = undefined
	templateFound := false

	// The original logs problems loading the template and carries on with the
	// template reported as missing.
	if loadErr := catchThrown(func() {
		templateSource = loadRemote(st.template.env, toStringValue(name), &templateParams{
			id:         toStringValue(name),
			hasID:      true,
			path:       path,
			hasPath:    true,
			parser:     "source",
			options:    st.template.options,
			sourceOnly: true,
		})
		if isNullish(templateSource) {
			templateSource = ""
		} else {
			templateFound = true
		}
	}); loadErr != nil {
		templateSource = undefined
		templateFound = false
	}

	if !templateFound && !truthy(ignoreMissing) {
		return replaceFirst(templateNotFoundMessage, "{name}", toStringValue(name))
	}

	return templateSource
}
