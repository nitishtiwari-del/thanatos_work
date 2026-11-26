PyYAML
======

A full-featured YAML processing framework, ported to Go from the Python
package of the same name. The library behaves as PyYAML behaves under
CPython 3.12: the same values, the same text, the same exceptions.

## Installation

    go get github.com/yaml/pyyaml-go

The module has no dependencies outside the Go standard library and builds with
`CGO_ENABLED=0`.

## Use

```go
import yaml "github.com/yaml/pyyaml-go"

value, err := yaml.SafeLoad("key: [1, 2]\n")   // yaml.safe_load
text, err := yaml.Dump(value, yaml.NewDumpOptions()) // yaml.dump
```

A Python value is the Go value of the same kind: a `str` is a `string`, an
`int` a `*big.Int`, a `float` a `float64`, and a `list`, `tuple`, `dict` or
`set` a `*List`, `*Tuple`, `*Dict` or `*PySet`, each with the identity and the
key rules its Python counterpart has. `Repr` prints any of them as CPython's
`repr()` does.

The module-level functions of the Python package are the Go functions of the
same name: `Scan`, `Parse`, `Compose`, `ComposeAll`, `Load`, `LoadAll`,
`SafeLoad`, `SafeLoadAll`, `FullLoad`, `FullLoadAll`, `Emit`, `Serialize`,
`SerializeAll`, `Dump`, `DumpAll`, `SafeDump` and `SafeDumpAll`. A loader is
chosen with `BaseLoader`, `SafeLoader` or `FullLoader`, a dumper and every
keyword of a dump call with `DumpOptions`, and `DumpStream` is a dumper object
driven step by step.

If you don't trust the input YAML stream, use `SafeLoad`.

## Testing

    go build ./... && go vet ./... && go test ./...

## Further Information

* For more information, check the
  [PyYAML homepage](https://github.com/yaml/pyyaml).

* [PyYAML tutorial and reference](http://pyyaml.org/wiki/PyYAMLDocumentation).

* Discuss PyYAML with the maintainers on
  Matrix at https://matrix.to/#/#pyyaml:yaml.io or
  IRC #pyyaml irc.libera.chat

* Submit bug reports and feature requests to the
  [PyYAML bug tracker](https://github.com/yaml/pyyaml/issues).

## License

The PyYAML module was written by Kirill Simonov <xi@resolvent.net>.
It is currently maintained by the YAML and Python communities.

PyYAML is released under the MIT license.

See the file LICENSE for more details.
