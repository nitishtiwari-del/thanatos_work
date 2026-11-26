package jsonata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The language neutral test suite in test/test-suite describes, for each case,
// an expression, an input document, variable bindings, and the expected
// outcome: a result, an undefined result, or an error.

type testCase struct {
	Description     string                     `json:"description"`
	Expr            string                     `json:"expr"`
	ExprFile        string                     `json:"expr-file"`
	Data            json.RawMessage            `json:"data"`
	Dataset         *string                    `json:"dataset"`
	Bindings        map[string]json.RawMessage `json:"bindings"`
	Result          json.RawMessage            `json:"result"`
	UndefinedResult *bool                      `json:"undefinedResult"`
	Error           map[string]json.RawMessage `json:"error"`
	Code            string                     `json:"code"`
	Token           json.RawMessage            `json:"token"`
	TimeLimit       float64                    `json:"timelimit"`
	Depth           float64                    `json:"depth"`
}

// loadDatasets reads the input documents that the test cases name.
func loadDatasets(t *testing.T) map[string]Value {
	t.Helper()
	names, err := filepath.Glob(filepath.Join("test", "test-suite", "datasets", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	datasets := make(map[string]Value, len(names))
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		value, err := ParseJSON(data)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		datasets[strings.TrimSuffix(filepath.Base(name), ".json")] = value
	}
	return datasets
}

// groupNames lists the directories that hold test cases.
func groupNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join("test", "test-suite", "groups"))
	if err != nil {
		t.Fatal(err)
	}
	var groups []string
	for _, entry := range entries {
		if entry.IsDir() {
			groups = append(groups, entry.Name())
		}
	}
	sort.Strings(groups)
	return groups
}

// bind converts the bindings of a test case into values the library accepts.
func (c *testCase) bind() (map[string]Value, error) {
	if c.Bindings == nil {
		return nil, nil
	}
	out := make(map[string]Value, len(c.Bindings))
	for name, raw := range c.Bindings {
		value, err := ParseJSON(raw)
		if err != nil {
			return nil, err
		}
		out[name] = value
	}
	return out, nil
}

// resolveInput returns the input document that a test case evaluates against.
// A case without a document of its own and without the name of one evaluates
// with no input document at all.
func (c *testCase) resolveInput(datasets map[string]Value) (Value, error) {
	if c.Data != nil {
		return ParseJSON(c.Data)
	}
	if c.Dataset == nil {
		return Undefined{}, nil
	}
	dataset, ok := datasets[*c.Dataset]
	if !ok {
		return nil, errTestData("dataset " + *c.Dataset + " not found")
	}
	return dataset, nil
}

// errTestData reports a problem with the test data rather than with the library.
type errTestData string

func (e errTestData) Error() string { return string(e) }

// TestSuite runs the language neutral test suite.
func TestSuite(t *testing.T) {
	datasets := loadDatasets(t)
	for _, group := range groupNames(t) {
		names, err := filepath.Glob(filepath.Join("test", "test-suite", "groups", group, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		sort.Strings(names)
		for _, name := range names {
			specs, err := readCases(name)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for i := range specs {
				c := &specs[i]
				title := c.Description
				if title == "" {
					title = filepath.Base(name)
				}
				if c.ExprFile != "" {
					text, err := os.ReadFile(filepath.Join("test", "test-suite", "groups", group, c.ExprFile))
					if err != nil {
						t.Fatal(err)
					}
					c.Expr = string(text)
				}
				t.Run(group+"/"+strconv.Itoa(i)+": "+title, func(t *testing.T) {
					runCase(t, c, datasets)
				})
			}
		}
	}
}

// readCases reads the cases in one file, which holds either a list of them or a
// single one.
func readCases(name string) ([]testCase, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var specs []testCase
	if err := json.Unmarshal(data, &specs); err == nil {
		return specs, nil
	}
	var spec testCase
	if err := json.Unmarshal(data, &spec); err != nil {
		return nil, err
	}
	return []testCase{spec}, nil
}

// runCase compiles and evaluates one test case, and checks the outcome.
func runCase(t *testing.T, c *testCase, datasets map[string]Value) {
	t.Helper()
	expr, compileErr := Compile(c.Expr, nil)
	if compileErr != nil {
		if c.Code == "" {
			t.Fatalf("unexpected compile error: %v", compileErr)
		}
		checkError(t, compileErr, c.Code, c.Token)
		return
	}
	if c.TimeLimit > 0 && c.Depth > 0 {
		// the case limits how long, and how deeply, the expression may evaluate
		timeboxExpression(t, expr, c.TimeLimit, c.Depth)
	}
	input, err := c.resolveInput(datasets)
	if err != nil {
		t.Fatal(err)
	}
	bindings, err := c.bind()
	if err != nil {
		t.Fatal(err)
	}
	result, evalErr := expr.Evaluate(input, bindings)
	if evalErr != nil {
		if !isJSONataError(evalErr) {
			t.Fatalf("evaluation failed: %v", evalErr)
		}
		switch {
		case c.Error != nil:
			checkErrorMembers(t, evalErr.(*Error), c.Error)
		case c.Code != "":
			checkError(t, evalErr, c.Code, c.Token)
		default:
			t.Fatalf("unexpected evaluation error: %v", evalErr)
		}
		return
	}
	switch {
	case c.UndefinedResult != nil:
		if !isUndefined(result) {
			t.Fatalf("expected an undefined result, got %v", result)
		}
	case c.Result != nil:
		expected, err := ParseJSON(c.Result)
		if err != nil {
			t.Fatal(err)
		}
		if !isDeepEqual(result, expected) {
			t.Fatalf("expected %v, got %v", expected, result)
		}
	case c.Error != nil:
		t.Fatalf("expected an error, got result %v", result)
	case c.Code != "":
		t.Fatalf("expected error %s, got result %v", c.Code, result)
	default:
		t.Fatal("nothing to test in this test case")
	}
}

// checkError reports whether the error carries the code, and the token, that the
// test case expects.
func checkError(t *testing.T, err error, code string, token json.RawMessage) {
	t.Helper()
	jsonataErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected a JSONata error, got %v", err)
	}
	if jsonataErr.Code != code {
		t.Fatalf("expected error code %s, got %s", code, jsonataErr.Code)
	}
	if token != nil {
		expected, err := ParseJSON(token)
		if err != nil {
			t.Fatalf("the expected token is not valid JSON: %s", token)
		}
		if text, ok := expected.(string); !ok {
			t.Fatalf("the expected token is not a string: %s", token)
		} else if jsToString(jsonataErr.Token) != text {
			t.Fatalf("expected token %q, got %q", text, jsToString(jsonataErr.Token))
		}
	}
}

// checkErrorMembers reports whether the error carries every member that the test
// case expects.
func checkErrorMembers(t *testing.T, err *Error, expected map[string]json.RawMessage) {
	t.Helper()
	for name, raw := range expected {
		value, e := ParseJSON(raw)
		if e != nil {
			t.Fatalf("%s: %v", name, e)
		}
		var got Value
		switch name {
		case "code":
			got = err.Code
		case "token":
			got = err.Token
		case "value":
			got = err.Value
		case "position":
			if err.Position == nil {
				continue
			}
			got = float64(*err.Position)
		case "index":
			if err.Index == nil {
				continue
			}
			got = float64(*err.Index)
		case "message":
			got = jsToString(err.Message)
		default:
			// a member the test suite does not describe
			continue
		}
		if !isDeepEqual(got, value) {
			t.Fatalf("expected error member %s = %v, got %v", name, value, got)
		}
	}
}

// timeboxExpression guards an evaluation against a runaway expression: an
// infinite loop, or recursion that does not terminate.
func timeboxExpression(t *testing.T, expr *Expr, timeout, maxDepth float64) {
	t.Helper()
	var depth int
	start := time.Now()
	check := func() error {
		if maxDepth > 0 && depth > int(maxDepth) {
			err := newError("U1001")
			err.set("message", "Stack overflow error: Check for non-terminating recursive function.  Consider rewriting as tail-recursive.")
			return err
		}
		if float64(time.Since(start).Milliseconds()) > timeout {
			err := newError("U1001")
			err.set("message", "Expression evaluation timeout: Check for infinite loop")
			return err
		}
		return nil
	}
	expr.SetEvaluateEntry(func(e *Node, input Value, env *Frame) error {
		if env.isParallelCall {
			return nil
		}
		depth++
		return check()
	})
	expr.SetEvaluateExit(func(e *Node, input Value, env *Frame, result Value) error {
		if env.isParallelCall {
			return nil
		}
		depth--
		return check()
	})
}
