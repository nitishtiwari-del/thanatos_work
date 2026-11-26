package jinja

// Signals are lowered control flow that stops a compiled function:
// returns, loop breaks and continues.  They share the *Error type so
// they flow through the execution closures like exceptions.
const (
	sigReturn   = "\x00return"
	sigBreak    = "\x00break"
	sigContinue = "\x00continue"
)

func isSignal(err *Error, sig string) bool {
	return err != nil && err.Class == sig
}

// isFuncSignal reports whether the error ends the function.
func isFuncSignal(err *Error) bool {
	return err != nil && len(err.Class) > 0 && err.Class[0] == 0
}

var errReturnSignal = &Error{Class: sigReturn}
var errBreakSignal = &Error{Class: sigBreak}
var errContinueSignal = &Error{Class: sigContinue}
