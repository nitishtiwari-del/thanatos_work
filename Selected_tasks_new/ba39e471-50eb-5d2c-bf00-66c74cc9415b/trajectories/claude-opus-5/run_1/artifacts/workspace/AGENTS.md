# signified — repository notes

A reactive-signal library. The public API is Python; the reactive engine is a
Rust extension module.

## Layout

| Path | What lives there |
| --- | --- |
| `src/signified/` | Public API: classes, operators, helpers, docs, type hints |
| `src/signified/_core.pyi` | Typed interface of the native engine |
| `rust/` | `signified-core` crate, compiled into `signified._core` |
| `tests/` | pytest suite; `tests/type_inference.py` is checked by pyright only |

The engine owns value storage, change detection, dependency tracking,
invalidation, notification, and effect scheduling. The Python layer owns the
user-facing classes, the operator overloads (`_mixin.py`), `deep_unref`
(`_resolve.py`), `tracked_fields` (`_fields.py`), plugins, and migration
diagnostics. `Binding`'s source plumbing (`set`, `derive`, `source`) is Python
composition over engine primitives; its `at()` restore protocol is native.

## Build and test (offline)

```bash
uv sync --offline --group test --group dev   # compiles the crate via maturin
uv run --offline python -m pytest tests -q   # add `src` for doctests, or drop the path
cd rust && cargo build --offline             # crate only; does not reinstall the module
```

`[tool.uv] cache-keys` lists the crate sources, so `uv sync` rebuilds after a
Rust change. If the compiled module is deleted from `src/signified/` without
touching the crate, restore it with
`uv sync --offline --reinstall-package signified`. `rustfmt` and `clippy` are
not installed in this environment. The crate caches live in `/opt/cargo`, the
wheels in `/opt/uv-cache`; there is no network access.

## Engine design notes

- All node state lives in the `Variable` pyclass (`rust/src/node.rs`), including
  signal values and computed state (`Node` enum). `Signal` and `Computed` are
  field-less pyclasses that extend it, so the dependency engine only ever
  borrows one struct and generic producer access is a single cast.
- **Never call into Python while a pyclass borrow is held.** Compute functions,
  effect callbacks, equality callbacks, hooks, and observer `update()` calls can
  re-enter the engine; holding a borrow across them panics with a borrow error.
  Read what you need, drop the borrow, then call.
- The compute stack and the scheduler are thread-local; the version clock is an
  atomic. A node records the thread evaluating it, which is how a cross-thread
  read reports "another thread" while a same-thread read reports "Cycle
  detected".
- Observers are weak and stored in slots with tombstones, so a notification walk
  keeps a stable cursor while observers subscribe or unsubscribe during a wave.
- `Variable` and `Effect` implement `__traverse__`/`__clear__`. Without them a
  `Binding` (whose computation is its own bound method) would never be
  collected.

## Python layer gotchas

- In a Python class, list the extension base **first**:
  `class Signal(_core.Signal[T], Variable[T])`. `tp_new` is inherited from the
  best base, not looked up through the MRO, so the other order constructs a
  bare `_core.Variable` and raises `TypeError`.
- `__init__` lives in Python and calls the engine's `_initialize`; pyo3's
  `__new__` builds an uninitialized node, which is what makes
  `Signal.__new__(Signal)` raise `RuntimeError` about `__init__` on access.
- Subclasses must not override `value`, `update`, or `notify` (`update` for
  `Effect`): `_reject_engine_overrides` raises `TypeError` from
  `__init_subclass__`. Engine-owned classes are listed in `_ENGINE_CLASSES`.
- `migration.enable_warnings()` and plugin (un)registration mirror their state
  into `_core.config` (`migration_warnings`, `hooks`); the engine reads only
  that, and skips hook dispatch entirely while `hooks is None`.

## Tests adapted during the port

Five existing tests exercised internals that the engine replaced, and were
rewritten to assert the same behaviour through the new surface:

- two subclasses that overrode `update`/`value` (`test_computed.py`,
  `test_deep.py`) now count invalidations with a subscriber and check that
  `deep_unref` reads through the tracking path;
- `assert not source._observers` became `source._observer_count() == 0`
  (`test_signals.py`, `test_scheduling.py`, `test_utils.py`);
- plugin tests set `_core.config.hooks` instead of monkeypatching the removed
  `HOOKS_ENABLED` flag (`test_plugins.py`, `test_scheduling.py`).

`tests/test_engine.py` covers the contracts that only exist because the engine
is native: the compiled module, `is_tracking()`, hook wiring, observer counts,
copy and subclass guards, uninitialized nodes, `at()` re-entry, cross-thread
evaluation, and concurrent use.

## Conventions

- The Python implementation of the engine is the behavioural specification;
  ported files carry the original copyright line.
- Keep docstrings on the Python layer: `pytest` runs `--doctest-modules` over
  `src`, and the docs are built from them with mkdocstrings.
- `ruff check` / `ruff format` gate the Python code (line length 120).
