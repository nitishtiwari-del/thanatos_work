package markdown2

import (
	"strings"
	"testing"
	"time"
)

// These inputs used to make the converter take super-linear time. Each one
// must still convert quickly.
var redosCases = []struct {
	name   string
	input  func() string
	extras map[string]any
}{
	{ // https://github.com/trentm/python-markdown2/pull/387
		name:  "pull_387_example_1",
		input: func() string { return "[#a" + strings.Repeat(" ", 3456) },
	},
	{
		name:  "pull_387_example_2",
		input: func() string { return "```" + strings.Repeat("\n", 3456) },
	},
	{
		name:  "pull_387_example_3",
		input: func() string { return "-*-" + strings.Repeat(" ", 3456) },
	},
	{ // https://github.com/trentm/python-markdown2/pull/402
		name:  "pull_402",
		input: func() string { return strings.Repeat(" ", 100_000) + "$" },
	},
	{ // https://github.com/trentm/python-markdown2/issues/493
		name:  "issue493",
		input: func() string { return "**_" + strings.Repeat("*_", 38730*10) + "\x00" },
	},
	{ // https://github.com/trentm/python-markdown2/issues/633
		name:  "issue_633",
		input: func() string { return strings.Repeat(`<p m="1"`, 2500) + strings.Repeat(" ", 5000) + "</div" },
	},
	{ // https://github.com/trentm/python-markdown2/issues/668
		name:   "issue_668",
		input:  func() string { return "a_b **x***y* c_d" },
		extras: map[string]any{"code-friendly": nil},
	},
	{ // https://github.com/trentm/python-markdown2/issues/707
		name:  "issue_707_unclosed_tags",
		input: func() string { return strings.Repeat(`<p m="1"`, 15000) },
	},
	{
		name:  "issue_707_namespaced_attrs",
		input: func() string { return "x <p" + strings.Repeat(" a:b=1", 40) },
	},
	{
		name:  "issue_707_spaced_attrs",
		input: func() string { return "x <p" + strings.Repeat("  a=1", 40) },
	},
	{
		name:   "issue_metadata_redos",
		input:  func() string { return "---\nkey: -" + strings.Repeat(" ", 32000) + "\n---\n\n# hello\n" },
		extras: map[string]any{"metadata": nil},
	},
	{
		name:   "issue_metadata_list_redos",
		input:  func() string { return "---\nitems:\n  - " + strings.Repeat(" ", 32000) + "\n---\n\n# hello\n" },
		extras: map[string]any{"metadata": nil},
	},
}

func TestReDoS(t *testing.T) {
	const limit = 20 * time.Second
	for _, tc := range redosCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan error, 1)
			start := time.Now()
			go func() {
				_, err := Markdown(tc.input(), Options{Extras: tc.extras})
				done <- err
			}()
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("Markdown(%s) returned error: %v", tc.name, err)
				}
				t.Logf("%s converted in %v", tc.name, time.Since(start))
			case <-time.After(limit):
				t.Fatalf("Markdown(%s) did not finish within %v", tc.name, limit)
			}
		})
	}
}
