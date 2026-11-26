package regexlab

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// RedosFinding is one backtracking hazard. A finding is a reason to test with the probe,
// not a proof.
type RedosFinding struct {
	Kind      string
	Severity  string
	Construct string
	Message   string
	// ProbeChar is a character that exercises the ambiguity, if one could be derived.
	ProbeChar    string
	HasProbeChar bool
}

// alphabet is the character set the heuristics explore.
var alphabet = buildAlphabet()

func buildAlphabet() []string {
	out := []string{}
	for c := 32; c < 127; c++ {
		out = append(out, string(rune(c)))
	}
	return append(out, "\n", "\t", "é", "中")
}

var removeMatchFlags = regexp.MustCompile(`[gmyd]`)

// singleCharTester compiles a one-character test for a piece of pattern text.
func singleCharTester(raw, flags string) func(string) bool {
	re, err := CompileRegexp("^(?:"+raw+")$", removeMatchFlags.ReplaceAllString(flags, ""))
	if err != nil {
		return func(string) bool { return false }
	}
	return func(c string) bool {
		ok, _ := re.Test(c, time.Time{})
		return ok
	}
}

var escapeLiteral = regexp.MustCompile(`[.*+?^${}()|\[\]\\/]`)

// literalChar returns the character a literal node matches, if it is a single character.
func literalChar(node *Node) (string, bool) {
	if node.Raw == node.Value {
		return node.Value, true
	}
	switch node.Raw {
	case `\n`:
		return "\n", true
	case `\r`:
		return "\r", true
	case `\t`:
		return "\t", true
	case `\f`:
		return "\f", true
	case `\v`:
		return "\v", true
	case `\0`:
		return "\x00", true
	}
	raw := []rune(node.Raw)
	if len(raw) == 2 && raw[0] == '\\' {
		return string(raw[1]), true
	}
	re, err := CompileRegexp("^"+node.Raw+"$", "u")
	if err != nil {
		return "", false
	}
	for _, c := range alphabet {
		if ok, _ := re.Test(c, time.Time{}); ok {
			return c, true
		}
	}
	return "", false
}

// charSet is the approximate set of characters that can begin a match.
type charSet struct {
	chars    map[string]bool
	order    []string
	nullable bool
}

func newCharSet() *charSet {
	return &charSet{chars: map[string]bool{}}
}

func (s *charSet) add(c string) {
	if !s.chars[c] {
		s.chars[c] = true
		s.order = append(s.order, c)
	}
}

func (s *charSet) addAll(other *charSet) {
	for _, c := range other.order {
		s.add(c)
	}
}

func setFromTester(test func(string) bool) *charSet {
	out := newCharSet()
	for _, c := range alphabet {
		if test(c) {
			out.add(c)
		}
	}
	return out
}

// FirstSet approximates the characters that can start a match of the node.
func FirstSet(node *Node, flags string) *charSet {
	switch node.Type {
	case NodeChar:
		c, ok := literalChar(node)
		if !ok {
			return newCharSet()
		}
		return setFromTester(singleCharTester(escapeLiteral.ReplaceAllString(c, `\$0`), flags))
	case NodeClass:
		return setFromTester(singleCharTester(node.Raw, flags))
	case NodeEscape:
		if node.EscapeKind == "backreference" || node.EscapeKind == "named-backreference" {
			out := newCharSet()
			for _, c := range alphabet {
				out.add(c)
			}
			out.nullable = true
			return out
		}
		return setFromTester(singleCharTester(node.Raw, flags))
	case NodeAnchor:
		out := newCharSet()
		out.nullable = true
		return out
	case NodeGroup:
		if strings.Contains(node.Kind, "look") {
			out := newCharSet()
			out.nullable = true
			return out
		}
		return FirstSet(node.Body, flags)
	case NodeQuantified:
		inner := FirstSet(node.Body, flags)
		out := newCharSet()
		out.addAll(inner)
		out.nullable = inner.nullable || node.Min == 0
		return out
	case NodeAlternation:
		out := newCharSet()
		for _, alternative := range node.Alternatives {
			f := FirstSet(alternative, flags)
			out.addAll(f)
			out.nullable = out.nullable || f.nullable
		}
		return out
	default:
		out := newCharSet()
		for _, item := range node.Items {
			f := FirstSet(item, flags)
			out.addAll(f)
			if !f.nullable {
				return out
			}
		}
		out.nullable = true
		return out
	}
}

func intersect(a, b *charSet) []string {
	out := []string{}
	for _, c := range a.order {
		if b.chars[c] {
			out = append(out, c)
		}
	}
	return out
}

func unbounded(node *Node) bool {
	return node.Type == NodeQuantified && (!node.Bounded || node.Max >= 25)
}

// allUnbounded lists every unbounded quantifier inside a node, not looking into lookaround.
func allUnbounded(node *Node) []*Node {
	out := []*Node{}
	switch node.Type {
	case NodeQuantified:
		if unbounded(node) {
			out = append(out, node)
		}
		return append(out, allUnbounded(node.Body)...)
	case NodeGroup:
		if strings.Contains(node.Kind, "look") {
			return out
		}
		return allUnbounded(node.Body)
	case NodeAlternation:
		for _, alternative := range node.Alternatives {
			out = append(out, allUnbounded(alternative)...)
		}
		return out
	case NodeSequence:
		for _, item := range node.Items {
			out = append(out, allUnbounded(item)...)
		}
		return out
	default:
		return out
	}
}

// trailingUnbounded lists the unbounded quantifiers a node can end with.
func trailingUnbounded(node *Node) []*Node {
	switch node.Type {
	case NodeQuantified:
		if unbounded(node) {
			return []*Node{node}
		}
		return nil
	case NodeGroup:
		if !strings.Contains(node.Kind, "look") {
			return trailingUnbounded(node.Body)
		}
		return nil
	case NodeAlternation:
		out := []*Node{}
		for _, alternative := range node.Alternatives {
			out = append(out, trailingUnbounded(alternative)...)
		}
		return out
	case NodeSequence:
		out := []*Node{}
		for i := len(node.Items) - 1; i >= 0; i-- {
			item := node.Items[i]
			out = append(out, trailingUnbounded(item)...)
			f := FirstSet(item, "")
			if !(item.Type == NodeQuantified && item.Min == 0) && !f.nullable {
				break
			}
		}
		return out
	default:
		return nil
	}
}

// Analyse looks for the constructs that cause catastrophic backtracking.
func Analyse(pattern, flags string) ([]RedosFinding, error) {
	ast, _, err := Parse(pattern)
	if err != nil {
		return nil, err
	}
	findings := []RedosFinding{}
	seen := map[string]bool{}
	push := func(f RedosFinding) {
		key := f.Kind + ":" + f.Construct
		if seen[key] {
			return
		}
		seen[key] = true
		findings = append(findings, f)
	}

	var walk func(node *Node, enclosing int)
	walk = func(node *Node, enclosing int) {
		switch node.Type {
		case NodeQuantified:
			if unbounded(node) {
				outer := node
				trailing := map[*Node]bool{}
				for _, q := range trailingUnbounded(outer.Body) {
					trailing[q] = true
				}
				for _, q := range allUnbounded(outer.Body) {
					if q == outer {
						continue
					}
					innerFirst := FirstSet(q.Body, flags)
					outerFirst := FirstSet(outer.Body, flags)
					overlap := []string{}
					if trailing[q] {
						overlap = intersect(innerFirst, outerFirst)
					}
					finding := RedosFinding{
						Kind: "nested-quantifier", Severity: "medium", Construct: Source(outer),
						Message: fmt.Sprintf("An unbounded repeat (%s) sits inside another unbounded repeat (%s). Something that must match in between limits the ambiguity, but nested repeats are worth a probe.",
							Source(q), outer.Raw),
					}
					if len(overlap) > 0 {
						finding.Severity = "high"
						finding.Message = fmt.Sprintf("An unbounded repeat (%s) ends the body of another unbounded repeat (%s) and both can consume the same characters, so a non-matching input of n such characters can be split in about 2^n ways.",
							Source(q), outer.Raw)
						finding.ProbeChar = overlap[0]
						finding.HasProbeChar = true
					}
					push(finding)
				}
				body := outer.Body
				if body.Type == NodeGroup {
					body = body.Body
				}
				if body.Type == NodeAlternation {
					for a := 0; a < len(body.Alternatives); a++ {
						for b := a + 1; b < len(body.Alternatives); b++ {
							overlap := intersect(FirstSet(body.Alternatives[a], flags), FirstSet(body.Alternatives[b], flags))
							if len(overlap) == 0 {
								continue
							}
							push(RedosFinding{
								Kind: "overlapping-alternation", Severity: "high", Construct: Source(outer),
								Message: fmt.Sprintf("Alternatives %s and %s can both start with %s and the group repeats without bound, so the engine tries every assignment of characters to alternatives before failing.",
									Source(body.Alternatives[a]), Source(body.Alternatives[b]), jsval.Quote(overlap[0])),
								ProbeChar: overlap[0], HasProbeChar: true,
							})
							break
						}
					}
				}
			}
			next := enclosing
			if unbounded(node) {
				next++
			}
			walk(node.Body, next)
		case NodeSequence:
			for i := 0; i < len(node.Items); i++ {
				item := node.Items[i]
				if unbounded(item) {
					for j := i + 1; j < len(node.Items); j++ {
						next := node.Items[j]
						if unbounded(next) {
							overlap := intersect(FirstSet(item.Body, flags), FirstSet(next.Body, flags))
							if len(overlap) > 0 {
								severity := "medium"
								suffix := ""
								if enclosing > 0 {
									severity = "high"
									suffix = ", and the sequence itself is repeated, which makes it exponential"
								}
								push(RedosFinding{
									Kind: "adjacent-overlap", Severity: severity,
									Construct: Source(item) + Source(next),
									Message: fmt.Sprintf("Two consecutive unbounded repeats (%s then %s) accept the same characters, so a non-matching input of n such characters is tried in about n^2 ways%s.",
										Source(item), Source(next), suffix),
									ProbeChar: overlap[0], HasProbeChar: true,
								})
							}
						}
						if !FirstSet(next, flags).nullable {
							break
						}
					}
				}
				walk(item, enclosing)
			}
		case NodeAlternation:
			for _, alternative := range node.Alternatives {
				walk(alternative, enclosing)
			}
		case NodeGroup:
			walk(node.Body, enclosing)
		}
	}
	walk(ast, 0)
	return findings, nil
}
