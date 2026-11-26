package jsonata

import (
	"strings"
	"testing"

	"github.com/jsonata-js/jsonata/internal/jsregexp"
)

// The tests in this file check that an expression can be given its own
// regular expression engine. Unlike the reference implementation, which
// compiles a pattern when it is evaluated, this one compiles the regular
// expression literals of an expression while the expression itself is
// compiled, so an engine that rejects a pattern reports it then.

func TestCustomRegexEngineIsUsed(t *testing.T) {
	var compiled []string
	var matched []string
	engine := func(pattern, flags string) (Regexp, error) {
		compiled = append(compiled, "/"+pattern+"/"+flags)
		return regexpFunc(func(s string, start int) *Match {
			matched = append(matched, s)
			return nil
		}), nil
	}

	expr, err := CompileWithOptions(`$replace("foo", /bar/, "baaz")`, &Options{RegexEngine: engine})
	if err != nil {
		t.Fatal(err)
	}
	result, err := expr.Evaluate(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, result, `"foo"`)
	if len(compiled) != 1 || compiled[0] != "/bar/g" {
		t.Errorf("expected the pattern /bar/g to be compiled, got %v", compiled)
	}
	if len(matched) != 1 || matched[0] != "foo" {
		t.Errorf("expected the engine to be applied to \"foo\", got %v", matched)
	}
}

// safeRegexEngine rejects the patterns that could be used for a denial of
// service attack. A real implementation would analyse the pattern properly.
func safeRegexEngine(pattern, flags string) (Regexp, error) {
	if strings.Contains(pattern, "(a+)+") {
		return nil, NewError("U1001", "Rejecting regex (potential ReDoS): "+pattern)
	}
	return jsregexp.Compile(pattern, flags)
}

func TestSafeRegexEngine(t *testing.T) {
	data := mustParse(`{"data": "aaaaaaaaaaaaaaa"}`)

	t.Run("accepts a safe pattern", func(t *testing.T) {
		expr, err := CompileWithOptions("$contains(data, /^a+$/)", &Options{RegexEngine: safeRegexEngine})
		if err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(data, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, "true")
	})

	t.Run("behaves like the built-in engine", func(t *testing.T) {
		expr, err := CompileWithOptions(`$match("ababbabbcc",/a(b+)/, 1)`, &Options{RegexEngine: safeRegexEngine})
		if err != nil {
			t.Fatal(err)
		}
		result, err := expr.Evaluate(nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, result, `{"match":"ab","index":0,"groups":["b"]}`)
	})

	t.Run("rejects a potential ReDoS attack", func(t *testing.T) {
		_, err := CompileWithOptions("$contains(data, /^(a+)+$/)", &Options{RegexEngine: safeRegexEngine})
		jsonataErr := asError(err)
		if jsonataErr == nil || jsonataErr.Code != "U1001" {
			t.Errorf("expected the error U1001, got %v", err)
		}
	})
}

// regexpFunc adapts a function to the Regexp interface.
type regexpFunc func(s string, start int) *Match

func (f regexpFunc) Exec(s string, start int) *Match { return f(s, start) }
