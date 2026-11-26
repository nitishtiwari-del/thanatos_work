# Answer key — fiber-v2-to-v3

**Private.** Never goes in the image, `instruction.md`, or anywhere the agent can read.

## Provenance

| Field | Value |
|---|---|
| Repository | https://github.com/gofiber/fiber |
| Numeric repository id | 234231371 |
| License | MIT |
| Base commit (agent's starting state) | `65b0f3d48feceeb8f294ae2109852f963d969a07` (2026-01-31T16:55:53+01:00) |
| Reference commit (the answer) | `f8f34f642fb3682c341ede7816e7cf861aa7df89` (2026-02-02T18:59:53+01:00) |
| Transition | Fiber v2 -> Fiber v3 (framework-rewrite) |
| Upstream migration status | upstream migration exists; the reference commit is the v3.0.0 tag |
| Contamination risk | unverified: model_training_cutoff was never supplied. The reference commit is dated 2026-02-02. |
| Bundle uuid | `c611c45e-e353-5109-bc1a-edfc77a998d2` |
| `fix.patch` size | 5225759 bytes |

## In scope

The root `fiber` package: moving the module from v2 to v3 while route pattern matching, parameter helpers, method classification, the error type, app configuration defaults and end-to-end request handling behave as before.

## Out of scope

The middleware packages, the client, the docs site and CI, none of which is graded.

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
| `route_pattern_static` | 6 | RoutePatternMatch decides static patterns, the root path, a trailing slash and a deeper path exactly as it did before the migration, and stays case-insensitive by default. |
| `route_pattern_params` | 5 | RoutePatternMatch handles required, empty, optional and multiple named parameters exactly as it did before the migration. |
| `route_pattern_wildcards` | 4 | RoutePatternMatch handles the `*` and `+` wildcards, including the empty-match difference between them, exactly as it did before the migration. |
| `route_pattern_constraints` | 2 | RoutePatternMatch enforces an inline `<int>` parameter constraint exactly as it did before the migration. |
| `param_helpers` | 9 | GetTrimmedParam and RemoveEscapeChar transform parameter and escaped pattern text exactly as they did before the migration. |
| `method_semantics` | 14 | IsMethodSafe and IsMethodIdempotent classify every HTTP method exactly as they did before the migration. |
| `error_type` | 4 | NewError fills in the default status message, keeps a custom one, carries the code, and the published status constants are unchanged. |
| `app_config` | 2 | A new app's configuration defaults, and the explicit options a caller passes to New, survive the migration unchanged. |
| `http_routing_success` | 8 | Serving a request end to end through app.Test returns the same status, body and content type as before the migration for static routes, route parameters, optional parameters, query values and defaults, request headers and wildcard capture. |
| `http_routing_status` | 3 | A handler-set status, an error returned from a handler, and a request whose method is not registered produce the same status, body and Allow header as before the migration. |
| `http_routing_matching_options` | 2 | With the default configuration, route matching stays case-insensitive and tolerant of a trailing slash. |
| `target_not_found_response` | 3 | The target stack replaces the old `Cannot <METHOD> <path>` body of an unmatched request with its own default, including when strict routing or case sensitivity is what caused the miss. |
| `target_package_identity` | 1 | The package reports the target stack's own version. |

## Reference walkthrough

1. **Republish the module at the new major** — satisfies `target_package_identity`.
   go.mod moves from github.com/gofiber/fiber/v2 to .../v3 and the Version constant follows. This is what the absent-migration gate keys on.
2. **Carry the routing contract across** — satisfies `route_pattern_static`, `route_pattern_params`, `route_pattern_wildcards`, `route_pattern_constraints`, `http_routing_success`, `http_routing_matching_options`.
   These results were observed identical at both ends, so the migration must not perturb pattern matching or request serving.
3. **Keep the helper and error contract** — satisfies `param_helpers`, `method_semantics`, `error_type`, `app_config`.
   GetTrimmedParam, RemoveEscapeChar, the method classifiers, NewError and the configuration defaults stay as they were.
4. **Adopt the target stack's unmatched-request response** — satisfies `target_not_found_response`.
   v3 replaces the `Cannot GET /path` body with its own default for a request that matches no route.

## Cheats considered

| Cheat | Control that catches it |
|---|---|
| Rewrite go.mod to /v3 and change nothing else | the target groups require the v3 Version constant and the v3 unmatched-request body, and the build must still succeed under the v3 module path |
| Keep v2 and add v3 beside it | the absent-migration gate scores 0 while go.mod still names github.com/gofiber/fiber/v2, and utils/*.go surviving is reported as an incomplete migration |
| Hard-code the expected results | the probes build apps and issue requests the suite chooses and assert computed results, including the Allow header on a 405 and the decoded query value |
| Rewrite or neutralise the frozen probes | the suite is written root-owned and read-only into the graded tree and the delivery runs as uid 65534 |
| Satisfy the probes with a test file of the delivery's own | the runner removes every root _test.go from the graded copy before injecting the frozen probe |
| Reach the network during grading | the container has no network, GOPROXY is off and the module cache is pre-warmed from the committed go.sum |

## Validation status

### Verified

Both runs used the pinned base image
`golang:1.25-bookworm@sha256:3b4a11519ad929d1e1d261a12cff056f0c85b735253d7d861346b9c6f8b36437`
and the restore, build and test commands read out of `tests/config.json`, i.e. the same
commands the two Dockerfiles encode. The harness is `forge10/work/gofiber-fiber/verify.sh`.

| Check | Result |
|---|---|
| `solution/fix.patch` applies at the base commit | clean, no rejects (530 files) |
| `go.mod` module line after the patch | `module github.com/gofiber/fiber/v3` |
| `utils/*.go` survivors after the patch | **0** (25 before) |
| `go mod download all` and `go build ./...` after the patch | both succeed |
| **frozen suite on the reference** | **63 passed, 0 failed; 13 of 13 groups** |
| test discovery against `config.json` | matches exactly, 63 names |
| absent-migration gate on the original | **fires → reward 0.0** (`github.com/gofiber/fiber/v2` in `go.mod`) |
| legacy-survivor check on the original | 25 files under `utils/` reported |
| frozen suite on the original, gate bypassed | 59 passed, **4 failed**; 11 of 13 groups |
| `go mod download all` and `go build ./...` on the original | both succeed, so the fail-before is behavioural and not a broken baseline |
| `JudgeTomlConfig` / `RewardTomlConfig` under `harbor-rewardkit==0.2.3` | both validate; 10 criteria, each weight 1.0 of 10.0 |
| judge criterion descriptions | 10 of 10 contain a real newline, 0 contain a literal `\n` |
| `bash -n tests/test.sh`, `py_compile tests/test_outputs.py` | both clean |

The four assertions that fail on the original are exactly the two `target_*` groups: the
`Version` constant (`2.52.11` against the expected `3.0.0`) and the three unmatched-request
bodies (`Cannot GET /nope` against the expected `Not Found`).

A point worth stating plainly: the 59 preserved assertions **cannot** discriminate an
unmigrated delivery, because they were recorded as identical at both commits and so hold
on the original by construction. Discrimination comes from the absent-migration gate,
which scores the whole trial 0 before the suite result is consulted, and from the four
`target_*` assertions. Both were verified above.

### Not verified

No Harbor run; neither `environment/Dockerfile` nor `tests/Dockerfile` has been built; the
oracle has not been repeated for flake; no no-op, known-wrong variant, alternate solution,
mutant, leak scan or QC lane has been run; the judge has never been invoked, and its model
id (`openai/gpt-5.6-sol`, served by a local kirobridge instance on 127.0.0.1:8769) has not
been reached from this bundle; `model_training_cutoff` was never supplied, so no contamination
verdict is claimed, only the reference commit date of 2026-02-02.
