package main

import (
	"strings"

	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latex2text"
	"github.com/phfaist/pylatexenc/latexencode"
	"github.com/phfaist/pylatexenc/latexwalker"
)

func customTextContext(variant int) (*latexwalker.LatexContextDb, *latex2text.LatexContextDb, error) {
	lw := latexwalker.GetDefaultLatexContextDb()
	prepend := latexwalker.Placement{Prepend: true}
	if err := lw.AddContextCategory("custom",
		[]*latexwalker.MacroSpec{
			{MacroName: "mymacro", ArgsParser: sap("{")},
			{MacroName: "mytwo", ArgsParser: sap("{{")},
			{MacroName: "mynone", ArgsParser: sap("")},
		},
		[]*latexwalker.EnvironmentSpec{{EnvironmentName: "myenv", ArgsParser: sap("{")}},
		[]*latexwalker.SpecialsSpec{{SpecialsChars: "!!"}},
		prepend); err != nil {
		return nil, nil, err
	}

	var macros []*latex2text.MacroTextSpec
	var envs []*latex2text.EnvironmentTextSpec
	var specials []*latex2text.SpecialsTextSpec

	switch variant {
	case 0:
		macros = []*latex2text.MacroTextSpec{latex2text.NewMacroTextSpec("mymacro", "<%s>")}
	case 1:
		macros = []*latex2text.MacroTextSpec{
			latex2text.NewMacroTextSpec("mytwo", "%(1)s-%(2)s")}
	case 2:
		macros = []*latex2text.MacroTextSpec{
			latex2text.NewMacroTextSpec("mytwo", "%s and %s")}
	case 3:
		macros = []*latex2text.MacroTextSpec{latex2text.NewMacroTextSpec("mymacro", "%(3)s")}
	case 4:
		macros = []*latex2text.MacroTextSpec{latex2text.NewMacroTextSpec("mynone", "%s")}
	case 5:
		macros = []*latex2text.MacroTextSpec{latex2text.NewMacroTextSpec("mynone", "%")}
	case 6:
		macros = []*latex2text.MacroTextSpec{
			latex2text.NewMacroTextSpec("mynone", "100%% sure")}
	case 7:
		macros = []*latex2text.MacroTextSpec{{
			MacroName: "mymacro",
			SimplifyFunc: func(n latexwalker.Node, l2t *latex2text.LatexNodes2Text) (string, error) {
				s, err := l2t.NodeArgToText(n, 0)
				if err != nil {
					return "", err
				}
				return "F<" + s + ">", nil
			},
			Discard: true,
		}}
	case 8:
		macros = []*latex2text.MacroTextSpec{{
			MacroName: "mymacro",
			SimplifyFunc: func(n latexwalker.Node, l2t *latex2text.LatexNodes2Text) (string, error) {
				return "", nil
			},
			Discard: true,
		}}
	case 9:
		envs = []*latex2text.EnvironmentTextSpec{
			latex2text.NewEnvironmentTextSpec("myenv", "[%s]"),
			latex2text.NewEnvironmentTextSpec("mytextenv", "<%(1)s|%(body)s>"),
		}
	case 10:
		specials = []*latex2text.SpecialsTextSpec{{SpecialsChars: "!!", SimplifyRepl: "BANG"}}
	case 11:
		specials = []*latex2text.SpecialsTextSpec{{SpecialsChars: "!!"}}
	case 12:
		macros = []*latex2text.MacroTextSpec{latex2text.NewMacroTextSpec("mymacro", "%d")}
	case 13:
		macros = []*latex2text.MacroTextSpec{latex2text.NewMacroTextSpec("mymacro", "%r")}
	case 14:
		macros = []*latex2text.MacroTextSpec{{MacroName: "mymacro", Discard: false}}
	case 15:
		macros = []*latex2text.MacroTextSpec{{MacroName: "mymacro", Discard: true}}
	case 16:
		envs = []*latex2text.EnvironmentTextSpec{
			latex2text.NewEnvironmentTextSpec("myenv", "<%(1)s|%(body)s>")}
	case 17:
		macros = []*latex2text.MacroTextSpec{
			latex2text.NewMacroTextSpec("mytwo", "%(2)s/%(1)s")}
	}

	if variant == 9 || variant == 16 {
		if err := lw.AddContextCategory("custom2", nil,
			[]*latexwalker.EnvironmentSpec{
				{EnvironmentName: "mytextenv", ArgsParser: sap("{")}},
			nil, prepend); err != nil {
			return nil, nil, err
		}
	}

	l2t := latex2text.GetDefaultLatexContextDb()
	if err := l2t.AddContextCategory("custom", macros, envs, specials,
		latex2text.Placement{Prepend: true}); err != nil {
		return nil, nil, err
	}
	return lw, l2t, nil
}

func walkerOptionsWithContext(ctx *latexwalker.LatexContextDb) latexwalker.Options {
	opts := latexwalker.DefaultOptions()
	opts.LatexContext = ctx
	opts.TolerantParsing = true
	return opts
}

func pipelineReport(payload string) (string, error) {
	var out []string

	wopts := latexwalker.DefaultOptions()
	wopts.TolerantParsing = true
	w := latexwalker.NewLatexWalker(payload, wopts)
	nodelist, _, _, err := w.GetLatexNodes(0, latexwalker.NodesOptions{})
	if err != nil {
		return "", err
	}
	out = append(out, pystr.Repr(latexwalker.NodelistToLatex(nodelist)))

	l2t, err := latex2text.NewLatexNodes2Text(latex2text.DefaultOptions())
	if err != nil {
		return "", err
	}
	text, err := l2t.NodelistToText(nodelist)
	if err != nil {
		return "", err
	}
	out = append(out, pystr.Repr(text))

	enc, err := latexencode.UnicodeToLatex(text, latexencode.DefaultOptions())
	if err != nil {
		return "", err
	}
	out = append(out, pystr.Repr(enc))

	w2 := latexwalker.NewLatexWalker(enc, wopts)
	nodelist2, _, _, err := w2.GetLatexNodes(0, latexwalker.NodesOptions{})
	if err != nil {
		return "", err
	}
	l2t2, err := latex2text.NewLatexNodes2Text(latex2text.DefaultOptions())
	if err != nil {
		return "", err
	}
	text2, err := l2t2.NodelistToText(nodelist2)
	if err != nil {
		return "", err
	}
	out = append(out, pystr.Repr(text2))

	popts := latexencode.DefaultOptions()
	popts.UnknownCharWarning = false
	partial, err := latexencode.NewPartialLatexToLatexEncoder(
		latexencode.DefaultKeepLatexChars, popts)
	if err != nil {
		return "", err
	}
	penc, err := partial.UnicodeToLatex(payload)
	if err != nil {
		return "", err
	}
	out = append(out, pystr.Repr(penc))

	fopts := latex2text.DefaultOptions()
	fopts.FillText = 60
	filled, err := latex2text.LatexToText(payload, fopts, wopts)
	if err != nil {
		return "", err
	}
	out = append(out, pystr.Repr(filled))

	return strings.Join(out, "~"), nil
}
