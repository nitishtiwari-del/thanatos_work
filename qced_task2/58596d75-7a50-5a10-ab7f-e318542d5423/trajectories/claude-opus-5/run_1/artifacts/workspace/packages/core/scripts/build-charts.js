/* eslint-disable no-console */
// Per-chart UMD/CDN builds.
//
// Vite's library mode allows a single entry per UMD build, so the 16 chart
// entries the published package has always shipped are produced by driving
// Vite's Node API once per entry. The options come from vite.config.js so
// there is one definition of the shared build settings.
//
// Usage: node scripts/build-charts.js <umd|cdn>
const path = require('node:path');

const PACKAGE_ROOT = path.resolve(__dirname, '..');
const CHARTS_DIR = path.join(PACKAGE_ROOT, 'src/charts');

const CHARTS = {
    bar: 'bar/bar.js',
    brush: 'brush/brush.js',
    bullet: 'bullet/bullet.js',
    donut: 'donut/donut.js',
    groupedBar: 'grouped-bar/grouped-bar.js',
    heatmap: 'heatmap/heatmap.js',
    legend: 'legend/legend.js',
    line: 'line/line.js',
    miniTooltip: 'mini-tooltip/mini-tooltip.js',
    scatterPlot: 'scatter-plot/scatter-plot.js',
    sparkline: 'sparkline/sparkline.js',
    stackedArea: 'stacked-area/stacked-area.js',
    stackedBar: 'stacked-bar/stacked-bar.js',
    tooltip: 'tooltip/tooltip.js',
    loading: 'helpers/load.js',
    colors: 'helpers/color.js',
};

const FLAVOURS = {
    // d3 stays external, matching the main UMD bundle.
    umd: { outDir: 'dist/umd/charts', suffix: '.min.js', bundleD3: false },
    // The CDN builds are drop-in <script> files, so d3 is bundled in.
    cdn: { outDir: 'dist/cdn/charts', suffix: '.cdn.min.js', bundleD3: true },
};

async function main() {
    const flavourName = process.argv[2];
    const flavour = FLAVOURS[flavourName];

    if (!flavour) {
        console.error(
            `Unknown chart flavour "${flavourName}". Use one of: ${Object.keys(FLAVOURS).join(', ')}`
        );
        process.exit(1);
    }

    const { build } = await import('vite');
    const { SHARED, D3_EXTERNAL, d3Globals } = await import(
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
                outDir: flavour.outDir,
                lib: {
                    entry: path.join(CHARTS_DIR, file),
                    name: `core.${name}`,
                    formats: ['umd'],
                    fileName: () => `${name}${flavour.suffix}`,
                },
                rollupOptions: flavour.bundleD3
                    ? { output: { exports: 'named' } }
                    : {
                          external: D3_EXTERNAL,
                          output: { exports: 'named', globals: d3Globals },
                      },
            },
        });
        console.log(`charts: ${flavour.outDir}/${name}${flavour.suffix}`);
    }
}

main().catch((error) => {
    console.error(error);
    process.exit(1);
});
