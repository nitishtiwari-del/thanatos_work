// Command markdown2 converts Markdown text to HTML, mirroring the
// markdown2 command line of the original Python library.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/trentm/python-markdown2"
)

// version mirrors the original's __version__.
const version = "2.5.6"

const cmdlnDesc = "A fast and complete Python implementation of Markdown, a\ntext-to-HTML conversion tool for web writers.\n\nSupported extra syntax options (see -x|--extras option below and\nsee <https://github.com/trentm/python-markdown2/wiki/Extras> for details):\n\n* admonitions: Enable parsing of RST admonitions.\n* breaks: Control where hard breaks are inserted in the markdown.\n  Options include:\n  - on_newline: Replace single new line characters with <br> when True\n  - on_backslash: Replace backslashes at the end of a line with <br>\n* break-on-newline: Alias for the on_newline option in the breaks extra.\n* code-friendly: Disable _ and __ for em and strong.\n* cuddled-lists: Allow lists to be cuddled to the preceding paragraph.\n* emojis: add emoji support using emoji codes\n* fenced-code-blocks: Allows a code block to not have to be indented\n  by fencing it with '```' on a line before and after. Based on\n  <http://github.github.com/github-flavored-markdown/> with support for\n  syntax highlighting.\n* footnotes: Support footnotes as in use on daringfireball.net and\n  implemented in other Markdown processors (tho not in Markdown.pl v1.0.1).\n* header-ids: Adds \"id\" attributes to headers. The id value is a slug of\n  the header text.\n* highlightjs-lang: Allows specifying the language which used for syntax\n  highlighting when using fenced-code-blocks and highlightjs.\n* html-classes: Takes a dict mapping html tag names (lowercase) to a\n  string to use for a \"class\" tag attribute. Currently only supports \"img\",\n  \"table\", \"thead\", \"pre\", \"code\", \"ul\" and \"ol\" tags. Add an issue if you require\n  this for other tags.\n* link-patterns: Auto-link given regex patterns in text (e.g. bug number\n  references, revision number references).\n* link-shortrefs: allow shortcut reference links, not followed by `[]` or\n  a link label.\n* markdown-file-links: Replace links to `.md` files with `.html` links\n* markdown-in-html: Allow the use of `markdown=\"1\"` or simply a `markdown` boolean\n  attribute in a block HTML tag to have markdown processing be done on its\n  contents. Similar to\n  <http://michelf.com/projects/php-markdown/extra/#markdown-attr> but with\n  some limitations.\n* metadata: Extract metadata from a leading '---'-fenced block.\n  See <https://github.com/trentm/python-markdown2/issues/77> for details.\n* middle-word-em: Allows or disallows emphasis syntax in the middle of words,\n  defaulting to allow. Disabling this means that `this_text_here` will not be\n  converted to `this<em>text</em>here`.\n* nofollow: Add `rel=\"nofollow\"` to add `<a>` tags with an href. See\n  <http://en.wikipedia.org/wiki/Nofollow>.\n* numbering: Support of generic counters.  Non standard extension to\n  allow sequential numbering of figures, tables, equations, exhibits etc.\n* pyshell: Treats unindented Python interactive shell sessions as <code>\n  blocks.\n* smarty-pants: Replaces ' and \" with curly quotation marks or curly\n  apostrophes.  Replaces --, ---, ..., and . . . with en dashes, em dashes,\n  and ellipses.\n* spoiler: A special kind of blockquote commonly hidden behind a\n  click on SO. Syntax per <http://meta.stackexchange.com/a/72878>.\n* strike: text inside of double tilde is ~~strikethrough~~\n* tag-friendly: Requires atx style headers to have a space between the # and\n  the header text. Useful for applications that require twitter style tags to\n  pass through the parser.\n* tables: Tables using the same format as GFM\n  <https://help.github.com/articles/github-flavored-markdown#tables> and\n  PHP-Markdown Extra <https://michelf.ca/projects/php-markdown/extra/#table>.\n* toc: The returned HTML string gets a new \"toc_html\" attribute which is\n  a Table of Contents for the document. (experimental)\n* wiki-links: Wiki-style `[[Page Name]]` links. The generated URL and CSS class\n  can be configured via the \"base_url\", \"end_url\", \"html_class\" and \"build_url\"\n  options.\n* wiki-tables: Google Code Wiki-style tables. See\n  <http://code.google.com/p/support/wiki/WikiSyntax#Tables>.\n* wavedrom: Support for generating Wavedrom digital timing diagrams\n* xml: Passes one-liner processing instructions and namespaced XML tags.\n"

const usageHeader = "usage: markdown2 [PATHS...]\n"

// cliOptions holds the parsed command line, mirroring the argparse namespace.
type cliOptions struct {
	paths            []string
	verbose          bool
	encoding         string
	html4tags        bool
	safeMode         string
	haveSafeMode     bool
	extras           []string
	useFileVars      bool
	linkPatternsFile string
	selfTest         bool
	compare          bool
	output           string
	help             bool
	showVersion      bool
}

// usageText is the full help text, matching the original's output.
func usageText() string {
	var b strings.Builder
	b.WriteString(usageHeader)
	b.WriteString("\n")
	b.WriteString(cmdlnDesc)
	b.WriteString("\n")
	b.WriteString(`positional arguments:
  paths                 optional list of files to convert.If none are given,
                        stdin will be used

options:
  -h, --help            show this help message and exit
  --version             show program's version number and exit
  -v, --verbose         more verbose output
  --encoding ENCODING   specify encoding of text content
  --html4tags           use HTML 4 style for empty element tags
  -s MODE, --safe MODE  sanitize literal HTML: 'escape' escapes HTML meta
                        chars, 'replace' replaces with an [HTML_REMOVED] note
  -x EXTRAS, --extras EXTRAS
                        Turn on specific extra features (not part of the core
                        Markdown spec). See above.
  --use-file-vars       Look for and use Emacs-style 'markdown-extras' file
                        var to turn on extras. See
                        <https://github.com/trentm/python-
                        markdown2/wiki/Extras>
  --link-patterns-file LINK_PATTERNS_FILE
                        path to a link pattern file
  --self-test           run internal self-tests (some doctests)
  --compare             run against Markdown.pl as well (for testing)
  --output OUTPUT       output to a file instead of stdout
`)
	return b.String()
}

// argumentError prints an argparse-style error and exits with status 2.
func argumentError(msg string) {
	fmt.Fprintf(os.Stderr, "usage: markdown2 [PATHS...]\n")
	fmt.Fprintf(os.Stderr, "markdown2: error: %s\n", msg)
	os.Exit(2)
}

func parseArgs(args []string) cliOptions {
	var o cliOptions
	o.encoding = "utf-8"
	i := 0
	for i < len(args) {
		arg := args[i]
		if arg == "--" {
			o.paths = append(o.paths, args[i+1:]...)
			return o
		}
		if arg == "-h" || arg == "--help" {
			o.help = true
			i++
			continue
		}
		if arg == "--version" {
			o.showVersion = true
			i++
			continue
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			o.paths = append(o.paths, arg)
			i++
			continue
		}
		if strings.HasPrefix(arg, "--") {
			switch {
			case arg == "--verbose":
				o.verbose = true
			case arg == "--encoding":
				o.encoding = nextValue(args, &i, "--encoding/--encoding")
			case strings.HasPrefix(arg, "--encoding="):
				o.encoding = valueFromEquals(arg)
			case arg == "--html4tags":
				o.html4tags = true
			case arg == "--safe":
				o.safeMode = nextValue(args, &i, "-s/--safe")
			case strings.HasPrefix(arg, "--safe="):
				o.safeMode = valueFromEquals(arg)
			case arg == "--extras":
				o.extras = append(o.extras, nextValue(args, &i, "-x/--extras"))
			case strings.HasPrefix(arg, "--extras="):
				o.extras = append(o.extras, valueFromEquals(arg))
			case arg == "--use-file-vars":
				o.useFileVars = true
			case arg == "--link-patterns-file":
				o.linkPatternsFile = nextValue(args, &i, "--link-patterns-file/--link-patterns-file")
			case strings.HasPrefix(arg, "--link-patterns-file="):
				o.linkPatternsFile = valueFromEquals(arg)
			case arg == "--self-test":
				o.selfTest = true
			case arg == "--compare":
				o.compare = true
			case arg == "--output":
				o.output = nextValue(args, &i, "--output/--output")
			case strings.HasPrefix(arg, "--output="):
				o.output = valueFromEquals(arg)
			default:
				argumentError("unrecognized arguments: " + arg)
			}
			i++
			continue
		}
		// Short option cluster, e.g. "-vx" or "-sfoo".
		for j := 1; j < len(arg); j++ {
			switch arg[j] {
			case 'v':
				o.verbose = true
			case 'h':
				o.help = true
			case 's':
				o.safeMode = shortValue(arg, &j, args, &i, "-s/--safe")
			case 'x':
				o.extras = append(o.extras, shortValue(arg, &j, args, &i, "-x/--extras"))
			default:
				argumentError("unrecognized arguments: -" + arg[j:])
			}
		}
		i++
	}
	return o
}

// shortValue extracts the value for a short option inside a cluster: the rest
// of the cluster when non-empty, otherwise the next argument.
func shortValue(arg string, j *int, args []string, i *int, name string) string {
	if *j+1 < len(arg) {
		v := arg[*j+1:]
		*j = len(arg)
		return v
	}
	if *i+1 >= len(args) {
		argumentError("argument -x/--extras: expected one argument")
	}
	*i++
	return args[*i]
}

// nextValue consumes the next argument as the value of a long option.
func nextValue(args []string, i *int, name string) string {
	if *i+1 >= len(args) {
		argumentError(fmt.Sprintf("argument %s: expected one argument", name))
	}
	*i++
	return args[*i]
}

// valueFromEquals pulls the value out of a "--opt=value" argument.
func valueFromEquals(arg string) string {
	eq := strings.Index(arg, "=")
	return arg[eq+1:]
}

func markSeen(seen map[string]bool, name string) {}

func main() {
	opts := parseArgs(os.Args[1:])
	if opts.help {
		fmt.Print(usageText())
		return
	}
	if opts.showVersion {
		fmt.Printf("markdown2 %s\n", version)
		return
	}
	if opts.selfTest {
		// The original runs doctests; the Go port has no doctests to run.
		return
	}

	extras := parseExtrasSpec(opts.extras)
	linkPatterns, err := readLinkPatterns(opts.linkPatternsFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	paths := opts.paths
	if len(paths) == 0 {
		paths = []string{"-"}
	}
	for _, path := range paths {
		var text string
		if path == "-" {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			text = decodeInput(data, opts.encoding)
		} else {
			data, err := os.ReadFile(path)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			text = decodeInput(data, opts.encoding)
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
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		writeOutput(opts.output, result.HTML)
	}
}

// parseExtrasSpec mirrors the original's parsing of one or more -x values:
// each value is split on commas, semicolons, colons and spaces, and an
// "name=arg" entry gets an integer argument when the arg parses as one.
func parseExtrasSpec(values []string) map[string]any {
	if len(values) == 0 {
		return nil
	}
	extras := map[string]any{}
	for _, value := range values {
		for _, e := range splitExtras(value) {
			if e == "" {
				continue
			}
			name, arg := e, any(nil)
			if eq := strings.Index(e, "="); eq >= 0 {
				name = e[:eq]
				arg = parseIntPrefix(e[eq+1:])
			}
			extras[name] = arg
		}
	}
	return extras
}

func splitExtras(value string) []string {
	var parts []string
	f := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == ';' || r == ':' || r == ' '
	})
	parts = append(parts, f...)
	return parts
}

// parseIntPrefix parses a decimal integer the way Python's int() does.
func parseIntPrefix(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	n := 0
	neg := false
	i := 0
	if s[0] == '+' || s[0] == '-' {
		neg = s[0] == '-'
		i++
	}
	if i >= len(s) {
		return s
	}
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return s
		}
		n = n*10 + int(s[i]-'0')
	}
	if neg {
		n = -n
	}
	return n
}

// readLinkPatterns mirrors the original's --link-patterns-file handling.
func readLinkPatterns(path string) ([]markdown2.LinkPattern, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var patterns []markdown2.LinkPattern
	for i, line := range splitFileLines(string(data)) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "#") {
			continue
		}
		fields := splitRightWhitespace(strings.TrimRight(line, " \t\n\r"))
		if len(fields) != 2 {
			return nil, &markdown2.MarkdownError{Msg: fmt.Sprintf("%s:%d: invalid link pattern line: %q", path, i+1, line)}
		}
		patterns = append(patterns, markdown2.LinkPattern{
			Pattern: regexFromEncodedPattern(fields[0]),
			Href:    fields[1],
		})
	}
	return patterns, nil
}

// splitFileLines splits data into its lines, keeping the original line
// terminator so error messages can quote the line verbatim.
func splitFileLines(data string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			lines = append(lines, data[start:i+1])
			start = i + 1
		}
	}
	if start < len(data) {
		lines = append(lines, data[start:])
	}
	return lines
}

// splitRightWhitespace mirrors Python's str.rsplit(None, 1): split from the
// right on runs of whitespace into at most two parts.
func splitRightWhitespace(s string) []string {
	end := len(s)
	for end > 0 && isSpaceByte(s[end-1]) {
		end--
	}
	start := end
	for start > 0 && !isSpaceByte(s[start-1]) {
		start--
	}
	if start == 0 {
		return []string{s}
	}
	wsEnd := start
	for wsEnd > 0 && isSpaceByte(s[wsEnd-1]) {
		wsEnd--
	}
	return []string{s[:wsEnd], s[start:end]}
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
}

// regexFromEncodedPattern mirrors _regex_from_encoded_pattern: "/pat/flags"
// becomes the pattern with those flags, anything else is a literal.
func regexFromEncodedPattern(s string) string {
	if strings.HasPrefix(s, "/") && strings.LastIndex(s, "/") != 0 {
		idx := strings.LastIndex(s, "/")
		return s[1:idx]
	}
	return escapeRegexLiteral(s)
}

// escapeRegexLiteral mirrors re.escape for the literal link patterns.
func escapeRegexLiteral(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x80 && !isRegexWordByte(c) {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

func isRegexWordByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

// decodeInput decodes file bytes using the requested encoding, falling back
// to the same latin-1-ish tolerance the original gets from Python codecs.
func decodeInput(data []byte, encoding string) string {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "", "utf-8", "utf8":
		return string(data)
	case "ascii", "us-ascii":
		return string(data)
	case "latin-1", "latin1", "iso-8859-1":
		var b strings.Builder
		for _, c := range data {
			b.WriteRune(rune(c))
		}
		return b.String()
	}
	return string(data)
}

func writeOutput(output, html string) {
	if output != "" {
		if err := os.WriteFile(output, []byte(html), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	os.Stdout.WriteString(html)
}
