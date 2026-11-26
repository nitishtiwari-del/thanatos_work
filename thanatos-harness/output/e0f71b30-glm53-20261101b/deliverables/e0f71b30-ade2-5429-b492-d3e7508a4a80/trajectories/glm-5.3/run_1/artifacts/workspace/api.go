package jsonata

// IsFunction reports whether a value is a function: a built-in function or a
// lambda.  Function values print as empty strings wherever they appear in
// JSON output.
func IsFunction(v Value) bool {
	return isFunction(v)
}

// ErrorObject returns the error as the object that the language attaches to
// syntax tree nodes and reports in recovery mode: a member for each of the
// error's code, position, token, value and message, in the order that the
// error carries them.
func ErrorObject(err error) Value {
	if e, ok := err.(*Error); ok {
		return errorObject(e)
	}
	return nil
}
