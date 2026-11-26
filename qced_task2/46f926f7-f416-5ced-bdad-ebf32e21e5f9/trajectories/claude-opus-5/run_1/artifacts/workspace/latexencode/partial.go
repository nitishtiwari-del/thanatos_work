package latexencode

import (
	"strings"

	"github.com/phfaist/pylatexenc/latexwalker"
)

// DefaultKeepLatexChars is the default set of characters that
// PartialLatexToLatexEncoder interprets as LaTeX rather than encoding.
const DefaultKeepLatexChars = `\${}^_`

// PartialLatexToLatexEncoder encodes a string while preserving some (fuzzily
// detected) LaTeX constructs that the input string already has, such as accent
// macros or inline math modes.
//
// Characters are encoded as per the given conversion rules, except that the
// characters in KeepLatexChars are interpreted as LaTeX and are not encoded
// further.
type PartialLatexToLatexEncoder struct {
	*UnicodeToLatexEncoder

	// KeepLatexChars are the characters that start a chunk of LaTeX to keep.
	KeepLatexChars string
}

// NewPartialLatexToLatexEncoder returns a partial encoder.  A nil
// Options.ConversionRules means the built-in defaults, which the new rule is
// prepended to.
func NewPartialLatexToLatexEncoder(keepLatexChars string, opts Options) (
	*PartialLatexToLatexEncoder, error) {

	p := &PartialLatexToLatexEncoder{KeepLatexChars: keepLatexChars}

	baseRules := opts.ConversionRules
	if baseRules == nil {
		baseRules = []ConversionRule{BuiltinRules("defaults")}
	}

	rules := make([]ConversionRule, 0, len(baseRules)+1)
	rules = append(rules, &UnicodeToLatexConversionRule{
		RuleType:                   RuleCallable,
		Callable:                   p.partialLatexEncodeStep,
		ReplacementLatexProtection: "none",
	})
	rules = append(rules, baseRules...)

	o := opts
	o.ConversionRules = rules
	enc, err := NewUnicodeToLatexEncoder(o)
	if err != nil {
		return nil, err
	}
	p.UnicodeToLatexEncoder = enc
	return p, nil
}

// partialLatexEncodeStep is the callable rule of the partial encoder: if the
// input looks like a chunk of LaTeX we want to keep, it is kept as is;
// otherwise further rules are considered.
func (p *PartialLatexToLatexEncoder) partialLatexEncodeStep(s []rune, pos int,
	enc *UnicodeToLatexEncoder) (int, string, bool, error) {

	if !strings.ContainsRune(p.KeepLatexChars, s[pos]) {
		return 0, "", false, nil
	}

	// Read a token; if it is a macro, keep the whole macro.
	opts := latexwalker.DefaultOptions()
	opts.TolerantParsing = false
	lw := latexwalker.NewLatexWalker(string(s), opts)

	tok, err := lw.GetToken(pos, nil, false, nil)
	if err != nil {
		return 0, "", false, err
	}

	tokAsLatex := tok.PreSpace + string(s[tok.Pos:tok.Pos+tok.Len])

	return tok.Pos + tok.Len - pos, tokAsLatex, true, nil
}
