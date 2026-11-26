package twig

import "testing"

func TestStringFilters(t *testing.T) {
	cases := []struct {
		template string
		want     string
	}{
		{"{{ 'hello world'|upper }}", "HELLO WORLD"},
		{"{{ 'HELLO'|lower }}", "hello"},
		{"{{ 'hello world'|capitalize }}", "Hello world"},
		{"{{ 'hello world'|title }}", "Hello World"},
		{"{{ 'straße'|upper }}", "STRASSE"},
		{"{{ 'ΣΑΣ'|lower }}", "σας"},
		{"{{ 'ﬁn'|upper }}", "FIN"},
		{"{{ 'héllo'|length }}", "5"},
		{"{{ 'abc'|reverse }}", "cba"},
		{"{{ '  pad  '|trim }}|", "pad|"},
		{"{{ 'xxaxx'|trim('x') }}", "a"},
		{"{{ 'abcdef'|truncate(3) }}", "abc..."},
		{"{{ 'abc def ghi'|truncate(5, true) }}", "abc def..."},
		{"{{ 'abc'|truncate(5) }}", "abc"},
		{"{{ 'a-b'|replace({'-': '+'}) }}", "a+b"},
		{"{{ 'a,b,c'|split(',')|json_encode }}", `["a","b","c"]`},
		{"{{ 'aabbcc'|split('', 2)|json_encode }}", `["aa","bb","cc"]`},
		{"{{ 'one,two,three'|split(',', 2)|json_encode }}", `["one","two,three"]`},
		{"{{ '<p>a</p>'|striptags }}", "a"},
		{"{{ '<p>a</p><b>b</b>'|striptags('<b>') }}", "a<b>b</b>"},
		{"{{ 'a\nb'|nl2br }}", "a<br />\nb"},
		{"{{ 'a b'|url_encode }}", "a%20b"},
		{"{{ 'a=b&c'|url_encode }}", "a%3Db%26c"},
		{"{{ '%s-%s'|format('a', 'b') }}", "a-b"},
		{"{{ '%05.2f'|format(3.14159) }}", "03.14"},
		{"{{ '%d'|format('12abc') }}", "0"},
		{"{{ 'abc'|slice(1) }}", "bc"},
		{"{{ 'abc'|slice(1, 1) }}", "b"},
		{"{{ 'abc'|slice(-2) }}", "bc"},
		{"{{ 'abc'|first }}{{ 'abc'|last }}", "ac"},
		{"{{ 'a'|default('b') }}{{ ''|default('b') }}", "ab"},
		{"{{ ' <b> x </b> '|spaceless }}", "<b> x </b>"},
	}

	for _, c := range cases {
		if got := mustRender(t, c.template, "{}", Options{}); got != c.want {
			t.Errorf("%s = %q, want %q", c.template, got, c.want)
		}
	}
}

func TestArrayFilters(t *testing.T) {
	const ctx = `{"items":[3,1,2],"obj":{"b":2,"a":1},"words":["b","a"]}`

	cases := []struct {
		template string
		want     string
	}{
		{"{{ items|length }}{{ obj|length }}", "32"},
		{"{{ items|sort|json_encode }}", "[1,2,3]"},
		{"{{ words|sort|json_encode }}", `["a","b"]`},
		{"{{ obj|sort|json_encode }}", `{"a":1,"b":2}`},
		{"{{ items|reverse|json_encode }}", "[2,1,3]"},
		{"{{ obj|keys|json_encode }}", `["b","a"]`},
		{"{{ items|join('-') }}", "3-1-2"},
		{"{{ obj|join(',') }}", "2,1"},
		{"{{ items|first }}{{ items|last }}", "32"},
		{"{{ items|merge([9])|json_encode }}", "[3,1,2,9]"},
		{"{{ obj|merge({c: 3})|json_encode }}", `{"b":2,"a":1,"c":3}`},
		{"{{ items|batch(2)|json_encode }}", "[[3,1],[2]]"},
		{"{{ items|batch(2, 0)|json_encode }}", "[[3,1],[2]]"},
		{"{{ items|slice(1, 2)|json_encode }}", "[1,2]"},
		{"{{ items|json_encode }}", "[3,1,2]"},
		{"{{ obj|json_encode }}", `{"b":2,"a":1}`},
		{"{{ {a: [1, {b: null}]}|json_encode }}", `{"a":[1,{"b":null}]}`},
		{"{{ items|keys|json_encode }}", `["0","1","2"]`},
	}

	for _, c := range cases {
		if got := mustRender(t, c.template, ctx, Options{}); got != c.want {
			t.Errorf("%s = %q, want %q", c.template, got, c.want)
		}
	}
}

func TestNumberFilters(t *testing.T) {
	cases := []struct {
		template string
		want     string
	}{
		{"{{ 1.5|round }}{{ 2.5|round }}{{ (-1.5)|round }}", "23-2"},
		{"{{ 2.835|round(2) }}", "2.84"},
		{"{{ 1241757|round(-3) }}", "1242000"},
		{"{{ 1.95|round(1, 'floor') }}", "1.9"},
		{"{{ 1.11|round(1, 'ceil') }}", "1.2"},
		{"{{ 1234567.891|number_format(2) }}", "1,234,567.89"},
		{"{{ 1234567.891|number_format(2, ',', '.') }}", "1.234.567,89"},
		{"{{ 1234.5678|number_format }}", "1,235"},
		{"{{ (-1234.5)|number_format(0) }}", "-1,234"},
		{"{{ (-5)|abs }}{{ 5|abs }}", "55"},
		{"{{ 0.1 + 0.7 }}", "0.7999999999999999"},
		{"{{ 1000000000000000000000 * 1000 }}", "1e+24"},
		{"{{ 1/0 }}{{ -1/0 }}{{ 0/0 }}", "Infinity-InfinityNaN"},
	}

	for _, c := range cases {
		if got := mustRender(t, c.template, "{}", Options{}); got != c.want {
			t.Errorf("%s = %q, want %q", c.template, got, c.want)
		}
	}
}

func TestEscapeFilter(t *testing.T) {
	const ctx = `{"v":"<a>&\"'\u00e9"}`

	cases := []struct {
		template string
		want     string
	}{
		{"{{ v|escape }}", "&lt;a&gt;&amp;&quot;&#039;é"},
		{"{{ v|escape('js') }}", `\u003Ca\u003E\u0026\u0022\u0027\u00E9`},
		{"{{ v|escape('css') }}", `\3C a\3E \26 \22 \27 \E9 `},
		{"{{ v|escape('url') }}", "%3Ca%3E%26%22%27%C3%A9"},
		{"{{ v|escape('html_attr') }}", "&lt;a&gt;&amp;&quot;&#x27;&#x00E9;"},
		{"{{ v|e }}", "&lt;a&gt;&amp;&quot;&#039;é"},
	}

	for _, c := range cases {
		if got := mustRender(t, c.template, ctx, Options{}); got != c.want {
			t.Errorf("%s = %q, want %q", c.template, got, c.want)
		}
	}
}

func TestDateFilter(t *testing.T) {
	const ctx = `{"ts":1609459199,"str":"2021-06-15 12:30:45"}`

	cases := []struct {
		template string
		want     string
	}{
		{"{{ ts|date('Y-m-d H:i:s') }}", "2020-12-31 23:59:59"},
		{"{{ ts|date('D, d M Y') }}", "Thu, 31 Dec 2020"},
		{"{{ ts|date('U') }}", "1609459199"},
		{"{{ ts|date('N jS W t L') }}", "4 31st 53 31 1"},
		{"{{ ts|date('c') }}", "2020-12-31T23:59:59+00:00"},
		{"{{ ts|date('r') }}", "Thu, 31 Dec 2020 23:59:59 +0000"},
		{"{{ str|date('Y-m-d H:i:s') }}", "2021-06-15 12:30:45"},
		{"{{ str|date_modify('+1 day')|date('Y-m-d') }}", "2021-06-16"},
		{"{{ ts|date_modify('-1 month')|date('Y-m-d') }}", "2020-12-01"},
		{"{{ date('@86400')|date('Y-m-d') }}", "1970-01-02"},
		{"{{ '2000-01-01'|date('l jS \\\\o\\\\f F Y') }}", "Saturday 1st of January 2000"},
		{"{{ 0|date('Y-m-d H:i:s') }}", "1970-01-01 00:00:00"},
	}

	for _, c := range cases {
		if got := mustRender(t, c.template, ctx, Options{}); got != c.want {
			t.Errorf("%s = %q, want %q", c.template, got, c.want)
		}
	}
}

func TestTestsAndOperators(t *testing.T) {
	const ctx = `{"items":[1,2],"empty":[],"obj":{"a":1},"n":null,"s":"str"}`

	cases := []struct {
		template string
		want     string
	}{
		{"{{ items is defined }}{{ nope is defined }}", "truefalse"},
		{"{{ empty is empty }}{{ items is empty }}{{ n is empty }}", "truefalsetrue"},
		{"{{ 3 is odd }}{{ 3 is even }}", "truefalse"},
		{"{{ 9 is divisible by(3) }}", "true"},
		{"{{ n is null }}{{ n is none }}{{ s is null }}", "truetruefalse"},
		{"{{ 1 is same as(1) }}{{ 1 is same as('1') }}", "truefalse"},
		{"{{ items is iterable }}{{ s is iterable }}", "truefalse"},
		{"{{ items is not empty }}", "true"},
		{"{{ 1 in items }}{{ 3 in items }}", "truefalse"},
		{"{{ 'a' in 'abc' }}{{ 1 in obj }}", "truetrue"},
		{"{{ s starts with 'st' }}{{ s ends with 'tr' }}", "truetrue"},
		{"{{ s matches '/^s.r$/' }}", "true"},
		{"{{ 'ABC' matches '/abc/i' }}", "true"},
		{"{{ 1 and 0 }}{{ 1 or 0 }}{{ not 1 }}", "falsetruefalse"},
		{"{{ 6 b-and 3 }}{{ 6 b-or 3 }}{{ 6 b-xor 3 }}", "275"},
		{"{{ 1 < 2 }}{{ 2 <= 2 }}{{ 3 > 4 }}{{ 4 >= 4 }}", "truetruefalsetrue"},
		{"{{ 'a' < 'b' }}{{ '10' < '9' }}{{ 10 < 9 }}", "truetruefalse"},
	}

	for _, c := range cases {
		if got := mustRender(t, c.template, ctx, Options{}); got != c.want {
			t.Errorf("%s = %q, want %q", c.template, got, c.want)
		}
	}
}
