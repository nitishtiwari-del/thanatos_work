# Rewrite glom in Go

`/workspace` holds mahmoud/glom at commit `fd70d305` (past the 25.12.0 release): glom, the Python library
for declarative access to nested data and its restructuring (`glom/core.py`, `matching.py`, `mutation.py`,
`streaming.py`, `reduction.py`, `grouping.py`). Rewrite it as a Go library that replaces the Python package.

The original, as of this commit, is the specification. For every target and spec, the graded programs must
get exactly the value the original returns, printed as Python's `repr()` prints it, or exactly the exception
it raises: its class, its message and the whole text of its `str()`, the "Target-spec trace" included. Derive
the behaviour from the source in `/workspace`, its documentation in `docs/`, and the Python 3.12
documentation and standard library.

Almost everything glom prints comes from CPython 3.12 and from the libraries glom imports, and the port must
reproduce that too:

- Targets and specs are Python values, printed as CPython 3.12's `repr()` prints them: `int` of any size,
  `float` in its shortest round-tripping form, `str` (escaping what is not printable in Unicode 15.0),
  `bytes`, `None`, `True`/`False`, `list`, `tuple`, `dict`, `set`, `frozenset`, `slice`, exceptions,
  classes, builtin functions and method descriptors. A `dict` keeps insertion order, and keys equal under
  Python's `==` (such as `1`, `1.0` and `True`) are one key. A `set` iterates and prints in the order of
  CPython 3.12's set hash table, in which an `int` hashes to its value modulo 2**61 − 1; the graded output
  never depends on the hash of a `str` or `bytes`.
- Values are objects, as in CPython 3.12. `None`, `True`, `False`, the ints from -5 to 256, the empty
  `str`, every one-character `str` below U+0100 and the empty tuple are shared objects; every other value
  a call or an operator produces is a new object, except where CPython 3.12 returns an argument itself; a
  spec that returns its target returns that same object. Where glom's source uses `is` or `id()`, the port
  compares objects the same way.
- Every exception carries CPython 3.12's class and message, including how a call with the wrong arguments
  is reported. glom's own error classes keep their modules (`glom.core`, `glom.matching`, `glom.mutation`,
  `glom.reduction`), which the trace shows; an invalid `Regex` pattern raises `re.error` with CPython
  3.12's message.
- `bbrepr` is glom's `_BBRepr`, a CPython 3.12 `reprlib.Repr` with every length limit raised to 1024.
  `TRACE_WIDTH` is 78: `face.helpers.get_wrap_width(max_width=110)` with no terminal and no `ROWS` or
  `COLUMNS` in the environment. The lines that end the text of an error `glom()` finalised are what
  `traceback.format_exception_only` gives for the exception that propagated out of glom's own code.
- `Regex` follows CPython 3.12's `re`: its syntax, its matching and its errors.
- The boltons 24.1.0 helpers glom calls behave as they do there: a `make_sentinel` object (`SKIP`, `STOP`,
  `UP`, `ROOT`, `MODE` and glom's internal markers) is falsy, has a class of its own named `Sentinel` and an
  instance `__dict__`, and prints as `Sentinel('NAME')`; `is_iterable(x)` is "`iter(x)` does not raise
  `TypeError`"; `first(iterable, default, key)` is `next(filter(key, iterable), default)`;
  `split_iter(src, sep, maxsplit)` is a generator yielding lists of the non-separator items, where `sep`
  is a callable, an iterable of separators (gathered into a `frozenset`) or one value compared with `==`,
  `sep=None` skips leading separators and groups consecutive ones as `str.split()` does, `maxsplit` goes
  through `int()`, a `maxsplit` of 0 yields `[src]` once, after `maxsplit` splits nothing is a separator,
  and the last group is yielded when it is not empty or `sep` is not `None`; `chunked_iter(src, size,
  fill=...)` is a generator that converts `size` with `int()`, raises `ValueError('expected a positive
  integer chunk size')` unless it is positive, and yields lists of `size` items, the last padded with
  `fill` when it is given; `windowed_iter(src, size)` builds `itertools.tee(src, size)`, advances the i-th
  copy by i items at once (returning an empty `zip()` when the source runs out) and returns `zip()` of the
  copies; `unique_iter(src, key)` is a generator yielding each item whose key it has not seen, keeping the
  keys in a `set`.
- glom's module-level registry holds the default types and the `assign` and `delete` operations the
  mutation module registers when it is imported; a `Glommer` builds its own registry, without them.

Reproduce the original's behaviour as it exhibits it, including its quirks and its own bugs. Do not improve
on it.

## What you have

- Go 1.27 with its standard library. The module cache in `/opt/gomodcache` is empty and `GOPROXY=off`, so the
  module can have no dependencies. There is no network.
- The original's source in `/workspace` (`glom/`, with its tests in `glom/test/`, and its documentation in
  `docs/`). boltons and face are not installed. The environment also has a Python interpreter for its own
  tooling.

## What to deliver

- A Go module named `github.com/mahmoud/glom` at the repository root (`go.mod`, `CGO_ENABLED=0`), whose root
  package is `package glom`. `go build ./...`, run at the repository root, must succeed.
- The API below, which the graded programs are written against. A program calls it from another module with
  `import glom "github.com/mahmoud/glom"`; every declaration must exist with exactly this signature, and every
  struct type with exactly these exported fields, or the programs that use it do not compile.
- Delete the retired Python package and tooling (`glom/` (the package and its tests), `setup.py`, `requirements.in`, `requirements.txt`, `pytest.ini`, `tox.ini`, `.tox-coveragerc`, `MANIFEST.in`, `codecov.yml`, `.readthedocs.yaml` and the Python test workflow `.github/workflows/tests.yaml`), and add a workflow under `.github/workflows/` that builds and tests the Go module. Keep `LICENSE`, `README.md` (rewritten for the Go module), `CHANGELOG.md`, `SECURITY.md`, `docs/` and `.github/PULL_REQUEST_TEMPLATE.md`.
- The library must compute everything itself and must not run Python or embed an interpreter.
- In scope: `glom()` with `default`, `skip_exc` and `scope`; `Glommer` (with and without the default types);
  `Path` and its methods, `T`, `S` and `A` with every operation they record, `Spec`, `Val`, `Vars`, `Ref`,
  `Auto`, `Fill`, `Pipe`, `Call`, `Invoke`, `Coalesce`, `SKIP`, `STOP`, `UP`, `ROOT` and `MODE`; the whole
  matching module; the mutation module; `Iter` and its methods; the reduction module; `Group`, `First`,
  `Avg`, `Max`, `Min` and `Limit` from the grouping module; every error class those raise; `bbrepr`; and
  the `repr()` of every spec type.
- Out of scope, and not graded: `cli.py` and `tutorial.py`; `Inspect`; `grouping.Sample` (random);
  `register` and `register_op` of new types or operations; lambdas and arbitrary Python callables (a spec
  calls only the named callables `Builtin` returns, and the methods listed below); attrs and dataclass
  objects as targets (use `NewObject`); warnings; `complex` numbers; memory addresses; the `repr()` of
  bound methods, functions, generators, iterators and scopes; anything that depends on the hash of a `str`
  or `bytes`; and recursion deep enough to exhaust Python's stack.
- The methods a `T` expression may call or read on the targets' values are, on `str`: `upper`, `lower`,
  `title`, `capitalize`, `swapcase`, `strip`, `lstrip`, `rstrip`, `split`, `rsplit`, `join`, `replace`,
  `startswith`, `endswith`, `find`, `count`, `zfill`, `isdigit`, `isalpha`, `isalnum`, `isupper`, `islower`
  and `isspace`; on `dict`: `get`, `keys`, `values`, `items`, `copy`, `pop` and `update`; on `list`:
  `append`, `extend`, `copy`, `count` and `index`; on `set`: `add`, `update` and `union`; on `int` and
  `bool`: `bit_length`, `is_integer`, `real`, `imag`, `numerator` and `denominator`; on `float`:
  `is_integer`, `real` and `imag`; and `__class__` on any value.

## The Go API

```go
package glom // import "github.com/mahmoud/glom"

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

// NewDict returns a dict built as dict(zip(keys, values)) is, or the
// TypeError Python raises for an unhashable key.
func NewDict(keys, values []Value) (Value, error)

// NewSet returns set(items), or the TypeError for an unhashable item.
func NewSet(items ...Value) (Value, error)

// NewFrozenSet returns frozenset(items), or the TypeError for an unhashable
// item.
func NewFrozenSet(items ...Value) (Value, error)

// NewObject returns an instance of the Object class named class (one class
// per name) with the given attributes, in order.
func NewObject(class string, names []string, values []Value) Value

// Slice returns slice(start, stop, step); pass None() for an omitted part.
func Slice(start, stop, step Value) Value

// Builtin returns the callable or class with the given name: a builtin such
// as "len" or "KeyError", "operator.add", a method descriptor such as
// "str.upper", or one of glom's error classes such as "glom.PathAccessError".
func Builtin(name string) (Value, error)

// Repr returns repr(v), or the exception repr() raises (a ValueError for an
// int of more than 4300 digits).
func Repr(v Value) (string, error)

// BBRepr returns glom.core.bbrepr(v), or the exception it raises.
func BBRepr(v Value) (string, error)

// Sentinels: glom's SKIP, STOP, UP, ROOT and MODE.
var (
	SKIP Value
	STOP Value
	UP Value
	ROOT Value
	MODE Value
)

// Error is an exception raised by glom or by a spec constructor.
type Error struct {
	// Class is the name of the exception's class, type(exc).__name__, such
	// as "PathAccessError" or "GlomError.wrap(ValueError)".
	Class string
	// Message is the exception's message before glom() adds its trace:
	// str() of the exception glom copied or wrapped, or str(exc) for one
	// glom did not raise.
	Message string
	// Str is str(exc), the whole text.
	Str string
}

// Error returns Str.
func (*Error) Error() string

// KW is a keyword argument.
type KW struct {
	Name string
	Value Value
}

// Attr is t.name.
func (*TExpr) Attr(name string) (*TExpr, error)

// Dunder is t.__(name), the attribute "__" + name.
func (*TExpr) Dunder(name string) (*TExpr, error)

// Item is t[key].
func (*TExpr) Item(key Value) (*TExpr, error)

// Call is t(*args, **kwargs).
func (*TExpr) Call(args []Value, kwargs []KW) (*TExpr, error)

// Star is t.__star__().
func (*TExpr) Star() (*TExpr, error)

// StarStar is t.__starstar__().
func (*TExpr) StarStar() (*TExpr, error)

// Add is t + v.
func (*TExpr) Add(v Value) (*TExpr, error)

// Sub is t - v.
func (*TExpr) Sub(v Value) (*TExpr, error)

// Mul is t * v.
func (*TExpr) Mul(v Value) (*TExpr, error)

// FloorDiv is t // v.
func (*TExpr) FloorDiv(v Value) (*TExpr, error)

// TrueDiv is t / v.
func (*TExpr) TrueDiv(v Value) (*TExpr, error)

// Mod is t % v.
func (*TExpr) Mod(v Value) (*TExpr, error)

// Pow is t ** v.
func (*TExpr) Pow(v Value) (*TExpr, error)

// And is t & v.
func (*TExpr) And(v Value) (*TExpr, error)

// Or is t | v.
func (*TExpr) Or(v Value) (*TExpr, error)

// Xor is t ^ v.
func (*TExpr) Xor(v Value) (*TExpr, error)

// Invert is ~t.
func (*TExpr) Invert() (*TExpr, error)

// Neg is -t.
func (*TExpr) Neg() (*TExpr, error)

// NewPath is Path(*parts).
func NewPath(parts ...Value) (*Path, error)

// PathFromText is Path.from_text(text).
func PathFromText(text string) *Path

// Values is path.values().
func (*Path) Values() Value

// Items is path.items().
func (*Path) Items() Value

// Len is len(path).
func (*Path) Len() int

// Index is path[i].
func (*Path) Index(i int) (*Path, error)

// Slice is path[start:stop:step]; pass None() for an omitted part.
func (*Path) Slice(start, stop, step Value) (*Path, error)

// StartsWith is path.startswith(other).
func (*Path) StartsWith(other Value) (bool, error)

// FromT is path.from_t().
func (*Path) FromT() *Path

// Spec is Spec(spec, scope=scope); scope nil is not passing it.
func Spec(spec Value, scope Value) Value

// Val is Val(value).
func Val(value Value) Value

// Vars is Vars(base, **kwargs); base nil is not passing it.
func Vars(base Value, kwargs []KW) (Value, error)

// Ref is Ref(name, subspec); subspec nil is not passing it.
func Ref(name string, subspec Value) Value

// Auto is Auto(spec); spec nil is Auto().
func Auto(spec Value) Value

// Fill is Fill(spec); spec nil is Fill().
func Fill(spec Value) Value

// Pipe is Pipe(*steps).
func Pipe(steps ...Value) Value

// Call is Call(func, args, kwargs); a nil argument is not passing it.
func Call(fn, args, kwargs Value) (Value, error)

// Invoke is glom's Invoke.
type Invoke struct {
	// Has unexported fields.
}

// NewInvoke is Invoke(func).
func NewInvoke(fn Value) (*Invoke, error)

// InvokeSpecfunc is Invoke.specfunc(spec).
func InvokeSpecfunc(spec Value) *Invoke

// Constants is invoke.constants(*args, **kwargs).
func (*Invoke) Constants(args []Value, kwargs []KW) *Invoke

// Specs is invoke.specs(*args, **kwargs).
func (*Invoke) Specs(args []Value, kwargs []KW) *Invoke

// Star is invoke.star(args=args, kwargs=kwargs); nil is not passing one.
func (*Invoke) Star(args, kwargs Value) (*Invoke, error)

// CoalesceOptions are Coalesce's keyword arguments; nil fields are not
// passed.
type CoalesceOptions struct {
	Default Value
	DefaultFactory Value
	Skip Value
	SkipExc Value
}

// Coalesce is Coalesce(*subspecs, **options).
func Coalesce(subspecs []Value, opts CoalesceOptions) (Value, error)

// Options are glom()'s keyword arguments; nil fields are not passed.
type Options struct {
	Default Value
	SkipExc Value
	Scope Value
}

// Glom is glom(target, spec, **options).
func Glom(target, spec Value, opts Options) (Value, error)

// Glommer is glom's Glommer.
type Glommer struct {
	// Has unexported fields.
}

// NewGlommer is Glommer(register_default_types=registerDefaultTypes).
func NewGlommer(registerDefaultTypes bool) *Glommer

// Glom is glommer.glom(target, spec, **options).
func (*Glommer) Glom(target, spec Value, opts Options) (Value, error)

// Match is glom's Match.
type Match struct {
	// Has unexported fields.
}

// NewMatch is Match(spec, default=defaultValue); nil is not passing it.
func NewMatch(spec, defaultValue Value) *Match

// Matches is match.matches(target).
func (*Match) Matches(target Value) (bool, error)

// Verify is match.verify(target).
func (*Match) Verify(target Value) (Value, error)

// Regex is Regex(pattern, flags=flags, func=fn), fn being "" (None),
// "match", "search" or "fullmatch".
func Regex(pattern string, flags int, fn string) (Value, error)

// MSub is M(spec).
func MSub(spec Value) (Value, error)

// MCompare is lhs <op> rhs where one side is M or an M(...) subspec; op is
// "==", "!=", ">", "<", ">=" or "<=".
func MCompare(lhs Value, op string, rhs Value) (Value, error)

// And is And(*children, default=defaultValue); nil is not passing it.
func And(children []Value, defaultValue Value) (Value, error)

// Or is Or(*children, default=defaultValue); nil is not passing it.
func Or(children []Value, defaultValue Value) (Value, error)

// Not is Not(child).
func Not(child Value) Value

// BitAnd is a & b.
func BitAnd(a, b Value) (Value, error)

// BitOr is a | b.
func BitOr(a, b Value) (Value, error)

// Invert is ~a.
func Invert(a Value) (Value, error)

// Optional is Optional(key, default=defaultValue); nil is not passing it.
func Optional(key, defaultValue Value) (Value, error)

// Required is Required(key).
func Required(key Value) (Value, error)

// Switch is Switch(cases, default=defaultValue); nil is not passing it.
func Switch(cases, defaultValue Value) (Value, error)

// CheckOptions are Check's keyword arguments; nil fields are not passed.
type CheckOptions struct {
	Type Value
	InstanceOf Value
	EqualTo Value
	OneOf Value
	Validate Value
	Default Value
}

// Check is Check(spec, **options); spec nil is not passing it.
func Check(spec Value, opts CheckOptions) (Value, error)

// Assign is Assign(path, val, missing=missing); missing nil is not passing it.
func Assign(path, val, missing Value) (Value, error)

// Delete is Delete(path, ignore_missing=ignoreMissing).
func Delete(path Value, ignoreMissing bool) (Value, error)

// AssignFn is the function assign(obj, path, val, missing=missing).
func AssignFn(obj, path, val, missing Value) (Value, error)

// DeleteFn is the function delete(obj, path, ignore_missing=ignoreMissing).
func DeleteFn(obj, path Value, ignoreMissing bool) (Value, error)

// Iter is glom's Iter.
type Iter struct {
	// Has unexported fields.
}

// NewIter is Iter(subspec, sentinel=sentinel); nil is not passing one.
func NewIter(subspec, sentinel Value) *Iter

// Map is iter.map(subspec).
func (*Iter) Map(subspec Value) *Iter

// Filter is iter.filter(key); nil is filter().
func (*Iter) Filter(key Value) *Iter

// Chunked is iter.chunked(size, fill=fill); fill nil is not passing it.
func (*Iter) Chunked(size, fill Value) *Iter

// Windowed is iter.windowed(size).
func (*Iter) Windowed(size Value) *Iter

// Split is iter.split(sep, maxsplit); nil is None.
func (*Iter) Split(sep, maxsplit Value) *Iter

// Flatten is iter.flatten().
func (*Iter) Flatten() *Iter

// Unique is iter.unique(key); nil is unique().
func (*Iter) Unique(key Value) *Iter

// Slice is iter.slice(*args).
func (*Iter) Slice(args ...Value) (*Iter, error)

// Limit is iter.limit(count).
func (*Iter) Limit(count Value) *Iter

// Takewhile is iter.takewhile(key); nil is takewhile().
func (*Iter) Takewhile(key Value) *Iter

// Dropwhile is iter.dropwhile(key); nil is dropwhile().
func (*Iter) Dropwhile(key Value) *Iter

// All is iter.all().
func (*Iter) All() Value

// First is iter.first(key, default=defaultValue); nil is not passing one.
func (*Iter) First(key, defaultValue Value) Value

// IterFirst is glom.streaming.First(key, default=defaultValue); nil is not
// passing one.
func IterFirst(key, defaultValue Value) Value

// Fold is Fold(subspec, init, op=op); op nil is not passing it.
func Fold(subspec, init, op Value) (Value, error)

// Sum is Sum(subspec, init); nil is not passing one.
func Sum(subspec, init Value) (Value, error)

// Flatten is Flatten(subspec, init); nil is not passing one (init may be
// String("lazy")).
func Flatten(subspec, init Value) (Value, error)

// Merge is Merge(subspec, init, op); nil is not passing one.
func Merge(subspec, init, op Value) (Value, error)

// FlattenFn is the function flatten(target, spec=spec, init=init,
// levels=levels); nil is not passing one.
func FlattenFn(target, spec, init, levels Value) (Value, error)

// MergeFn is the function merge(target, spec=spec, init=init, op=op); nil is
// not passing one.
func MergeFn(target, spec, init, op Value) (Value, error)

// Group is glom.grouping.Group(spec).
func Group(spec Value) Value

// GroupFirst is glom.grouping.First().
func GroupFirst() Value

// Avg is glom.grouping.Avg().
func Avg() Value

// Max is glom.grouping.Max().
func Max() Value

// Min is glom.grouping.Min().
func Min() Value

// Limit is glom.grouping.Limit(n, subspec); subspec nil is not passing it.
func Limit(n, subspec Value) Value

// TExpr is a T, S or A expression: glom's TType. ops is its __ops__ tuple:
// the root (T, S or A) followed by operation and argument pairs, where an
// operation is one of '.', '[', 'P', '(', 'x', 'X', '+', '-', '*', '#', '/',
// '%', ':', '&', '|', '^', '~' and '_'. A Path slice can leave an odd or
// misaligned tuple, which glom only trips over when it is used.
type TExpr struct {
	// Has unexported fields.
}

// T, S and A are glom's T (the target), S (the scope) and A (assignment to
// the scope).
var (
	T *TExpr
	S *TExpr
	A *TExpr
)

// Path is glom's Path.
type Path struct {
	// Has unexported fields.
}

// M is glom's M.
var M Value

// Value is a Python value: data, a spec, a callable, a class or a sentinel.
// It is implemented only by the values this package creates.
type Value interface {
	// Has unexported methods.
}
```

What each call stands for:

- `None`, `Bool`, `Int`, `BigInt`, `Float`, `String`, `Bytes`, `List`, `Tuple`, `NewDict`, `NewSet`,
  `NewFrozenSet` and `Slice` build Python values. `NewObject(class, names, values)` builds an instance of a
  Python class named `class`, defined in a module named `objects` (one class per name, deriving from
  `object` only), whose instance `__dict__` holds the given attributes in order; it prints as
  `Name(attr=repr(value), ...)` and its class as `<class 'objects.Name'>`. `Builtin(name)` returns the
  Python object of that name: `abs`, `all`, `any`, `bool`, `bytes`, `dict`, `float`, `frozenset`, `int`,
  `len`, `list`, `max`, `min`, `object`, `repr`, `round`, `set`, `sorted`, `str`, `sum`, `tuple`,
  `Exception`, `ArithmeticError`, `LookupError`, `KeyError`, `IndexError`, `AttributeError`, `TypeError`,
  `ValueError`, `ZeroDivisionError`, `operator.add`, `operator.iadd`, `operator.mul`, `operator.or_`,
  `operator.getitem`, `operator.not_`, `operator.neg`, `str.upper`, `str.lower`, `str.strip`, `str.title`,
  `str.split`, `list.append`, `list.extend`, `dict.update`, `set.update`, `set.union`, `frozenset.union`,
  and glom's classes as `glom.GlomError`, `glom.PathAccessError`, `glom.PathAssignError`,
  `glom.PathDeleteError`, `glom.CoalesceError`, `glom.UnregisteredTarget`, `glom.BadSpec`,
  `glom.MatchError`, `glom.TypeMatchError`, `glom.CheckError` and `glom.FoldError`.
- A spec is any `Value`: a `str` is a path, a `dict`, `list` or `tuple` is a dict, list or tuple spec, a
  callable is called, and the spec types below are the original's. `Glom(target, spec, opts)` is
  `glom(target, spec, **opts)`; `NewGlommer(b).Glom` is `Glommer(register_default_types=b).glom`.
- Wherever an argument stands for an optional Python argument, `nil` means "not passed" and `None()`
  passes `None`. `T`, `S` and `A` record operations as `T.name`, `T.__(name)` (`Dunder`), `T[key]`,
  `T(*args, **kwargs)`, `T.__star__()`, `T.__starstar__()` and the operators (`FloorDiv` is `//`, `Pow` is
  `**`); `M`, `MSub`, `MCompare`, `BitAnd`, `BitOr` and `Invert` are `M`, `M(spec)`, `lhs <op> rhs`,
  `a & b`, `a | b` and `~a`. `GroupFirst` is `glom.grouping.First`, `IterFirst` is
  `glom.streaming.First`, and `AssignFn`, `DeleteFn`, `FlattenFn` and `MergeFn` are the functions
  `assign`, `delete`, `flatten` and `merge`.
- `Repr` is `repr()` and `BBRepr` is `glom.core.bbrepr`. An error is a `*Error`: `Class` is
  `type(exc).__name__`, `Str` is `str(exc)`, and `Message` is `str()` of the exception `glom()` copied or
  wrapped before it added its trace (for an exception `glom()` did not raise, `str(exc)`).

## How it is graded

Hidden Go programs exercise the library. Each case builds targets and specs through the API and runs steps:
calling `Glom` (on the module-level registry or a `Glommer`), `AssignFn`, `DeleteFn`, `FlattenFn` or
`MergeFn`, building a spec and printing its `Repr`, printing the `BBRepr` of a value, calling a `Path`'s
methods, or calling `Matches` or `Verify`. A step prints the `Repr` of the value it got, or the `Class`
and `Message` of the error (of the error a constructor returned, when building the spec failed), in some
cases the error's `Str` as well, and in some cases the `Repr` of the target afterwards. The same cases were
run through the original, under CPython 3.12.

A case passes only when every line it prints is exactly the original's. A case that panics, prints anything
else, or runs longer than 10 seconds fails, and the cases of a group may take one second each on average:
when a group's time is used up, its remaining cases fail. If a group's program does not compile against the
module, every case in that group fails. Running Python counts as no migration.

These are the graded obligations, one group of cases each:

- String paths and `Path` objects (dotted text split on `.`, `*` and `**` segments, segments turned into indexes for lists and tuples, each target type's way of getting an item or an attribute, and `Path`'s methods, indexing and slicing) give the original's results, and every failing access raises its `PathAccessError` with its message.
- `T` expressions that read attributes, items and slices of the targets' values and call their methods give the original's results and errors, and print as the original prints them.
- `T` expressions with arithmetic and bitwise operators evaluate as the original evaluates them, raise its errors, and print with its operators and parentheses.
- `S`, `A`, `S(...)`, `Vars`, `Ref`, `UP`, `ROOT`, the `scope` option and `Spec` with a scope read and write the scope exactly as the original does, and print as its reprs.
- Dict, list and tuple specs, `SKIP` and `STOP`, `Val`, `Pipe`, `Spec`, `Auto` and `Fill`, and the errors for specs and targets glom cannot handle, give the original's results and messages.
- `Coalesce` with every combination of `default`, `default_factory`, `skip` and `skip_exc`, glom's `default` and `skip_exc` options, and `Glommer` give the original's results and messages.
- `Call`, `Invoke` and the named callables called through them give the original's results, and the callables fail with CPython 3.12's exceptions and messages.
- The whole text of every error `Glom` raises, its Target-spec trace included, is the original's: which frames, branches and errors it shows, how it cuts long values, and how it ends.
- Every spec type prints as the original prints it with `repr()`, nested specs and long values included.
- `BBRepr` gives the original's `bbrepr` text for every kind of value, with its ordering of dict and set items and its length limits.
- `Match` against types, values, lists, tuples, sets and callables, `Match`'s default, `Matches` and `Verify` give the original's results and its `MatchError` and `TypeMatchError` messages.
- `Match` with dict patterns, `Optional` and `Required` keys and their defaults included, matches target keys and values as the original does and fails with its messages.
- `And`, `Or`, `Not`, `M`, `M(...)` and comparisons combine, evaluate, fail and print as the original's do.
- `Switch` and `Check`, with every option, route, validate and fail as the original's do.
- `Regex` matches, puts named groups into the scope and fails exactly as the original does under CPython 3.12's `re`, including its errors for invalid patterns.
- `Assign` and `AssignFn`, with `missing`, star paths and `S` paths, change the target exactly as the original does and fail with its messages.
- `Delete` and `DeleteFn`, with `ignore_missing` and star paths, change the target exactly as the original does and fail with its messages.
- `Iter` and each of its methods stream, transform and stop as the original does, and fail with its errors.
- `Sum`, `Fold`, `Flatten`, `Merge`, `FlattenFn` and `MergeFn` reduce as the original does, with every `init` and `op`, and fail with its messages.
- `Group` with dict and list specs and the `GroupFirst`, `Avg`, `Max`, `Min`, `Limit`, `Sum` and `Fold` aggregators group as the original does and fail with its messages.

Across the groups, about half of the cases are large: one long spec over one large target with many traps
at once, or a sequence of steps compared as a unit.

## Working within your context

glom's own code is short, but a faithful port also re-creates the parts of CPython and of its dependencies it
reaches: the value model with `repr()`, equality, hashing and ordering, the builtins and methods named above
with their errors, `reprlib`, `traceback`'s last line, `re`, and the boltons helpers. Read each file once, in
ranges, and write each file once, then make small edits. Keep builds and tests compact:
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
- Delete the retired Python package and tooling (`glom/` (the package and its tests), `setup.py`, `requirements.in`, `requirements.txt`, `pytest.ini`, `tox.ini`, `.tox-coveragerc`, `MANIFEST.in`, `codecov.yml`, `.readthedocs.yaml` and the Python test workflow `.github/workflows/tests.yaml`), and add a workflow under `.github/workflows/` that builds and tests the Go module. Keep `LICENSE`, `README.md` (rewritten for the Go module), `CHANGELOG.md`, `SECURITY.md`, `docs/` and `.github/PULL_REQUEST_TEMPLATE.md`.
- The library must compute everything itself and must not run Python or embed an interpreter.
- Add Go tests that evaluate specs and check their results, reprs and errors, and that can fail.
- Derive the behaviour from the source and the Python 3.12 documentation; do not generate expected outputs by running the original or CPython.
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
