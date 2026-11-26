/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import "time"

// Expr is a compiled JSONata expression. Its methods evaluate the expression,
// bind variables, and report the syntax tree the parser built.
type Expr struct {
	ast      *Node
	errors   []*Error
	options  *Options
	env      *Frame
	entryHook EvaluateEntryFunc
	exitHook  EvaluateExitFunc
	frameHook func(parent *Frame, frame *Frame)
}

// Compile compiles an expression. A syntax error is reported as a JSONata
// error whose code starts with S.
func Compile(expr string, options *Options) (*Expr, error) {
	recover := false
	if options != nil {
		recover = options.Recover
	}
	ast, err := parse(expr, recover)
	if err != nil {
		if e, ok := err.(*Error); ok {
			populateMessage(e)
		}
		return nil, err
	}
	errors := ast.Errors
	ast.Errors = nil
	ast.unrecord("errors")
	environment := newFrame(nil)
	environment.base = environment

	compiled := &Expr{
		ast:     ast,
		errors:  errors,
		options: options,
		env:     environment,
	}
	compiled.registerBuiltins()
	return compiled, nil
}

// MustCompile compiles an expression, panicking if it does not compile.
func MustCompile(expr string, options *Options) *Expr {
	compiled, err := Compile(expr, options)
	if err != nil {
		panic(err)
	}
	return compiled
}

// Evaluate evaluates the expression against an input document, with the given
// variable bindings. A JSONata error is returned as a JSONata error; anything
// else that goes wrong is returned as some other error.
func (e *Expr) Evaluate(input Value, bindings map[string]Value) (Value, error) {
	if len(e.errors) > 0 {
		// the expression compiled with syntax errors
		err := newError("S0500")
		err.setPosition(0)
		populateMessage(err)
		return nil, err
	}
	execEnv := newFrame(e.env)
	execEnv.base = execEnv
	// add any variable bindings that were passed in
	for name, value := range bindings {
		execEnv.bind(name, value)
	}
	// put the input document into the environment as the root object
	execEnv.bind("$", input)
	// capture the timestamp for this evaluation
	execEnv.timestamp = time.Now()

	ev := &evaluator{
		ast:       e.ast,
		options:   e.options,
		timestamp: execEnv.timestamp,
		start:     time.Now(),
		engine:    defaultRegexEngine,
	}
	if e.options != nil && e.options.RegexEngine != nil {
		ev.engine = e.options.RegexEngine
	}
	ev.entryHook = e.entryHook
	ev.exitHook = e.exitHook

	// if the input is a JSON array, then wrap it in a singleton sequence so it
	// gets treated as a single input
	if arr, ok := input.(*Array); ok && !arr.Sequence {
		wrapped := ev.createSequence(input)
		wrapped.OuterWrapper = true
		input = wrapped
	}

	result, err := ev.evaluate(e.ast, input, execEnv)
	if err != nil {
		if jerr, ok := err.(*Error); ok {
			populateMessage(jerr)
		}
		return nil, err
	}
	return result, nil
}

// Assign binds a variable in the expression's environment.
func (e *Expr) Assign(name string, value Value) {
	e.env.bind(name, value)
}

// RegisterFunction registers a function in the expression's environment. The
// signature, if given, is a JSONata function signature definition, and the
// params are the names of the function's parameters, which partial application
// binds. The implementation receives the validated arguments of a call, and the
// context in which the function was invoked.
func (e *Expr) RegisterFunction(name string, implementation func(focus *Focus, args []Value) (Value, error), signature string, params ...string) {
	fn := defineFunction(implementation, signature, params)
	e.env.bind(name, fn)
}

// AST returns the syntax tree the parser built for the expression.
func (e *Expr) AST() *Node {
	return e.ast
}

// Errors returns the syntax errors the parser recorded in recovery mode.
func (e *Expr) Errors() []*Error {
	return e.errors
}

// EvaluateEntryFunc is called before each node of the syntax tree is evaluated.
type EvaluateEntryFunc func(expr *Node, input Value, env *Frame) error

// EvaluateExitFunc is called after each node of the syntax tree has been
// evaluated, with its result.
type EvaluateExitFunc func(expr *Node, input Value, env *Frame, result Value) error

// FramePushFunc is called when a frame is created, with the enclosing
// environment and the new frame.
type FramePushFunc func(parent *Frame, frame *Frame)

// SetEvaluateEntry sets the function called before each node is evaluated. The
// original implementation provides this hook, and the others below, as the
// internal bindings jsonata.__evaluate_entry and jsonata.__evaluate_exit.
func (e *Expr) SetEvaluateEntry(fn EvaluateEntryFunc) {
	e.entryHook = fn
}

// SetEvaluateExit sets the function called after each node is evaluated.
func (e *Expr) SetEvaluateExit(fn EvaluateExitFunc) {
	e.exitHook = fn
}

// SetFramePush sets the function called when a frame is created.
func (e *Expr) SetFramePush(fn FramePushFunc) {
	e.frameHook = fn
}

// builtin describes a built-in function: its implementation, its signature, the
// names of its parameters, and the number of arguments it takes. The number of
// arguments is the number of parameters the original implementation declares,
// which counts the parameters that the host runtime counts: a parameter with a
// default value does not count.
type builtin struct {
	name      string
	signature string
	params    []string
	arity     int
	impl      func(focus *Focus, args []Value) (Value, error)
}

// builtins are the functions the language provides, with the signatures the
// original implementation registers them with.
var builtins = []builtin{
	{"sum", "<a<n>:n>", []string{"args"}, -1, sum},
	{"count", "<a:n>", []string{"args"}, -1, count},
	{"max", "<a<n>:n>", []string{"args"}, -1, max},
	{"min", "<a<n>:n>", []string{"args"}, -1, min},
	{"average", "<a<n>:n>", []string{"args"}, -1, average},
	{"string", "<x-b?:s>", []string{"arg", "prettify"}, 1, stringImpl},
	{"substring", "<s-nn?:s>", []string{"str", "start", "length"}, -1, substring},
	{"substringBefore", "<s-s:s>", []string{"str", "chars"}, -1, substringBefore},
	{"substringAfter", "<s-s:s>", []string{"str", "chars"}, -1, substringAfter},
	{"lowercase", "<s-:s>", []string{"str"}, -1, lowercase},
	{"uppercase", "<s-:s>", []string{"str"}, -1, uppercase},
	{"length", "<s-:n>", []string{"str"}, -1, length},
	{"trim", "<s-:s>", []string{"str"}, -1, trim},
	{"pad", "<s-ns?:s>", []string{"str", "width", "char"}, -1, pad},
	{"match", "<s-f<s:o>n?:a<o>>", []string{"str", "regex", "limit"}, -1, match},
	{"contains", "<s-(sf):b>", []string{"str", "token"}, -1, contains},
	{"replace", "<s-(sf)(sf)n?:s>", []string{"str", "pattern", "replacement", "limit"}, -1, replace},
	{"split", "<s-(sf)n?:a<s>>", []string{"str", "separator", "limit"}, -1, split},
	{"join", "<a<s>s?:s>", []string{"strs", "separator"}, -1, join},
	{"formatNumber", "<n-so?:s>", []string{"value", "picture", "options"}, -1, formatNumber},
	{"formatBase", "<n-n?:s>", []string{"value", "radix"}, -1, formatBase},
	{"formatInteger", "<n-s:s>", []string{"value", "picture"}, -1, formatInteger},
	{"parseInteger", "<s-s:n>", []string{"value", "picture"}, -1, parseInteger},
	{"number", "<(nsb)-:n>", []string{"arg"}, -1, numberCast},
	{"floor", "<n-:n>", []string{"arg"}, -1, floor},
	{"ceil", "<n-:n>", []string{"arg"}, -1, ceil},
	{"round", "<n-n?:n>", []string{"arg", "precision"}, -1, round},
	{"abs", "<n-:n>", []string{"arg"}, -1, abs},
	{"sqrt", "<n-:n>", []string{"arg"}, -1, sqrt},
	{"power", "<n-n:n>", []string{"arg", "exp"}, -1, power},
	{"random", "<:n>", []string{}, -1, random},
	{"boolean", "<x-:b>", []string{"arg"}, 1, func(focus *Focus, args []Value) (Value, error) {
		return booleanValue(argAt(args, 0))
	}},
	{"not", "<x-:b>", []string{"arg"}, -1, not},
	{"map", "<af>", []string{"arr", "func"}, -1, mapImpl},
	{"zip", "<a+>", []string{}, -1, zip},
	{"filter", "<af>", []string{"arr", "func"}, -1, filterImpl},
	{"single", "<af?>", []string{"arr", "func"}, -1, single},
	{"reduce", "<afj?:j>", []string{"sequence", "func", "init"}, -1, foldLeft},
	{"sift", "<o-f?:o>", []string{"arg", "func"}, -1, sift},
	{"keys", "<x-:a<s>>", []string{"arg"}, -1, keysImpl},
	{"lookup", "<x-s:x>", []string{"input", "key"}, 2, func(focus *Focus, args []Value) (Value, error) {
		return lookup(focus, argAt(args, 0), argAt(args, 1))
	}},
	{"append", "<xx:a>", []string{"arg1", "arg2"}, 2, func(focus *Focus, args []Value) (Value, error) {
		return appendValues(focus, argAt(args, 0), argAt(args, 1))
	}},
	{"exists", "<x:b>", []string{"arg"}, -1, exists},
	{"spread", "<x-:a<o>>", []string{"arg"}, -1, spread},
	{"merge", "<a<o>:o>", []string{"arg"}, -1, merge},
	{"reverse", "<a:a>", []string{"arr"}, -1, reverse},
	{"each", "<o-f:a>", []string{"obj", "func"}, -1, each},
	{"error", "<s?:x>", []string{"message"}, -1, errorImpl},
	{"assert", "<bs?:x>", []string{"condition", "message"}, -1, assert},
	{"type", "<x:s>", []string{"value"}, -1, typeImpl},
	{"sort", "<af?:a>", []string{"arr", "comparator"}, -1, sortImpl},
	{"shuffle", "<a:a>", []string{"arr"}, -1, shuffle},
	{"distinct", "<x:x>", []string{"arr"}, -1, distinct},
	{"base64encode", "<s-:s>", []string{"str"}, 1, base64encode},
	{"base64decode", "<s-:s>", []string{"str"}, 1, base64decode},
	{"encodeUrlComponent", "<s-:s>", []string{"str"}, -1, encodeURLComponent},
	{"encodeUrl", "<s-:s>", []string{"str"}, -1, encodeURL},
	{"decodeUrlComponent", "<s-:s>", []string{"str"}, -1, decodeURLComponent},
	{"decodeUrl", "<s-:s>", []string{"str"}, -1, decodeURL},
	{"eval", "<sx?:x>", []string{"expr", "focus"}, -1, nil},
	{"toMillis", "<s-s?:n>", []string{"timestamp", "picture"}, -1, toMillis},
	{"fromMillis", "<n-s?s?:s>", []string{"millis", "picture", "timezone"}, -1, fromMillis},
	{"clone", "<(oa)-:o>", []string{"arg"}, -1, functionClone},
}

// registerBuiltins binds the built-in functions in the expression's
// environment, and the $now and $millis functions, which return the timestamp
// captured for each evaluation.
func (e *Expr) registerBuiltins() {
	for _, b := range builtins {
		impl := b.impl
		if b.name == "eval" {
			impl = functionEvalImpl
		}
		fn := defineFunction(impl, b.signature, b.params)
		if b.arity >= 0 {
			fn.Arity = b.arity
		}
		e.env.bind(b.name, fn)
	}
	e.env.bind("now", defineFunction(func(focus *Focus, args []Value) (Value, error) {
		return fromMillis(focus, []Value{float64(focus.Env.timestamp.UnixMilli()), argAt(args, 0), argAt(args, 1)})
	}, "<s?s?:s>", []string{"picture", "timezone"}))
	e.env.bind("millis", defineFunction(func(focus *Focus, args []Value) (Value, error) {
		return float64(focus.Env.timestamp.UnixMilli()), nil
	}, "<:n>", nil))
}

// functionEvalImpl implements the $eval function: it parses and evaluates an
// expression against the input of the invocation.
func functionEvalImpl(focus *Focus, args []Value) (Value, error) {
	ev := &evaluator{
		options:   focus.Options,
		engine:    defaultRegexEngine,
		timestamp: focus.Env.timestamp,
		start:     time.Now(),
	}
	return ev.functionEval(focus, args)
}

// Evaluate compiles and evaluates an expression against an input document in one
// call.
func Evaluate(expression string, input Value) (Value, error) {
	compiled, err := Compile(expression, nil)
	if err != nil {
		return nil, err
	}
	return compiled.Evaluate(input, nil)
}

// ParseJSON parses a JSON document into JSONata values. Keys keep the order in
// which they appear in the document.
func ParseJSON(data []byte) (Value, error) {
	return jsonToValue(data)
}

// Encode encodes a value as JSON, the way JSON.stringify does: an undefined
// value produces no output, function values are written as empty strings, and
// non-finite numbers are written as null.
func Encode(v Value) string {
	return stringify(v, cliReplacer, "")
}

// ErrorLine encodes a JSONata error the way the command line reports it: one
// line of JSON with the error's code, position, token, value and message, with
// the members that are undefined left out.
func ErrorLine(err *Error) string {
	return encodeError(err)
}

// IsUndefined reports whether a value is the undefined value, which expressions
// that produce no result evaluate to.
func IsUndefined(v Value) bool {
	return isUndefined(v)
}
