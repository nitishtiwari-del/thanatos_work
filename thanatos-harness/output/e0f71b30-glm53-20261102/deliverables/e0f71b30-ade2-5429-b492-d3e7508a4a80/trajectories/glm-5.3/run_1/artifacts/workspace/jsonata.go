package jsonata

import (
	"time"
)

// This file is the public face of the library: compiling an expression and
// evaluating it against an input document, in the same shape that the
// reference implementation gives its users.

// Expression is a compiled JSONata expression. It holds the syntax tree, the
// errors collected in recovery mode, and the environment that its variables
// and registered functions are bound in.
type Expression struct {
	ast         *Node
	errors      []*Node
	environment *Frame
	options     *Options
}

// Compile parses an expression and prepares it for evaluation. In recovery
// mode, syntax errors are collected rather than returned, and Evaluate reports
// them as an S0500 error.
func Compile(source string, options *Options) (*Expression, error) {
	recover := options != nil && options.Recover
	ast, errs, err := parse(source, recover)
	if err != nil {
		if jerr, ok := err.(*Error); ok {
			populateMessage(jerr)
		}
		return nil, err
	}
	expr := &Expression{ast: ast, errors: errs, options: options}
	ast.Delete("errors")
	expr.environment = createFrame(staticEnvironment())
	// $now() and $millis() report the timestamp that the evaluation captured
	expr.environment.bind("now", FuncVal(defineNative("now", []string{"picture", "timezone"}, 2, "<s?s?:s>", nowNative)))
	expr.environment.bind("millis", FuncVal(defineNative("millis", []string{}, 0, "<:n>", millisNative)))
	return expr, nil
}

// MustCompile parses an expression and prepares it for evaluation, panicking
// when the expression does not compile.
func MustCompile(source string, options *Options) *Expression {
	expr, err := Compile(source, options)
	if err != nil {
		panic(err)
	}
	return expr
}

// nowNative implements $now(); it uses the timestamp that the evaluation
// captured.
func nowNative(focus *Focus, args []Value) (Value, error) {
	var picture, timezone Value
	if len(args) > 0 {
		picture = args[0]
	}
	if len(args) > 1 {
		timezone = args[1]
	}
	s, err := formatDateTime(float64(focus.base.timestamp.UnixMilli()), picture, timezone)
	if err != nil {
		return Undefined(), err
	}
	return Str(s), nil
}

// millisNative implements $millis().
func millisNative(focus *Focus, args []Value) (Value, error) {
	return Num(float64(focus.base.timestamp.UnixMilli())), nil
}

// AST returns the syntax tree of the expression, as a JSONata value.
func (e *Expression) AST() Value {
	return nodeToObject(e.ast)
}

// ASTNode returns the syntax tree of the expression.
func (e *Expression) ASTNode() *Node {
	return e.ast
}

// Errors returns the syntax errors that recovery mode collected, as JSONata
// values. It returns nil when the expression compiled cleanly.
func (e *Expression) Errors() []Value {
	errs := make([]Value, 0, len(e.errors))
	for _, err := range e.errors {
		errs = append(errs, nodeToObject(err))
	}
	return errs
}

// HasErrors reports whether recovery mode collected any syntax errors.
func (e *Expression) HasErrors() bool {
	return len(e.errors) > 0
}

// Assign binds a variable that the expression can refer to as $name.
func (e *Expression) Assign(name string, value Value) {
	e.environment.bind(name, value)
}

// RegisterFunction registers a function that the expression can call as
// $name. The signature, when not empty, is a JSONata function signature such
// as "<sn:s>"; it is validated when the function is registered.
func (e *Expression) RegisterFunction(name string, implementation func(*Focus, []Value) (Value, error), signature string) error {
	fn := &NativeFunc{Name: name, Params: []string{"arg"}, Arity: 1, Impl: implementation}
	if signature != "" {
		sig, err := parseSignature(signature)
		if err != nil {
			return err
		}
		fn.Sig = sig
	}
	e.environment.bind(name, FuncVal(&Func{Native: fn}))
	return nil
}

// Evaluate evaluates the expression against the input document. The bindings,
// when not nil, are bound as variables before the input document is bound as
// $, and are visible to the expression as variables.
func (e *Expression) Evaluate(input Value, bindings map[string]Value) (Value, error) {
	if e.HasErrors() {
		// the expression compiled with syntax errors
		err := &Error{Code: "S0500", Position: posPtr(0)}
		populateMessage(err)
		return Undefined(), err
	}
	options := e.options
	seqLimit := 0.0
	if options != nil && options.Sequence > 0 {
		seqLimit = float64(options.Sequence)
	}
	execEnv := &execEnv{depth: 0, options: options, seqLimit: seqLimit}
	env := createFrame(e.environment)
	env.base = execEnv
	// add any variable bindings may have been passed in
	for name, value := range bindings {
		env.bind(name, value)
	}
	// put the input document into the environment as the root object
	env.bind("$", input)
	// capture the timestamp and put it in the execution environment
	execEnv.timestamp = time.Now()
	// if the input is a JSON array, then wrap it in a singleton sequence so
	// it gets treated as a single input
	if input.IsArray() && !isSequence(input) {
		seq := execEnv.createSequence(input, true)
		seq.OuterWrapper = true
		input = Arr(seq)
	}
	result, err := evaluateNode(e.ast, input, env)
	if err != nil {
		return Undefined(), populateError(err)
	}
	return result, nil
}

// populateError fills in the message of a JSONata error, the way the reference
// implementation does before it hands an error to its caller.
func populateError(err error) error {
	if jerr, ok := err.(*Error); ok {
		populateMessage(jerr)
	}
	return err
}
