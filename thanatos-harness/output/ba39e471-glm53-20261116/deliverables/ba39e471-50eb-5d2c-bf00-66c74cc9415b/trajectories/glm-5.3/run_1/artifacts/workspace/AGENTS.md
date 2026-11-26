# AGENTS.md — working notes for this repository

Signified is a reactive-signal library. The reactive engine is a Rust crate in
`rust/`, built by maturin as the native extension `signified._core` (pyo3
0.29); the Python package under `src/signified/` is a thin layer of public
classes that delegate to it. Ported code carries the repository's BSD-3-Clause
copyright notice (see `LICENSE`).

## Building and testing (offline only)

```bash
# sync the environment (uv builds signified through the maturin backend,
# writing the extension into src/signified/)
UV_OFFLINE=1 uv sync --offline --group test --group dev

# run the configured suite (tests/ plus --doctest-modules over src/)
UV_OFFLINE=1 uv run --offline --no-sync python -m pytest -q

# rebuild the extension alone after editing Rust
VIRTUAL_ENV=$PWD/.venv CARGO_NET_OFFLINE=true \
    /opt/uv-cache/archive-v0/*/maturin-*/data/scripts/maturin develop --offline
```

There is no network access: dependencies come from `/opt/uv-cache` and
`/opt/cargo`. The `docs` and `lint` dependency groups cannot be resolved
offline; do not try to sync them.

## Layout

- `rust/src/engine.rs` — reads, writes, change detection, invalidation,
  notification waves, `at()` contexts, bindings.
- `rust/src/sched.rs` — per-thread version clock, compute stack,
  `untracked()` regions, effect/observer queue and flush.
- `rust/src/state.rs` — the per-node and per-effect state, including dependency
  links (strong) and observer weakrefs.
- `rust/src/classes.rs` — the pyclasses (`Variable`, `Effect`, `RxNamespace`),
  context blocks (`batch`, `untracked`, `at`), subclass policing, `config`.
- `rust/src/{effect,ops,hooks}.rs` — effect runs, operator → `Computed` glue,
  plugin hook dispatch.
- `src/signified/` — public classes and helpers; no reactive logic lives here.

## Invariants that tests rely on

- The engine, not the Python layer, reads values, tracks dependencies and
  sends notifications; that is why subclasses may not override `value`,
  `update`, `notify` (or `Effect.update`) — `check_subclass` enforces it at
  class creation, walking the whole MRO except the engine base's own ancestry.
- Public Python classes declare `__slots__ = ()`, matching the slotted
  pure-Python classes they replace; unknown attribute writes on a
  `Computed`/`Binding` therefore raise `AttributeError`.
- The pyclass instances have no `__dict__`; code that stores per-instance data
  on a reactive subclass must declare its own `__slots__` (see
  `_FieldSource` in `_fields.py`).
- Observed changes from the pure-Python era are documented in the brief and in
  `docs/changes.md`: plugin hooks come from the writable
  `signified._core.config.hooks` (no environment switch, no
  `signified.migration`), `copy`/`deepcopy` refuse reactive values,
  `_deps`/`_version`/`Signal._observer_count()` are the introspection surface,
  and `subscribe()` observers run at the end of a notification wave.

## pyo3 gotchas hit while porting

- `#[pyo3(signature = ...)]` is rejected on magic methods (`__pow__`); give
  optional magic arguments a default with `Option<...>` instead.
- Defining comparison operators fills `tp_richcompare`, which marks the class
  as defining `__eq__` and unhashable — `Variable.__hash__` is implemented
  explicitly (identity) to keep values usable as dict keys and set members.
- `PyErr` has no `Clone`; to both record an error and return it, push it into
  the scheduler's error list and take it back (`sched::take_last_error`).
- Keep `PyWeakrefReference::new` calls outside the state mutex: allocating
  under the lock can trigger collection against a `__traverse__` that needs
  it.
