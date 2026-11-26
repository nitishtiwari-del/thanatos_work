'use strict';

const { ColumnIdentifierError } = require('./exceptions.js');

// Yields only the rows that pass the given per-column tests.
class FilteringCSVReader {
    constructor(reader, { patterns, header = true, anyMatch = false, inverse = false } = {}) {
        this.reader = reader[Symbol.iterator] ? reader[Symbol.iterator]() : reader;
        this.header = header;
        this.returnedHeader = false;
        this.columnNames = null;

        if (this.header) {
            const next = this.reader.next();
            this.columnNames = next.done ? null : next.value;
        }

        this.anyMatch = anyMatch;
        this.inverse = inverse;
        this.patterns = standardizePatterns(this.columnNames, patterns);
    }

    [Symbol.iterator]() {
        return this;
    }

    next() {
        if (this.columnNames && !this.returnedHeader) {
            this.returnedHeader = true;
            return { done: false, value: this.columnNames };
        }

        for (;;) {
            const next = this.reader.next();
            if (next.done) return { done: true, value: undefined };
            if (this.testRow(next.value)) return { done: false, value: next.value };
        }
    }

    testRow(row) {
        for (const [idx, test] of this.patterns) {
            const value = idx < row.length ? row[idx] : '';
            const result = test(value);
            if (this.anyMatch) {
                if (result) return !this.inverse;
            } else if (!result) {
                return this.inverse;
            }
        }

        if (this.anyMatch) return this.inverse;
        return !this.inverse;
    }
}

function standardizePatterns(columnNames, patterns) {
    const result = new Map();

    if (patterns instanceof Map) {
        for (const [k, v] of patterns) {
            if (!v) continue;
            result.set(k, patternAsFunction(v));
        }
        if (!columnNames) return result;

        const p2 = new Map();
        for (const k of result.keys()) {
            if (typeof k === 'string' && columnNames.includes(k)) {
                const idx = columnNames.indexOf(k);
                if (result.has(idx)) {
                    throw new ColumnIdentifierError(`Column ${k} has index ${idx} which already has a pattern.`);
                }
                p2.set(idx, result.get(k));
            } else {
                p2.set(k, result.get(k));
            }
        }
        return p2;
    }

    patterns.forEach((pattern, i) => result.set(i, patternAsFunction(pattern)));
    return result;
}

function patternAsFunction(obj) {
    if (typeof obj === 'function') return obj;
    // A compiled regular expression.
    if (obj && typeof obj !== 'string' && typeof obj.search === 'function') {
        return (value) => obj.search(value) !== null;
    }
    return (value) => value.includes(obj);
}

module.exports = { FilteringCSVReader, standardizePatterns, patternAsFunction };
