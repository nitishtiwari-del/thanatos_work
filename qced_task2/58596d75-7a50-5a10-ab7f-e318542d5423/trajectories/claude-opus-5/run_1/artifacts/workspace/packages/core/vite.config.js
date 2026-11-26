// Vite replaces the webpack 5 build. Two single-entry library builds live
// here (the full UMD bundle and the CDN bundle); the per-chart fan-out is in
// scripts/build-charts.js, which drives Vite's Node API once per chart because
// UMD output requires a single entry per build.
//
// The shared build options live in vite.shared.js so that both this file and
// the fan-out script read one definition.
import path from 'node:path';
import { defineConfig } from 'vite';

import { SHARED, D3_EXTERNAL, d3Globals } from './vite.shared.js';

const BUNDLE_INDEX = path.resolve(__dirname, 'src/index.js');

const umdBundle = {
    build: {
        ...SHARED,
        outDir: 'dist/umd/bundle',
        lib: {
            entry: BUNDLE_INDEX,
            name: 'core',
            formats: ['umd'],
            fileName: () => 'core.bundled.min.js',
        },
        rollupOptions: {
            external: D3_EXTERNAL,
            output: {
                // Named exports plus `default`: `require('@britecharts/core')`
                // has to hand back the chart factories directly.
                exports: 'named',
                globals: d3Globals,
            },
        },
    },
};

const cdnBundle = {
    build: {
        ...SHARED,
        outDir: 'dist/cdn/bundle',
        lib: {
            entry: BUNDLE_INDEX,
            name: 'core',
            formats: ['umd'],
            fileName: () => 'core.cdn.min.js',
        },
        rollupOptions: {
            // The CDN build is the drop-in <script> build, so d3 is bundled in.
            output: { exports: 'named' },
        },
    },
};

const MODES = {
    umdBundle,
    cdnBundle,
};

export default defineConfig(({ mode }) => {
    const config = MODES[mode];

    if (!config) {
        throw new Error(
            `Unknown build mode "${mode}". Use one of: ${Object.keys(MODES).join(', ')}`
        );
    }

    return config;
});
