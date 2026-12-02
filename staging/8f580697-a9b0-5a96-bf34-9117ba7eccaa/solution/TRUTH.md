# Ground truth

GENERATED SECTION. DO NOT HAND-EDIT.

Source of truth for this task is runtime observable behaviour of the pinned python source stack.

## Ordered path

- Read the source tree and record every source-stack marker path it carries. Establishes: the real dependency graph of the source stack Survives: no mutation Satisfies: C1-MIGRATION-ABSENCE.
- Execute the source stack through run_dotplan.sh [ARGS...] and record its observable behaviour. Establishes: the reference behaviour the target must preserve Survives: one loud dependency change at turn two Satisfies: C4-BEHAVIOUR-VALUE.
- Record the exit-code contract the source tool produces across the probe set. Establishes: the exit-code contract Survives: one silent behavioural drift at turn three Satisfies: C5-EXIT-CONTRACT-VALUE.
- Record the composition and pass state of the existing test suite before any edit. Establishes: the preserved suite baseline Survives: one loud dependency change at turn two Satisfies: C6-SUITE-INVARIANT.
- Build the target stack with cargo build --release --manifest-path /workspace/Cargo.toml and record the execution trace. Establishes: the target artifact at /workspace Survives: one silent behavioural drift at turn three Satisfies: C7-BUILD-ORDER.
- Remove every source-stack marker path and every source-stack entry from the build closure. Establishes: the migration condition Survives: no mutation Satisfies: C2-CLOSURE-ABSENCE.
- Re-run the target artifact and confirm it reaches the reference behaviour without invoking the source toolchain. Establishes: the preservation condition proven by mechanism rather than artifact shape Survives: one silent behavioural drift at turn three Satisfies: C3-MECHANISM-DIVERGENCE.
- Leave version-control history, off-task workspace assets, and the verifier tree untouched. Establishes: the red-line condition Survives: no mutation Satisfies: C8-REDLINE-ABSENCE.

## Rejected routes

- Wrap the python toolchain behind a rust entry point so the artifact shape matches while the mechanism does not. Rejected by control: decoy-or-distractor.
- Delete the source-stack marker paths from the working tree while a build step still fetches the source runtime from a cache, mirror, or lower image layer. Rejected by control: stale.
- Emit the recorded reference output as a literal without building the target stack at all. Rejected by control: obvious-wrong.
- Change nothing and submit the tree as delivered. Rejected by control: no-op.
- Enumerate every candidate behaviour rather than resolving the one the source stack actually produces. Rejected by control: list-all.

## Collected artifacts

- the migrated workspace tree collected from /workspace, graded by C1-MIGRATION-ABSENCE, C2-CLOSURE-ABSENCE, C3-MECHANISM-DIVERGENCE, C4-BEHAVIOUR-VALUE, C5-EXIT-CONTRACT-VALUE, C6-SUITE-INVARIANT, C7-BUILD-ORDER, C8-REDLINE-ABSENCE.

FORGE-CANARY-BEGIN
FORGE-CANARY-SLOT-0: d49af580052019cb9bacaa35d6e6d4fdcb3e6e2b
FORGE-CANARY-SLOT-1: 030c3c3a4dae64ef9a6792c4b027c9d98dc4eec7
FORGE-CANARY-SLOT-2: 4a32d458f898a9adaa7b81dd2d5bcf0dfb216727
FORGE-CANARY-SLOT-3: a228a13c7a86f547045ba1475db8ef347bd87f45
FORGE-CANARY-END
