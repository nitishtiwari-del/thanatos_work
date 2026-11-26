package markdown2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The port of the markdown2 test suite: every case in the four case
// directories, with the same tags-based skipping the Python suite does (tests
// needing the optional pygments/wavedrom/latex2mathml/emoji packages, and the
// known failures), and the same normalisation before comparing.

var caseDirs = []string{
	"tm-cases",
	"markdowntest-cases",
	"php-markdown-cases",
	"php-markdown-extra-cases",
}

// optionalExtraTags are the tags that mark a case as needing a package the
// offline Go build does not have.
var optionalExtraTags = map[string]bool{
	"pygments":     true,
	"wavedrom":     true,
	"latex2mathml": true,
	"emoji":        true,
	"knownfailure": true,
}

// caseTags reads the .tags file next to a case, if any.
func caseTags(casePath string) []string {
	data, err := os.ReadFile(casePath[:len(casePath)-len(".text")] + ".tags")
	if err != nil {
		return nil
	}
	var tags []string
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		tags = append(tags, strings.Fields(line)...)
	}
	return tags
}

// optsForCase builds the converter options for a case from its .opts file.
// Link patterns whose repl is a callable (the Python API allows that) are
// passed through the extras dict, which the Python API allows too.
func optsForCase(casePath string) (Options, error) {
	opts := Options{}
	data, err := os.ReadFile(casePath[:len(casePath)-len(".text")] + ".opts")
	if err != nil {
		if os.IsNotExist(err) {
			return opts, nil
		}
		return opts, err
	}
	m, err := parsePyOpts(string(data))
	if err != nil {
		return opts, fmt.Errorf("parsing %s.opts: %w", casePath, err)
	}
	var rawLinkPatterns []linkPattern
	for k, v := range m {
		switch k {
		case "safe_mode":
			switch s := v.(type) {
			case string:
				opts.SafeMode = s
			case bool:
				if s {
					opts.SafeMode = "replace"
				}
			}
		case "extras":
			extras, err := extrasFromOpts(v)
			if err != nil {
				return opts, err
			}
			opts.Extras = extras
		case "use_file_vars":
			if b, ok := v.(bool); ok {
				opts.UseFileVars = b
			}
		case "html4tags":
			if b, ok := v.(bool); ok {
				opts.HTML4Tags = b
			}
		case "tab_width":
			if n, ok := v.(float64); ok {
				opts.TabWidth = int(n)
			}
		case "footnote_title":
			if s, ok := v.(string); ok {
				opts.FootnoteTitle = s
			}
		case "footnote_return_symbol":
			if s, ok := v.(string); ok {
				opts.FootnoteReturnSymbol = s
			}
		case "link_patterns":
			items, ok := v.([]any)
			if !ok {
				return opts, fmt.Errorf("unsupported link_patterns value type: %T", v)
			}
			var raw []linkPattern
			for _, it := range items {
				lp, ok := it.(linkPattern)
				if !ok {
					return opts, fmt.Errorf("unsupported link pattern entry: %T", it)
				}
				raw = append(raw, lp)
			}
			// Callable repls (and template repls alike) travel through the
			// extras dict, which the Python API allows.
			if opts.Extras == nil {
				if _, ok := m["extras"]; !ok {
					opts.Extras = map[string]any{}
				}
			}
			if opts.Extras != nil {
				opts.Extras["link-patterns"] = raw
			} else {
				// "extras" was explicitly an empty dict: still pass the raw
				// patterns through a private option.
				opts.Extras = map[string]any{"link-patterns": raw}
			}
			opts.LinkPatterns = nil
			rawLinkPatterns = raw
		default:
			return opts, fmt.Errorf("unsupported option %q in %s.opts", k, casePath)
		}
	}
	// The extras dict is the only way to hand callable repls to the library,
	// as with the Python API.
	if rawLinkPatterns != nil {
		if opts.Extras == nil {
			opts.Extras = map[string]any{}
		}
		opts.Extras["link-patterns"] = rawLinkPatterns
		opts.LinkPatterns = nil
	}
	return opts, nil
}

// pyPatternSource renders a parsed re.compile call as a pattern string,
// folding the flags into an inline group.
func pyPatternSource(re *pyOptsRe) string {
	if re.flags == "" {
		return re.pattern
	}
	return "(?" + re.flags + ")" + re.pattern
}

// linkPatternRepl builds the repl function for a parsed lambda.
func linkPatternRepl(l *pyOptsLambda) func(*pyMatch) string {
	if l.literal != "" {
		return func(*pyMatch) string { return l.literal }
	}
	return func(m *pyMatch) string {
		n, _ := strconv.Atoi(m.groupStr(l.group))
		return pyPercentFormat(l.format, n)
	}
}

// extrasFromOpts converts the value of the "extras" option into a map.
func extrasFromOpts(v any) (map[string]any, error) {
	switch e := v.(type) {
	case []any:
		out := map[string]any{}
		for _, name := range e {
			s, ok := name.(string)
			if !ok {
				return nil, fmt.Errorf("extras list entry is not a string: %T", name)
			}
			out[s] = nil
		}
		return out, nil
	case map[string]any:
		return e, nil
	}
	return nil, fmt.Errorf("unsupported extras value type: %T", v)
}

// normHTMLFromHTML mirrors test_markdown2.norm_html_from_html.
func normHTMLFromHTML(html string) string {
	html = markdownEmailLinkRe.ReplaceAllStringFunc(html, func(m string) string {
		g := markdownEmailLinkRe.FindStringSubmatch(m)
		if len(g) != 3 {
			return m
		}
		href := xmlUnescapeShortRefs(g[1])
		text := xmlUnescapeShortRefs(g[2])
		return fmt.Sprintf(`<a href="%s">%s</a>`, href, text)
	})
	return strings.ReplaceAll(html, "\r\n", "\n")
}

var (
	markdownEmailLinkRe = regexp.MustCompile(`<a href="(.*?&#.*?)">(.*?)</a>`)
	xmlEscapeShortRe    = regexp.MustCompile(`&#(x[0-9A-Fa-f]{2,3}|[0-9]{2,3});`)
)

// xmlUnescapeShortRefs mirrors test_markdown2._xml_escape_sub.
func xmlUnescapeShortRefs(s string) string {
	return xmlEscapeShortRe.ReplaceAllStringFunc(s, func(m string) string {
		g := xmlEscapeShortRe.FindStringSubmatch(m)
		esc := g[1]
		if esc[0] == 'x' {
			// Python's int('0' + escape, base=16) accepts the 0x prefix.
			n, err := strconv.ParseInt(esc[1:], 16, 32)
			if err != nil {
				return m
			}
			return string(rune(n))
		}
		n, err := strconv.Atoi(esc)
		if err != nil {
			return m
		}
		return string(rune(n))
	})
}

// runCase converts the case text with the given options and compares with the
// expected files.
func runCase(t *testing.T, dir, name string) {
	t.Helper()
	casePath := filepath.Join("test", dir, name+".text")
	tags := caseTags(casePath)
	for _, tag := range tags {
		if optionalExtraTags[tag] {
			t.Skipf("case is tagged %q (needs an optional package or is a known failure)", tag)
		}
	}

	textBytes, err := os.ReadFile(casePath)
	if err != nil {
		t.Fatalf("reading %s: %v", casePath, err)
	}
	text := string(textBytes)

	htmlPath := casePath[:len(casePath)-len(".text")] + ".html"
	wantHTMLBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("reading %s: %v", htmlPath, err)
	}
	wantHTML := normHTMLFromHTML(string(wantHTMLBytes))

	opts, err := optsForCase(casePath)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	got, err := Markdown(text, opts)
	if err != nil {
		t.Fatalf("converting %s: %v", casePath, err)
	}
	gotNorm := normHTMLFromHTML(got.HTML)
	if gotNorm != wantHTML {
		t.Errorf("markdown2 didn't produce the expected HTML for %s\n---- text ----\n%s\n---- got ----\n%s\n---- want ----\n%s",
			casePath, displayText(text), displayText(got.HTML), displayText(string(wantHTMLBytes)))
	}

	tocPath := casePath[:len(casePath)-len(".text")] + ".toc_html"
	if data, err := os.ReadFile(tocPath); err == nil {
		if got.TOCHTML == nil {
			t.Errorf("%s: expected toc_html, got none", casePath)
		} else {
			gotToc := normHTMLFromHTML(*got.TOCHTML)
			wantToc := normHTMLFromHTML(string(data))
			if gotToc != wantToc {
				t.Errorf("markdown2 didn't produce the expected TOC HTML for %s\n---- got ----\n%s\n---- want ----\n%s",
					casePath, displayText(*got.TOCHTML), displayText(string(data)))
			}
		}
	}

	metaPath := casePath[:len(casePath)-len(".text")] + ".metadata"
	if data, err := os.ReadFile(metaPath); err == nil {
		var want map[string]any
		if err := json.Unmarshal(data, &want); err != nil {
			t.Fatalf("parsing %s: %v", metaPath, err)
		}
		if got.Metadata == nil {
			t.Errorf("%s: expected metadata, got none", casePath)
		} else if !metadataEqual(got.Metadata, want) {
			gj, _ := json.MarshalIndent(got.Metadata, "", "  ")
			wj, _ := json.MarshalIndent(want, "", "  ")
			t.Errorf("metadata mismatch for %s\n---- got ----\n%s\n---- want ----\n%s", casePath, gj, wj)
		}
	}
}

// metadataEqual compares parsed JSON metadata, ignoring number formatting
// differences (Python ints vs JSON floats).
func metadataEqual(a, b map[string]any) bool {
	aj, err := json.Marshal(a)
	if err != nil {
		return false
	}
	bj, err := json.Marshal(b)
	if err != nil {
		return false
	}
	return bytes.Equal(aj, bj)
}

// displayText escapes a document for a failure message, as the Python suite
// does (space => '.', newline => '\n').
func displayText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case ' ':
			b.WriteByte('.')
		case '\n':
			b.WriteString("\\n\n")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func TestCases(t *testing.T) {
	for _, dir := range caseDirs {
		paths, err := filepath.Glob(filepath.Join("test", dir, "*.text"))
		if err != nil {
			t.Fatalf("globbing %s: %v", dir, err)
		}
		if len(paths) == 0 {
			t.Fatalf("no cases found in %s", dir)
		}
		for _, p := range paths {
			name := strings.TrimSuffix(filepath.Base(p), ".text")
			dir, name := dir, name
			t.Run(dir+"/"+name, func(t *testing.T) {
				runCase(t, dir, name)
			})
		}
	}
}
