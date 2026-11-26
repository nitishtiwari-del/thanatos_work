package markdown2

// TEMPORARY differential test (development only; deleted before delivery).
// Reads /tmp/re_cases.json, runs each case through the pyre engine and
// compares with the expected results computed by Python's re.

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type diffCase struct {
	Pattern  string   `json:"pattern"`
	Flags    []string `json:"flags"`
	Input    string   `json:"input"`
	Op       string   `json:"op"`
	Arg      string   `json:"arg"`
	Name     string   `json:"name"`
	Expected any      `json:"expected"`
}

func TestPyreDiff(t *testing.T) {
	data, err := os.ReadFile("/tmp/re_cases.json")
	if err != nil {
		t.Skip("no cases file")
	}
	var cases []diffCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	var bad int
	for i, c := range cases {
		var flags pyFlags
		for _, f := range c.Flags {
			switch f {
			case "I":
				flags |= pyI
			case "M":
				flags |= pyM
			case "S":
				flags |= pyS
			case "X":
				flags |= pyX
			case "U":
				flags |= pyU
			}
		}
		re, err := pyCompile(c.Pattern, flags)
		if err != nil {
			t.Errorf("case %d (%s) compile %q: %v", i, c.Name, c.Pattern, err)
			continue
		}
		in := []rune(c.Input)
		var got any
		switch c.Op {
		case "search":
			mt := re.search(in, 0)
			if mt == nil {
				got = "<nil>"
			} else {
				got = append([]any{fmt.Sprintf("(%d,%d)", mt.start, mt.end)}, groupVals(re, mt)...)
			}
		case "match":
			mt := re.match(in, 0)
			if mt == nil {
				got = "<nil>"
			} else {
				got = append([]any{fmt.Sprintf("(%d,%d)", mt.start, mt.end)}, groupVals(re, mt)...)
			}
		case "findall":
			var out []any
			for _, mt := range re.findAll(in, 0) {
				out = append(out, fmt.Sprintf("(%d,%d)", mt.start, mt.end))
				out = append(out, groupVals(re, mt)...)
			}
			got = out
		case "sub":
			got = string(re.subStr(in, c.Arg))
		case "split":
			parts := re.split(in, -1)
			var out []any
			for _, p := range parts {
				if p == nil {
					out = append(out, "<unset>")
				} else {
					out = append(out, string(p))
				}
			}
			got = out
		}
		if !reflect.DeepEqual(fmt.Sprintf("%v", got), fmt.Sprintf("%v", c.Expected)) {
			bad++
			if bad <= 25 {
				t.Errorf("case %d (%s) op=%s pat=%q in=%q:\n  got  %v\n  want %v",
					i, c.Name, c.Op, c.Pattern, c.Input, got, c.Expected)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d/%d cases differ", bad, len(cases))
	}
}

func groupVals(re *pyRegexp, mt *pyMatch) []any {
	var out []any
	for i := 1; i <= re.ngroups; i++ {
		if g := mt.groupRunes(i); g != nil {
			out = append(out, string(g))
		} else {
			out = append(out, "<unset>")
		}
	}
	return out
}
