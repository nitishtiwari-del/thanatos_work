package markdown2

import (
	"errors"
	"strings"
	"testing"
)

// TestOptionalPackageExtras checks the extras that need a third-party Python
// package: they report the same error the original raises.
func TestOptionalPackageExtras(t *testing.T) {
	tests := []struct {
		extra string
		text  string
		want  error
	}{
		{"latex", "$a$", errLatexPackage},
		{"emojis", "hi :smile:", errEmojiPackage},
	}
	for _, tt := range tests {
		_, err := Markdown(tt.text, Options{Extras: map[string]any{tt.extra: nil}})
		if !errors.Is(err, tt.want) {
			t.Errorf("Markdown with the %q extra = %v, want %v", tt.extra, err, tt.want)
		}
	}
}

func TestHeaderIDUnescapesEntities(t *testing.T) {
	// html.unescape is applied to the header text before slugifying, for
	// both named and numeric character references.
	assertMarkdown(t, "# R&#38;D", "<h1 id=\"rd\">R&#38;D</h1>\n",
		Options{Extras: map[string]any{"header-ids": nil}})
	assertMarkdown(t, "# R&#x26;D", "<h1 id=\"rd\">R&#x26;D</h1>\n",
		Options{Extras: map[string]any{"header-ids": nil}})
	assertMarkdown(t, "# R&amp;D", "<h1 id=\"rd\">R&amp;D</h1>\n",
		Options{Extras: map[string]any{"header-ids": nil}})
}

func TestWavedromWithoutPackage(t *testing.T) {
	// Without the wavedrom package the diagram is left for the browser.
	res := markdownOrFatal(t, "```wavedrom\n{ \"signal\": [] }\n```\n",
		Options{Extras: map[string]any{"wavedrom": nil}})
	want := "<script type=\"WaveDrom\">\n{ \"signal\": [] }\n</script>\n"
	if !strings.Contains(res.HTML, want) {
		t.Errorf("HTML = %q, want it to contain %q", res.HTML, want)
	}
}
