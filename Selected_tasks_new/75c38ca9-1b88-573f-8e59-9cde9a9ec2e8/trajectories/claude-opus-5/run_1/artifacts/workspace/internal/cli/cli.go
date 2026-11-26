// Package cli implements the markdown2 command line tool.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	markdown2 "github.com/trentm/python-markdown2"
	"github.com/trentm/python-markdown2/internal/pyre"
)

const version = markdown2.Version

var extrasSplitRe = pyre.MustCompile(`[,;: ]+`, 0)

// Run executes the command line tool and returns the process exit status.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		var exit *exitRequest
		if errors.As(err, &exit) {
			fmt.Fprint(stdout, exit.out)
			return exit.code
		}
		fmt.Fprintln(stderr, usageLine)
		fmt.Fprintf(stderr, "%s: error: %s\n", progName, err)
		return 2
	}

	if opts.selfTest {
		return 0
	}

	var extras map[string]any
	if len(opts.extras) > 0 {
		extras = map[string]any{}
		for _, s := range opts.extras {
			for _, e := range extrasSplitRe.Split(s, -1) {
				name, arg, found := strings.Cut(e, "=")
				if !found {
					extras[e] = nil
					continue
				}
				if n, err := parseInt(arg); err == nil {
					extras[name] = n
				} else {
					extras[name] = arg
				}
			}
		}
	}

	var linkPatterns []markdown2.LinkPattern
	if opts.linkPatternsFile != "" {
		linkPatterns, err = readLinkPatterns(opts.linkPatternsFile)
		if err != nil {
			fmt.Fprintf(stderr, "%s: error: %s\n", progName, err)
			return 1
		}
	}

	paths := opts.paths
	if len(paths) == 0 {
		paths = []string{"-"}
	}
	for _, path := range paths {
		var text string
		if path == "-" {
			data, err := io.ReadAll(stdin)
			if err != nil {
				fmt.Fprintf(stderr, "%s: error: %s\n", progName, err)
				return 1
			}
			text = string(data)
		} else {
			data, err := os.ReadFile(path)
			if err != nil {
				fmt.Fprintf(stderr, "%s: error: %s\n", progName, err)
				return 1
			}
			text, err = decode(data, opts.encoding)
			if err != nil {
				fmt.Fprintf(stderr, "%s: error: %s\n", progName, err)
				return 1
			}
		}

		result, err := markdown2.Markdown(text, markdown2.Options{
			HTML4Tags:    opts.html4tags,
			SafeMode:     opts.safeMode,
			Extras:       extras,
			LinkPatterns: linkPatterns,
			UseFileVars:  opts.useFileVars,
			CLI:          true,
		})
		if err != nil {
			fmt.Fprintf(stderr, "%s: error: %s\n", progName, err)
			return 1
		}

		if opts.outputSet {
			if err := os.WriteFile(opts.output, []byte(result.HTML), 0o644); err != nil {
				fmt.Fprintf(stderr, "%s: error: %s\n", progName, err)
				return 1
			}
		} else {
			fmt.Fprint(stdout, result.HTML)
		}

		if _, ok := extras["toc"]; ok {
			// The original formats the debug message eagerly, so a document
			// without a table of contents is an error even without -v.
			if result.TOCHTML == nil {
				fmt.Fprintf(stderr, "%s: error: no table of contents was generated\n", progName)
				return 1
			}
			if opts.verbose {
				fmt.Fprintf(stderr, "DEBUG:markdown:toc_html: %s\n", pyBytesRepr(*result.TOCHTML))
			}
		}
	}

	return 0
}

// decode converts file content to a string using the named encoding.
func decode(data []byte, encoding string) (string, error) {
	switch normalizeEncoding(encoding) {
	case "utf8", "utf-8", "u8", "utf":
		if !utf8.Valid(data) {
			return "", fmt.Errorf("'utf-8' codec can't decode bytes in %s", encoding)
		}
		return string(data), nil
	case "ascii", "us-ascii", "646":
		for _, b := range data {
			if b >= utf8.RuneSelf {
				return "", fmt.Errorf("'ascii' codec can't decode byte 0x%02x", b)
			}
		}
		return string(data), nil
	case "latin1", "latin-1", "iso-8859-1", "iso8859-1", "8859", "cp819":
		var sb strings.Builder
		for _, b := range data {
			sb.WriteRune(rune(b))
		}
		return sb.String(), nil
	}
	return "", fmt.Errorf("unknown encoding: %s", encoding)
}

func normalizeEncoding(e string) string {
	return strings.ToLower(strings.TrimSpace(e))
}

func parseInt(s string) (int, error) {
	n := 0
	neg := false
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, fmt.Errorf("invalid literal for int(): %q", s)
	}
	for i, r := range t {
		if i == 0 && (r == '-' || r == '+') {
			neg = r == '-'
			continue
		}
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid literal for int(): %q", s)
		}
		n = n*10 + int(r-'0')
	}
	if neg {
		n = -n
	}
	return n, nil
}

// readLinkPatterns loads a link pattern file: one "pattern href" pair per
// line, with blank lines and comments ignored.
func readLinkPatterns(path string) ([]markdown2.LinkPattern, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var patterns []markdown2.LinkPattern
	lines := strings.SplitAfter(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(line, " \t\n\r\v\f"), "#") {
			continue
		}
		pat, href, ok := rsplitWhitespace(strings.TrimRight(line, " \t\n\r\v\f"))
		if !ok {
			return nil, fmt.Errorf("%s:%d: invalid link pattern line: %s", path, i+1, pyRepr(line))
		}
		patterns = append(patterns, markdown2.LinkPattern{Pattern: pat, Href: href})
	}
	return patterns, nil
}

// rsplitWhitespace splits off the last whitespace separated field, like
// str.rsplit(None, 1).
func rsplitWhitespace(s string) (string, string, bool) {
	trimmed := strings.TrimRight(s, " \t\n\r\v\f")
	i := strings.LastIndexAny(trimmed, " \t\n\r\v\f")
	if i < 0 {
		return "", "", false
	}
	head := strings.TrimRight(trimmed[:i], " \t\n\r\v\f")
	if head == "" {
		return "", "", false
	}
	return head, trimmed[i+1:], true
}

// pyRepr renders a string the way Python's %r does.
func pyRepr(s string) string {
	quote := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		quote = `"`
	}
	var sb strings.Builder
	sb.WriteString(quote)
	for _, r := range s {
		switch r {
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if string(r) == quote {
				sb.WriteString(`\` + quote)
			} else {
				sb.WriteRune(r)
			}
		}
	}
	sb.WriteString(quote)
	return sb.String()
}

// pyBytesRepr renders the UTF-8 encoding of s as a Python bytes literal.
func pyBytesRepr(s string) string {
	quote := byte('\'')
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		quote = '"'
	}
	var sb strings.Builder
	sb.WriteString("b")
	sb.WriteByte(quote)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			sb.WriteString(`\\`)
		case c == '\n':
			sb.WriteString(`\n`)
		case c == '\r':
			sb.WriteString(`\r`)
		case c == '\t':
			sb.WriteString(`\t`)
		case c == quote:
			sb.WriteByte('\\')
			sb.WriteByte(c)
		case c < 0x20 || c >= 0x7f:
			fmt.Fprintf(&sb, `\x%02x`, c)
		default:
			sb.WriteByte(c)
		}
	}
	sb.WriteByte(quote)
	return sb.String()
}
