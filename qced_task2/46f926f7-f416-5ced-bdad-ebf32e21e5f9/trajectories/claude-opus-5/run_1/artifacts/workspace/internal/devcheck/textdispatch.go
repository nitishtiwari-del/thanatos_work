package main

import (
	"strings"

	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latex2text"
)

// handleText dispatches the commands that exercise latex2text and latexencode.
func handleText(cmd string, fields []string, payload string) (string, error) {
	switch cmd {
	case "l2t", "l2tspecs", "mathstyle", "fillcol":
		return handleL2T(cmd, fields, payload)
	case "enc", "encxml", "utf8tolatex", "partial", "uni2latex", "encrule":
		return handleEncode(cmd, fields, payload)
	case "customl2t":
		lwCtx, l2tCtx, err := customTextContext(atoi(fields[0]))
		if err != nil {
			return "", err
		}
		opts := latex2text.DefaultOptions()
		opts.LatexContext = l2tCtx
		l2t, err := latex2text.NewLatexNodes2Text(opts)
		if err != nil {
			return "", err
		}
		wopts := walkerOptionsWithContext(lwCtx)
		s, err := l2t.LatexToText(payload, wopts)
		if err != nil {
			return "", err
		}
		return pystr.Repr(s), nil
	case "pipeline":
		return pipelineReport(payload)
	}
	return "UNKNOWNCMD " + cmd + " " + strings.Join(fields, ","), nil
}
