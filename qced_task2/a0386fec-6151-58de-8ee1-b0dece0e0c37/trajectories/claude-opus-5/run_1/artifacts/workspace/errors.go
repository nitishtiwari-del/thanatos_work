package twig

// Error is an exception thrown by the original implementation.
type Error struct {
	Name    string
	Message string
	File    string
}

// Error returns the text String(e) produces for the thrown value.
func (e *Error) Error() string {
	if e.Name == "" {
		return e.Message
	}
	return e.Name + ": " + e.Message
}

// thrown is a value thrown while compiling or rendering. It mirrors the
// exception objects of the original, including the case where the thrown
// value is `undefined`.
type thrown struct {
	// undefinedValue marks the value thrown by calling Twig.Error without
	// `new`, which returns undefined.
	undefinedValue bool
	name           string
	message        string
	// typ mirrors the `type` property, only set for twig.js exceptions.
	typ     string
	file    string
	hasFile bool
}

func (t *thrown) toError() *Error {
	if t.undefinedValue {
		return &Error{Message: "undefined"}
	}
	return &Error{Name: t.name, Message: t.message, File: t.file}
}

// twigError builds the exception `new Twig.Error(message)`.
func twigError(message string) *thrown {
	return &thrown{name: "TwigException", typ: "TwigException", message: message}
}

// twigErrorNoNew mirrors calling Twig.Error without `new`, where the
// constructor assigns to the Twig namespace and returns undefined, so that
// `undefined` ends up being thrown.
func twigErrorNoNew() *thrown {
	return &thrown{undefinedValue: true}
}

func jsError(message string) *thrown {
	return &thrown{name: "Error", message: message}
}

func typeError(message string) *thrown {
	return &thrown{name: "TypeError", message: message}
}

func throwTwig(message string) {
	panic(twigError(message))
}

// catchThrown runs fn, converting a thrown value into a returned one.
func catchThrown(fn func()) (err *thrown) {
	defer func() {
		if r := recover(); r != nil {
			if t, ok := r.(*thrown); ok {
				err = t
				return
			}
			panic(r)
		}
	}()
	fn()
	return nil
}

// readErrorType mirrors reading the `type` property of a thrown value, which
// fails with a TypeError when the thrown value was undefined.
func readErrorType(t *thrown) string {
	if t.undefinedValue {
		panic(typeError("Cannot read properties of undefined (reading 'type')"))
	}
	return t.typ
}
