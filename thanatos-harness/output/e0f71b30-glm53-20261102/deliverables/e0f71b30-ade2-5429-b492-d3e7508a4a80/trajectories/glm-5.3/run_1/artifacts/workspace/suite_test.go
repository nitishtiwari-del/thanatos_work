package jsonata

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The language-neutral test suite in test/test-suite is run here. Each case
// gives an expression, an input document (inline or a named dataset), optional
// variable bindings, and the expected outcome: a result value, an undefined
// result, an error code, or an error structure.

type suiteCase struct {
	Description     string
	Expr            string
	ExprFile        string
	Data            Value
	HasData         bool
	Dataset         string
	HasDataset      bool
	Bindings        Value
	HasBindings     bool
	Timelimit       int
	Depth           int
	Result          Value
	HasResult       bool
	UndefinedResult bool
	Error           Value
	HasError        bool
	Code            string
	Token           Value
	HasToken        bool
}

func TestTestSuite(t *testing.T) {
	datasets, groups, cases := loadSuite(t)
	for _, group := range groups {
		group := group
		groupCases := cases[group]
		t.Run(group, func(t *testing.T) {
			for _, tc := range groupCases {
				tc := tc
				name := tc.Description
				if tc.Expr != "" {
					name += ": " + tc.Expr
				}
				t.Run(name, func(t *testing.T) {
					runSuiteCase(t, datasets, group, tc)
				})
			}
		})
	}
}

// loadSuite reads the datasets and the test groups of the test suite.
func loadSuite(t *testing.T) (map[string]Value, []string, map[string][]suiteCase) {
	t.Helper()
	root := filepath.Join("test", "test-suite")
	entries, err := os.ReadDir(filepath.Join(root, "datasets"))
	if err != nil {
		t.Fatalf("reading datasets: %v", err)
	}
	datasets := map[string]Value{}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(root, "datasets", e.Name()))
		if err != nil {
			t.Fatalf("reading dataset %s: %v", e.Name(), err)
		}
		parsed, ok := ParseJSON(string(data))
		if !ok {
			t.Fatalf("dataset %s is not valid JSON", e.Name())
		}
		datasets[strings.TrimSuffix(e.Name(), ".json")] = parsed
	}
	entries, err = os.ReadDir(filepath.Join(root, "groups"))
	if err != nil {
		t.Fatalf("reading groups: %v", err)
	}
	var groups []string
	cases := map[string][]suiteCase{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		group := e.Name()
		files, err := os.ReadDir(filepath.Join(root, "groups", group))
		if err != nil {
			t.Fatalf("reading group %s: %v", group, err)
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".json") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(root, "groups", group, f.Name()))
			if err != nil {
				t.Fatalf("reading case %s/%s: %v", group, f.Name(), err)
			}
			for _, c := range parseSuiteCases(t, data, f.Name()) {
				cases[group] = append(cases[group], c)
			}
		}
		if len(cases[group]) > 0 {
			groups = append(groups, group)
		}
	}
	sort.Strings(groups)
	return datasets, groups, cases
}

// parseSuiteCases reads one test case file, which holds either a single case
// or an array of them.
func parseSuiteCases(t *testing.T, data []byte, name string) []suiteCase {
	t.Helper()
	parsed, ok := ParseJSON(string(data))
	if !ok {
		t.Fatalf("parsing case file %s: not valid JSON", name)
	}
	var objects []*Object
	if parsed.IsArray() {
		for _, item := range parsed.A.Items {
			objects = append(objects, item.O)
		}
	} else {
		objects = []*Object{parsed.O}
	}
	var list []suiteCase
	for _, o := range objects {
		c := suiteCase{}
		c.Description = o.Get("description").S
		if c.Description == "" {
			c.Description = name
		}
		c.Expr = o.Get("expr").S
		c.ExprFile = o.Get("expr-file").S
		if v := o.Get("data"); !v.IsUndefined() {
			c.Data = v
			c.HasData = true
		}
		if v := o.Get("dataset"); !v.IsUndefined() && !v.IsNull() {
			c.Dataset = v.S
			c.HasDataset = true
		}
		if v := o.Get("bindings"); !v.IsUndefined() {
			c.Bindings = v
			c.HasBindings = true
		}
		if v := o.Get("timelimit"); !v.IsUndefined() {
			c.Timelimit = int(v.N)
		}
		if v := o.Get("depth"); !v.IsUndefined() {
			c.Depth = int(v.N)
		}
		if v := o.Get("result"); !v.IsUndefined() {
			c.Result = v
			c.HasResult = true
		}
		if v := o.Get("undefinedResult"); !v.IsUndefined() {
			c.UndefinedResult = fnBooleanPlain(v)
		}
		if v := o.Get("error"); !v.IsUndefined() {
			c.Error = v
			c.HasError = true
		}
		c.Code = o.Get("code").S
		if v := o.Get("token"); !v.IsUndefined() {
			c.Token = v
			c.HasToken = true
		}
		list = append(list, c)
	}
	return list
}

// runSuiteCase evaluates one test case and checks the outcome against the
// case's expectation.
func runSuiteCase(t *testing.T, datasets map[string]Value, group string, tc suiteCase) {
	t.Helper()
	exprText := tc.Expr
	if tc.ExprFile != "" {
		data, err := os.ReadFile(filepath.Join("test", "test-suite", "groups", group, tc.ExprFile))
		if err != nil {
			t.Fatalf("reading expr-file: %v", err)
		}
		exprText = string(data)
	}
	input := Undefined()
	if tc.HasData {
		input = tc.Data
	} else if tc.HasDataset {
		data, ok := datasets[tc.Dataset]
		if !ok {
			t.Fatalf("unknown dataset %s", tc.Dataset)
		}
		input = data
	}

	var bindings map[string]Value
	if tc.HasBindings {
		bindings = map[string]Value{}
		for _, key := range tc.Bindings.O.Keys() {
			bindings[key] = tc.Bindings.O.Get(key)
		}
	}

	// a test case may ask for a time or stack limit; the reference harness
	// raises its own U1001 code for a runaway expression, and the library
	// raises D1011 (stack) or D1012 (timeout)
	var options *Options
	if tc.Timelimit > 0 || tc.Depth > 0 {
		options = &Options{Timeout: tc.Timelimit, Stack: tc.Depth}
	}
	expr, err := Compile(exprText, options)
	if err != nil {
		// the reference harness catches compile errors and checks the code
		if tc.Code == "" && !tc.HasError {
			t.Fatalf("unexpected error: %v", err)
		}
		checkError(t, err, tc)
		return
	}
	if tc.Code == "" && !tc.HasError && !tc.HasResult && !tc.UndefinedResult {
		t.Fatal("nothing to test in this test case")
	}
	result, err := expr.Evaluate(input, bindings)
	if err != nil {
		checkError(t, err, tc)
		return
	}
	if tc.Code != "" || tc.HasError {
		t.Errorf("expected error %s, got a result", tc.Code)
		return
	}
	if tc.UndefinedResult {
		if !result.IsUndefined() {
			t.Errorf("expected undefined, got %s", preview(result))
		}
		return
	}
	if tc.HasResult {
		if !suiteDeepEqual(result, tc.Result) {
			got, want := stringifyForCompare(result), stringifyForCompare(tc.Result)
			t.Errorf("result mismatch\n got: %s\nwant: %s", got, want)
		}
	}
}

// suiteDeepEqual compares a result with the result that the test case expects,
// the way the reference test harness does: arrays by their elements and
// objects by their members, in either order, ignoring the flags that the
// evaluator attaches to sequences.
func suiteDeepEqual(lhs, rhs Value) bool {
	if lhs.Kind != rhs.Kind {
		return false
	}
	switch lhs.Kind {
	case KindUndefined, KindNull:
		return true
	case KindBool:
		return lhs.B == rhs.B
	case KindNumber:
		return lhs.N == rhs.N
	case KindString:
		return lhs.S == rhs.S
	case KindArray:
		if len(lhs.A.Items) != len(rhs.A.Items) {
			return false
		}
		for i := range lhs.A.Items {
			if !suiteDeepEqual(lhs.A.Items[i], rhs.A.Items[i]) {
				return false
			}
		}
		return true
	case KindObject:
		lkeys := append([]string(nil), lhs.O.Keys()...)
		rkeys := append([]string(nil), rhs.O.Keys()...)
		if len(lkeys) != len(rkeys) {
			return false
		}
		sort.Strings(lkeys)
		sort.Strings(rkeys)
		for i := range lkeys {
			if lkeys[i] != rkeys[i] {
				return false
			}
		}
		for _, k := range lkeys {
			if !suiteDeepEqual(lhs.O.Get(k), rhs.O.Get(k)) {
				return false
			}
		}
		return true
	}
	// functions and regular expressions compare by reference
	return lhs.F == rhs.F && lhs.R == rhs.R
}

// checkError compares an error with the error that the test case expects.
func checkError(t *testing.T, err error, tc suiteCase) {
	t.Helper()
	jerr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected a JSONata error, got %v", err)
	}
	if tc.Code == "U1001" {
		// the reference harness raises U1001 for a runaway expression; the
		// library raises D1011 (stack) or D1012 (timeout)
		if jerr.Code != "D1011" && jerr.Code != "D1012" {
			t.Errorf("expected a runaway guardrail error, got %s", jerr.Code)
		}
		return
	}
	if tc.HasError {
		for _, key := range tc.Error.O.Keys() {
			want := tc.Error.O.Get(key)
			got, has := suiteErrorField(jerr, key)
			if !has {
				t.Errorf("error is missing %s", key)
				continue
			}
			if !suiteDeepEqual(got, want) {
				t.Errorf("error field %s: got %s, want %s", key, preview(got), preview(want))
			}
		}
		return
	}
	if tc.Code != "" && jerr.Code != tc.Code {
		t.Errorf("expected code %s, got %s (%s)", tc.Code, jerr.Code, preview(Str(jerr.Error())))
	}
	if tc.HasToken {
		if !suiteDeepEqual(jerr.Token, tc.Token) {
			t.Errorf("expected token %s, got %s", preview(tc.Token), preview(jerr.Token))
		}
	}
}

// suiteErrorField reads one field of an error, the way the test suite names
// them. The bool result reports whether the error carries the field.
func suiteErrorField(jerr *Error, key string) (Value, bool) {
	switch key {
	case "code":
		return Str(jerr.Code), true
	case "position":
		if jerr.Position == nil {
			return Undefined(), false
		}
		return Num(float64(*jerr.Position)), true
	case "token":
		return jerr.Token, !jerr.Token.IsUndefined()
	case "value":
		return jerr.Value, !jerr.Value.IsUndefined()
	case "message":
		if jerr.Message == nil {
			return Undefined(), false
		}
		return Str(*jerr.Message), true
	case "functionName":
		if jerr.FunctionName == "" {
			return Undefined(), false
		}
		return Str(jerr.FunctionName), true
	case "error":
		if jerr.Wrapped == nil {
			return Undefined(), false
		}
		return suiteErrorValue(jerr.Wrapped), true
	}
	return Undefined(), false
}

// suiteErrorValue renders an error as the object that the reference
// implementation's error values take.
func suiteErrorValue(jerr *Error) Value {
	obj := NewObject()
	obj.Set("code", Str(jerr.Code))
	if jerr.Position != nil {
		obj.Set("position", Num(float64(*jerr.Position)))
	}
	if !jerr.Token.IsUndefined() {
		obj.Set("token", jerr.Token)
	}
	if !jerr.Value.IsUndefined() {
		obj.Set("value", jerr.Value)
	}
	if jerr.Message != nil {
		obj.Set("message", Str(*jerr.Message))
	}
	return Obj(obj)
}

// stringifyForCompare renders a value for a readable comparison message.
func stringifyForCompare(v Value) string {
	s, ok, err := jsonStringify(v, plainStringify, 0)
	if err != nil || !ok {
		return preview(v)
	}
	return s
}

// preview renders a short description of a value.
func preview(v Value) string {
	s, ok, err := jsonStringify(v, plainStringify, 0)
	if err != nil {
		return v.TypeOf()
	}
	if !ok {
		return "undefined"
	}
	if len(s) > 120 {
		s = s[:120] + "..."
	}
	return s
}
