package latexwalker

import (
	"strconv"
	"strings"
)

// Error is the generic error of this package; it corresponds to the original's
// LatexWalkerError.
type Error struct {
	Msg string
}

func (e *Error) Error() string { return e.Msg }

// OpenContext describes one enclosing LaTeX block that was still open when a
// parse error occurred.
type OpenContext struct {
	What   string
	Pos    int
	Lineno int
	Colno  int
}

// ParseError represents an error while parsing LaTeX code; it corresponds to
// the original's LatexWalkerParseError.
//
// A Lineno of zero means that no line/column information is available, which is
// what `lineno=None` means in the original.
type ParseError struct {
	Msg          string
	S            string
	Pos          int
	Lineno       int
	Colno        int
	OpenContexts []OpenContext
	InputSource  string
}

func (e *ParseError) Error() string {
	msg := e.Msg
	if e.InputSource != "" {
		msg += "  in " + e.InputSource
	}
	disp := msg + " " + fmtPos(e.Pos, e.Lineno, e.Colno)
	if len(e.OpenContexts) > 0 {
		disp += "\nOpen LaTeX blocks:\n"
		for i := len(e.OpenContexts) - 1; i >= 0; i-- {
			c := e.OpenContexts[i]
			loc := fmtPos(c.Pos, c.Lineno, c.Colno)
			if n := len(loc); n < 10 {
				loc = strings.Repeat(" ", 10-n) + loc
			}
			disp += strings.Repeat(" ", 8) + loc + "  " + c.What + "\n"
		}
	}
	return disp
}

func fmtPos(pos, lineno, colno int) string {
	if lineno != 0 {
		return "@(" + strconv.Itoa(lineno) + "," + strconv.Itoa(colno) + ")"
	}
	return "@ char " + strconv.Itoa(pos)
}

// EndOfStreamError signals that the end of the input stream was reached; it
// corresponds to the original's LatexWalkerEndOfStream, whose str() is empty.
type EndOfStreamError struct {
	FinalSpace string
}

func (e *EndOfStreamError) Error() string { return "" }
