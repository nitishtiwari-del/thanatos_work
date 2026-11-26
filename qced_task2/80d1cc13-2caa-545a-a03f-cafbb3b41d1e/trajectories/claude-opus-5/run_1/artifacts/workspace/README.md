# glom

*Restructuring data, now in Go*

<img width="30%" align="right" src="https://raw.githubusercontent.com/mahmoud/glom/master/docs/_static/comet.png">

Real applications have real data, and real data nests. Objects inside
of objects inside of lists of objects.

glom is a powerful way to handle real-world data, featuring:

* Path-based access for nested data structures
* Readable, meaningful error messages
* Declarative data transformation, using lightweight specifications
* Pattern matching, mutation, streaming, reduction and grouping

This repository holds the Go port of glom: a dependency-free Go module
that reproduces the behaviour of the original Python library, including
its values, its reprs and its error messages.

```
go get github.com/mahmoud/glom
```

## Examples

glom works on Python-shaped values, which the package builds for you:

```go
package main

import (
	"fmt"

	glom "github.com/mahmoud/glom"
)

func main() {
	inner, _ := glom.NewDict(
		[]glom.Value{glom.String("c")},
		[]glom.Value{glom.String("d")})
	middle, _ := glom.NewDict(
		[]glom.Value{glom.String("b")},
		[]glom.Value{inner})
	target, _ := glom.NewDict(
		[]glom.Value{glom.String("a")},
		[]glom.Value{middle})

	res, err := glom.Glom(target, glom.String("a.b.c"), glom.Options{})
	if err != nil {
		panic(err)
	}
	fmt.Println(glom.Repr(res)) // 'd'
}
```

When an access fails, glom explains what it was doing:

```go
_, err := glom.Glom(target, glom.String("a.b.z"), glom.Options{})
fmt.Println(err)
// error raised while processing, details below.
//  Target-spec trace (most recent last):
//  - Target: {'a': {'b': {'c': 'd'}}}
//  - Spec: 'a.b.z'
// glom.core.PathAccessError: could not access 'z', part 2 of Path('a', 'b', 'z'), got error: KeyError('z')
```

Every spec type of the original is available: `Path`, `T`, `S`, `A`,
`Spec`, `Val`, `Vars`, `Ref`, `Auto`, `Fill`, `Pipe`, `Call`, `Invoke`,
`Coalesce`, the matching module (`Match`, `M`, `And`, `Or`, `Not`,
`Regex`, `Optional`, `Required`, `Switch`, `Check`), the mutation module
(`Assign`, `Delete`, `AssignFn`, `DeleteFn`), `Iter` and its methods, the
reduction module (`Sum`, `Fold`, `Flatten`, `Merge`) and the grouping
module (`Group`, `Avg`, `Max`, `Min`, `Limit`).

## Learn more

The documentation of the original library describes the semantics this
module implements:

* [glom Tutorial][tutorial]
* [Full API documentation at Read the Docs][rtd]
* [Original announcement blog post (2018-05-09)][glom_announce]
* [Frequently Asked Questions][faq]

[rtd]: https://glom.readthedocs.io
[tutorial]: https://glom.readthedocs.io/en/latest/tutorial.html
[faq]: https://glom.readthedocs.io/en/latest/faq.html
[glom_announce]: https://sedimental.org/glom_restructured_data.html

In the meantime, just remember: When you've got nested data, glom it! ☄️
