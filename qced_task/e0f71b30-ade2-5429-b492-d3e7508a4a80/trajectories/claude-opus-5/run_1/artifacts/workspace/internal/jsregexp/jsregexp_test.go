package jsregexp

import (
	"fmt"
	"strings"
	"testing"
)

func TestMatches(t *testing.T) {
	cases := []struct {
		pattern  string
		flags    string
		input    string
		start    int
		expected string // "start:end:text:groups" or "" for no match
	}{
		{"ab", "", "xxabyy", 0, "2:4:ab:"},
		{"ab", "", "xxabyy", 3, ""},
		{"a(b+)", "", "ababbabbcc", 0, "0:2:ab:b"},
		{"a(b+)", "", "ababbabbcc", 2, "2:5:abb:bb"},
		{"a(b+)", "i", "Ababbabbcc", 0, "0:2:Ab:b"},
		{"^b", "", "a\nb", 0, ""},
		{"^b", "m", "a\nb", 0, "2:3:b:"},
		{".", "", "\na", 0, "1:2:a:"},
		{".", "s", "\na", 0, "0:1:\n:"},
		{"a*", "", "bbb", 0, "0:0::"},
		{"[a-c]+", "", "xxabcxx", 0, "2:5:abc:"},
		{"[^a-c]+", "", "abcxyz", 0, "3:6:xyz:"},
		{`\d{2,3}`, "", "a1234", 0, "1:4:123:"},
		{`\d{2,3}?`, "", "a1234", 0, "1:3:12:"},
		{`(a|b)+`, "", "xabba", 0, "1:5:abba:a"},
		{`(ab)\1`, "", "xabab", 0, "1:5:abab:ab"},
		{`foo(?=bar)`, "", "foobar", 0, "0:3:foo:"},
		{`foo(?!bar)`, "", "foobar", 0, ""},
		{`foo(?!bar)`, "", "foobaz", 0, "0:3:foo:"},
		{`(?<=the )\w+`, "", "the cat", 0, "4:7:cat:"},
		{`(?<!the )cat`, "", "the cat", 0, ""},
		{`(?:ab)(c)`, "", "abc", 0, "0:3:abc:c"},
		{`(?<word>\w+)`, "", " abc", 0, "1:4:abc:abc"},
		{`a\.b`, "", "axb a.b", 0, "4:7:a.b:"},
		{`\$\d+`, "", "cost: $42", 0, "6:9:$42:"},
		{`x`, "", "", 0, ""},
		{`^$`, "", "", 0, "0:0::"},
		{`(a)(b)?`, "", "ac", 0, "0:1:a:a,"},
		{`\u0041`, "", "xAy", 0, "1:2:A:"},
		{`\x41`, "", "xAy", 0, "1:2:A:"},
		{`[\t]`, "", "a\tb", 0, "1:2:\t:"},
		{`😀`, "", "a😀", 0, "1:3:😀:"},
		// a surrogate pair counts as two code units, and half of one is
		// held as the three byte encoding of the surrogate
		{`.`, "", "😀", 0, "0:1:\xed\xa0\xbd:"},
	}
	for _, testcase := range cases {
		name := testcase.pattern + "/" + testcase.flags + " on " + testcase.input
		t.Run(name, func(t *testing.T) {
			re, err := Compile(testcase.pattern, testcase.flags)
			if err != nil {
				t.Fatalf("cannot compile %q: %v", testcase.pattern, err)
			}
			match := re.Exec(testcase.input, testcase.start)
			if testcase.expected == "" {
				if match != nil {
					t.Fatalf("expected no match, got %+v", match)
				}
				return
			}
			if match == nil {
				t.Fatalf("expected the match %q, got none", testcase.expected)
			}
			var groups []string
			for _, group := range match.Groups {
				text, _ := group.(string)
				groups = append(groups, text)
			}
			got := fmt.Sprintf("%d:%d:%s:%s", match.Start, match.End, match.Text, strings.Join(groups, ","))
			if got != testcase.expected {
				t.Errorf("expected %q, got %q", testcase.expected, got)
			}
		})
	}
}

func TestUnmatchedGroupIsNil(t *testing.T) {
	re, err := Compile(`(a)|(b)`, "")
	if err != nil {
		t.Fatal(err)
	}
	match := re.Exec("b", 0)
	if match == nil || len(match.Groups) != 2 {
		t.Fatalf("expected two groups, got %+v", match)
	}
	if match.Groups[0] != nil {
		t.Errorf("expected the first group not to take part, got %v", match.Groups[0])
	}
	if match.Groups[1] != "b" {
		t.Errorf("expected the second group to be b, got %v", match.Groups[1])
	}
}

func TestInvalidPatterns(t *testing.T) {
	for _, pattern := range []string{"(", "[a", "a{2,1}", "*a", `\k<missing>`} {
		if _, err := Compile(pattern, ""); err == nil {
			t.Errorf("expected %q to be rejected", pattern)
		}
	}
}

func TestInvalidFlag(t *testing.T) {
	if _, err := Compile("a", "q"); err == nil {
		t.Error("expected an invalid flag to be rejected")
	}
}
