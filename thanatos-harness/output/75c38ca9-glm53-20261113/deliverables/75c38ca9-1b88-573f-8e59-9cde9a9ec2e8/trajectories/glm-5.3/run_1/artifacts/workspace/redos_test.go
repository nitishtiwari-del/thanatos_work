package markdown2

import (
	"strings"
	"testing"
	"time"
)

// The ReDoS regression inputs from the original suite: each conversion must
// finish well inside its budget, so the matching behind it stays linear in
// the size of the input.

type redosCase struct {
	name   string
	input  string
	extras map[string]any
}

func redosCases() []redosCase {
	return []redosCase{
		{"pull_387_example_1", "[#a" + strings.Repeat(" ", 3456), nil},
		{"pull_387_example_2", "```" + strings.Repeat("\n", 3456), nil},
		{"pull_387_example_3", "-*-" + strings.Repeat(" ", 3456), nil},
		{"pull_402", strings.Repeat(" ", 100_000) + "$", nil},
		{"issue493", "**_" + strings.Repeat("*_", 38730*10) + "\x00", nil},
		{"issue_633", strings.Repeat(`<p m="1"`, 2500) + strings.Repeat(" ", 5000) + "</div", nil},
		{"issue_668", "a_b **x***y* c_d", map[string]any{"code-friendly": nil}},
		{"issue_707_unclosed_tags", strings.Repeat(`<p m="1"`, 15000), nil},
		{"issue_707_namespaced_attrs", "x <p" + strings.Repeat(" a:b=1", 40), nil},
		{"issue_707_spaced_attrs", "x <p" + strings.Repeat("  a=1", 40), nil},
		{"issue_metadata_redos", "---\nkey: -" + strings.Repeat(" ", 32000) + "\n---\n\n# hello\n", map[string]any{"metadata": nil}},
		{"issue_metadata_list_redos", "---\nitems:\n  - " + strings.Repeat(" ", 32000) + "\n---\n\n# hello\n", map[string]any{"metadata": nil}},
	}
}

func TestRedos(t *testing.T) {
	for _, c := range redosCases() {
		c := c
		t.Run(c.name, func(t *testing.T) {
			if c.extras == nil {
				c.extras = map[string]any{}
			}
			// The original runs each case in a subprocess with a 4 second
			// timeout; a direct call gets a comparable budget.
			done := make(chan struct{})
			go func() {
				defer close(done)
				if _, err := Markdown(c.input, Options{Extras: c.extras}); err != nil {
					t.Errorf("Markdown(%s) error: %v", c.name, err)
				}
			}()
			select {
			case <-done:
			case <-time.After(4 * time.Second):
				t.Errorf("%s did not finish within 4s (ReDoS regression)", c.name)
			}
		})
	}
}
