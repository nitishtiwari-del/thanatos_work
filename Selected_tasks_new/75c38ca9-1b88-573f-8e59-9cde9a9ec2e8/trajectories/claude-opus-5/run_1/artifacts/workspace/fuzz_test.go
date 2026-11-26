package markdown2

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzConvert checks that no input makes the converter panic. Running
// `go test` only exercises the seed corpus, which is every case file.
func FuzzConvert(f *testing.F) {
	paths, err := filepath.Glob(filepath.Join("test", "tm-cases", "*.text"))
	if err != nil {
		f.Fatalf("glob: %v", err)
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			f.Fatalf("read %s: %v", p, err)
		}
		f.Add(string(data))
	}
	f.Add("")
	f.Add("<!-- -*- markdown-extras: toc -*- -->\n# h\n")

	extras := map[string]any{
		"admonitions": nil, "alerts": nil, "breaks": map[string]any{"on_newline": true},
		"code-friendly": nil, "cuddled-lists": nil, "fenced-code-blocks": nil,
		"footnotes": nil, "header-ids": nil, "link-shortrefs": nil,
		"markdown-in-html": nil, "metadata": nil, "middle-word-em": false,
		"nofollow": nil, "numbering": nil, "pyshell": nil, "smarty-pants": nil,
		"spoiler": nil, "strike": nil, "tables": nil, "tag-friendly": nil,
		"target-blank-links": nil, "task_list": nil, "tg-spoiler": nil,
		"toc": nil, "underline": nil, "wiki-links": nil, "wiki-tables": nil,
		"xml": nil,
	}
	// Errors are a legitimate outcome (the original raises for some inputs,
	// e.g. a malformed "-*-" line), so only panics are failures here.
	f.Fuzz(func(t *testing.T, text string) {
		for _, safeMode := range []string{"", "escape", "replace"} {
			_, _ = Markdown(text, Options{SafeMode: safeMode, UseFileVars: true})
		}
		_, _ = Markdown(text, Options{Extras: extras})
	})
}
