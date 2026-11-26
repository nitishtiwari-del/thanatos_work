// Package markdown2 is a Go port of the python-markdown2 library: a fast and
// complete implementation of Markdown, including most of the extras offered
// by the original.
package markdown2

import (
	"fmt"
	"strings"
)

// Version is markdown2.__version__.
var Version = "2.5.6"

// VersionInfo mirrors markdown2.__version_info__: (major, minor, patch, level,
// serial), where level is "final" for releases and one of alpha/beta/candidate
// otherwise.
var VersionInfo = [5]any{2, 5, 6, "final", 0}

// __version_info__ is the spelling the original API exposes.
var __version_info__ = VersionInfo

// Options are the arguments to markdown2.Markdown / markdown2.markdown.
type Options struct {
	HTML4Tags            bool
	TabWidth             int    // 0 means the default, 4
	SafeMode             string // "" for none, else as the Python safe_mode
	Extras               map[string]any
	LinkPatterns         []LinkPattern
	FootnoteTitle        string
	FootnoteReturnSymbol string
	UseFileVars          bool
	CLI                  bool
}

// LinkPattern is a link-patterns file entry: a "/regex/flags" pattern or a
// literal, and its href template.
type LinkPattern struct {
	Pattern, Href string
}

// Result is the value returned by a conversion. It mirrors the original's
// UnicodeWithAttrs value returned by Markdown.convert.
type Result struct {
	HTML     string
	TOCHTML  *string        // toc_html; nil where Python's is None
	Metadata map[string]any // metadata; nil where Python has none
}

// MarkdownError is the port of markdown2.MarkdownError.
type MarkdownError struct {
	msg string
}

func (e *MarkdownError) Error() string { return e.msg }

// Converter is a port of markdown2.Markdown: it holds the options for a
// series of conversions, plus the state that the original carries between
// them.
type Converter struct {
	c *converter
}

// New is the Go form of markdown2.Markdown(...): it validates the options and
// prepares a converter for a series of conversions.
func New(opts Options) (*Converter, error) {
	c, err := newConverter(opts)
	if err != nil {
		return nil, err
	}
	return &Converter{c: c}, nil
}

// Convert is Markdown.convert.
func (cv *Converter) Convert(text string) (*Result, error) {
	return cv.c.convert(text)
}

// Markdown is the Go form of markdown2.markdown(...): a single conversion.
func Markdown(text string, opts Options) (*Result, error) {
	c, err := New(opts)
	if err != nil {
		return nil, err
	}
	return c.Convert(text)
}

// MarkdownWithExtras is markdown2.MarkdownWithExtras: a converter with the
// named extras enabled.
func MarkdownWithExtras(extras ...string) (*Converter, error) {
	em := map[string]any{}
	for _, e := range extras {
		em[e] = nil
	}
	return New(Options{Extras: em})
}

// ParseLinkPatternsFile parses the content of a link-patterns file, as the
// original's command line does: blank lines and lines whose first
// non-whitespace character is '#' are skipped, and each remaining line is a
// pattern (a "/regex/flags" form or a literal) and its href template,
// separated by whitespace.
func ParseLinkPatternsFile(name, content string) ([]LinkPattern, error) {
	var patterns []LinkPattern
	for i, line := range pySplitLines([]rune(content), true) {
		lineStr := string(line)
		if strings.TrimSpace(lineStr) == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimLeft(lineStr, " \t\v\f\r"), "#") {
			continue
		}
		pat, href, ok := rsplitTokens(lineStr)
		if !ok {
			return nil, &MarkdownError{msg: fmt.Sprintf("%s:%d: invalid link pattern line: %q", name, i+1, lineStr)}
		}
		patterns = append(patterns, LinkPattern{Pattern: pat, Href: href})
	}
	return patterns, nil
}

// rsplitTokens splits a line on whitespace from the right, like Python's
// line.rstrip().rsplit(None, 1): the whitespace run between the two parts is
// discarded.
func rsplitTokens(line string) (string, string, bool) {
	trimmed := strings.TrimRight(line, " \t\r\n\v\f")
	idx := strings.LastIndexAny(trimmed, " \t\r\v\f")
	if idx < 0 {
		return "", "", false
	}
	pat := strings.TrimRight(trimmed[:idx], " \t\r\n\v\f")
	return pat, trimmed[idx+1:], true
}
