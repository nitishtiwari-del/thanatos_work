/**
 * Java number parsing and printing: `Long.parseLong`, `Integer.parseInt`,
 * `Double.parseDouble`, `Long.toString` and `Double.toString` as JDK 8
 * implements them, including the exact `NumberFormatException` texts.
 */

import { NumberFormatException, NullPointerException } from './exceptions.js';

const LONG_MAX = 9223372036854775807n;
const LONG_MIN = -9223372036854775808n;
const INT_MAX = 2147483647;
const INT_MIN = -2147483648;

const ND = /\p{Nd}/u;

/** `java.lang.String.trim()`: drops leading and trailing chars <= U+0020. */
function javaTrim(s) {
  let start = 0;
  let end = s.length;
  while (start < end && s.charCodeAt(start) <= 0x20) start++;
  while (end > start && s.charCodeAt(end - 1) <= 0x20) end--;
  return s.substring(start, end);
}

/**
 * `java.lang.Character.digit(codePoint, 10)`. Unicode decimal digits come in
 * runs of ten, and contiguous runs are aligned, so the value of a digit is its
 * distance from the start of its contiguous `Nd` region, modulo ten.
 */
function javaDigit(codePoint) {
  if (codePoint >= 0x30 && codePoint <= 0x39) return codePoint - 0x30;
  if (!ND.test(String.fromCodePoint(codePoint))) return -1;
  let start = codePoint;
  while (start > 0 && ND.test(String.fromCodePoint(start - 1))) start--;
  return (codePoint - start) % 10;
}

function forInputString(s) {
  return new NumberFormatException(`For input string: "${s}"`);
}

function parseIntegral(s, limitMin, limitMax) {
  if (s === null || s === undefined) throw new NumberFormatException('null');
  const chars = Array.from(s);
  if (chars.length === 0) throw forInputString(s);
  let negative = false;
  let i = 0;
  const first = chars[0].codePointAt(0);
  if (first < 0x30) {
    if (first === 0x2d) negative = true;
    else if (first !== 0x2b) throw forInputString(s);
    if (chars.length === 1) throw forInputString(s);
    i++;
  }
  let result = 0n;
  const limit = negative ? limitMin : -limitMax;
  for (; i < chars.length; i++) {
    const digit = javaDigit(chars[i].codePointAt(0));
    if (digit < 0) throw forInputString(s);
    result *= 10n;
    if (result < limit + BigInt(digit)) throw forInputString(s);
    result -= BigInt(digit);
  }
  return negative ? result : -result;
}

/** `java.lang.Long.parseLong(String)`, returning a BigInt. */
function parseLong(s) {
  return parseIntegral(s, LONG_MIN, LONG_MAX);
}

/** `java.lang.Integer.parseInt(String)`, returning a Number. */
function parseInt(s) {
  return Number(parseIntegral(s, BigInt(INT_MIN), BigInt(INT_MAX)));
}

const HEX_FLOAT =
  /^([-+])?0[xX]((([0-9a-fA-F]+)\.?)|(([0-9a-fA-F]*)\.([0-9a-fA-F]+)))[pP]([-+])?([0-9]+)[fFdD]?$/;

function parseHexString(s) {
  const m = HEX_FLOAT.exec(s);
  if (!m) throw forInputString(s);
  const sign = m[1] === '-' ? -1 : 1;
  const whole = m[4] !== undefined ? m[4] : m[6];
  const fraction = m[7] !== undefined ? m[7] : '';
  const expSign = m[8] === '-' ? -1 : 1;
  const exponent = expSign * Number(m[9]);
  const mantissa = BigInt(`0x0${whole}${fraction}`);
  if (mantissa === 0n) return sign * 0;
  // Scale with an exact power of two, in steps that cannot overflow or
  // underflow to zero before the final rounding.
  let value = Number(mantissa);
  let scale = exponent - 4 * fraction.length;
  while (scale > 500) {
    value *= 2 ** 500;
    scale -= 500;
  }
  while (scale < -500) {
    value *= 2 ** -500;
    scale += 500;
  }
  return sign * value * 2 ** scale;
}

const DIGIT_0 = 0x30;
const DIGIT_9 = 0x39;

/** `java.lang.Double.parseDouble(String)`. */
function parseDouble(str) {
  if (str === null || str === undefined) throw new NullPointerException();
  const s = javaTrim(str);
  const len = s.length;
  if (len === 0) throw new NumberFormatException('empty String');

  let i = 0;
  let negative = false;
  const firstChar = s.charAt(0);
  if (firstChar === '-') {
    negative = true;
    i++;
  } else if (firstChar === '+') {
    i++;
  }
  const signSeen = i > 0;

  const c0 = s.charAt(i);
  if (c0 === 'N' || c0 === 'I') {
    const target = c0 === 'N' ? 'NaN' : 'Infinity';
    if (s.substring(i) !== target) throw forInputString(s);
    if (c0 === 'N') return NaN;
    return negative ? -Infinity : Infinity;
  }
  if (c0 === '0' && len > i + 1 && (s.charAt(i + 1) === 'x' || s.charAt(i + 1) === 'X')) {
    return parseHexString(s);
  }

  let digits = '';
  let decSeen = false;
  let nLeadZero = 0;
  let nTrailZero = 0;
  let decPt = 0;
  for (; i < len; i++) {
    const c = s.charAt(i);
    if (c === '0') {
      nLeadZero++;
    } else if (c === '.') {
      if (decSeen) throw new NumberFormatException('multiple points');
      decPt = signSeen ? i - 1 : i;
      decSeen = true;
    } else {
      break;
    }
  }
  for (; i < len; i++) {
    const c = s.charAt(i);
    const code = s.charCodeAt(i);
    if (code > DIGIT_0 && code <= DIGIT_9) {
      digits += c;
      nTrailZero = 0;
    } else if (c === '0') {
      digits += c;
      nTrailZero++;
    } else if (c === '.') {
      if (decSeen) throw new NumberFormatException('multiple points');
      decPt = signSeen ? i - 1 : i;
      decSeen = true;
    } else {
      break;
    }
  }
  const nDigits = digits.length - nTrailZero;
  if (nDigits === 0 && nLeadZero === 0) throw forInputString(s);
  let decExp = decSeen ? decPt - nLeadZero : nDigits + nTrailZero;

  if (i < len && (s.charAt(i) === 'e' || s.charAt(i) === 'E')) {
    i++;
    let expSign = 1;
    if (s.charAt(i) === '-') {
      expSign = -1;
      i++;
    } else if (s.charAt(i) === '+') {
      i++;
    } else if (i >= len) {
      // Java indexes past the end here and ends up reporting a format error.
      throw forInputString(s);
    }
    const expAt = i;
    let expVal = 0;
    while (i < len) {
      const code = s.charCodeAt(i);
      if (code >= DIGIT_0 && code <= DIGIT_9) {
        if (expVal < 1e9) expVal = expVal * 10 + (code - DIGIT_0);
        i++;
      } else {
        break;
      }
    }
    if (expAt === i) throw forInputString(s);
    decExp += expSign * expVal;
  }

  if (i < len && (i !== len - 1 || !'fFdD'.includes(s.charAt(i)))) throw forInputString(s);

  if (nDigits === 0) return negative ? -0 : 0;
  const value = Number(`0.${digits.substring(0, nDigits)}e${decExp}`);
  return negative ? -value : value;
}

/**
 * The shortest decimal digit string that round-trips, with the decimal
 * exponent Java's `FloatingDecimal` reports: value = 0.<digits> * 10^decExp.
 */
function shortestDecimal(value) {
  const text = Math.abs(value).toExponential();
  const eIndex = text.indexOf('e');
  const digits = text.substring(0, eIndex).replace('.', '');
  return { digits, decExp: Number(text.substring(eIndex + 1)) + 1 };
}

/** `java.lang.Double.toString(double)`. */
function doubleToString(value) {
  if (Number.isNaN(value)) return 'NaN';
  if (value === Infinity) return 'Infinity';
  if (value === -Infinity) return '-Infinity';
  const negative = value < 0 || Object.is(value, -0);
  const sign = negative ? '-' : '';
  if (value === 0) return `${sign}0.0`;

  const { digits, decExp } = shortestDecimal(value);
  const nDigits = digits.length;
  if (decExp > 0 && decExp < 8) {
    if (nDigits <= decExp) {
      return `${sign}${digits}${'0'.repeat(decExp - nDigits)}.0`;
    }
    return `${sign}${digits.substring(0, decExp)}.${digits.substring(decExp)}`;
  }
  if (decExp <= 0 && decExp > -3) {
    return `${sign}0.${'0'.repeat(-decExp)}${digits}`;
  }
  const mantissa = nDigits > 1 ? `${digits.charAt(0)}.${digits.substring(1)}` : `${digits}.0`;
  const exponent = decExp <= 0 ? `-${-decExp + 1}` : `${decExp - 1}`;
  return `${sign}${mantissa}E${exponent}`;
}

/** Java's `(long)` cast of a double: truncates towards zero and saturates. */
function doubleToLong(value) {
  if (Number.isNaN(value)) return 0;
  if (value >= 9223372036854775807) return 9223372036854775807;
  if (value <= -9223372036854775808) return -9223372036854775808;
  return Math.trunc(value);
}

/** Decimal text of a `long` held in a Number or a BigInt. */
function longToString(value) {
  if (typeof value === 'bigint') return value.toString();
  if (Number.isSafeInteger(value)) return String(value);
  if (!Number.isFinite(value)) return doubleToString(value);
  return BigInt(value).toString();
}

export {
  LONG_MAX,
  LONG_MIN,
  INT_MAX,
  INT_MIN,
  javaTrim,
  javaDigit,
  parseLong,
  parseInt,
  parseDouble,
  shortestDecimal,
  doubleToString,
  doubleToLong,
  longToString,
};
