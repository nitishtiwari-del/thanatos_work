// Shared Vite build options for @britecharts/react.
//
// Lives beside vite.config.js so that both the mode-driven config and the
// per-chart fan-out in scripts/build-charts.js use one definition of the
// build settings.

// react, react-dom and prop-types are peers; @britecharts/core and
// @britecharts/wrappers are runtime dependencies that consumers resolve
// themselves. The webpack build kept the same set external.
export const EXTERNAL = [
    'react',
    'react-dom',
    'prop-types',
    '@britecharts/core',
    '@britecharts/wrappers',
    /^d3-/,
];

// UMD needs a global name for every external it leaves behind.
export const GLOBALS = {
    react: 'React',
    'react-dom': 'ReactDOM',
    'prop-types': 'PropTypes',
    '@britecharts/core': 'core',
    '@britecharts/wrappers': 'wrappers',
};

export const globals = (id) => GLOBALS[id] || id;

// The components are .js files containing JSX. Vite 8 parses .js with oxc,
// which does not enable JSX syntax for that extension, so the module type has
// to say so explicitly.
export const MODULE_TYPES = { '.js': 'jsx' };

// Classic runtime on purpose: the peer range allows react >= 15 and the
// components all `import React from 'react'`, so React.createElement is in
// scope. The automatic runtime would emit an import of `react/jsx-runtime`,
// which react 16 does not ship.
export const JSX = { jsx: 'react' };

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
