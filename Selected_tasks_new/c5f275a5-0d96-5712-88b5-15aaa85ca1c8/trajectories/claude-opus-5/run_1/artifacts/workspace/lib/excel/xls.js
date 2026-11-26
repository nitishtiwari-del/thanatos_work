'use strict';
// Reading XLS (BIFF) workbooks the way xlrd 2.0.2 does, and converting them to
// agate tables the way agate-excel does.

const { OleFile } = require('./ole.js');
const { Table } = require('../agate/table.js');
const types = require('../agate/types.js');
const codecs = require('../py/codecs.js');
const { PyDate, PyDateTime, PyTime, PyTimeDelta, fromOrdinal, toOrdinal } = require('../py/datetime.js');
const { pyFloat, PyFloat } = require('../py/float.js');
const { PyError, ValueError, IndexError } = require('../py/errors.js');

// xlrd cell types
const XL_CELL_EMPTY = 0;
const XL_CELL_TEXT = 1;
const XL_CELL_NUMBER = 2;
const XL_CELL_DATE = 3;
const XL_CELL_BOOLEAN = 4;
const XL_CELL_ERROR = 5;
const XL_CELL_BLANK = 6;

class XLRDError extends PyError {
    constructor(msg) {
        super(msg);
        this.pyName = 'XLRDError';
    }
}

const BUILTIN_FORMATS = {
    0x00: 'General', 0x01: '0', 0x02: '0.00', 0x03: '#,##0', 0x04: '#,##0.00', 0x05: '$#,##0_);($#,##0)',
    0x06: '$#,##0_);[Red]($#,##0)', 0x07: '$#,##0.00_);($#,##0.00)', 0x08: '$#,##0.00_);[Red]($#,##0.00)',
    0x09: '0%', 0x0a: '0.00%', 0x0b: '0.00E+00', 0x0c: '# ?/?', 0x0d: '# ??/??', 0x0e: 'm/d/yy',
    0x0f: 'd-mmm-yy', 0x10: 'd-mmm', 0x11: 'mmm-yy', 0x12: 'h:mm AM/PM', 0x13: 'h:mm:ss AM/PM',
    0x14: 'h:mm', 0x15: 'h:mm:ss', 0x16: 'm/d/yy h:mm', 0x25: '#,##0_);(#,##0)',
    0x26: '#,##0_);[Red](#,##0)', 0x27: '#,##0.00_);(#,##0.00)', 0x28: '#,##0.00_);[Red](#,##0.00)',
    0x29: '_(* #,##0_);_(* (#,##0);_(* "-"_);_(@_)', 0x2a: '_($* #,##0_);_($* (#,##0);_($* "-"_);_(@_)',
    0x2b: '_(* #,##0.00_);_(* (#,##0.00);_(* "-"??_);_(@_)',
    0x2c: '_($* #,##0.00_);_($* (#,##0.00);_($* "-"??_);_(@_)', 0x2d: 'mm:ss', 0x2e: '[h]:mm:ss',
    0x2f: 'mm:ss.0', 0x30: '##0.0E+0', 0x31: '@',
};

// Ranges of "standard" format codes that are dates.
const DATE_FORMAT_RANGES = [[14, 22], [27, 36], [45, 47], [50, 58], [71, 81]];

const NON_DATE_FORMATS = new Set(['0.00E+00', '##0.0E+0', 'General', 'GENERAL', 'general', '@']);
const DATE_CHARS = 'ymdhsYMDHS';
const SKIP_CHARS = '$-+/(): ';
const NUM_CHARS = '0#?';

// xlrd's is_date_format_string()
function isDateFormatString(fmt) {
    let state = 0;
    let s = '';

    for (const c of fmt) {
        if (state === 0) {
            if (c === '"') state = 1;
            else if ('\\_*'.includes(c)) state = 2;
            else if (SKIP_CHARS.includes(c)) continue;
            else s += c;
        } else if (state === 1) {
            if (c === '"') state = 0;
        } else {
            state = 0;
        }
    }

    s = s.replace(/\[[^\]]*\]/g, '');
    if (NON_DATE_FORMATS.has(s)) return false;

    let dateCount = 0;
    let numCount = 0;
    for (const c of s) {
        if (DATE_CHARS.includes(c)) dateCount += 5;
        else if (NUM_CHARS.includes(c)) numCount += 5;
    }

    if (dateCount && !numCount) return true;
    if (numCount && !dateCount) return false;
    return false;
}

function readUnicodeString(buffer, offset, lengthBytes = 2) {
    const charCount = lengthBytes === 2 ? buffer.readUInt16LE(offset) : buffer[offset];
    let pos = offset + lengthBytes;
    const flags = buffer[pos];
    pos += 1;

    let richRuns = 0;
    let farEastSize = 0;
    if (flags & 0x08) {
        richRuns = buffer.readUInt16LE(pos);
        pos += 2;
    }
    if (flags & 0x04) {
        farEastSize = buffer.readUInt32LE(pos);
        pos += 4;
    }

    let text = '';
    if (flags & 0x01) {
        for (let i = 0; i < charCount; i++) {
            text += String.fromCharCode(buffer.readUInt16LE(pos));
            pos += 2;
        }
    } else {
        for (let i = 0; i < charCount; i++) {
            text += String.fromCharCode(buffer[pos]);
            pos += 1;
        }
    }

    pos += richRuns * 4 + farEastSize;

    return { text, end: pos };
}

// Converts an RK value to a number.
function unpackRK(buffer, offset) {
    const rk = buffer.readInt32LE(offset);
    const isInt = (rk & 0x02) !== 0;
    const isDiv100 = (rk & 0x01) !== 0;
    let value;
    if (isInt) {
        value = rk >> 2;
    } else {
        const temp = Buffer.alloc(8);
        temp.writeInt32LE(rk & ~0x03, 4);
        value = temp.readDoubleLE(0);
    }
    return isDiv100 ? value / 100 : value;
}

class Workbook {
    constructor(buffer, { encodingOverride = null } = {}) {
        const ole = new OleFile(buffer);
        let stream;
        if (ole.exists('Workbook')) stream = ole.openStream('Workbook');
        else if (ole.exists('Book')) stream = ole.openStream('Book');
        else throw new XLRDError('No Workbook stream found in OLE file');

        this.stream = stream;
        this.encoding = encodingOverride || 'cp1252';
        this.encodingOverride = encodingOverride;
        this.datemode = 0;
        this.sheets = [];
        this.sharedStrings = [];
        this.formatMap = new Map();
        this.xfTypes = [];
        this._parseGlobals();
    }

    *records(start = 0, end = null) {
        let pos = start;
        const limit = end === null ? this.stream.length : end;
        while (pos + 4 <= limit) {
            const code = this.stream.readUInt16LE(pos);
            const length = this.stream.readUInt16LE(pos + 2);
            const data = this.stream.slice(pos + 4, pos + 4 + length);
            yield { code, data, position: pos };
            pos += 4 + length;
        }
    }

    _parseGlobals() {
        const sstParts = [];
        let inSst = false;

        for (const record of this.records(0)) {
            const { code, data } = record;

            if (code === 0x0085) {
                // BOUNDSHEET
                const position = data.readUInt32LE(0);
                const visibility = data[4];
                const sheetType = data[5];
                const { text } = readUnicodeString(data, 6, 1);
                this.sheets.push({ name: text, position, visibility, sheetType });
                inSst = false;
                continue;
            }

            if (code === 0x0022) {
                this.datemode = data.readUInt16LE(0);
                inSst = false;
                continue;
            }

            if (code === 0x0042) {
                if (!this.encodingOverride) {
                    const codepage = data.readUInt16LE(0);
                    this.encoding = codepageToEncoding(codepage);
                }
                inSst = false;
                continue;
            }

            if (code === 0x041e) {
                // FORMAT
                const key = data.readUInt16LE(0);
                const { text } = readUnicodeString(data, 2, 2);
                this.formatMap.set(key, text);
                inSst = false;
                continue;
            }

            if (code === 0x00e0) {
                // XF
                const formatKey = data.readUInt16LE(2);
                this.xfTypes.push(this._cellTypeFor(formatKey));
                inSst = false;
                continue;
            }

            if (code === 0x00fc) {
                sstParts.push(data);
                inSst = true;
                continue;
            }

            if (code === 0x003c && inSst) {
                sstParts.push(data);
                continue;
            }

            inSst = false;

            if (code === 0x000a) break; // EOF of the globals substream
        }

        if (sstParts.length) this._parseSST(sstParts);
    }

    _cellTypeFor(formatKey) {
        let format = this.formatMap.get(formatKey);
        if (format === undefined) format = BUILTIN_FORMATS[formatKey];
        if (format === undefined) {
            const isStandardDate = DATE_FORMAT_RANGES.some(([lo, hi]) => formatKey >= lo && formatKey <= hi);
            return isStandardDate ? XL_CELL_DATE : XL_CELL_NUMBER;
        }
        return isDateFormatString(format) ? XL_CELL_DATE : XL_CELL_NUMBER;
    }

    _parseSST(parts) {
        // The strings may be split across CONTINUE records, each of which
        // restarts with its own options byte.
        let partIndex = 0;
        let offset = 8; // total strings and unique strings
        const count = parts[0].readUInt32LE(4);

        const ensure = (needed) => {
            while (partIndex < parts.length && offset >= parts[partIndex].length) {
                offset -= parts[partIndex].length;
                partIndex += 1;
                offset = Math.max(offset, 0);
            }
        };

        const readByte = () => {
            ensure(1);
            const value = parts[partIndex][offset];
            offset += 1;
            return value;
        };

        const readUInt16 = () => {
            const lo = readByte();
            const hi = readByte();
            return lo | (hi << 8);
        };

        const readUInt32 = () => {
            return readUInt16() | (readUInt16() << 16);
        };

        for (let i = 0; i < count; i++) {
            if (partIndex >= parts.length) break;
            const charCount = readUInt16();
            let flags = readByte();
            let richRuns = 0;
            let farEastSize = 0;
            if (flags & 0x08) richRuns = readUInt16();
            if (flags & 0x04) farEastSize = readUInt32();

            let text = '';
            let remaining = charCount;
            let wide = Boolean(flags & 0x01);

            while (remaining > 0) {
                ensure(1);
                if (partIndex >= parts.length) break;
                const part = parts[partIndex];
                const available = part.length - offset;

                if (available <= 0) {
                    partIndex += 1;
                    offset = 0;
                    if (partIndex < parts.length) {
                        wide = Boolean(parts[partIndex][0] & 0x01);
                        offset = 1;
                    }
                    continue;
                }

                const charsHere = wide ? Math.min(remaining, Math.floor(available / 2)) : Math.min(remaining, available);
                for (let k = 0; k < charsHere; k++) {
                    if (wide) {
                        text += String.fromCharCode(part.readUInt16LE(offset));
                        offset += 2;
                    } else {
                        text += String.fromCharCode(part[offset]);
                        offset += 1;
                    }
                }
                remaining -= charsHere;

                if (remaining > 0) {
                    partIndex += 1;
                    offset = 0;
                    if (partIndex < parts.length) {
                        wide = Boolean(parts[partIndex][0] & 0x01);
                        offset = 1;
                    }
                }
            }

            // Skip the rich text runs and far east data.
            for (let k = 0; k < richRuns * 4; k++) readByte();
            for (let k = 0; k < farEastSize; k++) readByte();

            this.sharedStrings.push(text);
        }
    }

    get sheetNames() {
        return this.sheets.map((sheet) => sheet.name);
    }

    sheetByIndex(index) {
        if (index < 0 || index >= this.sheets.length) {
            throw new XLRDError(`No sheet at index ${index}`);
        }
        return new Sheet(this, this.sheets[index]);
    }

    sheetByName(name) {
        const index = this.sheetNames.indexOf(name);
        if (index === -1) throw new XLRDError(`No sheet named <'${name}'>`);
        return this.sheetByIndex(index);
    }
}

class Sheet {
    constructor(workbook, info) {
        this.workbook = workbook;
        this.name = info.name;
        this.cells = new Map();
        this.nrows = 0;
        this.ncols = 0;
        this._parse(info.position);
    }

    _set(row, col, type, value) {
        if (!this.cells.has(row)) this.cells.set(row, new Map());
        this.cells.get(row).set(col, { type, value });
        if (row + 1 > this.nrows) this.nrows = row + 1;
        if (col + 1 > this.ncols) this.ncols = col + 1;
    }

    _parse(position) {
        const workbook = this.workbook;
        let pendingFormula = null;

        for (const record of workbook.records(position)) {
            const { code, data } = record;

            switch (code) {
                case 0x000a: // EOF
                    return;
                case 0x00fd: { // LABELSST
                    const row = data.readUInt16LE(0);
                    const col = data.readUInt16LE(2);
                    const index = data.readUInt32LE(6);
                    this._set(row, col, XL_CELL_TEXT, workbook.sharedStrings[index] || '');
                    break;
                }
                case 0x0204: { // LABEL
                    const row = data.readUInt16LE(0);
                    const col = data.readUInt16LE(2);
                    const { text } = readUnicodeString(data, 6, 2);
                    this._set(row, col, XL_CELL_TEXT, text);
                    break;
                }
                case 0x0203: { // NUMBER
                    const row = data.readUInt16LE(0);
                    const col = data.readUInt16LE(2);
                    const xf = data.readUInt16LE(4);
                    const value = data.readDoubleLE(6);
                    this._set(row, col, workbook.xfTypes[xf] || XL_CELL_NUMBER, pyFloat(value));
                    break;
                }
                case 0x027e: { // RK
                    const row = data.readUInt16LE(0);
                    const col = data.readUInt16LE(2);
                    const xf = data.readUInt16LE(4);
                    this._set(row, col, workbook.xfTypes[xf] || XL_CELL_NUMBER, pyFloat(unpackRK(data, 6)));
                    break;
                }
                case 0x00bd: { // MULRK
                    const row = data.readUInt16LE(0);
                    const firstCol = data.readUInt16LE(2);
                    const count = (data.length - 6) / 6;
                    for (let i = 0; i < count; i++) {
                        const xf = data.readUInt16LE(4 + i * 6);
                        const value = pyFloat(unpackRK(data, 6 + i * 6));
                        this._set(row, firstCol + i, workbook.xfTypes[xf] || XL_CELL_NUMBER, value);
                    }
                    break;
                }
                case 0x0205: { // BOOLERR
                    const row = data.readUInt16LE(0);
                    const col = data.readUInt16LE(2);
                    const value = data[6];
                    const isError = data[7];
                    this._set(row, col, isError ? XL_CELL_ERROR : XL_CELL_BOOLEAN, value);
                    break;
                }
                case 0x0201: { // BLANK
                    const row = data.readUInt16LE(0);
                    const col = data.readUInt16LE(2);
                    this._set(row, col, XL_CELL_BLANK, '');
                    break;
                }
                case 0x00be: { // MULBLANK
                    const row = data.readUInt16LE(0);
                    const firstCol = data.readUInt16LE(2);
                    const count = (data.length - 6) / 2;
                    for (let i = 0; i < count; i++) {
                        this._set(row, firstCol + i, XL_CELL_BLANK, '');
                    }
                    break;
                }
                case 0x0006: { // FORMULA
                    const row = data.readUInt16LE(0);
                    const col = data.readUInt16LE(2);
                    const xf = data.readUInt16LE(4);
                    if (data[12] === 0xff && data[13] === 0xff) {
                        const kind = data[6];
                        if (kind === 0) {
                            pendingFormula = { row, col };
                        } else if (kind === 1) {
                            this._set(row, col, XL_CELL_BOOLEAN, data[8]);
                        } else if (kind === 2) {
                            this._set(row, col, XL_CELL_ERROR, data[8]);
                        } else if (kind === 3) {
                            this._set(row, col, XL_CELL_EMPTY, '');
                        }
                    } else {
                        const value = pyFloat(data.readDoubleLE(6));
                        this._set(row, col, workbook.xfTypes[xf] || XL_CELL_NUMBER, value);
                    }
                    break;
                }
                case 0x0207: { // STRING (the cached value of a formula)
                    if (pendingFormula) {
                        const { text } = readUnicodeString(data, 0, 2);
                        this._set(pendingFormula.row, pendingFormula.col, XL_CELL_TEXT, text);
                        pendingFormula = null;
                    }
                    break;
                }
                case 0x0200: { // DIMENSIONS
                    const lastRow = data.readUInt32LE(4);
                    const lastCol = data.readUInt16LE(10);
                    this.nrows = Math.max(this.nrows, lastRow);
                    this.ncols = Math.max(this.ncols, lastCol);
                    break;
                }
                default:
                    break;
            }
        }
    }

    cell(row, col) {
        const rowCells = this.cells.get(row);
        const cell = rowCells ? rowCells.get(col) : undefined;
        return cell === undefined ? { type: XL_CELL_EMPTY, value: '' } : cell;
    }

    colValues(col, start = 0, end = null) {
        const stop = end === null ? this.nrows : Math.min(end, this.nrows);
        const values = [];
        for (let row = start; row < stop; row++) values.push(this.cell(row, col).value);
        return values;
    }

    colTypes(col, start = 0, end = null) {
        const stop = end === null ? this.nrows : Math.min(end, this.nrows);
        const values = [];
        for (let row = start; row < stop; row++) values.push(this.cell(row, col).type);
        return values;
    }
}

function codepageToEncoding(codepage) {
    if (codepage === 1200) return 'utf_16_le';
    if (codepage === 367 || codepage === 20127) return 'ascii';
    if (codepage === 10000) return 'mac_roman';
    return `cp${codepage}`;
}

// xlrd.xldate.xldate_as_datetime()
function xldateAsTuple(value, datemode) {
    const epoch = datemode ? 1462 : 0;
    const days = Math.floor(value) + epoch;
    const fraction = value - Math.floor(value);

    let year;
    let month;
    let day;
    if (days === 0) {
        year = 0;
        month = 0;
        day = 0;
    } else {
        // Excel treats 1900 as a leap year; days before 1 March 1900 shift by one.
        // Excel treats 1900 as a leap year, so days before 1 March 1900 use
        // a different epoch, as xlrd does.
        const ordinal = days >= 60 ? days + 693594 : days + 693595;
        const date = fromOrdinal(ordinal);
        year = date.year;
        month = date.month;
        day = date.day;
    }

    const micros = Math.round(fraction * 86400 * 1e6);
    const totalSeconds = Math.floor(micros / 1e6);
    return [
        year,
        month,
        day,
        Math.floor(totalSeconds / 3600),
        Math.floor((totalSeconds % 3600) / 60),
        totalSeconds % 60,
    ];
}

// agate-excel's helpers
function determineExcelType(cellTypes) {
    const set = new Set(cellTypes);
    set.delete(XL_CELL_EMPTY);
    if (set.size > 1) return XL_CELL_TEXT;
    if (set.size === 0) return XL_CELL_EMPTY;
    return [...set][0];
}

function determineAgateType(excelType) {
    switch (excelType) {
        case XL_CELL_EMPTY:
        case XL_CELL_BOOLEAN:
        case XL_CELL_BLANK:
            return new types.Boolean();
        case XL_CELL_TEXT:
        case XL_CELL_ERROR:
            return new types.Text();
        case XL_CELL_NUMBER:
            return new types.Number();
        case XL_CELL_DATE:
            return new types.DateTime();
        default:
            return new types.Text();
    }
}

function normalizeBooleans(values) {
    return values.map((value) => {
        if (value === null || value === '') return null;
        return Boolean(value);
    });
}

function normalizeDates(values, datemode) {
    const normalized = [];
    let withDate = false;
    let withTime = false;

    for (const v of values) {
        if (!v) {
            normalized.push(null);
            continue;
        }
        const tuple = xldateAsTuple(Number(v), datemode);
        if (tuple[3] === 0 && tuple[4] === 0 && tuple[5] === 0) {
            normalized.push(new PyDate(tuple[0], tuple[1], tuple[2]));
            withDate = true;
        } else if (tuple[0] === 0 && tuple[1] === 0 && tuple[2] === 0) {
            normalized.push(new PyTime(tuple[3], tuple[4], tuple[5]));
            withTime = true;
        } else {
            normalized.push(new PyDateTime(tuple[0], tuple[1], tuple[2], tuple[3], tuple[4], tuple[5]));
            withDate = true;
            withTime = true;
        }
    }

    return [normalized, withDate, withTime];
}

function sheetNames(buffer) {
    return new Workbook(buffer).sheetNames;
}

// agate-excel's Table.from_xls()
function fromXLS(buffer, {
    sheet = null,
    skipLines = 0,
    header = true,
    encodingOverride = null,
    rowLimit = null,
    columnTypes = null,
} = {}) {
    const book = new Workbook(buffer, { encodingOverride });

    const multiple = Array.isArray(sheet);
    const sheets = multiple ? sheet : [sheet];

    const tables = new Map();

    for (const s of sheets) {
        let worksheet;
        if (typeof s === 'string') worksheet = book.sheetByName(s);
        else if (typeof s === 'number') worksheet = book.sheetByIndex(s);
        else worksheet = book.sheetByIndex(0);

        const offset = header ? 1 : 0;
        const columnNames = header ? [] : null;
        const columns = [];
        const sheetColumnTypes = [];

        for (let i = 0; i < worksheet.ncols; i++) {
            const start = skipLines + offset;
            const end = rowLimit === null ? null : start + rowLimit;
            let values = worksheet.colValues(i, start, end);
            const cellTypes = worksheet.colTypes(i, start, end);

            const excelType = determineExcelType(cellTypes);
            let agateType = determineAgateType(excelType);

            if (excelType === XL_CELL_BOOLEAN) {
                values = normalizeBooleans(values);
            } else if (excelType === XL_CELL_DATE) {
                const [normalized, withDate, withTime] = normalizeDates(values, book.datemode);
                values = normalized;
                if (!withDate) agateType = new types.TimeDelta();
                if (!withTime) agateType = new types.Date();
            } else if (cellTypes.includes(XL_CELL_DATE)) {
                values = values.map((v, index) =>
                    cellTypes[index] === XL_CELL_DATE ? normalizeDates([v], book.datemode)[0][0] : v
                );
            }

            if (header) {
                const value = worksheet.cell(skipLines, i).value;
                const name = pyStr(value) || null;
                columnNames.push(name);
            }

            columns.push(values);
            sheetColumnTypes.push(agateType);
        }

        const rows = [];
        if (columns.length) {
            for (let i = 0; i < columns[0].length; i++) {
                rows.push(columns.map((c) => c[i]));
            }
        }

        tables.set(
            worksheet.name,
            new Table(rows, columnNames, columnTypes === null ? sheetColumnTypes : columnTypes)
        );
    }

    if (multiple) return tables;
    return [...tables.values()][tables.size - 1];
}

function pyStr(value) {
    if (value === null || value === undefined) return '';
    if (typeof value === 'boolean') return value ? 'True' : 'False';
    if (typeof value === 'number') {
        return Number.isInteger(value) ? `${value}.0` : require('../py/decimal.js').floatRepr(value);
    }
    return String(value);
}

module.exports = { fromXLS, sheetNames, Workbook, isDateFormatString };
