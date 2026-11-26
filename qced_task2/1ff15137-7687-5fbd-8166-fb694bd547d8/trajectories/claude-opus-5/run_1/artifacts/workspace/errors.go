package temporal

import "fmt"

// Error is a JavaScript exception. Every exception that the JavaScript
// implementation of Temporal throws is raised as panic(*Error).
type Error struct {
	// Name is the JavaScript constructor name, one of "RangeError",
	// "TypeError" or "SyntaxError".
	Name string
	// Message is the exception message.
	Message string
}

func (e *Error) Error() string {
	return e.Name + ": " + e.Message
}

func throwRangeError(format string, args ...any) {
	panic(&Error{Name: "RangeError", Message: fmt.Sprintf(format, args...)})
}

func throwTypeError(format string, args ...any) {
	panic(&Error{Name: "TypeError", Message: fmt.Sprintf(format, args...)})
}

// assert panics with a non-user-facing error, mirroring the assertion failures
// of the JavaScript implementation (which throws a plain Error).
func assert(condition bool, message string) {
	if !condition {
		panic(&Error{Name: "Error", Message: "assertion failure: " + message})
	}
}

func assertNotReached(message string) {
	reason := ""
	if message != "" {
		reason = " because " + message
	}
	panic(&Error{Name: "Error", Message: "assertion failure: code should not be reached" + reason})
}
