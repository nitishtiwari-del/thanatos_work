// ESM output for `dist/esm`: the published `module`/`import` entry.
//
// The UMD bundle and the per-component builds are Vite's; this keeps the
// module graph intact, one output file per source file, so deep imports such
// as `@britecharts/react/dist/esm/charts/bar/Bar.js` resolve. Nothing here
// transforms modules to CommonJS -- the whole point of the directory is that
// it stays ESM.
//
// The components are .js files containing JSX and class properties, so
// preset-react and the class-properties plugin are both required.
module.exports = {
    // `--config` already makes this the root config, so babel.config.js (which
    // the jest run uses, and which forces CommonJS in its `test` env) is not
    // consulted.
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
        ['@babel/preset-react', { runtime: 'classic' }],
        ['@babel/preset-typescript', { allowDeclareFields: true }],
    ],
    plugins: ['@babel/plugin-proposal-class-properties'],
};
