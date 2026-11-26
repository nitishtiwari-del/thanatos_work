'use strict';
// Python's json module: ordered output, Python float repr and its error
// messages.

const { Decimal, dec, floatRepr } = require('./decimal.js');
const { PyFloat, pyFloat } = require('./float.js');
const { ValueError, PyError } = require('./errors.js');

class JSONDecodeError extends ValueError {
    constructor(msg, doc, pos) {
        const lineno = countNewlines(doc, pos) + 1;
        const colno = pos - doc.lastIndexOf('\n', pos - 1);
        super(`${msg}: line ${lineno} column ${colno} (char ${pos})`);
        this.pyName = 'JSONDecodeError';
    }
}

function countNewlines(doc, pos) {
    let count = 0;
    for (let i = 0; i < pos; i++) if (doc[i] === '\n') count += 1;
    return count;
}

const ESCAPES = {
    '"': '\\"',
    '\\': '\\\\',
    '\n': '\\n',
    '\r': '\\r',
    '\t': '\\t',
    '\b': '\\b',
    '\f': '\\f',
};

function encodeString(s, ensureAscii) {
    let out = '"';
    for (const ch of s) {
        const cp = ch.codePointAt(0);
        if (ESCAPES[ch] !== undefined) {
            out += ESCAPES[ch];
        } else if (cp < 0x20) {
            out += '\\u' + cp.toString(16).padStart(4, '0');
        } else if (ensureAscii && cp > 0x7e) {
            if (cp > 0xffff) {
                const v = cp - 0x10000;
                const hi = 0xd800 + (v >> 10);
                const lo = 0xdc00 + (v & 0x3ff);
                out += '\\u' + hi.toString(16).padStart(4, '0') + '\\u' + lo.toString(16).padStart(4, '0');
            } else {
                out += '\\u' + cp.toString(16).padStart(4, '0');
            }
        } else {
            out += ch;
        }
    }
    return out + '"';
}

function formatFloat(value) {
    if (Number.isNaN(value)) return 'NaN';
    if (value === Infinity) return 'Infinity';
    if (value === -Infinity) return '-Infinity';
    return floatRepr(value);
}

function isMapping(value) {
    return value instanceof Map || (value !== null && typeof value === 'object' && !Array.isArray(value) &&
        !(value instanceof Decimal) && !(value instanceof PyFloat) && value.constructor === Object);
}

function entriesOf(value) {
    return value instanceof Map ? [...value.entries()] : Object.entries(value);
}

// json.dumps()
function dumps(value, { indent = null, ensureAscii = true, defaultFn = null, sortKeys = false } = {}) {
    // A negative indent still produces newlines, with no indentation.
    const indentWidth = typeof indent === 'number' ? Math.max(indent, 0) : indent;
    const itemSeparator = indent === null || indent === undefined ? ', ' : ',';
    const keySeparator = ': ';

    const encode = (obj, level) => {
        if (obj === null || obj === undefined) return 'null';
        if (typeof obj === 'boolean') return obj ? 'true' : 'false';
        if (obj instanceof PyFloat) return formatFloat(obj.value);
        if (typeof obj === 'number') {
            if (Number.isInteger(obj)) return String(obj);
            return formatFloat(obj);
        }
        if (typeof obj === 'bigint') return obj.toString();
        if (typeof obj === 'string') return encodeString(obj, ensureAscii);

        if (Array.isArray(obj)) {
            if (obj.length === 0) return '[]';
            const newLevel = level + 1;
            const parts = obj.map((item) => encode(item, newLevel));
            if (indent === null || indent === undefined) return '[' + parts.join(itemSeparator) + ']';
            const pad = ' '.repeat(indentWidth * newLevel);
            const closePad = ' '.repeat(indentWidth * level);
            return '[\n' + pad + parts.join(',\n' + pad) + '\n' + closePad + ']';
        }

        if (isMapping(obj)) {
            const entries = entriesOf(obj);
            if (entries.length === 0) return '{}';
            const newLevel = level + 1;
            const parts = entries.map(([k, v]) => encodeString(String(k), ensureAscii) + keySeparator + encode(v, newLevel));
            if (indent === null || indent === undefined) return '{' + parts.join(itemSeparator) + '}';
            const pad = ' '.repeat(indentWidth * newLevel);
            const closePad = ' '.repeat(indentWidth * level);
            return '{\n' + pad + parts.join(',\n' + pad) + '\n' + closePad + '}';
        }

        if (defaultFn) return encode(defaultFn(obj), level);
        throw new PyError(`Object of type ${obj.constructor ? obj.constructor.name : typeof obj} is not JSON serializable`, 'TypeError');
    };

    return encode(value, 0);
}

// json.loads() with object_pairs_hook=OrderedDict and parse_float=Decimal.
function loads(text, { parseFloatAsDecimal = true } = {}) {
    let i = 0;

    const error = (msg, pos) => {
        throw new JSONDecodeError(msg, text, pos === undefined ? i : pos);
    };

    const skipWhitespace = () => {
        while (i < text.length && ' \t\n\r'.includes(text[i])) i += 1;
    };

    const parseValue = () => {
        skipWhitespace();
        if (i >= text.length) error('Expecting value');
        const ch = text[i];
        if (ch === '{') return parseObject();
        if (ch === '[') return parseArray();
        if (ch === '"') return parseString();
        if (text.startsWith('true', i)) {
            i += 4;
            return true;
        }
        if (text.startsWith('false', i)) {
            i += 5;
            return false;
        }
        if (text.startsWith('null', i)) {
            i += 4;
            return null;
        }
        if (text.startsWith('NaN', i)) {
            i += 3;
            return parseFloatAsDecimal ? dec('NaN') : pyFloat(NaN);
        }
        if (text.startsWith('Infinity', i)) {
            i += 8;
            return parseFloatAsDecimal ? dec('Infinity') : pyFloat(Infinity);
        }
        if (text.startsWith('-Infinity', i)) {
            i += 9;
            return parseFloatAsDecimal ? dec('-Infinity') : pyFloat(-Infinity);
        }
        return parseNumber();
    };

    const parseNumber = () => {
        const start = i;
        const m = /^-?(?:0|[1-9]\d*)(\.\d+)?([eE][-+]?\d+)?/.exec(text.slice(i));
        if (!m || m[0] === '') error('Expecting value');
        i += m[0].length;
        const raw = m[0];
        if (m[1] || m[2]) {
            return parseFloatAsDecimal ? dec(raw) : pyFloat(Number(raw));
        }
        const value = Number(raw);
        return Number.isSafeInteger(value) ? value : BigInt(raw);
    };

    const parseString = () => {
        i += 1;
        let out = '';
        for (;;) {
            if (i >= text.length) error('Unterminated string starting at', i);
            const ch = text[i];
            if (ch === '"') {
                i += 1;
                return out;
            }
            if (ch === '\\') {
                i += 1;
                const esc = text[i];
                i += 1;
                switch (esc) {
                    case '"': out += '"'; break;
                    case '\\': out += '\\'; break;
                    case '/': out += '/'; break;
                    case 'b': out += '\b'; break;
                    case 'f': out += '\f'; break;
                    case 'n': out += '\n'; break;
                    case 'r': out += '\r'; break;
                    case 't': out += '\t'; break;
                    case 'u': {
                        const hex = text.slice(i, i + 4);
                        if (!/^[0-9a-fA-F]{4}$/.test(hex)) error('Invalid \\uXXXX escape', i);
                        out += String.fromCharCode(parseInt(hex, 16));
                        i += 4;
                        break;
                    }
                    default:
                        error(`Invalid \\escape: ${esc}`, i - 1);
                }
                continue;
            }
            if (ch.charCodeAt(0) < 0x20) {
                error(`Invalid control character ${JSON.stringify(ch)} at`, i);
            }
            out += ch;
            i += 1;
        }
    };

    const parseObject = () => {
        i += 1;
        const result = new Map();
        skipWhitespace();
        if (text[i] === '}') {
            i += 1;
            return result;
        }
        for (;;) {
            skipWhitespace();
            if (text[i] !== '"') error('Expecting property name enclosed in double quotes');
            const key = parseString();
            skipWhitespace();
            if (text[i] !== ':') error("Expecting ':' delimiter");
            i += 1;
            const value = parseValue();
            result.set(key, value);
            skipWhitespace();
            if (text[i] === ',') {
                i += 1;
                continue;
            }
            if (text[i] === '}') {
                i += 1;
                return result;
            }
            error("Expecting ',' delimiter");
        }
    };

    const parseArray = () => {
        i += 1;
        const result = [];
        skipWhitespace();
        if (text[i] === ']') {
            i += 1;
            return result;
        }
        for (;;) {
            result.push(parseValue());
            skipWhitespace();
            if (text[i] === ',') {
                i += 1;
                continue;
            }
            if (text[i] === ']') {
                i += 1;
                return result;
            }
            error("Expecting ',' delimiter");
        }
    };

    const value = parseValue();
    skipWhitespace();
    if (i < text.length) error('Extra data');
    return value;
}

module.exports = { dumps, loads, JSONDecodeError };
