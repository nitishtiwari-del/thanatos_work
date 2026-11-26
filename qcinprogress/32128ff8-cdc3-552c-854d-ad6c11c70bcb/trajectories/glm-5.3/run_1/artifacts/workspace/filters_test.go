package jinja

import (
	"strings"
	"testing"
)

// Expectations below are taken from the original suite in
// src/jinja2/tests/test_filters.py and the filter implementations it
// exercises.

func TestFilterText(t *testing.T) {
	cases := map[string]string{
		`{{ "foo bar"|title }}`:                                         "Foo Bar",
		`{{ "foo's bar"|title }}`:                                       "Foo's Bar",
		`{{ "foo   bar"|title }}`:                                       "Foo   Bar",
		`{{ "f bar f"|title }}`:                                         "F Bar F",
		`{{ "foo-bar"|title }}`:                                         "Foo-Bar",
		`{{ "foo\tbar"|title }}`:                                        "Foo\tBar",
		`{{ "FOO\tBAR"|title }}`:                                        "Foo\tBar",
		`{{ "foo (bar)"|title }}`:                                       "Foo (Bar)",
		`{{ "foo {bar}"|title }}`:                                       "Foo {Bar}",
		`{{ "foo [bar]"|title }}`:                                       "Foo [Bar]",
		`{{ "foo <bar>"|title }}`:                                       "Foo <Bar>",
		`{{ "foo"|upper }}`:                                             "FOO",
		`{{ "FOO bar"|capitalize }}`:                                    "Foo bar",
		`{{ "foo bar baz"|wordcount }}`:                                 "3",
		`{{ 'foobar'|reverse }}|{{ [1, 2, 3]|reverse|list }}`:           "raboof|[3, 2, 1]",
		`{{ 'foobar'|reverse|join }}`:                                   "raboof",
		`{% filter lower|escape %}<HEHE>{% endfilter %}`:                "&lt;hehe&gt;",
		`{% filter upper|replace('FOO', 'foo') %}foobar{% endfilter %}`: "fooBAR",
		`{{ ['<foo>', '<bar>']|first|upper|escape }}`:                   "&lt;FOO&gt;",
		`{{ [1, 2, 3, 4, 5, 6]|sum }}`:                                  "21",
		`{{ -1|abs }}|{{ 1|abs }}`:                                      "1|1",
		// "foo bar baz" is within the default leeway of 5 past 9, so
		// the original returns it unchanged.
		`{{ "foo bar baz"|truncate(9) }}`:                              "foo bar baz",
		`{{ "foo bar baz"|truncate(9, true) }}`:                        "foo bar baz",
		`{{ "foo bar baz"|truncate(11) }}`:                             "foo bar baz",
		`{{ "foo bar baz"|truncate(11, false, '...', 0) }}`:            "foo bar baz",
		`{{ "Joel is a slug"|truncate(7, true) }}`:                     "Joel...",
		`{{ "  foo  "|trim }}`:                                         "foo",
		`{{ "..stays.."|trim }}`:                                       "..stays..",
		`{{ "..stays.."|trim('.') }}`:                                  "stays",
		`{{ "  ..stays.."|trim('.') }}`:                                "  ..stays",
		`{{ "  ..stays.."|trim(' .') }}`:                               "stays",
		`{{ [2, 3, 1]|sort }}|{{ [2, 3, 1]|sort(true) }}`:              "[1, 2, 3]|[3, 2, 1]",
		`{{ "".join(["c", "A", "b", "D"]|sort) }}`:                     "AbcD",
		`{{ ['foo', 'Bar', 'blah']|sort }}`:                            "['Bar', 'blah', 'foo']",
		`{{ "a b c d e f g h i j k l"|wordwrap(5) }}`:                  "a b c\nd e f\ng h i\nj k l",
		`{{ "Hello!\nThis is Jinja saying something."|wordwrap(20) }}`: "Hello!\nThis is Jinja saying\nsomething.",
		`{{ "foo"|center(9) }}`:                                        "   foo   ",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
	// The original truncates "foobar baz bar" repeated a thousand
	// times; a double repetition is already past the leeway.
	long := strings.Repeat("foobar baz bar", 2)
	assertVars(t, `{{ data|truncate(15, true, ">>>") }}|{{ data|truncate(15, false, ">>>") }}`,
		"foobar baz b>>>|foobar baz>>>",
		"data", long)
}

func TestFilterRound(t *testing.T) {
	cases := map[string]string{
		`{{ 2.7|round }}|{{ 2.1|round }}|{{ 2.1234|round(3, 'floor') }}|{{ 2.1|round(0, 'ceil') }}`: "3.0|2.0|2.123|3.0",
		`{{ 21.3|round(-1)}}|{{ 21.3|round(-1, 'ceil')}}|{{ 21.3|round(-1, 'floor')}}`:              "20.0|30.0|20.0",
		`{{ 42.55|round }}`:             "43.0",
		`{{ 42.55|round(1, 'floor') }}`: "42.5",
		`{{ 15|round(-1) }}`:            "20",
		`{{ 15|round(-1, 'ceil') }}`:    "20.0",
		`{{ [1, 2, 3, 4]|join('|') }}`:  "1|2|3|4",
		`{{ ['a', 'b']|join(', ') }}`:   "a, b",
		`{{ 100|filesizeformat }}|{{ 1000|filesizeformat }}|{{ 1000000|filesizeformat }}`: "100 Bytes|1.0 kB|1.0 MB",
		`{{ 1000000000|filesizeformat }}|{{ 1000000000000|filesizeformat }}`:              "1.0 GB|1.0 TB",
		`{{ 100|filesizeformat(true) }}|{{ 2000|filesizeformat(true) }}`:                  "100 Bytes|2.0 KiB",
		`{{ 1|filesizeformat }}`: "1 Byte",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

func TestFilterUrlize(t *testing.T) {
	cases := map[string]string{
		`{{ "foo example.org bar"|urlize }}`:                                                         "foo <a href=\"https://example.org\" rel=\"noopener\">example.org</a> bar",
		`{{ "foo http://www.example.com/ bar"|urlize }}`:                                             "foo <a href=\"http://www.example.com/\" rel=\"noopener\">http://www.example.com/</a> bar",
		`{{ "foo mailto:email@example.com bar"|urlize }}`:                                            "foo <a href=\"mailto:email@example.com\">email@example.com</a> bar",
		`{{ "foo email@example.com bar"|urlize }}`:                                                   "foo <a href=\"mailto:email@example.com\">email@example.com</a> bar",
		`{{ "foo http://www.example.com/ bar"|urlize(target="_blank") }}`:                            "foo <a href=\"http://www.example.com/\" rel=\"noopener\" target=\"_blank\">http://www.example.com/</a> bar",
		`{{ "foo tel:+1-514-555-1234 ftp://localhost bar"|urlize(extra_schemes=["tel:", "ftp:"]) }}`: "foo <a href=\"tel:+1-514-555-1234\" rel=\"noopener\">tel:+1-514-555-1234</a> <a href=\"ftp://localhost\" rel=\"noopener\">ftp://localhost</a> bar",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

func TestFilterSumAttributes(t *testing.T) {
	assertVars(t, `{{ values|sum('value') }}`, "42",
		"values", []interface{}{map[string]interface{}{"value": 23}, map[string]interface{}{"value": 1}, map[string]interface{}{"value": 18}})
	assertVars(t, `{{ values|sum('real.value') }}`, "42",
		"values", []interface{}{map[string]interface{}{"real": map[string]interface{}{"value": 23}},
			map[string]interface{}{"real": map[string]interface{}{"value": 1}},
			map[string]interface{}{"real": map[string]interface{}{"value": 18}}})
	assertVars(t, `{{ values.items()|sum('1') }}`, "42",
		"values", map[string]interface{}{"foo": 23, "bar": 1, "baz": 18})
}

func TestFilterXmlattr(t *testing.T) {
	assertRender(t,
		`{{ {'foo': 42, 'bar': 23, 'fish': none, 'spam': missing, 'blub:blub': '<?>'}|xmlattr }}`,
		` foo="42" bar="23" blub:blub="&lt;?&gt;"`)
	assertVars(t, `{{ {key: 'my_class'}|xmlattr }}`, ` class="my_class"`,
		"key", "class")
	assertVarsError(t, `{{ {key: 'my_class'}|xmlattr }}`, "ValueError",
		"Invalid character in attribute name: 'class onclick=alert(1)'",
		"key", "class onclick=alert(1)")
	assertVarsError(t, `{{ {key: 'my_class'}|xmlattr }}`, "ValueError",
		"Invalid character in attribute name: 'class\\tonclick=alert(1)'",
		"key", "class\tonclick=alert(1)")
	assertVarsError(t, `{{ {key: 'my_class'}|xmlattr }}`, "ValueError",
		"Invalid character in attribute name: 'class/onclick=alert(1)'",
		"key", "class/onclick=alert(1)")
}

func TestFilterGroupBy(t *testing.T) {
	assertRender(t, `
        {%- for grouper, list in [{'foo': 1, 'bar': 2},
                                  {'foo': 2, 'bar': 3},
                                  {'foo': 1, 'bar': 1},
                                  {'foo': 3, 'bar': 4}]|groupby('foo') -%}
            {{ grouper }}{% for x in list %}: {{ x.foo }}, {{ x.bar }}{% endfor %}|
        {%- endfor %}`,
		"1: 1, 2: 1, 1|2: 2, 3|3: 3, 4|")
	assertRender(t, `
        {%- for grouper, list in [('a', 1), ('a', 2), ('b', 1)]|groupby(0) -%}
            {{ grouper }}{% for x in list %}:{{ x.1 }}{% endfor %}|
        {%- endfor %}`, "a:1:2|b:1|")
	assertRender(t, `
        {%- for group in [{'foo': 1, 'bar': 2}]|groupby('foo') -%}
            {{ group.grouper }}: {{ group.list|length }}
        {%- endfor %}`, "1: 1")
}

func TestFilterUnique(t *testing.T) {
	assertRender(t, `{{ "".join(["b", "A", "a", "b"]|unique) }}`, "bA")
	assertRender(t, `{{ "".join(["b", "A", "a", "b"]|unique(true)) }}`, "bAa")
	assertRender(t, `{{ ['a', 'b', 'a', 'c']|unique|list }}`, "['a', 'b', 'c']")
}

func TestFilterMinMax(t *testing.T) {
	cases := map[string]string{
		`{{ ["a", "B"]|min }}`:                      "a",
		`{{ ["a", "B"]|min(case_sensitive=true) }}`: "B",
		`{{ []|min }}`:                              "",
		`{{ ["a", "B"]|max }}`:                      "B",
		`{{ ["a", "B"]|max(case_sensitive=true) }}`: "a",
		`{{ []|max }}`:                              "",
		`{{ [1, 2, 3]|min }}`:                       "1",
		`{{ [1, 2, 3]|max }}`:                       "3",
	}
	for src, want := range cases {
		assertRender(t, src, want)
	}
}

func TestFilterItemsAndMap(t *testing.T) {
	assertRender(t, `{{ {'foo': 'bar'}|items|list }}`, "[('foo', 'bar')]")
	assertVars(t, `{{ d|items|list }}`, "[('a', 1)]", "d", map[string]interface{}{"a": 1})
	assertRender(t, `{{ ['1', '2', '3']|map("int")|sum }}`, "6")
	assertRender(t, `{{ ['a', 'b']|map('upper')|join(',') }}`, "A,B")
	assertRender(t, `{{ [1, 2, 3]|map('string')|join('-') }}`, "1-2-3")
	assertRender(t, `{{ [[1,2], [3], [4,5,6]]|map("sum")|list }}`, "[3, 3, 15]")
	assertVars(t, `{{ none|map("upper")|list }}`, "[]")
	assertRender(t, `{{ [0, 1, 2]|select|join(',') }}`, "1,2")
	assertRender(t, `{{ [1, 2, 3, 4, 5]|select("odd")|join("|") }}`, "1|3|5")
	assertRender(t, `{{ [0, 1, 2]|reject('odd')|join(',') }}`, "0,2")
	assertRender(t, `{{ [none, false, 0, 1, 2, 3, 4, 5]|select|join("|") }}`, "1|2|3|4|5")
	assertRender(t, `{{ [none, false, 0, 1, 2, 3, 4, 5]|reject|join("|") }}`, "None|False|0")
	users := []interface{}{
		map[string]interface{}{"name": "john"},
		map[string]interface{}{"name": "jane"},
		map[string]interface{}{"name": "mike"},
	}
	assertVars(t, `{{ users|map(attribute="name")|join("|") }}`, "john|jane|mike", "users", users)
	full := []interface{}{
		map[string]interface{}{"firstname": "john", "lastname": "lennon"},
		map[string]interface{}{"firstname": "jane", "lastname": "edwards"},
		map[string]interface{}{"firstname": "jon", "lastname": nil},
		map[string]interface{}{"firstname": "mike"},
	}
	assertVars(t, `{{ users|map(attribute="lastname", default="smith")|join(", ") }}`,
		"lennon, edwards, None, smith", "users", full)
	assertVars(t, `{{ users|map(attribute="lastname", default=["smith","x"])|join(", ") }}`,
		"lennon, edwards, None, ['smith', 'x']", "users", full)
	assertVars(t, `{{ users|map(attribute="lastname", default="")|join(", ") }}`,
		"lennon, edwards, None, ", "users", full)
	active := []interface{}{
		map[string]interface{}{"name": "john", "is_active": true},
		map[string]interface{}{"name": "jane", "is_active": true},
		map[string]interface{}{"name": "mike", "is_active": false},
	}
	assertVars(t, `{{ users|selectattr("is_active")|map(attribute="name")|join("|") }}`,
		"john|jane", "users", active)
	assertVars(t, `{{ users|rejectattr("is_active")|map(attribute="name")|join("|") }}`,
		"mike", "users", active)
	ids := []interface{}{
		map[string]interface{}{"id": 1, "name": "john"},
		map[string]interface{}{"id": 2, "name": "jane"},
		map[string]interface{}{"id": 3, "name": "mike"},
	}
	assertVars(t, `{{ users|selectattr("id", "odd")|map(attribute="name")|join("|") }}`,
		"john|mike", "users", ids)
	assertVars(t, `{{ users|rejectattr("id", "odd")|map(attribute="name")|join("|") }}`,
		"jane", "users", ids)
	assertVarsError(t, `{{ users|selectattr|list }}`,
		"FilterArgumentError", "Missing parameter for attribute name", "users", ids)
	assertVarsError(t, `{{ users|map|list }}`, "FilterArgumentError",
		"map requires a filter argument", "users", ids)
}

func TestFilterBatchAndSlice(t *testing.T) {
	// foo=range(10) in the original suite.
	assertVars(t, `{{ foo|batch(3)|list }}|{{ foo|batch(3, 'X')|list }}`,
		"[[0, 1, 2], [3, 4, 5], [6, 7, 8], [9]]|[[0, 1, 2], [3, 4, 5], [6, 7, 8], [9, 'X', 'X']]",
		"foo", []interface{}{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	assertVars(t, `{{ foo|slice(3)|list }}|{{ foo|slice(3, 'X')|list }}`,
		"[[0, 1, 2, 3], [4, 5, 6], [7, 8, 9]]|[[0, 1, 2, 3], [4, 5, 6, 'X'], [7, 8, 9, 'X']]",
		"foo", []interface{}{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	assertRender(t, `{{ [1,2,3,4,5]|batch(2)|list }}`, "[[1, 2], [3, 4], [5]]")
	assertRender(t, `{{ [1,2,3,4,5]|batch(2, 0)|list }}`, "[[1, 2], [3, 4], [5, 0]]")
	assertRender(t, `{{ [1,2,3,4,5]|slice(2)|list }}`, "[[1, 2, 3], [4, 5]]")
	assertRender(t, `{{ [1,2,3,4,5]|slice(3)|list }}`, "[[1, 2], [3, 4], [5]]")
	// An even division fills every slice.
	assertRender(t, `{{ [0, 1, 2, 3, 4, 5]|slice(3, 0)|list }}`, "[[0, 1, 0], [2, 3, 0], [4, 5, 0]]")
}

func TestFilterDictsort(t *testing.T) {
	dict := map[string]interface{}{"aa": 0, "b": 1, "c": 2, "AB": 3}
	assertVars(t, `{{ foo|dictsort }}`, "[('aa', 0), ('AB', 3), ('b', 1), ('c', 2)]", "foo", dict)
	assertVars(t, `{{ foo|dictsort(true) }}`, "[('AB', 3), ('aa', 0), ('b', 1), ('c', 2)]", "foo", dict)
	assertVars(t, `{{ foo|dictsort(by="value") }}`, "[('aa', 0), ('b', 1), ('c', 2), ('AB', 3)]", "foo", dict)
	assertVars(t, `{{ foo|dictsort(reverse=true) }}`, "[('c', 2), ('b', 1), ('AB', 3), ('aa', 0)]", "foo", dict)
	assertRender(t, `{{ {'foo': 1, 'Bar': 2}|dictsort(by='value') }}`, "[('foo', 1), ('Bar', 2)]")
	assertRender(t, `{{ {'foo': 1, 'Bar': 2}|dictsort }}`, "[('Bar', 2), ('foo', 1)]")
	assertRender(t, `{{ {'foo': 1, 'Bar': 2}|dictsort(true) }}`, "[('Bar', 2), ('foo', 1)]")
}

func TestFilterMisc(t *testing.T) {
	assertRender(t, `{{ {'foo': 42}|pprint }}`, "{'foo': 42}")
	assertRender(t, `{{ [1, 'a']|pprint }}`, "[1, 'a']")
	assertRender(t, `{{ {"a": [1, 2]}|tojson }}`, `{"a": [1, 2]}`)
	assertRender(t, `{{ 42|tojson }}`, "42")
	assertRender(t, `{{ "x"|tojson }}`, `"x"`)
	assertRender(t, `{{ none|tojson }}`, "null")
	assertRender(t, `{{ "<b>"|tojson }}`, "\"\\u003cb\\u003e\"")
	assertRender(t, `{{ "&"|tojson }}`, "\"\\u0026\"")
	assertRender(t, `{{ "\"ba&r'"|tojson }}`, "\"\\\"ba\\u0026r\\u0027\"")
	assertRender(t, `{{ 1.5|tojson }}`, "1.5")
	assertRender(t, `{{ dict(a=1)|string }}`, "{'a': 1}")
	// urlencode quotes a string directly but joins pairs for mappings.
	assertRender(t, `{{ "Hello, world!"|urlencode }}`, "Hello%2C%20world%21")
	assertRender(t, `{{ "a b/c"|urlencode }}`, "a%20b/c")
	assertRender(t, `{{ {"f": 1}|urlencode }}`, "f=1")
	assertRender(t, `{{ [["a b/c", "a b/c"]]|urlencode }}`, "a+b%2Fc=a+b%2Fc")
}
