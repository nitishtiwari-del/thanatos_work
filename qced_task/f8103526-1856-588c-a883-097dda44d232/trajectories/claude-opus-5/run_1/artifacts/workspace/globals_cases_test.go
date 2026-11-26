package nunjucks

// globalCases holds what the test suite of the original checks about
// the built-in globals.
var globalCases = []renderCase{
	{tmpl: "{% for i in range(0, 10) %}{{ i }}{% endfor %}", want: "0123456789"},
	{tmpl: "{% for i in range(10) %}{{ i }}{% endfor %}", want: "0123456789"},
	{tmpl: "{% for i in range(5, 10) %}{{ i }}{% endfor %}", want: "56789"},
	{tmpl: "{% for i in range(-2, 0) %}{{ i }}{% endfor %}", want: "-2-1"},
	{tmpl: "{% for i in range(5, 10, 2) %}{{ i }}{% endfor %}", want: "579"},
	{tmpl: "{% for i in range(5, 10, 2.5) %}{{ i }}{% endfor %}", want: "57.5"},
	{tmpl: "{% for i in range(5, 10, 2.5) %}{{ i }}{% endfor %}", want: "57.5"},
	{tmpl: "{% for i in range(10, 5, -1) %}{{ i }}{% endfor %}", want: "109876"},
	{tmpl: "{% for i in range(10, 5, -2.5) %}{{ i }}{% endfor %}", want: "107.5"},
	{tmpl: "{% set cls = cycler(\"odd\", \"even\") %}{{ cls.next() }}{{ cls.next() }}{{ cls.next() }}", want: "oddevenodd"},
	{tmpl: "{% set cls = cycler(\"odd\", \"even\") %}{{ cls.next() }}{{ cls.reset() }}{{ cls.next() }}", want: "oddodd"},
	{tmpl: "{% set cls = cycler(\"odd\", \"even\") %}{{ cls.next() }}{{ cls.next() }}{{ cls.current }}", want: "oddeveneven"},
	{tmpl: "{% set comma = joiner() %}foo{{ comma() }}bar{{ comma() }}baz{{ comma() }}", want: "foobar,baz,"},
	{tmpl: "{% set pipe = joiner(\"|\") %}foo{{ pipe() }}bar{{ pipe() }}baz{{ pipe() }}", want: "foobar|baz|"},
}
