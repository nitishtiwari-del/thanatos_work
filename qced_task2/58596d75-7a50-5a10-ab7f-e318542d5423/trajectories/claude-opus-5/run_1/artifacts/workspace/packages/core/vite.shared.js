// Shared Vite build options for @britecharts/core.
//
// Lives beside vite.config.js so that both the mode-driven config and the
// per-chart fan-out in scripts/build-charts.js use one definition of the
// build settings. Keeping it out of vite.config.js also leaves that file with
// a single default export, which is what Vite expects.

// d3 is a peer of the library bundles: consumers already have it, and keeping
// it external is what the webpack build did via `externals: /^d3-/`.
export const D3_EXTERNAL = /^d3-/;

// UMD needs a global name for every external it leaves behind. The d3 bundles
// publish themselves under their own package name on the global object.
export const d3Globals = (id) => id;

export const SHARED = {
    // es-check es2020 is part of the build, so the floor is explicit here
    // rather than inherited from browserslist.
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
