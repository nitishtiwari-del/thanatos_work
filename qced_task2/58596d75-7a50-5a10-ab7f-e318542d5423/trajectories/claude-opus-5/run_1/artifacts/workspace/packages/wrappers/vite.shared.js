// Shared Vite build options for @britecharts/wrappers.
//
// Lives beside vite.config.js so that both the mode-driven config and the
// per-chart fan-out in scripts/build-charts.js use one definition of the
// build settings.

// d3 and @britecharts/core stay external: the wrappers are a thin adapter
// layer, and the webpack build kept d3 external the same way.
export const EXTERNAL = [/^d3-/, '@britecharts/core'];

// UMD needs a global name for every external it leaves behind.
export const globals = (id) => (id === '@britecharts/core' ? 'core' : id);

export const SHARED = {
    target: 'es2020',
    // Vite 8 minifies with Oxc; the old `esbuild` minifier is an opt-in extra
    // dependency now and buys nothing here.
    minify: 'oxc',
    // No .map may ship, so no sourcemaps are produced at all.
    sourcemap: false,
    // Each mode writes into its own directory; wiping would delete the
    // sibling outputs of the other modes.
    emptyOutDir: false,
};
