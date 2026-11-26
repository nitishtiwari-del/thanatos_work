// Package regex implements the byte oriented regular expressions that
// `.gitignore` globs are compiled into.
//
// Only the syntax that the glob compiler can produce is supported: literals,
// bracketed character classes, `.`, the `^` and `$` anchors, non-capturing
// groups, alternation and the `*`, `+` and `?` repetition operators. Matching
// is performed on bytes rather than characters, and Unicode mode is always
// off, so `.` and the character classes each match a single byte.
//
// Both the diagnostics produced for invalid expressions and the size limit
// imposed on a compiled expression mirror the engine the globs were originally
// compiled with, so that the text of a compilation failure is part of the
// observable behaviour of a glob.
package regex

import (
	"strconv"
	"strings"
)

// SizeLimit is the maximum estimated size, in bytes, of a compiled
// expression.
//
// The limit deliberately keeps `.gitignore` glob patterns from translating
// into very resource intensive expressions.
const SizeLimit = 20_000

// Regex is a compiled regular expression.
type Regex struct {
	pattern string
	prog    []inst
}

// Compile parses and compiles the expression, rejecting it when its estimated
// compiled size exceeds [SizeLimit].
//
// The returned error is either a [*SyntaxError] or a [*SizeLimitError].
func Compile(pattern string) (*Regex, error) {
	ast, err := parse(pattern)
	if err != nil {
		return nil, err
	}

	if size := nfaSize(ast); size > SizeLimit {
		return nil, &SizeLimitError{Limit: SizeLimit}
	}

	return &Regex{pattern: pattern, prog: compile(ast)}, nil
}

// String returns the text of the expression.
func (re *Regex) String() string {
	return re.pattern
}

// Match reports whether the expression matches anywhere in the haystack.
func (re *Regex) Match(haystack []byte) bool {
	current := newThreads(len(re.prog))
	pending := newThreads(len(re.prog))

	for position := 0; position <= len(haystack); position++ {
		re.addThread(current, 0, position, haystack)

		for i := 0; i < len(current.order); i++ {
			in := &re.prog[current.order[i]]

			switch in.op {
			case opMatch:
				return true
			case opByte:
				if position < len(haystack) && in.set.has(haystack[position]) {
					re.addThread(pending, in.next, position+1, haystack)
				}
			}
		}

		current, pending = pending, current
		pending.reset()
	}

	return false
}

// addThread adds the instruction, and everything reachable from it without
// consuming a byte, to the thread list.
func (re *Regex) addThread(list *threads, pc, position int, haystack []byte) {
	if list.contains(pc) {
		return
	}
	list.add(pc)

	switch in := &re.prog[pc]; in.op {
	case opSplit:
		re.addThread(list, in.next, position, haystack)
		re.addThread(list, in.alt, position, haystack)
	case opJump:
		re.addThread(list, in.next, position, haystack)
	case opLook:
		if satisfied(in.look, position, haystack) {
			re.addThread(list, in.next, position, haystack)
		}
	}
}

// satisfied reports whether a look-around assertion holds at the position.
func satisfied(look uint8, position int, haystack []byte) bool {
	before := position > 0 && isWordByte(haystack[position-1])
	after := position < len(haystack) && isWordByte(haystack[position])

	switch look {
	case lookStart:
		return position == 0
	case lookEnd:
		return position == len(haystack)
	case lookWord:
		return before != after
	case lookNotWord:
		return before == after
	case lookWordStart:
		return !before && after
	default:
		return before && !after
	}
}

func isWordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z'
}

// threads is a sparse set of program counters, which keeps the instructions
// visited at one haystack position both unique and in insertion order.
//
// Emptying the set only bumps the round it is tracking, so that the set does
// not have to be walked between haystack positions.
type threads struct {
	round int
	seen  []int
	order []int
}

func newThreads(size int) *threads {
	return &threads{round: 1, seen: make([]int, size), order: make([]int, 0, size)}
}

func (t *threads) reset() {
	t.round++
	t.order = t.order[:0]
}

func (t *threads) contains(pc int) bool {
	return t.seen[pc] == t.round
}

func (t *threads) add(pc int) {
	t.seen[pc] = t.round
	t.order = append(t.order, pc)
}

// SizeLimitError reports an expression whose compiled size exceeds the
// configured limit.
type SizeLimitError struct {
	// Limit is the size limit, in bytes, that was exceeded.
	Limit int
}

// Error describes the limit which was exceeded.
func (e *SizeLimitError) Error() string {
	return "Compiled regex exceeds size limit of " + strconv.Itoa(e.Limit) + " bytes."
}

// SyntaxError reports an expression which could not be parsed.
type SyntaxError struct {
	// Pattern is the full expression the error occurred in.
	Pattern string

	// Message describes the error.
	Message string

	// Start and End are the one-based character columns of the offending span,
	// where End is exclusive.
	Start, End int
}

// Error renders the failure with the offending span of the expression
// underlined, as the original engine does.
func (e *SyntaxError) Error() string {
	var out strings.Builder

	out.WriteString("regex parse error:\n    ")
	out.WriteString(e.Pattern)
	out.WriteString("\n    ")
	out.WriteString(strings.Repeat(" ", e.Start-1))
	out.WriteString(strings.Repeat("^", max(1, e.End-e.Start)))
	out.WriteString("\nerror: ")
	out.WriteString(e.Message)

	return out.String()
}
