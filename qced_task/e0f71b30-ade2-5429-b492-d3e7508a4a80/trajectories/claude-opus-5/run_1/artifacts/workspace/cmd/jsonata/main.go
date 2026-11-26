// Command jsonata evaluates a JSONata expression.
//
// Usage:
//
//	jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION
//
//	-i, --input FILE      read the input document (JSON) from FILE; "-" reads standard input.
//	                      Without -i the expression is evaluated with no input document.
//	-b, --bindings JSON   a JSON object; each member is bound as a variable ($name).
//	--ast                 print the expression's syntax tree instead of evaluating it.
//	--recover             compile in recovery mode; with --ast, print {"ast": ..., "errors": ...}.
//
// The result is written to standard output as one line of JSON, and nothing
// is written when the result is undefined. A JSONata error is reported on
// standard error as one line of JSON holding the error's code, position,
// token, value and message, and the command exits with status 1. Usage
// errors and unreadable or malformed input exit with status 2, and a
// failure that is not a JSONata error exits with status 3.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/jsonata-js/jsonata"
)

type options struct {
	input       string
	hasInput    bool
	bindings    string
	hasBindings bool
	ast         bool
	recover     bool
	expression  string
	hasExpr     bool
}

type result struct {
	status int
	stdout string
	stderr string
}

const usageLine = "usage: jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION\n"

func usage(message string) result {
	return result{status: 2, stderr: "jsonata: " + message + "\n" + usageLine}
}

var internal = result{status: 3, stderr: "jsonata: internal error\n"}

func parseArgs(argv []string) (*options, string) {
	opts := &options{}
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "-i" || arg == "--input" || arg == "-b" || arg == "--bindings":
			if i+1 >= len(argv) {
				return nil, "option " + arg + " needs a value"
			}
			i++
			if arg == "-i" || arg == "--input" {
				opts.input, opts.hasInput = argv[i], true
			} else {
				opts.bindings, opts.hasBindings = argv[i], true
			}
		case arg == "--ast":
			opts.ast = true
		case arg == "--recover":
			opts.recover = true
		case arg == "--":
			if opts.hasExpr || i+2 != len(argv) {
				return nil, "exactly one expression is required"
			}
			i++
			opts.expression, opts.hasExpr = argv[i], true
		default:
			if opts.hasExpr {
				return nil, "exactly one expression is required"
			}
			opts.expression, opts.hasExpr = arg, true
		}
	}
	if !opts.hasExpr {
		return nil, "exactly one expression is required"
	}
	return opts, ""
}

// errorLine renders a JSONata error as one line of JSON.
func errorLine(err *jsonata.Error) (string, bool) {
	report := jsonata.NewObject()
	report.Set("code", err.Code)
	if err.Position >= 0 {
		report.Set("position", float64(err.Position))
	}
	if err.Token != nil {
		report.Set("token", err.Token)
	}
	if err.Value != nil {
		report.Set("value", err.Value)
	}
	if err.Message != "" {
		report.Set("message", err.Message)
	}
	text, defined, marshalErr := jsonata.Marshal(report)
	if marshalErr != nil || !defined {
		return "", false
	}
	return string(text) + "\n", true
}

// run executes one command line. readStdin returns the standard input.
func run(argv []string, readStdin func() (string, error)) result {
	opts, parseErr := parseArgs(argv)
	if parseErr != "" {
		return usage(parseErr)
	}

	var input any
	if opts.hasInput {
		var text string
		var err error
		if opts.input == "-" {
			text, err = readStdin()
		} else {
			var data []byte
			data, err = os.ReadFile(opts.input)
			text = string(data)
		}
		if err != nil {
			return usage("cannot read input " + opts.input)
		}
		input, err = jsonata.Unmarshal([]byte(text))
		if err != nil {
			return usage("input is not valid JSON")
		}
	}

	var bindings map[string]any
	if opts.hasBindings {
		value, err := jsonata.Unmarshal([]byte(opts.bindings))
		if err != nil {
			return usage("bindings are not valid JSON")
		}
		obj, ok := value.(*jsonata.Object)
		if !ok {
			return usage("bindings must be a JSON object")
		}
		bindings = map[string]any{}
		for _, key := range obj.Keys() {
			bindings[key], _ = obj.Get(key)
		}
	}

	expr, err := jsonata.CompileWithOptions(opts.expression, &jsonata.Options{Recover: opts.recover})
	if err != nil {
		return report(err)
	}

	if opts.ast {
		tree := expr.AST()
		if opts.recover {
			wrapper := jsonata.NewObject()
			wrapper.Set("ast", tree)
			errors := jsonata.NewArray()
			for _, recorded := range expr.Errors() {
				errors.Items = append(errors.Items, recorded)
			}
			if len(errors.Items) == 0 {
				wrapper.Set("errors", nil)
			} else {
				wrapper.Set("errors", errors)
			}
			tree = wrapper
		}
		text, defined, err := jsonata.Marshal(tree)
		if err != nil || !defined {
			return internal
		}
		return result{stdout: string(text) + "\n"}
	}

	value, err := expr.Evaluate(input, bindings)
	if err != nil {
		return report(err)
	}
	if value == nil {
		return result{}
	}
	text, defined, err := jsonata.Marshal(value)
	if err != nil {
		return internal
	}
	if !defined {
		return result{}
	}
	return result{stdout: string(text) + "\n"}
}

// report turns an error into the command's output: a JSONata error is
// written as JSON, anything else is an internal error.
func report(err error) result {
	var jsonataErr *jsonata.Error
	if !errors.As(err, &jsonataErr) {
		return internal
	}
	line, ok := errorLine(jsonataErr)
	if !ok {
		return internal
	}
	return result{status: 1, stderr: line}
}

func main() {
	outcome := run(os.Args[1:], func() (string, error) {
		data, err := io.ReadAll(os.Stdin)
		return string(data), err
	})
	fmt.Fprint(os.Stdout, outcome.stdout)
	fmt.Fprint(os.Stderr, outcome.stderr)
	os.Exit(outcome.status)
}
