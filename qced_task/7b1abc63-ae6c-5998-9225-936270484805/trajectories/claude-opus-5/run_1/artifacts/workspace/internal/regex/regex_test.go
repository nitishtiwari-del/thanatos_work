package regex_test

import (
	"strings"
	"testing"

	"github.com/ryanmab/ignored/internal/regex"
)

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern  string
		haystack string
		want     bool
	}{
		{`(?:^|[\\/])build[\\/]`, "build/artifact.bin", true},
		{`(?:^|[\\/])build[\\/]`, "src/build/file.txt", true},
		{`(?:^|[\\/])build[\\/]`, "build", false},
		{`^anchored\.txt(?:$|[\\/])`, "anchored.txt", true},
		{`^anchored\.txt(?:$|[\\/])`, "src/anchored.txt", false},
		{`(?:^|[\\/])file[^\\/]\.txt(?:$|[\\/])`, "file1.txt", true},
		{`(?:^|[\\/])file[^\\/]\.txt(?:$|[\\/])`, "file12.txt", false},
		// A class matches one byte, so a character which needs two bytes is
		// not matched by a single wildcard.
		{`(?:^|[\\/])file[^\\/]\.txt(?:$|[\\/])`, "fileé.txt", false},
		{`(?:^|[\\/])file[^\\/][^\\/]\.txt(?:$|[\\/])`, "fileé.txt", true},
		{`^a[\\/]([^\\/]+[\\/])*globbar\.txt(?:$|[\\/])`, "a/globbar.txt", true},
		{`^a[\\/]([^\\/]+[\\/])*globbar\.txt(?:$|[\\/])`, "a/b/c/globbar.txt", true},
		{`^a[\\/]([^\\/]+[\\/])*globbar\.txt(?:$|[\\/])`, "b/a/globbar.txt", false},
		{`^globdir[\\/].*(?:$|[\\/])`, "globdir/subdir/file.txt", true},
		{`^.*[\\/]globfoo\.txt(?:$|[\\/])`, "x/y/z/globfoo.txt", true},
		{`^.*[\\/]globfoo\.txt(?:$|[\\/])`, "globfoo.txt", false},
		{`(?:^|[\\/])[^\\/]+\.tmp(?:$|[\\/])`, "a.tmp", true},
		{`(?:^|[\\/])[^\\/]+\.tmp(?:$|[\\/])`, ".tmp", false},
		{`(?:^|[\\/])file[0-9]\.txt(?:$|[\\/])`, "file5.txt", true},
		{`(?:^|[\\/])file[0-9]\.txt(?:$|[\\/])`, "filex.txt", false},
		{`(?:^|[\\/])file[^a]\.txt(?:$|[\\/])`, "fileb.txt", true},
		{`(?:^|[\\/])file[^a]\.txt(?:$|[\\/])`, "filea.txt", false},
		{`(?:^|[\\/])file[!a]\.txt(?:$|[\\/])`, "file!.txt", true},
		{`(?:^|[\\/])file\*\.txt(?:$|[\\/])`, "file*.txt", true},
		{`(?:^|[\\/])file\*\.txt(?:$|[\\/])`, "filea.txt", false},
		{`(?:^|[\\/])trail[\\/] (?:$|[\\/])`, "trail/ ", true},
	}

	for _, test := range cases {
		compiled, err := regex.Compile(test.pattern)
		if err != nil {
			t.Fatalf("Compile(%q) returned an error: %v", test.pattern, err)
		}

		if got := compiled.Match([]byte(test.haystack)); got != test.want {
			t.Errorf("Compile(%q).Match(%q) = %t, want %t", test.pattern, test.haystack, got, test.want)
		}

		if got := compiled.String(); got != test.pattern {
			t.Errorf("Compile(%q).String() = %q", test.pattern, got)
		}
	}
}

func TestCompileErrors(t *testing.T) {
	cases := []struct {
		pattern string
		want    string
	}{
		{
			`(?:^|[\\/])[z-a](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[z-a](?:$|[\\/])` + "\n" +
				"                ^^^\n" +
				"error: invalid character class range, the start must be <= the end",
		},
		{
			`(?:^|[\\/])[](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[](?:$|[\\/])` + "\n" +
				"               ^^\n" +
				"error: unclosed character class",
		},
		{
			`(?:^|[\\/])[^](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[^](?:$|[\\/])` + "\n" +
				"               ^^^\n" +
				"error: unclosed character class",
		},
		{
			`(?:^|[\\/])[[:alpha:]\](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[[:alpha:]\](?:$|[\\/])` + "\n" +
				"               ^\n" +
				"error: unclosed character class",
		},
		{
			`(?:^|[\\/])[x-\d](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[x-\d](?:$|[\\/])` + "\n" +
				"                  ^^\n" +
				"error: invalid range boundary, must be a literal",
		},
		{
			`(?:^|[\\/])[\p{L}](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[\p{L}](?:$|[\\/])` + "\n" +
				"                ^^^^^\n" +
				"error: Unicode not allowed here",
		},
		{
			`(?:^|[\\/])[é](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[é](?:$|[\\/])` + "\n" +
				"                ^\n" +
				"error: Unicode not allowed here",
		},
		{
			`(?:^|[\\/])[a-é](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[a-é](?:$|[\\/])` + "\n" +
				"                  ^\n" +
				"error: Unicode not allowed here",
		},
		{
			`(?:^|[\\/])[é-z](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[é-z](?:$|[\\/])` + "\n" +
				"                ^^^\n" +
				"error: invalid character class range, the start must be <= the end",
		},
		{
			`(?:^|[\\/])[\b](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[\b](?:$|[\\/])` + "\n" +
				"                ^^\n" +
				"error: invalid escape sequence found in character class",
		},
		{
			`(?:^|[\\/])[[a](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[[a](?:$|[\\/])` + "\n" +
				"               ^\n" +
				"error: unclosed character class",
		},
		{
			`(?:^|[\\/])[]\](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[]\](?:$|[\\/])` + "\n" +
				"               ^^\n" +
				"error: unclosed character class",
		},
		{
			`(?:^|[\\/])[\0](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[\0](?:$|[\\/])` + "\n" +
				"                ^^\n" +
				"error: backreferences are not supported",
		},
		{
			`(?:^|[\\/])[\cA](?:$|[\\/])`,
			"regex parse error:\n" +
				`    (?:^|[\\/])[\cA](?:$|[\\/])` + "\n" +
				"                ^^\n" +
				"error: unrecognized escape sequence",
		},
	}

	for _, test := range cases {
		compiled, err := regex.Compile(test.pattern)
		if err == nil {
			t.Errorf("Compile(%q) = %v, want an error", test.pattern, compiled)
			continue
		}

		if got := err.Error(); got != test.want {
			t.Errorf("Compile(%q) error:\n%s\nwant:\n%s", test.pattern, got, test.want)
		}
	}
}

func TestAcceptedClasses(t *testing.T) {
	patterns := []string{
		`[a-b-c]`, `[--]`, `[&&]`, `[~~]`, `[a&&]`, `[:alpha:]`, `[\x41]`,
		`[\n]`, `[a-]`, `[-a]`, `[\s]`, `[\S]`, `[a-\x7f]`, `[a--b]`, `[\-]`,
		`[\^]`, `[a\-z]`, `[^^]`, `[\u0041]`, `[\w]`, `é`, `[[:alpha:]]`,
	}

	for _, pattern := range patterns {
		if _, err := regex.Compile(pattern); err != nil {
			t.Errorf("Compile(%q) returned an error: %v", pattern, err)
		}
	}
}

func TestSizeLimit(t *testing.T) {
	cases := []struct {
		unit  string
		times int
	}{
		// The number of repetitions at which each expression first exceeds
		// the size limit.
		{`[^\\/]`, 221},
		{`[a-b]`, 270},
		{`a`, 608},
		{`a[^\\/]`, 162},
	}

	for _, test := range cases {
		prefix, suffix := `(?:^|[\\/])`, `(?:$|[\\/])`

		if _, err := regex.Compile(prefix + strings.Repeat(test.unit, test.times-1) + suffix); err != nil {
			t.Errorf("Compile of %d x %q returned an error: %v", test.times-1, test.unit, err)
		}

		_, err := regex.Compile(prefix + strings.Repeat(test.unit, test.times) + suffix)
		if err == nil {
			t.Errorf("Compile of %d x %q did not exceed the size limit", test.times, test.unit)
			continue
		}

		want := "Compiled regex exceeds size limit of 20000 bytes."
		if got := err.Error(); got != want {
			t.Errorf("Compile of %d x %q error = %q, want %q", test.times, test.unit, got, want)
		}
	}
}
