'use strict';

import { NumberFormatException } from './longmath.js';

// Java-compatible double parsing and printing.

const POWER_OF_TEN = [
  1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12, 1e13,
  1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
];

function fitsInLongDigits(digits, exp) {
  // Rough guard used only for the fast path of Double.toString (unused for now).
  return digits.length + exp <= 19;
}

// ---------------------------------------------------------------------------
// Double.toString(double) -- Java's shortest round-trip representation.
// Java's rules: if 10^-3 <= |d| < 10^7, decimal form; otherwise "computerized
// scientific notation" with a single nonzero digit before the '.' and an "E"
// exponent (no '+' sign, always at least one fraction digit).
// ---------------------------------------------------------------------------
export function doubleToString(d) {
  if (Number.isNaN(d)) return 'NaN';
  if (d === Infinity) return 'Infinity';
  if (d === -Infinity) return '-Infinity';
  if (d === 0) return Object.is(d, -0) ? '-0.0' : '0.0';

  // Get the shortest round-trip digits via Number -> String, which gives the
  // shortest representation that round-trips (same property Java relies on).
  let s = String(d);
  // ECMAScript's Number::toString uses exponential form when exponent is outside
  // [-7, 20] (and may produce forms Java never does). Normalize:
  let neg = false;
  if (s[0] === '-') { neg = true; s = s.slice(1); }
  let digits;
  let exp10; // position of the decimal point relative to the first digit
  let eIdx = s.indexOf('e');
  if (eIdx < 0) {
    const dot = s.indexOf('.');
    if (dot < 0) {
      digits = s;
      exp10 = s.length;
    } else {
      digits = s.slice(0, dot) + s.slice(dot + 1);
      exp10 = dot;
    }
  } else {
    const mant = s.slice(0, eIdx);
    const e = parseInt(s.slice(eIdx + 1), 10);
    const dot = mant.indexOf('.');
    if (dot < 0) {
      digits = mant;
      exp10 = mant.length + e;
    } else {
      digits = mant.slice(0, dot) + mant.slice(dot + 1);
      exp10 = dot + e;
    }
  }
  // Strip leading zeros (keep at least one digit) and adjust exponent.
  let lead = 0;
  while (lead < digits.length - 1 && digits[lead] === '0') lead++;
  if (digits[lead] === '0') {
    // All zero digits: value was zero (handled above), defensive.
    return neg ? '-0.0' : '0.0';
  }
  if (lead > 0) {
    digits = digits.slice(lead);
    exp10 -= lead;
  }
  // Strip trailing zeros (keep at least one digit).
  let trail = digits.length;
  while (trail > 1 && digits[trail - 1] === '0') trail--;
  digits = digits.slice(0, trail);

  // Determine the decimal exponent of the first significant digit:
  const firstExp = exp10 - 1; // floor(log10(|d|)) for normalized digits
  if (firstExp >= -3 && firstExp < 7) {
    // Plain decimal form.
    let intPart;
    let fracPart;
    if (exp10 <= 0) {
      intPart = '0';
      fracPart = '0'.repeat(-exp10) + digits;
    } else if (exp10 >= digits.length) {
      intPart = digits + '0'.repeat(exp10 - digits.length);
      fracPart = '0';
    } else {
      intPart = digits.slice(0, exp10);
      fracPart = digits.slice(exp10);
    }
    return (neg ? '-' : '') + intPart + '.' + (fracPart.length > 0 ? fracPart : '0');
  }
  // Scientific form: d.dddE<exp>
  let frac = digits.slice(1);
  return (neg ? '-' : '') + digits[0] + '.' + (frac.length > 0 ? frac : '0') + 'E' + String(firstExp);
}

// ---------------------------------------------------------------------------
// Double.parseDouble -- Java's acceptance rules and error messages.
// ---------------------------------------------------------------------------
export function parseDouble(str) {
  const original = String(str);
  const s = javaTrim(original);
  if (s.length === 0) {
    throw new NumberFormatException('empty String');
  }
  let i = 0;
  let negative = false;
  if (s[i] === '+' || s[i] === '-') {
    negative = s[i] === '-';
    i++;
  }
  const rest = s.slice(i);
  if (rest === 'NaN') return NaN;
  if (rest === 'Infinity') return negative ? -Infinity : Infinity;

  if (rest.length > 1 && rest[0] === '0' && (rest[1] === 'x' || rest[1] === 'X')) {
    const m = /^0[xX]([0-9a-fA-F]+(?:\.[0-9a-fA-F]*)?|\.[0-9a-fA-F]+)[pP]([+-]?[0-9]+)$/.exec(rest);
    if (!m) fail(original);
    const v = hexToDouble(m[1], parseInt(m[2], 10));
    return negative ? -v : v;
  }

  // Decimal: Digits . Digits? ExponentPart? FloatSuffix?  |  . Digits ExponentPart? ...
  const m = /^((?:[0-9]+(?:\.[0-9]*)?)|(?:\.[0-9]+))(?:[eE][+-]?[0-9]+)?[fFdD]?$/.exec(rest);
  if (!m) fail(original);
  // Single, correctly rounded conversion of the whole matched text:
  let core = m[1];
  const tail = rest.slice(core.length);
  if (tail.length > 0 && (tail[0] === 'f' || tail[0] === 'F' || tail[0] === 'd' || tail[0] === 'D')) {
    core = core + tail.slice(1);
  } else {
    core = core + tail;
  }
  const value = Number(core);
  return negative ? -value : value;
}

function bitLengthBig(v) {
  let n = 0;
  while (v > 0n) { v >>= 1n; n++; }
  return n;
}

function hexToDouble(mantissa, exp) {
  const dot = mantissa.indexOf('.');
  const intDigits = dot < 0 ? mantissa : mantissa.slice(0, dot);
  const fracDigits = dot < 0 ? '' : mantissa.slice(dot + 1);
  let big = BigInt('0x' + (intDigits === '' ? '0' : intDigits) + fracDigits);
  if (big === 0n) return 0;
  exp -= 4 * fracDigits.length;
  // value = big * 2^exp ; round big to 53 bits (round half to even).
  let L0 = bitLengthBig(big);
  if (L0 > 53) {
    const drop = BigInt(L0 - 53);
    const rem = big & ((1n << drop) - 1n);
    big >>= drop;
    const half = 1n << (drop - 1n);
    if (rem > half || (rem === half && (big & 1n) === 1n)) big += 1n;
  }
  const L2 = bitLengthBig(big);
  const e = exp + (L0 - L2);
  return Number(big) * Math.pow(2, e);
}

function javaTrim(s) {
  let start = 0;
  let end = s.length;
  while (start < end && s.charCodeAt(start) <= 0x20) start++;
  while (end > start && s.charCodeAt(end - 1) <= 0x20) end--;
  return s.slice(start, end);
}

function fail(s) {
  throw new NumberFormatException('For input string: "' + s + '"');
}

export function parseLong(str) {
  const s = String(str);
  if (s === null) throw new NumberFormatException('null');
  const LIMIT = 9223372036854775807n;
  let negative = false;
  let i = 0;
  let limit = -LIMIT;
  if (s.length > 0) {
    const firstChar = s[0];
    if (firstChar < '0') {
      if (firstChar === '-') { negative = true; limit = -(LIMIT + 1n); }
      else if (firstChar !== '+') failLong(s);
      if (s.length === 1) failLong(s);
      i++;
    }
  } else {
    failLong(s);
  }
  const multmin = limit / 10n;
  let result = 0n;
  while (i < s.length) {
    const c = s[i];
    if (c < '0' || c > '9') failLong(s);
    const digit = BigInt(c.charCodeAt(0) - 48);
    if (result < multmin) failLong(s);
    result *= 10n;
    if (result < limit + digit) failLong(s);
    result -= digit;
    i++;
  }
  return negative ? result : -result;
}

function failLong(s) {
  throw new NumberFormatException('For input string: "' + s + '"');
}

export function parseIntJava(str) {
  const s = String(str);
  let negative = false;
  let i = 0;
  let limit = -2147483647;
  const multmin = -214748364;
  if (s.length > 0) {
    const firstChar = s[0];
    if (firstChar < '0') {
      if (firstChar === '-') { negative = true; limit = -2147483648; }
      else if (firstChar !== '+') failLong(s);
      if (s.length === 1) failLong(s);
      i++;
    }
  } else {
    failLong(s);
  }
  let result = 0;
  while (i < s.length) {
    const c = s[i];
    if (c < '0' || c > '9') failLong(s);
    const digit = c.charCodeAt(0) - 48;
    if (result < multmin) failLong(s);
    result *= 10;
    if (result < limit + digit) failLong(s);
    result -= digit;
    i++;
  }
  return negative ? result : -result;
}

// Math.nextAfter(start, direction) for doubles.
export function nextAfter(start, direction) {
  if (Number.isNaN(start) || Number.isNaN(direction)) return NaN;
  if (start === direction) return direction;
  const buf = new DataView(new ArrayBuffer(8));
  const read = (v) => { buf.setFloat64(0, v); return buf.getBigUint64(0); };
  const write = (bits) => { buf.setBigUint64(0, bits); return buf.getFloat64(0); };
  if (start === 0) {
    // Smallest subnormal in the requested direction.
    return direction > 0 ? Number.MIN_VALUE : -Number.MIN_VALUE;
  }
  let bits = read(start);
  if ((start > 0 && direction > start) || (start < 0 && direction < start)) {
    // Move away from zero.
    bits += 1n;
  } else {
    bits -= 1n;
  }
  return write(bits);
}

export function doubleToHexString(d) {
  // Only used in a few diagnostic paths; provided for completeness.
  if (Number.isNaN(d)) return 'NaN';
  if (d === Infinity) return 'Infinity';
  if (d === -Infinity) return '-Infinity';
  const buf = new DataView(new ArrayBuffer(8));
  buf.setFloat64(0, d);
  let bits = buf.getBigUint64(0);
  let negative = '';
  if ((bits >> 63n) & 1n) { negative = '-'; bits &= (1n << 63n) - 1n; }
  let exp = Number((bits >> 52n) & 0x7ffn);
  let frac = bits & ((1n << 52n) - 1n);
  if (exp === 0 && frac === 0n) return negative + '0x0.0p0';
  let digits = [];
  if (exp === 0) {
    // Subnormal: shift until the leading bit of frac is at position 51.
    let shift = 0;
    while ((frac & (1n << 51n)) === 0n) { frac <<= 1n; shift++; }
    exp = -1022 - shift;
    frac &= (1n << 52n) - 1n;
  } else {
    exp -= 1023;
  }
  let hex = frac.toString(16).padStart(13, '0');
  return negative + '0x1.' + hex + 'p' + exp;
}

const ULP_BUF = new DataView(new ArrayBuffer(8));

// Math.ulp(double) as JDK 8 computes it.
export function ulp(d) {
  if (d !== d) return NaN;
  if (!isFinite(d)) return Infinity;
  const a = Math.abs(d);
  if (a === 0) return 4.9e-324; // Double.MIN_VALUE
  ULP_BUF.setFloat64(0, a);
  const exp = Number((ULP_BUF.getBigUint64(0) >> 52n) & 0x7ffn);
  if (exp === 0) return 4.9e-324; // subnormal
  return Math.pow(2, exp - 1075);
}
