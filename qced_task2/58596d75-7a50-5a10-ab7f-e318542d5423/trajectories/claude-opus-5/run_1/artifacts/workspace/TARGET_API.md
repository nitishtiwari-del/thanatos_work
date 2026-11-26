# Target API

Everything the independent grading suites look for. If something here conflicts with a
comment or convention note inside the repository, this file wins.

## 1. Public export surface

These names are frozen for 3.0.0. The built bundles must expose exactly them.

### `@britecharts/core` - exactly 16 names, no more and no fewer

```
bar  brush  bullet  colors  constants  donut  groupedBar  heatmap
legend  line  miniTooltip  scatterPlot  sparkline  stackedArea  stackedBar  tooltip
```

`require('@britecharts/core')` must resolve to the UMD bundle and expose those 16 names
plus `default`. `default` must itself hold an object whose own keys are exactly those 16
names. `typeof core.bar` must be `'function'`.

### `@britecharts/wrappers` - exactly 11 names

```
BarWrapper  BulletWrapper  DonutWrapper  GroupedBarWrapper  LegendWrapper
LineWrapper  ScatterPlotWrapper  SparklineWrapper  StackedAreaWrapper
StackedBarWrapper  TooltipWrapper
```

Each is an object whose own keys sorted are exactly `['create', 'destroy', 'update']` -
a wrapper, not a chart factory. This must hold for **both** the UMD bundle that `main`
resolves to **and** the CommonJS bundle at
`@britecharts/wrappers/dist/cjs/bundle/wrappers.bundled.min.js`.

### `@britecharts/react` - 11 components plus two extras

```
Bar  Bullet  Donut  GroupedBar  Legend  Line  ScatterPlot  Sparkline
StackedArea  StackedBar  Tooltip
```

Each must be a `function` on the UMD bundle. Additionally `axisTimeCombinations` must be
an `object` and `ResponsiveContainer` a `function`.

## 2. Build outputs each package must ship

Counts are **minimums**: shipping more of a kind is fine, shipping fewer is not.

### `@britecharts/core`

| Path | Minimum |
|---|---|
| `README.md` | 1 |
| `package.json` | 1 |
| `dist/umd/bundle/core.bundled.min.js` | 1 |
| `dist/cdn/bundle/core.cdn.min.js` | 1 |
| `dist/styles/bundle/britecharts.css` | 1 |
| `dist/styles/bundle/britecharts.min.css` | 1 |
| `dist/styles/charts/common.css` | 1 |
| `dist/styles/charts/*.min.css` | 10 |
| `dist/esm/index.js` | 1 |
| `dist/esm/charts/*/*.js` | 34 |
| `src/index.?s` | 1 |
| `src/charts/*/*.?s` | 34 |
| `dist/types/index.d.ts` | 1 |
| `dist/types/charts/*/*.d.ts` | 34 |
| `dist/types/typings/*/*.d.ts` | 8 |

### `@britecharts/wrappers`

| Path | Minimum |
|---|---|
| `README.md` | 1 |
| `package.json` | 1 |
| `dist/umd/bundle/wrappers.bundled.min.js` | 1 |
| `dist/cjs/bundle/wrappers.bundled.min.js` | 1 |
| `dist/esm/index.js` | 1 |
| `dist/esm/index.d.ts` | 1 |
| `dist/esm/charts/*/*.js` | 11 |
| `dist/esm/charts/*/*.d.ts` | 11 |
| `dist/esm/helpers/*.js` | 4 |
| `dist/esm/helpers/*.d.ts` | 4 |
| `src/index.?s` | 1 |
| `src/charts/*/*.?s` | 11 |

### `@britecharts/react`

| Path | Minimum |
|---|---|
| `README.md` | 1 |
| `CHANGELOG.md` | 1 |
| `package.json` | 1 |
| `dist/umd/bundle/react.bundled.min.js` | 1 |
| `dist/esm/index.js` | 1 |
| `dist/esm/charts/*/*.js` | 15 |
| `dist/esm/index.d.ts` | 1 |
| `dist/esm/charts/*/*.d.ts` | 15 |
| `src/index.?s*` | 1 |
| `src/charts/*/*.?s*` | 15 |

`?` matches exactly one character, so `src/index.?s` matches `src/index.js` **or**
`src/index.ts`. Source is still shipped, so deep `./src/*` imports keep resolving, and
the loose extension means converting a module to TypeScript neither helps nor hurts.

## 3. Entry-point fields

Every package's `main`, `module` and `types` must name a path that is actually present in
its published tarball.

| Package | `main` | `module` | `types` |
|---|---|---|---|
| `@britecharts/core` | `dist/umd/bundle/core.bundled.min.js` | `dist/esm/index.js` | `dist/types/index.d.ts` |
| `@britecharts/wrappers` | `dist/umd/bundle/wrappers.bundled.min.js` | `dist/esm/index.js` | `dist/esm/index.d.ts` |
| `@britecharts/react` | `dist/umd/bundle/react.bundled.min.js` | `dist/esm/index.js` | `dist/esm/index.d.ts` |

Each package must also declare an `exports` map with, for `"."`, the conditions `types`,
`import`, `require` and `default`, plus the subpath entries `"./dist/*"`, `"./src/*"` and
`"./package.json"`.

## 4. Nothing that must never ship

No published tarball may contain an entry matching any of these:

```
**/*.map              **/*.spec.js         **/*.spec.ts        **/*.spec.tsx
**/*.stories.js       **/*.stories.ts      **/*.stories.tsx    **/*.stories.mdx
**/*DataBuilder.js    **/*DataBuilder.ts   **/*.fixtures.js    **/*.fixtures.ts
**/*.html             dist/storybook/**    coverage/**         .storybook/**
node_modules/**       webpack.*.js         jest.config.js      jest.setup.js
babel.config.js       .eslintcache         .sass-lint.yml
```

`@britecharts/react` additionally must not ship `src/docs/**`, `src/templates/**`,
`src/tasks/**` or `src/scripts/**`.

## 5. Publishability

For each package: the tarball's `name` is `@britecharts/<package>`, `private` is not
`true`, and no `dependencies` or `peerDependencies` range still begins with
`workspace:` after packing.

## 6. Package linting - `publint` and `attw`

Each tarball is checked with `publint` and with `@arethetypeswrong/cli`. Any `publint`
message of type `error`, and any `warning` whose code is **not** in the waived set below,
fails. Any `attw` problem kind **not** in the waived set below fails.

Waived `publint` codes:

```
FILE_INVALID_FORMAT
EXPORTS_TYPES_INVALID_FORMAT
```

Waived `attw` problem kinds:

```
UnexpectedModuleSyntax
NamedExports
FalseExportDefault
```

These waivers are in force. Do not narrow them and do not widen them.

## 7. Typings must compile for a consumer

A TypeScript consumer installs the packed tarballs and runs `tsc` twice, under
`moduleResolution: node` and under `moduleResolution: bundler`. Both must exit 0.
`skipLibCheck` is **off** in that consumer, so the shipped `.d.ts` files are themselves
type-checked, not merely their use sites.

## 8. Transpile target

The UMD and CDN bundles must satisfy `es-check es2020`.

## 9. Unit suites

The three workspace jest suites - `@britecharts/core`, `@britecharts/react`,
`@britecharts/wrappers` - must each still exit 0. `@britecharts/react`'s suite enforces
coverage thresholds through its own `test` script; leave those thresholds alone.
