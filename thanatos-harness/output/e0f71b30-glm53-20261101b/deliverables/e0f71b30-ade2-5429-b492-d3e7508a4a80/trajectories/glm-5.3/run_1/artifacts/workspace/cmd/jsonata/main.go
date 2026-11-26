// Command jsonata evaluates a JSONata expression against an input document.
//
// Usage:
//
// jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/jsonata-js/jsonata"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run executes one command line, returning the process exit status.
func run(argv []string) int {
	opts, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintf(os.Stderr, "jsonata: %s\nusage: jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION\n", err)
		return 2
	}

	var input jsonata.Value
	if opts.input != nil {
		text, rerr := readInput(*opts.input)
		if rerr != nil {
			fmt.Fprintf(os.Stderr, "jsonata: cannot read input %s\n", *opts.input)
			return 2
		}
		value, perr := jsonata.ParseJSON(text)
		if perr != nil {
			fmt.Fprintln(os.Stderr, "jsonata: input is not valid JSON")
			return 2
		}
		input = value
	}

	var bindings map[string]jsonata.Value
	if opts.bindings != nil {
		value, perr := jsonata.ParseJSON(*opts.bindings)
		if perr != nil {
			fmt.Fprintln(os.Stderr, "jsonata: bindings are not valid JSON")
			return 2
		}
		obj, ok := value.(*jsonata.Object)
		if !ok {
			fmt.Fprintln(os.Stderr, "jsonata: bindings must be a JSON object")
			return 2
		}
		bindings = map[string]jsonata.Value{}
		for _, key := range obj.Keys() {
			v, _ := obj.Get(key)
			bindings[key] = v
		}
	}

	options := &jsonata.Options{Recover: opts.recover}
	expr, cerr := jsonata.Compile(opts.expression, options)
	if cerr != nil {
		if jsonErr, ok := cerr.(*jsonata.Error); ok {
			fmt.Fprintln(os.Stderr, errorLine(jsonErr))
			return 1
		}
		fmt.Fprintln(os.Stderr, "jsonata: internal error")
		return 3
	}

	if opts.ast {
		var tree jsonata.Value = expr.AST()
		if opts.recover {
			errs := expr.Errors()
			list := make([]jsonata.Value, 0, len(errs))
			for _, e := range errs {
				list = append(list, jsonata.ErrorObject(e))
			}
			obj := jsonata.NewObject()
			obj.Set("ast", tree)
			obj.Set("errors", seqOf(list))
			tree = obj
		}
		text, ok, _ := jsonata.Stringify(tree, 0, replacer)
		if !ok {
			fmt.Fprintln(os.Stderr, "jsonata: internal error")
			return 3
		}
		fmt.Println(text)
		return 0
	}

	result, eerr := expr.Evaluate(input, bindings)
	if eerr != nil {
		if jsonErr, ok := eerr.(*jsonata.Error); ok {
			fmt.Fprintln(os.Stderr, errorLine(jsonErr))
			return 1
		}
		fmt.Fprintln(os.Stderr, "jsonata: internal error")
		return 3
	}
	if result == nil {
		return 0
	}
	text, ok, _ := jsonata.Stringify(result, 0, replacer)
	if !ok {
		fmt.Fprintln(os.Stderr, "jsonata: internal error")
		return 3
	}
	fmt.Println(text)
	return 0
}

// replacer writes function values as empty strings and leaves out host stack
// traces, mirroring the reference command line.
func replacer(key string, value jsonata.Value) (jsonata.Value, bool, error) {
	if key == "stack" {
		return nil, false, nil
	}
	if value != nil && jsonata.IsFunction(value) {
		return "", true, nil
	}
	return value, true, nil
}

// errorLine renders a JSONata error as one line of JSON.
func errorLine(err *jsonata.Error) string {
	obj := jsonata.NewObject()
	obj.Set("code", err.ErrorCode())
	if position, ok := err.ErrorPosition(); ok {
		obj.Set("position", float64(position))
	}
	if token, ok := err.ErrorToken(); ok {
		obj.Set("token", token)
	}
	if value, ok := err.ErrorValue(); ok {
		obj.Set("value", value)
	}
	if message := err.ErrorMessage(); message != "" {
		obj.Set("message", message)
	}
	text, _, _ := jsonata.Stringify(obj, 0, replacer)
	return text
}

// readInput reads the input document, from standard input when the file name
// is "-".
func readInput(name string) (string, error) {
	if name == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// options holds the parsed command line.
type options struct {
	input      *string
	bindings   *string
	ast        bool
	recover    bool
	expression string
}

// parseArgs parses the command line arguments.
func parseArgs(argv []string) (*options, error) {
	opts := &options{}
	expressionSeen := false
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch arg {
		case "-i", "--input", "-b", "--bindings":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("option %s needs a value", arg)
			}
			if arg == "-i" || arg == "--input" {
				opts.input = &argv[i+1]
			} else {
				opts.bindings = &argv[i+1]
			}
			i++
		case "--ast":
			opts.ast = true
		case "--recover":
			opts.recover = true
		case "--":
			if expressionSeen || i+2 != len(argv) {
				return nil, fmt.Errorf("exactly one expression is required")
			}
			opts.expression = argv[i+1]
			expressionSeen = true
			i++
		default:
			if expressionSeen {
				return nil, fmt.Errorf("exactly one expression is required")
			}
			opts.expression = arg
			expressionSeen = true
		}
	}
	if !expressionSeen {
		return nil, fmt.Errorf("exactly one expression is required")
	}
	return opts, nil
}

// seqOf wraps a list of values in a sequence, so that it prints as a JSON
// array.
func seqOf(values []jsonata.Value) *jsonata.Sequence {
	seq := jsonata.NewSequence()
	seq.Items = append(seq.Items, values...)
	return seq
}
