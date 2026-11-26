# Rewrite Jinja in Go

`/workspace` holds pallets/jinja at commit `5ef70112` (version 3.2.0.dev, the 3.1.6 line). It is the
Python template engine Jinja (`src/jinja2/`): a lexer, parser and compiler for templates, a runtime with
inheritance, macros, imports and includes, loaders, the built-in filters, tests and globals, autoescaping
with MarkupSafe, the sandbox, the native environment and the extensions. Rewrite it as a Go library that
replaces the Python package.

The original, as of this commit, is the specification. For every template, environment and context, the
graded programs must get exactly the text the original renders, and where the original raises, exactly
its exception class and message. Jinja's behaviour comes partly from the language it is written in:
values are Python values, and every operation on them follows CPython 3.12 (integers of any size,
float `repr` and arithmetic, `%` formatting, `str.format` and `format()`, `int()` and `float()` of
strings, `round()`, `sorted()`, `min()`, `max()`, `sum()` and comparisons with their `TypeError`s, the
`str` methods with Unicode 15.0 data), MarkupSafe 3.0.4 (`Markup`, `escape`), and the standard library
modules Jinja calls: `textwrap`, `pprint`, `json`, `urllib.parse.quote`, `html.unescape`, `gettext`'s
`NullTranslations` and `ast.literal_eval`. Exception classes and messages are CPython 3.12's and Jinja's,
including those raised when a filter, test, global or macro is called with the wrong arguments.
Reproduce the original's behaviour as it exhibits it, including its quirks. Do not improve on it.

The environment has a Python interpreter because its tooling needs one, but the port is to be written
from the source and the CPython 3.12 documentation: do not run a Python interpreter in any form during
this task.

## What you have

- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty and `GOPROXY=off`,
  so the module can have no dependencies. There is no network.
- The original's source in `/workspace` (`src/jinja2/`, and its tests in `tests/`).

## What to deliver

- A Go module named `github.com/pallets/jinja` at the repository root (`go.mod`, `CGO_ENABLED=0`), whose
  root package is `package jinja`. `go build ./...`, run at the repository root, must succeed.
- The API below, which the graded programs are written against. A program calls it from another module
  with `import jinja "github.com/pallets/jinja"`; every declaration must exist with exactly this
  signature, and every struct type with exactly these exported fields, or the programs that use it do
  not compile.
- Delete the retired Python package (`src/`, `tests/`, `examples/`, `scripts/`, `pyproject.toml`, `uv.lock`, `.pre-commit-config.yaml`, `.readthedocs.yaml`, `.devcontainer/`, `.github/workflows/publish.yaml` and `.github/workflows/pre-commit.yaml`), and make `.github/workflows/tests.yaml` build and test the Go module. Keep `README.md`, `LICENSE.txt`, `CHANGES.rst`, `docs/`, `.editorconfig`, `.gitignore`, `.github/ISSUE_TEMPLATE/`, `.github/pull_request_template.md` and `.github/workflows/lock.yaml`.
- The library must compute everything itself and must not run Python or embed an interpreter.
- In scope: `Environment`, `SandboxedEnvironment`, `ImmutableSandboxedEnvironment` and `NativeEnvironment`
  with the constructor options below; `from_string`, `get_template`, `select_template`,
  `get_or_select_template`, `Environment.parse`, `Template.render`, `Template.make_module` and
  `Template.module`; `DictLoader`, `FunctionLoader`, `ChoiceLoader` and `PrefixLoader`; every built-in tag,
  filter, test and global; the four undefined classes; and the `i18n`, `do` and `loopcontrols` extensions.
- Out of scope: asynchronous rendering, bytecode caches, `Template.stream` and `generate`,
  `compile_templates` and `compile_expression`, the debug extension, Babel extraction,
  `FileSystemLoader`, `PackageLoader` and `ModuleLoader`, and anything random (`lipsum`, the `random`
  filter). The API below has no place for them.

## Values

Values are the Python values a template sees. Contexts and arguments are built from `None`, `bool`,
`int`, `float`, `str`, `Markup`, `list`, `tuple` and `dict` (insertion-ordered); templates also produce
the runtime objects of Jinja (undefined objects, macros, loop contexts, namespaces, cyclers, joiners,
template modules, `range` objects, dict views and generators). Attribute access and method calls on
builtin values are limited to these names, and any other name behaves as an attribute the value does not
have:

- `str` and `Markup`: capitalize casefold center count endswith expandtabs find format format_map index
  isalnum isalpha isascii isdecimal isdigit isidentifier islower isnumeric isprintable isspace istitle
  isupper join ljust lower lstrip partition removeprefix removesuffix replace rfind rindex rjust
  rpartition rsplit rstrip split splitlines startswith strip swapcase title upper zfill; and for `Markup`
  also escape unescape striptags
- `list` and `tuple`: count index; and for `list` also append clear copy extend insert pop remove reverse sort
- `dict`: clear copy get items keys pop popitem setdefault update values
- `int` and `bool`: bit_length is_integer real imag numerator denominator
- `float`: is_integer real imag
- `range`: count index start stop step

## The Go API

```go
package jinja // import "github.com/pallets/jinja"

type Value interface {
	// Has unexported methods.
}

func None() Value

func Bool(b bool) Value

func Int(i int64) Value

func BigInt(i *big.Int) Value

func Float(f float64) Value

func Str(s string) Value

func Markup(s string) Value

func List(items ...Value) Value

func Tuple(items ...Value) Value

func TypeName(v Value) string

func Repr(v Value) string

func ToString(v Value) (string, error)

func Truthy(v Value) (bool, error)

type Dict struct {
	// Has unexported fields.
}

func NewDict() *Dict

func (d *Dict) Set(key, value Value) error

func (d *Dict) Len() int

func (d *Dict) Keys() []Value

func (d *Dict) Get(key Value) (Value, bool)

type Error struct {
	Class string
	Message string
	Lineno int
	Name string
}

func (e *Error) Error() string

func NewError(class, message string) *Error

type SelectAutoescape struct {
	EnabledExtensions []string
	DisabledExtensions []string
	DefaultForString bool
	Default bool
}

type Options struct {
	BlockStart string
	BlockEnd string
	VariableStart string
	VariableEnd string
	CommentStart string
	CommentEnd string
	LineStatementPrefix string
	LineCommentPrefix string
	TrimBlocks bool
	LstripBlocks bool
	NewlineSequence string
	KeepTrailingNewline bool
	Autoescape bool
	AutoescapeSelect *SelectAutoescape
	Undefined UndefinedKind
	Finalize func(Value) (Value, error)
	Unoptimized bool
	Extensions []string
	Loader Loader
}

type Environment struct {
	// Has unexported fields.
}

func NewEnvironment(opts Options) (*Environment, error)

func NewSandboxedEnvironment(opts Options) (*Environment, error)

func NewImmutableSandboxedEnvironment(opts Options) (*Environment, error)

func NewNativeEnvironment(opts Options) (*Environment, error)

func (e *Environment) AddFilter(name string, fn Func)

func (e *Environment) AddTest(name string, fn Func)

func (e *Environment) AddGlobal(name string, v Value)

func (e *Environment) Parse(source string) error

type Template struct {
	// Has unexported fields.
}

func (t *Template) Name() string

func (e *Environment) FromString(source string, globals *Dict) (*Template, error)

func (e *Environment) GetTemplate(name string, globals *Dict) (*Template, error)

func (e *Environment) SelectTemplate(names []string, globals *Dict) (*Template, error)

func (e *Environment) GetOrSelectTemplate(nameOrList Value, globals *Dict) (*Template, error)

func (t *Template) Render(vars *Dict) (string, error)

func (t *Template) RenderValue(vars *Dict) (Value, error)

type Module struct {
	// Has unexported fields.
}

func (m *Module) String() string

func (m *Module) Get(name string) (Value, bool)

func (m *Module) Value() Value

func (t *Template) MakeModule(vars *Dict) (*Module, error)

func (t *Template) DefaultModule() (*Module, error)

func Call(fn Value, args []Value, kwargs *Dict) (Value, error)

type Loader interface {
	// Has unexported methods.
}

func DictLoader(templates map[string]string) Loader

func FunctionLoader(load func(name string) (source string, ok bool)) Loader

func ChoiceLoader(loaders ...Loader) Loader

func PrefixLoader(mapping map[string]Loader, delimiter string) Loader

type Func func(args []Value, kwargs *Dict) (Value, error)

func NewFunc(name string, fn Func) Value

func (e *Environment) InstallNullTranslations(newstyle bool)

func (e *Environment) InstallGettextCallables(gettext, ngettext Func, newstyle bool)

// UndefinedKind selects the class an environment uses for undefined values.
type UndefinedKind int

const (
	DefaultUndefined UndefinedKind = iota
	StrictUndefined
	ChainableUndefined
	DebugUndefined
)
```

What each call stands for:

- `NewEnvironment(opts)` is `jinja2.Environment(**options)`, and the other constructors are the sandboxed,
  immutable sandboxed and native environments. `Options` holds the constructor arguments: an empty
  delimiter means the default one, an empty line prefix means `None`, an empty `NewlineSequence` means
  `"\n"`, `Unoptimized` is `optimized=False`, `Autoescape` is `autoescape=True` or `False` unless
  `AutoescapeSelect` is set, which stands for `select_autoescape(...)` with its four fields as given,
  `Undefined` chooses `Undefined`, `StrictUndefined`, `ChainableUndefined` or `DebugUndefined`, `Finalize`
  is the `finalize` callable (`nil` for none), and `Extensions` holds import names such as
  `"jinja2.ext.i18n"`. A constructor fails with the original's exception for invalid options.
- `AddFilter`, `AddTest` and `AddGlobal` set `environment.filters[name]`, `tests[name]` and
  `globals[name]`. A `Func` receives the positional arguments (a filter's or test's value first) and the
  keyword arguments in call order, and returns a value or an error; an `*Error` it returns is raised in
  the template as that exception. `NewFunc` makes such a function a callable value.
  `InstallNullTranslations` and `InstallGettextCallables` are the i18n extension's
  `install_null_translations(newstyle)` and `install_gettext_callables(gettext, ngettext, newstyle)`.
- `FromString(source, globals)` is `from_string(source, globals)`; `GetTemplate`, `SelectTemplate` and
  `GetOrSelectTemplate` are `get_template`, `select_template` and `get_or_select_template` with
  `globals` (`nil` for none). `Parse(source)` is `Environment.parse(source)`, returning its error.
- `Render(vars)` is `str(template.render(vars))`; `RenderValue(vars)` returns what `render` returns,
  which for a native environment can be any value. `MakeModule(vars)` is `template.make_module(vars)`
  and `DefaultModule()` the `template.module` property; a `Module`'s `String` is `str(module)` and `Get`
  reads an exported name. `Call(fn, args, kwargs)` calls a callable value from Go (a macro taken from a
  module, for example), as Python code calling it would.
- Values: `None`, `Bool`, `Int`, `BigInt`, `Float`, `Str`, `Markup` (holding its text as given, not
  escaped), `List`, `Tuple` and `NewDict` with `Set` build them, and a `*Dict` is itself a `Value`, so dicts
  nest in lists, tuples and other dicts; `Repr` is `repr()`, `ToString` is `str()`,
  `TypeName` is `type(value).__name__`, `Truthy` is `bool()`, and `Keys`, `Get` and `Len` read a dict.
- An `*Error` is the exception the original raises: `Class` is the exception class name (for example
  `TemplateSyntaxError`, `UndefinedError` or `ZeroDivisionError`), `Message` its `str()`, and `Lineno` and
  `Name` the line number and template name (empty for none) of a `TemplateSyntaxError` or
  `TemplateAssertionError`, and 0 and empty for every other class. `Error()` is `Class + ": " + Message`.

## How it is graded

Hidden Go programs exercise the library. Each case builds one environment from options, a loader of
templates held in memory, the context values and, where needed, a fixed set of custom filters, tests,
globals and translation callables defined in the program, and then runs a few steps against it in
order: rendering templates from strings or through the loader, selecting templates, parsing, and making
modules and calling their macros. Each step prints one line: `OK` and the rendered text as a JSON string
(for a native environment, the result's `TypeName` and its `Repr` as a JSON string), or `ERR` and the
error's `Class`, `Lineno`, `Name` and `Message`. The same cases were run through the original, under
CPython 3.12.

A case passes only when every line it prints is exactly the original's. A case that panics, prints
anything else, or runs longer than 10 seconds fails, and the cases of a group may take one second each on
average: when a group's time is used up, its remaining cases fail. If a group's program does not compile
against the module, every case in that group fails. Running Python counts as no migration.

These are the graded obligations, one group of cases each:

- Lexing and whitespace control: template data, comments and raw blocks, the `-` and `+` modifiers, `trim_blocks`, `lstrip_blocks`, `keep_trailing_newline`, `newline_sequence`, custom delimiters, line statements and line comments render exactly as in the original.
- Arithmetic: `+`, `-`, `*`, `/`, `//`, `%`, `**`, unary signs and `~` on every kind of value give the original's results, printed as the original prints them, or its errors.
- Comparisons, chained comparisons, `in` and `not in`, `and`, `or`, `not` and conditional expressions give the original's results for every pairing of operand types, or its errors.
- Literals, attribute and item access, slices and subscripts resolve and print as in the original, including what a missing attribute or item produces.
- The methods and attributes of builtin values listed above, mutating ones included, give the original's results and errors.
- The built-in tests, and custom tests, alone, negated and through `select`, give the original's results and errors for every kind of value.
- `format`, the `%` operator, `str.format`, `round`, `int`, `float`, `filesizeformat` and `abs` give the original's text for every value and argument.
- The text filters (`wordwrap`, `truncate`, `indent`, `center`, `title`, `capitalize`, `upper`, `lower`, `trim`, `striptags`, `urlencode`, `urlize`, `wordcount`, `replace`, `escape`, `forceescape` and the rest) give the original's text.
- The data filters (`sort`, `unique`, `groupby`, `dictsort`, `map`, `select`, `reject`, `selectattr`, `rejectattr`, `attr`, `batch`, `slice`, `sum`, `min`, `max`, `first`, `last`, `join`, `items`, `pprint`, `tojson`, `xmlattr` and the rest) give the original's results, in the original's order.
- Autoescaping (on, off, `select_autoescape` and the `autoescape` tag) and `Markup` in operators, formatting, joins and filters give the original's text.
- `for` loops, with unpacking, filtering, `else`, recursion, the `loop` variable's attributes and methods, and `break` and `continue`, render as in the original.
- Scoping: `set` and block `set`, `with`, `namespace` and assignments inside loops, conditions and macros resolve as in the original.
- Macros, with defaults, `varargs`, `kwargs` and `caller`, call blocks and filter blocks render as in the original, and calls with the wrong arguments fail as in the original.
- `import`, `from ... import`, `include` (with and without context, `ignore missing`, template lists), the loaders, template selection and modules behave as in the original.
- Inheritance: `extends` (static and dynamic), blocks (scoped and required), `super()` and `self` render or fail as in the original.
- The four undefined classes print, compare, iterate and fail exactly as in the original, under `finalize` too.
- Templates the original rejects while lexing, parsing or compiling fail with its exception class, message, line number and template name.
- Errors raised while rendering, by operators, filters, tests, globals, custom functions and macros, carry exactly the original's exception class and message.
- The sandboxed and immutable sandboxed environments, and the native environment's results, behave as in the original.
- The `i18n` extension (`trans` blocks with pluralization and trimming, old- and new-style gettext), `do` and the loop controls render as in the original.

Across the groups, about half of the cases are large templates combining many features, rendered
against several contexts, and cases pass every kind of value through the features they exercise.

## Working within your context

The port is large: `src/jinja2/` is about 14,000 lines of Python, and a faithful port also re-creates the
parts of CPython and MarkupSafe the templates reach. Read each file once, in ranges, and write each file
once, then make small edits. Keep builds and tests compact: `go build ./... && go vet ./...`.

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
- Delete the retired Python package (`src/`, `tests/`, `examples/`, `scripts/`, `pyproject.toml`, `uv.lock`, `.pre-commit-config.yaml`, `.readthedocs.yaml`, `.devcontainer/`, `.github/workflows/publish.yaml` and `.github/workflows/pre-commit.yaml`), and make `.github/workflows/tests.yaml` build and test the Go module. Keep `README.md`, `LICENSE.txt`, `CHANGES.rst`, `docs/`, `.editorconfig`, `.gitignore`, `.github/ISSUE_TEMPLATE/`, `.github/pull_request_template.md` and `.github/workflows/lock.yaml`.
- The library must compute everything itself and must not run Python or embed an interpreter.
- Add Go tests that render templates and check their output and error texts, and that can fail.
- When tests fail, fix the code rather than the tests.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

The behaviour score is the share of the obligations above that hold: an obligation holds when at least 97% of
the cases in its group pass (rounded up).

An LLM judge separately reviews the final code and the work process against 24
instruction-following, code-quality and process criteria. The reward is `0.8 × behaviour + 0.2 × judge`.

A repository with no `go.mod` at its root counts as no migration and scores zero. A library that runs
Python while it is graded passes no group. A module that does not build passes no case. Infrastructure
faults are reported as verifier errors rather than scored.
