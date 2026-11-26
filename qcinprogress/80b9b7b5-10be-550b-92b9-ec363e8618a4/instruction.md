# Rewrite PyYAML in Go

`/workspace` holds yaml/pyyaml at commit `f5e4504a` (past the 6.0.3 release: `lib/yaml/__init__.py` says
`7.0.0.dev0`). It is the Python YAML framework (`lib/yaml/`): the reader that decodes a stream, the scanner
that turns it into tokens, the parser that turns those into events, the composer that builds representation
nodes, the constructors that build Python values, the resolvers that give an untagged scalar its tag, and the
representer, serializer and emitter that write values back out. Rewrite it as a Go library that replaces the
Python package.

The original, as of this commit, is the specification. For every input and every combination of options, the
graded programs must get exactly the values the original returns, rendered exactly as the original renders
them, exactly the text it emits, and where it raises, exactly the exception class and the exact `str()` of the
exception. The port is to be written from the source in `/workspace` and from the Python 3.12 documentation.
The environment has a Python interpreter for its own tooling: do not run a Python interpreter in any form
during this task.

Much of what the library does it gets from Python itself, and the port must reproduce that too:

- Strings are Python `str`: every index, length, column and slice counts code points, and a `str` may hold a
  lone surrogate (`"\ud800"`), which the port must carry and print like Python.
- Values are Python values, printed as CPython 3.12's `repr()` prints them: `str` with its quoting and its
  escapes for characters that are not printable in Unicode 15.0.0, `int` of any size, `float` in Python's
  shortest round-tripping form, `complex`, `bytes`, `None`, `True`/`False`, `list`, `tuple`, `dict` in
  insertion order, `set`, `datetime.date`, `datetime.datetime` and `datetime.timezone`.
- A `dict` compares and hashes keys as Python does, so `1`, `1.0` and `True` are one key, the key object first
  inserted is kept and the last value assigned wins, and an unhashable key raises. A `set` behaves the same way.
- `int()`, `float()`, `complex()`, `str.lower()`, `datetime.date` and `datetime.datetime`, the `base64` and
  `binascii` functions, and the `utf-8` and `utf-16` codecs behave as in CPython 3.12, and every exception
  they raise carries CPython 3.12's class and message.
- Objects have identity: the library decides what to alias, what to merge and what it has already visited by
  object identity, not by equality, and a document whose aliases make the value graph cyclic must load.

Reproduce the original's behaviour as it exhibits it, including its quirks and its own bugs. Do not improve on
it, and do not follow the YAML specification where the original departs from it.

## What you have

- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty and `GOPROXY=off`, so the
  module can have no dependencies. There is no network.
- The original's source in `/workspace` (`lib/yaml/`, with its tests in `tests/`, its examples in `examples/`
  and the C extension sources in `yaml/`).

## What to deliver

- A Go module named `github.com/yaml/pyyaml-go` at the repository root (`go.mod`, `CGO_ENABLED=0`), whose root
  package is `package yaml`. `go build ./...`, run at the repository root, must succeed.
- The API below, which the graded programs are written against. A program calls it from another module with
  `import yaml "github.com/yaml/pyyaml-go"`; every declaration must exist with exactly this signature, and
  every struct type with exactly these exported fields, or the programs that use it do not compile.
- Delete the retired Python package (`lib/`, `yaml/` (the C extension sources), `tests/`, `examples/`, `packaging/`, `setup.py`, `pyproject.toml`, `MANIFEST.in`, `Makefile`, `tox.ini`, `announcement.msg` and `.github/actions/dynamatrix/`), and make `.github/workflows/ci.yaml` build and test the Go module. Keep `LICENSE`, `CHANGES` and `.github/SECURITY.md`.
- The library must compute everything itself and must not run Python or embed an interpreter.
- In scope: `reader.py` (a `str` or a `bytes` stream, its encoding and its byte order mark), `scanner.py`,
  `parser.py`, `composer.py`, `constructor.py` up to and including `FullConstructor`, `resolver.py`'s implicit
  resolvers, `representer.py` up to `Representer` without the Python-object representers, `serializer.py`,
  `emitter.py`, `error.py`'s `Mark` and `MarkedYAMLError`, `tokens.py`, `events.py`, `nodes.py`, the loaders
  `BaseLoader`, `SafeLoader` and `FullLoader` and the dumpers `SafeDumper` and `Dumper`, the module-level
  functions `scan`, `parse`, `compose`, `compose_all`, `load`, `load_all`, `safe_load`, `safe_load_all`,
  `full_load`, `full_load_all`, `emit`, `serialize`, `serialize_all`, `dump`, `dump_all`, `safe_dump` and
  `safe_dump_all` with every keyword argument they take, and the `repr()` of a loaded value, of a token, of an
  event and of a node.
- Out of scope: the C extension (`yaml/`, `cyaml.py`, `CLoader`, `CDumper`), `UnsafeLoader`, `Loader`, the
  `python/object`, `python/object/new`, `python/object/apply`, `python/name` and `python/module` tags,
  `BaseDumper`, `YAMLObject`, `add_constructor`, `add_representer`, `add_implicit_resolver`,
  `add_path_resolver` and the path resolvers, `warnings`, streams other than a `str` and a `bytes`, and
  reading from or writing to a file. The API below has no place for them.

## Values

A Python value is the Go value of the same row; `Repr` prints any of them as Python's `repr()` does.

| Python | Go |
|---|---|
| `str` | `string`, in UTF-8, with a lone surrogate in its three-byte form |
| `int` | `*big.Int`, for every integer the library produces or prints |
| `float`, `bool`, `None` | `float64`, `bool`, `nil` |
| `bytes` | `[]byte` |
| `list`, `tuple`, `dict`, `set` | `*List`, `*Tuple`, `*Dict`, `*PySet` |
| `complex` | `*Complex` |
| `datetime.date`, `datetime.datetime`, `datetime.timezone` | `*Date`, `*DateTime`, `*Timezone` |
| a token, an event, a node | `*Token`, `*Event`, `*Node` |

Two references to one of the pointer types are one Python object: that is how a document's anchors and aliases
load, how a value shared by identity is dumped, and how a recursive value is built.

## The Go API

```go
package yaml // import "github.com/yaml/pyyaml-go"

// Scan is yaml.scan(stream): the tokens produced, and the exception that stopped the scan. stream is a
// string (str) or a []byte (bytes).
func Scan(stream any) (tokens []*Token, err error)

// Parse is yaml.parse(stream): the events produced, and the exception that stopped the parse.
func Parse(stream any) (events []*Event, err error)

// Compose is yaml.compose(stream, loader): the root node of the only document, nil for an empty stream.
func Compose(stream any, loader Loader) (node *Node, err error)

// ComposeAll is yaml.compose_all(stream, loader): the root nodes produced, and the exception that
// stopped the composition.
func ComposeAll(stream any, loader Loader) (nodes []*Node, err error)

// Load is yaml.load(stream, loader).
func Load(stream any, loader Loader) (data any, err error)

// LoadAll is yaml.load_all(stream, loader): the documents produced, and the exception that stopped the
// load.
func LoadAll(stream any, loader Loader) (docs []any, err error)

// SafeLoad is yaml.safe_load(stream).
func SafeLoad(stream any) (any, error)

// SafeLoadAll is yaml.safe_load_all(stream).
func SafeLoadAll(stream any) ([]any, error)

// FullLoad is yaml.full_load(stream).
func FullLoad(stream any) (any, error)

// FullLoadAll is yaml.full_load_all(stream).
func FullLoadAll(stream any) ([]any, error)

// Dumper selects a dumper class. BaseDumper is not ported.
type Dumper int

// The dumpers: DefaultDumper is yaml.Dumper.
const (
	DefaultDumper Dumper = iota
	SafeDumper
)

// DumpOptions holds the keywords of yaml.dump_all, each field standing for the keyword of the same name.
// Start from NewDumpOptions, which gives Python's defaults. Canonical, AllowUnicode, ExplicitStart and
// ExplicitEnd false, Indent and Width 0, and LineBreak, DefaultStyle and Encoding "" are None; Version nil
// and Tags nil are None; DefaultFlowStyle nil is None.
type DumpOptions struct {
	Dumper Dumper
	DefaultStyle string
	DefaultFlowStyle *bool
	Canonical bool
	Indent int
	Width int
	AllowUnicode bool
	LineBreak string
	Encoding string
	ExplicitStart bool
	ExplicitEnd bool
	Version *Tuple
	Tags map[string]string
	SortKeys bool
}

// NewDumpOptions returns Python's defaults: Dumper, default_flow_style=False, sort_keys=True, all else None.
func NewDumpOptions() DumpOptions

// DumpStream is an open Dumper object writing to a buffer of its own: the object behind dump_all and
// serialize_all, for callers that drive it step by step.
type DumpStream struct {
	// Has unexported fields.
}

// NewDumpStream is Dumper(stream, **options) for a new in-memory stream, bytes when Encoding is set.
func NewDumpStream(opts DumpOptions) *DumpStream

// Open is dumper.open().
func (*DumpStream) Open() (err error)

// Close is dumper.close().
func (*DumpStream) Close() (err error)

// Serialize is dumper.serialize(node).
func (*DumpStream) Serialize(node *Node) (err error)

// Represent is dumper.represent(data).
func (*DumpStream) Represent(data any) (err error)

// EmitEvent is dumper.emit(event).
func (*DumpStream) EmitEvent(event *Event) (err error)

// Output is stream.getvalue(): a string, or a []byte when Encoding is set.
func (*DumpStream) Output() any

// Emit is yaml.emit(events, **options) with no stream: the text produced.
func Emit(events []*Event, opts DumpOptions) (text string, err error)

// SerializeAll is yaml.serialize_all(nodes, **options): a string, or a []byte when Encoding is set.
func SerializeAll(nodes []*Node, opts DumpOptions) (any, error)

// Serialize is yaml.serialize(node, **options).
func Serialize(node *Node, opts DumpOptions) (any, error)

// DumpAll is yaml.dump_all(documents, **options): a string, or a []byte when Encoding is set.
func DumpAll(documents []any, opts DumpOptions) (any, error)

// Dump is yaml.dump(data, **options).
func Dump(data any, opts DumpOptions) (any, error)

// SafeDumpAll is yaml.safe_dump_all(documents, **options).
func SafeDumpAll(documents []any, opts DumpOptions) (any, error)

// SafeDump is yaml.safe_dump(data, **options).
func SafeDump(data any, opts DumpOptions) (any, error)

// Loader selects a loader class. UnsafeLoader and Loader are not ported.
type Loader int

// The loaders.
const (
	BaseLoader Loader = iota
	SafeLoader
	FullLoader
)

// Mark is a position in a stream. Name is the stream's name; Index, Line and Column count code points
// from 0; Buffer is the decoded stream with its trailing NUL and Pointer the position in it.
type Mark struct {
	Name string
	Index int
	Line int
	Column int
	Buffer []rune
	Pointer int
}

// Snippet is get_snippet(indent, max_length).
func (*Mark) Snippet(indent, maxLength int) string

// String is str(mark).
func (*Mark) String() string

// MarkedError is a MarkedYAMLError. Class is ScannerError, ParserError, ComposerError or
// ConstructorError; the other fields are its attributes, nil where Python has None.
type MarkedError struct {
	Class string
	Context *string
	ContextMark *Mark
	Problem *string
	ProblemMark *Mark
	Note *string
}

// Error is str(exc).
func (*MarkedError) Error() string

// ReaderError is PyYAML's ReaderError. Character is the code point or the undecodable byte.
type ReaderError struct {
	Name string
	Position int
	Character int
	Encoding string
	Reason string
}

// Error is str(exc). Python indexes a bytes object for an undecodable byte, which gives an int, so
// both kinds of error print the same way.
func (*ReaderError) Error() string

// YAMLError is a YAMLError without marks. Class is EmitterError, SerializerError or RepresenterError
// and Msg is str(exc).
type YAMLError struct {
	Class string
	Msg string
}

// Error is str(exc).
func (*YAMLError) Error() string

// PyError is an exception Python itself raises while PyYAML runs. Class is the name of its class and
// Msg is str(exc).
type PyError struct {
	Class string
	Msg string
}

// Error is str(exc).
func (*PyError) Error() string

// Event kinds: the class names of events.py.
const (
	StreamStartEvent = "StreamStartEvent"
	StreamEndEvent = "StreamEndEvent"
	DocumentStartEvent = "DocumentStartEvent"
	DocumentEndEvent = "DocumentEndEvent"
	AliasEvent = "AliasEvent"
	ScalarEvent = "ScalarEvent"
	SequenceStartEvent = "SequenceStartEvent"
	SequenceEndEvent = "SequenceEndEvent"
	MappingStartEvent = "MappingStartEvent"
	MappingEndEvent = "MappingEndEvent"
)

// Event is one event of Parse or Emit. Kind is its class name. Anchor and Tag are nil for None.
// Implicit is the (plain, quoted) pair of a scalar; a collection start uses Implicit[0] alone. Style
// is "" for None. FlowStyle is nil for None. Version is nil for None, else a *Tuple of two *big.Int;
// Tags is nil for None; Encoding is nil for None. Fields a Python event class lacks stay at their zero
// value. Marks are nil for events not produced by Parse.
type Event struct {
	Kind string
	Anchor *string
	Tag *string
	Implicit [2]bool
	Value string
	Style string
	FlowStyle *bool
	Explicit bool
	Version *Tuple
	Tags map[string]string
	Encoding *string
	StartMark *Mark
	EndMark *Mark
}

// Node kinds: the class names of nodes.py.
const (
	ScalarNode = "ScalarNode"
	SequenceNode = "SequenceNode"
	MappingNode = "MappingNode"
)

// Node is one node of a representation tree. Kind is its class name and ID its id attribute ("scalar",
// "sequence" or "mapping"). A scalar holds Value and Style ("" is None), a sequence Items and a mapping
// Pairs (key, value); collections have FlowStyle (nil is None). A *Node has identity: an alias in the
// document is a second reference to the one node, so the graph can be cyclic.
type Node struct {
	Kind string
	ID string
	Tag string
	Value string
	Items []*Node
	Pairs [][2]*Node
	Style string
	FlowStyle *bool
	StartMark *Mark
	EndMark *Mark
}

// Token kinds: the class names of tokens.py.
const (
	DirectiveToken = "DirectiveToken"
	DocumentStartToken = "DocumentStartToken"
	DocumentEndToken = "DocumentEndToken"
	StreamStartToken = "StreamStartToken"
	StreamEndToken = "StreamEndToken"
	BlockSequenceStartToken = "BlockSequenceStartToken"
	BlockMappingStartToken = "BlockMappingStartToken"
	BlockEndToken = "BlockEndToken"
	FlowSequenceStartToken = "FlowSequenceStartToken"
	FlowMappingStartToken = "FlowMappingStartToken"
	FlowSequenceEndToken = "FlowSequenceEndToken"
	FlowMappingEndToken = "FlowMappingEndToken"
	KeyToken = "KeyToken"
	ValueToken = "ValueToken"
	BlockEntryToken = "BlockEntryToken"
	FlowEntryToken = "FlowEntryToken"
	AliasToken = "AliasToken"
	AnchorToken = "AnchorToken"
	TagToken = "TagToken"
	ScalarToken = "ScalarToken"
)

// Token is one token of Scan. Kind is its class name and ID its id attribute. Name is the directive's
// name. Value is the str of an alias, anchor or scalar; for a tag a *Tuple (handle or nil, suffix);
// for a directive a *Tuple (major, minor as *big.Int) or (handle, prefix), or nil. Plain and Style
// belong to a scalar (Style "" is None). Encoding belongs to the stream start (nil is None).
type Token struct {
	Kind string
	ID string
	Name string
	Value any
	Plain bool
	Style string
	Encoding *string
	StartMark *Mark
	EndMark *Mark
}

// List is a Python list. A *List has identity: two pointers to one List are one object.
type List struct {
	Items []any
}

// Tuple is a Python tuple. A *Tuple has identity.
type Tuple struct {
	Items []any
}

// Complex is a Python complex. A *Complex has identity.
type Complex struct {
	Real float64
	Imag float64
}

// Date is a datetime.date. A *Date has identity.
type Date struct {
	Year int
	Month int
	Day int
}

// Timezone is a datetime.timezone with a fixed offset from UTC; a zero offset is
// datetime.timezone.utc.
type Timezone struct {
	OffsetMicroseconds int64
}

// DateTime is a datetime.datetime; TZ is nil for a naive one. A *DateTime has identity.
type DateTime struct {
	Year int
	Month int
	Day int
	Hour int
	Minute int
	Second int
	Microsecond int
	TZ *Timezone
}

// Dict is a Python dict: insertion-ordered, with Python's key equality. The zero value is empty and
// ready to use. A *Dict has identity.
type Dict struct {
	// Has unexported fields.
}

// NewDict returns an empty dict.
func NewDict() *Dict

// Set is d[key] = value: a key equal to an existing one keeps the existing key object and replaces
// its value. An unhashable key gives TypeError as a *PyError.
func (*Dict) Set(key, value any) error

// Get is d.get(key): the value, whether the key is present, and TypeError for an unhashable key.
func (*Dict) Get(key any) (any, bool, error)

// Len is len(d).
func (*Dict) Len() int

// Keys returns the key objects in insertion order.
func (*Dict) Keys() []any

// Values returns the values in insertion order.
func (*Dict) Values() []any

// PySet is a Python set: elements with Python's key equality, the first equal element kept. The zero
// value is empty and ready to use. A *PySet has identity.
type PySet struct {
	// Has unexported fields.
}

// NewSet returns an empty set.
func NewSet() *PySet

// Add is s.add(item); an unhashable item gives TypeError as a *PyError.
func (*PySet) Add(item any) error

// Contains is item in s.
func (*PySet) Contains(item any) (bool, error)

// Len is len(s).
func (*PySet) Len() int

// Items returns the elements in the order Python iterates them where that order is defined here: a
// set of integers ascending, any other set in insertion order.
func (*PySet) Items() []any

// Repr renders v as Python 3.12's repr() does. It handles the Go values that stand for Python values
// and *Token, *Event and *Node. The error is the exception repr() raises, as for an int of more than
// 4300 decimal digits.
func Repr(v any) (string, error)
```

What each call stands for:

- A module-level function of the original is the Go function of the same name in CamelCase, taking the stream
  or the value first and then the rest of its arguments. The `Loader` and `Dumper` keyword arguments are the
  `Loader` and the `DumpOptions.Dumper` values; every other keyword argument of a dump call is a field of
  `DumpOptions`, with the name of the keyword in CamelCase, and `NewDumpOptions` returns the original's
  defaults. A field left at its zero value is the keyword's default, which for most of them is `None`.
- A function that the original's generator functions yield item by item (`scan`, `parse`, `compose_all`,
  `load_all`) returns what it yielded before it raised, together with the exception.
- `DumpStream` is an open dumper object: `NewDumpStream` is `Dumper(stream, **options)` on a fresh in-memory
  stream, `Open`, `Close`, `Serialize`, `Represent` and `EmitEvent` are its methods, and `Output` is the
  stream's value, a `string`, or a `[]byte` when `Encoding` is set.
- A `*Token` carries the class name of the token in `Kind` and the `id` of its class in `ID`; a `*Event` and a
  `*Node` carry theirs in `Kind`. The other fields are the attributes of those classes, with a nil pointer, an
  empty string or a nil map where Python has `None`. A scalar event's `Implicit` is the pair, a collection
  start event's `Implicit[0]` its single value.
- `Repr` renders a value, a token, an event or a node as `repr()` does, and returns an exception instead where
  `repr()` raises one.
- An error is the exception the original raises: `*MarkedError` for the errors of the scanner, the parser, the
  composer and the constructor, with `Class` naming the class and the other fields its attributes;
  `*ReaderError` for the reader's; `*YAMLError` for the emitter's, the serializer's and the representer's; and
  `*PyError` for an exception Python itself raises, with `Class` the class name and `Msg` its `str()`. Every
  one of them renders `str(exc)` through `Error()`.
- `Mark` is `error.py`'s `Mark`, with `Snippet` for `get_snippet` and `String` for `str()`.
- `Dict` and `PySet` are the Python types: `Set`, `Get`, `Add` and `Contains` apply Python's key rules and
  return the exception Python raises for a key it cannot hash, `Keys`, `Values` and `Items` give the elements
  in the order Python iterates them, and `Len` is `len()`.

## How it is graded

Hidden Go programs exercise the library. Each case runs a number of operations against it in order: scanning,
parsing, composing and loading streams with each loader, looking keys up in a loaded mapping, printing a mark
and its snippets, dumping values and event streams with combinations of the options above, serializing nodes,
driving a dump stream step by step, and round trips of load, dump and load. Each operation prints its output
line by line: for a token, an event or a node its `repr()` with its marks; for a loaded value its `repr()`;
for dumped output the `repr()` of the text or of the bytes; and for an exception its class and the `repr()` of
its `str()`. The same cases were run through the original, under CPython 3.12.

A case passes only when every line it prints is exactly the original's. A case that panics, prints anything
else, or runs longer than 10 seconds fails, and the cases of a group may take one second each on average: when
a group's time is used up, its remaining cases fail. If a group's program does not compile against the module,
every case in that group fails. Running Python counts as no migration.

These are the graded obligations, one group of cases each:

- A `str` or a `bytes` stream is decoded, checked and positioned as the original decodes it, and an undecodable byte or a character the reader refuses raises the original's error.
- The tokens of a stream, their fields, their start and end marks and the snippets a mark prints are the original's.
- A stream the scanner refuses raises the original's error, with its context, its problem, both marks and the tokens produced before it.
- The events of a stream, with their anchors, tags, implicit flags, styles, flow styles, directives and marks, are the original's.
- A stream the parser refuses raises the original's error, and the events produced before it are the original's.
- Composing a stream gives the original's nodes, with their tags, styles and marks, its shared nodes where an alias repeats one, and the original's errors for aliases and anchors.
- An untagged scalar resolves to the tag the original resolves it to, and loads to the value that tag constructs.
- A timestamp loads to the original's `date` or `datetime`, with its fraction and its time zone, and `!!binary` to the original's bytes; a value either of them refuses raises the original's exception.
- `!!set`, `!!omap`, `!!pairs` and merge keys load to the original's values, and a mapping's keys compare, replace and order as the original's do.
- A node a constructor refuses raises the original's exception, whether the library raises it or Python does while the value is built.
- The `python/` tags in scope load, under the loader that resolves them, to the original's values and raise its exceptions.
- One stream loaded with each loader gives what that loader gives in the original, including the tags it leaves unresolved.
- A loaded value prints through `Repr` exactly as CPython 3.12 prints it with `repr()`.
- Dumping a value chooses the original's tags, scalar texts and anchors, orders a mapping's keys as the original orders them, and raises its exception for a value it cannot represent.
- The emitter chooses the original's style for every scalar and writes it with the original's quoting and escaping.
- A dumped scalar's escapes, with and without `allow_unicode`, and the bytes of an encoded stream are the original's.
- The emitter breaks and indents lines exactly where the original breaks and indents them, for every `width` and `indent` in and out of range.
- A nested value is laid out in flow or block style, and sorted, exactly as the original lays it out.
- The document indicators, version and tag directives, line breaks and encodings of a dumped stream are the original's, and an event stream or a dumper call the original refuses raises its exception.
- Loading a stream, dumping the value and loading it again gives the original's values and text, and a dump stream driven step by step writes what the original writes.

Across the groups, about half of the cases are large: one long document or one deeply nested value with many
traps at once, or a sequence of operations compared as a unit.

## Working within your context

The port is large: the in-scope modules of `lib/yaml/` are about 5,900 lines of Python, and a faithful port
also re-creates the parts of CPython the library reaches — `repr()`, the number parsers, the codecs, `base64`
and `datetime` among them. Read each file once, in ranges, and write each file once, then make small edits.
Keep builds and tests compact: `go build ./... && go vet ./...`.

## Working rules

- Implement general behaviour; never special-case particular inputs, test names, expected strings or identifiers.
- Remove every import of the old stack from application code.
- Remove the old stack from every dependency and requirements file.
- Keep the public interfaces listed above working with the same names and behaviour.
- Never swallow an exception with an empty catch or a catch-all that discards it without logging or a stated reason.
- Release every resource you open (connections, sessions, files, locks, timers, subscriptions).
- Leave no debug output such as print or console statements in production code.
- Leave no commented-out code behind.
- Leave no unfinished-work markers, stubs or not-implemented bodies in production code.
- Follow the repository's existing style for naming, layout and typing.
- Never hard-code secrets, credentials or environment-specific values.
- Silence a warning only at the line that triggers it, never project-wide.
- Do not duplicate logic that already exists elsewhere in the code.
- Read the existing code and this instruction before making large changes.
- Run the test suite after your last significant change.
- Work offline using only the local package cache; never download packages or fetch code from the internet.
- Never search for or read grading tests, reference solutions or scoring files outside the repository.
- Delete the retired Python package (`lib/`, `yaml/` (the C extension sources), `tests/`, `examples/`, `packaging/`, `setup.py`, `pyproject.toml`, `MANIFEST.in`, `Makefile`, `tox.ini`, `announcement.msg` and `.github/actions/dynamatrix/`), and make `.github/workflows/ci.yaml` build and test the Go module. Keep `LICENSE`, `CHANGES` and `.github/SECURITY.md`.
- The library must compute everything itself and must not run Python or embed an interpreter.
- Add Go tests that load and dump documents and check their values, output and error messages, and that can fail.
- When tests fail, fix the code rather than the tests.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

The behaviour score is the share of the obligations above that hold: an obligation holds when every case in
its group passes.

An LLM judge separately reviews the final code and the work process against 24 instruction-following,
code-quality and process criteria. The reward is `0.8 × behaviour + 0.2 × judge`.

A repository with no `go.mod` at its root counts as no migration and scores zero. A library that runs Python
while it is graded passes no group. A module that does not build passes no case. Infrastructure faults are
reported as verifier errors rather than scored.
