// Package router is the radix-tree matching core of routekit, a trimmed port of
// julienschmidt/httprouter's observable matching surface. The matching, the
// parameter capture and the trailing-slash redirect verdict are the contract;
// the integer, modulo and width helpers below are the observable arithmetic of
// that surface, not an implementation detail.
package router

// BucketOffset and BucketCount drive the per-pattern bucket index. The
// numerator (hashSeed - BucketOffset) goes negative for small seeds; Go's %
// keeps the dividend's sign, so Bucket folds the remainder back into
// [0, BucketCount) by adding BucketCount once.
const (
	BucketOffset = 11
	BucketCount  = 7
)

// Param is one captured path parameter.
type Param struct {
	Key   string
	Value string
}

// Match is the outcome of matching a path against the tree.
type Match struct {
	Pattern  string
	Params   []Param
	Redirect bool
}

// Bucket returns the bucket slot for a pattern seed. Go's % takes the sign of
// the dividend, so a negative numerator yields a negative remainder; the fold
// adds BucketCount once to land in [0, BucketCount).
func Bucket(hashSeed int) int {
	r := (hashSeed - BucketOffset) % BucketCount
	if r < 0 {
		r += BucketCount
	}
	return r
}

// Priority reports (weight * span) / total using Go integer division, which
// truncates toward zero. A negative intermediate truncates toward zero too, so
// -7 / 2 is -3, never -4.
func Priority(weight, span, total int) int {
	if total == 0 {
		return 0
	}
	return (weight * span) / total
}

// CountParams counts the wildcard segments of a pattern in a uint16, exactly as
// the upstream httprouter does, so more than 65535 wildcards wrap modulo 65536.
func CountParams(pattern string) uint16 {
	var n uint16
	for i := 0; i < len(pattern); i++ {
		if pattern[i] == ':' || pattern[i] == '*' {
			n++
		}
	}
	return n
}

// Width reports the UTF-8 byte length of a path, which is what len(string)
// returns in Go.
func Width(path string) int {
	return len(path)
}

// segments splits a path on '/', dropping the leading empty segment produced by
// the leading slash but keeping interior and trailing empties so a trailing
// slash is observable.
func segments(path string) []string {
	if path == "" {
		return []string{}
	}
	parts := []string{}
	current := ""
	started := false
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			if started {
				parts = append(parts, current)
			}
			current = ""
			started = true
			continue
		}
		current += string(path[i])
		started = true
	}
	if started {
		parts = append(parts, current)
	}
	return parts
}

// matchPattern matches one registered pattern against a request path, capturing
// named and catch-all parameters. It returns the captured params and whether
// the pattern matched exactly.
func matchPattern(pattern, path string) ([]Param, bool) {
	pp := segments(pattern)
	rp := segments(path)
	params := []Param{}
	i := 0
	for i < len(pp) {
		seg := pp[i]
		if len(seg) > 0 && seg[0] == '*' {
			// Catch-all: consume the remaining path segments joined by '/'.
			rest := ""
			for j := i; j < len(rp); j++ {
				if j > i {
					rest += "/"
				}
				rest += rp[j]
			}
			params = append(params, Param{Key: seg[1:], Value: rest})
			return params, true
		}
		if i >= len(rp) {
			return nil, false
		}
		if len(seg) > 0 && seg[0] == ':' {
			if rp[i] == "" {
				return nil, false
			}
			params = append(params, Param{Key: seg[1:], Value: rp[i]})
			i++
			continue
		}
		if seg != rp[i] {
			return nil, false
		}
		i++
	}
	if i != len(rp) {
		return nil, false
	}
	return params, true
}

// Tree holds the registered patterns in first-seen order alongside a seen set so
// a conflicting duplicate is rejected. Iteration is always over Order, never
// over a bare map, so the reported route order is registration order.
type Tree struct {
	Order []string
	Seen  map[string]bool
}

// NewTree returns an empty tree.
func NewTree() *Tree {
	return &Tree{Order: []string{}, Seen: map[string]bool{}}
}

// Add registers a pattern. It returns false if the pattern conflicts with an
// already registered one (an exact duplicate) or carries an invalid wildcard,
// which is a malformed table.
func (t *Tree) Add(pattern string) bool {
	if !validPattern(pattern) {
		return false
	}
	if t.Seen[pattern] {
		return false
	}
	t.Seen[pattern] = true
	t.Order = append(t.Order, pattern)
	return true
}

// validPattern rejects a wildcard segment with an empty name or with a second
// wildcard marker inside it, mirroring httprouter's findWildcard validity rule.
func validPattern(pattern string) bool {
	for _, seg := range segments(pattern) {
		if len(seg) == 0 {
			continue
		}
		if seg[0] == ':' || seg[0] == '*' {
			if len(seg) == 1 {
				return false
			}
			for k := 1; k < len(seg); k++ {
				if seg[k] == ':' || seg[k] == '*' {
					return false
				}
			}
		}
	}
	return true
}

// Lookup matches a path against the tree in registration order. It returns the
// first exact match; failing that, if a trailing-slash variant of the path
// matches, it reports a redirect verdict with the matched pattern.
func (t *Tree) Lookup(path string) (Match, bool) {
	for _, pattern := range t.Order {
		if params, ok := matchPattern(pattern, path); ok {
			return Match{Pattern: pattern, Params: params, Redirect: false}, true
		}
	}
	alt := ""
	if len(path) > 1 && path[len(path)-1] == '/' {
		alt = path[:len(path)-1]
	} else {
		alt = path + "/"
	}
	for _, pattern := range t.Order {
		if _, ok := matchPattern(pattern, alt); ok {
			return Match{Pattern: pattern, Params: []Param{}, Redirect: true}, true
		}
	}
	return Match{}, false
}
