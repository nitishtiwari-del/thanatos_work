package jsonata

import (
	"strconv"
	"time"

	"github.com/jsonata-js/jsonata/internal/jsregexp"
)

// Regexp is a compiled regular expression, as used by the regular
// expression literals of the language and by the functions that take one.
type Regexp = jsregexp.Regexp

// Match describes one match of a regular expression.
type Match = jsregexp.Match

// RegexEngine compiles a pattern written with the given flags. An
// expression can be given its own engine through the options.
type RegexEngine func(pattern, flags string) (Regexp, error)

// defaultRegexEngine compiles patterns with the regular expression engine of
// this module, which implements the regular expressions of JavaScript.
func defaultRegexEngine(pattern, flags string) (Regexp, error) {
	return jsregexp.Compile(pattern, flags)
}

// Callbacks are called around the evaluation of every node of an
// expression. A callback that returns an error stops the evaluation, which
// is how an expression can be timeboxed.
type Callbacks struct {
	Enter func(node any, input any) error
	Exit  func(node any, input any, result any) error
}

// Options control how an expression is compiled and evaluated.
type Options struct {
	// Recover records syntax errors in the expression instead of reporting
	// them, and builds the best syntax tree it can.
	Recover bool
	// Timeout limits how long an evaluation may run for.
	Timeout time.Duration
	// MaxDepth limits how deep the evaluation may recurse.
	MaxDepth int
	// MaxSequenceLength limits the length of the sequences built while the
	// expression is evaluated.
	MaxSequenceLength int
	// RegexEngine compiles the regular expressions of the expression.
	RegexEngine RegexEngine
	// Callbacks are called around the evaluation of every node.
	Callbacks Callbacks
}

func (o *Options) engine() RegexEngine {
	if o != nil && o.RegexEngine != nil {
		return o.RegexEngine
	}
	return defaultRegexEngine
}

// Function describes a function implemented in Go that an expression can
// call.
type Function struct {
	// Arity is the number of arguments the function declares; the higher
	// order functions use it to decide how many arguments to pass.
	Arity int
	// Signature is the JSONata signature of the function, between angle
	// brackets, or empty when the arguments are not checked.
	Signature string
	// Call invokes the function. An argument that the call did not supply
	// is nil, and a nil result stands for an undefined one.
	Call func(ctx *Context, args []any) (any, error)
}

// Context gives a function implemented in Go access to the evaluation it is
// part of.
type Context struct {
	call *callContext
}

// Invoke calls a function value of the language, which may be a lambda
// defined in the expression or one of the built-in functions.
func (c *Context) Invoke(fn any, args ...any) (any, error) {
	return callFunction(c.call, fn, args)
}

// Input returns the input document of the evaluation.
func (c *Context) Input() any {
	return c.call.input
}

// NewFunction returns a function value that can be bound to a name, passed
// to the functions of the language, or returned from another function.
func NewFunction(fn Function) (Callable, error) {
	// The parameters are named so that the function can be applied
	// partially, which binds the arguments by name.
	params := make([]string, 0, fn.Arity)
	for i := 1; i <= fn.Arity; i++ {
		params = append(params, "arg"+strconv.Itoa(i))
	}
	native := &nativeFn{
		name:   "function",
		params: params,
		arity:  fn.Arity,
		impl: func(ctx *callContext, args []any) (any, error) {
			return fn.Call(&Context{call: ctx}, args)
		},
	}
	if fn.Signature != "" {
		parsed, err := parseSignature(fn.Signature)
		if err != nil {
			return nil, err
		}
		native.signature = parsed
	}
	return native, nil
}

// Expr is a compiled JSONata expression. It can be evaluated any number of
// times, but not from several goroutines at once.
type Expr struct {
	ast         *Object
	errors      []*Error
	environment *environment
	options     *Options
}

// Compile compiles a JSONata expression.
func Compile(expression string) (*Expr, error) {
	return CompileWithOptions(expression, nil)
}

// CompileWithOptions compiles a JSONata expression with the given options.
func CompileWithOptions(expression string, options *Options) (*Expr, error) {
	recoverMode := options != nil && options.Recover
	ast, err := parse(expression, recoverMode, options.engine())
	if err != nil {
		// insert the error message into the structure
		populateMessage(asError(err))
		return nil, err
	}
	var errors []*Error
	if recorded, ok := ast.Lookup("errors").(*Array); ok {
		for _, item := range recorded.Items {
			errors = append(errors, item.(*Error))
		}
		ast.Delete("errors")
	}
	expr := &Expr{ast: ast, errors: errors, options: options}
	// $now() and $millis() report the timestamp of the evaluation they are
	// called from, so they are bound for each expression rather than being
	// part of the standard library.
	expr.environment = createFrame(staticFrame())
	expr.environment.bind("now", &nativeFn{
		name:      "now",
		params:    []string{"picture", "timezone"},
		arity:     2,
		signature: mustParseSignature("<s?s?:s>"),
		impl: func(ctx *callContext, args []any) (any, error) {
			return functionFromMillis(append([]any{float64(ctx.exec.timestamp.UnixMilli())}, args...))
		},
	})
	expr.environment.bind("millis", &nativeFn{
		name:      "millis",
		arity:     0,
		signature: mustParseSignature("<:n>"),
		impl: func(ctx *callContext, _ []any) (any, error) {
			return float64(ctx.exec.timestamp.UnixMilli()), nil
		},
	})
	return expr, nil
}

// mustParseSignature parses one of the signatures of the library, which are
// written into the source and must therefore be valid.
func mustParseSignature(definition string) *signature {
	parsed, err := parseSignature(definition)
	if err != nil {
		panic("jsonata: invalid signature " + definition + ": " + err.Error())
	}
	return parsed
}

// Evaluate evaluates the expression against the input document, with the
// given variable bindings. A result of nil means that the expression
// returned no value.
func (e *Expr) Evaluate(input any, bindings map[string]any) (any, error) {
	// throw if the expression compiled with syntax errors
	if len(e.errors) > 0 {
		err := newError("S0500").at(0)
		populateMessage(err)
		return nil, err
	}

	execEnv := createFrame(e.environment)

	// add any variable bindings that may have been passed in
	for name, value := range bindings {
		execEnv.bind(name, value)
	}

	// put the input document into the environment as the root object
	execEnv.bind("$", input)

	// capture the timestamp and put it in the execution environment: the
	// $now() and $millis() functions return this value whenever they are
	// called
	timestamp := time.Now()
	exec := &execution{
		options:   e.options,
		started:   timestamp,
		timestamp: timestamp,
		engine:    e.options.engine(),
	}
	execEnv.exec = exec

	// if the input is a JSON array, then wrap it in a singleton sequence so
	// it gets treated as a single input
	if arr, ok := input.(*Array); ok && !arr.sequence {
		wrapper := exec.createSequence(input)
		wrapper.outerWrapper = true
		input = wrapper
	}

	result, err := exec.evaluate(e.ast, input, execEnv)
	if err != nil {
		// insert the error message into the structure
		populateMessage(asError(err))
		return nil, err
	}
	return result, nil
}

// Assign binds a value to a name in the expression's environment.
func (e *Expr) Assign(name string, value any) {
	e.environment.bind(name, value)
}

// RegisterFunction binds a function implemented in Go to a name in the
// expression's environment.
func (e *Expr) RegisterFunction(name string, fn Function) error {
	value, err := NewFunction(fn)
	if err != nil {
		return err
	}
	if native, ok := value.(*nativeFn); ok {
		native.name = name
	}
	e.environment.bind(name, value)
	return nil
}

// AST returns the syntax tree of the expression.
func (e *Expr) AST() any {
	return e.ast
}

// Errors returns the errors recorded while the expression was compiled in
// recovery mode.
func (e *Expr) Errors() []*Error {
	return e.errors
}

// Unmarshal parses JSON text into the value model of the language.
func Unmarshal(data []byte) (any, error) {
	return jsonParse(string(data))
}

// Marshal returns the JSON form of a value, writing function values as
// empty strings. The second result is false when the value has no JSON
// form, which is the case for an undefined result.
func Marshal(value any) ([]byte, bool, error) {
	text, defined, err := jsonStringifyFunctionsAsEmpty(value)
	if err != nil {
		return nil, false, err
	}
	if !defined {
		return nil, false, nil
	}
	return []byte(text), true, nil
}

// NewError returns a JSONata error with the given code and message. It
// allows a function registered with an expression to report an error that
// callers can recognise.
func NewError(code, message string) *Error {
	err := newError(code)
	if message != "" {
		err.withMessage(message)
	}
	return err
}

// builtin describes one of the functions of the standard library. The
// params are the parameter names of the reference implementation, which
// determine both the arity of the function and how it is partially applied.
type builtin struct {
	name      string
	params    []string
	signature string
	impl      func(ctx *callContext, args []any) (any, error)
}

// builtins is the standard library of the language.
var builtins = []builtin{
	{"sum", []string{"args"}, "<a<n>:n>", func(_ *callContext, args []any) (any, error) {
		return functionSum(args)
	}},
	{"count", []string{"args"}, "<a:n>", func(_ *callContext, args []any) (any, error) {
		return functionCount(args)
	}},
	{"max", []string{"args"}, "<a<n>:n>", func(_ *callContext, args []any) (any, error) {
		return functionMax(args)
	}},
	{"min", []string{"args"}, "<a<n>:n>", func(_ *callContext, args []any) (any, error) {
		return functionMin(args)
	}},
	{"average", []string{"args"}, "<a<n>:n>", func(_ *callContext, args []any) (any, error) {
		return functionAverage(args)
	}},
	{"string", []string{"arg", "prettify = false"}, "<x-b?:s>", func(_ *callContext, args []any) (any, error) {
		prettify, _ := argAt(args, 1).(bool)
		return functionString(argAt(args, 0), prettify)
	}},
	{"substring", []string{"str", "start", "length"}, "<s-nn?:s>", func(_ *callContext, args []any) (any, error) {
		return functionSubstring(args)
	}},
	{"substringBefore", []string{"str", "chars"}, "<s-s:s>", func(_ *callContext, args []any) (any, error) {
		return functionSubstringBefore(args)
	}},
	{"substringAfter", []string{"str", "chars"}, "<s-s:s>", func(_ *callContext, args []any) (any, error) {
		return functionSubstringAfter(args)
	}},
	{"lowercase", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionLowercase(args)
	}},
	{"uppercase", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionUppercase(args)
	}},
	{"length", []string{"str"}, "<s-:n>", func(_ *callContext, args []any) (any, error) {
		return functionLength(args)
	}},
	{"trim", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionTrim(args)
	}},
	{"pad", []string{"str", "width", "char"}, "<s-ns?:s>", func(_ *callContext, args []any) (any, error) {
		return functionPad(args)
	}},
	{"match", []string{"str", "regex", "limit"}, "<s-f<s:o>n?:a<o>>", functionMatch},
	{"contains", []string{"str", "token"}, "<s-(sf):b>", functionContains},
	{"replace", []string{"str", "pattern", "replacement", "limit"}, "<s-(sf)(sf)n?:s>", functionReplace},
	{"split", []string{"str", "separator", "limit"}, "<s-(sf)n?:a<s>>", functionSplit},
	{"join", []string{"strs", "separator"}, "<a<s>s?:s>", func(_ *callContext, args []any) (any, error) {
		return functionJoin(args)
	}},
	{"formatNumber", []string{"value", "picture", "options"}, "<n-so?:s>", func(_ *callContext, args []any) (any, error) {
		value, ok := argNumber(args, 0)
		if !ok {
			return nil, nil
		}
		picture, _ := argString(args, 1)
		options, _ := argAt(args, 2).(*Object)
		return functionFormatNumber(value, picture, options)
	}},
	{"formatBase", []string{"value", "radix"}, "<n-n?:s>", func(_ *callContext, args []any) (any, error) {
		return functionFormatBase(args)
	}},
	{"formatInteger", []string{"value", "picture"}, "<n-s:s>", func(_ *callContext, args []any) (any, error) {
		return functionFormatInteger(args)
	}},
	{"parseInteger", []string{"value", "picture"}, "<s-s:n>", func(_ *callContext, args []any) (any, error) {
		return functionParseInteger(args)
	}},
	{"number", []string{"arg"}, "<(nsb)-:n>", func(_ *callContext, args []any) (any, error) {
		return functionNumber(args)
	}},
	{"floor", []string{"arg"}, "<n-:n>", func(_ *callContext, args []any) (any, error) {
		return functionFloor(args)
	}},
	{"ceil", []string{"arg"}, "<n-:n>", func(_ *callContext, args []any) (any, error) {
		return functionCeil(args)
	}},
	{"round", []string{"arg", "precision"}, "<n-n?:n>", func(_ *callContext, args []any) (any, error) {
		return functionRound(args)
	}},
	{"abs", []string{"arg"}, "<n-:n>", func(_ *callContext, args []any) (any, error) {
		return functionAbs(args)
	}},
	{"sqrt", []string{"arg"}, "<n-:n>", func(_ *callContext, args []any) (any, error) {
		return functionSqrt(args)
	}},
	{"power", []string{"arg", "exp"}, "<n-n:n>", func(_ *callContext, args []any) (any, error) {
		return functionPower(args)
	}},
	{"random", nil, "<:n>", func(_ *callContext, _ []any) (any, error) {
		return functionRandom()
	}},
	{"boolean", []string{"arg"}, "<x-:b>", func(_ *callContext, args []any) (any, error) {
		return functionBoolean(argAt(args, 0))
	}},
	{"not", []string{"arg"}, "<x-:b>", func(_ *callContext, args []any) (any, error) {
		return functionNot(args)
	}},
	{"map", []string{"arr", "func"}, "<af>", functionMap},
	{"zip", nil, "<a+>", func(_ *callContext, args []any) (any, error) {
		return functionZip(args)
	}},
	{"filter", []string{"arr", "func"}, "<af>", functionFilter},
	{"single", []string{"arr", "func"}, "<af?>", functionSingle},
	{"reduce", []string{"sequence", "func", "init"}, "<afj?:j>", functionFoldLeft},
	{"sift", []string{"arg", "func"}, "<o-f?:o>", functionSift},
	{"keys", []string{"arg"}, "<x-:a<s>>", func(ctx *callContext, args []any) (any, error) {
		return ctx.exec.functionKeys(argAt(args, 0)), nil
	}},
	{"lookup", []string{"input", "key"}, "<x-s:x>", func(ctx *callContext, args []any) (any, error) {
		return ctx.exec.functionLookup(argAt(args, 0), argText(args, 1)), nil
	}},
	{"append", []string{"arg1", "arg2"}, "<xx:a>", func(ctx *callContext, args []any) (any, error) {
		return ctx.exec.functionAppend(argAt(args, 0), argAt(args, 1))
	}},
	{"exists", []string{"arg"}, "<x:b>", func(_ *callContext, args []any) (any, error) {
		return functionExists(args)
	}},
	{"spread", []string{"arg"}, "<x-:a<o>>", func(ctx *callContext, args []any) (any, error) {
		return ctx.exec.functionSpread(argAt(args, 0))
	}},
	{"merge", []string{"arg"}, "<a<o>:o>", func(_ *callContext, args []any) (any, error) {
		return functionMerge(args)
	}},
	{"reverse", []string{"arr"}, "<a:a>", func(_ *callContext, args []any) (any, error) {
		return functionReverse(args)
	}},
	{"each", []string{"obj", "func"}, "<o-f:a>", functionEach},
	{"error", []string{"message"}, "<s?:x>", func(_ *callContext, args []any) (any, error) {
		return functionError(args)
	}},
	{"assert", []string{"condition", "message"}, "<bs?:x>", func(_ *callContext, args []any) (any, error) {
		return functionAssert(args)
	}},
	{"type", []string{"value"}, "<x:s>", func(_ *callContext, args []any) (any, error) {
		return functionType(args)
	}},
	{"sort", []string{"arr", "comparator"}, "<af?:a>", functionSort},
	{"shuffle", []string{"arr"}, "<a:a>", func(_ *callContext, args []any) (any, error) {
		return functionShuffle(args)
	}},
	{"distinct", []string{"arr"}, "<x:x>", func(ctx *callContext, args []any) (any, error) {
		return ctx.exec.functionDistinct(argAt(args, 0))
	}},
	{"base64encode", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionBase64Encode(args)
	}},
	{"base64decode", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionBase64Decode(args)
	}},
	{"encodeUrlComponent", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionEncodeURLComponent(args)
	}},
	{"encodeUrl", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionEncodeURL(args)
	}},
	{"decodeUrlComponent", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionDecodeURLComponent(args)
	}},
	{"decodeUrl", []string{"str"}, "<s-:s>", func(_ *callContext, args []any) (any, error) {
		return functionDecodeURL(args)
	}},
	{"eval", []string{"expr", "focus"}, "<sx?:x>", functionEval},
	{"toMillis", []string{"timestamp", "picture"}, "<s-s?:n>", functionToMillis},
	{"fromMillis", []string{"millis", "picture", "timezone"}, "<n-s?s?:s>", func(_ *callContext, args []any) (any, error) {
		return functionFromMillis(args)
	}},
	{"clone", []string{"arg"}, "<(oa)-:o>", func(_ *callContext, args []any) (any, error) {
		return functionClone(args)
	}},
}

// staticFrame returns a frame holding the standard library. A frame is
// built for each expression, because the call site recorded on a function
// belongs to the expression that invokes it.
func staticFrame() *environment {
	frame := createFrame(nil)
	for _, fn := range builtins {
		frame.bind(fn.name, &nativeFn{
			name:      fn.name,
			params:    fn.params,
			arity:     declaredArity(fn.params),
			signature: mustParseSignature(fn.signature),
			impl:      fn.impl,
		})
	}
	return frame
}

// declaredArity returns the number of parameters a function declares before
// the first one that has a default value.
func declaredArity(params []string) int {
	count := 0
	for _, param := range params {
		for _, c := range param {
			if c == '=' {
				return count
			}
		}
		count++
	}
	return count
}
