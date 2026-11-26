/* eslint-disable no-console */
// Per-component UMD and CommonJS builds for @britecharts/react.
//
// Vite's library mode allows a single entry per UMD build, so each component
// is produced by driving Vite's Node API once per entry. The options come from
// vite.shared.js so there is one definition of the shared build settings.
//
// Usage: node scripts/build-charts.js <umd|cjs>
const path = require('node:path');

const PACKAGE_ROOT = path.resolve(__dirname, '..');
const CHARTS_DIR = path.join(PACKAGE_ROOT, 'src/charts');

const CHARTS = {
    Bar: 'bar/Bar.js',
    Bullet: 'bullet/Bullet.js',
    Donut: 'donut/Donut.js',
    GroupedBar: 'groupedBar/GroupedBar.js',
    Legend: 'legend/Legend.js',
    Line: 'line/Line.js',
    ScatterPlot: 'scatterPlot/ScatterPlot.js',
    Sparkline: 'sparkline/Sparkline.js',
    StackedArea: 'stackedArea/StackedArea.js',
    StackedBar: 'stackedBar/StackedBar.js',
    Tooltip: 'tooltip/Tooltip.js',
};

const FLAVOURS = {
    umd: { outDir: 'dist/umd/charts', format: 'umd' },
    cjs: { outDir: 'dist/cjs/charts', format: 'cjs' },
};

async function main() {
    const flavourName = process.argv[2];
    const flavour = FLAVOURS[flavourName];

    if (!flavour) {
        console.error(
            `Unknown flavour "${flavourName}". Use one of: ${Object.keys(FLAVOURS).join(', ')}`
        );
        process.exit(1);
    }

    const { build } = await import('vite');
    const { SHARED, EXTERNAL, globals, JSX, MODULE_TYPES } = await import(
        path.join(PACKAGE_ROOT, 'vite.shared.js')
    );

    for (const [name, file] of Object.entries(CHARTS)) {
        await build({
            root: PACKAGE_ROOT,
            // The shared config is mode-driven; this fan-out passes its own
            // options inline instead, so the config file is not consulted.
            configFile: false,
            logLevel: 'warn',
            // The components are .js files containing JSX; see vite.shared.js.
            oxc: JSX,
            build: {
                ...SHARED,
                outDir: flavour.outDir,
                lib: {
                    entry: path.join(CHARTS_DIR, file),
                    name: `react.${name}`,
                    formats: [flavour.format],
                    fileName: () => `${name}.js`,
                },
                rollupOptions: {
                    external: EXTERNAL,
                    moduleTypes: MODULE_TYPES,
                    output: { exports: 'named', globals },
                },
            },
        });
        console.log(`charts: ${flavour.outDir}/${name}.js`);
    }
}

main().catch((error) => {
    console.error(error);
    process.exit(1);
});
