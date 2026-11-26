'use strict';
// A reader for DBF files, following dbfread 2.0.7.

const { Table } = require('../agate/table.js');
const codecs = require('../py/codecs.js');
const { PyDate, PyDateTime } = require('../py/datetime.js');
const { ValueError, LookupError, PyError } = require('../py/errors.js');
const { readFileBytes } = require('../py/textio.js');
const { pyFloat } = require('../py/float.js');

const CODEPAGES = {
    0x00: 'ascii', 0x01: 'cp437', 0x02: 'cp850', 0x03: 'cp1252', 0x04: 'mac_roman', 0x08: 'cp865',
    0x09: 'cp437', 0x0a: 'cp850', 0x0b: 'cp437', 0x0d: 'cp437', 0x0e: 'cp850', 0x0f: 'cp437',
    0x10: 'cp850', 0x11: 'cp437', 0x12: 'cp850', 0x13: 'cp932', 0x14: 'cp850', 0x15: 'cp437',
    0x16: 'cp850', 0x17: 'cp865', 0x18: 'cp437', 0x19: 'cp437', 0x1a: 'cp850', 0x1b: 'cp437',
    0x1c: 'cp863', 0x1d: 'cp850', 0x1f: 'cp852', 0x22: 'cp852', 0x23: 'cp852', 0x24: 'cp860',
    0x25: 'cp850', 0x26: 'cp866', 0x37: 'cp850', 0x40: 'cp852', 0x4d: 'cp936', 0x4e: 'cp949',
    0x4f: 'cp950', 0x50: 'cp874', 0x57: 'cp1252', 0x58: 'cp1252', 0x59: 'cp1252', 0x64: 'cp852',
    0x65: 'cp866', 0x66: 'cp865', 0x67: 'cp861', 0x6a: 'cp737', 0x6b: 'cp857', 0x78: 'cp950',
    0x79: 'cp949', 0x7a: 'cp936', 0x7b: 'cp932', 0x7c: 'cp874', 0x7d: 'cp1255', 0x7e: 'cp1256',
    0xc8: 'cp1250', 0xc9: 'cp1251', 0xca: 'cp1254', 0xcb: 'cp1253', 0x96: 'mac_cyrillic',
    0x97: 'mac_latin2', 0x98: 'mac_greek',
};

function stripBytes(buf, chars) {
    let start = 0;
    let end = buf.length;
    while (start < end && chars.includes(buf[start])) start += 1;
    while (end > start && chars.includes(buf[end - 1])) end -= 1;
    return buf.slice(start, end);
}

const WHITESPACE = [0x20, 0x09, 0x0a, 0x0d, 0x0b, 0x0c];

class DBF {
    constructor(filename, { encoding = null } = {}) {
        this.filename = filename;
        this.bytes = readFileBytes(filename);
        this.encoding = encoding;
        this.fields = [];
        this.fieldNames = [];
        this._readHeader();
        this._readFieldHeaders();
        this.records = this._readRecords();
    }

    _readHeader() {
        const b = this.bytes;
        this.dbversion = b[0];
        this.numrecords = b.readUInt32LE(4);
        this.headerlen = b.readUInt16LE(8);
        this.recordlen = b.readUInt16LE(10);
        this.languageDriver = b[29];

        if (this.encoding === null) {
            const encoding = CODEPAGES[this.languageDriver];
            this.encoding = encoding === undefined ? 'ascii' : encoding;
        }
    }

    _decodeText(data) {
        return codecs.decode(data, this.encoding);
    }

    _readFieldHeaders() {
        const b = this.bytes;
        let pos = 32;
        for (;;) {
            const sep = b[pos];
            if (sep === 0x0d || sep === 0x0a || sep === undefined) break;

            const raw = b.slice(pos, pos + 32);
            const field = {
                name: this._decodeText(raw.slice(0, raw.indexOf(0) === -1 ? 11 : Math.min(raw.indexOf(0), 11))),
                type: String.fromCharCode(raw[11]),
                length: raw[16],
                decimalCount: raw[17],
            };

            if (field.type === 'C') {
                field.length |= field.decimalCount << 8;
                field.decimalCount = 0;
            }

            this.fieldNames.push(field.name);
            this.fields.push(field);
            pos += 32;
        }
    }

    _readRecords() {
        const b = this.bytes;
        let pos = this.headerlen;
        const records = [];

        for (;;) {
            if (pos >= b.length) break;
            const sep = b[pos];
            pos += 1;

            if (sep === 0x20) {
                const values = [];
                for (const field of this.fields) {
                    const data = b.slice(pos, pos + field.length);
                    pos += field.length;
                    values.push(this._parseField(field, data));
                }
                records.push(values);
            } else if (sep === 0x1a) {
                break;
            } else {
                pos += this.recordlen - 1;
            }
        }

        return records;
    }

    _parseField(field, data) {
        switch (field.type) {
            case 'C':
                return this._decodeText(stripBytes(data, [0x00, 0x20]));
            case 'D': {
                const text = data.toString('latin1');
                const year = parseInt(text.slice(0, 4), 10);
                const month = parseInt(text.slice(4, 6), 10);
                const day = parseInt(text.slice(6, 8), 10);
                if (Number.isNaN(year) || Number.isNaN(month) || Number.isNaN(day) || month < 1 || month > 12) {
                    if (stripBytes(data, [0x20, 0x30]).length === 0) return null;
                    throw new ValueError(`invalid date ${JSON.stringify(text)}`);
                }
                return new PyDate(year, month, day);
            }
            case 'F': {
                const stripped = stripBytes(stripBytes(data, WHITESPACE), [0x2a]);
                if (stripped.length === 0) return null;
                return pyFloat(parseFloat(stripped.toString('latin1')));
            }
            case 'I':
                return data.readInt32LE(0);
            case 'L': {
                const ch = data.toString('latin1');
                if ('TtYy'.includes(ch) && ch.length === 1) return true;
                if ('FfNn'.includes(ch) && ch.length === 1) return false;
                if (ch === '?' || ch === ' ') return null;
                throw new ValueError(`Illegal value for logical field: ${JSON.stringify(ch)}`);
            }
            case 'N': {
                const stripped = stripBytes(stripBytes(data, WHITESPACE), [0x2a]);
                const text = stripped.toString('latin1');
                if (/^[-+]?\d+$/.test(text)) return parseInt(text, 10);
                if (text.trim() === '') return null;
                return pyFloat(parseFloat(text.replace(',', '.')));
            }
            case 'O':
                return pyFloat(data.readDoubleLE(0));
            case 'T': {
                if (data.toString('latin1').trim() === '') return null;
                const day = data.readUInt32LE(0);
                const msec = data.readUInt32LE(4);
                if (day === 0) return null;
                const offset = 1721425;
                const ordinal = day - offset;
                const date = PyDate.fromOrdinal(ordinal);
                const hour = Math.floor(msec / 3600000);
                const minute = Math.floor((msec % 3600000) / 60000);
                const second = Math.floor((msec % 60000) / 1000);
                const microsecond = (msec % 1000) * 1000;
                return new PyDateTime(date.year, date.month, date.day, hour, minute, second, microsecond);
            }
            case '0':
                return data;
            default:
                throw new ValueError(`Unknown field type: '${field.type}'`);
        }
    }
}

function fromDBF(filename, { encoding = null } = {}) {
    const dbf = new DBF(filename, { encoding });
    return new Table(dbf.records, dbf.fieldNames);
}

module.exports = { fromDBF, DBF };
