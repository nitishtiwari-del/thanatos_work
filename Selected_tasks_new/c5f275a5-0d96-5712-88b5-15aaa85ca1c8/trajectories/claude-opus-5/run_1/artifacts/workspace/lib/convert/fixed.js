'use strict';
// Fixed-width to CSV conversion.

const agateCsv = require('../agate/csv.js');
const { ValueError } = require('../py/errors.js');
const { pyStrip } = require('../agate/types.js');
const argparse = require('../py/argparse.js');

class FixedWidthRowParser {
    constructor(schema) {
        this.fields = [];

        const schemaReader = new agateCsv.Reader(schema, {});
        const header = schemaReader.nextRow();
        const decoder = new SchemaDecoder(header === null ? [] : header);

        let i = 0;
        let row;
        while ((row = schemaReader.nextRow()) !== null) {
            try {
                this.fields.push(decoder.decode(row));
            } catch (err) {
                throw new ValueError(`Error reading schema at line ${i + 2}: ${err.pyMessage || err.message}`);
            }
            i += 1;
        }
    }

    parse(line) {
        return this.fields.map((field) =>
            pyStrip([...line].slice(field.start, field.start + field.length).join(''))
        );
    }

    get headers() {
        return this.fields.map((field) => field.name);
    }
}

class SchemaDecoder {
    constructor(header) {
        for (const name of ['column', 'start', 'length']) {
            const index = header.indexOf(name);
            if (index === -1) {
                throw new ValueError(`A column named "${name}" must exist in the schema file.`);
            }
            this[name] = index;
        }
        this.oneBased = null;
    }

    decode(row) {
        if (this.oneBased === null) {
            this.oneBased = argparse.pyInt(row[this.start]) === 1;
        }

        const adjustedStart = this.oneBased
            ? argparse.pyInt(row[this.start]) - 1
            : argparse.pyInt(row[this.start]);

        return { name: row[this.column], start: adjustedStart, length: argparse.pyInt(row[this.length]) };
    }
}

// Reads a fixed-width file, yielding a header row followed by the data rows.
class FixedWidthReader {
    constructor(f, schema) {
        this.file = f;
        this.parser = new FixedWidthRowParser(schema);
        this.header = true;
    }

    nextRow() {
        if (this.header) {
            this.header = false;
            return this.parser.headers;
        }
        const line = this.file.readline();
        if (line === '') return null;
        return this.parser.parse(line);
    }

    [Symbol.iterator]() {
        return {
            next: () => {
                const row = this.nextRow();
                if (row === null) return { done: true, value: undefined };
                return { done: false, value: row };
            },
            [Symbol.iterator]() {
                return this;
            },
        };
    }
}

function fixed2csv(f, schema, { output = null, skipLines = 0 } = {}) {
    const streaming = Boolean(output);
    const parts = [];
    const target = streaming ? output : { write: (text) => parts.push(text) };

    let skip = skipLines;
    while (skip > 0) {
        f.readline();
        skip -= 1;
    }

    const writer = new agateCsv.Writer(target, {});
    const reader = new FixedWidthReader(f, schema);
    let row;
    while ((row = reader.nextRow()) !== null) writer.writerow(row);

    // Returns the data when not streaming, and an empty string when streaming.
    return streaming ? '' : parts.join('');
}

module.exports = { fixed2csv, FixedWidthReader, FixedWidthRowParser, SchemaDecoder };
