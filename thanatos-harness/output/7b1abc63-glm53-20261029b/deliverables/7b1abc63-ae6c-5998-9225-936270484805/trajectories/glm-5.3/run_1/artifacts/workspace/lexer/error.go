package lexer

// Error is an error which can occur during lexing of `.gitignore` patterns.
type Error struct {
	// Pattern is the pattern which was not valid syntactically.
	Pattern string
}

// Error implements the error interface, reporting the offending pattern.
func (e *Error) Error() string {
	return "Invalid pattern: " + e.Pattern
}
