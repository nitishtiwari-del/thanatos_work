package main

import (
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latexwalker"
)

func sap(argspec string) latexwalker.ArgsParser {
	p, err := latexwalker.NewMacroStandardArgsParser(argspec, false, nil)
	if err != nil {
		panic(err)
	}
	return p
}

func sapFull(argspec string, noSpace bool, amm []latexwalker.ArgMathMode) latexwalker.ArgsParser {
	p, err := latexwalker.NewMacroStandardArgsParser(argspec, noSpace, amm)
	if err != nil {
		panic(err)
	}
	return p
}

func customContext(variant int) (*latexwalker.LatexContextDb, error) {
	db := latexwalker.GetDefaultLatexContextDb()
	prepend := latexwalker.Placement{Prepend: true}
	var err error
	switch variant {
	case 0:
		err = db.AddContextCategory("custom", []*latexwalker.MacroSpec{
			{MacroName: "mymacro", ArgsParser: sap("*[{[{")},
		}, nil, nil, prepend)
	case 1:
		err = db.AddContextCategory("custom", []*latexwalker.MacroSpec{
			{MacroName: "mymacro", ArgsParser: sapFull("[{", true, nil)},
		}, nil, nil, prepend)
	case 2:
		err = db.AddContextCategory("custom", []*latexwalker.MacroSpec{
			{MacroName: "mymacro", ArgsParser: sapFull("{{", false,
				[]latexwalker.ArgMathMode{latexwalker.MathModeOn, latexwalker.MathModeOff})},
			{MacroName: "inmath", ArgsParser: sapFull("{", false,
				[]latexwalker.ArgMathMode{latexwalker.MathModeOn})},
			{MacroName: "intext", ArgsParser: sapFull("{", false,
				[]latexwalker.ArgMathMode{latexwalker.MathModeOff})},
			{MacroName: "inherit", ArgsParser: sapFull("{", false,
				[]latexwalker.ArgMathMode{latexwalker.MathModeInherit})},
		}, nil, nil, prepend)
	case 3:
		err = db.AddContextCategory("custom",
			[]*latexwalker.MacroSpec{
				{MacroName: "myverb",
					ArgsParser: &latexwalker.VerbatimArgsParser{VerbatimArgType: "verb-macro"}},
			},
			[]*latexwalker.EnvironmentSpec{
				{EnvironmentName: "myverbatim",
					ArgsParser: &latexwalker.VerbatimArgsParser{
						VerbatimArgType: "verbatim-environment"}},
			}, nil, prepend)
	case 4:
		err = db.AddContextCategory("custom", nil, nil, []*latexwalker.SpecialsSpec{
			{SpecialsChars: "!!", ArgsParser: sap("{")},
			{SpecialsChars: "@", ArgsParser: nil},
			{SpecialsChars: "@@", ArgsParser: sap("[{")},
		}, prepend)
	case 5:
		err = db.AddContextCategory("custom", nil, []*latexwalker.EnvironmentSpec{
			{EnvironmentName: "myenv", ArgsParser: sap("[{{"), IsMathMode: true},
			{EnvironmentName: "mytextenv", ArgsParser: sap("{"), IsMathMode: false},
		}, nil, prepend)
	case 6:
		db.SetUnknownMacroSpec(&latexwalker.MacroSpec{MacroName: "", ArgsParser: sap("{")})
		db.SetUnknownEnvironmentSpec(&latexwalker.EnvironmentSpec{
			EnvironmentName: "", ArgsParser: sap("[")})
		db.SetUnknownSpecialsSpec(&latexwalker.SpecialsSpec{
			SpecialsChars: "", ArgsParser: sap("{")})
	case 7:
		db = db.FilterContext([]string{"latex-base"}, nil, nil)
	case 8:
		db = db.FilterContext(nil, []string{"nonascii-specials"}, nil)
	case 9:
		db = db.FilterContext(nil, nil, []string{"macros"})
	case 10:
		err = db.AddContextCategory("custom", []*latexwalker.MacroSpec{
			{MacroName: "mymacro", ArgsParser: sap("{{{")},
		}, nil, nil, latexwalker.Placement{InsertAfter: "latex-base"})
	case 11:
		err = db.AddContextCategory("custom", []*latexwalker.MacroSpec{
			{MacroName: "textbf", ArgsParser: sap("{{")},
		}, nil, nil, latexwalker.Placement{InsertBefore: "latex-base"})
	}
	if err != nil {
		return nil, err
	}
	return db, nil
}

func ctxReport(variant int) (string, error) {
	var out []string
	db := latexwalker.NewLatexContextDb()
	if err := db.AddContextCategory("a",
		[]*latexwalker.MacroSpec{
			{MacroName: "m1", ArgsParser: sap("{")},
			{MacroName: "m2", ArgsParser: sap("[")},
		},
		[]*latexwalker.EnvironmentSpec{{EnvironmentName: "e1", ArgsParser: sap("{")}},
		[]*latexwalker.SpecialsSpec{latexwalker.StdSpecials("&")},
		latexwalker.Placement{}); err != nil {
		return "", err
	}
	if err := db.AddContextCategory("b",
		[]*latexwalker.MacroSpec{
			{MacroName: "m2", ArgsParser: sap("{{")},
			{MacroName: "m3", ArgsParser: sap("")},
		}, nil,
		[]*latexwalker.SpecialsSpec{latexwalker.StdSpecials("&&"),
			latexwalker.StdSpecials("~")},
		latexwalker.Placement{}); err != nil {
		return "", err
	}

	m4 := []*latexwalker.MacroSpec{{MacroName: "m4", ArgsParser: sap("")}}
	var err error
	switch variant {
	case 0:
		err = db.AddContextCategory("c", m4, nil, nil, latexwalker.Placement{})
	case 1:
		err = db.AddContextCategory("c", m4, nil, nil, latexwalker.Placement{Prepend: true})
	case 2:
		err = db.AddContextCategory("c", m4, nil, nil,
			latexwalker.Placement{InsertBefore: "b"})
	case 3:
		err = db.AddContextCategory("c", m4, nil, nil,
			latexwalker.Placement{InsertAfter: "a"})
	case 4:
		err = db.AddContextCategory("c", m4, nil, nil,
			latexwalker.Placement{InsertBefore: "nope"})
	case 5:
		err = db.AddContextCategory("c", m4, nil, nil,
			latexwalker.Placement{InsertAfter: "nope"})
	case 6:
		out = append(out, pystr.ReprStrList(db.Categories()))
		err = db.AddContextCategory("a", nil, nil, nil, latexwalker.Placement{})
	case 7:
		err = db.AddContextCategory("c", nil, nil, nil,
			latexwalker.Placement{Prepend: true, InsertAfter: "a"})
	case 8:
		var specs []*latexwalker.MacroSpec
		specs, err = db.IterMacroSpecs([]string{"nope"})
		if err == nil {
			out = append(out, reprSpecList(specs))
		}
	case 9:
		var specs []*latexwalker.EnvironmentSpec
		specs, err = db.IterEnvironmentSpecs([]string{"nope"})
		if err == nil {
			out = append(out, reprSpecList(specs))
		}
	case 10:
		var specs []*latexwalker.SpecialsSpec
		specs, err = db.IterSpecialsSpecs([]string{"nope"})
		if err == nil {
			out = append(out, reprSpecList(specs))
		}
	case 11:
		var specs []*latexwalker.MacroSpec
		specs, err = db.IterMacroSpecs([]string{"b", "a"})
		if err == nil {
			out = append(out, reprSpecList(specs))
		}
	}
	if err != nil {
		return "", err
	}

	out = append(out, strings.Join(db.Categories(), ","))
	macros, err := db.IterMacroSpecs(nil)
	if err != nil {
		return "", err
	}
	out = append(out, joinSpecs(macros))
	envs, err := db.IterEnvironmentSpecs(nil)
	if err != nil {
		return "", err
	}
	out = append(out, joinSpecs(envs))
	specials, err := db.IterSpecialsSpecs(nil)
	if err != nil {
		return "", err
	}
	out = append(out, joinSpecs(specials))

	for _, name := range []string{"m1", "m2", "m3", "m4", "nope"} {
		out = append(out, name+"="+optSpec(db.GetMacroSpec(name)))
	}
	for _, name := range []string{"e1", "nope"} {
		out = append(out, name+"="+optSpec(db.GetEnvironmentSpec(name)))
	}
	for _, name := range []string{"&", "&&", "~", "nope"} {
		out = append(out, name+"="+optSpec(db.GetSpecialsSpec(name)))
	}
	type tcase struct {
		s   string
		pos int
	}
	for _, tc := range []tcase{{"a&b", 1}, {"a&&b", 1}, {"~x", 0}, {"x", 0}, {"", 0}, {"a", 5}} {
		out = append(out, "test("+pystr.Repr(tc.s)+","+strconv.Itoa(tc.pos)+")="+
			optSpec(db.TestForSpecials(tc.s, tc.pos)))
	}
	return strings.Join(out, "~"), nil
}

type stringer interface{ String() string }

func optSpec[T stringer](s T) string {
	var zero T
	if any(s) == any(zero) {
		return "None"
	}
	return s.String()
}

func joinSpecs[T stringer](specs []T) string {
	parts := make([]string, len(specs))
	for i, s := range specs {
		parts[i] = s.String()
	}
	return strings.Join(parts, "|")
}

func reprSpecList[T stringer](specs []T) string {
	parts := make([]string, len(specs))
	for i, s := range specs {
		parts[i] = pystr.Repr(s.String())
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
