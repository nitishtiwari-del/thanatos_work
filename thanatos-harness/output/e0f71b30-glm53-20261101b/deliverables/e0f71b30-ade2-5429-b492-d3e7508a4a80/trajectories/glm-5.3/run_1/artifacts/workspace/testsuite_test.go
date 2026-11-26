package jsonata_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/jsonata-js/jsonata"
)

// TestTestSuite runs the language-neutral test suite in test/test-suite.
func TestTestSuite(t *testing.T) {
	root := "test/test-suite"
	groups, err := os.ReadDir(filepath.Join(root, "groups"))
	if err != nil {
		t.Fatalf("cannot read test suite groups: %v", err)
	}
	datasets := map[string]json.RawMessage{}
	names, err := os.ReadDir(filepath.Join(root, "datasets"))
	if err != nil {
		t.Fatalf("cannot read test suite datasets: %v", err)
	}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(root, "datasets", name.Name()))
		if err != nil {
			t.Fatalf("cannot read dataset: %v", err)
		}
		datasets[strings.TrimSuffix(name.Name(), ".json")] = data
	}

	total := 0
	for _, group := range groups {
		groupName := group.Name()
		cases, err := os.ReadDir(filepath.Join(root, "groups", groupName))
		if err != nil {
			t.Fatalf("cannot read group: %v", err)
		}
		for _, caseFile := range cases {
			if !strings.HasSuffix(caseFile.Name(), ".json") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(root, "groups", groupName, caseFile.Name()))
			if err != nil {
				t.Fatalf("cannot read case: %v", err)
			}
			var specs []spec
			if err := json.Unmarshal(data, &specs); err == nil && len(specs) > 0 {
				for _, s := range specs {
					total++
					runCase(t, groupName+"/"+caseFile.Name(), s, datasets)
				}
				continue
			}
			var one spec
			if err := json.Unmarshal(data, &one); err != nil {
				t.Errorf("%s/%s: cannot parse case: %v", groupName, caseFile.Name(), err)
				continue
			}
			total++
			runCase(t, groupName+"/"+caseFile.Name(), one, datasets)
		}
	}
	t.Logf("ran %d test suite cases", total)
}

// spec is one test case of the test suite.
type spec struct {
	Expr            string          `json:"expr"`
	ExprFile        string          `json:"expr-file"`
	Data            json.RawMessage `json:"data"`
	Dataset         *string         `json:"dataset"`
	Bindings        json.RawMessage `json:"bindings"`
	Result          json.RawMessage `json:"result"`
	UndefinedResult bool            `json:"undefinedResult"`
	Code            string          `json:"code"`
	Token           json.RawMessage `json:"token"`
	Error           json.RawMessage `json:"error"`
	Timelimit       *float64        `json:"timelimit"`
	Depth           *float64        `json:"depth"`
	Description     string          `json:"description"`
}

// runCase runs one test case.
func runCase(t *testing.T, name string, s spec, datasets map[string]json.RawMessage) {
	t.Helper()
	if s.ExprFile != "" {
		data, err := os.ReadFile(filepath.Join("test/test-suite/groups", name[:strings.LastIndex(name, "/")], s.ExprFile))
		if err == nil {
			s.Expr = string(data)
		}
	}
	options := &jsonata.Options{}
	if s.Depth != nil && s.Timelimit != nil {
		d := int(*s.Depth)
		options.MaxDepth = &d
	}

	expr, err := jsonata.Compile(s.Expr, options)
	if err != nil {
		// a compile error is expected when the case has a code and no result
		if s.Code != "" && len(s.Result) == 0 && s.Error == nil {
			checkError(t, name, err, s.Code, s.Token)
			return
		}
		t.Errorf("%s: unexpected compile error: %v", name, err)
		return
	}
	if s.Code != "" && len(s.Result) == 0 && s.Error == nil && s.UndefinedResult == false && s.Expr == "" {
		t.Errorf("%s: expected error %s", name, s.Code)
		return
	}

	var input jsonata.Value
	switch {
	case s.Data != nil:
		input = mustValue(t, name, s.Data)
	case s.Dataset != nil:
		if *s.Dataset != "null" {
			input = mustValue(t, name, datasets[*s.Dataset])
		}
	}

	bindings := map[string]jsonata.Value{}
	if s.Bindings != nil {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(s.Bindings, &raw); err != nil {
			t.Errorf("%s: cannot parse bindings: %v", name, err)
			return
		}
		for key, value := range raw {
			bindings[key] = mustValue(t, name, value)
		}
	}

	result, err := expr.Evaluate(input, bindings)
	if s.Code != "" && len(s.Result) == 0 && s.Error == nil {
		if err != nil {
			checkError(t, name, err, s.Code, s.Token)
			return
		}
		t.Errorf("%s: expected error %s, got %#v", name, s.Code, result)
		return
	}
	if s.Error != nil {
		if err == nil {
			t.Errorf("%s: expected error, got %#v", name, result)
			return
		}
		checkErrorObject(t, name, err, s.Error)
		return
	}
	if err != nil {
		t.Errorf("%s: unexpected evaluation error: %v", name, err)
		return
	}
	if s.UndefinedResult {
		if result != nil {
			t.Errorf("%s: expected undefined result, got %s", name, describe(result))
		}
		return
	}
	if len(s.Result) > 0 {
		expected := mustValue(t, name, s.Result)
		assertDeepEqual(t, name, expected, result)
	}
}

// mustValue parses JSON into a value, reporting a test failure if it cannot.
func mustValue(t *testing.T, name string, raw json.RawMessage) jsonata.Value {
	t.Helper()
	value, err := jsonata.ParseJSON(string(raw))
	if err != nil {
		t.Fatalf("%s: cannot parse JSON %s: %v", name, raw, err)
	}
	return value
}

// checkError reports whether err carries the expected code and token.
func checkError(t *testing.T, name string, err error, code string, token json.RawMessage) {
	t.Helper()
	jsonErr, ok := err.(*jsonata.Error)
	if !ok {
		t.Errorf("%s: error is not a JSONata error: %v", name, err)
		return
	}
	if jsonErr.ErrorCode() != code {
		t.Errorf("%s: expected error %s, got %s (%s)", name, code, jsonErr.ErrorCode(), jsonErr.ErrorMessage())
		return
	}
	if len(token) > 0 {
		expected := mustValue(t, name, token)
		actual, ok := jsonErr.ErrorToken()
		if !ok || !reflect.DeepEqual(normalize(actual), normalize(expected)) {
			t.Errorf("%s: expected token %s, got %s", name, describe(expected), describeValue(actual))
		}
	}
}

// checkErrorObject reports whether err carries the fields of the expected error.
func checkErrorObject(t *testing.T, name string, err error, expected json.RawMessage) {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(expected, &fields); err != nil {
		t.Errorf("%s: cannot parse expected error: %v", name, err)
		return
	}
	jsonErr, ok := err.(*jsonata.Error)
	if !ok {
		t.Errorf("%s: error is not a JSONata error: %v", name, err)
		return
	}
	for _, field := range sortedKeys(fields) {
		expected := mustValue(t, name, fields[field])
		var actual jsonata.Value
		switch field {
		case "code":
			actual = jsonErr.ErrorCode()
		case "position":
			if p, ok := jsonErr.ErrorPosition(); ok {
				actual = float64(p)
			}
		case "token":
			actual, _ = jsonErr.ErrorToken()
		case "value":
			actual, _ = jsonErr.ErrorValue()
		case "message":
			actual = jsonErr.ErrorMessage()
		default:
			continue
		}
		if !deepEqualValues(expected, actual) {
			t.Errorf("%s: expected error field %s to be %s, got %s",
				name, field, describe(expected), describeValue(actual))
		}
	}
}

// assertDeepEqual compares an expected JSON value with an evaluated result.
func assertDeepEqual(t *testing.T, name string, expected, actual jsonata.Value) {
	t.Helper()
	if !deepEqualValues(expected, actual) {
		t.Errorf("%s: expected %s, got %s", name, describe(expected), describe(actual))
	}
}

// deepEqualValues compares two values with the semantics of a deep equality
// check on JSON data.
func deepEqualValues(expected, actual jsonata.Value) bool {
	switch exp := expected.(type) {
	case nil:
		return actual == nil
	case jsonata.Null:
		_, ok := actual.(jsonata.Null)
		return ok
	case bool:
		act, ok := actual.(bool)
		return ok && act == exp
	case float64:
		act, ok := actual.(float64)
		if !ok {
			return false
		}
		if act != exp {
			// NaN equals NaN in a deep comparison
			return act != act && exp != exp
		}
		return true
	case string:
		act, ok := actual.(string)
		return ok && act == exp
	case *jsonata.Sequence:
		act, ok := actual.(*jsonata.Sequence)
		if !ok {
			return false
		}
		if len(exp.Items) != len(act.Items) {
			return false
		}
		for i := range exp.Items {
			if !deepEqualValues(exp.Items[i], act.Items[i]) {
				return false
			}
		}
		return true
	case *jsonata.Object:
		act, ok := actual.(*jsonata.Object)
		if !ok {
			return false
		}
		expKeys := sortedKeysOf(exp)
		actKeys := sortedKeysOf(act)
		if len(expKeys) != len(actKeys) {
			return false
		}
		for i := range expKeys {
			if expKeys[i] != actKeys[i] {
				return false
			}
		}
		for _, key := range expKeys {
			ev, _ := exp.Get(key)
			av, _ := act.Get(key)
			if !deepEqualValues(ev, av) {
				return false
			}
		}
		return true
	}
	return false
}

// sortedKeysOf returns an object's keys in sorted order.
func sortedKeysOf(o *jsonata.Object) []string {
	keys := o.Keys()
	sort.Strings(keys)
	return keys
}

// sortedKeys returns a map's keys in sorted order.
func sortedKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// normalize converts a value into a plain Go value, for comparison.
func normalize(v jsonata.Value) interface{} {
	switch value := v.(type) {
	case nil:
		return nil
	case bool:
		return value
	case float64:
		return value
	case string:
		return value
	case *jsonata.Sequence:
		items := make([]interface{}, 0, len(value.Items))
		for _, item := range value.Items {
			items = append(items, normalize(item))
		}
		return items
	case *jsonata.Object:
		entries := map[string]interface{}{}
		for _, key := range value.Keys() {
			item, _ := value.Get(key)
			entries[key] = normalize(item)
		}
		return entries
	}
	return nil
}

// describe renders a value for an error message.
func describe(v jsonata.Value) string {
	if v == nil {
		return "undefined"
	}
	if text, ok, _ := jsonata.Stringify(v, 0, nil); ok {
		return text
	}
	return fmt.Sprintf("%#v", v)
}

// describeValue renders an optional value for an error message.
func describeValue(v jsonata.Value) string {
	if v == nil {
		return "undefined"
	}
	return describe(v)
}

// TestNumberFormatting checks the string form of numbers.
func TestNumberFormatting(t *testing.T) {
	cases := []struct {
		value    float64
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{-0, "0"},
		{0.1, "0.1"},
		{1e21, "1e+21"},
		{1e-7, "1e-7"},
		{123456789012345680000, "123456789012345680000"},
	}
	for _, c := range cases {
		if got, _, _ := jsonata.Stringify(c.value, 0, nil); got != c.expected {
			t.Errorf("$string(%s): got %s, want %s", strconv.FormatFloat(c.value, 'g', -1, 64), got, c.expected)
		}
	}
}
