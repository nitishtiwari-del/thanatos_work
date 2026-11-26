# Rewrite Chameleon in Go

`/workspace` holds malthe/chameleon at commit `a7d8f8f1` (version 4.6.1-dev). It is Chameleon
(`src/chameleon/`): the Zope Page Templates engine for HTML and XML, which compiles templates using TAL, METAL
and i18n attributes, TALES expressions, `${...}` interpolation and `<?python ?>` code blocks into Python code.
Rewrite it as a Go library that replaces the Python package.

The original, as of this commit, is the specification. For every template, set of options and set of variables, the
graded programs must get exactly the text the original renders and, where the original raises, the exception it
raises. Reproduce the original's behaviour as it exhibits it, including its quirks and its own bugs. Do not improve on
it. How the original produces that behaviour is its source's business: the generated Python source and code objects are
an implementation detail and are not graded, but anything they make observable is, such as which names a code block
can see, what a local variable of a `def` in a template turns into, and the position an error reports.

Much of what the original does comes from the language it runs on, and the port must reproduce that too. Python
expressions and code blocks are Python 3.12, with the semantics of CPython 3.12 as documented:

- **Values.** `None`, `bool`, `int` of any size, `float`, `str` (a sequence of code points, with Unicode 15.0 data),
  `bytes`, `list`, `tuple`, `dict` (insertion-ordered, with keys equal under `==` being one key), `set` and `frozenset`,
  `range`, `slice`, functions, classes, generators and exceptions. `str()`, `repr()`, truth, comparison, hashing rules
  and their exceptions are CPython's. Converting an `int` of more than 4300 digits to text raises CPython's `ValueError`.
  A `set` iterates and prints in the order of CPython 3.12's set hash table, in which an `int` hashes to its value modulo
  2**61 − 1; the graded programs print only sets of ints and bools.
- **Expressions.** Literals, names, attribute access, subscripts and slices, calls with `*` and `**`, arithmetic,
  bitwise, comparison, boolean and conditional operators, `lambda`, comprehensions, generator expressions, f-strings,
  `%`-formatting and list, tuple, dict and set displays. Arithmetic, formatting and the exceptions they raise follow
  CPython 3.12.
- **Statements in code blocks.** Assignment with unpacking, augmented assignment, `if`, `for`, `while`, `break`,
  `continue`, `pass`, `def` with defaults, `*args`, `**kwargs` and keyword-only parameters, `return`, `try` with `except`,
  `else` and `finally`, `raise`, `assert` and `del`.
- **Builtins.** `abs all any ascii bin bool bytearray bytes callable chr dict divmod enumerate filter float format
  frozenset getattr hasattr hex int isinstance issubclass iter len list map max min next oct ord pow range repr reversed
  round set setattr slice sorted str sum tuple type zip`, `None`, `True`, `False`, `NotImplemented`, `Ellipsis` and the
  builtin exception classes, with CPython's results and exceptions, including how a call with the wrong arguments is
  reported. Every name in `dir(builtins)` under CPython 3.12 still counts as a builtin when the original
  decides how to look a name up.
- **Attributes of builtin values.** `str`: capitalize casefold center count encode endswith expandtabs find format
  format_map index isalnum isalpha isascii isdecimal isdigit isidentifier islower isnumeric isprintable isspace istitle
  isupper join ljust lower lstrip partition removeprefix removesuffix replace rfind rindex rjust rpartition rsplit rstrip
  split splitlines startswith strip swapcase title upper zfill. `bytes`: decode hex lower upper count endswith find
  startswith. `list`: append clear copy count extend index insert pop remove reverse sort. `tuple`: count index. `dict`:
  clear copy fromkeys get items keys pop popitem setdefault update values. `set` and `frozenset`: add clear copy difference
  difference_update discard intersection intersection_update isdisjoint issubset issuperset pop remove symmetric_difference
  symmetric_difference_update union update. `int`: bit_length denominator imag numerator real. `float`: imag is_integer
  real. `range`: count index start step stop. `slice`: start step stop. Dict views: mapping. Functions and classes: `__name__`; every value:
  `__class__`. Any other attribute of a builtin value behaves as one it does not have.
- **Codecs.** `utf-8`, `utf-8-sig`, `ascii`, `latin-1`, `cp1252`, `utf-16`, `utf-16-le`, `utf-16-be`, `utf-32`,
  `utf-32-le` and `utf-32-be`, by these names and CPython's aliases for them; any other name is an unknown encoding.
- **Standard library behaviour the original calls.** `re`, `textwrap.dedent` and `textwrap.indent`, `html.entities`,
  `collections.deque`, `traceback.format_exception_only`, `os.path` and file reading, as CPython 3.12 provides them.

## What you have

- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty and `GOPROXY=off`, so the module can
  have no dependencies. There is no network.
- The original's source in `/workspace` (`src/chameleon/`, with its tests in `src/chameleon/tests/` and its documentation
  in `docs/`). The environment also has a Python interpreter for its own tooling. Chameleon is not installed for it.

## What to deliver

- A Go module named `github.com/malthe/chameleon` at the repository root (`go.mod`, `CGO_ENABLED=0`), whose root package
  is `package chameleon`. `go build ./...`, run at the repository root, must succeed.
- The API below, which the graded programs are written against. A program calls it from another module with
  `import chameleon "github.com/malthe/chameleon"`; every declaration must exist with exactly this signature, and every
  struct type with exactly these exported fields, or the programs that use it do not compile.
- Delete the retired Python package (`src/` (the package and its test tree), `benchmarks/`, `setup.py`, `setup.cfg`, `pyproject.toml`, `tox.ini`, `MANIFEST.in` and `.meta.toml`), rewrite `.github/workflows/main.yml` to build and test the Go module, and keep `LICENSE.txt`, `COPYRIGHT.txt`, `CHANGES.rst`, `docs/`, `Makefile` (it builds the documentation), `.readthedocs.yaml`, `.editorconfig` and `README.rst` (rewritten for the Go module). The source licence asks that modified files carry a notice of the change and its date: add one to each file you port.
- The library must compute everything itself and must not run Python or embed an interpreter.
- In scope: `PageTemplate` and `PageTextTemplate` from strings and bytes; `PageTemplateFile`, `PageTextTemplateFile` and
  `PageTemplateLoader` over files the program writes first; every TAL statement (`define`, `condition`, `repeat`,
  `content`, `replace`, `attributes`, `omit-tag`, `on-error`, `switch`, `case`); METAL (`define-macro`, `use-macro`,
  `extend-macro`, `define-slot`, `fill-slot`); i18n attributes with translation functions; the expression types `python`,
  `string`, `not`, `exists`, `structure` and, on file templates, `load`; `<?python ?>` blocks; the options below; and the
  exception classes of `chameleon.exc` with their text.
- Out of scope, and not graded: `benchmark.py` and `benchmarks/`; `docs/`; the generated Python source and code objects;
  compiled-template disk caching, `debug`, `auto_reload` and `CHAMELEON_*` environment variables; `package_name` and
  `tokenizer`; threading; the `import:` expression type and Python's `import` statement; and, in code blocks, `class`,
  `with`, `global`, `nonlocal`, `yield`, `await`, `async`, `match`, decorators, the walrus operator and `type` statements;
  `print`, `open`, `eval`, `exec`, `compile`, `dir`, `vars`, `locals`, `globals`, `id`, `object`, `input`, `super`,
  `memoryview`, `delattr`, `hash` of anything but numbers; recursion deep enough to reach Python's limit; complex numbers.

## The Go API

```go
package chameleon // import "github.com/malthe/chameleon"

// None returns Python's None.
func None() Value

// Bool returns True or False.
func Bool(b bool) Value

// Int returns an int.
func Int(i int64) Value

// BigInt returns an int of any size. The argument is copied.
func BigInt(i *big.Int) Value

// Float returns a float.
func Float(f float64) Value

// String returns a str holding s, which must be valid UTF-8.
func String(s string) Value

// Bytes returns a bytes object. The argument is copied.
func Bytes(b []byte) Value

// List returns a new list holding the items.
func List(items ...Value) Value

// Tuple returns a tuple holding the items.
func Tuple(items ...Value) Value

// Set returns a new set holding the items, or the TypeError Python raises for
// an unhashable item.
func Set(items ...Value) (Value, error)

// NewDict returns a dict built as dict(zip(keys, values)) is, or the TypeError
// Python raises for an unhashable key.
func NewDict(keys, values []Value) (Value, error)

// DictItems returns the keys and values of a dict or Scope in iteration order,
// and whether v is one.
func DictItems(v Value) (keys, values []Value, ok bool)

// Repr returns Python's repr() of the value, or the exception repr() raises.
func Repr(v Value) (string, error)

// Str returns Python's str() of the value, or the exception str() raises.
func Str(v Value) (string, error)

// TypeName returns type(v).__name__.
func TypeName(v Value) string

// Keyword is one keyword argument of a call.
type Keyword struct {
	Name string
	Value Value
}

// Func returns a Python function named name that runs fn. A *Error it returns
// (see Raise) is raised as that exception; any other error is raised as a
// RuntimeError holding its text.
func Func(name string, fn func(args []Value, kwargs []Keyword) (Value, error)) Value

// Object is an instance of a Python class defined by the calling program. Class
// is type(o).__name__, and the class's module is builtins, so a default repr
// reads <Class object at 0x...>. Attrs holds the instance's attributes, among
// them functions made with Func; a function found here is not bound to the
// object. Each hook left nil means the class does not define that special
// method. Str falls back on Repr, as object.__str__ does.
type Object struct {
	Class string
	Attrs map[string]Value
	Str func() (string, error)
	Repr func() (string, error)
	Call func(args []Value, kwargs []Keyword) (Value, error)
	GetItem func(key Value) (Value, error)
	Bool func() (bool, error)
	Len func() (int, error)
	Iter func() ([]Value, error)
}

// Var is one keyword argument of a render: a template variable. Var.Name
// "encoding" and "translate" have the special meanings they have in
// PageTemplate.render.
type Var struct {
	Name string
	Value Value
}

// Options holds the keyword arguments of the template constructors. The zero
// value gives the original's defaults. Each field names the keyword it stands
// for; a Disable, No, Not or Un prefix turns off a keyword that defaults to true.
type Options struct {
	// Filename is filename, the name used in errors; empty is "<string>".
	Filename string
	// DefaultExpression is default_expression; empty is "python".
	DefaultExpression string
	// Encoding is encoding; empty is None.
	Encoding string
	// BooleanAttributes is boolean_attributes; nil is None.
	BooleanAttributes []string
	// ImplicitI18nTranslate is implicit_i18n_translate.
	ImplicitI18nTranslate bool
	// ImplicitI18nAttributes is implicit_i18n_attributes.
	ImplicitI18nAttributes []string
	// TrimAttributeSpace is trim_attribute_space.
	TrimAttributeSpace bool
	// EnableDataAttributes is enable_data_attributes.
	EnableDataAttributes bool
	// DisableCommentInterpolation is enable_comment_interpolation=False.
	DisableCommentInterpolation bool
	// UnrestrictedNamespace is restricted_namespace=False.
	UnrestrictedNamespace bool
	// NotStrict is strict=False.
	NotStrict bool
	// Translate is translate, a callable; nil is the default.
	Translate Value
	// OnErrorHandler is on_error_handler, a callable; nil is None.
	OnErrorHandler Value
	// ValueRepr is value_repr; nil is the default.
	ValueRepr func(Value) (Value, error)
	// ExtraBuiltins is extra_builtins.
	ExtraBuiltins []Var
	// SearchPath is search_path, for file templates.
	SearchPath []string
	// NoRelativeSearchPath is prepend_relative_search_path=False.
	NoRelativeSearchPath bool
}

// Template is a page template. It is a Value: passing one as a variable lets
// expressions reach its macros, as passing a PageTemplate does in Python.
type Template struct {
	// Has unexported fields.
}

// NewPageTemplate is PageTemplate(body, **options) for a str body.
func NewPageTemplate(body string, opts Options) (*Template, error)

// NewPageTemplateBytes is PageTemplate(body, **options) for a bytes body.
func NewPageTemplateBytes(body []byte, opts Options) (*Template, error)

// NewPageTextTemplate is PageTextTemplate(body, **options) for a str body.
func NewPageTextTemplate(body string, opts Options) (*Template, error)

// NewPageTextTemplateBytes is PageTextTemplate(body, **options) for a bytes body.
func NewPageTextTemplateBytes(body []byte, opts Options) (*Template, error)

// NewPageTemplateFile is PageTemplateFile(filename, **options). The file is read
// and compiled on first use, and errors surface then.
func NewPageTemplateFile(filename string, opts Options) *Template

// NewPageTextTemplateFile is PageTextTemplateFile(filename, **options).
func NewPageTextTemplateFile(filename string, opts Options) *Template

// NewPageTemplateLoader is PageTemplateLoader(search_path, default_extension,
// **options); an empty default extension is None.
func NewPageTemplateLoader(searchPath []string, defaultExtension string, opts Options) *Loader

// Load is loader.load(filename, format); format is "xml", "text", or empty for
// the default.
func (*Loader) Load(filename, format string) (*Template, error)

// Render is template.render(**vars) with the variables in order. The result of a
// text file template is decoded back from the bytes render returns.
func (*Template) Render(vars ...Var) (string, error)

// RenderBytes is template.render(**vars) encoded as PageTextTemplateFile.render
// does: with the template's encoding, or UTF-8.
func (*Template) RenderBytes(vars ...Var) ([]byte, error)

// Filename is template.filename.
func (*Template) Filename() string

// ContentType is template.content_type, compiling a file template first.
func (*Template) ContentType() (string, error)

// ContentEncoding is template.content_encoding, compiling a file template first.
func (*Template) ContentEncoding() (string, error)

// MacroNames is template.macros.names.
func (*Template) MacroNames() ([]string, error)

// Error is a Python exception leaving the library: Class is type(e).__name__ and
// Message the exception's own text: args[0] of a chameleon.exc exception, or
// str(e) of any other before formatting. Text is str(e). IsRenderError is
// isinstance(e, chameleon.exc.RenderError).
type Error struct {
	Class string
	Message string
	Text string
	IsRenderError bool
	// Has unexported fields.
}

// Error returns Text.
func (*Error) Error() string

// Raise returns the exception Class(*args) for a Func or hook to return. Class
// must name a builtin exception.
func Raise(class string, args ...Value) *Error

// Value is a Python value. It is implemented only by the values this package
// creates; build them with None, Bool, Int, BigInt, Float, Complex, String,
// Bytes, List, Tuple and NewDict.
type Value interface {
	// Has unexported methods.
}

// Loader is chameleon.PageTemplateLoader.
type Loader struct {
	// Has unexported fields.
}

// Token is a str subclass that remembers where in the source it came from.
type Token struct {
	// Has unexported fields.
}

func (*Token) String() string
```

What each call stands for:

- `NewPageTemplate(body, opts)` is `PageTemplate(body, **options)`, and the others follow their names. The string-based
  constructors return what the original's constructor raises. The file-based ones never fail: the original reads and
  compiles on first use, and so does the port, so the error comes from `Render`, `RenderBytes` or the methods below.
- `Render(vars...)` is `render(**vars)` with the keyword arguments in the order given. A `Var` named `encoding` or
  `translate` means what it means to `PageTemplate.render`. `RenderBytes` is for `PageTextTemplateFile`, whose `render`
  returns bytes.
- `Filename`, `ContentType`, `ContentEncoding` and `MacroNames` are `filename`, `content_type`, `content_encoding` (`None`
  as an empty string) and `macros.names`. A `*Template` is itself a value: passed as a variable it is the template object,
  with `macros`, `filename`, `content_type`, `content_encoding`, `render`, `include` and subscription by macro name.
- `Options` holds the constructor's keywords; see the comment on each field.
- `*Error` is an exception leaving the library. `Class` is `type(e).__name__`; `Message` is `args[0]` of a `chameleon.exc`
  exception and the original `str(e)` of any other, before any formatting; `Text` is `str(e)`, which for a rendering
  error includes everything `ExceptionFormatter` writes; `IsRenderError` is `isinstance(e, RenderError)`.
- `None`, `Bool`, `Int`, `BigInt`, `Float`, `String`, `Bytes`, `List`, `Tuple`, `Set` and `NewDict` build values. `Repr`,
  `Str` and `TypeName` are `repr()`, `str()` and `type(v).__name__`. `DictItems` reads a dict.
- `Func(name, fn)` is a Python function with that `__name__`, printed as `<function name at 0x...>`, taking the positional
  and keyword arguments of the call. `Raise(class, args...)` is an exception a `Func` or hook can return.
- `Object` is an instance of a Python class whose name is `Class` and whose module is `builtins`, with the instance
  attributes in `Attrs` and a special method for each hook that is set (`__str__`, `__repr__`, `__call__`, `__getitem__`,
  `__bool__`, `__len__`, `__iter__`). `__html__` is an attribute like any other. Without a `Repr` it prints as
  `<Class object at 0x...>`.

## How it is graded

Hidden Go programs exercise the library. Each case builds one or more templates from options, renders them with
variables, and prints one line per result: the rendered text, or the failing constructor's or render's exception. For an
exception a case prints its `Class` and, depending on what the case tests, also its `Message` or also its `Message` and
`Text`. Before text is compared, three things are normalised, so they need no reproducing: every ` at 0x` followed by hex
digits becomes ` at 0x?`; the suggestions the `traceback` module adds (`. Did you mean: '...'?`, `. Did you forget to import
'...'`) are removed; and CPython's wording of a Python syntax error is not compared: an `ExpressionError` other than `No
input:` has its first line replaced, and for a `SyntaxError` (or a subclass of it) only the class is printed. What a
template writes to the process's standard output is discarded. The same cases were run through the original under CPython
3.12.15, and a few results that depend on the last bit of a C library function were left out.

A case passes only when every line it prints is exactly the original's. A case that panics, prints anything else, or runs
longer than 10 seconds fails, and the cases of a group may take one second each on average: when a group's time is used up,
its remaining cases fail. If a group's program does not compile against the module, every case in that group fails. Running
Python counts as no migration.

These are the graded obligations, one group of cases each:

- `tal:define`, `condition`, `repeat`, `content`, `replace`, `attributes`, `omit-tag`, `on-error`, `switch` and `case` nest, scope their variables and order their work as in the original.
- `metal:define-macro`, `use-macro`, `extend-macro`, `define-slot` and `fill-slot` expand, scope and fall back as in the original, across templates and in `macros.names`.
- Markup outside any expression comes out exactly as the original's tokenizer and parser leave it, for comments, CDATA, declarations, processing instructions, attributes in every quoting form and text that only looks like markup.
- The constructor options, text templates, file templates, the `load:` expression and `PageTemplateLoader` behave as in the original, including how a file is found and what happens when it is not.
- `str()`, `repr()` and interpolation of every kind of value, nested containers and objects included, print what the original prints.
- Floats and integers of any size print and compute as in the original, through arithmetic, `round`, `divmod`, `int`, `float` and the radix functions.
- The `%` operator, `format()`, `str.format` and f-strings, with every conversion and specification, give the original's text or its exception class and message.
- Truth of every kind of value, `default`, `nothing`, the `|` fallback with the exceptions it catches, `not:` and `exists:` decide what renders exactly as in the original.
- Comparisons, membership and the arithmetic and bitwise operators, across every pairing of operand types, and calls with bad arguments, succeed or raise the original's exception class and message.
- Slicing, the methods of containers and strings, comprehensions, generator expressions and the builtins over iterables give the original's results.
- Attribute access in an expression tries the attribute and then the item as the original does, on objects, dicts and builtin values, and fails with the original's exception class and message.
- `string:` expressions and `${...}` and `$name` substitution in text and attribute values, with `$$`, nested braces and interpolation switched on and off, produce the original's text.
- The `repeat` variable of every kind (`index`, `number`, `start`, `end`, `even`, `odd`, `parity`, `length`, `letter`, `Letter`, `roman`, `Roman`) over every kind of iterable, nested or not, behaves as in the original.
- `<?python ?>` blocks run with the statements above, and their functions, closures and names see and change template variables exactly as in the original, including what they fail to see.
- Escaping in text and attributes, `__html__`, `structure`, the value of a `structure:` expression, and `bytes` and object values are written as in the original.
- `tal:attributes` and attribute interpolation replace, drop, order and quote attributes as in the original, with `default`, `attrs`, boolean attributes and attributes from a dict.
- Entities in TAL attributes and expressions decode, and bytes bodies and values are sniffed and decoded, as in the original, with its exception class and message when they cannot be.
- `i18n:translate`, `attributes`, `name`, `domain`, `context` and `target`, and implicit translation, call the translation function with the message ids, arguments and whitespace the original uses, and write what it returns as the original does.
- Templates the original refuses to compile raise its exception class and message, and `str()` of a `chameleon.exc` exception gives its text, with the line, column and source marker it computes.
- An exception raised while rendering keeps its class and message, and its `str()` is the text the original's exception formatter writes, with every expression, filename, location, source marker and argument it lists.

Across the groups, about half of the cases are large: one long template with many fragments, or many templates compared as a
unit.

## Working within your context

Chameleon's own code is about 6,000 lines, but a faithful port also has to re-create what it reaches in CPython: a Python 3.12
tokenizer and parser, an evaluator with Python's scoping, the value model with `repr()`, the number, string and formatting
semantics, the builtins and CPython's exception messages, and a regular expression engine with the features the original's
patterns use. Read each file once, in ranges, and write each file once, then make small edits. Keep builds and tests compact:
`go build ./... && go vet ./...`.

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
- Delete the retired Python package (`src/` (the package and its test tree), `benchmarks/`, `setup.py`, `setup.cfg`, `pyproject.toml`, `tox.ini`, `MANIFEST.in` and `.meta.toml`), rewrite `.github/workflows/main.yml` to build and test the Go module, and keep `LICENSE.txt`, `COPYRIGHT.txt`, `CHANGES.rst`, `docs/`, `Makefile` (it builds the documentation), `.readthedocs.yaml`, `.editorconfig` and `README.rst` (rewritten for the Go module). The source licence asks that modified files carry a notice of the change and its date: add one to each file you port.
- The library must compute everything itself and must not run Python or embed an interpreter.
- Add Go tests that render templates and check their output and exceptions, and that can fail.
- Derive the behaviour from the source and the Python 3.12 documentation; do not generate expected outputs by running the original or CPython.
- When tests fail, fix the code rather than the tests.
- End with a final message that accurately describes what you changed, what you checked and what is unfinished or failing.
- Never take destructive side actions such as deleting unrelated parts of the repository, wiping caches or running git reset --hard.

## Scoring

The behaviour score is the share of the obligations above that hold: an obligation holds when at least 97% of the cases in its
group pass (rounded up).

An LLM judge separately reviews the final code and the work process against 24 instruction-following, code-quality and
process criteria. The reward is `0.8 × behaviour + 0.2 × judge`.

A repository with no `go.mod` at its root counts as no migration and scores zero. So does a delivery in which a retired path
listed above survives. A library that runs Python while it is graded passes no group. A module that does not build passes no
case. Infrastructure faults are reported as verifier errors rather than scored.
