package markdown2

import "testing"

// Ports of the api.doctests: the shape of the module-level API.
func TestAPIVersionAttributes(t *testing.T) {
	if Version != "2.5.6" {
		t.Errorf("Version is %q, want 2.5.6", Version)
	}
	want := [5]any{2, 5, 6, "final", 0}
	for i, v := range want {
		if VersionInfo[i] != v {
			t.Errorf("VersionInfo[%d] is %v, want %v", i, VersionInfo[i], v)
		}
	}
	if __version_info__[0] != 2 {
		t.Errorf("__version_info__ is %v", __version_info__)
	}
}

func TestAPIMarkdownFunction(t *testing.T) {
	res, err := Markdown("*boo*", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != "<p><em>boo</em></p>\n" {
		t.Errorf("got %q, want %q", res.HTML, "<p><em>boo</em></p>\n")
	}
}

func TestAPIConverterConvert(t *testing.T) {
	m, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	res, err := m.Convert("*boo*")
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != "<p><em>boo</em></p>\n" {
		t.Errorf("got %q, want %q", res.HTML, "<p><em>boo</em></p>\n")
	}
}

func TestAPIMarkdownWithExtras(t *testing.T) {
	m, err := MarkdownWithExtras()
	if err != nil {
		t.Fatal(err)
	}
	res, err := m.Convert("*boo*")
	if err != nil {
		t.Fatal(err)
	}
	if res.HTML != "<p><em>boo</em></p>\n" {
		t.Errorf("got %q, want %q", res.HTML, "<p><em>boo</em></p>\n")
	}
}
