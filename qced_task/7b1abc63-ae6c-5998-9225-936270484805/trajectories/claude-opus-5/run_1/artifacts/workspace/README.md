[![Coverage](https://api.coveragerobot.com/v1/graph/github/ryanmab/ignored/badge.svg?token=5a7fdba2f656773ef1754d0082b3c474b7bd02150827d41f6e)](https://coveragerobot.com)
[![Go Reference](https://pkg.go.dev/badge/github.com/ryanmab/ignored.svg)](https://pkg.go.dev/github.com/ryanmab/ignored)
[![Go Module](https://img.shields.io/github/v/tag/ryanmab/ignored?label=module)](https://pkg.go.dev/github.com/ryanmab/ignored)
[![Build](https://github.com/ryanmab/ignored/actions/workflows/build.yml/badge.svg)](https://github.com/ryanmab/ignored/actions/workflows/build.yml)
![GitHub License](https://img.shields.io/github/license/ryanmab/ignored)

# Ignored

A Go implementation of the `.gitignore` file format for quickly checking whether a path is ignored by
git - without invoking the git cli.

This module aims for _full behavioural parity_ with git's handling of `.gitignore` files, including support for
all core features of the format such as negation patterns, directory-only patterns, nested `.gitignore`
hierarchies, and local and global exclusion files.

The full specification of the `.gitignore` format, along with details on file precedence and hierarchy, can be
found in the [Git documentation](https://git-scm.com/docs/gitignore#_description).

## Usage

```sh
go get github.com/ryanmab/ignored
```

### Function

The primary entry point to this module is `IsIgnored`, which provides a convenient way to check whether
a path is ignored according to the `.gitignore` rules in the current repository.

It uses a global evaluator that caches discovered `.gitignore` files and their parsed glob patterns
for improved performance across repeated calls.

```go
package main

import (
	"fmt"

	"github.com/ryanmab/ignored"
)

func main() {
	fmt.Println(ignored.IsIgnored("tests/fixtures/mock-project/file.tmp"))
}
```

### Evaluator

The `Evaluator` type provides a more flexible and configurable way to evaluate paths against `.gitignore` rules.
It gives you explicit control over caching - for example, allowing multiple evaluators with independent caches -
and is useful when the global cache used by `IsIgnored` is not desirable.

```go
package main

import (
	"fmt"

	"github.com/ryanmab/ignored/evaluator"
)

func main() {
	paths := evaluator.NewEvaluator()

	fmt.Println(paths.IsIgnored("tests/fixtures/mock-project/file.tmp"))
}
```

## Comparison

### `go-gitignore` style libraries

Libraries which parse a single `.gitignore` file, such as
[`go-gitignore`](https://github.com/sabhiram/go-gitignore), are a great fit when you have one set of patterns
and want to filter names against it.

Their primary focus is matching names against patterns you hand them, rather than discovering which patterns
apply to an arbitrary path in the first place.

Like those libraries, `ignored` supports the full `.gitignore` specification, without the need to
invoke the git cli.

However, `ignored` is specifically designed for evaluating arbitrary paths against `.gitignore` rules, with
behavioural parity to git, which means discovering the `.gitignore` files, the repository exclude file and the
user's global exclude file which apply to a path, and applying them in git's order of precedence.

If you need to check whether a specific path is ignored by git, `ignored` provides an ergonomic and performant
solution without invoking the git cli.

If you're looking to match names against one set of patterns you already have, without any discovery, then a
single-file library is the best fit.

## Contributing

Contributions are very welcome!

If you have suggestions, bug reports, or would like to contribute code, please open an issue or submit a pull request.

### Testing

This module includes a comprehensive test suite to ensure behavioural parity with the git cli and adherence
to the `.gitignore` specification.

Run the tests with:

```sh
go test ./...
```
