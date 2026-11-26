/* eslint-disable no-console */
// Compiles a package's `src` tree to ESM, one output file per source file, so
// the published `dist/esm` keeps the module graph intact and deep imports such
// as `@britecharts/core/dist/esm/charts/bar/bar.js` resolve.
//
// This drives @babel/core directly rather than going through `babel-cli
// --ignore`: that flag's glob dialect silently failed to exclude some of the
// deny-listed files (specs and stories were dropped, `*DataBuilder.js` was
// not), and nothing that must never ship may depend on a glob dialect
// surprise. The exclusions here are plain, testable regexes.
//
// Usage:
//   node ../../scripts/build-esm.js --out-dir dist/esm --config babel.esm.config.js
//                                   [--skip-dir src/typings]...
const fs = require('node:fs');
const path = require('node:path');
const babel = require('@babel/core');

const SOURCE_EXTENSIONS = ['.js', '.jsx', '.ts', '.tsx'];

// Never compiled: test and demo material, generated-data helpers, and
// hand-written declaration files (which are not runtime modules at all).
const DENY = [
    /\.spec\.[jt]sx?$/,
    /\.stories\.[jt]sx?$/,
    /DataBuilder\.[jt]s$/,
    /\.fixtures\.[jt]s$/,
    /\.d\.ts$/,
];

function parseArgs(argv) {
    const options = { outDir: null, config: null, srcDir: 'src', skipDirs: [] };

    for (let i = 0; i < argv.length; i += 2) {
        const value = argv[i + 1];

        switch (argv[i]) {
            case '--out-dir':
                options.outDir = value;
                break;
            case '--config':
                options.config = value;
                break;
            case '--src-dir':
                options.srcDir = value;
                break;
            case '--skip-dir':
                options.skipDirs.push(value);
                break;
            default:
                throw new Error(`Unknown argument "${argv[i]}"`);
        }
    }

    if (!options.outDir || !options.config) {
        throw new Error('--out-dir and --config are both required');
    }

    return options;
}

function* sourceFiles(dir, skipDirs) {
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
        const full = path.join(dir, entry.name);

        if (entry.isDirectory()) {
            if (skipDirs.includes(full)) {
                continue;
            }
            yield* sourceFiles(full, skipDirs);
            continue;
        }
        if (!SOURCE_EXTENSIONS.includes(path.extname(entry.name))) {
            continue;
        }
        if (DENY.some((pattern) => pattern.test(entry.name))) {
            continue;
        }

        yield full;
    }
}

const options = parseArgs(process.argv.slice(2));
const packageRoot = process.cwd();
const srcDir = path.resolve(packageRoot, options.srcDir);
const outDir = path.resolve(packageRoot, options.outDir);
const skipDirs = options.skipDirs.map((dir) => path.resolve(packageRoot, dir));

fs.rmSync(outDir, { recursive: true, force: true });

let written = 0;

for (const file of sourceFiles(srcDir, skipDirs)) {
    const { code } = babel.transformFileSync(file, {
        configFile: path.resolve(packageRoot, options.config),
        babelrc: false,
    });
    // Everything emitted is JavaScript, whatever the source extension was.
    const relative = path
        .relative(srcDir, file)
        .replace(/\.(jsx|tsx|ts)$/, '.js');
    const out = path.join(outDir, relative);

    fs.mkdirSync(path.dirname(out), { recursive: true });
    fs.writeFileSync(out, code.endsWith('\n') ? code : `${code}\n`);
    written += 1;
}

console.log(
    `esm: ${written} files -> ${path.relative(packageRoot, outDir)}`
);
