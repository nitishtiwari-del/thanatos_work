package markdown2

import (
	"testing"
)

func TestSmoke(t *testing.T) {
	cases := []struct{ in, want string }{
		{"*Hello* world", "<p><em>Hello</em> world</p>\n"},
		{"# Hi\n\ntext", "<h1>Hi</h1>\n\n<p>text</p>\n"},
		{"foo `bar` baz", "<p>foo <code>bar</code> baz</p>\n"},
		{"[link](http://x.com)", "<p><a href=\"http://x.com\">link</a></p>\n"},
	}
	for _, c := range cases {
		got, err := Markdown(c.in, Options{})
		if err != nil {
			t.Fatalf("input %q: %v", c.in, err)
		}
		if got.HTML != c.want {
			t.Errorf("input %q:\n got %q\nwant %q", c.in, got.HTML, c.want)
		}
	}
}
