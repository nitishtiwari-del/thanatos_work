/* eslint-disable no-console */
// Compiles the SCSS the library publishes.
//
// Vite owns the JavaScript bundles; the stylesheets are a flat fan-out of
// independent SCSS entries to fixed filenames, which is exactly what the Sass
// CLI does and what Vite would otherwise need a dummy JS entry per file to
// express. Vite delegates .scss to this same `sass` package, so the output is
// the compiler's, not a second toolchain's.
//
// Usage: node scripts/build-styles.js <bundle|charts>
const fs = require('node:fs');
const path = require('node:path');
const sass = require('sass');

const PACKAGE_ROOT = path.resolve(__dirname, '..');

// These styles still use @import, global built-ins and desaturate().
// Migrating them to @use and color.adjust is tracked separately; until then
// silence the warnings rather than print several hundred lines per build.
const SILENCE_DEPRECATIONS = ['import', 'global-builtin', 'color-functions'];

const BUNDLE = {
    outDir: 'dist/styles/bundle',
    entries: [{ name: 'britecharts', file: 'src/styles/britecharts.scss' }],
};

const CHARTS = {
    outDir: 'dist/styles/charts',
    entries: [
        { name: 'bar', file: 'src/styles/charts/bar.scss' },
        { name: 'brush', file: 'src/styles/charts/brush.scss' },
        { name: 'bullet', file: 'src/styles/charts/bullet.scss' },
        { name: 'grouped-bar', file: 'src/styles/charts/grouped-bar.scss' },
        { name: 'line', file: 'src/styles/charts/line.scss' },
        { name: 'scatter-plot', file: 'src/styles/charts/scatter-plot.scss' },
        { name: 'sparkline', file: 'src/styles/charts/sparkline.scss' },
        { name: 'stacked-area', file: 'src/styles/charts/stacked-area.scss' },
        { name: 'stacked-bar', file: 'src/styles/charts/stacked-bar.scss' },
        { name: 'common', file: 'src/styles/common.scss' },
    ],
};

const TARGETS = { bundle: BUNDLE, charts: CHARTS };

const target = TARGETS[process.argv[2]];

if (!target) {
    console.error(
        `Unknown style target "${process.argv[2]}". Use one of: ${Object.keys(TARGETS).join(', ')}`
    );
    process.exit(1);
}

const outDir = path.join(PACKAGE_ROOT, target.outDir);

fs.mkdirSync(outDir, { recursive: true });

for (const { name, file } of target.entries) {
    for (const minified of [false, true]) {
        const { css } = sass.compile(path.join(PACKAGE_ROOT, file), {
            style: minified ? 'compressed' : 'expanded',
            silenceDeprecations: SILENCE_DEPRECATIONS,
            loadPaths: [path.join(PACKAGE_ROOT, 'src/styles')],
        });
        const out = path.join(outDir, `${name}${minified ? '.min' : ''}.css`);

        fs.writeFileSync(out, css.endsWith('\n') ? css : `${css}\n`);
        console.log(`styles: ${path.relative(PACKAGE_ROOT, out)}`);
    }
}
