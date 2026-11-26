// Number formatting and parsing that reproduces the semantics of the Rust
// language runtime used by the original `pastel` implementation.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

const FLOAT64_BUFFER = new DataView(new ArrayBuffer(8));

/**
 * Decompose a finite double into its exact decimal representation.
 *
 * Every binary double is a dyadic rational and therefore has a finite decimal
 * expansion: `value = ±digits / 10^scale`. This is the representation the Rust
 * runtime uses when it formats a float with a fixed number of digits.
 *
 * @param {number} value - finite IEEE-754 double
 * @returns {{ negative: boolean, digits: bigint, scale: number }}
 */
function exactDecimal(value) {
  FLOAT64_BUFFER.setFloat64(0, value);
  const bits = FLOAT64_BUFFER.getBigUint64(0);
  const negative = (bits & 0x8000000000000000n) !== 0n;
  const biasedExponent = Number((bits >> 52n) & 0x7ffn);
  const fraction = bits & 0x000fffffffffffffn;
  let mantissa;
  let exponent;
  if (biasedExponent === 0) {
    mantissa = fraction;
    exponent = -1074;
  } else {
    mantissa = fraction | 0x0010000000000000n;
    exponent = biasedExponent - 1075;
  }
  let digits;
  let scale;
  if (exponent >= 0) {
    digits = mantissa << BigInt(exponent);
    scale = 0;
  } else {
    digits = mantissa * 5n ** BigInt(-exponent);
    scale = -exponent;
  }
  while (scale > 0 && digits % 10n === 0n) {
    digits /= 10n;
    scale -= 1;
  }
  return { negative, digits, scale };
}

/**
 * Format a double with a fixed number of decimal places, like Rust's `{:.N}`
 * format specifiers. Rounding is applied to the exact decimal expansion of the
 * value, with exact ties resolved to even (the behavior of the Rust runtime).
 *
 * @param {number} value - the number to format
 * @param {number} precision - number of decimal places
 * @returns {string}
 */
export function formatFixed(value, precision) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === Number.POSITIVE_INFINITY) {
    return 'inf';
  }
  if (value === Number.NEGATIVE_INFINITY) {
    return '-inf';
  }
  const { negative, digits, scale } = exactDecimal(value);
  let scaled = digits;
  if (scale <= precision) {
    scaled = digits * 10n ** BigInt(precision - scale);
  } else {
    const divisor = 10n ** BigInt(scale - precision);
    const remainder = digits % divisor;
    scaled = digits / divisor;
    const half = divisor / 2n;
    if (remainder > half || (remainder === half && scaled % 2n === 1n)) {
      scaled += 1n;
    }
  }
  let digitsString = scaled.toString();
  if (precision > 0) {
    if (digitsString.length <= precision) {
      digitsString = '0'.repeat(precision - digitsString.length + 1) + digitsString;
    }
    const split = digitsString.length - precision;
    digitsString = `${digitsString.slice(0, split)}.${digitsString.slice(split)}`;
  }
  return negative ? `-${digitsString}` : digitsString;
}

/**
 * Format a double like Rust's `Display` implementation for `f64`: the shortest
 * decimal representation that round-trips to the same value, in positional
 * notation (never scientific notation).
 *
 * @param {number} value - the number to format
 * @returns {string}
 */
export function displayFloat(value) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === Number.POSITIVE_INFINITY) {
    return 'inf';
  }
  if (value === Number.NEGATIVE_INFINITY) {
    return '-inf';
  }
  if (value === 0) {
    return Object.is(value, -0) ? '-0' : '0';
  }
  const negative = value < 0;
  // `Number.prototype.toString` yields the shortest round-tripping digits
  // (the same digits the Rust runtime prints), possibly in exponential form.
  const match = /^(\d+)(?:\.(\d+))?(?:e([+-]\d+))?$/.exec(Math.abs(value).toString());
  if (match === null) {
    return String(value);
  }
  const integral = match[1];
  const fractional = match[2] ?? '';
  const exponent = match[3] ? Number.parseInt(match[3], 10) : 0;
  const allDigits = integral + fractional;
  const digits = allDigits.replace(/^0+(?=\d)/, '');
  // Number of digits before the decimal point: the leading zero that
  // `toString` prints for values below one is not significant.
  const position = integral.length + exponent - (allDigits.length - digits.length);
  let result;
  if (position <= 0) {
    result = `0.${'0'.repeat(-position)}${digits}`;
  } else if (position >= digits.length) {
    result = digits + '0'.repeat(position - digits.length);
  } else {
    result = `${digits.slice(0, position)}.${digits.slice(position)}`;
  }
  return negative ? `-${result}` : result;
}

/**
 * Round to the nearest integer, resolving ties away from zero, like Rust's
 * `f64::round`.
 *
 * @param {number} value
 * @returns {number}
 */
export function round(value) {
  if (!Number.isFinite(value)) {
    return value;
  }
  const truncated = Math.trunc(value);
  const fraction = Math.abs(value - truncated);
  const magnitude =
    fraction === 0.5 || fraction > 0.5 ? Math.abs(truncated) + 1 : Math.abs(truncated);
  return value < 0 ? -magnitude : magnitude;
}

/**
 * Minimum of two numbers, ignoring `NaN` operands, like Rust's `f64::min`.
 *
 * @param {number} a
 * @param {number} b
 * @returns {number}
 */
export function min(a, b) {
  if (Number.isNaN(a)) {
    return b;
  }
  if (Number.isNaN(b)) {
    return a;
  }
  return Math.min(a, b);
}

/**
 * Maximum of two numbers, ignoring `NaN` operands, like Rust's `f64::max`.
 *
 * @param {number} a
 * @param {number} b
 * @returns {number}
 */
export function max(a, b) {
  if (Number.isNaN(a)) {
    return b;
  }
  if (Number.isNaN(b)) {
    return a;
  }
  return Math.max(a, b);
}

/**
 * Cast a double to an unsigned byte like Rust's `as u8`: saturating, with `NaN`
 * mapping to zero.
 *
 * @param {number} value
 * @returns {number} integer in the range 0..255
 */
export function toU8(value) {
  if (Number.isNaN(value) || value <= 0) {
    return 0;
  }
  if (value >= 255) {
    return 255;
  }
  return Math.trunc(value);
}

/**
 * Cast a double to a 64 bit signed integer like Rust's `as i64`: truncating
 * with saturation, and `NaN` mapping to zero.
 *
 * @param {number} value
 * @returns {bigint}
 */
export function toI64(value) {
  if (Number.isNaN(value)) {
    return 0n;
  }
  if (value === Number.POSITIVE_INFINITY) {
    return 9223372036854775807n;
  }
  if (value === Number.NEGATIVE_INFINITY) {
    return -9223372036854775808n;
  }
  const truncated = BigInt(Math.trunc(value));
  if (truncated > 9223372036854775807n) {
    return 9223372036854775807n;
  }
  if (truncated < -9223372036854775808n) {
    return -9223372036854775808n;
  }
  return truncated;
}

/** Grammar of Rust's `f64::from_str`, `Number ::= Sign? (inf|infinity|nan|Significand Exp?)`. */
const RUST_FLOAT_PATTERN =
  /^[+-]?(?:inf(?:inity)?|nan|(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)$/i;
/** Grammar of Rust's `usize::from_str` on a 64 bit platform. */
const RUST_USIZE_PATTERN = /^\+?\d+$/;

/**
 * Parse a string like Rust's `f64::from_str` (via `str::parse::<f64>()`).
 *
 * @param {string} text
 * @returns {number|null} the parsed value, or null if the string is not a valid
 *     float in Rust's grammar
 */
export function parseFloat64(text) {
  if (!RUST_FLOAT_PATTERN.test(text)) {
    return null;
  }
  const special = /^[+-]?(inf(?:inity)?|nan)$/i.exec(text);
  if (special !== null) {
    if (special[1].toLowerCase().startsWith('inf')) {
      return text.startsWith('-') ? Number.NEGATIVE_INFINITY : Number.POSITIVE_INFINITY;
    }
    return text.startsWith('-') ? -Number.NaN : Number.NaN;
  }
  return Number(text);
}

/**
 * Parse a string like Rust's `usize::from_str` on a 64 bit platform.
 *
 * @param {string} text
 * @returns {number|null} the parsed integer, or null if the string is not a
 *     valid `usize`
 */
export function parseUsize(text) {
  if (!RUST_USIZE_PATTERN.test(text)) {
    return null;
  }
  const trimmed = text.replace(/^\+/, '').replace(/^0+(?=\d)/, '');
  if (trimmed === '') {
    return 0;
  }
  if (trimmed.length > 19 && BigInt(trimmed) > 18446744073709551615n) {
    return null;
  }
  return Number(trimmed);
}

/**
 * Render a value with at most the given number of decimal places, without
 * trailing zeros, like the original's `MaxPrecision` helper.
 *
 * @param {number} precision - maximum number of decimal places
 * @param {number} value - the value to render
 * @returns {string}
 */
export function maxPrecision(precision, value) {
  const power = 10 ** precision;
  return displayFloat(round(value * power) / power);
}
