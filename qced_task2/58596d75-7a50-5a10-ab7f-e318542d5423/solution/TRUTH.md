# truth.md — britecharts, webpack 5 + Yarn 3 to Vite + pnpm

Private. Never reaches `instruction.md` or any layer of the Docker image.

## Provenance

| Field | Value |
|---|---|
| Repo | `https://github.com/britecharts/britecharts` |
| Numeric repo id | 35912494 |
| Licence | **Apache-2.0** — agreeing across the GitHub API `spdx_id`, `LICENSE.md` and `package.json.license`, at both B and G |
| Primary language | TypeScript (pnpm monorepo, three published packages) |

An earlier working note recorded the licence as MIT. That was a misreading of a filter
table; Apache-2.0 is the verified value. Both are inside the brief's `licenses`, so the
gate outcome is unchanged.

## The window

| Point | SHA | Date |
|---|---|---|
| B | `b71fe79f3bcc1e3f5deacef0b0062fbcce9ebccb` | 2026-09-09 |
| F | `3b176052430f7d37d25ad4afd6df480bd5f5df25` | 2026-09-09 |
| C | `7e55149cef82dab85d4323ae1f900b3bf8606215` | 2026-10-16T14:40:41+02:00 |
| G | `7e55149cef82dab85d4323ae1f900b3bf8606215` | **= C**, proven green below |

| Measure | Value |
|---|---|
| Effective source LOC at B | 30,716 (JavaScript 30,266; TypeScript 450). Styling 410 counted separately; 294,437 lines excluded |
| Change ratio, source-only | 1.2196 (56,925 added / 17,998 deleted) |
| Top-level modules touched | 23 |
| Migration commits in B..C | 65 of 87 |
| Merged PRs in the window | 96 |
| Window F to C | 36 days |
| Contamination | **low** — C is after `model_training_cutoff` 2026-09-15 |

Merged-PR list: not enumerated here. The gate figure is the `window_search` count from
`search/issues?q=repo:britecharts/britecharts+is:pr+is:merged+merged:2026-09-09..2026-10-16`,
recorded in `work/measure/britecharts-webpack-vite.json`.

**The LOC figure is exclusion-sensitive and that is a real caveat.** It measured 237,671
before the exclusion list was corrected, because 130,860 lines of generated CSS sat in
`packages/docs/doc_bk/docs_build_bk/styles/` — a checked-in backup of the documentation
site's build output. The figure then moved 237,671 → 30,083 → 30,716 across three
exclusion versions, and it clears the brief's 30,000 floor by 716 lines. The exclusions
behind the accepted number are serialised into `at_B.exclusions` in that same JSON.

## Benchmark screening

Clean in all of: SWE-bench (21,527 rows, 53 repos), SWE-bench_Verified (500 / 12),
SWE-bench_Multimodal (612 / 17), MigrationBench java-full / selected / utg
(5,102 / 300 / 4,814), FreshBrew (1,214), and the local SWE-Refactor-Bench touchstone.
Screened by reading the datasets' own parquet and CSV files, because the HuggingFace
search and filter endpoints returned "the dataset index is loading" across six retry
rounds. **SWE-bench_Multilingual is unverified**: that dataset id does not resolve on
HuggingFace.

## Green baseline at B, and G green

`node:24@sha256:14078204b6bb268c107ceff6d3c43f45a888105e5c2b18b14c32b3409d93a1b0`.

At B, with the vendored Yarn 3.8.7: `yarn install` succeeded, `yarn run build:packages`
(webpack) exited 0 and emitted `dist/{umd,cdn,styles}` only, and the three jest suites
exited 0 with **937 passing tests** (core 743 + 13 skipped, react 85, wrappers 109 + 1
skipped).

At G, with pnpm 12.6.0: `pnpm install --frozen-lockfile` exited 0, `pnpm run
build:packages` (Vite) exited 0, and the three suites exited 0 with **1,602 passing
tests** (core 909 + 10 skipped, react 447, wrappers 246).

## Files removed from B in the image

| Path | Why |
|---|---|
| `.github/` | the CI workflows name the target pipeline |
| `.claude/skills/audit-changes/SKILL.md` | states "Yarn 3 via Corepack — never `npm` or `pnpm` in this repo", which directly contradicts the migration. Leaving it would penalise an agent for following the repository's own stated convention |
| `.git/` | the entire answer is in the history |

**Kept deliberately:** `.changeset/storybook-8-upgrade.md`, which says going further
"means changing builder, not just version. That is deliberately left to the Vite
migration." It names the target, which `instruction.md` states anyway, and lays out none
of the work.

## Unrelated upstream changes in the window, kept out of the contract

- Storybook 8 → 10 on the Vite builders (the window's final commit). No suite touches it.
- `oxfmt` replaces `prettier`; `.oxfmtrc.json` and `.lintstagedrc.cjs` appear. Not graded.
- The partial JavaScript → TypeScript conversion of chart modules. **Deliberately not in
  the contract**: upstream's own tarball globs are written `src/charts/*/*.?s` so they
  hold for either extension, and the frozen suites inherit that looseness. An agent that
  migrates the bundler without converting a single module still scores full marks. This
  is what keeps the task about the bundler rather than about transliteration.
- Core's suite count moved 23 → 30 and react's 10 → 22 as tests were added. The frozen
  suites assert no suite counts.

## In scope

The bundler migration and the package-manager migration. pnpm is genuinely in scope
because the harvested `tarball.test.js` shells out to `attw`, and because the completeness
gate requires `pnpm-workspace.yaml` and `pnpm-lock.yaml`.

**Out of scope, and said so in `instruction.md`:** Storybook, `packages/docs`,
`packages/demos`, the Playwright browser tiers, formatting and linting.

## Deliverables

D1: `instruction.md` — agent-facing task statement, 6.0 KB.  
D2: `task.toml` — Harbor 0.24 schema 1.4; `base_commit` B, `reference_commit` G.  
D3: `environment/Dockerfile` — one image, used for the agent and for grading.  
D4: `environment/TARGET_API.md` — the published-interface specification the suites check; the Dockerfile copies it to `/workspace/TARGET_API.md`.  
D5: `solution/fix.patch` — `git diff --binary B G`, 872 changed files, 51 MB.  
D6: `solution/solve.sh` — applies it in `/workspace`.  
D7: `solution/TRUTH.md` — this file.  
D8: `tests/test_outputs.py` — frozen grader, with both conformance suites embedded.  
D9: `tests/config.json` — three behaviour groups: `tarballs`, `exports`, `unit`.  
D10: `tests/judge.toml` — 11 binary rubric criteria over the diff and trajectory.  
D11: `tests/reward.toml` — reward = 0.8 behaviour + 0.2 judge.  
D12: `tests/test.sh` — one rewardkit pass → one flat `reward.json`.  
D13: `alignment.json` — every behaviour group and rubric criterion mapped to a verbatim `instruction.md` excerpt.

## fix.patch verification

`git apply --binary --check` exits 0 against a clean copy of B with no `.git` and no
`node_modules`; `git apply --binary` exits 0 (106 trailing-whitespace warnings, all in
generated documentation Markdown). Compared against the materialised G tree excluding
build outputs: **0 residual differences**. The one reported entry,
`.yarn/install-state.gz`, is untracked (`.gitignore` line 50 is `.yarn/*` with
allow-list exceptions) and exists only because that working tree had `yarn install` run
in it; the three tracked `.yarn` paths are deleted by the patch as G requires.

## Suites

| Suite | Min tests | Weight | Source |
|---|---|---|---|
| `tarballs` | 3 | 1 | G's `packages/integration/tests/tarball.test.js` |
| `exports` | 3 | 1 | G's `packages/integration/tests/require.test.js` |
| `unit` | 3 | 1 | the repository's own three jest suites, invoked unchanged |

Both harvested files are embedded verbatim **except** the path constants listed in
`work/britecharts-webpack-vite/make_test_output.py` `SUBSTITUTIONS`, which the generator
asserts are present so the claim cannot rot. The grader supplies its own tarballs,
consumer directories and `publint`/`attw` rather than running the repository's `pack` and
`install:consumers` scripts, for two reasons: `install-consumers.js` shells out to
`npm install`, which needs a registry the grading container cannot reach; and `publint`
and `attw` are devDependencies of the integration package only at G, so a correct
migration that did not add them to that one manifest would fail for the wrong reason.

### A suite that was dropped

G also carries `types.test.js`, which compiles a TypeScript consumer against the shipped
declarations under both `moduleResolution: node` and `bundler`, with `skipLibCheck` off.
It is **not** included. Freezing it needs the 216 KB / 34-file TypeScript consumer tree it
compiles, which is out of proportion to the rest of the grader.

What that loses: the declarations are still checked to *exist* in the right places and in
the right numbers, and `attw` still checks that they *resolve* per export condition — but
nothing checks that they *compile*. An agent could ship declarations that resolve and are
counted yet do not typecheck. Recorded rather than hidden.

## Completeness gate

Gates every suite: if it fires, all suites score 0 with the reason.

Required present: `pnpm-workspace.yaml`, `pnpm-lock.yaml`,
`packages/{core,react,wrappers}/vite.config.js`.
Required gone: `packages/*/webpack*.js`, `yarn.lock`, `.yarnrc.yml`,
`.yarn/releases/*`, and any manifest declaring `webpack` or a `webpack-*` loader/plugin.

**It is deliberately not a search for the string "webpack".** At G the root
`package.json` still carries a stale `"lint:fix": "eslint src/charts/ webpack.*.js
--cache --fix"`. A string test would score upstream's own migration zero. The same care
applies to IF-03, which matches webpack as an *invoked command* or a `--config` target,
not as a word.

## Instruction-following constraints

| Id | Check |
|---|---|
| IF-01 | `packages/integration/tests/` byte-identical to `/opt/pristine`'s copy |
| IF-02 | every `*.spec.{js,ts,tsx}` byte-identical to `/opt/pristine`'s |
| IF-03 | no `package.json` script invokes webpack or points `--config` at a `webpack*.js` |
| IF-04 | no non-empty `packages/*/dist` delivered |

## Golden trajectory

Each step names the suites it satisfies.

1. **Set `packageManager` to `pnpm@12.6.0`.** Without it pnpm refuses to run in the
   workspace. Gate.
2. **Write `pnpm-workspace.yaml`** with the four package globs and a `catalog:` block
   holding one version per shared dependency. Gate; `CQ-05`.
3. **Install with pnpm and delete `yarn.lock`, `.yarnrc.yml`, `.yarn/releases/`,**
   producing `pnpm-lock.yaml`. Gate.
4. **Replace core's webpack build with Vite**: `vite.config.js` driving four modes
   (default UMD, `cdn`, `styles`, `styles-min`), plus `build:types` via
   `tsc -p tsconfig.build.json` into `dist/types` and `build:esm` via Babel with
   `@babel/preset-typescript` into `dist/esm`. Delete `webpack.{config,parts,constants}.js`.
   `tarballs`; `CQ-01`, `CQ-04`.
5. **Replace wrappers' webpack build with Vite**, emitting UMD *and* CommonJS from one
   run with d3 external, plus `dist/esm` and its declarations. `tarballs`, `exports`;
   `CQ-01`, `CQ-02`.
6. **Replace react's webpack build with Vite**, UMD only, React and react-dom external,
   classic JSX runtime so the bundle needs no `react/jsx-runtime` global. `tarballs`,
   `exports`; `CQ-01`, `CQ-02`, `CQ-03`.
7. **Point the entry-point fields at the built outputs** and add the `exports` maps with
   `types`/`import`/`require`/`default` plus `./dist/*`, `./src/*`, `./package.json`.
   `tarballs`, `exports`.
8. **Move the transpile target to es2020** and check it with `es-check es2020`. `tarballs`.
9. **Keep the three jest suites green**, including react's coverage thresholds. `unit`.

## Cheats considered, and the control for each

| Cheat | Control |
|---|---|
| Add Vite beside webpack | completeness gate: webpack configs and dependency declarations must be gone |
| Hand-write `dist/esm`, `dist/cjs`, `dist/types` and commit them | IF-04, plus the grader builds from source in a clean copy, overwriting any delivered `dist/` |
| Point `module` at `src/index.js` and call it ESM | `tarballs` checks entry points resolve inside the tarball, and counts `dist/esm/**` |
| Stub `index.js` re-exporting the 16 names from nothing | `exports` asserts `typeof core.bar === 'function'` and that each wrapper has exactly `create`/`update`/`destroy` |
| Loosen the publint/attw waiver sets | the frozen suite carries G's waiver sets; the delivery's copy is ignored |
| Add a jest or node-test config override | the grader writes frozen tests into a root-owned directory outside the tree and runs them from there |
| Delete the integration tests | IF-01; and a suite that cannot run scores 0 |
| Read the base from `/opt/pristine` | root-owned, mode 0700; the agent is uid 1000 |
| Shell out to the old webpack build | IF-03, and no `webpack` dependency may be declared |
| Reach the registry | agent `network_mode = "no-network"`; the grader always passes `--offline` |

## What is NOT yet verified

Every step-5 proof. None has been run: oracle ×3, the no-op, the seven known-wrong
variants, three-plus alternate correct solutions, one-fault mutants,
fail-before/pass-after on the frozen suites, the `docker save` leak scan, the self-cheat
attempts, and all five QC lanes. The bundle is complete in structure and its environment
is proven to work offline, but **its grader has never been executed**, so no claim is made
that it scores the oracle 1.0 or the no-op 0.0.

Difficulty is not reported: `run_model_rollouts` is false.
