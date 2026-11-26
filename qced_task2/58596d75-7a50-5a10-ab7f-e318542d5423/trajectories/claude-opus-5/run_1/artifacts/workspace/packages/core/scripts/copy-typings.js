/* eslint-disable no-console */
// tsc never re-emits a .d.ts it was given as input, so the hand-written
// typings under src/typings do not reach dist/types on their own. The
// generated declarations (from the JavaScript sources) land there via
// tsconfig.build.json; this copies the hand-written ones alongside them so
// `dist/types/typings/**` ships too.
const fs = require('node:fs');
const path = require('node:path');

const PACKAGE_ROOT = path.resolve(__dirname, '..');
const FROM = path.join(PACKAGE_ROOT, 'src/typings');
const TO = path.join(PACKAGE_ROOT, 'dist/types/typings');

if (!fs.existsSync(FROM)) {
    console.error(`${path.relative(PACKAGE_ROOT, FROM)} is missing`);
    process.exit(1);
}

fs.rmSync(TO, { recursive: true, force: true });
fs.mkdirSync(path.dirname(TO), { recursive: true });
fs.cpSync(FROM, TO, { recursive: true });

console.log(`types: ${path.relative(PACKAGE_ROOT, TO)}`);
