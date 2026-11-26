'use strict';
// agate.csv: thin wrappers around the Python CSV reader and writer.

const pycsv = require('../py/csv.js');
const { PyError, ValueError, pyRepr } = require('../py/errors.js');
const warnings = require('../py/warnings.js');
const { WARNING_LOCATIONS } = require('./utils.js');

const POSSIBLE_DELIMITERS = [',', '\t', ';', ' ', ':', '|'];

class FieldSizeLimitError extends PyError {
    constructor(limit, lineNumber) {
        super(
            `CSV contains a field longer than the maximum length of ${limit} characters on line ${lineNumber}. ` +
                'Try raising the maximum with the field_size_limit parameter, or try setting quoting=csv.QUOTE_NONE.'
        );
        this.pyName = 'FieldSizeLimitError';
    }
}

class Reader {
    constructor(f, options = {}) {
        const { fieldSizeLimit = null, lineNumbers = false, header = true, ...kwargs } = options;
        this.lineNumbers = lineNumbers;
        this.header = header;
        if (fieldSizeLimit) pycsv.setFieldSizeLimit(fieldSizeLimit);
        this.reader = new pycsv.Reader(f, kwargs);
    }

    get dialect() {
        return this.reader.dialect;
    }

    get lineNum() {
        return this.reader.lineNum;
    }

    nextRow() {
        let row;
        try {
            row = this.reader.nextRow();
        } catch (err) {
            if (err instanceof pycsv.CSVError && String(err.message).includes('field larger than field limit')) {
                throw new FieldSizeLimitError(pycsv.fieldSizeLimit(), this.lineNum);
            }
            throw err;
        }

        if (row === null) return null;
        if (!this.lineNumbers) return row;

        if (this.header && this.lineNum === 1) {
            row.unshift('line_numbers');
        } else {
            row.unshift(String(this.header ? this.lineNum - 1 : this.lineNum));
        }
        return row;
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

class Writer {
    constructor(f, options = {}) {
        const { lineNumbers = false, ...kwargs } = options;
        this.rowCount = 0;
        this.lineNumbers = lineNumbers;
        if (kwargs.lineterminator === undefined) kwargs.lineterminator = '\n';
        this.writer = new pycsv.Writer(f, kwargs);
    }

    _appendLineNumber(row) {
        if (this.rowCount === 0) row.unshift('line_number');
        else row.unshift(this.rowCount);
        this.rowCount += 1;
    }

    writerow(row) {
        let values = Array.from(row);
        if (this.lineNumbers) this._appendLineNumber(values);
        values = values.map((v) => (typeof v === 'string' ? v.split('\r').join('\n') : v));
        this.writer.writerow(values);
    }

    writerows(rows) {
        for (const row of rows) this.writerow(row);
    }
}

class DictReader {
    constructor(f, options = {}) {
        const { fieldnames = null, restkey = null, restval = null, ...kwargs } = options;
        this.reader = new pycsv.Reader(f, kwargs);
        this._fieldnames = fieldnames;
        this.restkey = restkey;
        this.restval = restval;
        this.lineNum = 0;
    }

    get fieldnames() {
        if (this._fieldnames === null) {
            const row = this.reader.nextRow();
            this._fieldnames = row === null ? null : row;
        }
        this.lineNum = this.reader.lineNum;
        return this._fieldnames;
    }

    nextRow() {
        if (this.lineNum === 0) this.fieldnames;
        let row = this.reader.nextRow();
        while (row !== null && row.length === 0) row = this.reader.nextRow();
        if (row === null) return null;
        this.lineNum = this.reader.lineNum;

        const names = this._fieldnames || [];
        const d = new Map();
        for (let i = 0; i < names.length; i++) {
            d.set(names[i], i < row.length ? row[i] : this.restval);
        }
        if (row.length > names.length) {
            d.set(this.restkey, row.slice(names.length));
        }
        return d;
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

class DictWriter {
    constructor(f, fieldnames, options = {}) {
        const { lineNumbers = false, restval = '', extrasaction = 'raise', ...kwargs } = options;
        this.rowCount = 0;
        this.lineNumbers = lineNumbers;
        if (kwargs.lineterminator === undefined) kwargs.lineterminator = '\n';
        if (this.lineNumbers) fieldnames.unshift('line_number');
        this.fieldnames = fieldnames;
        this.restval = restval;
        this.extrasaction = extrasaction;
        this.writer = new pycsv.Writer(f, kwargs);
    }

    writeheader() {
        const header = new Map(this.fieldnames.map((f) => [f, f]));
        this.writerow(header);
    }

    _appendLineNumber(row) {
        if (this.rowCount === 0) row.set('line_number', 'line_number');
        else row.set('line_number', this.rowCount);
        this.rowCount += 1;
    }

    writerow(row) {
        const d = row instanceof Map ? new Map(row) : new Map(Object.entries(row));
        for (const [k, v] of d) {
            if (typeof v === 'string') d.set(k, v.split('\r').join('\n'));
        }
        if (this.lineNumbers) this._appendLineNumber(d);

        if (this.extrasaction === 'raise') {
            const extras = [...d.keys()].filter((k) => !this.fieldnames.includes(k));
            if (extras.length) {
                throw new ValueError(
                    `dict contains fields not in fieldnames: ${extras.map((k) => pyRepr(k)).join(', ')}`
                );
            }
        }

        this.writer.writerow(this.fieldnames.map((name) => (d.has(name) ? d.get(name) : this.restval)));
    }

    writerows(rows) {
        for (const row of rows) this.writerow(row);
    }
}

class Sniffer {
    sniff(sample) {
        try {
            return new pycsv.Sniffer().sniff(sample, POSSIBLE_DELIMITERS);
        } catch (err) {
            if (err instanceof pycsv.CSVError) {
                warnings.warn(
                    `Error sniffing CSV dialect: ${err.message}`,
                    'RuntimeWarning',
                    WARNING_LOCATIONS.sniffError
                );
                return null;
            }
            throw err;
        }
    }
}

function reader(f, options) {
    return new Reader(f, options);
}

function writer(f, options) {
    return new Writer(f, options);
}

module.exports = {
    Reader,
    Writer,
    DictReader,
    DictWriter,
    Sniffer,
    reader,
    writer,
    FieldSizeLimitError,
    POSSIBLE_DELIMITERS,
};
