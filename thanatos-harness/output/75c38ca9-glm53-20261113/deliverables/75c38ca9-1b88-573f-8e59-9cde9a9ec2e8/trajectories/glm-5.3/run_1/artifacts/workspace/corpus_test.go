package markdown2

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/trentm/python-markdown2/pyre"
)

// The test corpus: every case under test/{tm,markdowntest,php-markdown,
// php-markdown-extra}-cases that the upstream suite runs, comparing the
// conversion with the case's .html, .toc_html and .metadata files using the
// upstream suite's normalisation. Cases tagged "knownfailure" or needing the
// optional pygments/wavedrom/latex2mathml/emoji packages are skipped, exactly
// as when the Python suite runs without those packages.

var corpusDirs = []string{
	"tm-cases",
	"markdowntest-cases",
	"php-markdown-cases",
	"php-markdown-extra-cases",
}

// skipTags are the upstream suite's default exclusions: the optional
// dependency packages that are not installed, plus "knownfailure".
var skipTags = map[string]bool{
	"pygments":     true,
	"wavedrom":     true,
	"latex2mathml": true,
	"emoji":        true,
	"knownfailure": true,
}

func caseTags(path string) []string {
	data, err := os.ReadFile(path)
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

func TestCorpus(t *testing.T) {
	cases := collectCorpusCases(t)
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			c.run(t)
		})
	}
}

type corpusCase struct {
	name         string
	dir          string
	base         string
	textPath     string
	htmlPath     string
	optsPath     string
	tocHTMLPath  string
	metadataPath string
}

func collectCorpusCases(t *testing.T) []corpusCase {
	var cases []corpusCase
	for _, dir := range corpusDirs {
		texts, err := filepath.Glob(filepath.Join("test", dir, "*.text"))
		if err != nil {
			t.Fatalf("glob %s: %v", dir, err)
		}
		sort.Strings(texts)
		for _, textPath := range texts {
			base := strings.TrimSuffix(filepath.Base(textPath), ".text")
			tags := caseTags(strings.TrimSuffix(textPath, ".text") + ".tags")
			var skipped []string
			for _, tag := range tags {
				if skipTags[strings.ToLower(tag)] {
					skipped = append(skipped, tag)
				}
			}
			if len(skipped) > 0 {
				t.Logf("skipping %s/%s (%s)", dir, base, strings.Join(skipped, ", "))
				continue
			}
			c := corpusCase{
				name:     dir + "/" + base,
				dir:      dir,
				base:     base,
				textPath: textPath,
				htmlPath: strings.TrimSuffix(textPath, ".text") + ".html",
				optsPath: strings.TrimSuffix(textPath, ".text") + ".opts",
			}
			if p := strings.TrimSuffix(textPath, ".text") + ".toc_html"; fileExists(p) {
				c.tocHTMLPath = p
			}
			if p := strings.TrimSuffix(textPath, ".text") + ".metadata"; fileExists(p) {
				c.metadataPath = p
			}
			cases = append(cases, c)
		}
	}
	return cases
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func (c *corpusCase) run(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("corpus case %s panicked: %v\n%s", c.name, r, debugStack())
		}
	}()
	textBytes, err := os.ReadFile(c.textPath)
	if err != nil {
		t.Fatalf("read %s: %v", c.textPath, err)
	}
	wantBytes, err := os.ReadFile(c.htmlPath)
	if err != nil {
		t.Fatalf("read %s: %v", c.htmlPath, err)
	}
	want := normHTMLFromHTML(string(wantBytes))

	opts := Options{}
	if fileExists(c.optsPath) {
		optsBytes, err := os.ReadFile(c.optsPath)
		if err != nil {
			t.Fatalf("read %s: %v", c.optsPath, err)
		}
		py, err := parsePyOpts(string(optsBytes))
		if err != nil {
			t.Fatalf("parse %s: %v", c.optsPath, err)
		}
		opts, err = optsFromPyValue(py)
		if err != nil {
			t.Fatalf("convert %s: %v", c.optsPath, err)
		}
	}

	result, err := Markdown(string(textBytes), opts)
	if err != nil {
		t.Fatalf("Markdown(%s) error: %v", c.textPath, err)
	}
	got := normHTMLFromHTML(result.HTML)
	if got != want {
		t.Errorf("corpus case %s produced the wrong HTML\n--- input (escaped) ---\n%s\n--- got (escaped) ---\n%s\n--- want (escaped) ---\n%s\n--- diff ---\n%s",
			c.name, displayString(string(textBytes)), displayString(got), displayString(want), diffStrings(want, got))
	}

	if c.tocHTMLPath != "" {
		tocBytes, err := os.ReadFile(c.tocHTMLPath)
		if err != nil {
			t.Fatalf("read %s: %v", c.tocHTMLPath, err)
		}
		wantTOC := normHTMLFromHTML(string(tocBytes))
		if result.TOCHTML == nil {
			t.Errorf("corpus case %s produced no toc_html; want:\n%s", c.name, displayString(wantTOC))
		} else {
			gotTOC := normHTMLFromHTML(*result.TOCHTML)
			if gotTOC != wantTOC {
				t.Errorf("corpus case %s produced the wrong toc_html\n--- got (escaped) ---\n%s\n--- want (escaped) ---\n%s\n--- diff ---\n%s",
					c.name, displayString(gotTOC), displayString(wantTOC), diffStrings(wantTOC, gotTOC))
			}
		}
	}

	if c.metadataPath != "" {
		metaBytes, err := os.ReadFile(c.metadataPath)
		if err != nil {
			t.Fatalf("read %s: %v", c.metadataPath, err)
		}
		var wantMeta any
		if err := json.Unmarshal(metaBytes, &wantMeta); err != nil {
			t.Fatalf("parse %s: %v", c.metadataPath, err)
		}
		if result.Metadata == nil {
			t.Errorf("corpus case %s produced no metadata; want:\n%s", c.name, string(metaBytes))
			return
		}
		if !metadataEqual(result.Metadata, wantMeta) {
			gotJSON, _ := json.MarshalIndent(canonicalizeForJSON(result.Metadata), "", "  ")
			t.Errorf("corpus case %s produced the wrong metadata\n--- got ---\n%s\n--- want ---\n%s",
				c.name, gotJSON, string(metaBytes))
		}
	}
}

// metadataEqual compares the produced metadata with the JSON-decoded
// expectation, treating ints and floats with the same value as equal.
func metadataEqual(got map[string]any, want any) bool {
	return valueEqual(canonicalizeForJSON(got), want)
}

func valueEqual(a, b any) bool {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			w, ok := bv[k]
			if !ok || !valueEqual(v, w) {
				return false
			}
		}
		return true
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i, v := range av {
			if !valueEqual(v, bv[i]) {
				return false
			}
		}
		return true
	case float64:
		bv, ok := toFloat(b)
		return ok && av == bv
	case string:
		bs, ok := b.(string)
		return ok && av == bs
	case bool:
		bb, ok := b.(bool)
		return ok && av == bb
	case nil:
		return b == nil
	}
	return false
}

func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	}
	return 0, false
}

// canonicalizeForJSON normalizes metadata values into the shapes json
// produces, so that a marshalled comparison is meaningful.
func canonicalizeForJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = canonicalizeForJSON(val)
		}
		return out
	case *orderedAnyMap:
		out := make(map[string]any, x.Len())
		for _, item := range x.Items() {
			out[item.Key] = canonicalizeForJSON(item.Val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = canonicalizeForJSON(val)
		}
		return out
	case int:
		return float64(x)
	}
	return v
}

// normHTMLFromHTML mirrors the upstream suite's norm_html_from_html: it undoes
// the random character encoding of e-mail links and normalises EOLs.
func normHTMLFromHTML(html string) string {
	html = markdownEmailLinkRe.SubFunc(html, func(m *pyre.Match) string {
		href := decodeXMLEntities(m.Group(1))
		text := decodeXMLEntities(m.Group(2))
		return "<a href=\"" + href + "\">" + text + "</a>"
	})
	return strings.ReplaceAll(html, "\r\n", "\n")
}

var markdownEmailLinkRe = pyre.MustCompile(`<a href="(.*?&#.*?)">(.*?)</a>`, 0)
var xmlEscapeRe = pyre.MustCompile(`&#(x[0-9A-Fa-f]{2,3}|[0-9]{2,3});`, 0)

func decodeXMLEntities(s string) string {
	return xmlEscapeRe.SubFunc(s, func(m *pyre.Match) string {
		esc := m.Group(1)
		if strings.HasPrefix(esc, "x") {
			n, err := strconv.ParseInt(esc[1:], 16, 32)
			if err != nil {
				return m.Text()
			}
			return string(rune(n))
		}
		n, err := strconv.Atoi(esc)
		if err != nil {
			return m.Text()
		}
		return string(rune(n))
	})
}

// displayString renders a string with escapes so that whitespace differences
// are visible in failure messages.
func displayString(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\\r\\n\r\n")
	s = strings.ReplaceAll(s, "\n", "\\n\n")
	s = strings.ReplaceAll(s, "\r", "\\r\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	s = strings.ReplaceAll(s, " ", ".")
	return s
}

// diffStrings returns a line diff between want and got.
func diffStrings(want, got string) string {
	wantLines := splitLinesKeepEnds(want)
	gotLines := splitLinesKeepEnds(got)
	if len(wantLines) > 4000 || len(gotLines) > 4000 {
		// Too big for the table below; show a plain side-by-side listing of
		// the first difference on.
		var b strings.Builder
		i := 0
		for i < len(wantLines) && i < len(gotLines) && wantLines[i] == gotLines[i] {
			i++
		}
		fmt.Fprintf(&b, "first difference at line %d\n", i+1)
		for k := i; k < len(wantLines) && k < i+10; k++ {
			fmt.Fprintf(&b, "-%s", wantLines[k])
		}
		for k := i; k < len(gotLines) && k < i+10; k++ {
			fmt.Fprintf(&b, "+%s", gotLines[k])
		}
		return b.String()
	}
	// Longest common subsequence table on the lines.
	n, m := len(wantLines), len(gotLines)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if wantLines[i] == gotLines[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var b strings.Builder
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && wantLines[i] == gotLines[j]:
			i++
			j++
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			fmt.Fprintf(&b, "+%s", gotLines[j])
			j++
		default:
			fmt.Fprintf(&b, "-%s", wantLines[i])
			i++
		}
	}
	return b.String()
}

func splitLinesKeepEnds(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i+1])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// debugStack returns the current stack for panic reporting in tests.
func debugStack() string {
	buf := make([]byte, 8192)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}
