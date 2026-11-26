package markdown2

import (
	"strings"
	"testing"
	"time"
)

// Ports of test_redos.py: inputs that used to trigger catastrophic
// backtracking in the original. Each must convert well within the budget.
func TestReDoS(t *testing.T) {
	cases := []struct {
		name   string
		text   string
		extras map[string]any
	}{
		// https://github.com/trentm/python-markdown2/pull/387
		{"pull_387_example_1", "[#a" + strings.Repeat(" ", 3456), nil},
		{"pull_387_example_2", "```" + strings.Repeat("\n", 3456), nil},
		{"pull_387_example_3", "-*-" + strings.Repeat(" ", 3456), nil},
		// https://github.com/trentm/python-markdown2/pull/402
		{"pull_402", strings.Repeat(" ", 100_000) + "$", nil},
		// https://github.com/trentm/python-markdown2/issues/493
		{"issue493", "**_" + strings.Repeat("*_", 38730*10) + "\x00", nil},
		// https://github.com/trentm/python-markdown2/issues/633
		{"issue_633", strings.Repeat(`<p m="1"`, 2500) + strings.Repeat(" ", 5000) + "</div", nil},
		// https://github.com/trentm/python-markdown2/issues/668
		{"issue_668", `a_b **x***y* c_d`, map[string]any{"code-friendly": nil}},
		// https://github.com/trentm/python-markdown2/issues/707
		{"issue_707_unclosed_tags", strings.Repeat(`<p m="1"`, 15000), nil},
		{"issue_707_namespaced_attrs", "x <p" + strings.Repeat(" a:b=1", 40), nil},
		{"issue_707_spaced_attrs", "x <p" + strings.Repeat("  a=1", 40), nil},
		{"issue_metadata_redos", "---\nkey: -" + strings.Repeat(" ", 32000) + "\n---\n\n# hello\n", map[string]any{"metadata": nil}},
		{"issue_metadata_list_redos", "---\nitems:\n  - " + strings.Repeat(" ", 32000) + "\n---\n\n# hello\n", map[string]any{"metadata": nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Now()
			if _, err := Markdown(tc.text, Options{Extras: tc.extras}); err != nil {
				t.Fatalf("input %q: %v", tc.name, err)
			}
			if d := time.Since(start); d > 10*time.Second {
				t.Errorf("input %s took %.2fs: too slow", tc.name, d.Seconds())
			}
		})
	}
}
