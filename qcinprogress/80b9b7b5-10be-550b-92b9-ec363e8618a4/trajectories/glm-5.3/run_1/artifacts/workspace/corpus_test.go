package yaml

import (
	"strings"
	"testing"
)

// fixturesOf returns the corpus fixtures with the given extension, keyed by
// the base name of the fixture.
func fixturesOf(ext string) map[string]string {
	out := map[string]string{}
	for name, text := range corpus {
		if strings.HasSuffix(name, ext) {
			out[strings.TrimSuffix(name, ext)] = text
		}
	}
	return out
}

// tokenMnemonics maps a token class to the token test data's short form.
var tokenMnemonics = map[string]string{
	DirectiveToken:          "%",
	DocumentStartToken:      "---",
	DocumentEndToken:        "...",
	AliasToken:              "*",
	AnchorToken:             "&",
	TagToken:                "!",
	ScalarToken:             "_",
	BlockSequenceStartToken: "[[",
	BlockMappingStartToken:  "{{",
	BlockEndToken:           "]}",
	FlowSequenceStartToken:  "[",
	FlowSequenceEndToken:    "]",
	FlowMappingStartToken:   "{",
	FlowMappingEndToken:     "}",
	BlockEntryToken:         ",",
	FlowEntryToken:          ",",
	KeyToken:                "?",
	ValueToken:              ":",
}

// TestCorpusTokens runs the token fixtures through the scanner.
func TestCorpusTokens(t *testing.T) {
	wantFixtures := fixturesOf(".tokens")
	if len(wantFixtures) == 0 {
		t.Fatal("no token fixtures")
	}
	for base, wantText := range wantFixtures {
		data, ok := corpus[base+".data"]
		if !ok {
			t.Fatalf("no data fixture for %s", base)
		}
		wantTokens := strings.Fields(wantText)
		tokens, scanErr := Scan([]byte(data))
		var got []string
		for _, tok := range tokens {
			if tok.Kind == StreamStartToken || tok.Kind == StreamEndToken {
				continue
			}
			got = append(got, tokenMnemonics[tok.Kind])
		}
		if scanErr != nil {
			t.Errorf("%s: scan error: %v", base, scanErr)
			continue
		}
		if len(got) != len(wantTokens) {
			t.Errorf("%s: got %d tokens, want %d\n got: %v\nwant: %v",
				base, len(got), len(wantTokens), got, wantTokens)
			continue
		}
		for i := range got {
			if got[i] != wantTokens[i] {
				t.Errorf("%s: token %d = %q, want %q\n got: %v\nwant: %v",
					base, i, got[i], wantTokens[i], got, wantTokens)
				break
			}
		}
	}
}

// TestCorpusScanCanonical scans the canonical forms of the data fixtures,
// which are themselves YAML documents, checking the scan completes.
func TestCorpusScanCanonical(t *testing.T) {
	fixtures := fixturesOf(".canonical")
	if len(fixtures) == 0 {
		t.Fatal("no canonical fixtures")
	}
	scanned := 0
	for base, text := range fixtures {
		if _, scanErr := Scan([]byte(text)); scanErr != nil {
			t.Errorf("%s: scan error: %v", base, scanErr)
			continue
		}
		scanned++
	}
	if scanned == 0 {
		t.Error("no canonical fixture scanned")
	}
}

// TestCorpusLoaderErrors checks that every loader-error fixture raises.
func TestCorpusLoaderErrors(t *testing.T) {
	fixtures := fixturesOf(".loader-error")
	if len(fixtures) == 0 {
		t.Fatal("no loader-error fixtures")
	}
	for base, text := range fixtures {
		data := []byte(text)
		if _, loadErr := LoadAll(data, FullLoader); loadErr == nil {
			t.Errorf("%s: expected an error", base)
		}
		if utf8Valid(data) {
			if _, loadErr := LoadAll(text, FullLoader); loadErr == nil {
				t.Errorf("%s: expected an error for a str stream", base)
			}
		}
		if _, loadErr := Load(data, FullLoader); loadErr == nil {
			t.Errorf("%s: expected an error for a single document", base)
		}
	}
}

// utf8Valid reports whether b is valid UTF-8, so a Go string conversion keeps
// the same code points the original's str stream would hold.
func utf8Valid(b []byte) bool {
	for i := 0; i < len(b); {
		if b[i] < 0x80 {
			i++
			continue
		}
		r, size := decodeWTF8(string(b[i:]))
		if r == 0xFFFD && !(b[i] == 0xEF && i+2 < len(b) && b[i+1] == 0xBF &&
			(b[i+2] == 0xBD || b[i+2] == 0xBF)) {
			return false
		}
		i += size
	}
	return true
}

// TestCorpusDataLoads loads every data fixture with each loader: the corpus
// holds documents the original accepts and documents it refuses, so this
// checks the values it accepts print and the values it refuses raise, without
// panicking.
func TestCorpusDataLoads(t *testing.T) {
	fixtures := fixturesOf(".data")
	if len(fixtures) == 0 {
		t.Fatal("no data fixtures")
	}
	loaders := []Loader{BaseLoader, SafeLoader, FullLoader}
	loaded := 0
	for base, text := range fixtures {
		data := []byte(text)
		for _, loader := range loaders {
			docs, loadErr := LoadAll(data, loader)
			if loadErr != nil {
				continue
			}
			loaded++
			for _, doc := range docs {
				if _, rerr := Repr(doc); rerr != nil {
					t.Errorf("%s: repr error: %v", base, rerr)
				}
			}
		}
	}
	if loaded == 0 {
		t.Error("no document loaded")
	}
}

// convertCorpusStructure is the original's _convert_structure over events.
func convertCorpusStructure(events []*Event, pos *int) any {
	event := events[*pos]
	*pos++
	switch event.Kind {
	case ScalarEvent:
		if event.Tag != nil && *event.Tag != "" || event.Anchor != nil || event.Value != "" {
			return true
		}
		return nil
	case SequenceStartEvent:
		sequence := corpusList{}
		for events[*pos].Kind != SequenceEndEvent {
			sequence = append(sequence, convertCorpusStructure(events, pos))
		}
		*pos++
		return sequence
	case MappingStartEvent:
		mapping := corpusList{}
		for events[*pos].Kind != MappingEndEvent {
			key := convertCorpusStructure(events, pos)
			value := convertCorpusStructure(events, pos)
			mapping = append(mapping, corpusTuple{key, value})
		}
		*pos++
		return mapping
	case AliasEvent:
		return "*"
	}
	return "?"
}

// corpusList and corpusTuple tell a list from a tuple in a comparison.
type corpusList []any
type corpusTuple []any

// corpusLiteral parses the literal of a structure fixture: True, False, None,
// '*', tuples, lists and nested combinations.
func corpusLiteral(s string) (any, int) {
	skipSpace := func(i int) int {
		for i < len(s) && (s[i] == ' ' || s[i] == '\n' || s[i] == '\t' || s[i] == ',') {
			i++
		}
		return i
	}
	i := skipSpace(0)
	if i < len(s) {
		switch {
		case strings.HasPrefix(s[i:], "("):
			items := []any{}
			i++
			for {
				i = skipSpace(i)
				if i < len(s) && s[i] == ')' {
					i++
					break
				}
				item, n := corpusLiteral(s[i:])
				items = append(items, item)
				i += n
			}
			return corpusTuple(items), i
		case strings.HasPrefix(s[i:], "["):
			items := []any{}
			i++
			for {
				i = skipSpace(i)
				if i < len(s) && s[i] == ']' {
					i++
					break
				}
				item, n := corpusLiteral(s[i:])
				items = append(items, item)
				i += n
			}
			return corpusList(items), i
		case strings.HasPrefix(s[i:], "True"):
			return true, i + 4
		case strings.HasPrefix(s[i:], "False"):
			return false, i + 5
		case strings.HasPrefix(s[i:], "None"):
			return nil, i + 4
		case s[i] == '\'':
			j := i + 1
			for j < len(s) && s[j] != '\'' {
				j++
			}
			return s[i+1 : j], j + 1
		}
	}
	return nil, i
}

func corpusEqual(a, b any) bool {
	switch x := a.(type) {
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case string:
		y, ok := b.(string)
		return ok && x == y
	case corpusList:
		y, ok := b.(corpusList)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !corpusEqual(x[i], y[i]) {
				return false
			}
		}
		return true
	case corpusTuple:
		y, ok := b.(corpusTuple)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !corpusEqual(x[i], y[i]) {
				return false
			}
		}
		return true
	}
	return a == nil && b == nil
}

func corpusFormat(v any) string {
	switch x := v.(type) {
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return "'" + x + "'"
	case corpusList:
		var parts []string
		for _, item := range x {
			parts = append(parts, corpusFormat(item))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case corpusTuple:
		var parts []string
		for _, item := range x {
			parts = append(parts, corpusFormat(item))
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case nil:
		return "None"
	}
	return "?"
}

// TestCorpusStructure runs the structure fixtures through the parser.
func TestCorpusStructure(t *testing.T) {
	wantFixtures := fixturesOf(".structure")
	if len(wantFixtures) == 0 {
		t.Fatal("no structure fixtures")
	}
	for base, wantText := range wantFixtures {
		want, _ := corpusLiteral(wantText)
		data, ok := corpus[base+".data"]
		if !ok {
			t.Fatalf("no data fixture for %s", base)
		}
		events, parseErr := Parse([]byte(data))
		if parseErr != nil {
			t.Errorf("%s: parse error: %v", base, parseErr)
			continue
		}
		var gotList []any
		pos := 0
		for pos < len(events) {
			switch events[pos].Kind {
			case StreamStartEvent, StreamEndEvent, DocumentStartEvent, DocumentEndEvent:
				pos++
				continue
			}
			gotList = append(gotList, convertCorpusStructure(events, &pos))
		}
		var got any
		if len(gotList) == 1 {
			got = gotList[0]
		} else {
			got = corpusList(gotList)
		}
		if !corpusEqual(got, want) {
			t.Errorf("%s:\n got: %s\nwant: %s", base, corpusFormat(got), corpusFormat(want))
		}
	}
}
