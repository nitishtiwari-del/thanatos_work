'use strict';
// Python's codec registry: name normalisation, aliases and the decoders
// csvkit can be asked for with --encoding.

const fs = require('node:fs');
const path = require('node:path');

const { LookupError, UnicodeDecodeError, PyError } = require('./errors.js');
const { isAlnum } = require('./unicodedata.js');

let DATA = null;

function data() {
    if (DATA === null) {
        DATA = JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'data', 'charmaps.json'), 'utf8'));
    }
    return DATA;
}

// encodings.normalize_encoding()
function normalizeEncoding(encoding) {
    const chars = [];
    let punct = false;
    for (const c of encoding) {
        const cp = c.codePointAt(0);
        if (c === '.' || isAlnum(cp)) {
            if (punct && chars.length) chars.push('_');
            if (cp < 128) chars.push(c);
            punct = false;
        } else {
            punct = true;
        }
    }
    return chars.join('');
}

// _PyCodec normalizestring(): lowercase, spaces become underscores.
function normalizeString(encoding) {
    return encoding.toLowerCase().split(' ').join('_');
}

function resolve(encoding) {
    const d = data();
    const normString = normalizeString(encoding);
    const norm = normalizeEncoding(normString);
    const aliased = d.aliases[norm] || d.aliases[norm.split('.').join('_')];
    const candidates = aliased !== undefined ? [aliased, norm] : [norm];
    for (const modname of candidates) {
        if (Object.prototype.hasOwnProperty.call(d.names, modname)) {
            if (!d.text[modname]) {
                throw new LookupError(
                    `${pyQuote(d.names[modname])} is not a text encoding; use codecs.open() to handle arbitrary codecs`
                );
            }
            return modname;
        }
    }
    throw new LookupError(`unknown encoding: ${encoding}`);
}

function pyQuote(s) {
    return `'${s}'`;
}

function canonicalName(modname) {
    return data().names[modname];
}

function decodeCharmap(buf, modname) {
    const table = data().charmap[modname];
    const name = canonicalName(modname);
    let out = '';
    for (let i = 0; i < buf.length; i++) {
        const cp = table[buf[i]];
        if (cp === -1) {
            throw new UnicodeDecodeError(name, buf, i, i + 1, 'character maps to <undefined>');
        }
        out += String.fromCodePoint(cp);
    }
    return out;
}

function decodeAscii(buf) {
    let out = '';
    for (let i = 0; i < buf.length; i++) {
        if (buf[i] > 127) {
            throw new UnicodeDecodeError('ascii', buf, i, i + 1, 'ordinal not in range(128)');
        }
        out += String.fromCharCode(buf[i]);
    }
    return out;
}

function decodeLatin1(buf) {
    let out = '';
    for (let i = 0; i < buf.length; i++) out += String.fromCharCode(buf[i]);
    return out;
}

function decodeUtf8(buf, name = 'utf-8') {
    let out = '';
    let i = 0;
    const n = buf.length;
    while (i < n) {
        const b = buf[i];
        if (b < 0x80) {
            out += String.fromCharCode(b);
            i += 1;
            continue;
        }
        let size;
        let cp;
        let lowerBound;
        if (b >= 0xc2 && b <= 0xdf) {
            size = 2;
            cp = b & 0x1f;
            lowerBound = 0x80;
        } else if (b >= 0xe0 && b <= 0xef) {
            size = 3;
            cp = b & 0x0f;
            lowerBound = 0x800;
        } else if (b >= 0xf0 && b <= 0xf4) {
            size = 4;
            cp = b & 0x07;
            lowerBound = 0x10000;
        } else {
            throw new UnicodeDecodeError(name, buf, i, i + 1, 'invalid start byte');
        }

        for (let k = 1; k < size; k++) {
            if (i + k >= n) {
                throw new UnicodeDecodeError(name, buf, i, i + k, 'unexpected end of data');
            }
            const c = buf[i + k];
            if ((c & 0xc0) !== 0x80) {
                throw new UnicodeDecodeError(name, buf, i, i + k, 'invalid continuation byte');
            }
            cp = (cp << 6) | (c & 0x3f);
        }

        if (cp < lowerBound || (cp >= 0xd800 && cp <= 0xdfff) || cp > 0x10ffff) {
            throw new UnicodeDecodeError(name, buf, i, i + 1, 'invalid continuation byte');
        }

        out += String.fromCodePoint(cp);
        i += size;
    }
    return out;
}

function decodeUtf16(buf, order, name) {
    // order: 'le', 'be' or null, in which case a BOM is required.
    let start = 0;
    let byteOrder = order;
    if (byteOrder === null) {
        if (buf.length >= 2 && buf[0] === 0xff && buf[1] === 0xfe) {
            byteOrder = 'le';
            start = 2;
        } else if (buf.length >= 2 && buf[0] === 0xfe && buf[1] === 0xff) {
            byteOrder = 'be';
            start = 2;
        } else {
            throw new PyError('UTF-16 stream does not start with BOM', 'UnicodeError');
        }
        name = `utf-16-${byteOrder}`;
    }

    let out = '';
    let i = start;
    while (i + 1 < buf.length) {
        const unit = byteOrder === 'le' ? buf[i] | (buf[i + 1] << 8) : (buf[i] << 8) | buf[i + 1];
        if (unit >= 0xd800 && unit <= 0xdbff) {
            if (i + 3 >= buf.length) {
                throw new UnicodeDecodeError(name, buf, i, buf.length, 'unexpected end of data');
            }
            const low = byteOrder === 'le' ? buf[i + 2] | (buf[i + 3] << 8) : (buf[i + 2] << 8) | buf[i + 3];
            if (low < 0xdc00 || low > 0xdfff) {
                throw new UnicodeDecodeError(name, buf, i, i + 2, 'illegal UTF-16 surrogate');
            }
            out += String.fromCharCode(unit, low);
            i += 4;
            continue;
        }
        if (unit >= 0xdc00 && unit <= 0xdfff) {
            throw new UnicodeDecodeError(name, buf, i, i + 2, 'illegal encoding');
        }
        out += String.fromCharCode(unit);
        i += 2;
    }
    if (i !== buf.length) {
        throw new UnicodeDecodeError(name, buf.slice(i), 0, buf.length - i, 'truncated data');
    }
    return out;
}

function decodeUtf32(buf, order, name) {
    let start = 0;
    let byteOrder = order;
    if (byteOrder === null) {
        if (buf.length >= 4 && buf[0] === 0xff && buf[1] === 0xfe && buf[2] === 0 && buf[3] === 0) {
            byteOrder = 'le';
            start = 4;
        } else if (buf.length >= 4 && buf[0] === 0 && buf[1] === 0 && buf[2] === 0xfe && buf[3] === 0xff) {
            byteOrder = 'be';
            start = 4;
        } else {
            // Without a BOM the stream is decoded as little endian.
            byteOrder = 'le';
        }
        name = `utf-32-${byteOrder}`;
    }

    let out = '';
    let i = start;
    while (i + 3 < buf.length) {
        const cp =
            byteOrder === 'le'
                ? buf[i] | (buf[i + 1] << 8) | (buf[i + 2] << 16) | (buf[i + 3] * 0x1000000)
                : buf[i + 3] | (buf[i + 2] << 8) | (buf[i + 1] << 16) | (buf[i] * 0x1000000);
        if (cp > 0x10ffff) {
            throw new UnicodeDecodeError(name, buf, i, i + 4, 'code point not in range(0x110000)');
        }
        if (cp >= 0xd800 && cp <= 0xdfff) {
            throw new UnicodeDecodeError(name, buf, i, i + 4, 'code point in surrogate code point range(0xd800, 0xe000)');
        }
        out += String.fromCodePoint(cp);
        i += 4;
    }
    if (i !== buf.length) {
        throw new UnicodeDecodeError(name, buf.slice(i), 0, buf.length - i, 'truncated data');
    }
    return out;
}

const UTF7_SET_D = /[A-Za-z0-9'(),.:?\-/ \t\n\r]/;

function decodeUtf7(buf, name = 'utf7') {
    let out = '';
    let i = 0;
    while (i < buf.length) {
        const ch = String.fromCharCode(buf[i]);
        if (ch !== '+') {
            if (buf[i] > 127) throw new UnicodeDecodeError(name, buf, i, i + 1, 'unexpected special character');
            out += ch;
            i += 1;
            continue;
        }
        i += 1;
        if (buf[i] === 0x2d) {
            out += '+';
            i += 1;
            continue;
        }
        let b64 = '';
        while (i < buf.length) {
            const c = String.fromCharCode(buf[i]);
            if (/[A-Za-z0-9+/]/.test(c)) {
                b64 += c;
                i += 1;
            } else {
                break;
            }
        }
        if (buf[i] === 0x2d) i += 1;
        const bytes = Buffer.from(b64 + '='.repeat((4 - (b64.length % 4)) % 4), 'base64');
        for (let k = 0; k + 1 < bytes.length; k += 2) {
            out += String.fromCharCode((bytes[k] << 8) | bytes[k + 1]);
        }
    }
    return out;
}

function decodeEscape(buf, raw, name) {
    let out = '';
    let i = 0;
    while (i < buf.length) {
        const b = buf[i];
        if (b !== 0x5c) {
            out += String.fromCharCode(b);
            i += 1;
            continue;
        }
        const next = buf[i + 1];
        const c = next === undefined ? '' : String.fromCharCode(next);
        if (raw && c !== 'u' && c !== 'U') {
            out += '\\';
            i += 1;
            continue;
        }
        i += 2;
        switch (c) {
            case 'n': out += '\n'; break;
            case 't': out += '\t'; break;
            case 'r': out += '\r'; break;
            case '\\': out += '\\'; break;
            case "'": out += "'"; break;
            case '"': out += '"'; break;
            case 'a': out += '\x07'; break;
            case 'b': out += '\b'; break;
            case 'f': out += '\f'; break;
            case 'v': out += '\v'; break;
            case '0': out += '\0'; break;
            case 'x':
            case 'u':
            case 'U': {
                const len = c === 'x' ? 2 : c === 'u' ? 4 : 8;
                const hex = buf.slice(i, i + len).toString('latin1');
                if (!/^[0-9a-fA-F]+$/.test(hex) || hex.length < len) {
                    throw new UnicodeDecodeError(name, buf, i - 2, i, `truncated \\${c}XXXX escape`);
                }
                out += String.fromCodePoint(parseInt(hex, 16));
                i += len;
                break;
            }
            default:
                out += '\\' + c;
                break;
        }
    }
    return out;
}

// RFC 3492 punycode decoding, after the ASCII codec has accepted the input.
function punycodeDecodeLabel(input) {
    const base = 36;
    const tmin = 1;
    const tmax = 26;
    const skew = 38;
    const damp = 700;
    const initialBias = 72;
    const initialN = 128;

    let output = [];
    const delimiter = input.lastIndexOf('-');
    let index = 0;

    if (delimiter > 0) {
        for (const ch of input.slice(0, delimiter)) output.push(ch.codePointAt(0));
        index = delimiter + 1;
    }

    let n = initialN;
    let i = 0;
    let bias = initialBias;

    while (index < input.length) {
        const oldi = i;
        let w = 1;
        for (let k = base; ; k += base) {
            if (index >= input.length) throw new PyError('Invalid input', 'UnicodeError');
            const code = input.charCodeAt(index);
            index += 1;
            let digit;
            if (code >= 48 && code <= 57) digit = code - 22;
            else if (code >= 65 && code <= 90) digit = code - 65;
            else if (code >= 97 && code <= 122) digit = code - 97;
            else throw new PyError('Invalid input', 'UnicodeError');
            i += digit * w;
            const t = k <= bias ? tmin : k >= bias + tmax ? tmax : k - bias;
            if (digit < t) break;
            w *= base - t;
        }

        const out = output.length + 1;
        let delta = oldi === 0 ? Math.floor((i - oldi) / damp) : Math.floor((i - oldi) / 2);
        delta += Math.floor(delta / out);
        let k = 0;
        while (delta > ((base - tmin) * tmax) / 2) {
            delta = Math.floor(delta / (base - tmin));
            k += base;
        }
        bias = k + Math.floor(((base - tmin + 1) * delta) / (delta + skew));

        n += Math.floor(i / out);
        i %= out;
        output.splice(i, 0, n);
        i += 1;
    }

    return output.map((cp) => String.fromCodePoint(cp)).join('');
}

function decodePunycode(buf) {
    return punycodeDecodeLabel(decodeAscii(buf));
}

function decodeIdna(buf) {
    const text = decodeAscii(buf);
    return text
        .split('.')
        .map((label) => (label.toLowerCase().startsWith('xn--') ? punycodeDecodeLabel(label.slice(4)) : label))
        .join('.');
}

// Decodes a Buffer using the named Python codec.
function decode(buf, encoding) {
    const modname = resolve(encoding);
    const name = canonicalName(modname);

    switch (modname) {
        case 'ascii':
            return decodeAscii(buf);
        case 'latin_1':
        case 'iso8859_1':
            return decodeLatin1(buf);
        case 'utf_8':
            return decodeUtf8(buf);
        case 'utf_8_sig':
            // The BOM is skipped and the rest is decoded by the utf-8 codec,
            // which is the name its errors report.
            if (buf.length >= 3 && buf[0] === 0xef && buf[1] === 0xbb && buf[2] === 0xbf) {
                return decodeUtf8(buf.slice(3));
            }
            return decodeUtf8(buf);
        case 'utf_16':
            return decodeUtf16(buf, null, name);
        case 'utf_16_le':
            return decodeUtf16(buf, 'le', name);
        case 'utf_16_be':
            return decodeUtf16(buf, 'be', name);
        case 'utf_32':
            return decodeUtf32(buf, null, name);
        case 'utf_32_le':
            return decodeUtf32(buf, 'le', name);
        case 'utf_32_be':
            return decodeUtf32(buf, 'be', name);
        case 'utf_7':
            return decodeUtf7(buf, 'utf7');
        case 'idna':
            return decodeIdna(buf);
        case 'punycode':
            return decodePunycode(buf);
        case 'unicode_escape':
            return decodeEscape(buf, false, name);
        case 'raw_unicode_escape':
            return decodeEscape(buf, true, name);
        case 'undefined':
            throw new PyError('undefined encoding', 'UnicodeError');
        default: {
            if (data().charmap[modname]) return decodeCharmap(buf, modname);
            const cjk = require('./cjk.js');
            if (cjk.supports(modname)) return cjk.decode(buf, modname, name);
            throw new LookupError(`unknown encoding: ${encoding}`);
        }
    }
}

// Validates an encoding name the way codecs.lookup() does.
function lookup(encoding) {
    return resolve(encoding);
}

module.exports = { decode, lookup, canonicalName, normalizeEncoding };
