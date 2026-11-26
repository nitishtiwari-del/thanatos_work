'use strict';
// Python's warnings output: each distinct warning is reported once, with the
// source location CPython shows for the library that raised it.

let stderrWrite = (text) => process.stderr.write(text);
const seen = new Set();
const filters = [];

function setStderr(write) {
    stderrWrite = write;
}

// location: { file, line, source }
function warn(message, category, location) {
    for (const filter of filters) {
        if (filter.message && !message.startsWith(filter.message)) continue;
        if (filter.module && !location.file.includes(filter.module)) continue;
        return;
    }

    const key = `${location.file}:${location.line}:${category}:${message}`;
    if (seen.has(key)) return;
    seen.add(key);

    stderrWrite(`${location.file}:${location.line}: ${category}: ${message}\n  ${location.source}\n`);
}

function filterWarnings({ message = null, module = null } = {}) {
    filters.push({ message, module });
}

function resetFilters() {
    filters.length = 0;
}

module.exports = { warn, setStderr, filterWarnings, resetFilters };
