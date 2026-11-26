const path = require("path");
const babel = require("@rollup/plugin-babel").default;
const copy = require("rollup-plugin-copy");
const extensions = require("rollup-plugin-extensions");
const prettier = require("rollup-plugin-prettier");
const replace = require("@rollup/plugin-replace");
const { terser } = require("rollup-plugin-terser");
const typescript = require("@rollup/plugin-typescript");
const {
  babelPluginReplaceVersionPlaceholder,
  createBanner,
  getBuildDirectories,
  validateReplacedVersion,
  PRETTY,
} = require("../../rollup.utils");
const { name, version } = require("./package.json");

module.exports = function rollup() {
  const { ROOT_DIR, SOURCE_DIR, OUTPUT_DIR } = getBuildDirectories(name);

  // `react-router/dom` re-uses the implementation from the main entry point so
  // that both entry points share the same React contexts at runtime
  const MAIN_ENTRY = path.join(SOURCE_DIR, "index");

  function isMainEntry(source, importer) {
    if (!importer || source.startsWith("\0")) {
      return false;
    }
    return path.resolve(path.dirname(importer), source) === MAIN_ENTRY;
  }

  function domExportExternal(source, importer) {
    return (
      source === "react" ||
      source === "react-dom" ||
      isMainEntry(source, importer)
    );
  }

  const domExportPaths = (mainFile) => (id) =>
    id === MAIN_ENTRY || id.endsWith(`${path.sep}index`) ? mainFile : id;

  const babelOptions = (presets) => ({
    babelHelpers: "bundled",
    exclude: /node_modules/,
    presets,
    plugins: [
      "babel-plugin-dev-expression",
      babelPluginReplaceVersionPlaceholder(),
    ],
    extensions: [".ts", ".tsx"],
  });

  const modernPresets = [
    ["@babel/preset-env", { loose: true }],
    "@babel/preset-react",
    "@babel/preset-typescript",
  ];

  // JS modules for bundlers
  const modules = [
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/index.js`,
        format: "esm",
        sourcemap: !PRETTY,
        banner: createBanner("React Router", version),
      },
      external: ["react"],
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(babelOptions(modernPresets)),
        typescript({
          tsconfig: path.join(__dirname, "tsconfig.json"),
          exclude: ["__tests__"],
          noEmitOnError: true,
        }),
        copy({
          targets: [
            { src: path.join(ROOT_DIR, "LICENSE.md"), dest: SOURCE_DIR },
          ],
          verbose: true,
        }),
        validateReplacedVersion(),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
    {
      input: `${SOURCE_DIR}/dom-export.ts`,
      output: {
        file: `${OUTPUT_DIR}/dom-export.js`,
        format: "esm",
        paths: domExportPaths("./index.js"),
        sourcemap: !PRETTY,
        banner: createBanner("React Router DOM", version),
      },
      external: domExportExternal,
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(babelOptions(modernPresets)),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
  ];

  // JS modules for <script type=module>
  const webModules = [
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/react-router.development.js`,
        format: "esm",
        sourcemap: !PRETTY,
        banner: createBanner("React Router", version),
      },
      external: ["react"],
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(
          babelOptions([
            "@babel/preset-modules",
            "@babel/preset-react",
            "@babel/preset-typescript",
          ])
        ),
        replace({
          preventAssignment: true,
          values: { "process.env.NODE_ENV": JSON.stringify("development") },
        }),
        validateReplacedVersion(),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/react-router.production.min.js`,
        format: "esm",
        sourcemap: !PRETTY,
        banner: createBanner("React Router", version),
      },
      external: ["react"],
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(
          babelOptions([
            [
              "@babel/preset-modules",
              {
                // Don't spoof `.name` for Arrow Functions, which breaks when minified anyway.
                loose: true,
              },
            ],
            [
              "@babel/preset-react",
              {
                // Compile JSX Spread to Object.assign(), which is reliable in ESM browsers.
                useBuiltIns: true,
              },
            ],
            "@babel/preset-typescript",
          ])
        ),
        replace({
          preventAssignment: true,
          values: { "process.env.NODE_ENV": JSON.stringify("production") },
        }),
        validateReplacedVersion(),
        terser({ ecma: 8, safari10: true }),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
  ];

  // UMD modules for <script> tags
  const globals = [
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/umd/react-router.development.js`,
        format: "umd",
        sourcemap: !PRETTY,
        banner: createBanner("React Router", version),
        globals: { react: "React" },
        name: "ReactRouter",
      },
      external: ["react"],
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(babelOptions(modernPresets)),
        replace({
          preventAssignment: true,
          values: { "process.env.NODE_ENV": JSON.stringify("development") },
        }),
        validateReplacedVersion(),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/umd/react-router.production.min.js`,
        format: "umd",
        sourcemap: !PRETTY,
        banner: createBanner("React Router", version),
        globals: { react: "React" },
        name: "ReactRouter",
      },
      external: ["react"],
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(babelOptions(modernPresets)),
        replace({
          preventAssignment: true,
          values: { "process.env.NODE_ENV": JSON.stringify("production") },
        }),
        validateReplacedVersion(),
        terser(),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
  ];

  // CommonJS entry points for node
  const node = [
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/main.js`,
        format: "cjs",
        sourcemap: !PRETTY,
        banner: createBanner("React Router", version),
      },
      external: ["react"],
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(
          babelOptions([
            ["@babel/preset-env", { loose: true, targets: { node: true } }],
            "@babel/preset-react",
            "@babel/preset-typescript",
          ])
        ),
        validateReplacedVersion(),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
    {
      input: `${SOURCE_DIR}/dom-export.ts`,
      output: {
        file: `${OUTPUT_DIR}/dom-export-main.js`,
        format: "cjs",
        paths: domExportPaths("./main.js"),
        sourcemap: !PRETTY,
        banner: createBanner("React Router DOM", version),
      },
      external: domExportExternal,
      plugins: [
        extensions({ extensions: [".tsx", ".ts"] }),
        babel(
          babelOptions([
            ["@babel/preset-env", { loose: true, targets: { node: true } }],
            "@babel/preset-react",
            "@babel/preset-typescript",
          ])
        ),
      ].concat(PRETTY ? prettier({ parser: "babel" }) : []),
    },
  ];

  return [...modules, ...webModules, ...globals, ...node];
};

/**
 * @typedef {import('rollup').InputOptions} RollupInputOptions
 * @typedef {import('rollup').OutputOptions} RollupOutputOptions
 * @typedef {import('rollup').RollupOptions} RollupOptions
 * @typedef {import('rollup').Plugin} RollupPlugin
 */
