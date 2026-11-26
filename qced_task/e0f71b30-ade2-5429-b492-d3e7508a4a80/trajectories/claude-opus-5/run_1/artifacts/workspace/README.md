# JSONata

JSON query and transformation language

Reference implementation of the [JSONata query and transformation language](http://jsonata.org/), in Go.

* [JSONata in 5 minutes](https://www.youtube.com/embed/ZBaK40rtIBM)
* [JSONata language documentation](http://docs.jsonata.org/)
* [Try it out!](http://try.jsonata.org/)

## Installation

```
go get github.com/jsonata-js/jsonata
```

The library is written with the Go standard library alone and needs Go 1.23
or later.

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/jsonata-js/jsonata"
)

func main() {
	input, err := jsonata.Unmarshal([]byte(`{
		"example": [ {"value": 4}, {"value": 7}, {"value": 13} ]
	}`))
	if err != nil {
		log.Fatal(err)
	}

	expr, err := jsonata.Compile("$sum(example.value)")
	if err != nil {
		log.Fatal(err)
	}

	result, err := expr.Evaluate(input, nil)
	if err != nil {
		log.Fatal(err)
	}

	text, _, err := jsonata.Marshal(result) // 24
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(text))
}
```

## Values

The JSON values of the language are represented as follows.

| JSONata    | Go                                            |
| ---------- | --------------------------------------------- |
| undefined  | `nil`                                         |
| null       | `jsonata.Null`                                |
| boolean    | `bool`                                        |
| number     | `float64`                                     |
| string     | `string`                                      |
| array      | `*jsonata.Array`                              |
| object     | `*jsonata.Object`, which keeps its key order  |
| function   | a value implementing `jsonata.Callable`       |

`jsonata.Unmarshal` reads JSON text into these values and `jsonata.Marshal`
writes them back out, exactly as the reference implementation prints them.

## Variables and functions

Values and functions written in Go can be bound to the names an expression
uses:

```go
expr, err := jsonata.Compile("$greet($name)")
if err != nil {
	log.Fatal(err)
}
expr.Assign("name", "world")
err = expr.RegisterFunction("greet", jsonata.Function{
	Arity:     1,
	Signature: "<s:s>",
	Call: func(ctx *jsonata.Context, args []any) (any, error) {
		name, _ := args[0].(string)
		return "hello, " + name, nil
	},
})
```

Variables can also be bound for a single evaluation, by passing them to
`Evaluate`.

## Errors

A JSONata error - a syntax error, a type error or an error raised while the
expression is evaluated - is reported as a `*jsonata.Error`, whose `Code`,
`Position`, `Token`, `Value` and `Message` describe what went wrong:

```go
if _, err := jsonata.Compile("1+"); err != nil {
	var jsonataErr *jsonata.Error
	if errors.As(err, &jsonataErr) {
		fmt.Println(jsonataErr.Code, jsonataErr.Position) // S0207 2
	}
}
```

## Options

`jsonata.CompileWithOptions` takes the options of an expression: recovery
mode, which records syntax errors rather than reporting them and leaves them
to be read with `Errors()`; the limits that protect an evaluation from a
runaway expression (`Timeout`, `MaxDepth` and `MaxSequenceLength`); the
callbacks invoked around the evaluation of each node; and the regular
expression engine to compile the patterns of the expression with.

## Command line

The `jsonata` command evaluates an expression:

```
go install github.com/jsonata-js/jsonata/cmd/jsonata@latest

jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION
```

```
$ echo '{"example": [{"value": 4}, {"value": 7}]}' | jsonata -i - '$sum(example.value)'
11
```

| Option | Meaning |
| ------ | ------- |
| `-i`, `--input FILE` | read the input document from FILE; `-` reads standard input |
| `-b`, `--bindings JSON` | a JSON object whose members are bound as variables |
| `--ast` | print the syntax tree of the expression instead of evaluating it |
| `--recover` | compile in recovery mode; with `--ast`, print the tree and the errors |

The result is one line of JSON on standard output, and nothing at all when
the result is undefined. A JSONata error is reported as one line of JSON on
standard error and exits with status 1; a usage error or unreadable input
exits with status 2.

## More information
- JSONata [documentation](http://docs.jsonata.org/)
- [Intro talk](https://www.youtube.com/watch?v=TDWf6R8aqDo) at London Node User Group

## Contributing

See the [CONTRIBUTING.md](CONTRIBUTING.md) for details of how to contribute to this repo.
