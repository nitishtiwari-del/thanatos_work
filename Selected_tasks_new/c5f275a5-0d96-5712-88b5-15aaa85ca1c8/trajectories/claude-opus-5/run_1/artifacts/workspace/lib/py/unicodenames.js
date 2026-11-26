'use strict';
// unicodedata.lookup(), used by the \N{...} escape. The name table is stored
// compressed and loaded on first use.

const fs = require('node:fs');
const path = require('node:path');
const zlib = require('node:zlib');

let NAMES = null;

function names() {
    if (NAMES === null) {
        const raw = zlib.gunzipSync(fs.readFileSync(path.join(__dirname, '..', 'data', 'unicode-names.json.gz')));
        NAMES = JSON.parse(raw.toString('utf8'));
    }
    return NAMES;
}

function lookup(name) {
    const value = names()[name.toUpperCase()];
    return value === undefined ? null : value;
}

module.exports = { lookup };
