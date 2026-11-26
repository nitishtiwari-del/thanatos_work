// Package pylatexenc provides utilities for LaTeX to/from Unicode text
// conversion.
//
// This is a Go port of the Python package pylatexenc 2.11.  The subpackages
// latexwalker, latex2text and latexencode provide the actual functionality; the
// present package only carries a handful of declarations that are shared
// between them.
package pylatexenc

// Version is the version of pylatexenc that this module reproduces.
const Version = "2.11"

// BuiltinError represents an exception that the original Python package raises
// from the Python runtime itself rather than one of its own exception classes
// (for instance a ValueError or a TypeError).
type BuiltinError struct {
	// Class is the __name__ of the Python exception class.
	Class string
	// Message is the str() of the Python exception instance.
	Message string
}

func (e *BuiltinError) Error() string {
	return e.Class + ": " + e.Message
}

// NewBuiltinError builds a *BuiltinError for the given Python exception class
// name and message.
func NewBuiltinError(class, message string) *BuiltinError {
	return &BuiltinError{Class: class, Message: message}
}

// Placement describes where a new category of definitions is inserted in a
// context database.  It stands for the `prepend`, `insert_before` and
// `insert_after` arguments of the original's `add_context_category()`.
type Placement struct {
	Prepend      bool
	InsertBefore string
	InsertAfter  string
}
