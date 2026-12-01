// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * Number formatting and parsing primitives that reproduce the behaviour of the
 * Rust standard library, which the original implementation of pastel relied on.
 *
 * The three pieces that matter for byte-identical output are:
 *
 * - `Display for f64` (`{}`): the shortest decimal form that round-trips, never
 *   written in exponential notation, with `inf`/`-inf`/`NaN` for non-finite
 *   values.
 * - `Display for f64` with a precision (`{:.N}`): the exact binary value of the
 *   double rounded to `N` decimals, with ties resolved towards the even digit.
 * - `f64::round` and the `as` casts, which round half away from zero and
 *   saturate instead of wrapping.
 */

const F64_VIEW = new DataView(new ArrayBuffer(8));

const U64_MAX = 18446744073709551615n;

/**
 * Split a finite, non-negative double into an exact `mantissa * 2 ** exponent`.
 *
 * @param {number} value a finite number greater than or equal to zero
 * @returns {{mantissa: bigint, exponent: number}}
 */
function decompose(value) {
  F64_VIEW.setFloat64(0, value);
  const high = F64_VIEW.getUint32(0);
  const low = F64_VIEW.getUint32(4);
  const biasedExponent = (high >>> 20) & 0x7ff;
  let mantissa = (BigInt(high & 0xfffff) << 32n) | BigInt(low);
  let exponent;
  if (biasedExponent === 0) {
    exponent = -1074;
  } else {
    mantissa |= 1n << 52n;
    exponent = biasedExponent - 1075;
  }
  return { mantissa, exponent };
}

/**
 * Compute `round_half_to_even(value * 10 ** decimals)` without any loss of
 * precision, mirroring the exact decimal expansion Rust uses for `{:.N}`.
 *
 * @param {number} value a finite number greater than or equal to zero
 * @param {number} decimals number of decimal places
 * @returns {bigint}
 */
function scaleAndRound(value, decimals) {
  const { mantissa, exponent } = decompose(value);
  const scaled = mantissa * 10n ** BigInt(decimals);
  if (exponent >= 0) {
    return scaled << BigInt(exponent);
  }
  const divisor = 1n << BigInt(-exponent);
  const quotient = scaled / divisor;
  const twiceRemainder = (scaled % divisor) * 2n;
  if (twiceRemainder > divisor || (twiceRemainder === divisor && quotient % 2n === 1n)) {
    return quotient + 1n;
  }
  return quotient;
}

/**
 * Whether a number carries a negative sign, including negative zero.
 *
 * @param {number} value
 * @returns {boolean}
 */
function isNegative(value) {
  return value < 0 || Object.is(value, -0);
}

/**
 * Format a number the way Rust's `{}` does for `f64`.
 *
 * @param {number} value
 * @returns {string}
 */
export function displayFloat(value) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === Infinity) {
    return 'inf';
  }
  if (value === -Infinity) {
    return '-inf';
  }
  const sign = isNegative(value) ? '-' : '';
  const magnitude = Math.abs(value);
  if (magnitude === 0) {
    return `${sign}0`;
  }
  // `toExponential()` without an argument yields the shortest digit string that
  // uniquely identifies the double, which is exactly what Rust prints.
  const parts = /^(\d)(?:\.(\d+))?e([+-]\d+)$/.exec(magnitude.toExponential());
  const digits = parts[1] + (parts[2] ?? '');
  const exponent = Number(parts[3]);
  let text;
  if (exponent >= 0) {
    if (digits.length > exponent + 1) {
      text = `${digits.slice(0, exponent + 1)}.${digits.slice(exponent + 1)}`;
    } else {
      text = digits + '0'.repeat(exponent + 1 - digits.length);
    }
  } else {
    text = `0.${'0'.repeat(-exponent - 1)}${digits}`;
  }
  return sign + text;
}

/**
 * Format a number the way Rust's `{:.precision}` does for `f64`.
 *
 * @param {number} value
 * @param {number} precision number of decimal places
 * @returns {string}
 */
export function fixedFloat(value, precision) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === Infinity) {
    return 'inf';
  }
  if (value === -Infinity) {
    return '-inf';
  }
  const sign = isNegative(value) ? '-' : '';
  let digits = scaleAndRound(Math.abs(value), precision).toString();
  if (precision > 0) {
    if (digits.length <= precision) {
      digits = '0'.repeat(precision - digits.length + 1) + digits;
    }
    const split = digits.length - precision;
    digits = `${digits.slice(0, split)}.${digits.slice(split)}`;
  }
  return sign + digits;
}

/**
 * Format an integer as lowercase hexadecimal, zero padded to `width` digits,
 * like Rust's `{:0width$x}`.
 *
 * @param {number} value
 * @param {number} width
 * @returns {string}
 */
export function hexByte(value, width = 2) {
  return value.toString(16).padStart(width, '0');
}

/**
 * Reproduce the `MaxPrecision` helper of the original: round to at most
 * `precision` decimals but drop trailing zeroes.
 *
 * @param {number} precision
 * @param {number} value
 * @returns {string}
 */
export function maxPrecision(precision, value) {
  const scale = 10 ** precision;
  return displayFloat(round(value * scale) / scale);
}

/**
 * `f64::round`: round half away from zero.
 *
 * @param {number} value
 * @returns {number}
 */
export function round(value) {
  if (!Number.isFinite(value)) {
    return value;
  }
  const rounded = Math.round(Math.abs(value));
  return isNegative(value) ? -rounded : rounded;
}

/**
 * `f64::min`, which returns the other operand when one of them is NaN.
 *
 * @param {number} a
 * @param {number} b
 * @returns {number}
 */
export function fmin(a, b) {
  if (Number.isNaN(a)) {
    return b;
  }
  if (Number.isNaN(b)) {
    return a;
  }
  return a < b ? a : b;
}

/**
 * `f64::max`, which returns the other operand when one of them is NaN.
 *
 * @param {number} a
 * @param {number} b
 * @returns {number}
 */
export function fmax(a, b) {
  if (Number.isNaN(a)) {
    return b;
  }
  if (Number.isNaN(b)) {
    return a;
  }
  return a > b ? a : b;
}

/**
 * Saturating `as` cast from `f64` to an integer range, truncating towards zero
 * and mapping NaN to zero.
 *
 * @param {number} value
 * @param {number} min
 * @param {number} max
 * @returns {number}
 */
function saturatingCast(value, min, max) {
  if (Number.isNaN(value)) {
    return 0;
  }
  if (value <= min) {
    return min;
  }
  if (value >= max) {
    return max;
  }
  return Math.trunc(value);
}

/**
 * `as u8` on an `f64`.
 *
 * @param {number} value
 * @returns {number}
 */
export function asU8(value) {
  return saturatingCast(value, 0, 255);
}

/**
 * `as i32` on an `f64`.
 *
 * @param {number} value
 * @returns {number}
 */
export function asI32(value) {
  return saturatingCast(value, -2147483648, 2147483647);
}

/**
 * `as i64` on an `f64`, used by the ANSI 8-bit range check of the parser.
 *
 * @param {number} value
 * @returns {number}
 */
export function asI64(value) {
  return saturatingCast(value, -9223372036854775808, 9223372036854775807);
}

/**
 * `f64::powi`: the exact sequence of multiplications LLVM expands `powi` into,
 * so that the floating point rounding matches the original.
 *
 * @param {number} base
 * @param {number} exponent a non-negative integer
 * @returns {number}
 */
export function powi(base, exponent) {
  let remaining = exponent;
  let square = base;
  let result = null;
  while (remaining > 0) {
    if (remaining & 1) {
      result = result === null ? square : result * square;
    }
    square = square * square;
    remaining >>= 1;
  }
  return result === null ? 1 : result;
}

/**
 * Parse a string like Rust's `str::parse::<f64>()`.
 *
 * @param {string} text
 * @returns {number|null} the parsed value, or `null` when the input is invalid
 */
export function parseFloatStrict(text) {
  const match = /^([+-]?)(?:(inf(?:inity)?)|(nan)|((?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?))$/i.exec(
    text,
  );
  if (match === null) {
    return null;
  }
  if (match[2] !== undefined) {
    return match[1] === '-' ? -Infinity : Infinity;
  }
  if (match[3] !== undefined) {
    return NaN;
  }
  return Number(match[1] + match[4]);
}

/**
 * Parse a string like Rust's `str::parse::<usize>()` on a 64-bit target.
 *
 * @param {string} text
 * @returns {number|null} the parsed value, or `null` when the input is invalid
 */
export function parseUsize(text) {
  if (!/^\+?[0-9]+$/.test(text)) {
    return null;
  }
  const value = BigInt(text.startsWith('+') ? text.slice(1) : text);
  if (value > U64_MAX) {
    return null;
  }
  return Number(value);
}
