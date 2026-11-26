/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

// The jsonata command evaluates a JSONata expression against a JSON document.
//
//	jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION
//
//	-i, --input FILE      read the input document (JSON) from FILE; "-" reads
//	                       standard input. Without -i the expression is
//	                       evaluated with no input document.
//	-b, --bindings JSON   a JSON object; each member is bound as a variable.
//	--ast                 print the expression's syntax tree instead of
//	                       evaluating it.
//	--recover             compile in recovery mode; with --ast, print
//	                       {"ast": ..., "errors": ...}.
//
// The result is printed on standard output as one line of JSON, or nothing when
// the result is undefined. A JSONata error is printed on standard error as one
// line of JSON with the error's code, position, token, value and message.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/jsonata-js/jsonata"
)

func main() {
	status, err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(status)
}

// run executes one command line, returning the process's exit status. A JSONata
// error has status 1; a usage error, an unreadable input or malformed JSON has
// status 2; a failure that is not a JSONata error has status 3.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	opts, err := parseArgs(args)
	if err != nil {
		return usage(stderr, err.Error())
	}

	// without an input option the expression is evaluated with no input
	// document, which is the undefined value
	input := jsonata.Value(jsonata.Undefined{})
	if opts.input != nil {
		text, err := readInput(*opts.input, stdin)
		if err != nil {
			return usage(stderr, "cannot read input "+*opts.input)
		}
		document, err := jsonata.ParseJSON(text)
		if err != nil {
			return usage(stderr, "input is not valid JSON")
		}
		input = document
	}

	var bindings map[string]jsonata.Value
	if opts.bindings != nil {
		document, err := jsonata.ParseJSON([]byte(*opts.bindings))
		if err != nil {
			return usage(stderr, "bindings are not valid JSON")
		}
		object, ok := document.(*jsonata.Object)
		if !ok {
			return usage(stderr, "bindings must be a JSON object")
		}
		bindings = map[string]jsonata.Value{}
		for _, key := range object.Keys() {
			if value, ok := object.Get(key); ok {
				bindings[key] = value
			}
		}
	}

	expression, err := jsonata.Compile(opts.expression, &jsonata.Options{Recover: opts.recover})
	if err != nil {
		if jerr, ok := err.(*jsonata.Error); ok {
			fmt.Fprintln(stderr, jsonata.ErrorLine(jerr))
			return 1, nil
		}
		return internal(stderr)
	}

	if opts.ast {
		if opts.recover {
			// in recovery mode the errors the parser recorded are reported with
			// the tree; an expression that parsed without error has no errors
			// member
			ast := jsonata.Encode(expression.AST())
			if len(expression.Errors()) == 0 {
				fmt.Fprintf(stdout, "{\"ast\":%s}\n", ast)
				return 0, nil
			}
			fmt.Fprintf(stdout, "{\"ast\":%s,\"errors\":%s}\n", ast, jsonata.Encode(expression.Errors()))
			return 0, nil
		}
		fmt.Fprintln(stdout, jsonata.Encode(expression.AST()))
		return 0, nil
	}

	result, err := expression.Evaluate(input, bindings)
	if err != nil {
		if jerr, ok := err.(*jsonata.Error); ok {
			fmt.Fprintln(stderr, jsonata.ErrorLine(jerr))
			return 1, nil
		}
		return internal(stderr)
	}
	if jsonata.IsUndefined(result) {
		return 0, nil
	}
	fmt.Fprintln(stdout, jsonata.Encode(result))
	return 0, nil
}

// options are the options of one command line.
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
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch arg {
		case "-i", "--input", "-b", "--bindings":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("option %s needs a value", arg)
			}
			value := argv[i+1]
			i++
			if arg == "-i" || arg == "--input" {
				opts.input = &value
			} else {
				opts.bindings = &value
			}
		case "--ast":
			opts.ast = true
		case "--recover":
			opts.recover = true
		case "--":
			if opts.expression != "" || i+2 != len(argv) {
				return nil, fmt.Errorf("exactly one expression is required")
			}
			i++
			opts.expression = argv[i]
		default:
			if opts.expression != "" {
				return nil, fmt.Errorf("exactly one expression is required")
			}
			opts.expression = arg
		}
	}
	if opts.expression == "" {
		return nil, fmt.Errorf("exactly one expression is required")
	}
	return opts, nil
}

// readInput reads the input document from a file, or from standard input when
// the file is "-".
func readInput(name string, stdin io.Reader) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(name)
}

// usage reports a usage error, which exits with status 2.
func usage(stderr io.Writer, message string) (int, error) {
	fmt.Fprintf(stderr, "jsonata: %s\nusage: jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION\n", message)
	return 2, nil
}

// internal reports a failure that is not a JSONata error, which exits with
// status 3.
func internal(stderr io.Writer) (int, error) {
	fmt.Fprintln(stderr, "jsonata: internal error")
	return 3, nil
}
