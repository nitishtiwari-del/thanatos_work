package main

import (
	"strconv"

	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latexencode"
)

// handleEncode serves the commands that exercise latexencode.
func handleEncode(cmd string, fields []string, payload string) (string, error) {
	switch cmd {
	case "enc", "encxml":
		opts := latexencode.DefaultOptions()
		if cmd == "encxml" {
			opts.ConversionRules = []latexencode.ConversionRule{
				latexencode.BuiltinRules("unicode-xml"),
			}
		}
		opts.NonASCIIOnly = fields[0] == "1"
		opts.ReplacementLatexProtection = fields[1]
		opts.UnknownCharPolicy = fields[2]
		opts.UnknownCharWarning = false
		s, err := latexencode.UnicodeToLatex(payload, opts)
		if err != nil {
			return "", err
		}
		return pystr.Repr(s), nil

	case "utf8tolatex":
		s, err := latexencode.Utf8ToLatex(payload, fields[0] == "1", fields[1] == "1",
			fields[2] == "1", fields[3] == "1")
		if err != nil {
			return "", err
		}
		return pystr.Repr(s), nil

	case "partial":
		keep := fields[0]
		if keep == "" {
			keep = latexencode.DefaultKeepLatexChars
		}
		opts := latexencode.DefaultOptions()
		opts.UnknownCharWarning = false
		p, err := latexencode.NewPartialLatexToLatexEncoder(keep, opts)
		if err != nil {
			return "", err
		}
		s, err := p.UnicodeToLatex(payload)
		if err != nil {
			return "", err
		}
		return pystr.Repr(s), nil

	case "uni2latex":
		cp, err := strconv.ParseInt(fields[0], 16, 32)
		if err != nil {
			return "", err
		}
		d := latexencode.GetBuiltinUni2LatexDict()
		if v, ok := d[rune(cp)]; ok {
			return pystr.Repr(v), nil
		}
		return "None", nil

	case "encrule":
		s, err := latexencode.UnicodeToLatex(payload, encRuleOptions(atoi(fields[0])))
		if err != nil {
			return "", err
		}
		return pystr.Repr(s), nil
	}
	return "UNKNOWNENC " + cmd, nil
}
