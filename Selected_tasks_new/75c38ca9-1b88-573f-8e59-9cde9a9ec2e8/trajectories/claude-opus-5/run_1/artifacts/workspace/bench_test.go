package markdown2

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// BenchmarkConvertCases converts the concatenation of every tm-case, which
// is a reasonable stand-in for a large real document.
func BenchmarkConvertCases(b *testing.B) {
	paths, err := filepath.Glob(filepath.Join("test", "tm-cases", "*.text"))
	if err != nil {
		b.Fatalf("glob: %v", err)
	}
	var sb strings.Builder
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			b.Fatalf("read %s: %v", p, err)
		}
		sb.Write(data)
		sb.WriteString("\n\n")
	}
	text := sb.String()
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Markdown(text, Options{}); err != nil {
			b.Fatalf("Markdown: %v", err)
		}
	}
}
