package jsonata

// This file registers the built-in functions in the static frame, following
// the reference implementation's function registration.

// defineFunction creates a function definition from an implementation and a
// signature.
func defineFunction(name string, arity int, implementation func(focus *Focus, args []Value) (Value, *Error), signature string) *Func {
	def := &Func{
		Name:           name,
		Arity:          arity,
		Implementation: implementation,
	}
	if signature != "" {
		sig, err := parseSignature(signature)
		if err == nil {
			def.Signature = sig
		}
	}
	return def
}

// staticFrame is the frame of built-in function bindings that every
// evaluation starts from.
var staticFrame = buildStaticFrame()

// buildStaticFrame creates the frame of built-in functions.
func buildStaticFrame() *Frame {
	frame := &Frame{bindings: map[string]Value{}}
	bind := func(name, signature string, arity int, implementation func(focus *Focus, args []Value) (Value, *Error)) {
		frame.Bind(name, defineFunction(name, arity, implementation, signature))
	}

	bind("sum", "<a<n>:n>", 1, fnSum)
	bind("count", "<a:n>", 1, fnCount)
	bind("max", "<a<n>:n>", 1, fnMax)
	bind("min", "<a<n>:n>", 1, fnMin)
	bind("average", "<a<n>:n>", 1, fnAverage)
	bind("string", "<x-b?:s>", 1, fnString)
	bind("substring", "<s-nn?:s>", 2, fnSubstring)
	bind("substringBefore", "<s-s:s>", 2, fnSubstringBefore)
	bind("substringAfter", "<s-s:s>", 2, fnSubstringAfter)
	bind("lowercase", "<s-:s>", 1, fnLowercase)
	bind("uppercase", "<s-:s>", 1, fnUppercase)
	bind("length", "<s-:n>", 1, fnLength)
	bind("trim", "<s-:s>", 1, fnTrim)
	bind("pad", "<s-ns?:s>", 2, fnPad)
	bind("match", "<s-f<s:o>n?:a<o>>", 2, fnMatch)
	bind("contains", "<s-(sf):b>", 2, fnContains)
	bind("replace", "<s-(sf)(sf)n?:s>", 3, fnReplace)
	bind("split", "<s-(sf)n?:a<s>>", 2, fnSplit)
	bind("join", "<a<s>s?:s>", 1, fnJoin)
	bind("formatNumber", "<n-so?:s>", 2, fnFormatNumber)
	bind("formatBase", "<n-n?:s>", 2, fnFormatBase)
	bind("formatInteger", "<n-s:s>", 2, fnFormatInteger)
	bind("parseInteger", "<s-s:n>", 2, fnParseInteger)
	bind("number", "<(nsb)-:n>", 1, fnNumber)
	bind("floor", "<n-:n>", 1, fnFloor)
	bind("ceil", "<n-:n>", 1, fnCeil)
	bind("round", "<n-n?:n>", 1, fnRound)
	bind("abs", "<n-:n>", 1, fnAbs)
	bind("sqrt", "<n-:n>", 1, fnSqrt)
	bind("power", "<n-n:n>", 2, fnPower)
	bind("random", "<:n>", 0, fnRandom)
	bind("boolean", "<x-:b>", 1, fnBoolean)
	bind("not", "<x-:b>", 1, fnNot)
	bind("map", "<af>", 2, fnMap)
	bind("zip", "<a+>", 1, fnZip)
	bind("filter", "<af>", 2, fnFilter)
	bind("single", "<af?>", 2, fnSingle)
	bind("reduce", "<afj?:j>", 3, fnFoldLeft)
	bind("sift", "<o-f?:o>", 2, fnSift)
	bind("keys", "<x-:a<s>>", 1, fnKeys)
	bind("lookup", "<x-s:x>", 2, fnLookup)
	bind("append", "<xx:a>", 2, fnAppend)
	bind("exists", "<x:b>", 1, fnExists)
	bind("spread", "<x-:a<o>>", 1, fnSpread)
	bind("merge", "<a<o>:o>", 1, fnMerge)
	bind("reverse", "<a:a>", 1, fnReverse)
	bind("each", "<o-f:a>", 2, fnEach)
	bind("error", "<s?:x>", 1, fnError)
	bind("assert", "<bs?:x>", 2, fnAssert)
	bind("type", "<x:s>", 1, fnType)
	bind("sort", "<af?:a>", 2, fnSort)
	bind("shuffle", "<a:a>", 1, fnShuffle)
	bind("distinct", "<x:x>", 1, fnDistinct)
	bind("base64encode", "<s-:s>", 1, fnBase64encode)
	bind("base64decode", "<s-:s>", 1, fnBase64decode)
	bind("encodeUrlComponent", "<s-:s>", 1, fnEncodeUrlComponent)
	bind("encodeUrl", "<s-:s>", 1, fnEncodeUrl)
	bind("decodeUrlComponent", "<s-:s>", 1, fnDecodeUrlComponent)
	bind("decodeUrl", "<s-:s>", 1, fnDecodeUrl)
	bind("eval", "<sx?:x>", 2, fnEval)
	bind("toMillis", "<s-s?:n>", 2, fnToMillis)
	bind("fromMillis", "<n-s?s?:s>", 3, fnFromMillis)
	bind("clone", "<(oa)-:o>", 1, fnClone)
	return frame
}
