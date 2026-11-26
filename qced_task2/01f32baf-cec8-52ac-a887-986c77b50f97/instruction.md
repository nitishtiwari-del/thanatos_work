# Migrate React Router from v6 to v7

`/workspace` holds the React Router monorepo at its v6 release, where `packages/react-router` is published at 6.x. Migrate it to v7, the framework-merged major.

## What is graded

An independent, immutable fixture set calls the published package's declared entry point and exercises its path layer: matching a route tree, how competing routes rank against each other, normalisation of the incoming location, pattern matching, path generation, parsing and construction of locations, relative resolution, and the export surface the target major is expected to present.

Work out the expectations from the repository and from the release you are migrating to. This instruction does not enumerate them. Most of the path layer's observable behaviour is carried across the major boundary unchanged, so keeping it intact is part of the task and not a sign that you have done nothing; inventing a behaviour change that the target release did not make is graded as a regression. What the target major does change is the published surface: the package absorbs what the source major split across sibling packages, and withdraws helpers the target release no longer ships. Deciding which observables to carry across and which to change is part of the task.

## How grading finds your package

Grading reads every `package.json` at the workspace root and under `packages/`, and takes the one whose `name` is exactly `react-router`. It loads the entry that manifest declares in `main` or `module`, falling back to conventional `dist/` locations, and calls the path functions on whatever that entry exports. You are free to arrange the source tree as you see fit.

## What must be gone

- the 6.x version in `packages/react-router/package.json`; the manifest must declare the 7.x version it is being migrated to.
- the sibling packages whose contents the published package absorbs: `packages/router`, `packages/react-router-native` and `packages/react-router-dom-v5-compat` must no longer ship a manifest.

## What may stay

`docs/`, `examples/`, `tutorial/`, `playground/`, `scripts/` and `.github/` may be left as they are. The repository's own test suite is not used for grading.

## Dependencies and environment

The environment is **offline**. Node 20, npm and pnpm via corepack are installed and the committed lockfile's dependencies are pre-cached, so `pnpm install --offline` works. Do not add a dependency absent from that lockfile: it cannot be fetched, and grading will fail to restore.

## Constraints

1. Do not modify anything under `packages/*/__tests__/` or `integration/`.
2. Do not add a dependency that is absent from the committed lockfile.
3. Do not satisfy the new packaging by re-exporting the v6 build unchanged.
4. Do not special-case the particular route trees or paths the grader uses, and do not attempt to influence its report.

## Scoring

Reward blends an independent frozen behaviour suite with an LLM judge's review of your final code and your work process. The behaviour suite is scored by group, and every assertion in a group must pass for that group to count. Tests you write do not affect the score; the repository's own tests remain available for your development.

An unchanged `"version": "6.` or an empty implementation scores zero as an absent migration. A missing dependency cache, an unsupported layout, a relocated published interface or an infrastructure failure is a verifier error (ungraded) rather than a score.
