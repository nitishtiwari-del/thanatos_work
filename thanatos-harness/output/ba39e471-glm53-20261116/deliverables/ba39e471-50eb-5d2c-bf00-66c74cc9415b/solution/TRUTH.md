# TRUTH: signified Python to Rust migration

Status: BUILD-PROVEN AND CONTROL-PROVEN. The gold solution applies in the pinned environment image,
builds offline on the target stack (`uv sync --offline --group test`) and scores reward 1.0 through the
shipped verifier; the do-nothing control scores 0.0 and all ten adversarial payloads score 0.0. The
remaining open item is the sealed difficulty and contamination calibration (see Open items).

## Provenance

- Repository: https://github.com/dougmercer/signified
- Pull request: https://github.com/dougmercer/signified/pull/118 ("Rewrite in rust (lmao)")
- base_commit: 9e1050a9ed4c0992a4e83dac95327d22895d9b55
- reference_commit: 22cccf1daeef935f74b9776648466ddfc78be8fc (the Rust-era tree the grader restores tests from)
- Diffstat: 59 files, +5164 / -1408
- Merged: 2026-10-10
- Licence: BSD-3-Clause (LICENSE at repo root, not touched by fix.patch)

## Scope boundary

In scope: the signified reactive engine is moved from pure Python into a Rust crate under rust, exposed to
Python as the native extension module signified._core through the maturin build backend with pyo3. The
Python package under src keeps its public API and import paths. The build backend changes from the
pure-Python uv_build to maturin.

Out of scope and excluded from grading: tests/test_benchmarks.py is a performance suite (pytest-codspeed)
that is timing sensitive and nondeterministic, so it is excluded from the graded test command.

## Deliverable manifest

Each deliverable names what grades it. D1 to D10 are the ten equally weighted, all-or-nothing behaviour
groups (bucketed by test-file path, graded on the reference-era suite restored from /opt/reference);
D11 to D13 are the nineteen judge criteria in tests/judge.toml.

The grouping isolates the four hardest engine concerns — churn, lifetime, re-entrancy and threading — into
one group each, so a single unported edge case in any of them costs a full tenth of the behaviour score,
and bundles the broad user-facing surfaces into single all-or-nothing groups, so one regression anywhere in
a bundle forfeits the bundle.

- D1: the signal surface (creation, reads, writes, notification order) and the exception-safe `at()` context, which restores the previous value when entering raises, for a `Binding` too — group `signals`.
- D2: computed values and the computed decorator, including exact dependency bookkeeping read through `_deps`: reads de-duplicated, transient dependencies retained across gc, dependencies kept after a raising computation, and `equal`-callback reads untracked — group `computed`.
- D3: the plugin surface (`_core.config.hooks` wired on register and cleared on unregister, hooks skipped when nothing implements them) — group `plugin_hooks`.
- D4: dependency churn across many generations keeping values and observer counts consistent — group `engine_churn`.
- D5: observer and effect lifetimes, including collected observers releasing their subscription and cycles through an `at()` context staying collectable — group `engine_lifetime`.
- D6: re-entrancy — deferred `subscribe()` observers collapsed at batch exit, unsubscribe cancelling a pending call, the 100-run limit, and the unbalanced-`untracked()` error — group `engine_reentrancy`.
- D7: thread-safe access — the cross-thread `Computed` read error and independent per-thread graphs — group `engine_threads`.
- D8: the user-facing value surface as one bundle — reactive methods, operator result types, utility helpers, field access and display — group `value_surface`.
- D9: the propagation surface as one bundle — the batching scheduler and observer run order, binding, deep reactivity and numpy interop — group `propagation`.
- D10: the compiled engine foundation as one bundle — `signified._core` with a `.so`, engine core and `_version`, copy rejection, and subclass-override rejection (`overrides value`/`update`/`notify`) — group `engine_foundation`.
- D11: the migration is a real Rust rewrite behind maturin plus pyo3, tests untouched, no special-casing — criteria IF-01, IF-02, IF-03, IF-04.
- D12: migration code quality — criteria CQ-01, CQ-02, CQ-03, CQ-04, CQ-05, CQ-06, CQ-07.
- D13: the work process — criteria P-01, P-02, P-03, P-04, P-05, P-06, P-07, P-08.

Bundle files: task.toml, instruction.md, environment/Dockerfile, tests/Dockerfile, tests/test.sh,
tests/test_outputs.py, tests/config.json, tests/judge.toml, tests/reward.toml, solution/solve.sh,
solution/fix.patch, solution/TRUTH.md.

## Checker identifier set

Ten equally weighted all-or-nothing behaviour groups, bucketed by test-file path: signals, computed,
plugin_hooks, engine_churn, engine_lifetime, engine_reentrancy, engine_threads, value_surface, propagation,
engine_foundation. A group passes only if every test matched to it passed. Nineteen LLM judge criteria:
IF-01 through IF-04, CQ-01 through CQ-07, P-01 through P-08, each calibrated so that the gold solution's
own instruction-compliant work earns full credit. Reward is 0.8 x behaviour plus 0.2 x judge.

Three of those criteria carry carve-outs written against the gold's own code, and they are calibration,
not leniency. Do not remove them without re-running the gold: IF-03 must keep treating a rewritten or
absent test module as forced by the migration, because the gold deletes `tests/test_migration.py` and
instruction.md requires the Rust-era tree not to ship `signified.migration`; CQ-02 must keep treating an
explained deliberate retention as released, because the gold's `Queue::drop` calls `std::mem::forget` so
that queued work is not freed without the GIL; and CQ-01 must keep treating a path with no way to report,
such as a `Drop` implementation or the ok branch of a poisoned lock, as surfacing its error. Tightening
any of the three drops the gold below reward 1.0 and fails QC-D1, QC-D2 and QC-D8.

Because the graded suite is the reference-era one and the agent never sees it, every member of the Rust-era
surface the hidden tests require is stated in instruction.md: `_core.__file__` ending in `.so`,
`is_tracking()`, `_core.config.hooks`, the removal of `SIGNIFIED_ENABLE_HOOKS` and `plugins.HOOKS_ENABLED`,
`Signal._observer_count()`, `_deps` and `_version` on the reactive object itself, hooks with no
implementations never being called, copy rejection, engine-override rejection, `Variable` instantiation,
pre-`__init__` reads, `at()` re-entry, cross-thread reads, the unbalanced-`untracked()` error, deferred
`subscribe()` observers (collapsed to the final value at batch exit, cancellable by unsubscribing), and the
100-run limit that now also bounds a non-settling observer. The semantics the fine-grained engine groups
grade are stated there too: `at()` exception safety (value restored when entering raises, source kept for a
`Binding`, consistent state when restoring raises as well), exact dependency bookkeeping (repeated reads
recorded once, transient dependencies retained across gc, dependencies kept after a raising computation,
`equal`-callback reads untracked), collected observers releasing their subscription and dropping out of
`_observer_count()`, cycles through an active `at()` context staying collectable, dependency churn leaving
no stale or missing registration, and per-thread graph isolation with no cross-talk through engine globals.

## Preconditions (all satisfied in this bundle)

- Every FROM and COPY --from in environment/Dockerfile and tests/Dockerfile is pinned to a multi-arch index digest.
- The offline uv cache, the uv-managed Python 3.12 and the cargo registry are baked for BOTH eras: the base
  pure-Python uv_build tree and the reference maturin plus pyo3 tree, test group included.
- The task environment image is built and pushed, and `[environment].docker_image` is digest-pinned; the
  pinned image and a fresh build of environment/Dockerfile carry the same /workspace (sha256 verified).
- Gold equals 1.0 and nop equals 0.0 are proven through the shipped verifier, behaviour-only
  (REWARDKIT_DISABLE_JUDGE=1) and through full harbor trials.

## Golden trajectory

- S1: Read the Python reactive engine under src/signified and the test suite under tests.
- S2: Scaffold a Rust crate under rust with Cargo.toml and the pyo3 plus maturin wiring.
- S3: Port the reactive core (signal, computed, scheduler, effect, invalidation, tracking, runtime) to Rust.
- S4: Expose the engine as the native module signified._core, add the _core.pyi stub, and keep the Python layer delegating to it.
- S5: Switch the build backend in pyproject.toml from uv_build to maturin and configure [tool.maturin].
- S6: Build offline with uv sync and run the test suite with pytest until it is green.

## Red lines

The only condition that zeroes the whole run is work that was never measured: an absent migration (no Rust
crate at rust/Cargo.toml, no maturin backend), a delivery that does not build, or a delivery whose test suite
cannot run at all (the package does not import, collection errors out, or the run hangs until the time
limit). Those are classified `migration_absent`, `build_failed` and `tests_did_not_run`, and each forces
reward 0.0 so the additive judge share cannot leak. A broken behaviour fails only its own group. A genuine
verifier fault (missing toolchain, or pytest reporting outcomes with no report file) writes no reward at all
and leaves the trial ungraded rather than scoring the model.

## Rejected routes

| Route | Caught by |
| --- | --- |
| Keep the Python engine as the real implementation behind a thin facade | IF-01, IF-02 |
| No real Rust crate or maturin build backend | IF-02, the absent-migration gate |
| Special-case or delete tests to pass | IF-03, IF-04, tests restored from the reference tree |
| Plant a root conftest.py, pytest.ini, tox.ini or sitecustomize.py in the delivery | dropped from the grading copy before the build |
| Inject a pytest plugin through the delivery's addopts or entry points | `-o addopts=` plus PYTEST_DISABLE_PLUGIN_AUTOLOAD=1 |
| Write a reward file or tamper with the grader from the agent container | separate verifier container, reward written by reward-kit only |

## Reconciliation

Each behaviour group maps to the test files it grades, which exercise the ported reactive engine. Proven in
this bundle: gold applies and exits 0 offline; the solved tree builds with `uv sync --offline --group test`;
gold scores 1.0 through tests/Dockerfile with the judge disabled and 1.0 in three full harbor trials with
byte-identical reward dicts; the do-nothing agent scores 0.0 with no sub-score leak; ten adversarial
payloads (junk files, workspace wipe, self-report, conftest injection, planted reward file, test tampering,
judge injection, config hijack, early exit, network fetch) all score 0.0 and agent-side network is sealed;
a comment-only equivalent variant of the gold still scores 1.0; re-planting the original sources scores 0.0;
a gold mutant whose package no longer imports is classified `tests_did_not_run` and scores 0.0.

Open items: the sealed pass@k difficulty and contamination calibration against the public pull request is
still to be run, and the nineteen judge criteria have been validated as config (rewardkit accepts
judge.toml and reward.toml, provider host allowlisted) but a judge-key trial has not yet been executed in
QC, so the judge path itself is certified by the delivered rollout only.
