// Vite replaces the webpack 5 build. Two single-entry library builds live
// here (the UMD bundle that `main` resolves to and the CommonJS bundle that
// the `require` condition resolves to); the per-chart fan-out is in
// scripts/build-charts.js, which drives Vite's Node API once per chart because
// UMD output requires a single entry per build.
//
// The shared build options live in vite.shared.js so that both this file and
// the fan-out script read one definition.
import path from 'node:path';
import { defineConfig } from 'vite';

import { SHARED, EXTERNAL, globals } from './vite.shared.js';

const BUNDLE_INDEX = path.resolve(__dirname, 'src/index.js');

const umdBundle = {
    build: {
        ...SHARED,
        outDir: 'dist/umd/bundle',
        lib: {
            entry: BUNDLE_INDEX,
            name: 'wrappers',
            formats: ['umd'],
            fileName: () => 'wrappers.bundled.min.js',
        },
        rollupOptions: {
            external: EXTERNAL,
            output: {
                // Named exports: `require('@britecharts/wrappers')` has to
                // hand back the wrappers themselves. The webpack build used
                // `libraryExport: 'default'` against an index with no default
                // export, so requiring the published bundle threw.
                exports: 'named',
                globals,
            },
        },
    },
};

const cjsBundle = {
    build: {
        ...SHARED,
        outDir: 'dist/cjs/bundle',
        lib: {
            entry: BUNDLE_INDEX,
            name: 'wrappers',
            formats: ['cjs'],
            fileName: () => 'wrappers.bundled.min.js',
        },
        rollupOptions: {
            external: EXTERNAL,
            output: { exports: 'named' },
        },
    },
};

const MODES = {
    umdBundle,
    cjsBundle,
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
