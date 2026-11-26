package pyre

import (
	"strings"
	"testing"
	"time"
)

func TestPerfReDoSPatterns(t *testing.T) {
	meta := strings.NewReplacer("\n", "", "# ", "").Replace(`
        ^{0}(  # optional opening fence
            (?:
                {1}:(?:\n+[ \t]+.*)+  # indented lists
            )|(?:
                {1}:\s+>(?:\n+[ \t]+.*)+  # multiline long descriptions
            )|(?:
                {1}:[^\n]*\n?  # simple key:value pair, leading spaces allowed
            )
        ){0}  # optional closing fence
        `)
	meta = strings.ReplaceAll(meta, "{0}", `(?:---[\ \t]*\n)?`)
	meta = strings.ReplaceAll(meta, "{1}", `[ \t]*[^\s:\r\n][^:\r\n]*`)
	cases := []struct {
		name  string
		pat   string
		flags Flags
		in    string
	}{
		{"meta", meta, MultiLine | Verbose,
			"---\nkey: -" + strings.Repeat(" ", 32000) + "\n---\n\n# hello\n"},
		{"hr", `^[ ]{0,3}([-_*])[ ]{0,2}(\1[ ]{0,2}){2,}$`, MultiLine,
			strings.Repeat("- ", 100) + "+\n"},
		{"ws", `^[ \t]+$`, MultiLine, strings.Repeat(" ", 100000) + "$"},
		{"fenced", "(?:\\n+|\\A\\n?|(?<=\\n))(^[ \\t]*`{3,})\\s{0,99}?([\\w+-]+)?\\s{0,99}?\\n(.*?)\\1[ \\t]*\\n",
			MultiLine | DotAll,
			"```" + strings.Repeat("\n", 3456)},
		{"lists", "(?:(?<=\\n\\n)|\\A\\n?)([ ]{0,3})((?:[*+-])(?:.+?)(?:\\Z|\\n{2,}(?=\\S)(?!\\n?[*+-][ \\t]+)))",
			MultiLine | DotAll, strings.Repeat("* a\n", 500)},
	}
	for _, c := range cases {
		pat := strings.ReplaceAll(c.pat, "\n", "")
		re, err := Compile(pat, c.flags)
		if err != nil {
			t.Errorf("%s: compile: %v", c.name, err)
			continue
		}
		start := time.Now()
		m := re.Search(c.in, 0, -1)
		elapsed := time.Since(start)
		if elapsed > 5*time.Second {
			t.Errorf("%s: took %v (match=%v)", c.name, elapsed, m != nil)
		} else {
			t.Logf("%s: %v (match=%v)", c.name, elapsed, m != nil)
		}
	}
}
