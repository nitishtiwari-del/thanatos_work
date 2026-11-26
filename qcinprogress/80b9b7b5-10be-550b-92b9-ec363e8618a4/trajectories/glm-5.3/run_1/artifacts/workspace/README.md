pyyaml-go
=========

A port of PyYAML to Go: a pure-Go YAML parser and emitter that reproduces
PyYAML's behaviour exactly, including its values, its output and its
exceptions.

The package `yaml` is the Go form of PyYAML's `yaml` package. A stream is a
`string` (a Python `str`) or a `[]byte` (a Python `bytes`); the documents it
holds load as Go values that stand for Python values, and print through
`Repr` exactly as CPython 3.12's `repr()` prints them:

    data, err := yaml.SafeLoad("- 1\n- [1.5, !!binary 'AB', 'x']\n")
    text, _ := yaml.Repr(data)   // "[1, [1.5, b'\\x00', 'x']]"

Dumping writes the text PyYAML writes, with its options:

    text, err := yaml.Dump(value, yaml.NewDumpOptions())
    out, err := yaml.SafeDumpAll(docs, opts)   // a string, or []byte

## Installation

The module is `github.com/yaml/pyyaml-go` and depends on nothing but the Go
standard library:

    import yaml "github.com/yaml/pyyaml-go"

## Testing

    go test ./...

## Scope

The port covers the reader, the scanner, the parser, the composer, the safe and
full constructors, the resolvers, the representer, the serializer and the
emitter, with the loaders `BaseLoader`, `SafeLoader` and `FullLoader` and the
dumpers `SafeDumper` and `Dumper`. The C extension, the unsafe loaders and the
Python-object representers are not ported.

## License

The PyYAML module was written by Kirill Simonov <xi@resolvent.net>.
It is currently maintained by the YAML and Python communities.

PyYAML is released under the MIT license.

See the file LICENSE for more details.
