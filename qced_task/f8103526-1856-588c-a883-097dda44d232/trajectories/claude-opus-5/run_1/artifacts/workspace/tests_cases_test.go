package nunjucks

// testCases holds what the test suite of the original checks about
// the built-in tests.
var testCases = []renderCase{
	{tmpl: "{{ arr is not iterable }}", ctx: "{\"arr\": []}", want: "false"},
	{tmpl: "{{ foo is defined }}", want: "false"},
	{tmpl: "{{ foo is not defined }}", want: "true"},
	{tmpl: "{{ foo is defined }}", ctx: "{\"foo\": null}", want: "true"},
	{tmpl: "{{ foo is not defined }}", ctx: "{\"foo\": null}", want: "false"},
	{tmpl: "{% if foo is defined %}defined{% else %}undefined{% endif %}", ctx: "{}", want: "undefined"},
	{tmpl: "{% if foo is defined %}defined{% else %}undefined{% endif %}", ctx: "{\"foo\": null}", want: "defined"},
	{tmpl: "{% if foo is not defined %}undefined{% else %}defined{% endif %}", ctx: "{}", want: "undefined"},
	{tmpl: "{% if foo is not defined %}undefined{% else %}defined{% endif %}", ctx: "{\"foo\": null}", want: "defined"},
	{tmpl: "{{ foo is undefined }}", want: "true"},
	{tmpl: "{{ foo is not undefined }}", want: "false"},
	{tmpl: "{{ foo is undefined }}", ctx: "{\"foo\": null}", want: "false"},
	{tmpl: "{{ foo is not undefined }}", ctx: "{\"foo\": null}", want: "true"},
	{tmpl: "{{ null is null }}", want: "true"},
	{tmpl: "{{ none is none }}", want: "true"},
	{tmpl: "{{ none is null }}", want: "true"},
	{tmpl: "{{ foo is null }}", want: "false"},
	{tmpl: "{{ foo is not null }}", ctx: "{\"foo\": null}", want: "false"},
	{tmpl: "{{ \"foobar\" is lower }}", want: "true"},
	{tmpl: "{{ \"Foobar\" is lower }}", want: "false"},
	{tmpl: "{{ \"FOOBAR\" is upper }}", want: "true"},
	{tmpl: "{{ \"Foobar\" is upper }}", want: "false"},
}
