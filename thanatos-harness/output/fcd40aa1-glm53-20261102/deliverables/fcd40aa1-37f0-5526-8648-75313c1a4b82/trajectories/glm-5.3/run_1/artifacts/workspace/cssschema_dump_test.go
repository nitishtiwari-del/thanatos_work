package htmlsanitizer

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// TestCssDefinitionsMatchOriginal compares the ported CSS definition table
// against a dump of the original's, if the CSS_DUMP variable points at one.
func TestCssDefinitionsMatchOriginal(t *testing.T) {
	dumpPath := os.Getenv("CSS_DUMP")
	if dumpPath == "" {
		t.Skip("set CSS_DUMP to the original's dump file")
	}
	want, err := os.ReadFile(dumpPath)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	names := make([]string, 0, len(cssDefaultWhitelist))
	for k := range cssDefaultWhitelist {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		lines = append(lines, "WL "+k)
	}
	keys := make([]string, 0, len(cssDefinitions))
	for k := range cssDefinitions {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		p := cssDefinitions[key]
		lits := make([]string, 0, len(p.literals))
		for k := range p.literals {
			lits = append(lits, k)
		}
		sort.Strings(lits)
		fns := make([]string, 0, len(p.fnKeys))
		for k := range p.fnKeys {
			fns = append(fns, k)
		}
		sort.Strings(fns)
		line := fmt.Sprintf("PROP %s %d", key, p.bits)
		for _, lit := range lits {
			line += " LIT " + lit
		}
		for _, fn := range fns {
			line += " FN " + fn + "=" + p.fnKeys[fn]
		}
		lines = append(lines, line)
	}
	got := strings.Join(lines, "\n") + "\n"
	if got != string(want) {
		gl := strings.Split(got, "\n")
		wl := strings.Split(string(want), "\n")
		for i := 0; i < len(gl) && i < len(wl); i++ {
			if gl[i] != wl[i] {
				t.Errorf("line %d differs:\n got: %s\nwant: %s", i, gl[i], wl[i])
			}
		}
		if len(gl) != len(wl) {
			t.Errorf("line counts differ: got %d want %d", len(gl), len(wl))
		}
	}
}
