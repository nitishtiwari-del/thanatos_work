package markdown2

// Differential tests for the pyre engine, exercising the semantics that the
// converter relies on: search/match spans, groups, alternation, greedy and
// lazy repetition, zero-width repeats, look-around, backreferences,
// character classes with Python's case folding, and the sub/split/findAll
// empty-match rules.

import (
	"reflect"
	"testing"
)

func mustCompileT(t *testing.T, pattern string, flags pyFlags) *pyRegexp {
	t.Helper()
	re, err := pyCompile(pattern, flags)
	if err != nil {
		t.Fatalf("compile %q: %v", pattern, err)
	}
	return re
}

// spanPairs returns the spans of all matches as "start-end" strings.
func spanStrings(re *pyRegexp, s string) []string {
	var out []string
	for _, mt := range re.findAll(strRunes(s), 0) {
		out = append(out, itoaT(mt.start)+"-"+itoaT(mt.end))
	}
	return out
}

func itoaT(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func TestPyreFindAllSpans(t *testing.T) {
	cases := []struct {
		pat, in string
		want    []string
	}{
		{`a*`, "baa", []string{"0-0", "1-3", "3-3"}},
		{`a*`, "", []string{"0-0"}},
		{`x*`, "abc", []string{"0-0", "1-1", "2-2", "3-3"}},
		{`b|`, "bb", []string{"0-1", "1-2", "2-2"}},
		{`|a`, "a", []string{"0-0", "0-1", "1-1"}},
		{`a*`, "baab", []string{"0-0", "1-3", "3-3", "4-4"}},
		{`a*`, "ab", []string{"0-1", "1-1", "2-2"}},
		{`b*`, "abc", []string{"0-0", "1-2", "2-2", "3-3"}},
		{`b`, "abc", []string{"1-2"}},
	}
	for _, c := range cases {
		re := mustCompileT(t, c.pat, 0)
		got := spanStrings(re, c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("findAll(%q, %q) = %v, want %v", c.pat, c.in, got, c.want)
		}
	}
}

func TestPyreMultilineCaret(t *testing.T) {
	re := mustCompileT(t, `(?m)^`, 0)
	got := spanStrings(re, "a\nb")
	want := []string{"0-0", "2-2"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("findAll got %v, want %v", got, want)
	}
	// ^ without M must not match at pos
	re2 := mustCompileT(t, `^a`, 0)
	if mt := re2.match(strRunes("ba"), 1); mt != nil {
		t.Errorf("^a matched at pos 1: %v", spanOf(mt))
	}
	if mt := re2.search(strRunes("ba"), 0); mt != nil {
		t.Errorf("^a search should not match 'ba', got %v", spanOf(mt))
	}
}

func TestPyreZeroWidthRepeats(t *testing.T) {
	cases := []struct {
		pat, in string
		want    string // span and group 1 or "none"
	}{
		{`(a?)*`, "b", "0-0 ''"},
		{`(a?){2}`, "b", "0-0 ''"},
		{`(a?)*`, "a", "0-1 ''"},
		{`(a|)*`, "aa", "0-2 ''"},
		{`(a)*`, "a", "0-1 'a'"},
		{`(a*)*`, "b", "0-0 ''"},
		{`(a*)+`, "b", "0-0 ''"},
		{`(a|b|)*`, "ab", "0-2 ''"},
		{`(a)*$`, "b", "none"},
		{`(a)?b`, "b", "0-1 ''"},
		{`(a)?\1`, "aa", "0-2 'a'"},
	}
	for _, c := range cases {
		re := mustCompileT(t, c.pat, 0)
		mt := re.match(strRunes(c.in), 0)
		if c.want == "none" {
			if mt != nil {
				t.Errorf("match(%q, %q) = %v, want no match", c.pat, c.in, spanOf(mt))
			}
			continue
		}
		if mt == nil {
			t.Errorf("match(%q, %q) = no match, want %s", c.pat, c.in, c.want)
			continue
		}
		got := itoaT(mt.start) + "-" + itoaT(mt.end) + " '" + mt.groupStr(1) + "'"
		if got != c.want {
			t.Errorf("match(%q, %q) = %q, want %q", c.pat, c.in, got, c.want)
		}
	}
}

func spanOf(mt *pyMatch) string {
	if mt == nil {
		return "nil"
	}
	return itoaT(mt.start) + "-" + itoaT(mt.end)
}

func TestPyreSub(t *testing.T) {
	cases := []struct{ pat, repl, in, want string }{
		{`a*`, "-", "baab", "-b--b-"},
		{`x*`, "-", "abc", "-a-b-c-"},
		{"", "-", "abc", "-a-b-c-"},
		{`b|`, "-", "bb", "---"},
		{`b|`, "-", "abc", "-a--c-"},
		{`a*`, "-", "", "-"},
		{`(?m)^`, "  ", "a\nb", "  a\n  b"},
	}
	for _, c := range cases {
		re := mustCompileT(t, c.pat, 0)
		got := string(re.subStr(strRunes(c.in), c.repl))
		if got != c.want {
			t.Errorf("sub(%q, %q, %q) = %q, want %q", c.pat, c.repl, c.in, got, c.want)
		}
	}
}

func TestPyreSplit(t *testing.T) {
	cases := []struct {
		pat, in  string
		maxsplit int
		want     []string
	}{
		{`x*`, "abc", -1, []string{"", "a", "b", "c", ""}},
		{"x*", "a", -1, []string{"", "a", ""}},
		{`x*`, "", -1, []string{"", ""}},
		{`a*`, "ba", -1, []string{"", "b", "", ""}},
		{`a*`, "ab", -1, []string{"", "", "b", ""}},
		{`(x*)`, "a", -1, []string{"", "", "a", "", ""}},
		{`(x*)(y*)`, "a", -1, []string{"", "", "", "a", "", "", ""}},
		{`b|`, "bb", -1, []string{"", "", "", ""}},
		{`b|`, "b", -1, []string{"", "", ""}},
		{`(?m)^`, "a\nb", -1, []string{"", "a\n", "b"}},
		{`a*`, "baab", -1, []string{"", "b", "", "b", ""}},
		{`(a*)`, "aa", -1, []string{"", "aa", "", "", ""}},
		{"a|", "a", -1, []string{"", "", ""}},
		{"a?", "a", -1, []string{"", "", ""}},
		{"", "abc", -1, []string{"", "a", "b", "c", ""}},
		{"b", "abc", -1, []string{"a", "c"}},
		{"b*", "abc", -1, []string{"", "a", "", "c", ""}},
		{"a", "aXaXa", 1, []string{"", "XaXa"}},
		{"a", "aaa", 2, []string{"", "", "a"}},
		{"x*", "abcdef", 2, []string{"", "a", "bcdef"}},
		{"(x)", "axbxc", 1, []string{"a", "x", "bxc"}},
	}
	for _, c := range cases {
		re := mustCompileT(t, c.pat, 0)
		parts := re.split(strRunes(c.in), c.maxsplit)
		got := make([]string, len(parts))
		for i, p := range parts {
			got[i] = string(p)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("split(%q, %q, %d) = %q, want %q", c.pat, c.in, c.maxsplit, got, c.want)
		}
	}
}

func TestPyreLookaround(t *testing.T) {
	cases := []struct {
		pat, in string
		match   bool
		span    string
	}{
		{`(?=(b))b`, "b", true, "0-1"},
		{`a(?=b)`, "ab", true, "0-1"},
		{`a(?=b)`, "ac", false, ""},
		{`a(?!b)`, "ac", true, "0-1"},
		{`a(?!b)`, "ab", false, ""},
		{`(?<=a)b`, "ab", true, "1-2"},
		{`(?<=a)b`, "cb", false, ""},
		{`(?<!a)b`, "cb", true, "1-2"},
		{`(?<!a)b`, "ab", false, ""},
		{`\ba\b`, "a b", true, "0-1"},
		{`\Bb`, "ab", true, "1-2"},
	}
	for _, c := range cases {
		re := mustCompileT(t, c.pat, 0)
		mt := re.search(strRunes(c.in), 0)
		if !c.match {
			if mt != nil {
				t.Errorf("search(%q, %q) matched %s, want no match", c.pat, c.in, spanOf(mt))
			}
			continue
		}
		if mt == nil {
			t.Errorf("search(%q, %q) no match, want %s", c.pat, c.in, c.span)
			continue
		}
		if got := spanOf(mt); got != c.span {
			t.Errorf("search(%q, %q) = %s, want %s", c.pat, c.in, got, c.span)
		}
	}
}

func TestPyreIgnoreCase(t *testing.T) {
	cases := []struct {
		pat, in string
		match   bool
	}{
		{`k`, "K", true},
		{`k`, "\u212A", true},      // KELVIN SIGN
		{`[k-k]`, "\u0130", false}, // İ has no 'k' case partner
		{`[α-ζ]`, "Σ", false},      // no case partner of Σ lies in the range
		{`(?:ss|ß)`, "SS", true},
		{`[a-z]`, "\u0130", true}, // 'i' is a case partner of İ
		{`[a-z]+`, "S", true},     // S vs s
		{`[ſ]`, "S", true},
		{`[Σ]`, "ς", true},
		{`[μ]`, "Μ", true},
		{`(?:ss|ß)`, "SS", true},
		{`i`, "\u0130", true},
		{`i`, "\u0131", true},
		{`İ`, "i", true},
		{`[^\w]`, "\u0345", true},
		{`[\w]`, "\u0345", false},
	}
	for _, c := range cases {
		re := mustCompileT(t, c.pat, pyI)
		mt := re.search(strRunes(c.in), 0)
		if (mt != nil) != c.match {
			t.Errorf("search(%q, %q, IGNORECASE) match=%v, want %v", c.pat, c.in, mt != nil, c.match)
		}
	}
	// without IGNORECASE
	re := mustCompileT(t, `k`, 0)
	if mt := re.search(strRunes("K"), 0); mt != nil {
		t.Errorf("search(k, K) without flags should not match")
	}
}

func TestPyreGroupsAndBackref(t *testing.T) {
	re := mustCompileT(t, `(?P<x>a)(b)?\1?`, 0)
	mt := re.match(strRunes("ab"), 0)
	if mt == nil {
		t.Fatal("no match")
	}
	if mt.groupStr(1) != "a" || mt.groupStr(2) != "b" {
		t.Errorf("groups = %q %q", mt.groupStr(1), mt.groupStr(2))
	}
	if g := mt.groupByName("x"); string(g) != "a" {
		t.Errorf("groupByName(x) = %q", string(g))
	}
	if !mt.groupIsSet(2) {
		t.Errorf("group 2 should be set")
	}
	// unparticipated group backref fails
	re2 := mustCompileT(t, `(a)?\1`, 0)
	if mt := re2.match(strRunes(""), 0); mt != nil {
		t.Errorf("(a)?\\1 should not match ''")
	}
	// groups() with unset entries
	re3 := mustCompileT(t, `(a)|(b)`, 0)
	mt3 := re3.match(strRunes("b"), 0)
	if mt3 == nil {
		t.Fatal("no match for (a)|(b) on b")
	}
	if mt3.groupIsSet(1) || !mt3.groupIsSet(2) {
		t.Errorf("group participation wrong: 1 set=%v 2 set=%v", mt3.groupIsSet(1), mt3.groupIsSet(2))
	}
}

func TestPyreExpand(t *testing.T) {
	re := mustCompileT(t, `(\w+) (\w+)`, 0)
	mt := re.match(strRunes("john smith"), 0)
	if mt == nil {
		t.Fatal("no match")
	}
	cases := map[string]string{
		`\2, \1`: "smith, john",
		`\g<2>`:  "smith",
		`\\`:     "\\",
		`\n`:     "\n",
		"x":      "x",
	}
	for tmpl, want := range cases {
		if got := string(mt.expand(tmpl)); got != want {
			t.Errorf("expand(%q) = %q, want %q", tmpl, got, want)
		}
	}
}

func TestPyreDotAllAndClasses(t *testing.T) {
	re := mustCompileT(t, `a.b`, pyS)
	if mt := re.search(strRunes("a\nb"), 0); mt == nil {
		t.Errorf("a.b with DOTALL should match a\\nb")
	}
	re2 := mustCompileT(t, `a.b`, 0)
	if mt := re2.search(strRunes("a\nb"), 0); mt != nil {
		t.Errorf("a.b without DOTALL should not match a\\nb")
	}
	// \d, \s, \w
	if !mustCompileT(t, `\d`, 0).match(strRunes("٣"), 0).groupIsSet(0) {
		t.Errorf("\\d should match Arabic-Indic digit")
	}
	if !mustCompileT(t, `\w`, 0).match(strRunes("é"), 0).groupIsSet(0) {
		t.Errorf("\\w should match é")
	}
	if !mustCompileT(t, `\s`, 0).match(strRunes(" "), 0).groupIsSet(0) {
		t.Errorf("\\s should match OGHAM SPACE MARK")
	}
	// negated class
	if mt := mustCompileT(t, `[^a]`, 0).match(strRunes("a"), 0); mt != nil {
		t.Errorf("[^a] should not match 'a'")
	}
	// builtin class inside a class
	if mt := mustCompileT(t, `[\d]`, 0).match(strRunes("x"), 0); mt != nil {
		t.Errorf("[\\d] should not match x")
	}
}

func TestPyreVerbose(t *testing.T) {
	re, err := pyCompile(` a b  # comment
	c # another
	`, pyX)
	if err != nil {
		t.Fatalf("compile verbose: %v", err)
	}
	if mt := re.match(strRunes("abc"), 0); mt == nil {
		t.Errorf("verbose pattern should match abc")
	}
	if mt := re.match(strRunes("axc"), 0); mt != nil {
		t.Errorf("verbose pattern should not match axc")
	}
}

func TestPyreSearchPosEndpos(t *testing.T) {
	s := strRunes("01234")
	re := mustCompileT(t, `\d+`, 0)
	mt := re.searchFull(s, 1, 4)
	if mt == nil || mt.start != 1 || mt.end != 4 {
		t.Errorf("searchFull(1,4) = %v", spanOf(mt))
	}
	// $ at endpos
	re2 := mustCompileT(t, `a$`, 0)
	mt2 := re2.searchFull(strRunes("ba\n"), 0, 2)
	if mt2 == nil || mt2.start != 1 {
		t.Errorf("a$ with endpos 2 on 'ba\\n' should match at 1, got %v", spanOf(mt2))
	}
	// \Z at endpos
	re3 := mustCompileT(t, `a\Z`, 0)
	if mt := re3.searchFull(strRunes("ba"), 0, 2); mt == nil {
		t.Errorf("a\\Z should match at endpos 2")
	}
	if mt := re3.searchFull(strRunes("ba"), 0, 1); mt != nil {
		t.Errorf("a\\Z should not match with endpos 1")
	}
}
