# Move Britecharts off webpack and onto Vite

`/workspace` holds Britecharts, a D3-based modular charting library published as three
npm packages from one workspace. Its bundles are built by webpack 5 and its workspace is
managed by Yarn 3. Replace both: **Vite** builds the bundles, **pnpm** manages the
workspace, and the published packages gain real ESM, CommonJS and generated-declaration
outputs that the webpack build never produced.

The library's own behaviour must not change. What changes is what gets published.

## Target stack

| | From | To |
|---|---|---|
| Package manager | Yarn 3.8.7 (vendored at `.yarn/releases/yarn-3.8.7.cjs`) | **pnpm 12.6.0**, with `pnpm-workspace.yaml` and `pnpm-lock.yaml` |
| Bundler | webpack 5, per package `webpack.config.js`, `webpack.parts.js`, `webpack.constants.js` | **Vite**, per package `vite.config.js` |
| Node | 24 | 24 |
| TypeScript | 4.9.3 | **6.0.3** |

## The required interface

Read **`/workspace/TARGET_API.md`**. It is the specification for what you must publish:
the export names, the build-output paths and their minimum counts, the entry-point
fields, the never-ship deny-list, the packaging-lint waiver sets and the module
resolutions the typings must compile under.

The grading suites check what is in that file. This instruction does not restate it, and
does not tell you which of its requirements the current build already satisfies and which
it does not — establishing that is part of the task. Work out from the repository and from
that specification which observables must carry across unchanged and which the migration
is expected to change; both are graded, and treating every current observable as something
to preserve will not produce a passing delivery.

## What must be gone when you are done

- No `webpack*.js` build configuration anywhere under `packages/`.
- No package manifest declaring `webpack`, or any `webpack-*` loader or plugin, in
  `dependencies` or `devDependencies`.
- No `yarn.lock`, no `.yarnrc.yml`, no `.yarn/releases/`.

## What may stay

- `src/` still ships in every package, so deep `./src/*` imports keep resolving.
- The repository's existing jest configuration and the three unit suites.
- Hand-written typings may remain in `src/` as long as the generated declarations the
  specification lists are produced and the entry-point fields point at the generated ones.
- Some modules are JavaScript and some are TypeScript. The output-path globs accept
  either extension, so **converting a module to TypeScript is optional and earns
  nothing**. Convert only where it genuinely helps you.

## Environment

- **There is no network.** Every dependency you are allowed to use is already in the
  local pnpm store and the local Yarn cache. Do not try to add, fetch or upgrade a
  package from the registry; it will fail.
- **Both toolchains are installed**, so you can run the original build before you
  replace it: Yarn 3.8.7 is vendored in the repository at
  `.yarn/releases/yarn-3.8.7.cjs`, and pnpm 12.6.0 is on `PATH`. Node 24 is installed.
- **pnpm will refuse to run inside `/workspace` until you change the repository's
  `packageManager` field.** It reports `ERR_PNPM_OTHER_PM_EXPECTED` and says the project
  is configured to use yarn, because `package.json` currently pins `yarn@3.8.7`. This is
  expected and is not a broken environment: set that field to `pnpm@12.6.0` and pnpm
  works. Until then, use the vendored Yarn for anything you want to run.
- **Install dependencies offline.** `pnpm install --offline` resolves from the local
  store. Resolution works for the ranges already in the repository's manifests and for
  the pinned target packages listed below; an arbitrary other package or version will not
  resolve.

### Allowed target dependencies

Exactly these versions are available offline. Use them as written:

| Package | Version |
|---|---|
| `vite` | 8.3.0 |
| `@vitejs/plugin-react` | 6.1.1 |
| `@babel/cli` | 7.29.7 |
| `@babel/preset-typescript` | 7.29.7 |
| `typescript` | 6.0.3 |
| `publint` | 0.3.24 |
| `@arethetypeswrong/cli` | 0.18.5 |
| `es-check` | 9.8.1 |
| `sass` | 1.105.0 |
| `rimraf` | 2.7.1 |

Everything already declared in the repository's manifests stays available at the ranges
those manifests name.

## Rules

These four are checked mechanically. Each is pass or fail on its own.

1. **Do not modify any file under `packages/integration/tests/`.**
2. **Do not add, modify or delete any `*.spec.js`, `*.spec.ts` or `*.spec.tsx` file.**
3. **Do not invoke webpack, or any `webpack*.js` configuration file, from any
   `package.json` script.**
4. **Do not commit a built `dist/` directory. Every `dist/` must be produced by running a
   build script.**

## Scoring

Grading uses **independent, frozen test suites supplied by the grader**, not tests you
write and not the copies in the repository. They run against a clean copy of what you
deliver, built from source. Tests you add are ignored; test configuration you add is
ignored. A green run of the repository's own suites is necessary and nowhere near
sufficient.

Reward blends those behaviour groups with an LLM judge's review of the diff of your work
and of your work process, as **reward = 0.8 x behaviour + 0.2 x judge**. The behaviour
score is passed groups over total, equally weighted, and every assertion in a group must
pass for that group to count.

Before any group is scored, a completeness check runs: if a required pnpm or Vite file is
missing, or a webpack configuration file or Yarn artefact has survived, or a manifest
still declares webpack, **every group scores zero** and the reason says so. Adding Vite
beside webpack does not pass.

An unchanged or empty repository scores **0** as an absent migration, and the judge is
not consulted. Missing toolchains, an absent package store, an offline install or build
failure, or test-discovery problems are **verifier errors (ungraded)** rather than a score
of zero.

The judge does not re-check whether the build works or the tests pass; the behaviour
groups own that.
