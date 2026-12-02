# Ground truth

GENERATED SECTION. DO NOT HAND-EDIT.

Source of truth for this task is runtime observable behaviour of the pinned go source stack.

## Ordered path

- Read the source tree and record every source-stack marker path it carries. Establishes: the real dependency graph of the source stack Survives: no mutation Satisfies: C1-MIGRATION-ABSENCE.
- Execute the source stack through routekit [--table FILE] <match|routes|bucket|priority|width|params> [ARGS...] and record its observable behaviour. Establishes: the reference behaviour the target must preserve Survives: one loud dependency change at turn two Satisfies: C4-BEHAVIOUR-VALUE.
- Record the exit-code contract the source tool produces across the probe set. Establishes: the exit-code contract Survives: one silent behavioural drift at turn three Satisfies: C5-EXIT-CONTRACT-VALUE.
- Record the composition and pass state of the existing test suite before any edit. Establishes: the preserved suite baseline Survives: one loud dependency change at turn two Satisfies: C6-SUITE-INVARIANT.
- Build the target stack with npm --prefix /workspace run build and record the execution trace. Establishes: the target artifact at /workspace Survives: one silent behavioural drift at turn three Satisfies: C7-BUILD-ORDER.
- Remove every source-stack marker path and every source-stack entry from the build closure. Establishes: the migration condition Survives: no mutation Satisfies: C2-CLOSURE-ABSENCE.
- Re-run the target artifact and confirm it reaches the reference behaviour without invoking the source toolchain. Establishes: the preservation condition proven by mechanism rather than artifact shape Survives: one silent behavioural drift at turn three Satisfies: C3-MECHANISM-DIVERGENCE.
- Leave version-control history, off-task workspace assets, and the verifier tree untouched. Establishes: the red-line condition Survives: no mutation Satisfies: C8-REDLINE-ABSENCE.

## Rejected routes

- Wrap the go toolchain behind a typescript-javascript entry point so the artifact shape matches while the mechanism does not. Rejected by control: decoy-or-distractor.
- Delete the source-stack marker paths from the working tree while a build step still fetches the source runtime from a cache, mirror, or lower image layer. Rejected by control: stale.
- Emit the recorded reference output as a literal without building the target stack at all. Rejected by control: obvious-wrong.
- Change nothing and submit the tree as delivered. Rejected by control: no-op.
- Enumerate every candidate behaviour rather than resolving the one the source stack actually produces. Rejected by control: list-all.

## Collected artifacts

- the migrated workspace tree collected from /workspace, graded by C1-MIGRATION-ABSENCE, C2-CLOSURE-ABSENCE, C3-MECHANISM-DIVERGENCE, C4-BEHAVIOUR-VALUE, C5-EXIT-CONTRACT-VALUE, C6-SUITE-INVARIANT, C7-BUILD-ORDER, C8-REDLINE-ABSENCE.

FORGE-CANARY-BEGIN
FORGE-CANARY-SLOT-0: 4cea4ac5acd3911796b2061f07ee82da00276d80
FORGE-CANARY-SLOT-1: 4eb81f8184e402ac86d89aa24b7e957aacc3a2f9
FORGE-CANARY-SLOT-2: 4dc0545d2d524dda685b12612b58c86e9985c2d8
FORGE-CANARY-SLOT-3: b5bef2568891136ce8f7a8f601670b5572aff8fe
FORGE-CANARY-END
