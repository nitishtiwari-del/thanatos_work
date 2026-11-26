// Command html-sanitize sanitizes one HTML document with the OWASP HTML
// Sanitizer and writes the result to standard output.
//
//	html-sanitize [flags] [FILE]
//	  -p, --policy NAME        a named policy (repeatable):
//	                               formatting, blocks, styles, links, tables, images
//	                               the prepackaged policies
//	                               ebay       the Ebay policy
//	                               slashdot   the Slashdot policy
//	                               urltext    the UrlText policy
//	  -f, --policy-file PFILE  a policy built from a JSON policy file
//	                            (repeatable), see below
//	      --report             also report every change-listener event on stderr
//	  FILE                    the HTML to sanitize, read as UTF-8
//	                         (default: standard input)
//
// All policies (-p and -f, in command-line order) are combined left to right.
// The input is sanitized and the result written to standard output.
//
// The policy file format, the report format and the exit statuses are documented
// in docs/policy-files.md.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	sanitizer "github.com/owasp/html-sanitizer"
)

func main() {
	os.Exit(run(os.Args[1:], ".", os.Stdin, os.Stdout, os.Stderr))
}

// run sanitizes one document and returns the exit status.  Relative paths
// resolve against cwd.
func run(argv []string, cwd string, stdin io.Reader, stdout, stderr io.Writer) int {
	var policies []policySource
	var report bool
	var file string
	err := parseArgs(argv, &policies, &report, &file)
	if err != nil {
		fmt.Fprintf(stderr, "html-sanitize: %v\n", err)
		return 2
	}
	if len(policies) == 0 {
		fmt.Fprintln(stderr, "html-sanitize: no policy given")
		return 2
	}
	var input []byte
	if file == "" {
		input, err = io.ReadAll(stdin)
	} else {
		input, err = os.ReadFile(resolvePath(cwd, file))
	}
	if err != nil {
		fmt.Fprintf(stderr, "html-sanitize: cannot read %s\n", fileOf(file))
		return 2
	}
	var factory *sanitizer.PolicyFactory
	for _, source := range policies {
		next, err := source.factory(cwd)
		if err != nil {
			fmt.Fprintf(stderr, "html-sanitize: %v\n", err)
			if _, isUsage := err.(usageError); isUsage {
				return 2
			}
			return 1
		}
		if factory == nil {
			factory = next
		} else {
			factory = factory.And(next)
		}
	}
	var listener sanitizer.ChangeListener
	if report {
		listener = newReporter(stderr)
	}
	out := factory.SanitizeWithListener(string(input), listener)
	stdout.Write([]byte(out))
	return 0
}

// A policySource is one -p or -f argument, in command-line order.
type policySource struct {
	// isFile reports whether the argument named a policy file rather than a
	// built-in policy, since a name and a path can each be empty.
	isFile bool
	name   string
	path   string
}

// factory builds the policy this argument names.
func (p policySource) factory(cwd string) (*sanitizer.PolicyFactory, error) {
	if !p.isFile {
		return namedPolicy(p.name)
	}
	return policyFromFile(cwd, p.path)
}

// namedPolicy returns the named prepackaged policy.
func namedPolicy(name string) (*sanitizer.PolicyFactory, error) {
	switch name {
	case "formatting":
		return sanitizer.Sanitizers.Formatting, nil
	case "blocks":
		return sanitizer.Sanitizers.Blocks, nil
	case "styles":
		return sanitizer.Sanitizers.Styles, nil
	case "links":
		return sanitizer.Sanitizers.Links, nil
	case "tables":
		return sanitizer.Sanitizers.Tables, nil
	case "images":
		return sanitizer.Sanitizers.Images, nil
	case "ebay":
		return sanitizer.EbayPolicy, nil
	case "slashdot":
		return sanitizer.SlashdotPolicy, nil
	case "urltext":
		return sanitizer.URLTextPolicy, nil
	}
	return nil, usageError{"unknown policy " + name}
}

// fileOf names a file the way the original's error message did: the empty
// string for standard input.
func fileOf(file string) string {
	if file == "" {
		return "standard input"
	}
	return file
}

// resolvePath resolves a command-line path against cwd, as the original's
// Path.resolve does: an absolute path replaces cwd rather than joining to it.
func resolvePath(cwd, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(cwd, path)
}

// parseArgs reads the flags and the one FILE argument.
func parseArgs(argv []string, policies *[]policySource, report *bool, file *string) error {
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch a {
		case "-p", "--policy":
			value, err := flagValue(argv, &i, a)
			if err != nil {
				return err
			}
			*policies = append(*policies, policySource{name: value})
		case "-f", "--policy-file":
			value, err := flagValue(argv, &i, a)
			if err != nil {
				return err
			}
			*policies = append(*policies, policySource{isFile: true, path: value})
		case "--report":
			*report = true
		default:
			if len(a) > 1 && a[0] == '-' {
				return usageError{"unknown flag " + a}
			}
			if *file != "" {
				return usageError{"expected at most one FILE argument"}
			}
			*file = a
		}
	}
	return nil
}

// flagValue returns the value of the flag at argv[i], which is i's own argument.
func flagValue(argv []string, i *int, flag string) (string, error) {
	if *i+1 >= len(argv) {
		return "", usageError{"flag " + flag + " needs a value"}
	}
	*i++
	return argv[*i], nil
}

// A reporter writes every change-listener event to a stream, one JSON array per
// line, as --report documents.
type reporter struct {
	out io.Writer
}

func newReporter(out io.Writer) *reporter { return &reporter{out: out} }

func (r *reporter) line(parts ...string) {
	line := "["
	for i, part := range parts {
		if i != 0 {
			line += ","
		}
		line += "\"" + escapeReportString(part) + "\""
	}
	line += "]\n"
	fmt.Fprint(r.out, line)
}

// escapeReportString escapes '"' and '\' with a backslash, leaves every other
// character from U+0020 to U+007E as it is, and writes every other UTF-16 code
// unit, controls, non-ASCII and each half of a surrogate pair, as a backslash,
// "u" and four lower-case hex digits.
func escapeReportString(s string) string {
	out := make([]byte, 0, len(s))
	for _, u := range utf16Encode(s) {
		switch {
		case u == '"':
			out = append(out, '\\', '"')
		case u == '\\':
			out = append(out, '\\', '\\')
		case u >= 0x20 && u <= 0x7e:
			out = append(out, byte(u))
		default:
			out = append(out, '\\', 'u')
			out = append(out, hex4(u)...)
		}
	}
	return string(out)
}

// utf16Encode returns the UTF-16 code units of s, which is how the report escapes
// its strings.
func utf16Encode(s string) []uint16 {
	units := make([]uint16, 0, len(s))
	for _, r := range s {
		units = appendUnits(units, r)
	}
	return units
}

// appendUnits appends the UTF-16 code units of r to units.
func appendUnits(units []uint16, r rune) []uint16 {
	if r < 0x10000 {
		return append(units, uint16(r))
	}
	r -= 0x10000
	return append(units,
		uint16(0xd800+(r>>10)), uint16(0xdc00+(r&0x3ff)))
}

// hex4 formats u as four lower-case hexadecimal digits.
func hex4(u uint16) string {
	const digits = "0123456789abcdef"
	return string([]byte{
		digits[u>>12&0xf],
		digits[u>>8&0xf],
		digits[u>>4&0xf],
		digits[u&0xf],
	})
}

func (r *reporter) DiscardedTag(elementName string) {
	r.line("discardedTag", elementName)
}

func (r *reporter) DiscardedAttributes(tagName string, attributeNames []string) {
	parts := make([]string, 0, len(attributeNames)+2)
	parts = append(parts, "discardedAttributes", tagName)
	parts = append(parts, attributeNames...)
	r.line(parts...)
}

func (r *reporter) DiscardedAttribute(tagName, attributeName, attributeValue string) {
	r.line("discardedAttribute", tagName, attributeName, attributeValue)
}

func (r *reporter) DiscardedText(elementName, text string) {
	r.line("discardedText", elementName, text)
}
