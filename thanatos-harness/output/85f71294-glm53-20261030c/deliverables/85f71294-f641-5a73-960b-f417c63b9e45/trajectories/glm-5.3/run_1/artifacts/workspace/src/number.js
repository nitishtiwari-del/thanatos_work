/* Rust f64 formatting: `format!("{:.*}", fix, x)` and `format!("{}", x)`, done
 * exactly, on the decimal expansion of the double itself, so that every double
 * is formatted correctly, not just common values.
 * */

/// Rust's `format!("{:.*}", fix, x)`: the exact decimal value of the double,
/// rounded half to even on that exact value, never in exponent form.
export function formatFixed(x, fix) {
  if (Number.isNaN(x)) {
    return 'NaN';
  }
  if (x === Infinity) {
    return 'inf';
  }
  if (x === -Infinity) {
    return '-inf';
  }
  const negative = Object.is(x, -0) || x < 0;
  const { mantissa, exponent } = decompose(x);
  let integer;
  let fractionDigits;
  // The exact decimal expansion of the fraction of the double has as many
  // digits as the exponent demands: remainder / 2^shift written out as
  // remainder * 5^shift, zero padded to `shift` digits.
  const fractionLength = exponent < 0 ? -exponent : 0;
  if (exponent >= 0) {
    integer = mantissa << BigInt(exponent);
    fractionDigits = 0n;
  } else {
    const shift = BigInt(-exponent);
    integer = mantissa >> shift;
    const remainder = mantissa & ((1n << shift) - 1n);
    fractionDigits = remainder * 5n ** shift;
  }
  return `${negative ? '-' : ''}${fixedString(integer, fractionDigits, fractionLength, fix)}`;
}

function fixedString(integer, fractionDigits, fractionLength, fix) {
  if (fractionLength <= fix) {
    if (fix === 0) {
      return `${integer}`;
    }
    const fraction = fractionDigits
      .toString()
      .padStart(fractionLength, '0')
      .padEnd(fix, '0');
    return `${integer}.${fraction}`;
  }
  const dropped = BigInt(fractionLength - fix);
  const kept = fractionDigits / 10n ** dropped;
  const rest = fractionDigits % 10n ** dropped;
  const half = 10n ** (dropped - 1n) * 5n;
  // Round half to even on the exact value, the evenness being that of the last
  // kept digit: the integer part followed by the kept fraction digits.
  let rounded = integer * 10n ** BigInt(fix) + kept;
  if (rest > half || (rest === half && rounded % 2n === 1n)) {
    rounded += 1n;
  }
  if (fix === 0) {
    return `${rounded}`;
  }
  const unit = 10n ** BigInt(fix);
  const fraction = (rounded % unit).toString().padStart(fix, '0');
  return `${rounded / unit}.${fraction}`;
}

/// Split a finite double into mantissa and exponent such that the value is
/// mantissa * 2^exponent, with the mantissa an integer.
function decompose(x) {
  const view = new DataView(new ArrayBuffer(8));
  view.setFloat64(0, x);
  const bits = view.getBigUint64(0);
  const biasedExponent = Number((bits >> 52n) & 0x7ffn);
  const mantissaBits = bits & 0xfffffffffffffn;
  if (biasedExponent === 0) {
    return { mantissa: mantissaBits, exponent: -1074 };
  }
  return { mantissa: mantissaBits | (1n << 52n), exponent: biasedExponent - 1075 };
}

/// Rust's `format!("{}", x)`: the shortest decimal representation that reads
/// back as the same double, never in exponent form.
export function displayF64(x) {
  if (Number.isNaN(x)) {
    return 'NaN';
  }
  if (x === Infinity) {
    return 'inf';
  }
  if (x === -Infinity) {
    return '-inf';
  }
  if (x === 0) {
    return Object.is(x, -0) ? '-0' : '0';
  }
  for (let precision = 1; precision <= 17; precision++) {
    const text = x.toPrecision(precision);
    if (Number(text) === x) {
      return plainDecimal(text);
    }
  }
  return plainDecimal(x.toPrecision(17));
}

/// Turn a (possibly exponential) numeric string into its plain decimal form.
function plainDecimal(text) {
  const negative = text.startsWith('-');
  const body = negative ? text.slice(1) : text;
  const [mantissa, exponent] = body.split('e');
  const digits = mantissa.replace('.', '');
  const point = (mantissa.includes('.') ? mantissa.indexOf('.') : mantissa.length) +
    (exponent ? Number(exponent) : 0);
  let result;
  if (point <= 0) {
    result = `0.${'0'.repeat(-point)}${digits}`;
  } else if (point >= digits.length) {
    result = digits + '0'.repeat(point - digits.length);
  } else {
    result = `${digits.slice(0, point)}.${digits.slice(point)}`;
  }
  return (negative ? '-' : '') + result;
}

/// Rust's `f64::round`: half away from zero.
export function rustRound(x) {
  return x < 0 ? -Math.round(-x) : Math.round(x);
}

/// Rust's `f64::fract`.
export function rustFract(x) {
  return x - Math.trunc(x);
}

/// Rust's `str::parse::<f64>()` for the digit and dot runs the lexer builds.
export function parseF64(text) {
  if (!/^(\d+\.?\d*|\.\d+)$/.test(text)) {
    return null;
  }
  const value = Number(text);
  return value;
}
