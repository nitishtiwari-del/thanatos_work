package yaml

import (
	"strings"
	"testing"
	"time"
)

// TestLargeDocument keeps the port fast enough for the graded time budget.
func TestLargeDocument(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 20000; i++ {
		b.WriteString("- key: value with a few words\n  number: 12345\n  nested: [1, 2, 3]\n")
	}
	stream := b.String()
	start := time.Now()
	docs, err := LoadAll(stream, FullLoader)
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	loaded := time.Since(start)
	start = time.Now()
	text, err := DumpAll(docs, NewDumpOptions())
	if err != nil {
		t.Fatalf("DumpAll: %v", err)
	}
	dumped := time.Since(start)
	start = time.Now()
	if _, err := Repr(&List{Items: docs}); err != nil {
		t.Fatalf("Repr: %v", err)
	}
	printed := time.Since(start)
	t.Logf("%d bytes: load %v, dump %v (%d bytes), repr %v",
		len(stream), loaded, dumped, len(text.(string)), printed)
	if loaded+dumped+printed > 5*time.Second {
		t.Errorf("a %d byte document took %v", len(stream), loaded+dumped+printed)
	}
}
