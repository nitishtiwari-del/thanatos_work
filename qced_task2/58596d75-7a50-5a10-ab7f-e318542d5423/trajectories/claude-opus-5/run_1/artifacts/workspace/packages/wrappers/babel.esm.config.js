// ESM output for `dist/esm`: the published `module`/`import` entry.
//
// The UMD and CommonJS bundles are Vite's; this keeps the module graph
// intact, one output file per source file, so deep imports such as
// `@britecharts/wrappers/dist/esm/charts/bar/barChart.js` resolve. Nothing
// here transforms modules to CommonJS -- the whole point of the directory is
// that it stays ESM.
module.exports = {
    // `--config` already makes this the root config, so the
    // package.json#babel block (preset-env with the default
    // `modules: 'auto'`, which would emit CommonJS) is not consulted.
    babelrc: false,
    presets: [
        [
            '@babel/preset-env',
            {
                modules: false,
                targets: { esmodules: true },
                bugfixes: true,
            },
        ],
        ['@babel/preset-typescript', { allowDeclareFields: true }],
    ],
};
