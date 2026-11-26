# JSONata

JSON query and transformation language

Go implementation of the [JSONata query and transformation language](http://jsonata.org/).

* [JSONata in 5 minutes](https://www.youtube.com/embed/ZBaK40rtIBM)
* [JSONata language documentation](http://docs.jsonata.org/)
* [Try it out!](http://try.jsonata.org/)

## Installation

The library is a single Go module. Add it to a program with:

```
go get github.com/jsonata-js/jsonata
```

The command is installed with:

```
go install github.com/jsonata-js/jsonata/cmd/jsonata@latest
```

## Quick start

As a library:

```go
package main

import (
    "fmt"

    "github.com/jsonata-js/jsonata"
)

func main() {
    input, ok := jsonata.ParseJSON(`{"example": [{"value": 4}, {"value": 7}, {"value": 13}]}`)
    if !ok {
        panic("bad input")
    }
    expression := jsonata.MustCompile(`$sum(example.value)`, nil)
    result, err := expression.Evaluate(input, nil)
    if err != nil {
        panic(err)
    }
    fmt.Println(result) // 24
}
```

On the command line:

```
jsonata [-i FILE] [-b JSON] [--ast] [--recover] EXPRESSION

echo '{"name": "Wilbur"}' | jsonata -i - '"Hello, " & name'
"Hello, Wilbur"
```

The expression is the only required argument. `-i` reads the input document
from a file, or from standard input with `-`; without it the expression is
evaluated with no input document. `-b` binds each member of a JSON object as
a variable. `--ast` prints the syntax tree instead of evaluating the
expression, and `--recover` compiles in recovery mode, which collects syntax
errors instead of stopping at the first one.

The command prints the result as one line of JSON, or nothing when the result
is undefined. A JSONata error is printed as one line of JSON on standard
error with the error's code, position, token, value and message. The exit
status is 0 on success, 1 for a JSONata error, 2 for a usage failure and 3
for a failure that is not a JSONata error.

## More information
- JSONata [documentation](http://docs.jsonata.org/)
- [Embedding and extending](http://docs.jsonata.org/embedding-extending)
- [Intro talk](https://www.youtube.com/watch?v=TDWf6R8aqDo) at London Node User Group

## Contributing

See the [CONTRIBUTING.md](CONTRIBUTING.md) for details of how to contribute to this repo.
