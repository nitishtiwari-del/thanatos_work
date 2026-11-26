package jsonata

// This file defines the runtime types that carry functions and lexical
// environments through an evaluation.

// Func is a built-in function.  The token and position fields mirror the
// properties that the reference implementation attaches to a function object
// when it is invoked, and which are used to annotate errors.
type Func struct {
	// Name is the function's name.
	Name string
	// Signature describes and validates the function's arguments.
	Signature *Signature
	// Arity is the number of parameters of the implementation, which
	// determines how many arguments higher order functions pass to it and
	// how a partial application binds them.
	Arity int
	// Implementation is the function's behaviour.
	Implementation func(focus *Focus, args []Value) (Value, *Error)
	// Token and Position are set when the function is invoked.
	Token    Value
	Position *int
}

// Lambda is a user defined function (a closure).
type Lambda struct {
	// Input is the input value the lambda was created with.
	Input Value
	// Environment is the environment the lambda closes over.
	Environment *Frame
	// Arguments are the lambda's parameters.
	Arguments []*Node
	// Signature describes and validates the lambda's arguments.
	Signature *Signature
	// Body is the lambda's expression, or a native function that the lambda
	// wraps when a native function has been partially applied.
	Body Value
	// Thunk marks a tail call thunk.
	Thunk bool
	// Token and Position are set when the lambda is invoked.
	Token    Value
	Position *int
}

// isFunction reports whether v is a lambda or a built-in function.
func isFunction(v Value) bool {
	switch v.(type) {
	case *Func, *Lambda:
		return true
	}
	return false
}

// isLambda reports whether v is a lambda.
func isLambda(v Value) bool {
	_, ok := v.(*Lambda)
	return ok
}

// isNativeFunc reports whether v is a built-in function.
func isNativeFunc(v Value) bool {
	_, ok := v.(*Func)
	return ok
}

// getFunctionArity returns the arity of a function.
func getFunctionArity(fn Value) int {
	switch f := fn.(type) {
	case *Func:
		return f.Arity
	case *Lambda:
		if f.Body != nil {
			if nf, ok := f.Body.(*Func); ok {
				return nf.Arity
			}
		}
		return len(f.Arguments)
	}
	return 0
}

// Focus is the value of this in a built-in function.  It gives functions access
// to the environment, the input value and the evaluation options.
type Focus struct {
	Env     *Frame
	Input   Value
	Options *Options
}

// Timestamp returns the time that the evaluation captured, which the $now and
// $millis functions report.
func (f *Focus) Timestamp() int64 {
	if f == nil {
		return 0
	}
	if f.Env != nil {
		return f.Env.Timestamp()
	}
	return 0
}

// Frame is a lexical environment: a set of bindings and a link to the
// enclosing environment.
// evalBase holds the state that the frames of one evaluation share: the
// evaluation options and the depth counter used by the guardrails.
type evalBase struct {
	options   *Options
	depth     int
	maxDepth  int
	timestamp int64
}

// Frame is a lexical environment: a set of bindings and a link to the
// enclosing environment.
type Frame struct {
	bindings  map[string]Value
	enclosing *Frame
	base      *evalBase
}

// NewFrame creates a frame enclosed by enclosing.
func NewFrame(enclosing *Frame) *Frame {
	return &Frame{bindings: map[string]Value{}, enclosing: enclosing}
}

// Bind binds a name in the frame.
func (f *Frame) Bind(name string, value Value) {
	f.bindings[name] = value
}

// Lookup finds the value of a name, searching enclosing frames if needed.  The
// second result reports whether the name was found.
func (f *Frame) Lookup(name string) (Value, bool) {
	for frame := f; frame != nil; frame = frame.enclosing {
		if v, ok := frame.bindings[name]; ok {
			return v, true
		}
	}
	return nil, false
}

// options returns the options of the frame's environment.
// Timestamp returns the time that the evaluation captured, which the $now
// and $millis functions report and date/time parsing defaults to.
func (f *Frame) Timestamp() int64 {
	if f == nil || f.base == nil {
		return 0
	}
	return f.base.timestamp
}

func (f *Frame) options() *Options {
	if f == nil || f.base == nil {
		return nil
	}
	return f.base.options
}

// createSequence creates an empty sequence, or one holding the single value.
func (f *Frame) createSequence(values ...Value) *Sequence {
	s := NewSequence()
	for _, v := range values {
		s.Items = append(s.Items, v)
	}
	return s
}

// sequenceLimit reports the error raised when appending n items to a sequence
// of the given length would exceed the limit set by the options.
func (b *evalBase) sequenceLimit(current, n int) *Error {
	if b != nil && b.options != nil && b.options.Sequence != nil {
		if int64(current)+int64(n) > int64(*b.options.Sequence) {
			return newError("D2015").withValue(float64(*b.options.Sequence))
		}
	}
	return nil
}
