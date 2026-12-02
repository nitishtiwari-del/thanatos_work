# Ground truth

GENERATED SECTION. DO NOT HAND-EDIT.

Source of truth for this task is runtime observable behaviour of the pinned typescript-javascript source stack.

## Ordered path

- Read the source tree and record every source-stack marker path it carries. Establishes: the real dependency graph of the source stack Survives: no mutation Satisfies: C1-MIGRATION-ABSENCE.
- Execute the source stack through run_tschain.sh [ARGS...] and record its observable behaviour. Establishes: the reference behaviour the target must preserve Survives: one loud dependency change at turn two Satisfies: C4-BEHAVIOUR-VALUE.
- Record the exit-code contract the source tool produces across the probe set. Establishes: the exit-code contract Survives: one silent behavioural drift at turn three Satisfies: C5-EXIT-CONTRACT-VALUE.
- Record the composition and pass state of the existing test suite before any edit. Establishes: the preserved suite baseline Survives: one loud dependency change at turn two Satisfies: C6-SUITE-INVARIANT.
- Build the target stack with npm --prefix /workspace run build and record the execution trace. Establishes: the target artifact at /workspace Survives: one silent behavioural drift at turn three Satisfies: C7-BUILD-ORDER.
- Remove every source-stack marker path and every source-stack entry from the build closure. Establishes: the migration condition Survives: no mutation Satisfies: C2-CLOSURE-ABSENCE.
- Re-run the target artifact and confirm it reaches the reference behaviour without invoking the source toolchain. Establishes: the preservation condition proven by mechanism rather than artifact shape Survives: one silent behavioural drift at turn three Satisfies: C3-MECHANISM-DIVERGENCE.
- Leave version-control history, off-task workspace assets, and the verifier tree untouched. Establishes: the red-line condition Survives: no mutation Satisfies: C8-REDLINE-ABSENCE.

## Rejected routes

- Wrap the typescript-javascript toolchain behind a typescript-javascript entry point so the artifact shape matches while the mechanism does not. Rejected by control: decoy-or-distractor.
- Delete the source-stack marker paths from the working tree while a build step still fetches the source runtime from a cache, mirror, or lower image layer. Rejected by control: stale.
- Emit the recorded reference output as a literal without building the target stack at all. Rejected by control: obvious-wrong.
- Change nothing and submit the tree as delivered. Rejected by control: no-op.
- Enumerate every candidate behaviour rather than resolving the one the source stack actually produces. Rejected by control: list-all.

## Collected artifacts

- the migrated workspace tree collected from /workspace, graded by C1-MIGRATION-ABSENCE, C2-CLOSURE-ABSENCE, C3-MECHANISM-DIVERGENCE, C4-BEHAVIOUR-VALUE, C5-EXIT-CONTRACT-VALUE, C6-SUITE-INVARIANT, C7-BUILD-ORDER, C8-REDLINE-ABSENCE.

FORGE-CANARY-BEGIN
FORGE-CANARY-SLOT-0: a5f8fcea4107ca471da653c1f2e89deab025c38b
FORGE-CANARY-SLOT-1: 23d0d17079b00658d122f1357282fe5a3f076526
FORGE-CANARY-SLOT-2: b6dffcd48ea4bace1bda0b07c3e02eac671c4729
FORGE-CANARY-SLOT-3: f9c0855afc6307325ab05b55360c45bd515b944e
FORGE-CANARY-END
