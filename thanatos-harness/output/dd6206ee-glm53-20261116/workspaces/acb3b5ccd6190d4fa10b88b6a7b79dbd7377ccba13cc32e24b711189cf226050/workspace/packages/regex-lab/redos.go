package regexlab

import (
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsregex"
)

// RedosFinding is one backtracking hazard the analysis reports.
type RedosFinding struct {
	Kind      string // nested-quantifier, overlapping-alternation, adjacent-overlap
	Severity  string // high, medium
	Construct string
	Message   string
	ProbeChar string // empty when none could be derived
}

// alphabet is the character set the analysis probes with, in order.
var alphabet = buildAlphabet()

func buildAlphabet() []string {
	out := make([]string, 0, 100)
	for c := 32; c < 127; c++ {
		out = append(out, string(rune(c)))
	}
	out = append(out, "\n", "\t", "é", "中")
	return out
}

// charSet is a set of single characters that keeps insertion order.
type charSet struct {
	chars []string
	has   map[string]bool
}

func newCharSet() *charSet { return &charSet{has: map[string]bool{}} }

func (s *charSet) add(c string) {
	if !s.has[c] {
		s.has[c] = true
		s.chars = append(s.chars, c)
	}
}

func (s *charSet) addAll(other *charSet) {
	for _, c := range other.chars {
		s.add(c)
	}
}

// singleCharTester reports which alphabet characters the raw fragment matches.
func singleCharTester(raw, flags string) func(string) bool {
	f, err := jsregex.ParseFlags(stripProbeFlags(flags))
	if err != nil {
		return func(string) bool { return false }
	}
	matcher, err := jsregex.Compile("^(?:"+raw+")$", f)
	if err != nil {
		return func(string) bool { return false }
	}
	return func(c string) bool { return matcher.Test(c) }
}

func stripProbeFlags(flags string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case 'g', 'm', 'y', 'd':
			return -1
		}
		return r
	}, flags)
}

// literalChar recovers the literal character a char node stands for.
func literalChar(node *CharNode) (string, bool) {
	if node.Raw == node.Value {
		return node.Value, true
	}
	escaped := map[string]string{
		"\\n": "\n", "\\r": "\r", "\\t": "\t",
		"\\f": "\f", "\\v": "\v", "\\0": "\x00",
	}
	if c, ok := escaped[node.Raw]; ok {
		return c, true
	}
	if len(node.Raw) == 2 && strings.HasPrefix(node.Raw, "\\") {
		return node.Raw[1:], true
	}
	re, err := jsregex.Compile("^"+node.Raw+"$", jsregex.Flags{Unicode: true})
	if err != nil {
		return "", false
	}
	for _, c := range alphabet {
		if re.Test(c) {
			return c, true
		}
	}
	return "", false
}

// firstSet approximates which alphabet characters can start a match, and
// whether the node can match empty.
func firstSet(node Node, flags string) (*charSet, bool) {
	switch n := node.(type) {
	case *CharNode:
		out := newCharSet()
		c, ok := literalChar(n)
		if !ok {
			return out, false
		}
		test := singleCharTester(escapeLiteral(c), flags)
		for _, a := range alphabet {
			if test(a) {
				out.add(a)
			}
		}
		return out, false
	case *ClassNode, *EscapeNode:
		out := newCharSet()
		if esc, ok := node.(*EscapeNode); ok && (esc.Kind == "backreference" || esc.Kind == "named-backreference") {
			for _, a := range alphabet {
				out.add(a)
			}
			return out, true
		}
		test := singleCharTester(rawOf(node), flags)
		for _, a := range alphabet {
			if test(a) {
				out.add(a)
			}
		}
		return out, false
	case *AnchorNode:
		return newCharSet(), true
	case *Group:
		if strings.Contains(n.Kind, "look") {
			return newCharSet(), true
		}
		return firstSet(n.Body, flags)
	case *Quantified:
		chars, nullable := firstSet(n.Body, flags)
		if n.Min == 0 {
			nullable = true
		}
		return chars, nullable
	case *Alternation:
		out := newCharSet()
		nullable := false
		for _, alternative := range n.Alternatives {
			chars, altNullable := firstSet(alternative, flags)
			out.addAll(chars)
			nullable = nullable || altNullable
		}
		return out, nullable
	case *Sequence:
		out := newCharSet()
		for _, item := range n.Items {
			chars, nullable := firstSet(item, flags)
			out.addAll(chars)
			if !nullable {
				return out, false
			}
		}
		return out, true
	}
	return newCharSet(), false
}

// escapeLiteral escapes regex metacharacters the way the original does.
func escapeLiteral(c string) string {
	replacer := strings.NewReplacer(
		".", `\.`, "+", `\+`, "?", `\?`, "^", `\^`, "$", `\$`,
		"{", `\{`, "}", `\}`, "(", `\(`, ")", `\)`, "[", `\[`, "]", `\]`,
		"\\", `\\`, "/", `\/`,
	)
	return replacer.Replace(c)
}

// intersect returns the characters of a that b also has, in a's order.
func intersect(a, b *charSet) []string {
	out := []string{}
	for _, c := range a.chars {
		if b.has[c] {
			out = append(out, c)
		}
	}
	return out
}

func unbounded(node Node) (*Quantified, bool) {
	q, ok := node.(*Quantified)
	if !ok {
		return nil, false
	}
	return q, q.Max == -1 || q.Max >= 25
}

// source reconstructs a node's pattern text.
func source(node Node) string {
	switch n := node.(type) {
	case *CharNode, *ClassNode, *EscapeNode, *AnchorNode:
		return rawOf(node)
	case *Quantified:
		return source(n.Body) + n.Raw
	case *Group:
		open := "("
		switch n.Kind {
		case "non-capture":
			open = "(?:"
		case "named":
			open = "(?<" + n.Name + ">"
		case "lookahead":
			open = "(?="
		case "negative-lookahead":
			open = "(?!"
		case "lookbehind":
			open = "(?<="
		case "negative-lookbehind":
			open = "(?<!"
		}
		return open + source(n.Body) + ")"
	case *Alternation:
		parts := make([]string, 0, len(n.Alternatives))
		for _, alternative := range n.Alternatives {
			parts = append(parts, source(alternative))
		}
		return strings.Join(parts, "|")
	case *Sequence:
		parts := make([]string, 0, len(n.Items))
		for _, item := range n.Items {
			parts = append(parts, source(item))
		}
		return strings.Join(parts, "")
	}
	return ""
}

// allUnbounded lists every unbounded quantifier inside a node, looking through
// groups and sequences but not into lookarounds.
func allUnbounded(node Node) []*Quantified {
	switch n := node.(type) {
	case *Quantified:
		out := []*Quantified{}
		if q, ok := unbounded(n); ok {
			out = append(out, q)
		}
		return append(out, allUnbounded(n.Body)...)
	case *Group:
		if strings.Contains(n.Kind, "look") {
			return nil
		}
		return allUnbounded(n.Body)
	case *Alternation:
		out := []*Quantified{}
		for _, alternative := range n.Alternatives {
			out = append(out, allUnbounded(alternative)...)
		}
		return out
	case *Sequence:
		out := []*Quantified{}
		for _, item := range n.Items {
			out = append(out, allUnbounded(item)...)
		}
		return out
	}
	return nil
}

// trailingUnbounded lists the unbounded quantifiers that end a node.
func trailingUnbounded(node Node) []*Quantified {
	if q, ok := unbounded(node); ok {
		return []*Quantified{q}
	}
	switch n := node.(type) {
	case *Group:
		if !strings.Contains(n.Kind, "look") {
			return trailingUnbounded(n.Body)
		}
	case *Alternation:
		out := []*Quantified{}
		for _, alternative := range n.Alternatives {
			out = append(out, trailingUnbounded(alternative)...)
		}
		return out
	case *Sequence:
		out := []*Quantified{}
		for i := len(n.Items) - 1; i >= 0; i-- {
			item := n.Items[i]
			out = append(out, trailingUnbounded(item)...)
			_, nullable := firstSet(item, "")
			_, isQuant := item.(*Quantified)
			if !(isQuant && item.(*Quantified).Min == 0) && !nullable {
				break
			}
		}
		return out
	}
	return nil
}

// Analyse reports the backtracking hazards in a pattern.
func Analyse(pattern, flags string) ([]RedosFinding, error) {
	ast, _, err := Parse(pattern)
	if err != nil {
		return nil, err
	}
	findings := []RedosFinding{}
	seen := map[string]bool{}
	push := func(f RedosFinding) {
		key := f.Kind + ":" + f.Construct
		if !seen[key] {
			seen[key] = true
			findings = append(findings, f)
		}
	}
	var walk func(node Node, enclosing []*Quantified)
	walk = func(node Node, enclosing []*Quantified) {
		switch n := node.(type) {
		case *Quantified:
			outer, isUnbounded := unbounded(n)
			if isUnbounded {
				trailing := map[*Quantified]bool{}
				for _, q := range trailingUnbounded(n.Body) {
					trailing[q] = true
				}
				for _, q := range allUnbounded(n.Body) {
					if q == outer {
						continue
					}
					innerFirst, _ := firstSet(q.Body, flags)
					outerFirst, _ := firstSet(n.Body, flags)
					var overlap []string
					if trailing[q] {
						overlap = intersect(innerFirst, outerFirst)
					}
					probe := ""
					if len(overlap) > 0 {
						probe = overlap[0]
					}
					severity := "medium"
					message := "An unbounded repeat (" + source(q) + ") sits inside another unbounded repeat (" + n.Raw + "). Something that must match in between limits the ambiguity, but nested repeats are worth a probe."
					if len(overlap) > 0 {
						severity = "high"
						message = "An unbounded repeat (" + source(q) + ") ends the body of another unbounded repeat (" + n.Raw + ") and both can consume the same characters, so a non-matching input of n such characters can be split in about 2^n ways."
					}
					push(RedosFinding{
						Kind: "nested-quantifier", Severity: severity,
						Construct: source(n), Message: message, ProbeChar: probe,
					})
				}
				var body Node = n.Body
				if group, ok := n.Body.(*Group); ok {
					body = group.Body
				}
				if alt, ok := body.(*Alternation); ok {
					for a := 0; a < len(alt.Alternatives); a++ {
						for b := a + 1; b < len(alt.Alternatives); b++ {
							aFirst, _ := firstSet(alt.Alternatives[a], flags)
							bFirst, _ := firstSet(alt.Alternatives[b], flags)
							overlap := intersect(aFirst, bFirst)
							if len(overlap) > 0 {
								push(RedosFinding{
									Kind: "overlapping-alternation", Severity: "high",
									Construct: source(n),
									Message:   "Alternatives " + source(alt.Alternatives[a]) + " and " + source(alt.Alternatives[b]) + " can both start with " + jsQuote(overlap[0]) + " and the group repeats without bound, so the engine tries every assignment of characters to alternatives before failing.",
									ProbeChar: overlap[0],
								})
								break
							}
						}
					}
				}
			}
			next := enclosing
			if isUnbounded {
				next = append(append([]*Quantified{}, enclosing...), n)
			}
			walk(n.Body, next)
		case *Sequence:
			for i := 0; i < len(n.Items); i++ {
				item := n.Items[i]
				if q, ok := unbounded(item); ok {
					for j := i + 1; j < len(n.Items); j++ {
						next := n.Items[j]
						nextQ, nextUnbounded := unbounded(next)
						if nextUnbounded {
							itemFirst, _ := firstSet(q.Body, flags)
							nextFirst, _ := firstSet(nextQ.Body, flags)
							overlap := intersect(itemFirst, nextFirst)
							if len(overlap) > 0 {
								severity := "medium"
								tail := ""
								if len(enclosing) > 0 {
									severity = "high"
									tail = ", and the sequence itself is repeated, which makes it exponential"
								}
								push(RedosFinding{
									Kind: "adjacent-overlap", Severity: severity,
									Construct: source(item) + source(next),
									Message:   "Two consecutive unbounded repeats (" + source(item) + " then " + source(next) + ") accept the same characters, so a non-matching input of n such characters is tried in about n^2 ways" + tail + ".",
									ProbeChar: overlap[0],
								})
							}
						}
						_, nullable := firstSet(next, flags)
						if !nullable {
							break
						}
					}
				}
				walk(item, enclosing)
			}
		case *Alternation:
			for _, alternative := range n.Alternatives {
				walk(alternative, enclosing)
			}
		case *Group:
			walk(n.Body, enclosing)
		}
	}
	walk(ast, nil)
	return findings, nil
}

// flagMeanings words each flag the way the original does.
func flagMeanings(flags string) []string {
	notes := map[string]string{
		"i": "case-insensitive", "m": "^ and $ match at line breaks",
		"s": ". matches line terminators", "u": "Unicode mode",
		"v": "Unicode sets mode", "g": "global", "y": "sticky", "d": "match indices",
	}
	out := []string{}
	for _, c := range flags {
		out = append(out, string(c)+": "+notes[string(c)])
	}
	return out
}

// itoa is strconv.Itoa with a shorter name for message building.
func itoa(n int) string { return strconv.Itoa(n) }
