package markdown2

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/trentm/python-markdown2/internal/pyre"
)

// caseDirs are the directories of ".text"/".html" case pairs run by the
// upstream suite.
var caseDirs = []string{
	"tm-cases",
	"markdowntest-cases",
	"php-markdown-cases",
	"php-markdown-extra-cases",
}

// skipTags are the tags of cases the suite does not run: known failures and
// cases needing optional Python packages that are not installed.
var skipTags = map[string]bool{
	"knownfailure": true,
	"pygments":     true,
	"wavedrom":     true,
	"latex2mathml": true,
	"emoji":        true,
}

// pythonLambdas maps the Python callables used as link-pattern replacements
// in the case fixtures to their Go equivalent.
var pythonLambdas = map[string]func(*pyre.Match) string{
	`lambda m: "http://www.python.org/dev/peps/pep-%04d/" % int(m.group(1))`: func(m *pyre.Match) string {
		n, err := strconv.Atoi(m.Group(1))
		if err != nil {
			return ""
		}
		return fmt.Sprintf("http://www.python.org/dev/peps/pep-%04d/", n)
	},
}

func TestCases(t *testing.T) {
	for _, dir := range caseDirs {
		dir := dir
		t.Run(dir, func(t *testing.T) {
			paths, err := filepath.Glob(filepath.Join("test", dir, "*.text"))
			if err != nil {
				t.Fatalf("glob %s: %v", dir, err)
			}
			if len(paths) == 0 {
				t.Fatalf("no cases found in test/%s", dir)
			}
			for _, textPath := range paths {
				name := strings.TrimSuffix(filepath.Base(textPath), ".text")
				t.Run(name, func(t *testing.T) { runCase(t, textPath) })
			}
		})
	}
}

func runCase(t *testing.T, textPath string) {
	t.Helper()
	base := strings.TrimSuffix(textPath, ".text")

	if tags, err := readTags(base + ".tags"); err != nil {
		t.Fatalf("%s: %v", base+".tags", err)
	} else {
		for _, tag := range tags {
			if skipTags[tag] {
				t.Skipf("case %s is tagged %q", filepath.Base(base), tag)
			}
		}
	}

	text, err := os.ReadFile(textPath)
	if err != nil {
		t.Fatalf("read %s: %v", textPath, err)
	}
	expected, err := os.ReadFile(base + ".html")
	if err != nil {
		t.Fatalf("read %s: %v", base+".html", err)
	}

	opts, lambdas, err := loadOpts(base + ".opts")
	if err != nil {
		t.Fatalf("%s: %v", base+".opts", err)
	}

	conv, err := New(opts)
	if err != nil {
		t.Fatalf("%s: New(%+v) returned error: %v", textPath, opts, err)
	}
	for i, fn := range lambdas {
		conv.linkPatterns[i].fn = fn
	}

	result, err := conv.Convert(string(text))
	if err != nil {
		t.Fatalf("%s: Convert returned error: %v", textPath, err)
	}

	if got, want := normHTML(result.HTML), normHTML(string(expected)); got != want {
		t.Errorf("%s: HTML mismatch\ninput:\n%s\n--- got ---\n%s\n--- want (%s) ---\n%s",
			textPath, string(text), got, base+".html", want)
	}

	if tocExpected, err := os.ReadFile(base + ".toc_html"); err == nil {
		if result.TOCHTML == nil {
			t.Errorf("%s: toc_html is nil, want %q", textPath, string(tocExpected))
		} else if got, want := normHTML(*result.TOCHTML), normHTML(string(tocExpected)); got != want {
			t.Errorf("%s: toc_html mismatch\n--- got ---\n%s\n--- want (%s) ---\n%s",
				textPath, got, base+".toc_html", want)
		}
	} else if !os.IsNotExist(err) {
		t.Fatalf("read %s: %v", base+".toc_html", err)
	}

	if metaExpected, err := os.ReadFile(base + ".metadata"); err == nil {
		var want map[string]any
		if err := json.Unmarshal(metaExpected, &want); err != nil {
			t.Fatalf("parse %s: %v", base+".metadata", err)
		}
		if !reflect.DeepEqual(result.Metadata, want) {
			t.Errorf("%s: metadata mismatch\n got: %#v\nwant (%s): %#v",
				textPath, result.Metadata, base+".metadata", want)
		}
	} else if !os.IsNotExist(err) {
		t.Fatalf("read %s: %v", base+".metadata", err)
	}
}

func readTags(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var tags []string
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "#"); i >= 0 { // allow comments in .tags files
			line = line[:i]
		}
		tags = append(tags, strings.Fields(line)...)
	}
	return tags, nil
}

// loadOpts reads a case's ".opts" file into Options, along with any Go
// replacements for Python lambdas, keyed by link pattern index.
func loadOpts(path string) (Options, map[int]func(*pyre.Match) string, error) {
	var opts Options
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return opts, nil, nil
		}
		return opts, nil, err
	}
	value, err := parsePyLiteral(string(data))
	if err != nil {
		return opts, nil, err
	}
	dict, ok := value.(map[string]any)
	if !ok {
		return opts, nil, fmt.Errorf("opts is %T, want a dict", value)
	}

	lambdas := map[int]func(*pyre.Match) string{}
	for key, v := range dict {
		switch key {
		case "html4tags":
			opts.HTML4Tags, _ = v.(bool)
		case "tab_width":
			if n, ok := toInt(v); ok {
				opts.TabWidth = n
			}
		case "safe_mode":
			switch sm := v.(type) {
			case bool:
				if sm {
					opts.SafeMode = "replace"
				}
			case string:
				opts.SafeMode = sm
			}
		case "use_file_vars":
			opts.UseFileVars, _ = v.(bool)
		case "cli":
			opts.CLI, _ = v.(bool)
		case "footnote_title":
			opts.FootnoteTitle, _ = v.(string)
		case "footnote_return_symbol":
			opts.FootnoteReturnSymbol, _ = v.(string)
		case "extras":
			opts.Extras, err = extrasFromValue(v)
			if err != nil {
				return opts, nil, err
			}
		case "link_patterns":
			patterns, ok := v.([]any)
			if !ok {
				return opts, nil, fmt.Errorf("link_patterns is %T, want a list", v)
			}
			for i, entry := range patterns {
				pair, ok := entry.([]any)
				if !ok || len(pair) != 2 {
					return opts, nil, fmt.Errorf("link_patterns[%d] is not a 2-tuple", i)
				}
				spec, ok := pair[0].(regexSpec)
				if !ok {
					return opts, nil, fmt.Errorf("link_patterns[%d] pattern is %T", i, pair[0])
				}
				lp := LinkPattern{Pattern: "/" + spec.pattern + "/" + spec.flags}
				switch href := pair[1].(type) {
				case string:
					lp.Href = href
				case lambdaSpec:
					fn, ok := pythonLambdas[href.src]
					if !ok {
						return opts, nil, fmt.Errorf("no Go equivalent for lambda %q", href.src)
					}
					lambdas[i] = fn
				default:
					return opts, nil, fmt.Errorf("link_patterns[%d] href is %T", i, pair[1])
				}
				opts.LinkPatterns = append(opts.LinkPatterns, lp)
			}
		default:
			return opts, nil, fmt.Errorf("unsupported option %q", key)
		}
	}
	return opts, lambdas, nil
}

func extrasFromValue(v any) (map[string]any, error) {
	switch e := v.(type) {
	case []any:
		out := map[string]any{}
		for _, item := range e {
			name, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("extra %v is %T, want a string", item, item)
			}
			out[name] = nil
		}
		return out, nil
	case map[string]any:
		return e, nil
	}
	return nil, fmt.Errorf("extras is %T, want a list or dict", v)
}

var (
	xmlEscapeRe         = pyre.MustCompile(`&#(x[0-9A-Fa-f]{2,3}|[0-9]{2,3});`, 0)
	markdownEmailLinkRe = pyre.MustCompile(`<a href="(.*?&#.*?)">(.*?)</a>`, pyre.Unicode)
)

// normHTML undoes the randomised obfuscation of email links and normalises
// line endings, like the upstream suite's norm_html_from_html.
func normHTML(html string) string {
	html = markdownEmailLinkRe.ReplaceFunc(html, -1, func(m *pyre.Match) string {
		href := xmlEscapeRe.ReplaceFunc(m.Group(1), -1, xmlEscapeSub)
		text := xmlEscapeRe.ReplaceFunc(m.Group(2), -1, xmlEscapeSub)
		return fmt.Sprintf(`<a href="%s">%s</a>`, href, text)
	})
	return strings.ReplaceAll(html, "\r\n", "\n")
}

func xmlEscapeSub(m *pyre.Match) string {
	escape := m.Group(1)
	if escape[0] == 'x' {
		n, err := strconv.ParseInt(escape[1:], 16, 32)
		if err != nil {
			return m.Group(0)
		}
		return string(rune(n))
	}
	n, err := strconv.Atoi(escape)
	if err != nil {
		return m.Group(0)
	}
	return string(rune(n))
}
