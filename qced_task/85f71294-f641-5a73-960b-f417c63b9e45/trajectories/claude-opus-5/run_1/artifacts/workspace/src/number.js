/* Exact decimal rendering and parsing of doubles.
 *
 * The functions here reproduce the Rust formatting traits eva relies on:
 * `format!("{:.*}", fix, x)`, `format!("{}", x)` and `str::parse::<f64>()`.
 */

const SCRATCH = new DataView(new ArrayBuffer(8));

/** Split a finite double into its sign and an exact `mantissa * 2^exponent`. */
function decompose(x) {
  SCRATCH.setFloat64(0, x);
  const high = SCRATCH.getUint32(0);
  const low = SCRATCH.getUint32(4);
  const biased = (high >>> 20) & 0x7ff;
  const fraction = (BigInt(high & 0xfffff) << 32n) | BigInt(low);
  const negative = high >>> 31 === 1;
  if (biased === 0) {
    return { negative, mantissa: fraction, exponent: -1074 };
  }
  return { negative, mantissa: fraction | (1n << 52n), exponent: biased - 1075 };
}

/** Round `numerator / denominator` to the nearest integer, ties to even. */
function divideRoundHalfEven(numerator, denominator) {
  const quotient = numerator / denominator;
  const doubledRest = (numerator % denominator) * 2n;
  if (doubledRest > denominator || (doubledRest === denominator && quotient % 2n === 1n)) {
    return quotient + 1n;
  }
  return quotient;
}

/** Rust `format!("{:.*}", fix, x)`: plain decimal notation with `fix` decimals. */
export function formatFixed(x, fix) {
  if (Number.isNaN(x)) {
    return 'NaN';
  }
  if (!Number.isFinite(x)) {
    return x > 0 ? 'inf' : '-inf';
  }
  const { negative, mantissa, exponent } = decompose(x);
  const scale = 10n ** BigInt(fix);
  let scaled;
  if (exponent >= 0) {
    scaled = mantissa * (1n << BigInt(exponent)) * scale;
  } else {
    scaled = divideRoundHalfEven(mantissa * scale, 1n << BigInt(-exponent));
  }
  let digits = scaled.toString();
  if (digits.length <= fix) {
    digits = '0'.repeat(fix - digits.length + 1) + digits;
  }
  const point = digits.length - fix;
  const body = fix === 0 ? digits : `${digits.slice(0, point)}.${digits.slice(point)}`;
  return negative ? `-${body}` : body;
}

/** Rust `format!("{}", x)`: shortest round-tripping digits, never in exponent form. */
export function displayF64(x) {
  if (Number.isNaN(x)) {
    return 'NaN';
  }
  if (!Number.isFinite(x)) {
    return x > 0 ? 'inf' : '-inf';
  }
  const sign = x < 0 || Object.is(x, -0) ? '-' : '';
  if (x === 0) {
    return `${sign}0`;
  }
  const [mantissa, exponentText] = Math.abs(x).toExponential().split('e');
  const digits = mantissa.replace('.', '');
  const exponent = Number(exponentText);
  if (exponent < 0) {
    return `${sign}0.${'0'.repeat(-exponent - 1)}${digits}`;
  }
  if (digits.length <= exponent + 1) {
    return `${sign}${digits}${'0'.repeat(exponent + 1 - digits.length)}`;
  }
  return `${sign}${digits.slice(0, exponent + 1)}.${digits.slice(exponent + 1)}`;
}

/* The lexer only ever collects digits and dots, so Rust's float grammar reduces
 * to `digits[.digits]` or `.digits`. */
const NUMBER = /^(?:[0-9]+\.?[0-9]*|\.[0-9]+)$/;

/** Rust `str::parse::<f64>()` restricted to digit runs: `null` when invalid. */
export function parseNumber(text) {
  return NUMBER.test(text) ? Number(text) : null;
}

/** Rust `f64::round`: halfway cases away from zero. */
export function roundHalfAwayFromZero(x) {
  const magnitude = Math.abs(x);
  const whole = Math.floor(magnitude);
  const rounded = magnitude - whole >= 0.5 ? whole + 1 : whole;
  return x < 0 || Object.is(x, -0) ? -rounded : rounded;
}
