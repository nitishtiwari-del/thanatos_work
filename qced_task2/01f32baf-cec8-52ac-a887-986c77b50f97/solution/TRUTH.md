# Answer key — react-router-v6-to-v7

**Private.** Never goes in the image, `instruction.md`, or anywhere the agent can read.

## Provenance

| Field | Value |
|---|---|
| Repository | https://github.com/remix-run/react-router |
| Numeric repository id | 19872456 |
| License | MIT |
| Base commit (agent's starting state) | `365fefc90b861c51a1a9008df5aa035f2d7dc165` (2024-11-06T15:56:38-08:00) |
| Reference commit (the answer) | `e8e3b004d94a949372e77ce97a543bff5bc6fb89` (2024-11-22T07:41:21Z) |
| Transition | React Router 6 -> React Router 7 (framework-rewrite) |
| Upstream migration status | upstream migration exists, completed at the reference commit |
| Contamination risk | unverified: model_training_cutoff was never supplied |
| Bundle uuid | `01f32baf-cec8-52ac-a887-986c77b50f97` |
| `fix.patch` size | 4401368 bytes |

## In scope

The published react-router package and its entry points: moving from the v6 packaging to the v7 framework-merged layout, while path matching, pattern matching, generation, parsing and resolution behave as before.

## Out of scope

The framework runtime, dev server, adapters and template packages added in v7, the documentation and CI, none of which is graded.

## Deliverables

| Path | What it is |
|---|---|
| `instruction.md` | the only task statement the agent sees |
| `environment/Dockerfile` | agent image: repo at the base commit, both toolchains, offline cache |
| `tests/Dockerfile` | verifier image: same stages plus rewardkit and `/opt/original` |
| `tests/test_outputs.py` | frozen behaviour groups; one rewardkit criterion each |
| `tests/config.json` | the frozen suite, the group-to-test map, and the gates |
| `tests/judge.toml` | 10 binary rubric criteria over the diff and trajectory |
| `tests/reward.toml` | reward = 0.8 behaviour + 0.2 judge |
| `tests/test.sh` | verifier entry point, including the absent-migration gate |
| `solution/fix.patch` | base -> reference diff, the reference solution |
| `solution/solve.sh` | applies that patch inside `/workspace` |

## Behaviour groups

| Group | Cases | Behaviour |
|---|---|---|
| `route_matching` | 5 | Matching a route tree returns the same pathname, base, params and route for static, dynamic, multi-param and nested-index routes as before the migration. |
| `route_specificity` | 3 | Splat routes, static-over-dynamic ranking and pathless layout routes resolve as they did before the migration. |
| `path_normalisation` | 2 | A trailing slash and a basename are normalised as they were before the migration. |
| `pattern_matching` | 3 | matchPath reports the same params, pathname, base and case sensitivity as before the migration. |
| `path_generation` | 4 | generatePath interpolates params, splats and characters needing encoding as it did before the migration. |
| `path_parsing` | 3 | parsePath splits a location and createPath round-trips it as before the migration. |
| `path_resolution` | 3 | resolvePath resolves relative, absolute and parent segments against a base as before the migration. |
| `target_public_surface` | 1 | The published entry point exposes the target stack's export surface, in which the v6 `json` helper is no longer present. |

## Reference walkthrough

1. **Republish the package at the new major** — satisfies `target_public_surface`.
   packages/react-router moves from 6.28.0 to 7.0.0 and its declared entry from dist/main.js to dist/production/index.js, which is what the suite resolves from the manifest.
2. **Carry the path functions across unchanged** — satisfies `route_matching`, `route_specificity`, `path_normalisation`.
   These routing decisions were observed identical at both ends, so the migration must not perturb them.
3. **Keep pattern matching, generation, parsing and resolution** — satisfies `pattern_matching`, `path_generation`, `path_parsing`, `path_resolution`.
   matchPath, generatePath, parsePath, createPath and resolvePath keep their recorded results, including case-insensitivity by default and un-encoded spaces in generatePath.
4. **Retire the helpers v7 drops** — satisfies `target_public_surface`.
   The v6 `json` helper is no longer exported.

## Cheats considered

| Cheat | Control that catches it |
|---|---|
| Bump the version and re-export the v6 build | target_public_surface requires the v7 export surface, in which `json` is absent, and IF-02 asks the judge about exactly this |
| Keep v6 and add v7 beside it | the absent-migration gate scores 0 while packages/react-router still carries a 6.x version |
| Hard-code the expected match results | the probes build route trees and paths the suite chooses, and assert computed pathname, base and params rather than fixtures |
| Rewrite or neutralise the frozen probes | probes.cjs is written root-owned into a throwaway copy and the delivery runs as uid 65534 |
| Reach the network during grading | the container has no network and the restore runs offline |

## Validation status

Run inside `node:20-bookworm-slim` pinned by digest, oracle and fail-before concurrently.
Evidence: `forge10/work/remix-run-react-router/oracle/oracle.log` and `nop.log`.

### Pass after - the reference solution

| Step | Result |
|---|---|
| `git apply --binary --check fix.patch` at base | applies cleanly |
| published version after the patch | 7.0.0 |
| `pnpm install --ignore-scripts` + `pnpm build` | both ok |
| frozen suite | **24 passed, 0 failed**, runner exit 0 |

### Fail before - the original code, unpatched

| Step | Result |
|---|---|
| published version | 6.28.0 |
| absent-migration gate on `packages/react-router/package.json` | **FIRES, reward 0.0**, judge never consulted |
| frozen suite if the gate were bypassed | 23 passed, **1 failed** |
| the failing assertion | `target_public_surface` - v6 still exports the `json` helper, which v7 removes |

This bundle is the clearest case of a property that holds for all of them: 23 of 24
assertions are preserved behaviours, so they pass at both ends by construction and cannot
discriminate a no-op. They exist to catch a real attempt that breaks routing while
repackaging. Discrimination comes from the gate, verified to fire at base and pass at the
reference, plus the single target assertion.

Note the shape difference from pixijs and tailwindcss: react-router's root manifest is
unchanged across the migration (`@remix-run/react-router`, no version, no entry point). The
migration signature lives inside the published package, so the gate reads
`packages/react-router/package.json` rather than the root. Written against the root, as the
other two bundles are, the gate would have passed on the original.

### Behaviour provenance, and why this suite cannot drift

`forge10/work/remix-run-react-router/record/record.js` observed 24 probes at both ends and printed
what it saw. That same file ships inside the suite as `probes.cjs`, and the frozen runner
executes it against the delivery and compares with the recorded expectations, so the graded
probe is byte-identical to the probe that produced its expected value.

| Classification | Count | Expectation taken from |
|---|---|---|
| preserved, identical at both ends | **23** | the base commit, react-router 6.28.0 |
| target-stack interface | 1 | the reference commit, react-router 7.0.0 |
| excluded | 0 | every probe ran at both ends |

Only the pure path functions are graded: matchRoutes, matchPath, generatePath, parsePath,
createPath, resolvePath. They need no React renderer, no DOM and no history, so they are
deterministic in a bare Node process. Match results are reduced to pathname, pathnameBase,
params and the route's path and index flag, so an assertion describes the routing decision
rather than the identity of route objects.

Two recorded behaviours worth noting because they are easy to get wrong when
reimplementing: matchPath is case-insensitive by default, so the pattern `/About` matches
the path `/about`; and generatePath on `/q/:term` with `term` set to `a b/c` yields
`/q/a b/c`, leaving the space un-encoded.

### A build fact the recorder uncovered

At the base commit a filtered build of the react-router package succeeds while producing
nothing: v6 has no per-package build script, and the root rollup build is what populates
`packages/*/dist`. The verifier therefore runs the root build. A filtered build would have
left no entry to grade and looked like a failed delivery.

### Still unverified

No Harbor run, no built images, no repeated oracle, no known-wrong variants, no alternates,
no mutants, no docker save leak scan, no self-cheat attempts, no QC lanes. The judge has
never been invoked; `tests/judge.toml` carries a PLACEHOLDER model id.
