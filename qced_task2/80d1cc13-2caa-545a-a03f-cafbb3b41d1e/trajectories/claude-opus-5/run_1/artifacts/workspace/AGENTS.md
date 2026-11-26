# glom (Go port) — repository notes

## What this repository is

A Go module (`github.com/mahmoud/glom`, root package `glom`) that replaces the
retired Python package. It reproduces the behaviour of glom 25.12.0 under
CPython 3.12, including values, `repr()`, error classes, messages and the
"Target-spec trace" text. It has no dependencies and must never run Python.

## Layout

| file | contents |
| --- | --- |
| `value.go` | the Python value model: `pyType`, scalars, containers, sentinels, interning, `objID` (CPython's `id()`) |
| `compare.go` | `hash()`, `==`, ordering, `sorted()` |
| `containers.go` | `dict` (insertion ordered) and `set` (CPython's open-addressing table, so iteration order matches) |
| `repr.go` | `repr()`, `str()`, float/str/bytes repr, `reprlib`/`bbrepr`, `bbformat`, `format_invocation` |
| `ops.go` | item/attribute access, arithmetic, iteration, `%` formatting |
| `builtins.go` | the builtins and method descriptors `Builtin()` exposes, with CPython's argument errors |
| `errors.go` | exception classes, `GlomError.wrap`, `format_exception_only` |
| `scope.go` | `ChainMap` as glom uses it for the scope |
| `path.go` | `TExpr` (`TType`), `Path`, `_t_eval`, the repr formatters |
| `registry.go` | `TargetRegistry`, its type tree and auto-discovery |
| `core.go` | `glom()`, `_glom`, the AUTO/FILL modes, the core spec types, the trace formatter |
| `matching.go`, `mutation.go`, `streaming.go`, `reduction.go`, `grouping.go` | ports of the same-named modules |
| `boltons.go` | the `boltons.iterutils` helpers glom calls |
| `pyre.go` | a Python-compatible backtracking regex engine for `Regex` |
| `api.go` | the public Go API |

## Conventions

* Internal code raises Python exceptions by panicking with `pyPanic`
  (`raiseExc`), and catches them with `catchPy`. Every exported function
  recovers and returns `*Error`. Never let a panic escape the API.
* Exported constructors take `nil` for "argument not passed" and `None()` for
  Python's `None`.
* Identity matters: glom compares with `is` in several places, so values are
  pointers and small ints, one-character strings and the empty tuple are
  interned, like CPython.
* Faithfulness beats improvement: the port keeps the original's quirks (for
  instance `T // x` records an operation `_t_eval` never evaluates, and
  `Iter`'s `sentinel` is dropped by its chaining methods).

## Gotchas found while porting

* `TargetRegistry.get_handler` caches "unsupported" answers *after* the raise,
  so a lookup with `raise_exc=False` must not poison the cache: pass
  `raiseOnMissing=true` and catch `UnregisteredTarget`, as `_extend_children`
  does.
* Package-level `var` initialisers run before `init()`, so the default scope
  and registry are built lazily (`defaultScope()`); they need the method
  tables that `init()` fills.
* `_unpack_stack` compares scopes with `==`, which is `Mapping.__eq__`
  (`dict(self) == dict(other)`), not identity.
* `glom()`'s `except skip_exc` only validates its operand when an exception
  reaches it, and the `TypeError` it then raises is itself wrapped and
  finalised with a trace.
* `Iter.slice()` wraps only `TypeError` from `islice`, so a negative or
  non-integer stop surfaces as `islice`'s own `ValueError`.
* `Switch` does not switch to match mode, so a type keyspec is called like
  any other callable (`str(2.5)` matches).
* Assigning through an `S` path ends up at `setattr` on the scope's ChainMap,
  which item access never sees; `A.globals.x` is the idiom that works.
* A plain `object()` has no instance `__dict__`, so it cannot be assigned to
  and is invisible to `*`/`**` paths.

## Checks

```
gofmt -l . && go build ./... && go vet ./... && go test ./...
```
