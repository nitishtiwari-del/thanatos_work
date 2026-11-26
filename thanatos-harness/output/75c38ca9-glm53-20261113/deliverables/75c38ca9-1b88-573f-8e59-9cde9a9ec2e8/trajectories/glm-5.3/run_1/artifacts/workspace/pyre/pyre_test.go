package pyre

import (
	"strings"
	"testing"
)

func mustCompile(t *testing.T, pat string, flags Flags) *Regexp {
	t.Helper()
	re, err := Compile(pat, flags)
	if err != nil {
		t.Fatalf("compile %q: %v", pat, err)
	}
	return re
}

func TestSubEmptyMatches(t *testing.T) {
	cases := []struct {
		pat, in, repl, want string
	}{
		{"x*", "abc", "-", "-a-b-c-"},
		{"a|", "ba", "-", "-b--"},
		{"(a)|", "ba", "-", "-b--"},
		{"x*", "", "-", "-"},
		{"(a)", "xay", `<\1>`, "x<a>y"},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, 0)
		got, err := re.Sub(c.in, c.repl)
		if err != nil {
			t.Fatalf("%q: %v", c.pat, err)
		}
		if got != c.want {
			t.Errorf("sub(%q, %q, %q) = %q, want %q", c.pat, c.in, c.repl, got, c.want)
		}
	}
}

func TestSubCount(t *testing.T) {
	re := mustCompile(t, "x*", 0)
	got, err := re.SubCount("abc", "-", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got != "-abc" {
		t.Errorf("got %q", got)
	}
}

func TestFindIterSpans(t *testing.T) {
	cases := []struct {
		pat  string
		in   string
		span [][2]int
	}{
		{"x*", "abc", [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}}},
		{"a|", "ba", [][2]int{{0, 0}, {1, 2}, {2, 2}}},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, MultiLine)
		var got [][2]int
		for _, m := range re.FindAll(c.in, 0, -1) {
			got = append(got, [2]int{m.start, m.end})
		}
		if len(got) != len(c.span) {
			t.Errorf("finditer(%q, %q): got %v want %v", c.pat, c.in, got, c.span)
			continue
		}
		for i := range got {
			if got[i] != c.span[i] {
				t.Errorf("finditer(%q, %q): got %v want %v", c.pat, c.in, got, c.span)
				break
			}
		}
	}
	// multiline $ spans
	re := mustCompile(t, "$", MultiLine)
	var got [][2]int
	for _, m := range re.FindAll("ab\ncd", 0, -1) {
		got = append(got, [2]int{m.start, m.end})
	}
	want := [][2]int{{2, 2}, {5, 5}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("M $: got %v want %v", got, want)
	}
	re = mustCompile(t, "^", MultiLine)
	got = nil
	for _, m := range re.FindAll("ab\ncd", 0, -1) {
		got = append(got, [2]int{m.start, m.end})
	}
	want = [][2]int{{0, 0}, {3, 3}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("M ^: got %v want %v", got, want)
	}
}

func TestSplitSemantics(t *testing.T) {
	cases := []struct {
		pat, in  string
		maxsplit int
		want     []string
	}{
		{`x*`, "abc", -1, []string{"", "a", "b", "c", ""}},
		{`\s*`, "a b", -1, []string{"", "a", "", "b", ""}},
		{`(\n)`, "a\nb", -1, []string{"a", "\n", "b"}},
		{`\n`, "a\nb\nc", 1, []string{"a", "b\nc"}},
		{"", "abc", -1, []string{"", "a", "b", "c", ""}},
		{`(a)(b)`, "zab", -1, []string{"z", "a", "b", ""}},
		{`(?:a)(b)`, "zab", -1, []string{"z", "b", ""}},
		{`x*`, "abc", 1, []string{"", "abc"}},
		{`x*`, "abc", 2, []string{"", "a", "bc"}},
		{`b`, "ab", -1, []string{"a", ""}},
		{`x*`, "", -1, []string{"", ""}},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, 0)
		maxs := c.maxsplit
		if maxs < 0 {
			maxs = 0
		}
		got := re.Split(c.in, maxs)
		if !equalStrings(got, c.want) {
			t.Errorf("split(%q, %q, %d) = %q, want %q", c.pat, c.in, c.maxsplit, got, c.want)
		}
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestGroupCaptureSemantics(t *testing.T) {
	cases := []struct {
		pat, in string
		want    []string // group texts, "" for unset
	}{
		{`(a*)*`, "aaa", []string{"aaa", ""}},
		{`(a|b)*`, "ab", []string{"ab", "b"}},
		{`(a)*b`, "aab", []string{"aab", "a"}},
		{`(a)(b)?`, "a", []string{"a", "a", ""}},
		{`(?=(a))a`, "a", []string{"a", "a"}},
		{`(a*)*b`, "aaab", []string{"aaab", ""}},
		{`(a|ab)(c|bcd)`, "abcd", []string{"abcd", "a", "bcd"}},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, 0)
		m := re.MatchString(c.in)
		if m == nil {
			t.Errorf("match(%q, %q) failed", c.pat, c.in)
			continue
		}
		got := []string{m.Group(0)}
		for i := 1; i <= re.info.nGroups; i++ {
			got = append(got, m.Group(i))
		}
		if !equalStrings(got, c.want) {
			t.Errorf("match(%q, %q) = %q want %q", c.pat, c.in, got, c.want)
		}
	}
}

func TestClassIgnoreCase(t *testing.T) {
	cases := []struct {
		pat, in string
		want    bool
	}{
		{`[a-z]`, "A", true},
		{`[^a-z]`, "A", false},
		{`[A-Z]`, "a", true},
		{`[^A-Z]`, "a", false},
		{`[^x]`, "X", false},
		{`k`, "K", true},
		{`(k)\1`, "kK", true},
		{`é`, "É", true},
		{`[é]`, "É", true},
		{`i`, "ı", true},
		{`s`, "ſ", true},
		{`[^a]`, "A", false},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, IgnoreCase)
		got := re.MatchString(c.in) != nil
		if got != c.want {
			t.Errorf("match(%q, %q, re.I) = %v want %v", c.pat, c.in, got, c.want)
		}
	}
	// 'ß' does not match 'ẛ'
	re := mustCompile(t, `s`, IgnoreCase)
	if re.MatchString("ß") != nil {
		t.Errorf("s should not match ß")
	}
}

func TestUnicodeClasses(t *testing.T) {
	cases := []struct {
		pat, in string
		want    bool
	}{
		{`\w`, "A", true},
		{`\w`, "_", true},
		{`\w`, "é", true},
		{`\w`, "́", false}, // combining acute
		{`\w`, "٣", true},  // arabic-indic digit
		{`\w`, "²", true},  // superscript two (No)
		{`\d`, "²", false},
		{`\d`, "٣", true},
		{`\d`, "3", true},
		{`\s`, "\x1c", true},
		{`\s`, " ", true}, // nbsp
		{`\s`, " ", true}, // line separator
		{`\w`, "五", true}, // CJK ideograph (Lo)
		{`\w`, "Ⅰ", true}, // roman numeral (Nl)
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, 0)
		got := re.MatchString(c.in) != nil
		if got != c.want {
			t.Errorf("match(%q, %q) = %v want %v", c.pat, c.in, got, c.want)
		}
	}
	// ASCII mode
	re := mustCompile(t, `\w`, ASCII)
	if re.MatchString("é") != nil {
		t.Errorf(`\w with re.A should not match é`)
	}
	re = mustCompile(t, `\w`, ASCII)
	if re.MatchString("A") == nil {
		t.Errorf(`\w with re.A should match A`)
	}
}

func TestEscapes(t *testing.T) {
	cases := []struct {
		pat, in string
		flags   Flags
	}{
		{`\x41`, "A", 0},
		{`\u0041`, "A", 0},
		{`\U00000041`, "A", 0},
		{`[\x41]`, "A", 0},
		{`(a)\1`, "aa", 0},
		{`(a)\01`, "a\x01", 0},
		{`[a\]b]`, "]", 0},
		{`[a-]`, "-", 0},
		{`[\W]`, "=", 0},
		{`[^a]`, "b", 0},
		{`[^\S]`, " ", 0},
		{`a\ b`, "a b", Verbose},
		{`a\ `, "a ", Verbose},
		{`[[]`, "[", 0},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, c.flags)
		if re.MatchString(c.in) == nil {
			t.Errorf("match(%q, %q, %d) failed", c.pat, c.in, c.flags)
		}
	}
}

func TestAnchors(t *testing.T) {
	// ^ without M only matches at the true start
	re := mustCompile(t, `^b`, 0)
	if re.MatchAt("ab", 1, -1) != nil {
		t.Error("^ should not match at pos 1")
	}
	if re.Search("ab", 1, -1) != nil {
		t.Error("^ search should fail from pos 1")
	}
	// $ without M does not match before a non-trailing newline
	re = mustCompile(t, `b$`, 0)
	if re.Search("b\nc", 0, -1) != nil {
		t.Error("b$ should not match before a non-trailing newline")
	}
	if re.Search("b\n", 0, -1) == nil {
		t.Error("b$ should match before the trailing newline")
	}
	// \A / \Z
	re = mustCompile(t, `ab\Z`, 0)
	if re.Search("ab\n", 0, -1) != nil {
		t.Error(`ab\Z should not match "ab\n"`)
	}
	re = mustCompile(t, `\Ab`, 0)
	if re.MatchAt("ab", 1, -1) != nil {
		t.Error(`\Ab should not match at pos 1`)
	}
	// dot and newline
	re = mustCompile(t, `.`, 0)
	if re.MatchString("\n") != nil {
		t.Error(". should not match newline")
	}
	re = mustCompile(t, `.`, DotAll)
	if re.MatchString("\n") == nil {
		t.Error(". with re.S should match newline")
	}
	// $ with endpos
	re = mustCompile(t, `b$`, 0)
	if re.MatchAt("ab\n", 1, 3) == nil {
		t.Error("b$ with endpos=3 should match")
	}
	if re.MatchAt("ab\nc", 1, 4) != nil {
		t.Error("b$ with endpos=4 should not match")
	}
}

func TestTemplateExpansion(t *testing.T) {
	re := mustCompile(t, `(a)(b)`, 0)
	m := re.MatchString("ab")
	if m == nil {
		t.Fatal("no match")
	}
	got, err := m.Expand(`\g<0>|\g<1>|\2|\\n`)
	if err != nil {
		t.Fatal(err)
	}
	if got != `ab|a|b|\n` {
		t.Errorf("expand: got %q", got)
	}
	m2 := mustCompile(t, `(a)(b)?`, 0).MatchString("a")
	got, err = m2.Expand(`\2`)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("unset group should expand to empty, got %q", got)
	}
	if _, err := mustCompile(t, `(a)`, 0).Sub("a", `\2`); err == nil {
		t.Error("invalid group reference should error")
	}
	if _, err := mustCompile(t, `(a)`, 0).Sub("a", `\q`); err == nil {
		t.Error("bad escape should error")
	}
}

func TestFindallUnsetGroups(t *testing.T) {
	re := mustCompile(t, `(a)|(b)`, 0)
	got := re.FindAllSubmatch("ab", 0, -1)
	want := [][]string{{"a", ""}, {"", "b"}}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range got {
		if !equalStrings(got[i], want[i]) {
			t.Errorf("row %d: got %q want %q", i, got[i], want[i])
		}
	}
}

func TestLookbehind(t *testing.T) {
	if _, err := Compile(`(?<=a+)c`, 0); err == nil {
		t.Error("variable width lookbehind should fail")
	}
	re := mustCompile(t, `(?<=(a)|b)c`, 0)
	m := re.Search("ac", 0, -1)
	if m == nil {
		t.Fatal("no match")
	}
	if m.Group(1) != "a" {
		t.Errorf("lookbehind capture: got %q", m.Group(1))
	}
	// negative lookbehind
	re = mustCompile(t, `(?<!a)c`, 0)
	if re.Search("ac", 0, -1) != nil {
		t.Error("negative lookbehind should not match")
	}
	if re.Search("bc", 0, -1) == nil {
		t.Error("negative lookbehind should match")
	}
}

func TestInlineFlags(t *testing.T) {
	if _, err := Compile(`a(?i)b`, 0); err == nil {
		t.Error("mid-pattern global flags should error")
	}
	re := mustCompile(t, `(?i:a)b`, 0)
	if re.MatchString("Ab") == nil {
		t.Error("scoped flag")
	}
	if re.MatchString("AB") != nil {
		t.Error("scoped flag should not leak")
	}
	re = mustCompile(t, `a(?i:b)`, 0)
	if re.MatchString("aB") == nil {
		t.Error("scoped flag 2")
	}
	re = mustCompile(t, `(?i)ab`, 0)
	if re.MatchString("AB") == nil {
		t.Error("global flag at start")
	}
}

func TestQuantifierForms(t *testing.T) {
	cases := []struct {
		pat, in, want string
	}{
		{`a{,2}`, "aaa", "aa"},
		{`a{2,}`, "aaa", "aaa"},
		{`a{0}`, "aaa", ""},
		{`a{1,1}`, "aaa", "a"},
		{`a*?`, "aaa", ""},
		{`a+?`, "aaa", "a"},
		{`a*?a`, "aaa", "a"},
		{`a|ab`, "ab", "a"},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, 0)
		m := re.MatchString(c.in)
		if m == nil {
			t.Errorf("match(%q, %q) failed", c.pat, c.in)
			continue
		}
		if m.Text() != c.want {
			t.Errorf("match(%q, %q) = %q want %q", c.pat, c.in, m.Text(), c.want)
		}
	}
}

func TestCompileErrors(t *testing.T) {
	bad := []struct{ pat, msg string }{
		{`[]`, "unterminated character set"},
		{`a{3,2}`, "min repeat greater than max repeat"},
		{`(a`, "missing )"},
		{`a)`, "unbalanced parenthesis"},
		{`\q`, "bad escape"},
		{`(a)\2`, "invalid group reference"},
		{`(?P<a>x)(?P<a>y)`, "redefinition of group name"},
		{`*a`, "nothing to repeat"},
		{`(?<=a+)c`, "look-behind requires fixed-width"},
	}
	for _, c := range bad {
		_, err := Compile(c.pat, 0)
		if err == nil {
			t.Errorf("compile(%q) should fail", c.pat)
			continue
		}
		if !strings.Contains(err.Error(), c.msg) {
			t.Errorf("compile(%q) error %q should contain %q", c.pat, err.Error(), c.msg)
		}
	}
}

func TestReDoSBounded(t *testing.T) {
	// Nested quantifiers that would blow up without memoization.
	cases := []struct {
		pat  string
		in   string
		want bool // whether a match is expected
	}{
		{`(a*)*b`, strings.Repeat("a", 200) + "b", true},
		{`(a*)*b`, strings.Repeat("a", 200), false},
		{`(a+)+b`, strings.Repeat("a", 200), false},
		{`(a|aa)*$`, strings.Repeat("a", 100), true},
		{`(a*)*$`, strings.Repeat("a", 100), true},
		{`^[ ]{0,3}([-_*])[ ]{0,2}(\1[ ]{0,2}){2,}$`, strings.Repeat("- ", 100), true},
		{`^[ ]{0,3}([-_*])[ ]{0,2}(\1[ ]{0,2}){2,}$`, strings.Repeat("- ", 100) + "x", false},
	}
	for _, c := range cases {
		re := mustCompile(t, c.pat, MultiLine)
		m := re.MatchString(c.in)
		if (m != nil) != c.want {
			t.Errorf("match(%q) = %v want %v", c.pat, m != nil, c.want)
		}
	}
}

func TestBackrefUnset(t *testing.T) {
	re := mustCompile(t, `(a)?\1b`, 0)
	if re.MatchString("b") != nil {
		t.Error("backref to unset group should not match")
	}
}

func TestPossessiveAndAtomic(t *testing.T) {
	re := mustCompile(t, `a*+a`, 0)
	if re.MatchString("aaa") != nil {
		t.Error("possessive a*+a should not match aaa")
	}
	re = mustCompile(t, `(?>a*)a`, 0)
	if re.MatchString("aaa") != nil {
		t.Error("atomic (?>a*)a should not match aaa")
	}
	re = mustCompile(t, `a*+`, 0)
	if re.MatchString("aaa") == nil {
		t.Error("possessive a*+ should match aaa")
	}
}

func TestConditional(t *testing.T) {
	re := mustCompile(t, `(a)?b(?(1)c|d)`, 0)
	if re.MatchString("abc") == nil {
		t.Error("conditional yes branch")
	}
	if re.MatchString("bd") == nil {
		t.Error("conditional no branch")
	}
	if re.MatchString("abd") != nil {
		t.Error("conditional mismatch")
	}
}

func TestPosEndpos(t *testing.T) {
	re := mustCompile(t, `\w+`, 0)
	m := re.MatchAt("  ab", 2, 4)
	if m == nil || m.Text() != "ab" {
		t.Errorf("match at pos: %v", m)
	}
	re = mustCompile(t, `^`, 0)
	if re.MatchAt("ab", 1, -1) != nil {
		t.Error("^ should only match at 0")
	}
}

func TestDotMatchesRune(t *testing.T) {
	re := mustCompile(t, `^.`, 0)
	m := re.MatchString("éx")
	if m == nil || m.end != 2 {
		t.Errorf("dot should consume a full rune: %v", m)
	}
}

func TestSearchScansRunes(t *testing.T) {
	re := mustCompile(t, `x`, 0)
	if re.Search("éx", 0, -1) == nil {
		t.Error("search should find x after a multibyte rune")
	}
	m := re.Search("éx", 0, -1)
	if m.start != 2 {
		t.Errorf("rune offsets: got %d want 2", m.start)
	}
}
