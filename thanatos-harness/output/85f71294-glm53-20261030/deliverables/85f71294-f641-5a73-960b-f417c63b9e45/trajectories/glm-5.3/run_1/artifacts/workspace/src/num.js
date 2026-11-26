/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

/**
 * Exact decimal representation of a finite double: the shortest string of
 * digits that reads back as the same double, never in exponent form, the way
 * Rust's `{}` formatting prints a float.
 *
 * @param {number} x
 * @returns {string}
 */
export function displayF64(x) {
  if (Number.isNaN(x)) {
    return 'NaN';
  }
  if (!Number.isFinite(x)) {
    return x > 0 ? 'inf' : '-inf';
  }
  if (x === 0) {
    return Object.is(x, -0) ? '-0' : '0';
  }
  const sign = x < 0 ? '-' : '';
  return sign + plain(Number(Math.abs(x)).toString());
}

/**
 * Expand a shortest form decimal string, possibly in exponent form, into plain
 * decimal notation.
 *
 * @param {string} s digits without a sign
 * @returns {string}
 */
function plain(s) {
  const match = /^(\d+)(?:\.(\d*))?(?:e([+-]?\d+))?$/.exec(s);
  const digits = match[1] + (match[2] ?? '');
  const exp = (match[3] ? Number(match[3]) : 0) - (match[2] ?? '').length;
  const point = digits.length + exp;
  if (point <= 0) {
    return `0.${'0'.repeat(-point)}${digits}`;
  }
  if (point >= digits.length) {
    return `${digits}${'0'.repeat(point - digits.length)}`;
  }
  return `${digits.slice(0, point)}.${digits.slice(point)}`;
}

/**
 * Format a double with a fixed number of decimals, exactly as Rust's `{:.fix}`
 * formatting does: the exact decimal value of the double rounded half to even,
 * never in exponent form, keeping the sign of negative zero.
 *
 * @param {number} x
 * @param {number} fix number of decimal places
 * @returns {string}
 */
export function formatFixed(x, fix) {
  if (Number.isNaN(x)) {
    return 'NaN';
  }
  if (!Number.isFinite(x)) {
    return x > 0 ? 'inf' : '-inf';
  }
  const sign = x < 0 || Object.is(x, -0) ? '-' : '';
  let scaled = 0n;
  if (x !== 0) {
    const { mantissa, exponent } = decompose(Math.abs(x));
    const numerator = mantissa * 10n ** BigInt(fix);
    const denominator = 1n << BigInt(Math.max(0, -exponent));
    scaled = numerator / denominator;
    const rest = numerator % denominator;
    const twice = rest * 2n;
    if (twice > denominator || (twice === denominator && scaled % 2n === 1n)) {
      scaled += 1n;
    }
    if (exponent > 0) {
      scaled <<= BigInt(exponent);
    }
  }
  const digits = scaled.toString();
  if (fix === 0) {
    return sign + digits;
  }
  const whole = digits.padStart(fix + 1, '0');
  return `${sign}${whole.slice(0, whole.length - fix)}.${whole.slice(whole.length - fix)}`;
}

/**
 * Split a positive finite double into an integral mantissa and a binary
 * exponent, so that the value is mantissa * 2^exponent.
 *
 * @param {number} x
 * @returns {{mantissa: bigint, exponent: number}}
 */
function decompose(x) {
  const bits = new DataView(new ArrayBuffer(8));
  bits.setFloat64(0, x);
  const raw = bits.getBigUint64(0);
  const biasedExponent = Number((raw >> 52n) & 0x7ffn);
  const fraction = raw & 0xfffffffffffffn;
  if (biasedExponent === 0) {
    return { mantissa: fraction, exponent: -1074 };
  }
  return { mantissa: fraction | 0x10000000000000n, exponent: biasedExponent - 1075 };
}

const SPECIAL = /^[+-]?(inf(?:inity)?|nan)$/i;
const NUMBER = /^[+-]?(?:\d+\.?\d*|\.\d+)(?:e[+-]?\d+)?$/i;

/**
 * Parse a string as a double the way Rust's `f64::from_str` does, returning
 * null for anything that is not a number.
 *
 * @param {string} text
 * @returns {number|null}
 */
export function parseF64(text) {
  if (SPECIAL.test(text)) {
    const body = text.replace(/^[+-]/, '').toLowerCase();
    if (body === 'nan') {
      return Number.NaN;
    }
    return text.startsWith('-') ? -Infinity : Infinity;
  }
  if (!NUMBER.test(text)) {
    return null;
  }
  const value = Number(text);
  return value === 0 && text.startsWith('-') ? -0 : value;
}
