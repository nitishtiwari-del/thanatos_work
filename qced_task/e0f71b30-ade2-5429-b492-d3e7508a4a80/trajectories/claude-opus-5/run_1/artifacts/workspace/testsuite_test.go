package jsonata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The tests in this file run the language-neutral test suite in
// test/test-suite, which is shared with the other implementations of
// JSONata.

const suiteDir = "test/test-suite"

type suiteCase struct {
	fields      map[string]json.RawMessage
	description string
	group       string
	name        string
	dir         string
}

func (c *suiteCase) has(field string) bool {
	_, ok := c.fields[field]
	return ok
}

func (c *suiteCase) raw(field string) []byte {
	return c.fields[field]
}

// value parses a member of the test case into the value model.
func (c *suiteCase) value(t *testing.T, field string) any {
	t.Helper()
	raw, ok := c.fields[field]
	if !ok {
		return nil
	}
	value, err := Unmarshal(raw)
	if err != nil {
		t.Fatalf("%s: cannot read %q: %v", c.description, field, err)
	}
	return value
}

// text reads a string member of the test case. The library's own JSON
// parser is used so that an unpaired surrogate survives, as one test case
// relies on.
func (c *suiteCase) text(field string) string {
	raw, ok := c.fields[field]
	if !ok {
		return ""
	}
	value, err := Unmarshal(raw)
	if err != nil {
		return ""
	}
	text, _ := value.(string)
	return text
}

func (c *suiteCase) number(field string) (float64, bool) {
	raw, ok := c.fields[field]
	if !ok {
		return 0, false
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err != nil {
		return 0, false
	}
	return value, true
}

// expression returns the expression of the test case, which may be held in a
// separate file.
func (c *suiteCase) expression(t *testing.T) string {
	t.Helper()
	if c.has("expr") {
		return c.text("expr")
	}
	if c.has("expr-file") {
		data, err := os.ReadFile(filepath.Join(c.dir, c.text("expr-file")))
		if err != nil {
			t.Fatalf("%s: cannot read the expression file: %v", c.description, err)
		}
		return string(data)
	}
	t.Fatalf("%s: the test case has no expression", c.description)
	return ""
}

func readSuiteCases(t *testing.T, group string) []*suiteCase {
	t.Helper()
	dir := filepath.Join(suiteDir, "groups", group)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read the group %q: %v", group, err)
	}
	var cases []*suiteCase
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatalf("cannot read %q: %v", entry.Name(), err)
		}
		var list []map[string]json.RawMessage
		if err := json.Unmarshal(data, &list); err != nil {
			var single map[string]json.RawMessage
			if err := json.Unmarshal(data, &single); err != nil {
				t.Fatalf("cannot read %q: %v", entry.Name(), err)
			}
			list = []map[string]json.RawMessage{single}
		}
		for i, fields := range list {
			c := &suiteCase{fields: fields, group: group, name: entry.Name(), dir: dir}
			c.description = c.name
			if description := c.text("description"); description != "" {
				c.description = description
			}
			if len(list) > 1 {
				c.description += "#" + string(rune('0'+i%10))
			}
			cases = append(cases, c)
		}
	}
	return cases
}

// readDatasets reads the input documents shared by the test cases.
func readDatasets(t *testing.T) map[string]any {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(suiteDir, "datasets"))
	if err != nil {
		t.Fatalf("cannot read the datasets: %v", err)
	}
	datasets := map[string]any{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(suiteDir, "datasets", entry.Name()))
		if err != nil {
			t.Fatalf("cannot read %q: %v", entry.Name(), err)
		}
		value, err := Unmarshal(data)
		if err != nil {
			t.Fatalf("cannot read %q: %v", entry.Name(), err)
		}
		datasets[strings.TrimSuffix(entry.Name(), ".json")] = value
	}
	return datasets
}

// timeboxOptions protects the process from a runaway expression - an
// infinite loop or excessive stack growth - as the test suite asks for.
func timeboxOptions(timeout time.Duration, maxDepth int) *Options {
	depth := 0
	start := time.Now()
	check := func() error {
		if maxDepth > 0 && depth > maxDepth {
			return NewError("U1001",
				"Stack overflow error: Check for non-terminating recursive function.  Consider rewriting as tail-recursive.")
		}
		if time.Since(start) > timeout {
			return NewError("U1001", "Expression evaluation timeout: Check for infinite loop")
		}
		return nil
	}
	return &Options{Callbacks: Callbacks{
		Enter: func(any, any) error {
			depth++
			return check()
		},
		Exit: func(any, any, any) error {
			depth--
			return check()
		},
	}}
}

func TestSuite(t *testing.T) {
	datasets := readDatasets(t)
	groups, err := os.ReadDir(filepath.Join(suiteDir, "groups"))
	if err != nil {
		t.Fatalf("cannot read the test suite: %v", err)
	}
	for _, group := range groups {
		if !group.IsDir() {
			continue
		}
		group := group.Name()
		t.Run(group, func(t *testing.T) {
			for _, testcase := range readSuiteCases(t, group) {
				testcase := testcase
				t.Run(testcase.description, func(t *testing.T) {
					runSuiteCase(t, testcase, datasets)
				})
			}
		})
	}
}

func runSuiteCase(t *testing.T, c *suiteCase, datasets map[string]any) {
	expression := c.expression(t)

	var options *Options
	if timelimit, ok := c.number("timelimit"); ok {
		if depth, ok := c.number("depth"); ok {
			options = timeboxOptions(time.Duration(timelimit)*time.Millisecond, int(depth))
		}
	}

	expr, err := CompileWithOptions(expression, options)
	if err != nil {
		// The expression failed to compile: the test case must have been
		// expecting that.
		checkExpectedError(t, c, err)
		return
	}

	input := resolveDataset(t, c, datasets)
	var bindings map[string]any
	if obj, ok := c.value(t, "bindings").(*Object); ok {
		bindings = map[string]any{}
		for _, key := range obj.Keys() {
			bindings[key], _ = obj.Get(key)
		}
	}

	result, err := expr.Evaluate(input, bindings)
	switch {
	case err != nil:
		checkExpectedError(t, c, err)
	case c.has("undefinedResult"):
		if result != nil {
			t.Errorf("%s\nexpected no result, got %s", expression, describe(result))
		}
	case c.has("result"):
		expected := c.value(t, "result")
		if !deepEqual(result, expected) {
			t.Errorf("%s\nexpected %s\ngot      %s", expression, describe(expected), describe(result))
		}
	case c.has("error") || c.has("code"):
		t.Errorf("%s\nexpected an error, got %s", expression, describe(result))
	default:
		t.Errorf("%s\nthe test case has nothing to check", expression)
	}
}

// checkExpectedError checks a reported error against what the test case
// expects.
func checkExpectedError(t *testing.T, c *suiteCase, err error) {
	t.Helper()
	jsonataErr := asError(err)
	if jsonataErr == nil {
		t.Fatalf("%s\nunexpected failure: %v", c.description, err)
	}
	switch {
	case c.has("code"):
		if jsonataErr.Code != c.text("code") {
			t.Errorf("%s\nexpected the error %s, got %s: %v",
				c.description, c.text("code"), jsonataErr.Code, err)
		}
		if c.has("token") && describe(jsonataErr.Token) != string(c.raw("token")) {
			t.Errorf("%s\nexpected the token %s, got %s",
				c.description, c.raw("token"), describe(jsonataErr.Token))
		}
	case c.has("error"):
		expected, ok := c.value(t, "error").(*Object)
		if !ok {
			t.Fatalf("%s: the expected error is not an object", c.description)
		}
		for _, key := range expected.Keys() {
			want, _ := expected.Get(key)
			got := jsonataErr.field(key)
			if key == "position" && !jsonataErr.has("position") {
				got = nil
			}
			if !deepEqual(got, want) {
				t.Errorf("%s\nexpected %s of the error to be %s, got %s",
					c.description, key, describe(want), describe(got))
			}
		}
	default:
		t.Errorf("%s\nunexpected error: %v", c.description, err)
	}
}

// resolveDataset returns the input document of a test case.
func resolveDataset(t *testing.T, c *suiteCase, datasets map[string]any) any {
	t.Helper()
	if c.has("data") {
		return c.value(t, "data")
	}
	name := c.text("dataset")
	if name == "" {
		return nil
	}
	dataset, ok := datasets[name]
	if !ok {
		t.Fatalf("%s: unknown dataset %q", c.description, name)
	}
	return dataset
}

// describe renders a value as JSON, for test failure messages.
func describe(value any) string {
	text, defined, err := Marshal(value)
	if err != nil || !defined {
		return "undefined"
	}
	return string(text)
}
