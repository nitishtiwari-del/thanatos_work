package jsonata

import "time"

// Expression is a compiled expression: a syntax tree, the functions that it
// binds and, in recovery mode, the syntax errors that compilation recorded.
type Expression struct {
	ast     *Node
	errors  []*Error
	options *Options
	frame   *Frame
}

// Compile compiles an expression.  When options is nil, or its Recover field
// is false, a syntax error is returned; in recovery mode the expression
// compiles and the syntax errors are available with Errors.
func Compile(source string, options *Options) (*Expression, error) {
	if options == nil {
		options = &Options{}
	}
	tree, errors, err := parse(source, options.Recover)
	if err != nil {
		populateMessage(err)
		return nil, err
	}
	expr := &Expression{ast: tree, errors: errors, options: options}
	// the frame of built-in functions, plus $now and $millis
	frame := NewFrame(staticFrame)
	frame.base = &evalBase{options: options}
	frame.Bind("now", defineFunction("now", 1, fnNow, "<s?s?:s>"))
	frame.Bind("millis", defineFunction("millis", 0, fnMillis, "<:n>"))
	expr.frame = frame
	return expr, nil
}

// AST returns the expression's syntax tree as a value, mirroring the tree
// that the reference implementation's ast() returns.
func (e *Expression) AST() Value {
	return nodeValue(e.ast)
}

// Errors returns the syntax errors that recovery mode recorded.
func (e *Expression) Errors() []error {
	errs := make([]error, 0, len(e.errors))
	for _, err := range e.errors {
		errs = append(errs, err)
	}
	return errs
}

// RegisterFunction registers a function that expressions can call by name.
// The signature describes and validates the function's arguments; see the
// JSONata documentation for its syntax.  The implementation receives the
// arguments that the expression passes, plus the current context value, and
// may be called with fewer arguments than arity, in which case the remaining
// arguments are undefined.
func (e *Expression) RegisterFunction(name, signature string, arity int, implementation func(focus *Focus, args []Value) (Value, *Error)) {
	e.frame.Bind(name, defineFunction(name, arity, implementation, signature))
}

// Assign binds a variable that expressions can refer to as $name.
func (e *Expression) Assign(name string, value Value) {
	e.frame.Bind(name, value)
}

// Evaluate evaluates the expression against an input document.  The bindings
// map holds variables that the expression can refer to by name, without the
// leading dollar sign.  The result is nil when the expression produces
// nothing.
func (e *Expression) Evaluate(input Value, bindings map[string]Value) (Value, error) {
	// throw if the expression compiled with syntax errors
	if len(e.errors) > 0 {
		err := newError("S0500").withPosition(0)
		populateMessage(err)
		return nil, err
	}

	execEnv := NewFrame(e.frame)
	base := &evalBase{options: e.options, timestamp: time.Now().UnixMilli(), depth: 0}
	if e.options != nil && e.options.MaxDepth != nil {
		base.maxDepth = *e.options.MaxDepth
	}
	execEnv.base = base
	// the frame that Evaluate created is the base frame that the guardrails
	// and the timestamp live in, mirroring the reference implementation
	e.frame.base = base

	for name, value := range bindings {
		execEnv.Bind(name, value)
	}
	// put the input document into the environment as the root object
	execEnv.Bind("$", input)

	// if the input is a JSON array, then wrap it in a singleton sequence so it
	// gets treated as a single input
	if seq, ok := input.(*Sequence); ok && !seq.Sequence {
		input = execEnv.createSequence(input)
		input.(*Sequence).OuterWrapper = true
	}

	result, err := evaluate(e.ast, input, execEnv)
	if err != nil {
		populateMessage(err)
		return nil, err
	}
	return result, nil
}

// EvaluateString evaluates an expression string against an input document,
// which is a convenience for Compile followed by Evaluate.
func EvaluateString(source string, input Value, bindings map[string]Value, options *Options) (Value, error) {
	expr, err := Compile(source, options)
	if err != nil {
		return nil, err
	}
	return expr.Evaluate(input, bindings)
}
