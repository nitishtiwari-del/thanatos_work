package pyre

import (
	"regexp"
	"strings"
	"testing"
)

// Go's regexp package uses the same leftmost-first submatch semantics as
// Python for the subset of the syntax it supports, so it makes a good
// reference for the patterns that need neither lookaround nor backreferences.

var diffPatterns = []string{
	`a+`,
	`a+?`,
	`a*b`,
	`(a|ab)(c|bcd)`,
	`(a*)(a*)`,
	`(a|b)*`,
	`(?:ab)+`,
	`x{2,4}`,
	`x{2,4}?`,
	`x{3}`,
	`[a-c]+[^a-c]*`,
	`\w+\s+\w+`,
	`\d{1,3}(\.\d{1,3})*`,
	`<(\w+)[^>]*>`,
	`(foo)?bar`,
	`(foo)?(bar)?baz`,
	`a(b(c)?)?d`,
	`[\t ]*#+[\t ]*(.*)`,
	`^\s*>`,
	`(\*+|_+)`,
	`!?\[.*?\]\(.*?\)`,
	`(?:\n+|\A\n?)`,
	`\[\^(.+)\]:`,
	`(.*\n)*?end`,
	`((a)|(b))+`,
	`[-\w]+(\.[-\w]+)*`,
	`\\*<(!--|/?\w+?\s*?.*?(?:[\s/]+?|$))`,
}

var diffInputs = []string{
	"",
	"a",
	"aaa",
	"abc",
	"ababab",
	"xxxxx",
	"foo bar baz",
	"  # heading text",
	"> quoted\n> more",
	"**bold** and _em_",
	"![alt](src.png) text",
	"[^note]: body",
	"one\ntwo\nend\nthree",
	"<div class=\"x\">body</div>",
	"1.22.333",
	"\n\n\nleading",
	"a?b?c?",
	"\\<p>",
	"aaaaaaaaaaaaaaaaaaaab",
	"*a* **b** ___c___",
}

func TestAgainstStdlibRegexp(t *testing.T) {
	for _, pattern := range diffPatterns {
		for _, flags := range []Flags{0, Multiline, DotAll, Multiline | DotAll} {
			goPattern := pattern
			var prefix string
			if flags&Multiline != 0 {
				prefix += "m"
			}
			if flags&DotAll != 0 {
				prefix += "s"
			}
			if prefix != "" {
				goPattern = "(?" + prefix + ")" + pattern
			}
			std, err := regexp.Compile(goPattern)
			if err != nil {
				t.Fatalf("regexp.Compile(%q): %v", goPattern, err)
			}
			mine, err := Compile(pattern, flags)
			if err != nil {
				t.Fatalf("Compile(%q, %v): %v", pattern, flags, err)
			}
			for _, input := range diffInputs {
				want := std.FindStringSubmatchIndex(input)
				got := mine.Find(input, 0)
				if want == nil {
					if got != nil {
						t.Errorf("Find(%q, flags=%v) on %q = %q at %d, want no match",
							pattern, flags, input, got.Group(0), got.Start())
					}
					continue
				}
				if got == nil {
					t.Errorf("Find(%q, flags=%v) on %q = no match, want %q at %d",
						pattern, flags, input, input[want[0]:want[1]], want[0])
					continue
				}
				gotIdx := flatten(got)
				if !equalIndexes(gotIdx, want) {
					t.Errorf("Find(%q, flags=%v) on %q = indexes %v (%q), want %v (%q)",
						pattern, flags, input, gotIdx, got.Group(0), want, input[want[0]:want[1]])
				}
			}
		}
	}
}

func TestReplaceAgainstStdlibRegexp(t *testing.T) {
	for _, pattern := range diffPatterns {
		std, err := regexp.Compile(pattern)
		if err != nil {
			t.Fatalf("regexp.Compile(%q): %v", pattern, err)
		}
		mine, err := Compile(pattern, 0)
		if err != nil {
			t.Fatalf("Compile(%q): %v", pattern, err)
		}
		// Go skips an empty match that directly follows a non-empty one
		// while Python (3.7 and later) replaces it, so patterns that can
		// match empty are compared by TestEmptyMatchIteration instead.
		if std.MatchString("") {
			continue
		}
		for _, input := range diffInputs {
			if hasEmptyMatch(std, input) {
				continue
			}
			want := std.ReplaceAllString(input, "<$0>")
			got := mine.ReplaceFunc(input, -1, func(m *Match) string { return "<" + m.Group(0) + ">" })
			if got != want {
				t.Errorf("Replace(%q) on %q = %q, want %q", pattern, input, got, want)
			}
		}
	}
}

// hasEmptyMatch reports whether the pattern matches empty anywhere in s.
func hasEmptyMatch(re *regexp.Regexp, s string) bool {
	for _, loc := range re.FindAllStringIndex(s, -1) {
		if loc[0] == loc[1] {
			return true
		}
	}
	return len(s) == 0
}

func flatten(m *Match) []int {
	var out []int
	for _, r := range m.Regs() {
		out = append(out, r[0], r[1])
	}
	return out
}

func equalIndexes(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestVerboseAndFlagsParsing(t *testing.T) {
	re := MustCompile(`
		\d+   # a number
		[ ]   # a literal space
		\w+
	`, Verbose)
	m := re.Find("x 42 apples", 0)
	if m == nil || m.Group(0) != "42 apples" {
		t.Errorf("verbose pattern matched %v, want \"42 apples\"", m)
	}

	re = MustCompile(`(?m)^b`, 0)
	if m := re.Find("a\nb", 0); m == nil || m.Start() != 2 {
		t.Errorf("inline (?m) match = %v, want position 2", m)
	}

	re = MustCompile(`a.b`, DotAll)
	if !strings.Contains("ok", "ok") || re.Find("a\nb", 0) == nil {
		t.Error("DotAll pattern did not match across a newline")
	}
}
