// Package latexencode converts a unicode string to LaTeX escape sequences.
//
// For basic usage, call UnicodeToLatex directly; if you convert many strings,
// build a UnicodeToLatexEncoder once with the options you like and call its
// UnicodeToLatex method as often as necessary.
package latexencode

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pyre"
	"github.com/phfaist/pylatexenc/internal/pystr"
)

// GetBuiltinUni2LatexDict returns a copy of the default collection of known
// LaTeX escape sequences for unicode characters.  The keys are code points and
// the values the corresponding LaTeX replacement strings.
//
// The original returns a read-only view of its table; this function returns a
// fresh copy so that the built-in table cannot be altered.
func GetBuiltinUni2LatexDict() map[rune]string {
	out := make(map[rune]string, len(uni2latex))
	for k, v := range uni2latex {
		out[k] = v
	}
	return out
}

// RuleType says how a conversion rule is specified.
type RuleType int

const (
	// RuleDict is a rule given as a dictionary of code points to replacement
	// strings.
	RuleDict RuleType = 0
	// RuleRegex is a rule given as a list of regular expressions with their
	// replacements.
	RuleRegex RuleType = 1
	// RuleCallable is a rule given as a custom function.
	RuleCallable RuleType = 2
)

// RuleFunc is a custom conversion rule.  It is called with the whole input (as
// code points) and the position of the character that needs to be encoded.  If
// it can encode the character(s) at that position it returns the number of code
// points it consumed, the replacement string and true; otherwise it returns
// false so that further rules are attempted.
type RuleFunc func(s []rune, pos int, enc *UnicodeToLatexEncoder) (consumed int, repl string, ok bool, err error)

// RegexReplacement is one regular expression of a RuleRegex rule.  The regular
// expression matches at the current position, as Python's pattern.match(s, pos)
// does.  Repl is expanded with Python's `re` replacement rules; ReplFunc, when
// not nil, is used instead and receives the match's groups, the whole match
// first.
type RegexReplacement struct {
	Regexp   *regexp.Regexp
	Repl     string
	ReplFunc func(groups []string) string
}

// UnicodeToLatexConversionRule specifies how to convert unicode characters into
// LaTeX escapes.
type UnicodeToLatexConversionRule struct {
	RuleType RuleType
	// Dict is the rule itself when RuleType is RuleDict.
	Dict map[rune]string
	// Regexes is the rule itself when RuleType is RuleRegex.
	Regexes []RegexReplacement
	// Callable is the rule itself when RuleType is RuleCallable.
	Callable RuleFunc
	// ReplacementLatexProtection overrides the encoder's protection scheme for
	// this rule; the empty string means no override.
	ReplacementLatexProtection string
	// ProtectionFunc overrides the encoder's protection scheme for this rule
	// with a function; it is used instead of ReplacementLatexProtection when it
	// is not nil.
	ProtectionFunc func(repl string) string
}

func (*UnicodeToLatexConversionRule) isConversionRule() {}

// ConversionRule is either the name of a built-in rule set (BuiltinRules) or a
// *UnicodeToLatexConversionRule.
type ConversionRule interface {
	isConversionRule()
}

// BuiltinRules is the name of a built-in set of conversion rules, as accepted by
// GetBuiltinConversionRules.
type BuiltinRules string

func (BuiltinRules) isConversionRule() {}

// GetBuiltinConversionRules returns a built-in set of conversion rules.
//
// The name is either "defaults", the default custom-curated list of unicode
// characters to LaTeX escapes, or "unicode-xml", the rules derived from the
// unicode.xml file maintained at https://www.w3.org/TR/xml-entity-names/#source
// by David Carlisle.
func GetBuiltinConversionRules(name string) ([]*UnicodeToLatexConversionRule, error) {
	switch name {
	case "defaults":
		return []*UnicodeToLatexConversionRule{
			{RuleType: RuleDict, Dict: uni2latex},
		}, nil
	case "unicode-xml":
		return []*UnicodeToLatexConversionRule{
			{RuleType: RuleDict, Dict: uni2latexXML},
		}, nil
	}
	return nil, valueErr("Unknown builtin rule set: " + name)
}

func valueErr(msg string) error {
	return &pylatexenc.BuiltinError{Class: "ValueError", Message: msg}
}

func typeErr(msg string) error {
	return &pylatexenc.BuiltinError{Class: "TypeError", Message: msg}
}

// Options holds the keyword arguments of the original's UnicodeToLatexEncoder
// constructor.
type Options struct {
	// NonASCIIOnly leaves ASCII characters alone instead of also converting the
	// ones that have a special LaTeX meaning.
	NonASCIIOnly bool
	// ConversionRules are applied in order at each position of the string until
	// a replacement is found.  A nil value means the built-in defaults.
	ConversionRules []ConversionRule
	// ReplacementLatexProtection is one of "braces", "braces-all",
	// "braces-almost-all", "braces-after-macro" or "none".  The empty string
	// means the default, "braces".
	ReplacementLatexProtection string
	// ProtectionFunc is used instead of ReplacementLatexProtection when it is
	// not nil.
	ProtectionFunc func(repl string) string
	// UnknownCharPolicy is one of "keep", "replace", "ignore", "fail" or
	// "unihex".  The empty string means the default, "keep".
	UnknownCharPolicy string
	// UnknownCharFunc is used instead of UnknownCharPolicy when it is not nil.
	UnknownCharFunc func(ch rune) (string, error)
	// UnknownCharWarning asks the original to log a warning for every character
	// it cannot encode.  This port produces no log output, so the field only
	// records the setting.
	UnknownCharWarning bool
}

// DefaultOptions returns the original's default options.
func DefaultOptions() Options {
	return Options{
		ConversionRules:            []ConversionRule{BuiltinRules("defaults")},
		ReplacementLatexProtection: "braces",
		UnknownCharPolicy:          "keep",
		UnknownCharWarning:         true,
	}
}

type protectFunc func(repl string) string

type compiledRule struct {
	rule *UnicodeToLatexConversionRule
}

// UnicodeToLatexEncoder encodes a string with unicode characters into a LaTeX
// snippet.
//
// The options are read once, by the constructor, and must not be modified
// afterwards.
type UnicodeToLatexEncoder struct {
	Options

	compiledRules  []compiledRule
	doUnknownChar  func(ch rune) (string, error)
	applyProtectFn protectFunc
}

// NewUnicodeToLatexEncoder returns an encoder for the given options.
func NewUnicodeToLatexEncoder(opts Options) (*UnicodeToLatexEncoder, error) {
	e := &UnicodeToLatexEncoder{Options: opts}

	rules := opts.ConversionRules
	if rules == nil {
		rules = []ConversionRule{BuiltinRules("defaults")}
	}

	var expanded []*UnicodeToLatexConversionRule
	for _, r := range rules {
		switch v := r.(type) {
		case BuiltinRules:
			builtin, err := GetBuiltinConversionRules(string(v))
			if err != nil {
				return nil, err
			}
			expanded = append(expanded, builtin...)
		case *UnicodeToLatexConversionRule:
			expanded = append(expanded, v)
		default:
			return nil, typeErr("Invalid conversion rule")
		}
	}

	for _, rule := range expanded {
		switch rule.RuleType {
		case RuleDict, RuleRegex, RuleCallable:
		default:
			return nil, typeErr("Invalid rule type: " + strconv.Itoa(int(rule.RuleType)))
		}
		e.compiledRules = append(e.compiledRules, compiledRule{rule: rule})
	}

	if opts.UnknownCharFunc != nil {
		e.doUnknownChar = opts.UnknownCharFunc
	} else {
		policy := opts.UnknownCharPolicy
		if policy == "" {
			policy = "keep"
		}
		fn, err := unknownCharByName(policy)
		if err != nil {
			return nil, err
		}
		e.doUnknownChar = fn
	}

	if opts.ProtectionFunc != nil {
		e.applyProtectFn = opts.ProtectionFunc
	} else {
		name := opts.ReplacementLatexProtection
		if name == "" {
			name = "braces"
		}
		fn, err := protectionByName(name)
		if err != nil {
			return nil, err
		}
		e.applyProtectFn = fn
	}

	return e, nil
}

func protectionByName(name string) (protectFunc, error) {
	switch name {
	case "none":
		return func(repl string) string { return repl }, nil
	case "braces":
		return applyProtectionBraces, nil
	case "braces-almost-all":
		return applyProtectionBracesAlmostAll, nil
	case "braces-all":
		return applyProtectionBracesAll, nil
	case "braces-after-macro":
		return applyProtectionBracesAfterMacro, nil
	}
	return nil, valueErr("Invalid replacement_latex_protection: " + name)
}

func applyProtectionBraces(repl string) string {
	k := strings.LastIndex(repl, "\\")
	if k >= 0 && pystr.IsAlphaStr(repl[k+1:]) {
		// Dangling named macro: apply protection.
		return "{" + repl + "}"
	}
	return repl
}

func applyProtectionBracesAlmostAll(repl string) string {
	if strings.HasPrefix(repl, "\\") {
		return "{" + repl + "}"
	}
	return repl
}

func applyProtectionBracesAll(repl string) string {
	return "{" + repl + "}"
}

func applyProtectionBracesAfterMacro(repl string) string {
	k := strings.LastIndex(repl, "\\")
	if k >= 0 && pystr.IsAlphaStr(repl[k+1:]) {
		// Dangling named macro: apply protection.
		return repl + "{}"
	}
	return repl
}

func unknownCharByName(name string) (func(ch rune) (string, error), error) {
	switch name {
	case "keep":
		return func(ch rune) (string, error) { return string(ch), nil }, nil
	case "replace":
		return func(ch rune) (string, error) { return `{\bfseries ?}`, nil }, nil
	case "ignore":
		return func(ch rune) (string, error) { return "", nil }, nil
	case "fail":
		return func(ch rune) (string, error) {
			return "", valueErr("No known latex representation for character: U+" +
				hex4(ch) + " - \u2018" + string(ch) + "\u2019")
		}, nil
	case "unihex":
		return func(ch rune) (string, error) {
			return `\ensuremath{\langle}\texttt{U+` + hex4(ch) + `}\ensuremath{\rangle}`, nil
		}, nil
	}
	return nil, valueErr("Invalid unknown_char_policy: " + name)
}

func hex4(r rune) string {
	h := strings.ToUpper(strconv.FormatInt(int64(r), 16))
	for len(h) < 4 {
		h = "0" + h
	}
	return h
}

// encState carries the position and the output of one encoding run.  Byte
// offsets are kept alongside the code points so that regular expressions can be
// matched at the current position.
type encState struct {
	s       string
	runes   []rune
	byteOff []int
	pos     int
	out     strings.Builder
}

func newEncState(s string) *encState {
	runes := []rune(s)
	byteOff := make([]int, len(runes)+1)
	i := 0
	for j, r := range runes {
		byteOff[j] = i
		i += len(string(r))
	}
	byteOff[len(runes)] = len(s)
	return &encState{s: s, runes: runes, byteOff: byteOff}
}

// UnicodeToLatex converts the unicode characters of s into LaTeX escape
// sequences, according to the rules and options given to the constructor.
func (e *UnicodeToLatexEncoder) UnicodeToLatex(s string) (string, error) {
	p := newEncState(pystr.NFC(s))

	for p.pos < len(p.runes) {
		if e.NonASCIIOnly && p.runes[p.pos] < 127 {
			// Skip; we only want to convert non-ascii chars.
			p.out.WriteRune(p.runes[p.pos])
			p.pos++
			continue
		}

		applied := false
		for _, cr := range e.compiledRules {
			ok, err := e.applyRule(cr, p)
			if err != nil {
				return "", err
			}
			if ok {
				applied = true
				break
			}
		}
		if applied {
			continue
		}

		ch := p.runes[p.pos]
		if (ch >= 32 && ch <= 127) || ch == '\n' || ch == '\r' || ch == '\t' {
			p.out.WriteRune(ch)
			p.pos++
			continue
		}
		repl, err := e.doUnknownChar(ch)
		if err != nil {
			return "", err
		}
		p.out.WriteString(repl)
		p.pos++
	}

	return p.out.String(), nil
}

func (e *UnicodeToLatexEncoder) applyRule(cr compiledRule, p *encState) (bool, error) {
	switch cr.rule.RuleType {
	case RuleDict:
		if repl, ok := cr.rule.Dict[p.runes[p.pos]]; ok {
			return true, e.applyReplacement(p, repl, 1, cr)
		}
		return false, nil

	case RuleRegex:
		for _, rr := range cr.rule.Regexes {
			if rr.Regexp == nil {
				continue
			}
			loc := rr.Regexp.FindStringSubmatchIndex(p.s[p.byteOff[p.pos]:])
			if loc == nil || loc[0] != 0 {
				continue
			}
			base := p.byteOff[p.pos]
			groups, present := matchGroups(p.s, base, loc)
			var replstr string
			if rr.ReplFunc != nil {
				replstr = rr.ReplFunc(groups)
			} else {
				items, err := pyre.ParseTemplate(rr.Repl, rr.Regexp.NumSubexp(),
					groupIndex(rr.Regexp))
				if err != nil {
					return false, err
				}
				s, err := pyre.Expand(items, groups, present)
				if err != nil {
					return false, err
				}
				replstr = s
			}
			consumed := pystr.RuneLen(p.s[base : base+loc[1]])
			return true, e.applyReplacement(p, replstr, consumed, cr)
		}
		return false, nil

	case RuleCallable:
		if cr.rule.Callable == nil {
			return false, nil
		}
		consumed, repl, ok, err := cr.rule.Callable(p.runes, p.pos, e)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, nil
		}
		return true, e.applyReplacement(p, repl, consumed, cr)
	}
	return false, nil
}

func matchGroups(s string, base int, loc []int) ([]string, []bool) {
	n := len(loc) / 2
	groups := make([]string, n)
	present := make([]bool, n)
	for i := 0; i < n; i++ {
		if loc[2*i] < 0 {
			continue
		}
		groups[i] = s[base+loc[2*i] : base+loc[2*i+1]]
		present[i] = true
	}
	return groups, present
}

func groupIndex(re *regexp.Regexp) map[string]int {
	idx := map[string]int{}
	for i, name := range re.SubexpNames() {
		if name != "" {
			idx[name] = i
		}
	}
	return idx
}

// applyReplacement appends a replacement to the output, after applying the
// protection scheme.  Like the original, a rule's own protection scheme is
// resolved here rather than in the constructor, so that an invalid scheme name
// is only reported when the rule actually matches.
func (e *UnicodeToLatexEncoder) applyReplacement(p *encState, repl string, numchars int,
	cr compiledRule) error {

	protect := e.applyProtectFn
	if cr.rule.ProtectionFunc != nil {
		protect = cr.rule.ProtectionFunc
	} else if cr.rule.ReplacementLatexProtection != "" {
		fn, err := protectionByName(cr.rule.ReplacementLatexProtection)
		if err != nil {
			return err
		}
		protect = fn
	}
	p.out.WriteString(protect(repl))
	p.pos += numchars
	return nil
}

// UnicodeToLatex builds an encoder with the given options and converts s.
func UnicodeToLatex(s string, opts Options) (string, error) {
	e, err := NewUnicodeToLatexEncoder(opts)
	if err != nil {
		return "", err
	}
	return e.UnicodeToLatex(s)
}

// Utf8ToLatex encodes a unicode string to a LaTeX snippet, reproducing the
// pylatexenc 1.x function of the same name.
//
// If nonASCIIOnly is true, ordinary ASCII characters such as '#', '{' or '}'
// are not escaped.  If brackets is true, LaTeX macros are enclosed in braces.
// If substituteBadChars is true, a character with no known LaTeX escape is
// replaced by a question mark in boldface; if failBadChars is true, such a
// character is an error instead.
func Utf8ToLatex(s string, nonASCIIOnly, brackets, substituteBadChars,
	failBadChars bool) (string, error) {

	s = pystr.NFC(s)
	if s == "" {
		return "", nil
	}

	var b strings.Builder
	for _, ch := range s {
		if nonASCIIOnly && ch < 127 {
			b.WriteRune(ch)
			continue
		}
		if lch, ok := uni2latex[ch]; ok {
			// Add braces if needed, i.e. if we have a substituting macro.
			if brackets && strings.HasPrefix(lch, "\\") {
				b.WriteString("{" + lch + "}")
			} else {
				b.WriteString(lch)
			}
			continue
		}
		if (ch >= 32 && ch <= 127) || ch == '\n' || ch == '\r' || ch == '\t' {
			b.WriteRune(ch)
			continue
		}
		if failBadChars {
			return "", valueErr("Character cannot be encoded into LaTeX: U+" +
				hex4(ch) + " - `" + string(ch) + "'")
		}
		if substituteBadChars {
			b.WriteString(`{\bfseries ?}`)
		} else {
			b.WriteRune(ch)
		}
	}
	return b.String(), nil
}
