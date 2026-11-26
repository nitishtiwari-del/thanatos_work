// Command devcheck is a development helper used to diff this port against the
// original Python package.  It reads one task per line from standard input, in
// the format `command|field|field|...|base64-payload`, and prints one result
// line per task.  tools/devcheck_ref.py accepts the same input and prints the
// same rendering of what the original package answers.
package main

import (
	"bufio"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/phfaist/pylatexenc"
	"github.com/phfaist/pylatexenc/internal/pystr"
	"github.com/phfaist/pylatexenc/latexwalker"
)

func psFields(n latexwalker.Node) string {
	ps := n.Base().ParsingState
	if ps == nil {
		return "mm=False,mmd=''"
	}
	mm := "False"
	if ps.InMathMode {
		mm = "True"
	}
	return "mm=" + mm + ",mmd=" + pystr.Repr(ps.MathModeDelimiter)
}

func renderDelims(d [2]string) string {
	return "(" + pystr.Repr(d[0]) + "," + pystr.Repr(d[1]) + ")"
}

func renderArgd(argd *latexwalker.ParsedMacroArgs) string {
	if argd == nil {
		return "None"
	}
	verbatim := "None"
	if argd.Verbatim != nil {
		verbatim = "Verbatim(text=" + pystr.Repr(argd.Verbatim.Text) +
			",delims=" + renderDelims(argd.Verbatim.Delimiters) + ")"
	}
	return "Argd(argspec=" + pystr.Repr(argd.Argspec) +
		",argnlist=" + renderNodelist(argd.Argnlist) +
		",verbatim=" + verbatim + ")"
}

func renderNodelist(nodelist []latexwalker.Node) string {
	if nodelist == nil {
		return "nil"
	}
	parts := make([]string, len(nodelist))
	for i, n := range nodelist {
		parts[i] = renderNode(n)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func renderNode(n latexwalker.Node) string {
	if n == nil {
		return "None"
	}
	b := n.Base()
	common := "pos=" + strconv.Itoa(b.Pos) + ",len=" + strconv.Itoa(b.Len) + "," + psFields(n)
	switch node := n.(type) {
	case *latexwalker.CharsNode:
		return "Chars(" + common + ",chars=" + pystr.Repr(node.Chars) + ")"
	case *latexwalker.GroupNode:
		return "Group(" + common + ",delims=" + renderDelims(node.Delimiters) +
			",nodelist=" + renderNodelist(node.Nodelist) + ")"
	case *latexwalker.CommentNode:
		return "Comment(" + common + ",comment=" + pystr.Repr(node.Comment) +
			",postspace=" + pystr.Repr(node.CommentPostSpace) + ")"
	case *latexwalker.MacroNode:
		return "Macro(" + common + ",name=" + pystr.Repr(node.MacroName) +
			",postspace=" + pystr.Repr(node.MacroPostSpace) +
			",argd=" + renderArgd(node.Nodeargd) +
			",optarg=" + renderNode(node.NodeOptArg) +
			",args=" + renderNodelist(node.NodeArgs) + ")"
	case *latexwalker.EnvironmentNode:
		return "Env(" + common + ",name=" + pystr.Repr(node.EnvironmentName) +
			",argd=" + renderArgd(node.Nodeargd) +
			",optargs=" + renderNodelist(node.OptArgs) +
			",args=" + renderNodelist(node.Args) +
			",nodelist=" + renderNodelist(node.Nodelist) + ")"
	case *latexwalker.SpecialsNode:
		return "Specials(" + common + ",chars=" + pystr.Repr(node.SpecialsChars) +
			",argd=" + renderArgd(node.Nodeargd) + ")"
	case *latexwalker.MathNode:
		return "Math(" + common + ",displaytype=" + pystr.Repr(node.Displaytype) +
			",delims=" + renderDelims(node.Delimiters) +
			",nodelist=" + renderNodelist(node.Nodelist) + ")"
	}
	return "Unknown()"
}

func renderToken(t *latexwalker.Token) string {
	specials := "None"
	if t.Specials != nil {
		specials = pystr.Repr(t.Specials.SpecialsChars)
	}
	return "Token(tok=" + pystr.Repr(t.Tok) + ",arg=" + pystr.Repr(t.Arg) +
		",specials=" + specials +
		",pos=" + strconv.Itoa(t.Pos) + ",len=" + strconv.Itoa(t.Len) +
		",pre=" + pystr.Repr(t.PreSpace) + ",post=" + pystr.Repr(t.PostSpace) + ")"
}

func renderError(err error) string {
	var pe *latexwalker.ParseError
	var eos *latexwalker.EndOfStreamError
	var we *latexwalker.Error
	var be *pylatexenc.BuiltinError
	switch {
	case errors.As(err, &pe):
		return "ERR ParseError " + pystr.Repr(pe.Error())
	case errors.As(err, &eos):
		return "ERR EndOfStream " + pystr.Repr(eos.Error())
	case errors.As(err, &we):
		return "ERR Error " + pystr.Repr(we.Error())
	case errors.As(err, &be):
		return "ERR " + be.Class + " " + pystr.Repr(be.Message)
	}
	return "ERR ? " + pystr.Repr(err.Error())
}

func parseBraceChars(spec string) [][2]string {
	if spec == "" {
		return nil
	}
	rs := []rune(spec)
	var out [][2]string
	for i := 0; i+1 < len(rs); i += 2 {
		out = append(out, [2]string{string(rs[i]), string(rs[i+1])})
	}
	return out
}

func makeWalker(fields []string, payload string) *latexwalker.LatexWalker {
	opts := latexwalker.DefaultOptions()
	opts.TolerantParsing = fields[0] == "1"
	opts.StrictBraces = fields[1] == "1"
	return latexwalker.NewLatexWalker(payload, opts)
}

func makePS(w *latexwalker.LatexWalker, inmath, mmd string) *latexwalker.ParsingState {
	return w.MakeParsingState(inmath == "1", mmd)
}

func atoi(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

func posLen(pos, length int) string {
	return " pos=" + strconv.Itoa(pos) + " len=" + strconv.Itoa(length)
}

func handle(cmd string, fields []string, payload string) (string, error) {
	switch cmd {
	case "nodes":
		w := makeWalker(fields, payload)
		ps := makePS(w, fields[7], fields[8])
		opts := latexwalker.NodesOptions{
			StopUponClosingBrace:    fields[3],
			StopUponEndEnvironment:  fields[4],
			StopUponClosingMathmode: fields[5],
			ReadMaxNodes:            atoi(fields[6]),
			ParsingState:            ps,
		}
		nodelist, pos, length, err := w.GetLatexNodes(atoi(fields[2]), opts)
		if err != nil {
			return "", err
		}
		return renderNodelist(nodelist) + posLen(pos, length), nil

	case "token":
		w := makeWalker(fields, payload)
		ps := makePS(w, fields[5], fields[6])
		t, err := w.GetToken(atoi(fields[2]), parseBraceChars(fields[3]),
			fields[4] == "1", ps)
		if err != nil {
			return "", err
		}
		return renderToken(t), nil

	case "expr":
		w := makeWalker(fields, payload)
		ps := makePS(w, fields[3], fields[4])
		n, pos, length, err := w.GetLatexExpression(atoi(fields[2]), ps)
		if err != nil {
			return "", err
		}
		return renderNode(n) + posLen(pos, length), nil

	case "optarg":
		w := makeWalker(fields, payload)
		ps := makePS(w, fields[3], fields[4])
		n, pos, length, err := w.GetLatexMaybeOptionalArg(atoi(fields[2]), ps)
		if err != nil {
			return "", err
		}
		if n == nil {
			return "None", nil
		}
		return renderNode(n) + posLen(pos, length), nil

	case "bracedgroup":
		w := makeWalker(fields, payload)
		ps := makePS(w, fields[4], fields[5])
		n, pos, length, err := w.GetLatexBracedGroup(atoi(fields[2]), fields[3], ps)
		if err != nil {
			return "", err
		}
		return renderNode(n) + posLen(pos, length), nil

	case "environment":
		w := makeWalker(fields, payload)
		ps := makePS(w, fields[4], fields[5])
		n, pos, length, err := w.GetLatexEnvironment(atoi(fields[2]), fields[3], ps)
		if err != nil {
			return "", err
		}
		return renderNode(n) + posLen(pos, length), nil

	case "linecol":
		w := latexwalker.NewLatexWalker(payload, latexwalker.DefaultOptions())
		lineno, colno := w.PosToLinenoColno(atoi(fields[0]))
		return "lineno=" + strconv.Itoa(lineno) + " colno=" + strconv.Itoa(colno), nil

	case "tolatex":
		w := makeWalker(fields, payload)
		nodelist, _, _, err := w.GetLatexNodes(0, latexwalker.NodesOptions{})
		if err != nil {
			return "", err
		}
		return pystr.Repr(latexwalker.NodelistToLatex(nodelist)), nil

	case "verbatim":
		w := makeWalker(fields, payload)
		nodelist, _, _, err := w.GetLatexNodes(0, latexwalker.NodesOptions{})
		if err != nil {
			return "", err
		}
		var b strings.Builder
		for _, n := range nodelist {
			b.WriteString(n.LatexVerbatim())
		}
		return pystr.Repr(b.String()), nil

	case "specs":
		db := latexwalker.GetDefaultLatexContextDb()
		out := []string{strings.Join(db.Categories(), ",")}
		macros, err := db.IterMacroSpecs(nil)
		if err != nil {
			return "", err
		}
		for _, m := range macros {
			out = append(out, m.String())
		}
		envs, err := db.IterEnvironmentSpecs(nil)
		if err != nil {
			return "", err
		}
		for _, e := range envs {
			out = append(out, e.String())
		}
		specials, err := db.IterSpecialsSpecs(nil)
		if err != nil {
			return "", err
		}
		for _, s := range specials {
			out = append(out, s.String())
		}
		return strings.Join(out, "~"), nil

	case "custom":
		db, err := customContext(atoi(fields[2]))
		if err != nil {
			return "", err
		}
		opts := latexwalker.DefaultOptions()
		opts.LatexContext = db
		opts.TolerantParsing = fields[0] == "1"
		opts.StrictBraces = fields[1] == "1"
		w := latexwalker.NewLatexWalker(payload, opts)
		nodelist, pos, length, err := w.GetLatexNodes(0, latexwalker.NodesOptions{})
		if err != nil {
			return "", err
		}
		return renderNodelist(nodelist) + posLen(pos, length), nil

	case "ctx":
		return ctxReport(atoi(fields[0]))
	}

	return handleText(cmd, fields, payload)
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<22), 1<<22)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		cmd := parts[0]
		fields := parts[1 : len(parts)-1]
		raw, err := base64.StdEncoding.DecodeString(parts[len(parts)-1])
		if err != nil {
			fmt.Fprintln(w, "BADINPUT")
			continue
		}
		out, err := handle(cmd, fields, string(raw))
		if err != nil {
			fmt.Fprintln(w, renderError(err))
			continue
		}
		fmt.Fprintln(w, out)
	}
}
