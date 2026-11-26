'use strict';

// Java language level helpers: long arithmetic, the exact number parsing and
// printing of java.lang.{Long,Integer,Double} and the String methods whose
// observable behaviour (including the exceptions they throw) jHiccup relies on.

const {
  numberFormatException,
  illegalArgumentException,
  indexOutOfBoundsException,
  nullPointerException,
} = require('./throwable');

const LONG_MAX = 9223372036854775807n;
const LONG_MIN = -9223372036854775808n;
const INT_MAX = 2147483647;
const INT_MIN = -2147483648;

const toLong = (value) => BigInt.asIntN(64, value);
const toUnsignedLong = (value) => BigInt.asUintN(64, value);

/** Long.numberOfLeadingZeros(long) */
function numberOfLeadingZeros(value) {
  const unsigned = toUnsignedLong(value);
  if (unsigned === 0n) {
    return 64;
  }
  return 64 - unsigned.toString(2).length;
}

/** The result of a Java {@code (long)} cast applied to a double. */
function doubleToLong(value) {
  if (Number.isNaN(value)) {
    return 0n;
  }
  if (value >= 9223372036854775808) {
    return LONG_MAX;
  }
  if (value <= -9223372036854775808) {
    return LONG_MIN;
  }
  return BigInt(Math.trunc(value));
}

/** The result of a Java {@code (int)} cast applied to a double. */
function doubleToInt(value) {
  if (Number.isNaN(value)) {
    return 0;
  }
  if (value >= INT_MAX) {
    return INT_MAX;
  }
  if (value <= INT_MIN) {
    return INT_MIN;
  }
  return Math.trunc(value);
}

/** String.trim(): strips every character with a code point of at most ' '. */
function trim(string) {
  let start = 0;
  let end = string.length;
  while (start < end && string.charCodeAt(start) <= 0x20) {
    start++;
  }
  while (start < end && string.charCodeAt(end - 1) <= 0x20) {
    end--;
  }
  return string.substring(start, end);
}

/** Integer.parseInt(String) */
function parseInt10(string) {
  const value = parseIntegral(string, BigInt(INT_MIN), BigInt(INT_MAX));
  return Number(value);
}

/** Long.parseLong(String) */
function parseLong(string) {
  return parseIntegral(string, LONG_MIN, LONG_MAX);
}

function parseIntegral(string, min, max) {
  if (string === null || string === undefined) {
    throw numberFormatException('null');
  }
  const fail = () => numberFormatException(`For input string: "${string}"`);
  if (!/^[+-]?[0-9]+$/.test(string)) {
    throw fail();
  }
  const value = BigInt(string[0] === '+' ? string.substring(1) : string);
  if (value < min || value > max) {
    throw fail();
  }
  return value;
}

const DECIMAL_FLOAT = '(?:[0-9]+\\.?[0-9]*|\\.[0-9]+)(?:[eE][+-]?[0-9]+)?';
const HEX_FLOAT = '0[xX](?:[0-9a-fA-F]+\\.?[0-9a-fA-F]*|\\.[0-9a-fA-F]+)[pP][+-]?[0-9]+';
const JAVA_DOUBLE = new RegExp(
  `^[+-]?(?:NaN|Infinity|(?:${DECIMAL_FLOAT}|${HEX_FLOAT})[fFdD]?)$`,
);

/** Double.parseDouble(String) */
function parseDouble(string) {
  if (string === null || string === undefined) {
    throw numberFormatException('null');
  }
  const trimmed = trim(string);
  if (trimmed.length === 0) {
    throw numberFormatException('empty String');
  }
  if (!JAVA_DOUBLE.test(trimmed)) {
    throw numberFormatException(`For input string: "${trimmed}"`);
  }
  let body = trimmed;
  let negative = false;
  if (body[0] === '+' || body[0] === '-') {
    negative = body[0] === '-';
    body = body.substring(1);
  }
  if (body === 'NaN') {
    return NaN;
  }
  if (body === 'Infinity') {
    return negative ? -Infinity : Infinity;
  }
  if (/[fFdD]$/.test(body)) {
    body = body.substring(0, body.length - 1);
  }
  const value = /^0[xX]/.test(body) ? parseHexFloat(body) : Number(body);
  return negative ? -value : value;
}

function parseHexFloat(body) {
  const match = /^0[xX]([0-9a-fA-F]*)(?:\.([0-9a-fA-F]*))?[pP]([+-]?[0-9]+)$/.exec(body);
  const whole = match[1] || '';
  const fraction = match[2] || '';
  const digits = whole + fraction;
  const significand = digits.length === 0 ? 0n : BigInt(`0x${digits}`);
  const exponent = Number(match[3]) - 4 * fraction.length;
  return scaleByPowerOfTwo(significand, exponent);
}

/**
 * The double closest to {@code significand * 2^exponent}, with ties resolved to
 * even, which is what both the Java and the ECMAScript conversions produce.
 */
function scaleByPowerOfTwo(significand, exponent) {
  if (significand === 0n) {
    return 0;
  }
  const bits = significand.toString(2).length;
  // Drop as many low bits as needed to fit in a 53 bit significand that is not
  // scaled below the smallest subnormal.
  const shift = Math.max(bits - 53, -1074 - exponent, 0);
  let quotient = significand;
  let scale = exponent;
  if (shift > 0) {
    const drop = BigInt(shift);
    const remainder = significand & ((1n << drop) - 1n);
    quotient = significand >> drop;
    scale += shift;
    const half = 1n << (drop - 1n);
    if (remainder > half || (remainder === half && (quotient & 1n) === 1n)) {
      quotient += 1n;
    }
  }
  return Number(quotient) * Math.pow(2, scale);
}

/** Double.toString(double) */
function doubleToString(value) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === Infinity) {
    return 'Infinity';
  }
  if (value === -Infinity) {
    return '-Infinity';
  }
  if (value === 0) {
    return Object.is(value, -0) ? '-0.0' : '0.0';
  }
  const negative = value < 0;
  const { digits, exponent } = shortestDigits(Math.abs(value));
  let text;
  if (exponent >= -3 && exponent < 7) {
    if (exponent >= 0) {
      let integerPart = digits.substring(0, exponent + 1);
      while (integerPart.length < exponent + 1) {
        integerPart += '0';
      }
      const fraction = digits.substring(exponent + 1);
      text = `${integerPart}.${fraction === '' ? '0' : fraction}`;
    } else {
      text = `0.${'0'.repeat(-exponent - 1)}${digits}`;
    }
  } else {
    const fraction = digits.substring(1);
    text = `${digits[0]}.${fraction === '' ? '0' : fraction}E${exponent}`;
  }
  return negative ? `-${text}` : text;
}

/**
 * The shortest decimal digit string that round-trips, with the decimal
 * exponent of its leading digit (value = 0.digits * 10^(exponent+1)).
 */
function shortestDigits(value) {
  const text = value.toExponential();
  const [mantissa, exponentText] = text.split('e');
  return {
    digits: mantissa.replace('.', ''),
    exponent: Number(exponentText),
  };
}

/** Long.toString(long) / Integer.toString(int) */
function longToString(value) {
  return value.toString();
}

/**
 * String.replaceAll() for a literal pattern, including the {@code $} and
 * {@code \} handling (and failures) of Matcher.appendReplacement().
 */
function replaceAllLiteral(input, pattern, replacement) {
  if (input === null || input === undefined) {
    throw nullPointerException();
  }
  let result = '';
  let index = 0;
  while (index <= input.length - pattern.length) {
    const found = input.indexOf(pattern, index);
    if (found < 0) {
      break;
    }
    result += input.substring(index, found);
    result += expandReplacement(replacement, input.substring(found, found + pattern.length));
    index = found + pattern.length;
    if (pattern.length === 0) {
      break;
    }
  }
  return result + input.substring(index);
}

function expandReplacement(replacement, matched) {
  let result = '';
  let cursor = 0;
  while (cursor < replacement.length) {
    const character = replacement[cursor];
    if (character === '\\') {
      cursor++;
      if (cursor === replacement.length) {
        throw illegalArgumentException('character to be escaped is missing');
      }
      result += replacement[cursor];
      cursor++;
    } else if (character === '$') {
      cursor++;
      if (cursor === replacement.length) {
        throw illegalArgumentException('Illegal group reference: group index is missing');
      }
      const reference = replacement.charCodeAt(cursor) - 0x30;
      if (reference < 0 || reference > 9) {
        throw illegalArgumentException('Illegal group reference');
      }
      cursor++;
      // The patterns used here have no capturing groups, so only group 0 (the
      // whole match) can be referenced; a larger number is never legal.
      if (reference !== 0) {
        throw indexOutOfBoundsException(`No group ${reference}`);
      }
      result += matched;
    } else {
      result += character;
      cursor++;
    }
  }
  return result;
}

/** String.split(regex) with the default limit (trailing empty strings removed). */
function split(string, separator) {
  const parts = string.split(separator);
  while (parts.length > 0 && parts[parts.length - 1] === '') {
    parts.pop();
  }
  return parts;
}

module.exports = {
  LONG_MAX,
  LONG_MIN,
  INT_MAX,
  INT_MIN,
  toLong,
  toUnsignedLong,
  numberOfLeadingZeros,
  doubleToLong,
  doubleToInt,
  trim,
  parseInt10,
  parseLong,
  parseDouble,
  doubleToString,
  shortestDigits,
  longToString,
  replaceAllLiteral,
  split,
  scaleByPowerOfTwo,
};
