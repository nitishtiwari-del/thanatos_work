package jinja

import "testing"

// Autoescape escapes the output of every expression unless the value is
// Markup, and the {% autoescape %} tag switches it per block.

func TestAutoescapeOutput(t *testing.T) {
	vars := NewDict()
	vars.Set(Str("raw"), Str("<b>hi</b>"))
	vars.Set(Str("mk"), Markup("<b>hi</b>"))
	cases := map[string]string{
		`{{ '<b>x</b>' }}`:     "&lt;b&gt;x&lt;/b&gt;",
		`{{ raw }}`:            "&lt;b&gt;hi&lt;/b&gt;",
		`{{ mk }}`:             "<b>hi</b>",
		`{{ 1 + 1 }}`:          "2",
		`{{ raw|upper }}`:      "&lt;B&gt;HI&lt;/B&gt;",
		`{{ mk|upper }}`:       "<B>HI</B>",
		`{{ raw ~ '!' }}`:      "&lt;b&gt;hi&lt;/b&gt;!",
		`{{ mk ~ '!' }}`:       "<b>hi</b>!",
		`{{ raw + ' x' }}`:     "&lt;b&gt;hi&lt;/b&gt; x",
		`{{ mk + ' x' }}`:      "<b>hi</b> x",
		`{{ 'x ' + mk }}`:      "x &lt;b&gt;hi&lt;/b&gt;",
		`{{ raw|escape }}`:     "&lt;b&gt;hi&lt;/b&gt;",
		`{{ mk|escape }}`:      "<b>hi</b>",
		`{{ mk|forceescape }}`: "&lt;b&gt;hi&lt;/b&gt;",
		`{{ mk is escaped }},{{ raw is escaped }}`: "True,False",
		`{{ mk == '<b>hi</b>' }}`:                  "True",
		`{{ raw|safe }}`:                           "<b>hi</b>",
		// do_title splits on [-\s({[<]+ and titlecases the first
		// letter of each part, unlike str.title
		`{{ mk|title }}`: "&lt;B&gt;hi&lt;/b&gt;",
		// do_replace and Markup.replace escape the replacement text
		`{{ mk|replace('<', '&') }}`:  "&amp;b>hi&amp;/b>",
		`{{ raw|replace('<', '&') }}`: "&amp;b&gt;hi&amp;/b&gt;",
		`{{ mk.replace('<', '&') }}`:  "&amp;b>hi&amp;/b>",
		`{{ mk|replace(raw, 'x') }}`:  "x",
		`{{ [1, 2]|join('<') }}`:      "1&lt;2",
		`{{ mk|replace('<b>', mk) }}`: "<b>hi</b>hi</b>",
	}
	for src, want := range cases {
		got, err := renderT(t, Options{Autoescape: true}, src, vars)
		if err != nil {
			t.Errorf("%s => error %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
	autoTag := map[string]string{
		`{% autoescape false %}{{ raw }}{% endautoescape %}`: "<b>hi</b>",
		`{% autoescape false %}{{ mk }}{% endautoescape %}`:  "<b>hi</b>",
		`{% autoescape true %}{{ raw }}{% endautoescape %}`:  "&lt;b&gt;hi&lt;/b&gt;",
	}
	for src, want := range autoTag {
		got, err := renderT(t, Options{Autoescape: true}, src, vars)
		if err != nil {
			t.Errorf("%s => error %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
	// without autoescape the tag can turn it on
	plainCases := map[string]string{
		`{{ raw }}`:                                          "<b>hi</b>",
		`{{ mk }}`:                                           "<b>hi</b>",
		`{{ raw|escape }}`:                                   "&lt;b&gt;hi&lt;/b&gt;",
		`{{ raw|replace('<', '&') }}`:                        "&b>hi&/b>",
		`{{ mk.replace('<', '&') }}`:                         "&amp;b>hi&amp;/b>",
		`{{ mk|replace('<', '&') }}`:                         "&b>hi&/b>",
		`{{ [mk, raw]|join(', ') }}`:                         "<b>hi</b>, <b>hi</b>",
		`{{ [1, 2]|join('<') }}`:                             "1<2",
		`{% autoescape true %}{{ raw }}{% endautoescape %}`:  "&lt;b&gt;hi&lt;/b&gt;",
		`{% autoescape false %}{{ raw }}{% endautoescape %}`: "<b>hi</b>",
	}
	for src, want := range plainCases {
		got, err := renderT(t, Options{}, src, vars)
		if err != nil {
			t.Errorf("%s => error %v", src, err)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
}

// select_autoescape turns autoescaping on by template name.

func TestSelectAutoescape(t *testing.T) {
	loader := DictLoader(map[string]string{
		"a.html": "{{ v }}",
		"a.xml":  "{{ v }}",
		"a.txt":  "{{ v }}",
		"a.md":   "{{ v }}",
	})
	env, err := NewEnvironment(Options{
		AutoescapeSelect: &SelectAutoescape{
			EnabledExtensions:  []string{"html", "xml"},
			DisabledExtensions: []string{"txt"},
			DefaultForString:   true,
			Default:            false,
		},
		Loader: loader,
	})
	if err != nil {
		t.Fatal(err)
	}
	vars := NewDict()
	vars.Set(Str("v"), Str("<b>"))
	for _, tc := range []struct{ name, want string }{
		{"a.html", "&lt;b&gt;"},
		{"a.xml", "&lt;b&gt;"},
		{"a.txt", "<b>"},
		{"a.md", "<b>"},
	} {
		tm, err := env.GetTemplate(tc.name, nil)
		if err != nil {
			t.Fatal(err)
		}
		out, err := tm.Render(vars)
		if err != nil {
			t.Fatal(err)
		}
		if out != tc.want {
			t.Errorf("%s got %q want %q", tc.name, out, tc.want)
		}
	}
	// from_string uses default_for_string
	tm, err := env.FromString("{{ v }}", nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := tm.Render(vars)
	if err != nil {
		t.Fatal(err)
	}
	if out != "&lt;b&gt;" {
		t.Errorf("from_string got %q want escaped", out)
	}
}
