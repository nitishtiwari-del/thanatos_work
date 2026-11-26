package jinja

import "testing"

// The i18n extension's gettext globals behave like the original for
// both the old and the new style, and trans blocks trim only when
// asked to.

func i18nEnv(t *testing.T, newstyle bool) *Environment {
	t.Helper()
	env, err := NewEnvironment(Options{Extensions: []string{"jinja2.ext.i18n"}})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	env.InstallNullTranslations(newstyle)
	return env
}

func renderGettext(t *testing.T, env *Environment, src string, vars *Dict) string {
	t.Helper()
	tpl, err := env.FromString(src, nil)
	if err != nil {
		t.Errorf("%s => parse error %v", src, err)
		return ""
	}
	out, rerr := tpl.Render(vars)
	if rerr != nil {
		e := rerr.(*Error)
		return e.Class + ": " + e.Message
	}
	return out
}

func TestI18nNullTranslations(t *testing.T) {
	oldstyle := i18nEnv(t, false)
	newstyle := i18nEnv(t, true)
	cases := []struct {
		src    string
		oldOut string
		newOut string
	}{
		{`{{ gettext('Hello') }}`, "Hello", "Hello"},
		{`{{ _('Hello') }}`, "Hello", "Hello"},
		{`{{ gettext('Hello %(name)s', name='World') }}`,
			"TypeError: gettext() got an unexpected keyword argument 'name'", "Hello World"},
		{`{{ ngettext('%(n)s item', '%(n)s items', 2) }}`,
			"%(n)s items", "KeyError: 'n'"},
		{`{{ ngettext('%(num)s item', '%(num)s items', 2) }}`,
			"%(num)s items", "2 items"},
		{`{{ pgettext('ctx', 'Hello') }}`, "Hello", "Hello"},
		{`{{ npgettext('ctx', '%(num)s item', '%(num)s items', 2) }}`,
			"%(num)s items", "2 items"},
		{`{% trans %}Hello{% endtrans %}`, "Hello", "Hello"},
		{`{% trans name='World' %}Hello {{ name }}{% endtrans %}`, "Hello World", "Hello World"},
		{`{% trans n=2 %}{{ n }} item{% pluralize %}{{ n }} items{% endtrans %}`,
			"2 items", "2 items"},
		{`{% trans n=1 %}{{ n }} item{% pluralize %}{{ n }} items{% endtrans %}`,
			"1 item", "1 item"},
		{`{% trans trimmed name='World' %}Hello   {{ name }}{% endtrans %}`,
			"Hello   World", "Hello   World"},
		{"{% trans trimmed name='World' %}Hello\n  {{ name }}\n{% endtrans %}",
			"Hello World", "Hello World"},
	}
	for _, c := range cases {
		if got := renderGettext(t, oldstyle, c.src, nil); got != c.oldOut {
			t.Errorf("oldstyle %s\n  got  %q\n  want %q", c.src, got, c.oldOut)
		}
		if got := renderGettext(t, newstyle, c.src, nil); got != c.newOut {
			t.Errorf("newstyle %s\n  got  %q\n  want %q", c.src, got, c.newOut)
		}
	}
}

func TestI18nDoAndLoopControls(t *testing.T) {
	env, err := NewEnvironment(Options{
		Extensions: []string{"jinja2.ext.i18n", "jinja2.ext.do", "jinja2.ext.loopcontrols"},
	})
	if err != nil {
		t.Fatalf("NewEnvironment: %v", err)
	}
	cases := map[string]string{
		"{% for i in [1,2,3,4,5] %}{% if i == 3 %}{% break %}{% endif %}{{ i }}{% endfor %}":    "12",
		"{% for i in [1,2,3,4,5] %}{% if i == 2 %}{% continue %}{% endif %}{{ i }}{% endfor %}": "1345",
		"{% do [1,2].append(3) %}ok":                            "ok",
		"{% set l = [] %}{% do l.append(1) %}{{ l|join(',') }}": "1",
	}
	for src, want := range cases {
		if got := renderGettext(t, env, src, nil); got != want {
			t.Errorf("%s\n  got  %q\n  want %q", src, got, want)
		}
	}
}
