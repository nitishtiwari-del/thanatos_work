/* eslint-disable no-console */
// Per-chart UMD builds for @britecharts/wrappers.
//
// Vite's library mode allows a single entry per UMD build, so each wrapper is
// produced by driving Vite's Node API once per entry. The options come from
// vite.shared.js so there is one definition of the shared build settings.
const path = require('node:path');

const PACKAGE_ROOT = path.resolve(__dirname, '..');
const CHARTS_DIR = path.join(PACKAGE_ROOT, 'src/charts');

const CHARTS = {
    bar: 'bar/barChart.js',
    bullet: 'bullet/bulletChart.js',
    donut: 'donut/donutChart.js',
    groupedBar: 'groupedBar/groupedBarChart.js',
    legend: 'legend/legendChart.js',
    line: 'line/lineChart.js',
    scatterPlot: 'scatterPlot/scatterPlotChart.js',
    sparkline: 'sparkline/sparklineChart.js',
    stackedArea: 'stackedArea/stackedAreaChart.js',
    stackedBar: 'stackedBar/stackedBarChart.js',
    tooltip: 'tooltip/tooltipChart.js',
};

async function main() {
    const { build } = await import('vite');
    const { SHARED, EXTERNAL, globals } = await import(
        path.join(PACKAGE_ROOT, 'vite.shared.js')
    );

    for (const [name, file] of Object.entries(CHARTS)) {
        await build({
            root: PACKAGE_ROOT,
            // The shared config is mode-driven; this fan-out passes its own
            // options inline instead, so the config file is not consulted.
            configFile: false,
            logLevel: 'warn',
            build: {
                ...SHARED,
                outDir: 'dist/umd/charts',
                lib: {
                    entry: path.join(CHARTS_DIR, file),
                    name: `wrappers.${name}`,
                    formats: ['umd'],
                    fileName: () => `${name}.min.js`,
                },
                rollupOptions: {
                    external: EXTERNAL,
                    output: { exports: 'named', globals },
                },
            },
        });
        console.log(`charts: dist/umd/charts/${name}.min.js`);
    }
}

main().catch((error) => {
    console.error(error);
    process.exit(1);
});
