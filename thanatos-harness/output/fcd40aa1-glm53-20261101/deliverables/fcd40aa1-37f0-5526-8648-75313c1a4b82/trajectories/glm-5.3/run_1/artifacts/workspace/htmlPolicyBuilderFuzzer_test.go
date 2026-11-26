package sanitize

import (
	"strings"
	"testing"
)

// This test throws random policy calls at a policy to find evidence against the
// claim that the security of the policy is decoupled from that of the parser.
// The original checked the rendered output with nu.validator's HTML5 parser;
// the standard library has none, so checkSafe reads the output with the
// library's own lexer, which sees the same elements and attributes a parser
// would and, unlike a parser, no way to read a text chunk as markup.
//
// Like the original's, this test is stochastic: set SANITIZE_TEST_SEED to
// repeat what a run saw.
var htmlPolicyBuilderFuzzerPolicy = NewPolicyBuilder().
	AllowElements("a", "b", "xmp", "pre").
	AllowAttributes("href").OnElements("a").
	AllowAttributes("title").Globally().
	AllowStandardUrlProtocols().ToFactory()

// fuzzerChunks are the pieces of markup the fuzzer splices into its documents.
var fuzzerChunks = []string{
	"Hello, World!", "<b>", "</b>",
	"<a onclick='doEvil()' href=javascript:alert(1337)>", "</a>",
	"<script>", "</script>", "<xmp>", "</xmp>", "javascript:alert(1337)",
	"<style>", "</style>", "<plaintext>", "<!--", "-->", "<![CDATA[", "]]>",
}

// fuzzerElementNames are the element names the fuzzer opens and closes.
var fuzzerElementNames = []string{
	"a", "A",
	"b", "B",
	"script", "SCRipT",
	"style", "STYLE",
	"object", "Object",
	"noscript", "noScript",
	"xmp", "XMP",
}

// fuzzerAttrNames are the attribute names the fuzzer puts on the elements it
// opens.
var fuzzerAttrNames = []string{
	"href", "id", "class", "onclick", "checked", "style",
}

func TestFuzzedOutput(t *testing.T) {
	rnd := fuzzRnd()
	for i := 1000; i > 0; i-- {
		sb := &jStringBuilder{}
		renderer := NewStreamRenderer(jWriterOf(sb), nil, nil)
		policy := htmlPolicyBuilderFuzzerPolicy.Apply(renderer)
		policy.OpenDocument()
		for j := 50; j > 0; j-- {
			switch rnd.NextInt(3) {
			case 0:
				attrs := newAttrList()
				if rnd.NextBoolean() {
					for k := rnd.NextInt(4); k > 0; k-- {
						attrs.Add(pick(rnd, fuzzerAttrNames), pickChunk(rnd))
					}
				}
				policy.OpenTag(pick(rnd, fuzzerElementNames), attrs)
			case 1:
				policy.CloseTag(pick(rnd, fuzzerElementNames))
			case 2:
				policy.Text(pickChunk(rnd))
			}
		}
		policy.CloseDocument()

		checkSafe(t, sb.String())
	}
}

// checkSafe checks the HTML the fuzzer rendered: every element must be one the
// policy allows, every attribute one it allows, and no URL may carry a script.
func checkSafe(t *testing.T, html string) {
	t.Helper()
	var element string
	var attrs []string
	fail := func(what string) {
		failNow(t, what+" : "+html)
	}
	lex := newLexer(html)
	for lex.hasNext() {
		tk := lex.next()
		switch tk.typ {
		case tagBeginToken:
			name := strings.TrimPrefix(html[tk.start+1:tk.end], "/")
			element = strings.ToLower(name)
			attrs = attrs[:0]
		case attrNameToken:
			attrs = append(attrs, html[tk.start:tk.end])
		case attrValueToken:
			if len(attrs) != 0 {
				attrs = append(attrs[:len(attrs)-1],
					attrs[len(attrs)-1]+"="+html[tk.start:tk.end])
			}
		case tagEndToken:
			for _, attr := range attrs {
				switch {
				case attr == "title":
					// ok
				case strings.HasPrefix(attr, "href="):
					assertEq(t, element, "a")
					assertFalseMsg(t, html,
						strings.Contains(strings.ToLower(attr), "script:"))
				case element != "a" && element != "b" && element != "pre":
					fail("Illegal element name " + element)
				default:
					fail("Illegal attribute " + attr)
				}
			}
			attrs = attrs[:0]
		}
	}
}

// pick returns one of choices at random.
func pick(rnd *jRandom, choices []string) string {
	return choices[rnd.NextInt(len(choices))]
}

// pickChunk returns a piece of one of the fuzzer's chunks, as the original did
// to splice parts of markup into a document.
func pickChunk(rnd *jRandom) string {
	chunk := pick(rnd, fuzzerChunks)
	start := 0
	end := len(chunk)
	if rnd.NextBoolean() {
		start = rnd.NextInt(end - 1)
	}
	if end-start < 2 && rnd.NextBoolean() {
		end = start + rnd.NextInt(end - start)
	}
	return chunk[start:end]
}
