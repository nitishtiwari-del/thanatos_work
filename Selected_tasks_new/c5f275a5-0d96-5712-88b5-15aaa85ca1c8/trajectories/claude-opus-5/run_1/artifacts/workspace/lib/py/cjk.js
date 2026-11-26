'use strict';
// The multi-byte CJK codecs, driven by decoding tables extracted from CPython.

const fs = require('node:fs');
const path = require('node:path');
const zlib = require('node:zlib');

const { UnicodeDecodeError } = require('./errors.js');

let DATA = null;

function data() {
    if (DATA === null) {
        const raw = zlib.gunzipSync(fs.readFileSync(path.join(__dirname, '..', 'data', 'cjk-codecs.bin.gz')));
        const headerLength = raw.readUInt32LE(0);
        const header = JSON.parse(raw.slice(4, 4 + headerLength).toString('utf8'));
        DATA = { header, blob: raw.slice(4 + headerLength) };
    }
    return DATA;
}

function table(offset) {
    const { blob } = data();
    const start = blob.byteOffset + offset;
    if (start % 4 === 0) return new Uint32Array(blob.buffer, start, 65536);
    // The blob is not aligned for a typed array view; copy the table.
    const copy = Buffer.alloc(65536 * 4);
    blob.copy(copy, 0, offset, offset + copy.length);
    return new Uint32Array(copy.buffer, copy.byteOffset, 65536);
}

function valueToString(value, multi) {
    if (value >= 0x200000) return multi[value - 0x200000];
    return String.fromCodePoint(value);
}

function supports(codec) {
    return codec === 'hz' || Object.prototype.hasOwnProperty.call(data().header.codecs, codec);
}

// The HZ codec: ASCII with ~{ ... ~} switching to GB 2312.
function decodeHZ(buf, name) {
    const { header } = data();
    const entry = header.codecs.gb2312;
    const double = table(entry.double);
    const multi = header.multi;

    let out = '';
    let i = 0;
    let gb = false;

    while (i < buf.length) {
        const b = buf[i];

        if (!gb) {
            if (b === 0x7e) {
                const next = buf[i + 1];
                if (next === undefined) {
                    throw new UnicodeDecodeError(name, buf, i, buf.length, 'incomplete multibyte sequence');
                }
                if (next === 0x7b) {
                    gb = true;
                    i += 2;
                    continue;
                }
                if (next === 0x7e) {
                    out += '~';
                    i += 2;
                    continue;
                }
                if (next === 0x0a) {
                    i += 2;
                    continue;
                }
                throw new UnicodeDecodeError(name, buf, i, i + 2, 'illegal multibyte sequence');
            }
            if (b > 0x7f) {
                throw new UnicodeDecodeError(name, buf, i, i + 1, 'illegal multibyte sequence');
            }
            out += String.fromCharCode(b);
            i += 1;
            continue;
        }

        if (b === 0x7e) {
            const next = buf[i + 1];
            if (next === undefined) {
                throw new UnicodeDecodeError(name, buf, i, buf.length, 'incomplete multibyte sequence');
            }
            if (next === 0x7d) {
                gb = false;
                i += 2;
                continue;
            }
            throw new UnicodeDecodeError(name, buf, i, i + 2, 'illegal multibyte sequence');
        }

        if (b === 0x0a) {
            out += '\n';
            i += 1;
            continue;
        }

        if (i + 1 >= buf.length) {
            throw new UnicodeDecodeError(name, buf, i, buf.length, 'incomplete multibyte sequence');
        }

        const value = double[(b | 0x80) * 256 + (buf[i + 1] | 0x80)];
        if (!value) {
            throw new UnicodeDecodeError(name, buf, i, i + 2, 'illegal multibyte sequence');
        }
        out += valueToString(value, multi);
        i += 2;
    }

    return out;
}

// Decodes a buffer with one of the table-driven CJK codecs.
function decode(buf, codec, name) {
    if (codec === 'hz') return decodeHZ(buf, name);
    const { header } = data();
    const entry = header.codecs[codec];
    const multi = header.multi;
    const single = entry.single;
    const double = table(entry.double);
    const triples = new Map();
    if (entry.triple) {
        for (const [lead, offset] of Object.entries(entry.triple)) {
            triples.set(Number(lead), table(offset));
        }
    }

    let out = '';
    let i = 0;

    while (i < buf.length) {
        const b = buf[i];

        const singleValue = single[b];
        if (singleValue) {
            out += valueToString(singleValue, multi);
            i += 1;
            continue;
        }

        if (i + 1 >= buf.length) {
            // Each codec classifies a lone lead byte its own way.
            if (entry.leadKind[b] === 0) {
                throw new UnicodeDecodeError(name, buf, i, i + 1, 'illegal multibyte sequence');
            }
            throw new UnicodeDecodeError(name, buf, i, buf.length, 'incomplete multibyte sequence');
        }

        if (entry.gb4 && b >= 0x81 && b <= 0xfe && buf[i + 1] >= 0x30 && buf[i + 1] <= 0x39) {
            if (i + 3 >= buf.length) {
                throw new UnicodeDecodeError(name, buf, i, buf.length, 'incomplete multibyte sequence');
            }
            const cp = gb18030FourByte(entry.gb4, buf, i);
            if (cp === null) {
                throw new UnicodeDecodeError(name, buf, i, i + 1, 'illegal multibyte sequence');
            }
            out += String.fromCodePoint(cp);
            i += 4;
            continue;
        }

        const doubleValue = double[b * 256 + buf[i + 1]];
        if (doubleValue) {
            out += valueToString(doubleValue, multi);
            i += 2;
            continue;
        }

        const triple = triples.get(b);
        if (triple) {
            if (i + 2 >= buf.length) {
                throw new UnicodeDecodeError(name, buf, i, buf.length, 'incomplete multibyte sequence');
            }
            const value = triple[buf[i + 1] * 256 + buf[i + 2]];
            if (value) {
                out += valueToString(value, multi);
                i += 3;
                continue;
            }
        }

        throw new UnicodeDecodeError(name, buf, i, i + 1, 'illegal multibyte sequence');
    }

    return out;
}

function gb18030FourByte(ranges, buf, i) {
    const b1 = buf[i] - 0x81;
    const b2 = buf[i + 1] - 0x30;
    const b3 = buf[i + 2] - 0x81;
    const b4 = buf[i + 3] - 0x30;
    if (b1 < 0 || b2 < 0 || b2 > 9 || b3 < 0 || b3 > 125 || b4 < 0 || b4 > 9) return null;

    const linear = ((b1 * 10 + b2) * 126 + b3) * 10 + b4;

    let lo = 0;
    let hi = ranges.length - 1;
    while (lo <= hi) {
        const mid = (lo + hi) >> 1;
        const [start, codePoint, length] = ranges[mid];
        if (linear < start) hi = mid - 1;
        else if (linear >= start + length) lo = mid + 1;
        else return codePoint + (linear - start);
    }
    return null;
}

module.exports = { decode, supports };
