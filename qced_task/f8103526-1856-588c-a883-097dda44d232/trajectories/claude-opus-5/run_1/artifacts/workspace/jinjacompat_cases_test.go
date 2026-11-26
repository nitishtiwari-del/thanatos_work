package nunjucks

// jinjaCases holds what the test suite of the original checks about
// the Jinja compatibility layer.
var jinjaCases = []renderCase{
	{tmpl: "{% for i in arr[1:4] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "bcd"},
	{tmpl: "{% for i in arr[n:n+3] %}{{ i }}{% endfor %}", ctx: "{\"n\": 1, \"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "bcd"},
	{tmpl: "{% for i in arr[3:] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "defgh"},
	{tmpl: "{% for i in arr[-3:] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "fgh"},
	{tmpl: "{% for i in arr[:4] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "abcd"},
	{tmpl: "{% for i in arr[:-3] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "abcde"},
	{tmpl: "{% for i in arr[::2] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "aceg"},
	{tmpl: "{% for i in arr[::-1] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "hgfedcba"},
	{tmpl: "{% for i in arr[4::-1] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "edcba"},
	{tmpl: "{% for i in arr[-5::-1] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "dcba"},
	{tmpl: "{% for i in arr[:3:-1] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "hgfe"},
	{tmpl: "{% for i in arr[1::2] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "bdfh"},
	{tmpl: "{% for i in arr[1:7:2] %}{{ i }}{% endfor %}", ctx: "{\"arr\": [\"a\", \"b\", \"c\", \"d\", \"e\", \"f\", \"g\", \"h\"]}", jinjaCompat: true, want: "bdf"},
}
