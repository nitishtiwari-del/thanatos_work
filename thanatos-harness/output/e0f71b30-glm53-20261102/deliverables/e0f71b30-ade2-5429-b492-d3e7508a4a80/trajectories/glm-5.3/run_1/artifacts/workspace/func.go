package jsonata

import "sync"

// Func is a callable value: a built-in function, a lambda (including the
// closures that partial application produces), a closure that wraps a
// function passed as an argument, or the matcher that a regular expression
// literal evaluates to.
type Func struct {
	// Native is set for built-in and registered functions.
	Native *NativeFunc
	// Lambda is set for lambda function values.
	Lambda *Lambda
	// Closure is set for the closures created when a function is passed as an
	// argument; Arity is then the arity of the wrapped function, Target the
	// function itself and Env the environment it is applied in.
	Closure bool
	Arity   int
	Target  *Func
	Env     *Frame
	// Regex is set for the matchers that regex literals evaluate to, with Pos
	// recording the position of the literal in the expression.
	Regex *Regex
	Pos   int
	// Matcher marks the closures that regex literals evaluate to: they are
	// values that JavaScript would report as functions rather than objects,
	// which decides whether an invocation stamps its token and position on
	// them, and they can be called directly as matcher functions.
	Matcher bool
	// Stampable marks the procedures that JavaScript reports as objects and
	// which the reference implementation stamps with the name and position of
	// a call: lambdas and the built-in functions, but not the functions that
	// programs register or the closures that wrap function arguments, which
	// are JavaScript functions.
	Stampable bool

	// The reference implementation records the name and the position of a call
	// on a lambda or object procedure when it invokes it, so that an error
	// unwinding from the call reports where the call was made. A procedure that
	// calls itself keeps the stamp of its deepest call. The stamp is guarded
	// because a procedure value can be invoked from concurrent evaluations.
	stampMu   sync.Mutex
	stampTok  Value
	stampPos  int
	stampable bool
}

// stamp records the name and position of a call on a procedure that carries
// stamps, the way the reference implementation does when it invokes an
// object.
func (f *Func) stamp(token Value, hasToken bool, position int) {
	f.stampMu.Lock()
	f.stampTok = token
	f.stampPos = position
	f.stampable = hasToken
	f.stampMu.Unlock()
}

// stamped returns the stamp that the procedure carries.
func (f *Func) stamped() (Value, bool, int) {
	f.stampMu.Lock()
	token, has, pos := f.stampTok, f.stampable, f.stampPos
	f.stampMu.Unlock()
	return token, has, pos
}

// NativeFunc describes a built-in function. Params names the parameters as
// the reference implementation declares them, which matters for partial
// application; Arity is the number of parameters that the implementation
// reads (parameters with defaults are not counted, as in JavaScript).
type NativeFunc struct {
	Name   string
	Params []string
	Arity  int
	Sig    *Signature
	Impl   func(focus *Focus, args []Value) (Value, error)
}

// Lambda is a lambda function value: the parameters it binds, its body and
// the environment and input it closes over. A lambda produced by partially
// applying a native function carries the native in BodyFunc instead of a
// body.
type Lambda struct {
	Input    Value
	Env      *Frame
	Params   []*Node
	Sig      *Signature
	Body     *Node
	BodyFunc *NativeFunc
	Thunk    bool
}

// Options holds the evaluation options that the expression was compiled with.
type Options struct {
	// Recover makes the parser collect syntax errors instead of throwing the
	// first one.
	Recover bool
	// Timeout limits the evaluation time in milliseconds.
	Timeout int
	// Stack limits the evaluation depth.
	Stack int
	// Sequence limits the length of sequences created during evaluation.
	Sequence int
}
