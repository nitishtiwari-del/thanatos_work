package main

import (
	"strings"

	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latex2text"
	"github.com/phfaist/pylatexenc/latexwalker"
)

func decodeStrictSpaces(spec string) any {
	switch spec {
	case "":
		return false
	case "none":
		return nil
	case "true":
		return true
	case "false":
		return false
	}
	if strings.HasPrefix(spec, "d:") {
		d := map[string]any{}
		for _, item := range strings.Split(spec[2:], ",") {
			if item == "" {
				continue
			}
			kv := strings.SplitN(item, "=", 2)
			switch kv[1] {
			case "true":
				d[kv[0]] = true
			case "false":
				d[kv[0]] = false
			case "none":
				d[kv[0]] = nil
			default:
				d[kv[0]] = kv[1]
			}
		}
		return d
	}
	return spec
}

func renderRepl(repl string, fn latex2text.ReplFunc) string {
	if fn != nil {
		return "<func>"
	}
	if repl == "" {
		return "<none>"
	}
	return pystr.Repr(repl)
}

func boolRepr(b bool) string {
	if b {
		return "True"
	}
	return "False"
}

func handleL2T(cmd string, fields []string, payload string) (string, error) {
	switch cmd {
	case "l2t":
		opts := latex2text.DefaultOptions()
		opts.MathMode = fields[1]
		opts.KeepComments = fields[2] == "1"
		opts.StrictLatexSpaces = decodeStrictSpaces(fields[3])
		opts.KeepBracedGroups = fields[4] == "1"
		opts.KeepBracedGroupsMinlen = atoi(fields[5])
		opts.FillText = atoi(fields[6])
		l2t, err := latex2text.NewLatexNodes2Text(opts)
		if err != nil {
			return "", err
		}
		wopts := latexwalker.DefaultOptions()
		wopts.TolerantParsing = fields[0] == "1"
		s, err := l2t.LatexToText(payload, wopts)
		if err != nil {
			return "", err
		}
		return pystr.Repr(s), nil

	case "l2tspecs":
		db := latex2text.GetDefaultLatexContextDb()
		out := []string{strings.Join(db.Categories(), ",")}
		macros, err := db.IterMacroSpecs(nil)
		if err != nil {
			return "", err
		}
		for _, m := range macros {
			out = append(out, "M:"+m.MacroName+":"+
				renderRepl(m.SimplifyRepl, m.SimplifyFunc)+":"+boolRepr(m.Discard))
		}
		envs, err := db.IterEnvironmentSpecs(nil)
		if err != nil {
			return "", err
		}
		for _, e := range envs {
			out = append(out, "E:"+e.EnvironmentName+":"+
				renderRepl(e.SimplifyRepl, e.SimplifyFunc)+":"+boolRepr(e.Discard))
		}
		specials, err := db.IterSpecialsSpecs(nil)
		if err != nil {
			return "", err
		}
		for _, s := range specials {
			out = append(out, "S:"+s.SpecialsChars+":"+
				renderRepl(s.SimplifyRepl, s.SimplifyFunc))
		}
		return strings.Join(out, "~"), nil

	case "mathstyle":
		return pystr.Repr(latex2text.FmtMathTextStyle(payload, fields[0])), nil

	case "fillcol":
		opts := latex2text.DefaultOptions()
		opts.FillText = atoi(fields[0])
		l2t, err := latex2text.NewLatexNodes2Text(opts)
		if err != nil {
			return "", err
		}
		s, err := l2t.DoFillText(payload, atoi(fields[1]))
		if err != nil {
			return "", err
		}
		return pystr.Repr(s), nil
	}
	return "", nil
}
