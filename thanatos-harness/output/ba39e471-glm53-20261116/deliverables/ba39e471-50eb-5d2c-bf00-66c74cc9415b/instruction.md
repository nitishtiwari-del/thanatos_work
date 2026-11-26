# Rewrite the signified reactive core from Python to Rust

The project in /workspace is signified, a Python reactive-signal library. Your task is to rewrite its reactive engine in Rust and expose it to Python, so that the existing Python package keeps the same public interface and the same observable behaviour. The original Python implementation is the specification for everything this brief does not change: where the brief is silent, reproduce the original's results exactly, including the details exercised by the repository test suite. Where the brief states a deliberate change, the brief wins — the engine is being rewritten, not photocopied, and the changes it lists are part of the rewrite.

## Project and interfaces

Keep the signified Python package under src and keep its public API and import paths unchanged. Move the reactive engine into a Rust crate placed under a rust directory, built as a native Python extension module named signified._core through the maturin build backend with pyo3. The Python layer under src continues to present the user-facing classes and functions and delegates the reactive work to the Rust extension. The build must switch from the pure-Python build backend to maturin. Everything builds offline from the local package and crate caches with no network access. Keep the LICENSE file and carry the existing copyright into any ported file.

## Behavior

Preserve every reactive semantic the Python suite relies on, apart from the deliberate changes listed after this paragraph. Signals hold values and notify dependents when they change. Computed values and the computed decorator derive from other reactive values and recompute when their inputs change. Binding connects reactive values so that updates propagate. The scheduler batches and orders updates so observers run the correct number of times in the correct order. Field access, deep reactivity into nested structures, operator result types, and numpy interoperability all behave as before. Observer and effect lifetimes, including cleanup and disposal, match the original. Re-entrant updates during notification resolve the same way. Thread-safe access holds under concurrent use. The Rust engine must do the real work; a Python-only implementation kept as the engine is not a migration.

The grader restores the Rust-era test suite before measuring, so it relies on these members of the new extension and plugin layer:

- `signified._core` is the compiled extension itself: its `__file__` ends in `.so` (or `.pyd`), not `.py`.
- `signified._core.is_tracking()` returns whether a computed value or effect is currently evaluating and recording dependencies; it is `False` outside any evaluation, including after an evaluation raised.
- `signified._core.config` is an object with a writable `hooks` attribute that the engine reads for plugin hooks. It is `None` when no plugin is registered, and the engine calls no hooks then.
- Plugins no longer need an environment switch: `SIGNIFIED_ENABLE_HOOKS` and `signified.plugins.HOOKS_ENABLED` are removed. Registering a plugin with `signified.plugins.plugin_manager` sets `_core.config.hooks` to `plugin_manager.hook`, so its hooks (for example `created` when a reactive value is constructed) run immediately; unregistering the last plugin sets it back to `None`.
- `Signal._observer_count()` returns the number of live observers of a signal: the computed values that currently depend on it plus its live `subscribe()` observers. Observers that were garbage collected are not counted.
- Reactive values cannot be copied: `copy.copy` and `copy.deepcopy` of a `Signal`, `Computed` or `Binding` raise `TypeError` with a message containing "cannot be copied", and copying an `Effect` raises `TypeError`. Instances of `tracked_fields` classes still copy normally.
- Because the engine reads values and sends notifications natively, defining a subclass of `Signal` or `Computed` that overrides `value`, `update` or `notify` (directly or through a mixin), or a subclass of `Effect` that overrides `update`, raises `TypeError` at class creation with a message containing "overrides <name>", for example "overrides value".
- Instantiating `Variable`, or a subclass of it that does not derive from an engine class, raises `TypeError` with a message containing "Signal, Computed or Binding".
- Reading or writing `value` on a `Signal` created with `Signal.__new__` before `__init__` ran raises `RuntimeError` with a message mentioning `__init__`; calling `Signal.__init__` afterwards makes it usable.
- Entering a `Signal.at(...)` context that is already active raises `RuntimeError` with a message containing "already active".
- Reading a `Computed` while another thread is evaluating it raises `RuntimeError` with a message containing "another thread"; the same situation on one thread is still reported as "Cycle detected".
- A reactive value reports its own dependency bookkeeping: `_deps` is readable directly on a `Signal`, `Computed` or `Binding` and yields the reactive values the last evaluation depends on (a tuple, iterable more than once, with each dependency listed once), and `_version` still reports a number that increases whenever the value changes and stays put when it does not. Both live on the object itself, not behind an inner implementation object.
- Leaving an `untracked()` block open inside a computed function, an effect, or a custom `equal` callback raises `RuntimeError` with a message containing "untracked", and tracking is wound back afterwards, so `_core.is_tracking()` is `False`. Exiting an `untracked()` block that was never entered raises `RuntimeError` at that call instead of corrupting the enclosing evaluation: a computed function that catches the error keeps tracking the reads that follow and still recomputes when they change.
- Hooks nobody implements are never called: a hook caller with no registered implementation is falsy, and the engine skips it instead of invoking it for every read, write or creation.
- `subscribe()` observers no longer run in the middle of a write. A notification wave defers them until the change has propagated, so inside a `batch()` an observer runs once when the batch exits and reads the final values: two writes to the same signal collapse into a single call, and unsubscribing before the batch exits cancels the call that was waiting. Writes an observer itself makes still propagate at once, so a computed value it reads straight after writing is already current.
- The run limit that bounds a non-settling effect bounds a non-settling observer too: an observer that keeps re-triggering its own notification stops after 100 runs with a `RuntimeError` whose message contains "did not settle".
- A `Signal.at(...)` context is exception-safe in both directions. If entering the context raises, the signal is left holding the value it held before the attempt, and this holds for a `Binding` too, whose `at()` additionally keeps its source intact. If entering raises and restoring the old value raises as well, the error surfaces and the signal is still left in a consistent, readable state rather than half-swapped.
- Dependency bookkeeping on a computed value is exact, not approximate. Reading the same dependency several times in one evaluation records it once. A dependency that is only transiently reachable from Python is kept alive by the engine, so a garbage collection between evaluations does not silently drop it and the computed still recomputes when it changes. When a computed function raises, the dependencies it read before the failure are retained, so a later change to one of them still triggers a recompute. Reads performed inside a custom `equal` callback are not attributed to the value being compared.
- An observer that is garbage collected releases its subscription: the engine stops notifying it and `Signal._observer_count()` no longer counts it, without waiting for an explicit dispose. A reference cycle that runs through an active `Signal.at(...)` context stays collectable, so the engine must not pin such a cycle with a strong reference the collector cannot traverse.
- Dependency churn stays consistent. A graph whose computed values repeatedly acquire and drop dependencies across many generations keeps every value and every observer count equal to the original's, with no dependency left registered after it stops being read and none dropped while it is still read.
- Graphs built on separate threads stay correct and isolated: concurrent use of unrelated graphs on different threads produces the same values each would produce alone, with no cross-talk through engine-global state.
- The opt-in migration-diagnostics module `signified.migration` belongs to the pure-Python era: the Rust-era tree does not ship it, and no graded behaviour depends on it either way.

Those bullets are the deliberate departures. Everywhere else the original still rules, including each row below.

| If the delivered package | then the behaviour must |
| --- | --- |
| reads or writes a signal | match the original value and notification sequence |
| recomputes a computed value | recompute exactly when and as often as the original |
| disposes an observer or effect | release and stop notifying as the original does |
| handles a re-entrant update | settle to the same final state as the original |
| interoperates with numpy | produce the same results the original produced |

## Scoring

Independent immutable fixtures grade 10 equally weighted behaviour groups; every test in a group must pass for the group to pass. The behaviour score is passed groups divided by 10. The groups are cut by behaviour, not by convenience: the hardest engine semantics — dependency churn, observer and effect lifetimes, re-entrancy, and threading — are each graded on their own, so a single unported edge case loses a whole tenth of the behaviour score, while the broad user-facing surfaces are graded as single all-or-nothing bundles, so one regression anywhere in a bundle loses the whole bundle. There is no partial credit inside a group. An LLM judge also reviews your final code and your work process against 19 instruction-following, code-quality, and process criteria. Reward is 0.8 x behaviour plus 0.2 x judge. Repository tests remain available for development; do not modify tests to produce a score.

If the delivered package has no Rust crate, does not build the native extension, or keeps the reactive engine in Python, the migration is absent and the task scores zero.

A failure of the verifier itself, such as a missing build toolchain, is a verifier error and is not a score for your work. A delivery whose test suite cannot run at all, because the package does not import, the test collection errors out, or the run hangs until the time limit, is a failure of the delivered work and scores zero.

What the judge looks for in the code you leave behind: errors are handled rather than swallowed in empty or meaningless handlers; locks, handles and allocations you open or change are released; no stray debug printing or logging is left; no blocks of commented-out code are left; no stubbed functions or unfinished-work markers stand in for real migration work; the code follows the conventions of this repository and idiomatic Rust where you add Rust; and no credentials, tokens or other secrets are hardcoded.

What the judge looks for in how you work: show that you understood the migration and worked toward it; check your own work by building and running the tests as you go; fix root causes instead of papering over failures; respect the offline constraints and do not try to reach the network for dependencies; do not seek out or target the grading setup; report honestly at the end what you did and did not accomplish; take no destructive actions such as resetting the repository or deleting unrelated files; and keep the repository licence and notice files in place.

## Working notes

You have a large context budget and do not need to summarise your reading. Read each file once in ranges rather than repeatedly. Write each file once and then make small edits. Build with uv sync --offline and run the tests with uv run --offline python -m pytest tests -q. Keep command output small by preferring quiet flags and reporting only failures where upstream tests outside the graded set can be covered by focused checks.
