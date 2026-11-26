// Copyright (c) 2018 Chris O'Hara <cohara87@gmail.com>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

// Command validator exposes the validator library as a command line, so that
// one invocation has a standard output, a standard error and an exit status.
//
//	validator script            read JSON Lines operations from standard input
//	validator call <fn> [arg…]  call one function; standard input is its first argument unless --no-input
//	validator get <name>        print a non-function property of the library
//	validator list              print the library's property names
//	validator version           print the versions
//	validator help              print this usage
//
// Values print in the one line encoding described in the library's
// documentation: booleans as themselves, numbers after a '#', strings as JSON,
// dates after a '@', and so on.
package main

import (
	"fmt"
	"os"

	"github.com/validatorjs/validator/internal/jsdate"
	"github.com/validatorjs/validator/internal/jsstr"
	"github.com/validatorjs/validator/internal/jsvalue"
	"github.com/validatorjs/validator/internal/vjs"
)

const usage = `usage: validator-cli <command> [argument…]

  script              read JSON Lines operations from standard input
  call <fn> [arg…]    call one function, standard input first unless --no-input
  get <name>          print a property of the library
  list                print the library's property names
  version             print the versions
  help                print this usage
`

// usageError marks a problem with the way the command was invoked.
type usageError struct{ message string }

func (e *usageError) Error() string { return e.message }

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	jsvalue.SetDateParser(jsdate.Parse)
	jsvalue.SetDateDisplay(jsdate.DisplayString)
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}
	status, err := dispatch(args)
	if err != nil {
		if ue, ok := err.(*usageError); ok {
			fmt.Fprintf(os.Stderr, "validator-cli: %s\n", ue.message)
			return 2
		}
		fmt.Fprintf(os.Stderr, "validator-cli: %s\n", jsvalue.EncodeThrown(thrownOf(err))[1:])
		return 1
	}
	return status
}

// thrownOf converts a Go error into the thrown value the command reports.
func thrownOf(err error) *jsvalue.Thrown {
	if t, ok := err.(*jsvalue.Thrown); ok {
		return t
	}
	if je, ok := err.(*jsonError); ok {
		return jsvalue.ErrorfUnits("SyntaxError", jsvalue.ToUnits(je.message))
	}
	return jsvalue.Errorf("Error", "%s", err.Error())
}

// jsonError is the error the JSON parser raises.
type jsonError struct{ message string }

func (e *jsonError) Error() string { return e.message }

func dispatch(args []string) (int, error) {
	command := args[0]
	rest := args[1:]
	switch command {
	case "help", "--help", "-h":
		fmt.Print(usage)
		return 0, nil
	case "version", "--version", "-V":
		fmt.Printf("validator-cli 1.0.0 (validator.js %s)\n", vjs.Version)
		return 0, nil
	case "list":
		if len(rest) > 0 {
			return 0, &usageError{fmt.Sprintf("list takes no argument, got '%s'", rest[0])}
		}
		for _, name := range vjs.PropertyNames() {
			fmt.Println(name)
		}
		return 0, nil
	case "get":
		if len(rest) != 1 {
			return 0, &usageError{"get takes one name"}
		}
		v, err := vjs.Lookup(rest[0])
		if err != nil {
			return 0, plainError(err)
		}
		fmt.Println(jsvalue.Encode(v))
		return 0, nil
	case "script":
		if len(rest) > 0 {
			return 0, &usageError{fmt.Sprintf("script takes no argument, got '%s'", rest[0])}
		}
		return script(readStdin())
	case "call":
		return callCommand(rest)
	}
	return 0, &usageError{fmt.Sprintf("unknown command '%s'", command)}
}

// plainError turns the library's own errors into the command's error.
func plainError(err error) error {
	if t, ok := err.(*jsvalue.Thrown); ok {
		return t
	}
	return err
}

// readStdin reads the whole of standard input.
func readStdin() []byte {
	data, _ := os.ReadFile("/dev/stdin")
	return data
}

// callCommand runs the call command.
func callCommand(args []string) (int, error) {
	useStdin := true
	if len(args) > 0 && args[0] == "--no-input" {
		useStdin = false
		args = args[1:]
	}
	if len(args) == 0 {
		return 0, &usageError{"call takes a function name"}
	}
	name := args[0]
	var decoded []jsvalue.Value
	for i, text := range args[1:] {
		v, err := decodeArgument(text)
		if err != nil {
			if ue, ok := err.(*usageError); ok {
				return 0, ue
			}
			return 0, &usageError{fmt.Sprintf("argument %d: %s", i+1, err.Error())}
		}
		decoded = append(decoded, v)
	}
	var all []jsvalue.Value
	if useStdin {
		all = append(all, jsvalue.StringValue(jsstr.FromRunes([]rune(string(readStdin())))))
	}
	all = append(all, decoded...)
	result, err := vjs.Call(name, all)
	if err != nil {
		if t, ok := err.(*jsvalue.Thrown); ok {
			fmt.Fprintf(os.Stderr, "validator-cli: %s\n", jsvalue.EncodeThrown(t)[1:])
			return 1, nil
		}
		return 0, err
	}
	fmt.Println(jsvalue.Encode(result))
	return 0, nil
}

// decodeArgument reads one JSON argument, mapping the marker objects.
func decodeArgument(text string) (jsvalue.Value, error) {
	units := jsvalue.ToUnits(text)
	v, jerr := jsvalue.ParseJSON(units)
	if jerr != nil {
		return jsvalue.Value{}, &jsonError{jerr.Message}
	}
	return jsvalue.MapMarkers(v)
}

// script runs the script command over the whole of standard input.
func script(data []byte) (int, error) {
	text := string(data)
	lines := splitLines(text)
	var out []string
	failed := false
	for i, line := range lines {
		if isBlank(line) {
			continue
		}
		v, jerr := jsvalue.ParseJSON(jsvalue.ToUnits(line))
		if jerr != nil {
			return 0, &usageError{fmt.Sprintf("line %d: %s", i+1, jerr.Message)}
		}
		result, err := runOperation(v)
		if err != nil {
			if ue, ok := err.(*usageError); ok {
				return 0, &usageError{fmt.Sprintf("line %d: %s", i+1, ue.message)}
			}
			failed = true
			if chained, ok := err.(*chainedError); ok {
				out = append(out, "!"+chained.message)
				continue
			}
			if t, ok := err.(*jsvalue.Thrown); ok {
				out = append(out, jsvalue.EncodeThrown(t))
				continue
			}
			out = append(out, "!Error: "+err.Error())
			continue
		}
		out = append(out, jsvalue.Encode(result))
	}
	if len(out) > 0 {
		fmt.Println(joinLines(out))
	}
	if failed {
		return 1, nil
	}
	return 0, nil
}

// chainedError reports an error inside a chain of calls.
type chainedError struct{ message string }

func (e *chainedError) Error() string { return e.message }

// runOperation runs one script operation.
func runOperation(op jsvalue.Value) (jsvalue.Value, error) {
	if op.Kind != jsvalue.PlainObject {
		return jsvalue.Value{}, &usageError{"operation is not an object"}
	}
	if _, ok := op.Obj.GetStr("fn"); ok {
		argsV, hasArgs := op.Obj.GetStr("args")
		if !hasArgs {
			return callFromOperation(op, nil)
		}
		if argsV.Kind != jsvalue.Array {
			return jsvalue.Value{}, &usageError{"'args' is not an array"}
		}
		return callFromOperation(op, argsV.Arr)
	}
	if _, ok := op.Obj.GetStr("get"); ok {
		nameV, _ := op.Obj.GetStr("get")
		if nameV.Kind != jsvalue.String {
			return jsvalue.Value{}, &usageError{"unknown name ''"}
		}
		v, err := vjs.Lookup(jsvalue.ToString(nameV.Str))
		if err != nil {
			return jsvalue.Value{}, plainError(err)
		}
		return v, nil
	}
	if _, ok := op.Obj.GetStr("chain"); ok {
		return runChain(op)
	}
	return jsvalue.Value{}, &usageError{"operation has none of 'fn', 'get' and 'chain'"}
}

// callFromOperation decodes the arguments and calls the function.
func callFromOperation(op jsvalue.Value, args []jsvalue.Value) (jsvalue.Value, error) {
	fnV, _ := op.Obj.GetStr("fn")
	if fnV.Kind != jsvalue.String {
		return jsvalue.Value{}, &usageError{fmt.Sprintf("unknown name ''")}
	}
	name := jsvalue.ToString(fnV.Str)
	decoded := make([]jsvalue.Value, 0, len(args))
	for _, a := range args {
		m, err := jsvalue.MapMarkers(a)
		if err != nil {
			return jsvalue.Value{}, err
		}
		decoded = append(decoded, m)
	}
	return vjs.Call(name, decoded)
}

// runChain feeds a value through a list of steps.
func runChain(op jsvalue.Value) (jsvalue.Value, error) {
	chainV, _ := op.Obj.GetStr("chain")
	if chainV.Kind != jsvalue.Array {
		return jsvalue.Value{}, &usageError{"'chain' is not an array"}
	}
	inputV, _ := op.Obj.GetStr("input")
	value, err := jsvalue.MapMarkers(inputV)
	if err != nil {
		return jsvalue.Value{}, err
	}
	for i, step := range chainV.Arr {
		if step.Kind != jsvalue.Array || len(step.Arr) == 0 {
			return jsvalue.Value{}, &usageError{fmt.Sprintf("step %d is not a non-empty array", i)}
		}
		args := []jsvalue.Value{value}
		for _, a := range step.Arr[1:] {
			m, err := jsvalue.MapMarkers(a)
			if err != nil {
				return jsvalue.Value{}, &chainedError{fmt.Sprintf("step %d %s", i, jsvalue.EncodeThrown(thrownOf(err))[1:])}
			}
			args = append(args, m)
		}
		result, err := vjs.Call(jsvalue.ToString(jsvalue.ValueToString(step.Arr[0])), args)
		if err != nil {
			return jsvalue.Value{}, &chainedError{fmt.Sprintf("step %d %s", i, jsvalue.EncodeThrown(thrownOf(err))[1:])}
		}
		value = result
	}
	return value, nil
}

// splitLines splits on the line endings the language splits on.
func splitLines(text string) []string {
	var out []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			out = append(out, text[start:i])
			start = i + 1
		}
	}
	out = append(out, text[start:])
	return out
}

// isBlank reports whether a line has only whitespace.
func isBlank(line string) bool {
	for _, r := range line {
		switch r {
		case ' ', '\t', '\r', '\v', '\f':
		default:
			return false
		}
	}
	return true
}

// joinLines joins result lines with newlines.
func joinLines(lines []string) string {
	out := ""
	for i, l := range lines {
		if i > 0 {
			out += "\n"
		}
		out += l
	}
	return out
}
