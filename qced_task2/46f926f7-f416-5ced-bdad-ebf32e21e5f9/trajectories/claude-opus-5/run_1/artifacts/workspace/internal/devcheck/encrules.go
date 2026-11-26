package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latexencode"
)

var acronymRe = regexp.MustCompile(`[A-Z]{2,}`)

func callableRule(s []rune, pos int, enc *latexencode.UnicodeToLatexEncoder) (
	int, string, bool, error) {
	rest := string(s[pos:])
	if loc := acronymRe.FindStringIndex(rest); loc != nil && loc[0] == 0 {
		m := rest[:loc[1]]
		return pystr.RuneLen(m), "{" + m + "}", true, nil
	}
	if strings.HasPrefix(rest, "...") {
		return 3, `\ldots`, true, nil
	}
	return 0, "", false, nil
}

func callableRuleEnc(s []rune, pos int, enc *latexencode.UnicodeToLatexEncoder) (
	int, string, bool, error) {
	if s[pos] == 'Z' {
		v := "False"
		if enc.NonASCIIOnly {
			v = "True"
		}
		return 1, "[" + v + "]", true, nil
	}
	return 0, "", false, nil
}

func encRuleOptions(variant int) latexencode.Options {
	opts := latexencode.DefaultOptions()
	opts.UnknownCharWarning = false
	rule := func(rs ...*latexencode.UnicodeToLatexConversionRule) []latexencode.ConversionRule {
		out := make([]latexencode.ConversionRule, 0, len(rs)+1)
		for _, r := range rs {
			out = append(out, r)
		}
		return out
	}
	withDefaults := func(rs ...*latexencode.UnicodeToLatexConversionRule) []latexencode.ConversionRule {
		return append(rule(rs...), latexencode.BuiltinRules("defaults"))
	}

	switch variant {
	case 0:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleDict,
			Dict:     map[rune]string{'a': "[A]", 0x00e9: `\'e`, '&': `\&`},
		})
	case 1:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleRegex,
			Regexes: []latexencode.RegexReplacement{
				{Regexp: regexp.MustCompile(`[A-Z]{2,}`), Repl: `{\g<0>}`},
				{Regexp: regexp.MustCompile(`\.\.\.`), Repl: `\\ldots`},
			},
		})
	case 2:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleCallable,
			Callable: callableRule,
		})
	case 3:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleRegex,
			Regexes: []latexencode.RegexReplacement{
				{Regexp: regexp.MustCompile(`([a-z])([0-9])`),
					ReplFunc: func(groups []string) string {
						return "<" + groups[2] + "|" + groups[1] + ">"
					}},
			},
		})
	case 4:
		opts.ConversionRules = withDefaults(
			&latexencode.UnicodeToLatexConversionRule{
				RuleType:                   latexencode.RuleDict,
				Dict:                       map[rune]string{0x00e9: `\'e`},
				ReplacementLatexProtection: "none",
			},
			&latexencode.UnicodeToLatexConversionRule{
				RuleType:                   latexencode.RuleDict,
				Dict:                       map[rune]string{0x00e0: "\\`a"},
				ReplacementLatexProtection: "braces-all",
			})
	case 5:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType:                   latexencode.RuleDict,
			Dict:                       map[rune]string{0x00e9: `\'e`},
			ReplacementLatexProtection: "bogus",
		})
	case 6:
		opts.ConversionRules = []latexencode.ConversionRule{}
	case 7:
		opts.ConversionRules = rule(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleDict,
			Dict:     map[rune]string{'x': "XX"},
		})
	case 8:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleRegex,
			Regexes: []latexencode.RegexReplacement{
				{Regexp: regexp.MustCompile(`(?P<first>[a-z])-(?P<second>[a-z])`),
					Repl: `\g<second>\g<first>\n\t`},
			},
		})
	case 9:
		opts.ConversionRules = []latexencode.ConversionRule{latexencode.BuiltinRules("nope")}
	case 10:
		opts.ConversionRules = rule(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleType(17),
			Dict:     map[rune]string{},
		})
	case 11:
		opts.UnknownCharFunc = func(ch rune) (string, error) {
			return "<" + strings.ToUpper(padHex(ch)) + ">", nil
		}
	case 12:
		opts.ProtectionFunc = func(repl string) string { return "[[" + repl + "]]" }
	case 13:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleCallable,
			Callable: callableRuleEnc,
		})
	case 14:
		opts.UnknownCharPolicy = "bogus"
	case 15:
		opts.ReplacementLatexProtection = "bogus"
	case 16:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleRegex,
			Regexes: []latexencode.RegexReplacement{
				{Regexp: regexp.MustCompile(`[A-Z]+`), Repl: `{\1}`},
			},
		})
	case 17:
		opts.ConversionRules = withDefaults(&latexencode.UnicodeToLatexConversionRule{
			RuleType: latexencode.RuleRegex,
			Regexes: []latexencode.RegexReplacement{
				{Regexp: regexp.MustCompile(`[A-Z]+`), Repl: `\q`},
			},
		})
	}
	return opts
}

func padHex(r rune) string {
	h := strconv.FormatInt(int64(r), 16)
	for len(h) < 4 {
		h = "0" + h
	}
	return h
}
