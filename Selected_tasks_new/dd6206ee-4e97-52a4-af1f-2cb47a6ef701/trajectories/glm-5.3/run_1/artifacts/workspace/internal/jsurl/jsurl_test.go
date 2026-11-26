package jsurl

import "testing"

// The cases come from the URL shapes the original servers parse.
func TestParseMatchesNode(t *testing.T) {
	cases := []struct {
		in                 string
		protocol, host     string
		port, path, origin string
		href               string
		user, pass         string
	}{
		{"http://[::1]/x", "http:", "[::1]", "", "/x", "http://[::1]", "http://[::1]/x", "", ""},
		{"http://[::1]:8080/x", "http:", "[::1]", "8080", "/x", "http://[::1]:8080", "http://[::1]:8080/x", "", ""},
		{"http://EXAMPLE.com:80/a/../b?q#f", "http:", "example.com", "", "/b", "http://example.com", "http://example.com/b?q#f", "", ""},
		{"https://x.com", "https:", "x.com", "", "/", "https://x.com", "https://x.com/", "", ""},
		{"ftp://public.example/", "ftp:", "public.example", "", "/", "ftp://public.example", "ftp://public.example/", "", ""},
		{"http://user:pw@public.example/", "http:", "public.example", "", "/", "http://public.example", "http://user:pw@public.example/", "user", "pw"},
		{"mailto:a@b.c", "mailto:", "", "", "a@b.c", "null", "mailto:a@b.c", "", ""},
		{"https://x.com:443/", "https:", "x.com", "", "/", "https://x.com", "https://x.com/", "", ""},
	}
	for _, c := range cases {
		u, err := ParseURL(c.in)
		if err != nil {
			t.Fatalf("ParseURL(%q): %v", c.in, err)
		}
		if u.Protocol() != c.protocol || u.Host != c.host || u.Port != c.port || u.Path != c.path || u.Origin() != c.origin || u.String() != c.href || u.Username != c.user || u.Password != c.pass {
			t.Fatalf("ParseURL(%q) = %+v, want %s %s %s %s %s %s", c.in, u, c.protocol, c.host, c.port, c.path, c.origin, c.href)
		}
	}
}

func TestParseRejects(t *testing.T) {
	for _, in := range []string{"not a url", "http://", "http://:80/", "http://[::1%25eth0]/", "://x/", "http://ex ample/"} {
		if _, err := ParseURL(in); err == nil {
			t.Fatalf("ParseURL(%q) succeeded, want failure", in)
		}
	}
}

func TestPathNormalisation(t *testing.T) {
	cases := map[string]string{
		"/a/../b": "/b", "/a/./b": "/a/b", "/a/b/..": "/a/",
		"/a//b": "/a//b", "/a/../": "/", "/../x": "/x", "/a/..": "/",
	}
	for in, want := range cases {
		u, err := ParseURL("http://x.com" + in)
		if err != nil {
			t.Fatalf("ParseURL(%q): %v", in, err)
		}
		if u.Path != want {
			t.Fatalf("ParseURL(%q).Path = %q, want %q", in, u.Path, want)
		}
	}
}

func TestResolveRelative(t *testing.T) {
	base, err := ParseURL("https://public.example/redirect")
	if err != nil {
		t.Fatalf("base: %v", err)
	}
	u, err := Parse("/final", base)
	if err != nil {
		t.Fatalf("Parse relative: %v", err)
	}
	if u.String() != "https://public.example/final" {
		t.Fatalf("relative resolution = %q, want https://public.example/final", u.String())
	}
	u2, err := Parse("http://127.0.0.1/admin", base)
	if err != nil || u2.String() != "http://127.0.0.1/admin" {
		t.Fatalf("absolute resolution = %v %q", err, u2)
	}
}
