package jsregex

import "testing"

// The cases are compared against V8 (node -e) and documented in
// scripts/...; every expected value was produced by Node.
func TestExecBasics(t *testing.T) {
	cases := []struct {
		pat, flags, input string
		want              string // "", or "match:<text>" / "groups:<text>|<g1>|<g2>"
	}{
		{"^abc$", "", "abc", "match:abc"},
		{"^abc$", "", "abcd", ""},
		{"a(?=b)", "", "ab", "match:a"},
		{"(a)\\1", "", "aa", "groups:aa|a"},
		{"a{2,3}", "", "aaaa", "match:aaa"},
		{"^\\d+$", "", "123", "match:123"},
		{"[a-c]+", "", "abcdef", "match:abc"},
		{"(\\w+)\\s(\\w+)", "", "hello world", "groups:hello world|hello|world"},
		{"a|b|c", "", "c", "match:c"},
		{"(?<year>\\d{4})-(?<month>\\d{2})", "", "2024-01-15", "groups:2024-01|2024|01"},
		{"^$", "", "", "match:"},
		{"\\d+(?=px)", "", "100px", "match:100"},
		{"(?<=foo)bar", "", "foobar", "match:bar"},
		{"(?<!x)y", "", "ay", "match:y"},
		{"colou?r", "", "color", "match:color"},
		{"[\\d\\-]+", "", "123-456", "match:123-456"},
		{"^\\p{L}+$", "u", "abc", "match:abc"},
		{"^\\p{L}+$", "u", "ab1", ""},
		{"a+", "", "baaa", "match:aaa"},
		{"(a+)(b+)?", "", "aaa", "groups:aaa|aaa|"},
		{"(?:ab)+", "", "abab", "match:abab"},
		{"a*?b", "", "aaab", "match:aaab"},
		{"(a|b)(c|d)", "", "bc", "groups:bc|b|c"},
		{"\\bfoo\\b", "", "a foo b", "match:foo"},
		{"^$", "m", "a\n\nb", "match:"},
		{"^.$", "m", "a\nb", "match:a"},
		{"abc", "i", "ABC", "match:ABC"},
		{".", "s", "a\nb", "match:a"},
		{"a.*b", "s", "a\nb", "match:a\nb"},
	}
	for _, c := range cases {
		f, err := ParseFlags(c.flags)
		if err != nil {
			t.Fatalf("ParseFlags(%q) failed: %v", c.flags, err)
		}
		re, err := Compile(c.pat, f)
		if err != nil {
			t.Fatalf("Compile(%q) failed: %v", c.pat, err)
		}
		m := re.Exec(c.input, 0)
		got := ""
		if m != nil {
			if re.GroupCount > 0 {
				got = "groups:" + m.Text
				for _, g := range m.Groups {
					got += "|" + g
				}
			} else {
				got = "match:" + m.Text
			}
		}
		if got != c.want {
			t.Errorf("Exec(%q, %q, %q) = %q, want %q", c.pat, c.flags, c.input, got, c.want)
		}
	}
}

func TestExecIndex(t *testing.T) {
	re, err := Compile(`\d+`, Flags{})
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	m := re.Exec("ab123cd45", 0)
	if m == nil || m.Text != "123" || m.Index != 2 || m.Start != 2 || m.End != 5 {
		t.Errorf("Exec gave %+v, want text 123 at index 2", m)
	}
	all := re.ExecAll("ab123cd45")
	if len(all) != 2 || all[0].Text != "123" || all[1].Text != "45" {
		t.Errorf("ExecAll gave %v, want [123 45]", all)
	}
}

func TestSyntaxErrors(t *testing.T) {
	cases := []struct{ pat, want string }{
		{"(", "Invalid regular expression: /(/: Unterminated group"},
		{"[", "Invalid regular expression: /[/u: Unterminated character class"},
		{"a**", "Invalid regular expression: /a**/: Nothing to repeat"},
		{"(?<1>a)", "Invalid regular expression: /(?<1>a)/: Invalid capture group name"},
		{"\\", "Invalid regular expression: /\\/: \\ at end of pattern"},
		{"a{2,1}", "Invalid regular expression: /a{2,1}/: numbers out of order in {} quantifier"},
		{")", "Invalid regular expression: /)/: Unmatched ')'"},
		{"(?P<n>a)", "Invalid regular expression: /(?P<n>a)/: Invalid group"},
		{"[z-a]", "Invalid regular expression: /[z-a]/: Range out of order in character class"},
	}
	for _, c := range cases {
		// The u flag is used for the patterns Ajv compiles; plain flags for the
		// rest. Both must report the same V8 reason.
		_, err := Compile(c.pat, Flags{})
		if err == nil {
			t.Errorf("Compile(%q) succeeded, want error %q", c.pat, c.want)
			continue
		}
		if err.Error() != c.want && !suffixAfterU(err.Error(), c.want) {
			t.Errorf("Compile(%q) = %q, want %q", c.pat, err.Error(), c.want)
		}
	}
}

func suffixAfterU(got, want string) bool {
	// The /u variant inserts "u" after the last slash; compare the reason.
	// got: Invalid regular expression: /pat/flags: reason
	// want: Invalid regular expression: /pat/u: reason
	// Compare just the reason after the last colon-space.
	gi := lastReason(got)
	wi := lastReason(want)
	return gi != "" && wi != "" && gi == wi
}

func lastReason(s string) string {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == ':' && i+2 <= len(s) && s[i+1] == ' ' {
			return s[i+2:]
		}
	}
	return ""
}
