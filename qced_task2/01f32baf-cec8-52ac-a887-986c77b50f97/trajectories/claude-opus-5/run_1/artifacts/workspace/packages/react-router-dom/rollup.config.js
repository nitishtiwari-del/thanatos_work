const path = require("path");
const babel = require("@rollup/plugin-babel").default;
const copy = require("rollup-plugin-copy");
const extensions = require("rollup-plugin-extensions");
const prettier = require("rollup-plugin-prettier");
const typescript = require("@rollup/plugin-typescript");
const {
  createBanner,
  getBuildDirectories,
  PRETTY,
} = require("../../rollup.utils");
const { name, version } = require("./package.json");

// `react-router-dom` is just a re-export of `react-router` in v7, so all we
// need to ship are the ESM/CJS entry points
module.exports = function rollup() {
  const { ROOT_DIR, SOURCE_DIR, OUTPUT_DIR } = getBuildDirectories(name);

  const external = ["react", "react-dom", "react-router", "react-router/dom"];

  const plugins = (format) =>
    [
      extensions({ extensions: [".ts", ".tsx"] }),
      babel({
        babelHelpers: "bundled",
        exclude: /node_modules/,
        presets: [
          [
            "@babel/preset-env",
            format === "cjs"
              ? { loose: true, targets: { node: true } }
              : { loose: true },
          ],
          "@babel/preset-react",
          "@babel/preset-typescript",
        ],
        plugins: ["babel-plugin-dev-expression"],
        extensions: [".ts", ".tsx"],
      }),
    ].concat(PRETTY ? prettier({ parser: "babel" }) : []);

  return [
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/index.js`,
        format: "esm",
        sourcemap: !PRETTY,
        banner: createBanner("React Router DOM", version),
      },
      external,
      plugins: plugins("esm").concat([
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
      ]),
    },
    {
      input: `${SOURCE_DIR}/index.ts`,
      output: {
        file: `${OUTPUT_DIR}/main.js`,
        format: "cjs",
        sourcemap: !PRETTY,
        banner: createBanner("React Router DOM", version),
      },
      external,
      plugins: plugins("cjs"),
    },
  ];
};

/**
 * @typedef {import('rollup').InputOptions} RollupInputOptions
 * @typedef {import('rollup').OutputOptions} RollupOutputOptions
 * @typedef {import('rollup').RollupOptions} RollupOptions
 * @typedef {import('rollup').Plugin} RollupPlugin
 */
