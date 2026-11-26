// Vite replaces the webpack 5 build. The single-entry UMD bundle that `main`
// resolves to lives here; the per-chart UMD/CommonJS fan-out is in
// scripts/build-charts.js, which drives Vite's Node API once per component
// because UMD output requires a single entry per build.
//
// The shared build options live in vite.shared.js so that both this file and
// the fan-out script read one definition.
import path from 'node:path';
import { defineConfig } from 'vite';

import { SHARED, EXTERNAL, globals, JSX, MODULE_TYPES } from './vite.shared.js';

const BUNDLE_INDEX = path.resolve(__dirname, 'src/index.js');

const umdBundle = {
    // The components are .js files containing JSX. See vite.shared.js for why
    // the module type and the JSX runtime are both set explicitly.
    oxc: JSX,
    build: {
        ...SHARED,
        outDir: 'dist/umd/bundle',
        lib: {
            entry: BUNDLE_INDEX,
            name: 'react',
            formats: ['umd'],
            fileName: () => 'react.bundled.min.js',
        },
        rollupOptions: {
            external: EXTERNAL,
            moduleTypes: MODULE_TYPES,
            output: {
                // Named exports: `require('@britecharts/react')` has to hand
                // back the components themselves.
                exports: 'named',
                globals,
            },
        },
    },
};

const MODES = {
    umdBundle,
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
