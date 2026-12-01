package pyre

import (
	"strings"
	"testing"
)

func TestFindBasics(t *testing.T) {
	tests := []struct {
		pattern string
		flags   Flags
		input   string
		want    string // "" means no match
		start   int
	}{
		{`a+`, 0, "xxaaay", "aaa", 2},
		{`a+?`, 0, "xxaaay", "a", 2},
		{`(?i)ABC`, 0, "xxabcy", "abc", 2},
		{`^b`, 0, "a\nb", "", -1},
		{`^b`, Multiline, "a\nb", "b", 2},
		{`a$`, 0, "ba\n", "a", 1},
		{`a\Z`, 0, "ba\n", "", -1},
		{`.`, 0, "\nx", "x", 1},
		{`.`, DotAll, "\nx", "\n", 0},
		{`(a)(b)?c`, 0, "ac", "ac", 0},
		{`(\w+)\s+\1`, 0, "say say it", "say say", 0},
		{`foo(?=bar)`, 0, "foobar", "foo", 0},
		{`foo(?!bar)`, 0, "foobar foobaz", "foo", 7},
		{`(?<=a)b`, 0, "cb ab", "b", 4},
		{`(?<!a)b`, 0, "ab cb", "b", 4},
		{`x{2,3}`, 0, "axxxxb", "xxx", 1},
		{`x{2,3}?`, 0, "axxxxb", "xx", 1},
		{`[^a-c]+`, 0, "abcdef", "def", 3},
		{`\bfoo\b`, 0, "a foo bar", "foo", 2},
		{`(?: a | b )`, Verbose, "zb", "b", 1},
		{`a  # comment`, Verbose, "za", "a", 1},
		{`\d{2,}`, 0, "a1234b", "1234", 1},
		{`(a*)*b`, 0, "aab", "aab", 0},
		{`é+`, 0, "xéé", "éé", 1},
		{`[\u00e9]`, 0, "xé", "é", 1},
	}
	for _, tt := range tests {
		re, err := Compile(tt.pattern, tt.flags)
		if err != nil {
			t.Fatalf("Compile(%q): %v", tt.pattern, err)
		}
		m := re.Find(tt.input, 0)
		if tt.want == "" {
			if m != nil {
				t.Errorf("Find(%q, %q) = %q, want no match", tt.pattern, tt.input, m.Group(0))
			}
			continue
		}
		if m == nil {
			t.Errorf("Find(%q, %q) = no match, want %q", tt.pattern, tt.input, tt.want)
			continue
		}
		if m.Group(0) != tt.want || m.Start() != tt.start {
			t.Errorf("Find(%q, %q) = %q at %d, want %q at %d",
				tt.pattern, tt.input, m.Group(0), m.Start(), tt.want, tt.start)
		}
	}
}

func TestGroupParticipation(t *testing.T) {
	re := MustCompile(`(a)|(b)`, 0)
	m := re.Find("b", 0)
	if m == nil {
		t.Fatal("Find(`(a)|(b)`, \"b\") = no match, want a match")
	}
	if m.Has(1) {
		t.Errorf("group 1 participated, want unset")
	}
	if g, ok := m.GroupOK(2); !ok || g != "b" {
		t.Errorf("group 2 = %q, %v; want \"b\", true", g, ok)
	}
}

func TestNamedGroups(t *testing.T) {
	re := MustCompile(`(?P<key>\w+):(?P<val>\w+)`, 0)
	m := re.Find("foo:bar", 0)
	if m == nil {
		t.Fatal("Find(`(?P<key>...)`, \"foo:bar\") = no match, want a match")
	}
	if m.Named("key") != "foo" || m.Named("val") != "bar" {
		t.Errorf("named groups = %q/%q, want \"foo\"/\"bar\"", m.Named("key"), m.Named("val"))
	}
}

func TestReplace(t *testing.T) {
	tests := []struct{ pattern, input, repl, want string }{
		{`a`, "banana", "X", "bXnXnX"},
		{`(a)(b)`, "ab", `\2\1`, "ba"},
		{`x*`, "abc", "-", "-a-b-c-"},
		{`(?P<n>\d+)`, "n7", `[\g<n>]`, "n[7]"},
	}
	for _, tt := range tests {
		re := MustCompile(tt.pattern, 0)
		if got := re.Replace(tt.input, tt.repl); got != tt.want {
			t.Errorf("Replace(%q, %q, %q) = %q, want %q", tt.pattern, tt.input, tt.repl, got, tt.want)
		}
	}
}

func TestSplit(t *testing.T) {
	re := MustCompile(`(\s+)`, 0)
	got := re.Split("a b", -1)
	want := []string{"a", " ", "b"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("Split(`(\\s+)`, \"a b\") = %q, want %q", got, want)
	}

	unescaped := MustCompile(`^((?:\\\\)*(?!\\))`, 0)
	got = unescaped.Split("abc", -1)
	want = []string{"", "", "abc"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("Split(unescaped, \"abc\") = %q, want %q", got, want)
	}
}

func TestEmptyMatchIteration(t *testing.T) {
	re := MustCompile(`a*`, 0)
	ms := re.FindAll("aXa")
	var got []string
	for _, m := range ms {
		got = append(got, m.Group(0))
	}
	want := []string{"a", "", "a", ""}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("FindAll(`a*`, \"aXa\") = %q, want %q", got, want)
	}
}

// TestEmptyIterationCaptures documents how Python's engine treats the final,
// zero-width iteration of a repetition: it runs, keeps whatever its groups
// captured, and then the loop stops. This differs from RE2-based engines.
func TestEmptyIterationCaptures(t *testing.T) {
	tests := []struct {
		pattern, input, want string
	}{
		{`(a?)*b`, "ab", ""},  // the last iteration matches empty at 1
		{`(a*)*`, "aaa", ""},  // likewise at the end of the text
		{`(a)*`, "aaa", "a"},  // a group that cannot match empty keeps "a"
		{`(a|b)*`, "ab", "b"}, // the last non-empty iteration
		{`(a?)*b`, "b", ""},   // the group participates, matching empty
	}
	for _, tt := range tests {
		re := MustCompile(tt.pattern, 0)
		m := re.MatchAt(tt.input, 0)
		if m == nil {
			t.Errorf("MatchAt(%q, %q) = no match, want a match", tt.pattern, tt.input)
			continue
		}
		got, ok := m.GroupOK(1)
		if !ok {
			t.Errorf("MatchAt(%q, %q) group 1 did not participate, want %q", tt.pattern, tt.input, tt.want)
			continue
		}
		if got != tt.want {
			t.Errorf("MatchAt(%q, %q) group 1 = %q, want %q", tt.pattern, tt.input, got, tt.want)
		}
	}
}

func TestQuoteMeta(t *testing.T) {
	if got, want := QuoteMeta("a.b*c"), `a\.b\*c`; got != want {
		t.Errorf("QuoteMeta(\"a.b*c\") = %q, want %q", got, want)
	}
}

func TestFromEncodedPattern(t *testing.T) {
	re, err := FromEncodedPattern(`/b(\d+)/i`)
	if err != nil {
		t.Fatalf("FromEncodedPattern: %v", err)
	}
	m := re.Find("xB42", 0)
	if m == nil || m.Group(1) != "42" {
		t.Errorf("FromEncodedPattern(`/b(\\d+)/i`).Find(\"xB42\") = %v, want group 42", m)
	}
	lit, err := FromEncodedPattern("a.c")
	if err != nil {
		t.Fatalf("FromEncodedPattern: %v", err)
	}
	if lit.Find("abc", 0) != nil {
		t.Error("literal pattern \"a.c\" matched \"abc\", want no match")
	}
	if _, err := FromEncodedPattern("/foo/z"); err == nil {
		t.Error("FromEncodedPattern(\"/foo/z\") = nil error, want unsupported flag error")
	}
}
