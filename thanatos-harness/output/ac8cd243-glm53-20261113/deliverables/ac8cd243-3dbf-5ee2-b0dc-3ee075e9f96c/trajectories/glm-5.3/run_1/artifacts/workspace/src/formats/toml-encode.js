/**
 * TOML encoding primitives: keys, strings and floats, mirroring the
 * `toml_writer` crate.
 * @module toml-encode
 */

import { displayF32, displayF64 } from '../rust.js';

/**
 * Whether a byte may appear in a bare key.
 * @param {number} byte - The byte to check.
 * @returns {boolean} True when the byte is a bare key byte.
 */
function isBareKeyByte(byte) {
  return (
    (byte >= 0x30 && byte <= 0x39) ||
    (byte >= 0x41 && byte <= 0x5a) ||
    (byte >= 0x61 && byte <= 0x7a) ||
    byte === 0x2d ||
    byte === 0x5f
  );
}

/**
 * Encode a key the way the writer's key builder does.
 * @param {string} key - The raw key.
 * @returns {string} The encoded key.
 */
export function encodeKey(key) {
  const bytes = stringBytes(key);
  if (bytes.length > 0 && bytes.every(isBareKeyByte)) {
    return key;
  }
  let singleQuotes = false;
  let doubleQuotes = false;
  let escape = false;
  let escapeCodes = false;
  for (const byte of bytes) {
    if (byte === 0x27) singleQuotes = true;
    else if (byte === 0x22) doubleQuotes = true;
    else if (byte === 0x5c) escape = true;
    else if (byte === 0x09) {
      // Tabs are always allowed.
    } else if (byte <= 0x1f || byte === 0x7f) escapeCodes = true;
  }
  if (!escapeCodes && !escape && !doubleQuotes) {
    return `"${escapeBasic(key, 0)}"`;
  }
  if (!escapeCodes && !singleQuotes) {
    return `'${key}'`;
  }
  return `"${escapeBasic(key, 0)}"`;
}

/**
 * Encode a string value the way the writer's value builder does.
 * @param {string} value - The raw string.
 * @returns {string} The encoded string.
 */
export function encodeString(value) {
  const bytes = stringBytes(value);
  if (bytes.every((byte) => isBareKeyByte(byte) || matchesAny(byte, [0x2e, 0x2f, 0x20, 0x3a]))) {
    return `"${value}"`;
  }
  const metrics = valueMetrics(bytes);
  const { escapeCodes, escape, newline } = metrics;
  if (!escapeCodes && !escape && metrics.maxSeqDoubleQuotes === 0 && !newline) {
    return `"${escapeBasic(value, 0)}"`;
  }
  if (!escapeCodes && metrics.maxSeqSingleQuotes === 0 && !newline) {
    return `'${value}'`;
  }
  if (!escapeCodes && !escape && metrics.maxSeqDoubleQuotes <= 2) {
    return `"""${newline ? '\n' : ''}${escapeBasic(value, 2)}"""`;
  }
  if (!escapeCodes && metrics.maxSeqSingleQuotes <= 2) {
    return `'''${value}'''`;
  }
  if (newline) {
    return `"""\n${escapeBasic(value, 2)}"""`;
  }
  return `"${escapeBasic(value, 0)}"`;
}

/**
 * Whether a byte is one of the given bytes.
 * @param {number} byte - The byte to check.
 * @param {number[]} set - The bytes to compare with.
 * @returns {boolean} True when the byte is in the set.
 */
function matchesAny(byte, set) {
  return set.includes(byte);
}

/**
 * Compute the metrics of a string value.
 * @param {number[]} bytes - The UTF-8 bytes of the string.
 * @returns {{maxSeqSingleQuotes: number, maxSeqDoubleQuotes: number, escapeCodes: boolean, escape: boolean, newline: boolean}} The metrics.
 */
function valueMetrics(bytes) {
  let maxSeqSingleQuotes = 0;
  let maxSeqDoubleQuotes = 0;
  let escapeCodes = false;
  let escape = false;
  let newline = false;
  let prevSingle = 0;
  let prevDouble = 0;
  for (const byte of bytes) {
    if (byte === 0x27) {
      prevSingle += 1;
      if (prevSingle > maxSeqSingleQuotes) maxSeqSingleQuotes = prevSingle;
    } else {
      prevSingle = 0;
    }
    if (byte === 0x22) {
      prevDouble += 1;
      if (prevDouble > maxSeqDoubleQuotes) maxSeqDoubleQuotes = prevDouble;
    } else {
      prevDouble = 0;
    }
    if (byte === 0x5c) escape = true;
    else if (byte === 0x09) {
      // Tabs are always allowed.
    } else if (byte === 0x0a) newline = true;
    else if (byte <= 0x1f || byte === 0x7f) escapeCodes = true;
  }
  return { maxSeqSingleQuotes, maxSeqDoubleQuotes, escapeCodes, escape, newline };
}

/**
 * Escape a string as a basic string, escaping more than `maxSeq` quotes.
 * @param {string} value - The raw string.
 * @param {number} maxSeq - The number of quotes that stay unescaped; zero
 * for single-line strings and two for multi-line ones.
 * @returns {string} The escaped text.
 */
function escapeBasic(value, maxSeq) {
  const bytes = stringBytes(value);
  const out = [];
  let start = 0;
  while (start < bytes.length) {
    let unescapedEnd = start;
    let escaped = null;
    let seqDoubleQuotes = 0;
    let index = start;
    while (index < bytes.length) {
      const byte = bytes[index];
      if (byte === 0x22) {
        seqDoubleQuotes += 1;
        if (maxSeq < seqDoubleQuotes) {
          escaped = '\\"';
          break;
        }
      } else {
        seqDoubleQuotes = 0;
        if (byte === 0x08) {
          escaped = '\\b';
          break;
        }
        if (byte === 0x09) {
          escaped = '\\t';
          break;
        }
        if (byte === 0x0a) {
          if (maxSeq === 0) {
            escaped = '\\n';
            break;
          }
        } else if (byte === 0x0c) {
          escaped = '\\f';
          break;
        } else if (byte === 0x0d) {
          escaped = '\\r';
          break;
        } else if (byte === 0x5c) {
          escaped = '\\\\';
          break;
        } else if (byte <= 0x1f || byte === 0x7f) {
          break;
        }
      }
      index += 1;
      unescapedEnd = index;
    }
    for (let i = start; i < unescapedEnd; i++) {
      out.push(bytes[i]);
    }
    if (escaped === null) {
      if (unescapedEnd < bytes.length) {
        pushAscii(out, `\\u${hex4(bytes[unescapedEnd])}`);
        start = unescapedEnd + 1;
      } else {
        start = bytes.length;
      }
    } else {
      pushAscii(out, escaped);
      start = unescapedEnd + 1;
    }
  }
  return decodeUtf8(out);
}

/**
 * Push the bytes of an ASCII string onto a byte array.
 * @param {number[]} out - The byte array to append to.
 * @param {string} text - The ASCII text to append.
 * @returns {void}
 */
function pushAscii(out, text) {
  for (let i = 0; i < text.length; i++) {
    out.push(text.charCodeAt(i));
  }
}

/**
 * Format a byte as four upper-case hexadecimal digits.
 * @param {number} byte - The byte to format.
 * @returns {string} The hexadecimal digits.
 */
function hex4(byte) {
  return byte.toString(16).toUpperCase().padStart(4, '0');
}

/**
 * The UTF-8 bytes of a string.
 * @param {string} value - The string to encode.
 * @returns {number[]} The bytes.
 */
function stringBytes(value) {
  const bytes = [];
  for (let i = 0; i < value.length; i++) {
    let code = value.charCodeAt(i);
    if (code >= 0xd800 && code <= 0xdbff && i + 1 < value.length) {
      const low = value.charCodeAt(i + 1);
      if (low >= 0xdc00 && low <= 0xdfff) {
        code = 0x10000 + ((code - 0xd800) << 10) + (low - 0xdc00);
        i += 1;
      }
    }
    if (code < 0x80) {
      bytes.push(code);
    } else if (code < 0x800) {
      bytes.push(0xc0 | (code >> 6), 0x80 | (code & 0x3f));
    } else if (code < 0x10000) {
      bytes.push(0xe0 | (code >> 12), 0x80 | ((code >> 6) & 0x3f), 0x80 | (code & 0x3f));
    } else {
      bytes.push(
        0xf0 | (code >> 18),
        0x80 | ((code >> 12) & 0x3f),
        0x80 | ((code >> 6) & 0x3f),
        0x80 | (code & 0x3f),
      );
    }
  }
  return bytes;
}

/**
 * Decode UTF-8 bytes into a string.
 * @param {number[]} bytes - The bytes to decode.
 * @returns {string} The decoded text.
 */
function decodeUtf8(bytes) {
  return new TextDecoder('utf-8', { ignoreBOM: true }).decode(Uint8Array.from(bytes));
}

/**
 * Format a float value the way the writer does.
 * @param {string} display - The Rust `Display` of the value.
 * @param {number} value - The float value.
 * @returns {string} The TOML text of the float.
 */
export function encodeFloat(display, value) {
  if (Number.isNaN(value)) {
    return 'nan';
  }
  if (value === 0) {
    return Object.is(value, -0) ? '-0.0' : '0.0';
  }
  if (value % 1.0 === 0.0) {
    return `${display}.0`;
  }
  return display;
}

/**
 * Format an f32 value as the writer does.
 * @param {number} value - The value, already rounded to an f32.
 * @returns {string} The TOML text of the value.
 */
export function encodeF32(value) {
  return encodeFloat(displayF32(value), value);
}

/**
 * Format an f64 value as the writer does.
 * @param {number} value - The value.
 * @returns {string} The TOML text of the value.
 */
export function encodeF64(value) {
  return encodeFloat(displayF64(value), value);
}
