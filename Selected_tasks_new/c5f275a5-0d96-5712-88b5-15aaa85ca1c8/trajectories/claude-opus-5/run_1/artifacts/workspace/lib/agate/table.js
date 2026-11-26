'use strict';
// agate's Table, with the methods csvkit uses.

const csv = require('./csv.js');
const config = require('./config.js');
const utils = require('./utils.js');
const types = require('./types.js');
const warnings = require('../py/warnings.js');
const { Decimal } = require('../py/decimal.js');
const { ValueError, PyError, StopIteration_, KeyError } = require('../py/errors.js');
const { StringFile } = require('../py/textio.js');
const codecs = require('../py/codecs.js');
const json = require('../py/json.js');
const babel = require('../babel.js');

class Table {
    constructor(rows, columnNames = null, columnTypes = null, {
        rowNames = null,
        isFork = false,
        warningLocation = utils.WARNING_LOCATIONS.columnNamesNotSpecified,
    } = {}) {
        if (columnNames && columnNames.length) {
            this._columnNames = utils.deduplicate(columnNames, { columnNames: true });
        } else {
            const materialized = Array.isArray(rows) ? rows : [...rows];
            rows = materialized;
            if (materialized.length === 0) {
                this._columnNames = [];
            } else {
                const firstRow = materialized[0];
                this._columnNames = firstRow.map((_, i) => utils.letterName(i));
                warnings.warn(
                    `Column names not specified. "${utils.reprTuple(this._columnNames)}" will be used as names.`,
                    'RuntimeWarning',
                    warningLocation
                );
            }
        }

        const lenColumnNames = this._columnNames.length;

        if (columnTypes === null || columnTypes === undefined) {
            columnTypes = new types.TypeTester();
        }

        if (columnTypes instanceof types.TypeTester) {
            rows = Array.isArray(rows) ? rows : [...rows];
            this._columnTypes = columnTypes.run(rows, this._columnNames);
        } else {
            this._columnTypes = Array.from(columnTypes);
        }

        if (lenColumnNames !== this._columnTypes.length) {
            throw new ValueError('column_names and column_types must be the same length.');
        }

        let newRows;
        if (!isFork) {
            newRows = [];
            const castFuncs = this._columnTypes;
            let i = 0;
            for (let row of rows) {
                const lenRow = row.length;
                if (lenRow > lenColumnNames) {
                    throw new ValueError(
                        `Row ${i} has ${lenRow} values, but Table only has ${lenColumnNames} columns.`
                    );
                } else if (lenRow < lenColumnNames) {
                    row = row.concat(new Array(lenColumnNames - lenRow).fill(null));
                }

                const rowValues = [];
                for (let j = 0; j < lenColumnNames; j++) {
                    try {
                        rowValues.push(castFuncs[j].cast(row[j]));
                    } catch (err) {
                        if (err instanceof types.CastError) {
                            throw new types.CastError(
                                `${err.pyMessage} Error at row ${i} column ${this._columnNames[j]}.`
                            );
                        }
                        throw err;
                    }
                }
                newRows.push(rowValues);
                i += 1;
            }
        } else {
            newRows = Array.from(rows);
        }

        this._rows = newRows;
        this._rowNames = rowNames;
    }

    get columnNames() {
        return this._columnNames;
    }

    get columnTypes() {
        return this._columnTypes;
    }

    get rows() {
        return this._rows;
    }

    get length() {
        return this._rows.length;
    }

    columnValues(index) {
        return this._rows.map((row) => row[index]);
    }

    columnValuesWithoutNulls(index) {
        return this.columnValues(index).filter((v) => v !== null && v !== undefined);
    }

    _fork(rows, columnNames = null, columnTypes = null, { rowNames = null } = {}) {
        return new Table(rows, columnNames || this._columnNames, columnTypes || this._columnTypes, {
            rowNames,
            isFork: true,
        });
    }

    static fromCSV(path, options = {}) {
        const {
            columnNames = null,
            columnTypes = null,
            rowNames = null,
            skipLines = 0,
            header = true,
            sniffLimit = 0,
            rowLimit = null,
            ...kwargs
        } = options;

        const f = path;

        let skip = skipLines;
        while (skip > 0) {
            f.readline();
            skip -= 1;
        }

        let handle = f;
        let sample = null;

        if (sniffLimit === null) {
            handle = new StringFile(f.read());
            sample = handle.text;
        } else if (sniffLimit > 0) {
            if (f.isStdin) {
                const bytes = f.rawBytes().slice(0, 65536);
                let decoded;
                try {
                    decoded = codecs.decode(bytes, f.encoding);
                } catch (err) {
                    decoded = decodeIgnoringErrors(bytes, f.encoding);
                }
                sample = decoded.slice(0, sniffLimit);
            } else {
                const offset = f.tell();
                sample = f.read(sniffLimit);
                f.seek(offset);
            }
        }

        if (sniffLimit === null || sniffLimit > 0) {
            kwargs.dialect = new csv.Sniffer().sniff(sample);
        }

        const reader = new csv.Reader(handle, { header, ...kwargs });

        let names = columnNames;
        if (header) {
            if (names === null) {
                const row = reader.nextRow();
                names = row === null ? [] : row;
            } else {
                reader.nextRow();
            }
        }

        if (rowLimit !== null && rowLimit < 0) {
            throw new ValueError(
                'Stop argument for islice() must be None or an integer: 0 <= x <= sys.maxsize.'
            );
        }

        const rows = [];
        let row;
        while (!(rowLimit !== null && rows.length >= rowLimit) && (row = reader.nextRow()) !== null) {
            rows.push(row);
        }

        return new Table(rows, names, columnTypes, {
            rowNames,
            warningLocation: utils.WARNING_LOCATIONS.columnNamesNotSpecifiedFromCSV,
        });
    }

    static fromJSON(file, { key = null, newline = false, columnTypes = null, rowNames = null } = {}) {
        if (key !== null && newline) {
            throw new ValueError('key and newline may not be specified together.');
        }

        let js;
        if (newline) {
            js = [];
            for (const line of file) {
                js.push(json.loads(line));
            }
        } else {
            js = json.loads(file.read());
        }

        if (js instanceof Map) {
            if (!key) {
                throw new PyError(
                    'When converting a JSON document with a top-level dictionary element, a key must be specified.',
                    'TypeError'
                );
            }
            if (!js.has(key)) throw new KeyError(key);
            js = js.get(key);
        }

        return Table.fromObject(js, { rowNames, columnTypes });
    }

    static fromObject(obj, { rowNames = null, columnTypes = null } = {}) {
        const columnNames = [];
        const rowObjects = [];

        for (const sub of obj) {
            const parsed = parseObject(sub);
            for (const key of parsed.keys()) {
                if (!columnNames.includes(key)) columnNames.push(key);
            }
            rowObjects.push(parsed);
        }

        const rows = rowObjects.map((sub) => columnNames.map((name) => (sub.has(name) ? sub.get(name) : null)));

        return new Table(rows, columnNames, columnTypes, {
            rowNames,
            warningLocation: utils.WARNING_LOCATIONS.columnNamesNotSpecifiedFromObject,
        });
    }

    toCSV(output, options = {}) {
        const kwargs = { lineterminator: '\n', ...options };
        const writer = new csv.Writer(output, kwargs);
        writer.writerow(this._columnNames);

        const csvFuncs = this._columnTypes.map((c) => c.csvify.bind(c));
        for (const row of this._rows) {
            writer.writerow(row.map((d, i) => csvFuncs[i](d)));
        }
    }

    toJSON(output, { key = null, newline = false, indent = null } = {}) {
        if (key !== null && newline) {
            throw new ValueError('key and newline may not be specified together.');
        }
        if (newline && indent !== null) {
            throw new ValueError('newline and indent may not be specified together.');
        }

        const jsonFuncs = this._columnTypes.map((c) => c.jsonify.bind(c));
        const dumpOptions = { ensureAscii: false, indent };

        const dumpJSON = (data) => {
            output.write(json.dumps(data, dumpOptions));
            if (newline) output.write('\n');
        };

        if (key !== null) {
            const keyIndex = this._columnNames.indexOf(key);
            if (keyIndex === -1) throw new KeyError(key);
            const out = new Map();
            for (const row of this._rows) {
                const value = row[keyIndex];
                const k = value instanceof Decimal ? value.normalize().toString() : pyStrValue(value);
                if (out.has(k)) {
                    throw new ValueError(`Value ${k} is not unique in the key column.`);
                }
                const values = new Map();
                this._columnNames.forEach((name, i) => values.set(name, jsonFuncs[i](row[i])));
                out.set(k, values);
            }
            dumpJSON(out);
        } else if (newline) {
            for (const row of this._rows) {
                const values = new Map();
                this._columnNames.forEach((name, i) => values.set(name, jsonFuncs[i](row[i])));
                dumpJSON(values);
            }
        } else {
            const out = [];
            for (const row of this._rows) {
                const values = new Map();
                this._columnNames.forEach((name, i) => values.set(name, jsonFuncs[i](row[i])));
                out.push(values);
            }
            dumpJSON(out);
        }
    }

    orderBy(key, reverse = false) {
        if (this._rows.length === 0) return this._fork(this._rows);

        const keyIsFunction = typeof key === 'function';

        const sortKey = (row) => {
            if (keyIsFunction) return key(row);
            if (Array.isArray(key)) {
                return key.map((n) => (row[n] === null || row[n] === undefined ? utils.NULL_ORDER : row[n]));
            }
            const k = row[key];
            return k === null || k === undefined ? utils.NULL_ORDER : k;
        };

        const decorated = this._rows.map((row, i) => [i, row, sortKey(row)]);
        decorated.sort((a, b) => {
            const c = utils.compareValues(a[2], b[2]);
            if (c !== 0) return reverse ? -c : c;
            return a[0] - b[0];
        });

        return this._fork(decorated.map((d) => d[1]));
    }

    static join(left, rightTable, leftKey = null, rightKey = null, { inner = false, fullOuter = false } = {}) {
        if (rightKey === null) rightKey = leftKey;

        let rightKeyIndices = [];
        let leftData;
        if (leftKey === null) {
            leftData = left._rows.map((_, i) => i);
        } else {
            leftData = left.columnValues(leftKey);
        }

        let rightData;
        if (leftKey === null) {
            rightData = rightTable._rows.map((_, i) => i);
        } else {
            rightData = rightTable.columnValues(rightKey);
            rightKeyIndices = [rightKey];
        }

        const columnNames = left._columnNames.slice();
        const columnTypes = left._columnTypes.slice();

        rightTable._columnNames.forEach((name, i) => {
            if (!fullOuter && rightKeyIndices.includes(i)) return;
            if (left._columnNames.includes(name)) columnNames.push(`${name}2`);
            else columnNames.push(name);
            columnTypes.push(rightTable._columnTypes[i]);
        });

        const rightHash = new Map();
        rightData.forEach((value, i) => {
            const k = hashKey(value);
            if (!rightHash.has(k)) rightHash.set(k, []);
            rightHash.get(k).push(rightTable._rows[i]);
        });

        const rows = [];

        leftData.forEach((leftValue, leftIndex) => {
            const matchingRows = rightHash.get(hashKey(leftValue));
            if (matchingRows && matchingRows.length) {
                for (const rightRow of matchingRows) {
                    const newRow = left._rows[leftIndex].slice();
                    rightRow.forEach((v, k) => {
                        if (rightKeyIndices.includes(k) && !fullOuter) return;
                        newRow.push(v);
                    });
                    rows.push(newRow);
                }
            } else if (!inner) {
                const newRow = left._rows[leftIndex].slice();
                rightTable._columnNames.forEach((_, k) => {
                    if (rightKeyIndices.includes(k) && !fullOuter) return;
                    newRow.push(null);
                });
                rows.push(newRow);
            }
        });

        if (fullOuter) {
            const leftSet = new Set(leftData.map(hashKey));
            rightData.forEach((rightValue, rightIndex) => {
                if (leftSet.has(hashKey(rightValue))) return;
                const newRow = new Array(left._columnNames.length).fill(null).concat(rightTable._rows[rightIndex]);
                rows.push(newRow);
            });
        }

        return new Table(rows, columnNames, columnTypes, { isFork: true });
    }

    printTable({
        maxRows = 20,
        maxColumns = 6,
        output,
        maxColumnWidth = 20,
        locale = null,
        maxPrecision = 3,
    } = {}) {
        if (maxRows === null || maxRows === undefined) maxRows = this._rows.length;
        if (maxColumns === null || maxColumns === undefined) maxColumns = this._columnNames.length;
        if (maxPrecision === null || maxPrecision === undefined) maxPrecision = Infinity;

        const ellipsis = config.getOption('ellipsis_chars');
        const truncation = config.getOption('text_truncation_chars');
        const lenTruncation = truncation.length;
        const hLine = config.getOption('horizontal_line_char');
        const vLine = config.getOption('vertical_line_char');
        const useLocale = locale || config.getOption('default_locale');

        const rowsTruncated = maxRows < this._rows.length;
        const columnsTruncated = maxColumns < this._columnNames.length;

        const columnNames = [];
        for (const columnName of this._columnNames.slice(0, maxColumns)) {
            if (maxColumnWidth !== null && plen(columnName) > maxColumnWidth) {
                columnNames.push(pslice(columnName, 0, maxColumnWidth - lenTruncation) + truncation);
            } else {
                columnNames.push(columnName);
            }
        }

        if (columnsTruncated) columnNames.push(ellipsis);

        const widths = columnNames.map((n) => plen(n));
        const numberFormatters = [];
        const formattedData = [];

        for (let i = 0; i < this._columnTypes.length; i++) {
            if (i >= maxColumns) break;
            const columnType = this._columnTypes[i];
            if (columnType instanceof types.Number) {
                let maxPlaces = utils.maxPrecision(this.columnValues(i).slice(0, maxRows));
                let addEllipsis = false;
                if (maxPlaces > maxPrecision) {
                    addEllipsis = true;
                    maxPlaces = maxPrecision;
                }
                numberFormatters.push(utils.makeNumberFormatter(maxPlaces, addEllipsis, config));
            } else {
                numberFormatters.push(null);
            }
        }

        for (let i = 0; i < this._rows.length; i++) {
            if (i >= maxRows) break;
            const row = this._rows[i];
            const formattedRow = [];

            for (let j = 0; j < row.length; j++) {
                let v = row[j];
                if (j >= maxColumns) {
                    v = ellipsis;
                } else if (v === null || v === undefined) {
                    v = '';
                } else if (numberFormatters[j] !== null && numberFormatters[j] !== undefined && !v.isInfinity()) {
                    v = babel.formatDecimal(v, numberFormatters[j], useLocale);
                } else {
                    v = pyStrValue(v).split('\n').join('\u21b5');
                }

                if (maxColumnWidth !== null && plen(v) > maxColumnWidth) {
                    v = pslice(v, 0, maxColumnWidth - lenTruncation) + truncation;
                }

                if (plen(v) > widths[j]) widths[j] = plen(v);

                formattedRow.push(v);

                if (j >= maxColumns) break;
            }

            formattedData.push(formattedRow);
        }

        const write = (line) => output.write(line + '\n');

        const writeRow = (formattedRow) => {
            const rowOutput = [];
            formattedRow.forEach((d, j) => {
                if (this._columnTypes[j] instanceof types.Text) {
                    rowOutput.push(' ' + d + ' '.repeat(Math.max(0, widths[j] - plen(d))) + ' ');
                } else {
                    rowOutput.push(' ' + ' '.repeat(Math.max(0, widths[j] - plen(d))) + d + ' ');
                }
            });
            write(`${vLine}${rowOutput.join(vLine)}${vLine}`);
        };

        const divider = `${vLine} ${widths.map((w) => hLine.repeat(w)).join(' | ')} ${vLine}`;

        writeRow(columnNames);
        write(divider);

        for (const formattedRow of formattedData) writeRow(formattedRow);

        if (rowsTruncated) writeRow(columnNames.map(() => ellipsis));
    }
}

// agate.utils.parse_object(): flattens nested JSON into path/value pairs.
function parseObject(obj, prefix = '') {
    let iterator;
    if (obj instanceof Map) {
        iterator = [...obj.entries()];
    } else if (Array.isArray(obj)) {
        iterator = obj.map((value, index) => [String(index), value]);
    } else {
        const d = new Map();
        d.set(prefix.replace(/^\/+|\/+$/g, ''), obj);
        return d;
    }

    const d = new Map();
    for (const [key, value] of iterator) {
        const nested = parseObject(value, prefix + String(key) + '/');
        for (const [k, v] of nested) d.set(k, v);
    }
    return d;
}

function hashKey(value) {
    if (value === null || value === undefined) return 'null';
    if (value instanceof Decimal) return 'n:' + value.normalize().toString();
    if (typeof value === 'boolean') return 'b:' + String(value);
    if (typeof value === 'number') return 'n:' + String(value);
    if (typeof value === 'string') return 's:' + value;
    return 'o:' + String(value);
}

function pyStrValue(value) {
    if (value === null || value === undefined) return 'None';
    if (typeof value === 'boolean') return value ? 'True' : 'False';
    return String(value);
}

function plen(s) {
    let count = 0;
    for (const _ of s) count += 1;
    return count;
}

function pslice(s, start, end) {
    return [...s].slice(start, end).join('');
}

function decodeIgnoringErrors(bytes, encoding) {
    // The errors='ignore' handler: skip the bytes the codec rejects.
    let out = '';
    let i = 0;
    while (i < bytes.length) {
        try {
            out += codecs.decode(bytes.slice(i), encoding);
            break;
        } catch (err) {
            if (err.start === undefined) break;
            if (err.start > 0) out += codecs.decode(bytes.slice(i, i + err.start), encoding);
            i += Math.max(err.end, err.start + 1);
        }
    }
    return out;
}

module.exports = { Table, plen, pslice, pyStrValue };
