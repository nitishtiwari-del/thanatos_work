package latex2text

import (
	"fmt"

	"github.com/phfaist/pylatexenc"
)

// strictSpaces is the parsed form of the `strict_latex_spaces` option.
type strictSpaces struct {
	betweenMacroAndChars   bool
	betweenLatexConstructs bool
	afterComment           bool
	// inEquations is the raw value of the 'in-equations' key; it may itself be
	// any of the kinds that `strict_latex_spaces` accepts.
	inEquations    any
	hasInEquations bool
}

var strictSpacesPredef = map[string]strictSpaces{
	"based-on-source": {
		betweenMacroAndChars:   false,
		betweenLatexConstructs: false,
		afterComment:           false,
	},
	"macros": {
		betweenMacroAndChars:   true,
		betweenLatexConstructs: true,
		afterComment:           false,
		inEquations:            "based-on-source",
		hasInEquations:         true,
	},
	"except-in-equations": {
		betweenMacroAndChars:   true,
		betweenLatexConstructs: true,
		afterComment:           true,
		inEquations:            "based-on-source",
		hasInEquations:         true,
	},
}

// truthy implements Python's notion of truth for the values that may appear in
// a `strict_latex_spaces` dictionary.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case int:
		return x != 0
	case map[string]any:
		return len(x) > 0
	}
	return true
}

func valueErr(msg string) error {
	return &pylatexenc.BuiltinError{Class: "ValueError", Message: msg}
}

// pyRepr renders a value the way Python's repr() would, for the few kinds that
// `strict_latex_spaces` accepts.
func pyRepr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int:
		return fmt.Sprintf("%d", x)
	}
	return fmt.Sprintf("%v", v)
}

func parseStrictLatexSpaces(v any) (strictSpaces, error) {
	zero := strictSpaces{}
	switch x := v.(type) {
	case nil:
		return zero, nil
	case bool:
		if !x {
			// "False" is the actual default for non-strict latex spaces, which
			// is the "macros" preset.
			return strictSpacesPredef["macros"], nil
		}
		return strictSpaces{
			betweenMacroAndChars:   true,
			betweenLatexConstructs: true,
			afterComment:           true,
			inEquations:            true,
			hasInEquations:         true,
		}, nil
	case map[string]any:
		d := zero
		for k, val := range x {
			switch k {
			case "between-macro-and-chars":
				d.betweenMacroAndChars = truthy(val)
			case "between-latex-constructs":
				d.betweenLatexConstructs = truthy(val)
			case "after-comment":
				d.afterComment = truthy(val)
			case "in-equations":
				d.inEquations = val
				d.hasInEquations = val != nil
			}
		}
		return d, nil
	case string:
		switch x {
		case "on":
			return parseStrictLatexSpaces(true)
		case "off":
			return parseStrictLatexSpaces(false)
		}
		// Note: the original checks membership before remapping the deprecated
		// value 'default', which is not one of the presets, so 'default' is
		// rejected like any other unknown name.
		d, ok := strictSpacesPredef[x]
		if !ok {
			return zero, valueErr("invalid value for strict_latex_spaces preset: " + x)
		}
		return d, nil
	}
	return zero, valueErr("Invalid value for strict_latex_spaces: " + pyRepr(v))
}
