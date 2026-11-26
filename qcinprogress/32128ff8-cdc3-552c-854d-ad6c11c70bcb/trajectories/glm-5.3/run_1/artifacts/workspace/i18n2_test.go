package jinja

import "testing"

// The i18n extension follows the original's InternationalizationExtension:
// trans blocks with pluralization, the trimmed modifier, and the gettext
// callables installed with install_gettext_callables.

func i18nGettextEnv(t *testing.T) *Environment {
	t.Helper()
	env, err := NewEnvironment(Options{Extensions: []string{"jinja2.ext.i18n"}})
	if err != nil {
		t.Fatal(err)
	}
	env.InstallGettextCallables(
		func(args []Value, kw *Dict) (Value, error) {
			s, _ := ToString(args[0])
			if s == "hello" {
				return Str("hallo"), nil
			}
			return args[0], nil
		},
		func(args []Value, kw *Dict) (Value, error) {
			s, _ := ToString(args[0])
			p, _ := ToString(args[1])
			if reprOf(args[2]) == "1" {
				return Str(s), nil
			}
			return Str(p), nil
		},
		false)
	return env
}

func TestI18nTransBlocks(t *testing.T) {
	env := i18nGettextEnv(t)
	vars := NewDict()
	vars.Set(Str("count"), Int(2))
	vars.Set(Str("x"), Int(5))
	cases := map[string]string{
		"{% trans %}hello world{% endtrans %}":                                              "hello world",
		"{% trans %}a{{ x }}b{% endtrans %}":                                                "a5b",
		"{% trans count %}one apple{% pluralize %}many apples{% endtrans %}":                "many apples",
		"{% trans count %}{{ count }} apple{% pluralize %}{{ count }} apples{% endtrans %}": "2 apples",
		"{% trans n=count %}one{% pluralize %}many{% endtrans %}":                           "many",
		"{% trans count %}one{% pluralize count %}many{% endtrans %}":                       "many",
		"{% trans x=count %}one{% pluralize %}many{% endtrans %}":                           "many",
		"{% trans x %}v={{ x }}{% endtrans %}":                                              "v=5",
		"{{ _('hello') }}":                                                                  "hallo",
		"{{ gettext('hello') }}":                                                            "hallo",
		"{{ ngettext('a', 'b', 2) }}":                                                       "b",
		"{% trans trimmed %}\n  hello\n{% endtrans %}":                                      "hallo",
	}
	for src, want := range cases {
		tpl, perr := env.FromString(src, nil)
		if perr != nil {
			t.Errorf("%s => parse error %v", src, perr)
			continue
		}
		got, rerr := tpl.Render(vars)
		if rerr != nil {
			t.Errorf("%s => error %v", src, rerr)
			continue
		}
		if got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
	errCases := map[string]string{
		"{% trans %}one{% pluralize %}many{% endtrans %}":         "TemplateSyntaxError: pluralize without variables",
		"{% trans count %}one{% pluralize x %}many{% endtrans %}": "TemplateAssertionError: unknown variable 'x' for pluralization",
		"{% trans count, count %}x{% endtrans %}":                 "TemplateAssertionError: translatable variable 'count' defined twice.",
	}
	for src, want := range errCases {
		_, perr := env.FromString(src, nil)
		if perr == nil {
			t.Errorf("%s => expected error %q", src, want)
			continue
		}
		if perr.Error() != want {
			t.Errorf("%s => error %q, want %q", src, perr, want)
		}
	}
}
