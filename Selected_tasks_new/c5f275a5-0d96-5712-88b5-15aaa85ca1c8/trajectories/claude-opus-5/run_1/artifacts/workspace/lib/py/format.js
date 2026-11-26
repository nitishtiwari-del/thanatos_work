'use strict';
// Python's printf-style string formatting (the `%` operator), including the
// exact decimal expansion of floats that CPython produces.

const { Decimal, dec, floatRepr } = require('./decimal.js');
const { ValueError, TypeError_, KeyError, pyRepr } = require('./errors.js');

// Exact decimal digits of a double, as CPython's float formatting produces.
function floatToExact(value) {
    // Returns { sign, digits: string, exponent } with value = 0.digits * 10^exponent
    const buf = Buffer.alloc(8);
    buf.writeDoubleLE(value);
    const bits = buf.readBigUInt64LE();
    const sign = Number(bits >> 63n);
    const rawExp = Number((bits >> 52n) & 0x7ffn);
    const rawMant = bits & 0xfffffffffffffn;

    let mant;
    let exp;
    if (rawExp === 0) {
        mant = rawMant;
        exp = -1074;
    } else {
        mant = rawMant | 0x10000000000000n;
        exp = rawExp - 1075;
    }

    if (mant === 0n) return { sign, int: 0n, scale: 0 };

    // value = mant * 2^exp; express as integer / 10^scale
    let intPart;
    let scale;
    if (exp >= 0) {
        intPart = mant << BigInt(exp);
        scale = 0;
    } else {
        intPart = mant * 5n ** BigInt(-exp);
        scale = -exp;
    }
    return { sign, int: intPart, scale };
}

// Formats a double with `%f` semantics and arbitrary precision.
function formatFixed(value, precision) {
    if (!Number.isFinite(value)) return formatSpecial(value);
    const { sign, int, scale } = floatToExact(Math.abs(value) === 0 ? 0 : value);
    const negative = value < 0 || Object.is(value, -0);

    let digits = int;
    let shift = precision - scale;
    if (shift >= 0) {
        digits *= 10n ** BigInt(shift);
    } else {
        const divisor = 10n ** BigInt(-shift);
        const q = digits / divisor;
        const r = digits % divisor;
        const half = divisor / 2n;
        if (r > half || (r === half && q % 2n === 1n)) digits = q + 1n;
        else digits = q;
    }

    let s = digits.toString();
    if (precision > 0) {
        if (s.length <= precision) s = '0'.repeat(precision - s.length + 1) + s;
        s = s.slice(0, s.length - precision) + '.' + s.slice(s.length - precision);
    }
    return (negative ? '-' : '') + s;
}

function formatSpecial(value) {
    if (Number.isNaN(value)) return 'nan';
    return value > 0 ? 'inf' : '-inf';
}

// Formats a double with `%e` semantics.
function formatExponential(value, precision, upper = false) {
    if (!Number.isFinite(value)) return formatSpecial(value);
    const negative = value < 0 || Object.is(value, -0);
    const abs = Math.abs(value);
    let expDigits;
    let exponent;
    if (abs === 0) {
        expDigits = '0'.repeat(precision + 1);
        exponent = 0;
    } else {
        const { int, scale } = floatToExact(abs);
        const digitsStr = int.toString();
        exponent = digitsStr.length - 1 - scale;
        // Round to precision + 1 significant digits.
        const want = precision + 1;
        let rounded;
        if (digitsStr.length <= want) {
            rounded = digitsStr + '0'.repeat(want - digitsStr.length);
        } else {
            const keep = BigInt(digitsStr.slice(0, want));
            const restStr = digitsStr.slice(want);
            const rest = BigInt(restStr);
            const half = 10n ** BigInt(restStr.length) / 2n;
            let v = keep;
            if (rest > half || (rest === half && keep % 2n === 1n)) v = keep + 1n;
            rounded = v.toString();
            if (rounded.length > want) {
                rounded = rounded.slice(0, want);
                exponent += 1;
            }
        }
        expDigits = rounded;
    }

    let mantissa = expDigits[0];
    if (precision > 0) mantissa += '.' + expDigits.slice(1);
    const e = upper ? 'E' : 'e';
    const expStr = (exponent < 0 ? '-' : '+') + String(Math.abs(exponent)).padStart(2, '0');
    return (negative ? '-' : '') + mantissa + e + expStr;
}

function formatGeneral(value, precision, upper, alt) {
    if (!Number.isFinite(value)) return formatSpecial(value);
    if (precision === 0) precision = 1;
    const expStr = formatExponential(value, precision - 1, upper);
    const exponent = parseInt(expStr.slice(expStr.search(/[eE]/) + 1), 10);
    let out;
    if (exponent < -4 || exponent >= precision) {
        out = expStr;
        if (!alt) out = stripTrailingZeros(out, true);
    } else {
        out = formatFixed(value, Math.max(precision - 1 - exponent, 0));
        if (!alt) out = stripTrailingZeros(out, false);
    }
    return out;
}

function stripTrailingZeros(s, hasExponent) {
    if (hasExponent) {
        const idx = s.search(/[eE]/);
        let mantissa = s.slice(0, idx);
        const rest = s.slice(idx);
        if (mantissa.includes('.')) mantissa = mantissa.replace(/0+$/, '').replace(/\.$/, '');
        return mantissa + rest;
    }
    if (s.includes('.')) return s.replace(/0+$/, '').replace(/\.$/, '');
    return s;
}

function toFloat(value, conversion) {
    if (typeof value === 'number') return value;
    if (value instanceof Decimal) return value.toNumber();
    if (typeof value === 'bigint') return Number(value);
    throw new TypeError_(`must be real number, not ${typeName(value)}`);
}

function toInteger(value, conversion) {
    if (typeof value === 'bigint') return value;
    if (typeof value === 'number') {
        if (Number.isInteger(value)) return BigInt(value);
        throw new TypeError_(`%${conversion} format: a real number is required, not float`);
    }
    if (value instanceof Decimal) {
        const t = value.toIntegralValue('ROUND_DOWN');
        return BigInt(t.toString().split('.')[0]);
    }
    throw new TypeError_(`%${conversion} format: a real number is required, not ${typeName(value)}`);
}

function typeName(value) {
    if (value === null) return 'NoneType';
    if (typeof value === 'string') return 'str';
    if (typeof value === 'boolean') return 'bool';
    if (typeof value === 'number') return Number.isInteger(value) ? 'int' : 'float';
    if (value instanceof Decimal) return 'Decimal';
    if (Array.isArray(value)) return 'list';
    return 'object';
}

function pyStr(value) {
    if (value === null || value === undefined) return 'None';
    if (typeof value === 'boolean') return value ? 'True' : 'False';
    if (typeof value === 'number') return Number.isInteger(value) ? String(value) : floatRepr(value);
    return String(value);
}

const CONVERSIONS = 'diouxXeEfFgGcrsa%b';

// Implements `fmt % values`.
function percentFormat(fmt, values) {
    const isMapping = values !== null && typeof values === 'object' && !Array.isArray(values) &&
        !(values instanceof Decimal);
    const args = Array.isArray(values) ? values : [values];
    let argIndex = 0;

    const nextArg = () => {
        if (argIndex >= args.length) throw new TypeError_('not enough arguments for format string');
        return args[argIndex++];
    };

    let out = '';
    let i = 0;
    while (i < fmt.length) {
        const ch = fmt[i];
        if (ch !== '%') {
            out += ch;
            i += 1;
            continue;
        }
        i += 1;
        if (i >= fmt.length) throw new ValueError('incomplete format');

        // Mapping key
        let key = null;
        if (fmt[i] === '(') {
            let depth = 1;
            let j = i + 1;
            while (j < fmt.length && depth > 0) {
                if (fmt[j] === '(') depth += 1;
                else if (fmt[j] === ')') depth -= 1;
                if (depth > 0) j += 1;
            }
            if (depth > 0) throw new ValueError('incomplete format key');
            key = fmt.slice(i + 1, j);
            i = j + 1;
        }

        // Flags
        let flagMinus = false;
        let flagPlus = false;
        let flagSpace = false;
        let flagZero = false;
        let flagAlt = false;
        for (;;) {
            const c = fmt[i];
            if (c === '-') flagMinus = true;
            else if (c === '+') flagPlus = true;
            else if (c === ' ') flagSpace = true;
            else if (c === '0') flagZero = true;
            else if (c === '#') flagAlt = true;
            else break;
            i += 1;
        }

        // Width
        let width = 0;
        if (fmt[i] === '*') {
            width = Number(toInteger(nextArg(), '*'));
            i += 1;
            if (width < 0) {
                flagMinus = true;
                width = -width;
            }
        } else {
            while (i < fmt.length && fmt[i] >= '0' && fmt[i] <= '9') {
                width = width * 10 + Number(fmt[i]);
                i += 1;
            }
        }

        // Precision
        let precision = null;
        if (fmt[i] === '.') {
            i += 1;
            precision = 0;
            if (fmt[i] === '*') {
                precision = Number(toInteger(nextArg(), '*'));
                i += 1;
            } else {
                while (i < fmt.length && fmt[i] >= '0' && fmt[i] <= '9') {
                    precision = precision * 10 + Number(fmt[i]);
                    i += 1;
                }
            }
        }

        // Length modifiers are accepted and ignored.
        while (i < fmt.length && 'hlL'.includes(fmt[i])) i += 1;

        if (i >= fmt.length) throw new ValueError('incomplete format');
        const conv = fmt[i];
        i += 1;

        if (conv === '%') {
            out += '%';
            continue;
        }

        let value;
        if (key !== null) {
            if (!isMapping) throw new TypeError_('format requires a mapping');
            if (!(key in values)) throw new KeyError(key);
            value = values[key];
        } else {
            if (isMapping && fmt.indexOf('%(') === -1 && args.length === 1 && !Array.isArray(values)) {
                value = values;
                argIndex = 1;
            } else {
                value = nextArg();
            }
        }

        // CPython fetches the argument before it validates the conversion.
        if (!CONVERSIONS.includes(conv)) {
            const cp = conv.codePointAt(0);
            throw new ValueError(
                `unsupported format character '${conv}' (0x${cp.toString(16)}) at index ${i - 1}`
            );
        }

        let body;
        let isNumeric = false;
        let negative = false;

        switch (conv) {
            case 'd':
            case 'i':
            case 'u': {
                const v = toInteger(value, conv);
                negative = v < 0n;
                body = (negative ? -v : v).toString();
                if (precision !== null && body.length < precision) {
                    body = '0'.repeat(precision - body.length) + body;
                }
                isNumeric = true;
                break;
            }
            case 'o':
            case 'x':
            case 'X':
            case 'b': {
                const v = toInteger(value, conv);
                negative = v < 0n;
                const base = conv === 'o' ? 8 : conv === 'b' ? 2 : 16;
                body = (negative ? -v : v).toString(base);
                if (conv === 'X') body = body.toUpperCase();
                if (precision !== null && body.length < precision) {
                    body = '0'.repeat(precision - body.length) + body;
                }
                if (flagAlt) {
                    body = (conv === 'o' ? '0o' : conv === 'b' ? '0b' : conv === 'X' ? '0X' : '0x') + body;
                }
                isNumeric = true;
                break;
            }
            case 'e':
            case 'E': {
                const v = toFloat(value, conv);
                negative = v < 0 || Object.is(v, -0);
                body = formatExponential(Math.abs(v), precision === null ? 6 : precision, conv === 'E');
                isNumeric = true;
                break;
            }
            case 'f':
            case 'F': {
                const v = toFloat(value, conv);
                negative = v < 0 || Object.is(v, -0);
                body = formatFixed(Math.abs(v), precision === null ? 6 : precision);
                isNumeric = true;
                break;
            }
            case 'g':
            case 'G': {
                const v = toFloat(value, conv);
                negative = v < 0 || Object.is(v, -0);
                body = formatGeneral(Math.abs(v), precision === null ? 6 : precision, conv === 'G', flagAlt);
                isNumeric = true;
                break;
            }
            case 'c': {
                if (typeof value === 'string') {
                    if ([...value].length !== 1) throw new TypeError_('%c requires int or char');
                    body = value;
                } else {
                    body = String.fromCodePoint(Number(toInteger(value, 'c')));
                }
                break;
            }
            case 'r':
                body = pyRepr(value);
                if (precision !== null) body = body.slice(0, precision);
                break;
            case 'a':
                body = pyRepr(value);
                if (precision !== null) body = body.slice(0, precision);
                break;
            case 's':
            default:
                body = pyStr(value);
                if (precision !== null) body = body.slice(0, precision);
                break;
        }

        let sign = '';
        if (isNumeric) {
            if (negative) sign = '-';
            else if (flagPlus) sign = '+';
            else if (flagSpace) sign = ' ';
        }

        let padded = sign + body;
        if (padded.length < width) {
            if (flagMinus) padded = padded + ' '.repeat(width - padded.length);
            else if (flagZero && isNumeric) padded = sign + '0'.repeat(width - padded.length) + body;
            else padded = ' '.repeat(width - padded.length) + padded;
        }

        out += padded;
    }

    if (!isMapping && argIndex < args.length && Array.isArray(values)) {
        throw new TypeError_('not all arguments converted during string formatting');
    }

    return out;
}

const PERCENT_RE = /%(?:\((?<key>.*?)\))?(?<modifiers>[-#0-9 +*.hlL]*?)[eEfFgGdiouxXcrs%]/g;

// locale.format_string(). Under the C.UTF-8 locale there is no grouping and
// the decimal point is '.', so each conversion is applied on its own and the
// results are substituted into the format.
function localeFormatString(fmt, value) {
    const percents = [...fmt.matchAll(PERCENT_RE)];
    const newFmt = fmt.replace(PERCENT_RE, '%s');

    const values = [value];
    const newValues = [];
    let i = 0;
    for (const perc of percents) {
        const text = perc[0];
        if (text.endsWith('%')) {
            newValues.push('%');
        } else {
            const starcount = (perc.groups.modifiers || '').split('*').length - 1;
            const args = [values[i], ...values.slice(i + 1, i + 1 + starcount)];
            newValues.push(percentFormat(text, args));
            i += 1 + starcount;
        }
    }

    return percentFormat(newFmt, newValues);
}

module.exports = { percentFormat, localeFormatString, formatFixed, formatExponential, formatGeneral, pyStr };
