package markdown2

import "testing"

// These mirror the checks of the upstream api.doctests file.

func TestAPIVersion(t *testing.T) {
	if Version == "" {
		t.Error("Version is empty, want a version string")
	}
	if VersionInfo == [3]int{} {
		t.Error("VersionInfo is zero, want the version parts")
	}
}

func TestAPIMarkdown(t *testing.T) {
	res, err := Markdown("*boo*", Options{})
	if err != nil {
		t.Fatalf("Markdown returned error: %v", err)
	}
	if want := "<p><em>boo</em></p>\n"; res.HTML != want {
		t.Errorf("Markdown(\"*boo*\") = %q, want %q", res.HTML, want)
	}
}

func TestAPIConverter(t *testing.T) {
	c, err := New(Options{})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	res, err := c.Convert("*boo*")
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}
	if want := "<p><em>boo</em></p>\n"; res.HTML != want {
		t.Errorf("Convert(\"*boo*\") = %q, want %q", res.HTML, want)
	}
	if res.TOCHTML != nil {
		t.Errorf("TOCHTML = %q, want nil", *res.TOCHTML)
	}
	if res.Metadata != nil {
		t.Errorf("Metadata = %v, want nil", res.Metadata)
	}
}

// TestAPIWithExtras covers the extras enabled by the upstream
// MarkdownWithExtras class.
func TestAPIWithExtras(t *testing.T) {
	c, err := New(Options{Extras: map[string]any{"footnotes": nil, "fenced-code-blocks": nil}})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	res, err := c.Convert("*boo*")
	if err != nil {
		t.Fatalf("Convert returned error: %v", err)
	}
	if want := "<p><em>boo</em></p>\n"; res.HTML != want {
		t.Errorf("Convert(\"*boo*\") = %q, want %q", res.HTML, want)
	}
}

func TestAPILinkPatternsRequiresArgument(t *testing.T) {
	_, err := New(Options{Extras: map[string]any{"link-patterns": nil}})
	if err == nil {
		t.Fatal("New with the link-patterns extra and no patterns = nil error, want MarkdownError")
	}
	mdErr, ok := err.(*MarkdownError)
	if !ok {
		t.Fatalf("New returned %T, want *MarkdownError", err)
	}
	want := "If the 'link-patterns' extra is used, an argument for 'link_patterns' is required"
	if mdErr.Error() != want {
		t.Errorf("error = %q, want %q", mdErr.Error(), want)
	}
}

func TestAPIInvalidSafeMode(t *testing.T) {
	c, err := New(Options{SafeMode: "bogus"})
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	_, err = c.Convert("<div>hi</div>")
	if err == nil {
		t.Fatal("Convert with an invalid safe mode = nil error, want MarkdownError")
	}
	mdErr, ok := err.(*MarkdownError)
	if !ok {
		t.Fatalf("Convert returned %T, want *MarkdownError", err)
	}
	want := "invalid value for 'safe_mode': 'bogus' (must be 'escape' or 'replace')"
	if mdErr.Error() != want {
		t.Errorf("error = %q, want %q", mdErr.Error(), want)
	}
}
