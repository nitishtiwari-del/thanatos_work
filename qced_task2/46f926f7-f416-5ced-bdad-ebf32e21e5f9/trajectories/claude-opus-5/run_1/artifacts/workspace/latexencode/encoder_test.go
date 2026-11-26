package latexencode

import (
	"errors"
	"regexp"
	"testing"

	"github.com/phfaist/pylatexenc"
)

func encode(t *testing.T, s string, opts Options) string {
	t.Helper()
	out, err := UnicodeToLatex(s, opts)
	if err != nil {
		t.Fatalf("UnicodeToLatex(%q): %v", s, err)
	}
	return out
}

func TestUnicodeToLatexDefaults(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"À votre santé", `\` + "`" + `A votre sant\'e`},
		{"The length of samples #3 & #4 is 3μm",
			`The length of samples \#3 \& \#4 is 3\ensuremath{\mu}m`},
		{"maître", `ma{\^\i}tre`},
		{"é → α", `\'e {\textrightarrow} \ensuremath{\alpha}`},
		{"", ""},
		{"plain ascii", "plain ascii"},
	}
	for _, c := range cases {
		if got := encode(t, c.in, DefaultOptions()); got != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

func TestNonASCIIOnly(t *testing.T) {
	opts := DefaultOptions()
	opts.NonASCIIOnly = true
	got := encode(t, "#3 & café", opts)
	want := `#3 & caf\'e`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestReplacementLatexProtection(t *testing.T) {
	cases := map[string]string{
		"braces":             `{\textemdash}x`,
		"braces-all":         `{\textemdash}x`,
		"braces-almost-all":  `{\textemdash}x`,
		"braces-after-macro": `\textemdash{}x`,
		"none":               `\textemdash` + `x`,
	}
	for scheme, want := range cases {
		opts := DefaultOptions()
		opts.ReplacementLatexProtection = scheme
		if got := encode(t, "\u2014x", opts); got != want {
			t.Errorf("%s: got %q, want %q", scheme, got, want)
		}
	}
}

func TestReplacementLatexProtectionInvalid(t *testing.T) {
	opts := DefaultOptions()
	opts.ReplacementLatexProtection = "bogus"
	_, err := NewUnicodeToLatexEncoder(opts)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "ValueError" ||
		be.Message != "Invalid replacement_latex_protection: bogus" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestProtectionFunc(t *testing.T) {
	opts := DefaultOptions()
	opts.ProtectionFunc = func(repl string) string { return "[[" + repl + "]]" }
	if got, want := encode(t, "é", opts), `[[\'e]]`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnknownCharPolicies(t *testing.T) {
	cases := map[string]string{
		"keep":    "乾",
		"replace": `{\bfseries ?}`,
		"ignore":  "",
		"unihex":  `\ensuremath{\langle}\texttt{U+4E7E}\ensuremath{\rangle}`,
	}
	for policy, want := range cases {
		opts := DefaultOptions()
		opts.UnknownCharPolicy = policy
		opts.UnknownCharWarning = false
		if got := encode(t, "乾", opts); got != want {
			t.Errorf("%s: got %q, want %q", policy, got, want)
		}
	}

	opts := DefaultOptions()
	opts.UnknownCharPolicy = "fail"
	opts.UnknownCharWarning = false
	_, err := UnicodeToLatex("乾", opts)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	want := "No known latex representation for character: U+4E7E - \u2018乾\u2019"
	if be.Class != "ValueError" || be.Message != want {
		t.Errorf("unexpected error %+v", be)
	}

	opts.UnknownCharPolicy = "bogus"
	_, err = NewUnicodeToLatexEncoder(opts)
	if !errors.As(err, &be) || be.Class != "ValueError" ||
		be.Message != "Invalid unknown_char_policy: bogus" {
		t.Errorf("unexpected error %v", err)
	}
}

func TestUnknownCharFunc(t *testing.T) {
	opts := DefaultOptions()
	opts.UnknownCharFunc = func(ch rune) (string, error) {
		return "<?>", nil
	}
	if got, want := encode(t, "乾", opts), "<?>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestDictConversionRule(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{
		&UnicodeToLatexConversionRule{
			RuleType: RuleDict,
			Dict:     map[rune]string{'a': "[A]"},
		},
		BuiltinRules("defaults"),
	}
	if got, want := encode(t, "a&b", opts), `[A]\&b`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRegexConversionRule(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{
		&UnicodeToLatexConversionRule{
			RuleType: RuleRegex,
			Regexes: []RegexReplacement{
				{Regexp: regexp.MustCompile(`[A-Z]{2,}`), Repl: `{\g<0>}`},
				{Regexp: regexp.MustCompile(`\.\.\.`), Repl: `\\ldots`},
			},
		},
		BuiltinRules("defaults"),
	}
	if got, want := encode(t, "ABC and...", opts), `{ABC} and{\ldots}`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRegexConversionRuleReplFunc(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{
		&UnicodeToLatexConversionRule{
			RuleType: RuleRegex,
			Regexes: []RegexReplacement{
				{Regexp: regexp.MustCompile(`([a-z])([0-9])`),
					ReplFunc: func(groups []string) string {
						return "<" + groups[2] + "|" + groups[1] + ">"
					}},
			},
		},
		BuiltinRules("defaults"),
	}
	if got, want := encode(t, "x1", opts), "<1|x>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRegexConversionRuleBadTemplate(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{
		&UnicodeToLatexConversionRule{
			RuleType: RuleRegex,
			Regexes: []RegexReplacement{
				{Regexp: regexp.MustCompile(`[A-Z]+`), Repl: `{\1}`},
			},
		},
	}
	_, err := UnicodeToLatex("AB", opts)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "error" {
		t.Errorf("unexpected error class %q (%s)", be.Class, be.Message)
	}
}

func TestCallableConversionRule(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{
		&UnicodeToLatexConversionRule{
			RuleType: RuleCallable,
			Callable: func(s []rune, pos int, enc *UnicodeToLatexEncoder) (int, string, bool, error) {
				if s[pos] == 'Q' {
					return 1, `\mathbb{Q}`, true, nil
				}
				return 0, "", false, nil
			},
		},
		BuiltinRules("defaults"),
	}
	if got, want := encode(t, "Q&", opts), `\mathbb{Q}\&`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRuleLevelProtection(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{
		&UnicodeToLatexConversionRule{
			RuleType:                   RuleDict,
			Dict:                       map[rune]string{0x2014: `\textemdash`},
			ReplacementLatexProtection: "none",
		},
		BuiltinRules("defaults"),
	}
	if got, want := encode(t, "\u2014x", opts), `\textemdashx`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestInvalidRuleType(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{
		&UnicodeToLatexConversionRule{RuleType: RuleType(17)},
	}
	_, err := NewUnicodeToLatexEncoder(opts)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "TypeError" || be.Message != "Invalid rule type: 17" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestUnknownBuiltinRuleSet(t *testing.T) {
	_, err := GetBuiltinConversionRules("nope")
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	if be.Class != "ValueError" || be.Message != "Unknown builtin rule set: nope" {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestUnicodeXMLRules(t *testing.T) {
	opts := DefaultOptions()
	opts.ConversionRules = []ConversionRule{BuiltinRules("unicode-xml")}
	opts.UnknownCharWarning = false
	got := encode(t, "α", opts)
	if got == "α" {
		t.Errorf("the unicode-xml rules did not convert α (got %q)", got)
	}
}

func TestGetBuiltinUni2LatexDict(t *testing.T) {
	d := GetBuiltinUni2LatexDict()
	if d[0x00e9] != `\'e` {
		t.Errorf("dict[0x00e9] = %q", d[0x00e9])
	}
	// Altering the returned copy must not alter the built-in table.
	d[0x00e9] = "CHANGED"
	if GetBuiltinUni2LatexDict()[0x00e9] != `\'e` {
		t.Error("the built-in table was modified")
	}
}

func TestUtf8ToLatex(t *testing.T) {
	cases := []struct {
		brackets bool
		want     string
	}{
		{true, `{\'e} {\` + "`" + `a}`},
		{false, `\'e \` + "`" + `a`},
	}
	for _, c := range cases {
		got, err := Utf8ToLatex("é à", false, c.brackets, false, false)
		if err != nil {
			t.Fatalf("Utf8ToLatex: %v", err)
		}
		if got != c.want {
			t.Errorf("brackets=%v: got %q, want %q", c.brackets, got, c.want)
		}
	}

	got, err := Utf8ToLatex("乾", false, true, true, false)
	if err != nil {
		t.Fatalf("Utf8ToLatex: %v", err)
	}
	if got != `{\bfseries ?}` {
		t.Errorf("got %q", got)
	}

	_, err = Utf8ToLatex("乾", false, true, false, true)
	var be *pylatexenc.BuiltinError
	if !errors.As(err, &be) {
		t.Fatalf("expected a BuiltinError, got %v", err)
	}
	want := "Character cannot be encoded into LaTeX: U+4E7E - `乾'"
	if be.Class != "ValueError" || be.Message != want {
		t.Errorf("unexpected error %+v", be)
	}
}

func TestPartialLatexToLatexEncoder(t *testing.T) {
	opts := DefaultOptions()
	opts.UnknownCharWarning = false
	p, err := NewPartialLatexToLatexEncoder(DefaultKeepLatexChars, opts)
	if err != nil {
		t.Fatalf("NewPartialLatexToLatexEncoder: %v", err)
	}
	got, err := p.UnicodeToLatex(`\'e & café`)
	if err != nil {
		t.Fatalf("UnicodeToLatex: %v", err)
	}
	want := `\'e \& caf\'e`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// Characters that are not in KeepLatexChars are encoded.
	p2, err := NewPartialLatexToLatexEncoder("$", opts)
	if err != nil {
		t.Fatalf("NewPartialLatexToLatexEncoder: %v", err)
	}
	got, err = p2.UnicodeToLatex(`$x$ \& y`)
	if err != nil {
		t.Fatalf("UnicodeToLatex: %v", err)
	}
	want = `$x$ {\textbackslash}\& y`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEncoderNormalizesNFC(t *testing.T) {
	// "e" followed by a combining acute accent must encode like the composed
	// character.
	if got, want := encode(t, "e\u0301", DefaultOptions()), `\'e`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
