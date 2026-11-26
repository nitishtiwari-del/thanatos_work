package nunjucks

import (
	"regexp"
	"testing"

	"github.com/mozilla/nunjucks/internal/jsval"
)

// TestFailedCallsAreReported checks that a call to something that is not a
// function names the expression that produced it.
func TestFailedCallsAreReported(t *testing.T) {
	cases := []struct {
		tmpl  string
		match string
	}{
		{tmpl: `{{ foo("cvan") }}`, match: "Unable to call `foo`, which is undefined"},
		{tmpl: `{{ foo["bar"]("cvan") }}`, match: `foo\["bar"\]`},
		{tmpl: `{{ foo.bar("second call") }}`, match: `foo\["bar"\]`},
		{tmpl: `{{ foo.barThatIsLongerThanTen() }}`, match: `foo\["barThatIsLongerThanTen"\]`},
		{tmpl: `{{ foo.bar("multiple", "args") }}`, match: `foo\["bar"\]`},
		{tmpl: `{{ foo.bar.zip("multiple", "args") }}`, match: `foo\["bar"\]\["zip"\]`},
	}
	for _, c := range cases {
		got := renderError(t, c.tmpl, "")
		if !regexp.MustCompile(c.match).MatchString(got) {
			t.Errorf("render %q: got %q, want a match of %q", c.tmpl, got, c.match)
		}
	}
}

// TestUndefinedMacroArgument checks that a macro may be called with a value
// that is not there.
func TestUndefinedMacroArgument(t *testing.T) {
	got := render(t, `{% macro foo(bar, baz) %}{{ bar }} {{ baz }}{% endmacro %}`+
		`{{ foo("hello", nosuchvar) }}`, "")
	if want := "hello "; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestContextReadsOwnValuesOnly checks that a name is read from the values of
// the context and not from somewhere else.
func TestContextReadsOwnValuesOnly(t *testing.T) {
	got := render(t, "{{ payload }}", `{"payload": "function(){ return 1+2; }()"}`)
	if want := "function(){ return 1+2; }()"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestFrame checks the frame, which keeps the variables of a render and
// creates the nested objects a dotted name needs.
func TestFrame(t *testing.T) {
	frame := newFrame()
	frame.Set("a", "one", false)
	if got := frame.Lookup("a"); got != "one" {
		t.Errorf("got %v, want one", got)
	}

	frame.Set("loop.index", float64(1), false)
	loop, ok := frame.Lookup("loop").(*jsval.Object)
	if !ok {
		t.Fatalf("the nested object was not created: %v", frame.Lookup("loop"))
	}
	if got := loop.Get("index"); got != float64(1) {
		t.Errorf("got %v, want 1", got)
	}

	child := frame.Push(false)
	child.Set("b", "two", false)
	if got := child.Lookup("a"); got != "one" {
		t.Errorf("a child frame does not read its parent: %v", got)
	}
	if got := frame.Lookup("b"); !jsval.IsUndefined(got) {
		t.Errorf("a write to a child frame reached its parent: %v", got)
	}
	if got := child.Pop(); got != frame {
		t.Error("popping a frame does not return its parent")
	}

	// A write that resolves upwards reaches the frame that holds the name.
	grandchild := child.Push(false)
	grandchild.Set("a", "changed", true)
	if got := frame.Lookup("a"); got != "changed" {
		t.Errorf("got %v, want changed", got)
	}
}

// TestSafeStringIsNotEscapedAgain checks the value that marks safe output.
func TestSafeStringIsNotEscapedAgain(t *testing.T) {
	got := render(t, `{{ "<b>"|safe }}{{ "<b>" }}`, "")
	if want := "<b>&lt;b&gt;"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
