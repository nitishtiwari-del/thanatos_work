/**
 * Rust runtime primitives used across the library: string escaping, float
 * formatting, integer helpers, path handling and ordering.
 * @module rust
 */

import { DEBUG_ESCAPED_RANGES } from './unicode-tables.js';

/**
 * Format a string the way Rust's `Debug` implementation for `str` does.
 *
 * The result is wrapped in double quotes and escapes the same characters as
 * Rust's `char::escape_debug`.
 * @param {string} value - The string to format.
 * @returns {string} The quoted and escaped string.
 */
export function debugStr(value) {
  let out = '"';
  for (const ch of value) {
    const cp = ch.codePointAt(0);
    if (cp === 0x0a) out += '\\n';
    else if (cp === 0x0d) out += '\\r';
    else if (cp === 0x09) out += '\\t';
    else if (cp === 0x22) out += '\\"';
    else if (cp === 0x5c) out += '\\\\';
    else if (cp === 0) out += '\\0';
    else if (isDebugEscaped(cp)) out += '\\u{' + cp.toString(16) + '}';
    else out += ch;
  }
  return out + '"';
}

/**
 * Whether Rust's `Debug` escaping escapes this code point.
 * @param {number} cp - The code point to check.
 * @returns {boolean} True when the code point needs an escape.
 */
function isDebugEscaped(cp) {
  let low = 0;
  let high = DEBUG_ESCAPED_RANGES.length - 1;
  while (low <= high) {
    const mid = (low + high) >> 1;
    const [start, end] = DEBUG_ESCAPED_RANGES[mid];
    if (cp < start) high = mid - 1;
    else if (cp > end) low = mid + 1;
    else return true;
  }
  return false;
}

/**
 * Split a number into its shortest round-trip decimal digits and exponent.
 *
 * The digits never contain a decimal point; the value equals
 * `d{0}.d{1}d{2}... * 10^exponent`, that is the first digit has the place
 * `10^exponent`.
 * @param {number} abs - A finite non-zero absolute value.
 * @param {(value: number) => boolean} roundTrip - Whether a candidate text
 * reads back as the same value.
 * @param {number} maxPrecision - The most significant digits to try.
 * @returns {{digits: string, exponent: number}} The decimal parts.
 */
function shortestDigits(abs, roundTrip, maxPrecision) {
  for (let p = 1; p <= maxPrecision; p++) {
    const s = abs.toPrecision(p);
    if (!roundTrip(Number(s))) {
      continue;
    }
    let mant = s;
    let exp = 0;
    const eAt = s.indexOf('e');
    if (eAt !== -1) {
      mant = s.slice(0, eAt);
      exp = Number(s.slice(eAt + 1));
    }
    let dot = mant.indexOf('.');
    if (dot === -1) {
      dot = mant.length;
    }
    const digitsRaw = mant.replace('.', '');
    let start = 0;
    while (start < digitsRaw.length - 1 && digitsRaw[start] === '0') {
      start += 1;
    }
    return { digits: digitsRaw.slice(start), exponent: exp + dot - 1 - start };
  }
  throw new Error('could not shorten a float');
}

/**
 * Render decimal digits and an exponent without any exponent notation.
 * @param {string} digits - The significant digits.
 * @param {number} exponent - The place of the leading digit.
 * @returns {string} The plain decimal representation.
 */
function renderPlain(digits, exponent) {
  if (exponent >= 0) {
    if (exponent >= digits.length - 1) {
      return digits + '0'.repeat(exponent - (digits.length - 1));
    }
    return digits.slice(0, exponent + 1) + '.' + digits.slice(exponent + 1);
  }
  return '0.' + '0'.repeat(-exponent - 1) + digits;
}

/**
 * Format a 64-bit float the way Rust's `Display` implementation does.
 * @param {number} value - The float to format.
 * @returns {string} The shortest plain-decimal representation.
 */
export function displayF64(value) {
  if (Number.isNaN(value)) return 'NaN';
  if (value === Infinity) return 'inf';
  if (value === -Infinity) return '-inf';
  if (value === 0) return Object.is(value, -0) ? '-0' : '0';
  const abs = Math.abs(value);
  const { digits, exponent } = shortestDigits(abs, (v) => v === abs, 17);
  return (value < 0 ? '-' : '') + renderPlain(digits, exponent);
}

/**
 * Format a finite 64-bit float the way the `ryu` crate's pretty printer does.
 * @param {number} value - The float to format.
 * @returns {string} The shortest representation, with an exponent for the very
 * large and very small.
 */
export function ryuF64(value) {
  return ryuFormat(value, (abs) => shortestDigits(abs, (v) => v === abs, 17), 16, -5, 3);
}

/**
 * Format a 64-bit float the way Rust's `Debug` implementation does, which RON
 * writes, with `NaN`, `inf` and `-inf` for the special values.
 * @param {number} value - The float to format.
 * @returns {string} The debug representation.
 */
export function debugF64(value) {
  if (Number.isNaN(value)) return 'NaN';
  if (value === Infinity) return 'inf';
  if (value === -Infinity) return '-inf';
  return ryuFormat(value, (abs) => shortestDigits(abs, (v) => v === abs, 17), 16, -4, 3);
}

/**
 * Format a 32-bit float the way Rust's `Debug` implementation does, which RON
 * writes, with `NaN`, `inf` and `-inf` for the special values.
 * @param {number} value - The value an `f32` holds.
 * @returns {string} The debug representation.
 */
export function debugF32(value) {
  if (Number.isNaN(value)) return 'NaN';
  if (value === Infinity) return 'inf';
  if (value === -Infinity) return '-inf';
  const rounded = Math.fround(value);
  if (rounded === 0) return Object.is(rounded, -0) ? '-0.0' : '0.0';
  return ryuFormat(rounded, (abs) => shortestDigits(abs, (v) => Math.fround(v) === abs, 9), 16, -4, 2);
}

/**
 * Format a finite 32-bit float the way the `ryu` crate's pretty printer does.
 * @param {number} value - The float to format, the value an `f32` holds.
 * @returns {string} The shortest representation, with an exponent for the very
 * large and very small.
 */
export function ryuF32(value) {
  return ryuFormat(value, (abs) => shortestDigits(abs, (v) => Math.fround(v) === abs, 9), 13, -6, 2);
}

/**
 * Format a float the way the `ryu` crate's pretty printer does.
 * @param {number} value - The finite float to format.
 * @param {(abs: number) => {digits: string, exponent: number}} shorten - The
 * provider of the shortest digits of the absolute value.
 * @param {number} plainLimit - The largest digit count kept in plain form.
 * @param {number} smallLimit - The smallest power kept in plain form.
 * @param {number} exponentDigits - The width the exponent is written with.
 * @returns {string} The formatted float.
 */
function ryuFormat(value, shorten, plainLimit, smallLimit, exponentDigits) {
  const sign = value < 0 || Object.is(value, -0) ? '-' : '';
  if (value === 0) {
    return sign + '0.0';
  }
  const abs = Math.abs(value);
  const { digits, exponent } = shorten(abs);
  const length = digits.length;
  const k = exponent - (length - 1);
  const kk = length + k;
  if (k >= 0 && kk <= plainLimit) {
    // 1234e7 -> 12340000000.0
    return sign + digits + '0'.repeat(kk - length) + '.0';
  }
  if (kk > 0 && kk <= plainLimit) {
    // 1234e-2 -> 12.34
    return sign + digits.slice(0, kk) + '.' + digits.slice(kk);
  }
  if (kk > smallLimit && kk <= 0) {
    // 1234e-6 -> 0.001234
    return sign + '0.' + '0'.repeat(-kk) + digits;
  }
  const exponentText = writeExponent(kk - 1);
  if (length === 1) {
    // 1e30
    return sign + digits + 'e' + exponentText;
  }
  // 1234e30 -> 1.234e33
  return sign + digits[0] + '.' + digits.slice(1) + 'e' + exponentText;
}

/**
 * Write a decimal exponent the way the `ryu` crate does, without padding.
 * @param {number} value - The exponent to write.
 * @returns {string} The exponent text.
 */
function writeExponent(value) {
  return String(value);
}

/**
 * Format a value as an f32 the way Rust's `Display` implementation for `f32`
 * does, after rounding the value to the nearest representable f32.
 * @param {number} value - The float to format.
 * @returns {string} The shortest plain-decimal representation of the f32.
 */
export function displayF32(value) {
  if (Number.isNaN(value)) return 'NaN';
  if (value === Infinity) return 'inf';
  if (value === -Infinity) return '-inf';
  const rounded = Math.fround(value);
  if (rounded === 0) return Object.is(rounded, -0) ? '-0' : '0';
  const abs = Math.abs(rounded);
  const { digits, exponent } = shortestDigits(abs, (v) => Math.fround(v) === abs, 9);
  return (rounded < 0 ? '-' : '') + renderPlain(digits, exponent);
}

/**
 * Round a value to the nearest f32 (the value an `f32` field would hold).
 * @param {number} value - The double to round.
 * @returns {number} The value as an f32 stored in a double.
 */
export function roundToF32(value) {
  return Math.fround(value);
}

/**
 * Parse a float the way Rust's `f64::from_str` does.
 *
 * The text the formats hold is always a well-formed Rust float literal, so
 * only the spellings of infinity and NaN differ from JavaScript's.
 * @param {string} text - The text to parse.
 * @returns {number | null} The float, or null when it does not parse.
 */
export function parseRustF64(text) {
  const lowered = text.toLowerCase();
  const negative = lowered.startsWith('-');
  const unsigned = lowered.replace(/^[+-]/, '');
  if (unsigned === 'inf' || unsigned === 'infinity') {
    return negative ? -Infinity : Infinity;
  }
  if (unsigned === 'nan') {
    return NaN;
  }
  if (!/^[0-9]*\.?[0-9]*([eE][+-]?[0-9]+)?$/.test(unsigned)) {
    return null;
  }
  if (unsigned === '' || unsigned === '.') {
    return null;
  }
  const value = Number(text);
  if (Number.isNaN(value)) {
    return null;
  }
  if (!Number.isFinite(value)) {
    // Rust's `f64::from_str` rejects a number that overflows.
    return null;
  }
  return value;
}

/**
 * Compare two strings by their UTF-8 byte order, as Rust's `str` ordering does.
 * @param {string} a - First string.
 * @param {string} b - Second string.
 * @returns {number} Negative, zero or positive when a is before, equal or after b.
 */
export function compareUtf8(a, b) {
  const aIt = a[Symbol.iterator]();
  const bIt = b[Symbol.iterator]();
  for (;;) {
    const aNext = aIt.next();
    const bNext = bIt.next();
    if (aNext.done && bNext.done) return 0;
    if (aNext.done) return -1;
    if (bNext.done) return 1;
    const cmp = aNext.value.codePointAt(0) - bNext.value.codePointAt(0);
    if (cmp !== 0) return cmp;
  }
}

/**
 * Lower-case a string the way Rust's `str::to_lowercase` does.
 * @param {string} value - The string to lower-case.
 * @returns {string} The lower-cased string.
 */
export function toLowercase(value) {
  return value.toLowerCase();
}

/**
 * Append a path segment to a path with Rust's `PathBuf::push` semantics.
 * @param {string} base - The path to append to.
 * @param {string} segment - The path to append.
 * @returns {string} The joined path.
 */
export function pathPush(base, segment) {
  const needSep = base.length > 0 && base[base.length - 1] !== '/';
  if (segment.startsWith('/')) {
    return segment;
  }
  if (needSep) {
    return base + '/' + segment;
  }
  return base + segment;
}

/**
 * Whether a path is absolute on Unix.
 * @param {string} path - The path to check.
 * @returns {boolean} True when the path starts with a separator.
 */
export function isAbsolute(path) {
  return path.startsWith('/');
}

/**
 * Compute the parent of a path with Rust's `Path::parent` semantics.
 *
 * Returns `null` when the path is a root or prefix.
 * @param {string} path - The path to inspect.
 * @returns {string | null} The parent path, or null when there is none.
 */
export function pathParent(path) {
  const components = splitComponents(path);
  const last = components[components.length - 1];
  if (last === undefined) return null;
  if (last.kind !== 'normal' && last.kind !== 'curdir') return null;
  // The parent is the raw prefix of the path up to where the last component
  // starts, which matches `Components::as_path` after popping one component.
  return path.slice(0, last.start);
}

/**
 * Split a path into Rust `Components`-style parts, skipping repeated
 * separators and `.` components (except a leading one).
 * @param {string} path - The path to split.
 * @returns {{kind: string, start: number}[]} The components with byte offsets.
 */
function splitComponents(path) {
  const out = [];
  let index = 0;
  const len = path.length;
  if (path.startsWith('/')) {
    out.push({ kind: 'root', start: 0 });
    index = 1;
  }
  const parts = [];
  let start = -1;
  for (let i = index; i <= len; i++) {
    if (i === len || path[i] === '/') {
      if (start !== -1) {
        parts.push({ start, end: i });
        start = -1;
      }
    } else if (start === -1) {
      start = i;
    }
  }
  let first = !path.startsWith('/');
  for (const part of parts) {
    const text = path.slice(part.start, part.end);
    if (text === '.') {
      if (first) {
        out.push({ kind: 'curdir', start: part.start });
        first = false;
      }
      continue;
    }
    out.push({ kind: 'normal', start: part.start });
    first = false;
  }
  return out;
}

/**
 * Check whether a buffer is valid UTF-8.
 * @param {Uint8Array} bytes - The bytes to check.
 * @returns {boolean} True when the bytes are valid UTF-8.
 */
export function isValidUtf8(bytes) {
  let i = 0;
  const n = bytes.length;
  while (i < n) {
    const b = bytes[i];
    if (b < 0x80) {
      i++;
      continue;
    }
    let len = 0;
    let cp = 0;
    if (b >= 0xc2 && b <= 0xdf) {
      len = 2;
      cp = b & 0x1f;
    } else if (b >= 0xe0 && b <= 0xef) {
      len = 3;
      cp = b & 0x0f;
    } else if (b >= 0xf0 && b <= 0xf4) {
      len = 4;
      cp = b & 0x07;
    } else {
      return false;
    }
    if (i + len > n) return false;
    for (let j = 1; j < len; j++) {
      const c = bytes[i + j];
      if ((c & 0xc0) !== 0x80) return false;
      cp = (cp << 6) | (c & 0x3f);
    }
    if (len === 3) {
      if (cp < 0x800 || (cp >= 0xd800 && cp <= 0xdfff)) return false;
    } else if (len === 4) {
      if (cp < 0x10000 || cp > 0x10ffff) return false;
    }
    i += len;
  }
  return true;
}

/**
 * The limits of the signed and unsigned 64-bit integer ranges.
 * @type {{i64Min: bigint, i64Max: bigint, u64Max: bigint}}
 */
export const INT_RANGES = {
  i64Min: -(2n ** 63n),
  i64Max: 2n ** 63n - 1n,
  u64Max: 2n ** 64n - 1n,
};

/**
 * Check that a BigInt is in a given integer range.
 * @param {bigint} value - The value to check.
 * @param {bigint} min - The smallest allowed value.
 * @param {bigint} max - The largest allowed value.
 * @returns {boolean} True when the value is inside the range.
 */
export function inRange(value, min, max) {
  return value >= min && value <= max;
}

/**
 * Convert a number or BigInt to an exact BigInt.
 * @param {number | bigint} value - The integer value.
 * @returns {bigint} The same value as a BigInt.
 */
export function toBigInt(value) {
  if (typeof value === 'bigint') return value;
  return BigInt(Math.trunc(value));
}

/**
 * Format an integer the way Rust's `Display` does.
 * @param {number | bigint} value - The integer to format.
 * @returns {string} The decimal representation.
 */
export function displayInt(value) {
  return toBigInt(value).toString();
}

/**
 * The smallest and largest value of every integer schema type.
 * @type {{[key: string]: [bigint, bigint]}}
 */
export const SCALAR_RANGES = {
  i8: [-128n, 127n],
  i16: [-32768n, 32767n],
  i32: [-2147483648n, 2147483647n],
  i64: [INT_RANGES.i64Min, INT_RANGES.i64Max],
  isize: [INT_RANGES.i64Min, INT_RANGES.i64Max],
  u8: [0n, 255n],
  u16: [0n, 65535n],
  u32: [0n, 4294967295n],
  u64: [0n, INT_RANGES.u64Max],
  usize: [0n, INT_RANGES.u64Max],
};
