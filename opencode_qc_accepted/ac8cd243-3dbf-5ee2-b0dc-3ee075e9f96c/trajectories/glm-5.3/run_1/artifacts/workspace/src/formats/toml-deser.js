/**
 * The TOML schema driver, a port of the `toml` crate's deserializer and error
 * rendering.
 *
 * A parsed document is checked against a schema the way serde checks a value
 * against a Rust type, with the same error messages, spans and layout.
 * @module toml-deser
 */

import { debugStr, displayF64, roundToF32, parseRustF64 } from '../rust.js';
import { lex } from './toml-lexer.js';
import { parseDocumentEvents } from './toml-parse.js';
import { buildDocument } from './toml-tree.js';

/** @typedef {import('./toml-tree.js').DeTable} DeTable */
/** @typedef {import('./toml-tree.js').DeValue} DeValue */
/** @typedef {import('../schema.js').Schema} Schema */

/**
 * A decoding error with the span it happened at.
 */
class DecodeError extends Error {
  /**
   * Create a decoding error.
   * @param {string} message - The error message.
   * @param {{start: number, end: number} | null} span - The span of the error.
   */
  constructor(message, span) {
    super(message);
    this.span = span;
  }
}

/**
 * Parse a document and check it against a schema.
 * @param {string} text - The document to parse.
 * @param {Schema} schema - The schema of the root struct.
 * @returns {unknown} The decoded value.
 * @throws {string} The rendered error, when the document does not parse or
 * check against the schema.
 */
export function parseDocument(text, schema) {
  const bytes = new TextEncoder().encode(text);
  /** @type {Object[]} */
  const errors = [];
  const sink = {
    report: (error) => {
      if (errors.length === 0) {
        errors.push(error);
      }
    },
  };
  const tokens = lex(bytes);
  const events = parseDocumentEvents(tokens, bytes, sink);
  const table = buildDocument(events, bytes, sink);
  if (errors.length > 0) {
    throw renderParseError(bytes, text, errors[0]);
  }
  try {
    return deserializeValue({ kind: 'Table', table, span: { start: 0, end: 0 } }, schema);
  } catch (error) {
    if (error instanceof DecodeError) {
      throw render(bytes, text, error.message, error.span);
    }
    throw error;
  }
}

/**
 * Render a parse error the way the `toml` crate displays it.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {string} text - The input.
 * @param {Object} error - The parse error.
 * @returns {string} The rendered error.
 */
function renderParseError(bytes, text, error) {
  let message = error.description;
  if (error.expected !== null) {
    message += ', expected ';
    if (error.expected.length === 0) {
      message += 'nothing';
    } else {
      error.expected.forEach(([kind, desc], index) => {
        if (index !== 0) {
          message += ', ';
        }
        message += kind === 'literal' ? renderLiteral(desc) : desc;
      });
    }
  }
  return render(bytes, text, message, error.unexpected);
}

/**
 * Render an expected literal the way the `toml` crate does.
 * @param {string} literal - The literal.
 * @returns {string} The rendered literal.
 */
function renderLiteral(literal) {
  if (literal === '\n') {
    return 'newline';
  }
  if (literal === '`') {
    return "'`'";
  }
  const isAllControl = [...literal].every(
    (c) => c.charCodeAt(0) < 0x20 || c.charCodeAt(0) === 0x7f,
  );
  if (isAllControl && literal.length > 0) {
    return `\`${escapeDebug(literal)}\``;
  }
  return `\`${literal}\``;
}

/**
 * Escape a string the way Rust's `escape_debug` does.
 * @param {string} value - The string to escape.
 * @returns {string} The escaped string.
 */
function escapeDebug(value) {
  let out = '';
  for (const char of value) {
    const code = char.codePointAt(0);
    if (code === 0x09) {
      out += '\\t';
    } else if (code === 0x0a) {
      out += '\\n';
    } else if (code === 0x0d) {
      out += '\\r';
    } else if (code === 0x5c) {
      out += '\\\\';
    } else if (code < 0x20 || code === 0x7f) {
      out += `\\u{${code.toString(16)}}`;
    } else {
      out += char;
    }
  }
  return out;
}

/**
 * Render an error with the input context.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {string} text - The input.
 * @param {string} message - The error message.
 * @param {{start: number, end: number} | null} span - The span of the error.
 * @returns {string} The rendered error.
 */
function render(bytes, text, message, span) {
  if (span === null) {
    return `${message}\n`;
  }
  const { line, column } = translatePosition(bytes, span.start);
  const lineNum = line + 1;
  const colNum = column + 1;
  const gutter = String(lineNum).length;
  const content = text.split('\n')[line] ?? '';
  const highlightLen = Math.max(span.end - span.start, 0);
  let out = `TOML parse error at line ${lineNum}, column ${colNum}\n`;
  out += ' '.repeat(gutter + 1);
  out += '|\n';
  out += `${lineNum} | ${content}\n`;
  out += ' '.repeat(gutter + 1);
  out += '|';
  out += ' '.repeat(column + 1);
  out += '^';
  for (let i = 1; i < Math.min(highlightLen, Math.max(content.length - column, 1)); i++) {
    out += '^';
  }
  out += '\n';
  out += `${message}\n`;
  return out;
}

/**
 * Translate a byte offset into a line and a column.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {number} index - The byte offset.
 * @returns {{line: number, column: number}} The line and column.
 */
function translatePosition(bytes, index) {
  if (bytes.length === 0) {
    return { line: 0, column: index };
  }
  const safeIndex = Math.min(index, bytes.length - 1);
  const columnOffset = index - safeIndex;
  let lineStart = 0;
  for (let i = safeIndex; i >= 0; i--) {
    if (bytes[i] === 0x0a) {
      lineStart = i + 1;
      break;
    }
  }
  let line = 0;
  for (let i = 0; i < lineStart; i++) {
    if (bytes[i] === 0x0a) {
      line += 1;
    }
  }
  const column = countChars(bytes, lineStart, safeIndex) + columnOffset;
  return { line, column };
}

/**
 * Count the characters in a range of the input.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {number} start - The start of the range.
 * @param {number} end - The end of the range, inclusive.
 * @returns {number} The number of characters.
 */
function countChars(bytes, start, end) {
  let count = 0;
  for (let i = start; i <= end; i++) {
    // Every byte that does not continue a multi-byte sequence is a character.
    if (bytes[i] < 0x80 || bytes[i] >= 0xc0) {
      count += 1;
    }
  }
  return count - 1;
}

/**
 * Deserialize a value against a schema.
 * @param {DeValue} value - The value to deserialize.
 * @param {Schema} schema - The schema to check against.
 * @returns {unknown} The deserialized value.
 */
export function deserializeValue(value, schema) {
  switch (schema.type) {
    case 'bool':
      return deserializeBool(value);
    case 'string':
      return deserializeString(value);
    case 'i8':
    case 'i16':
    case 'i32':
    case 'i64':
    case 'isize':
    case 'u8':
    case 'u16':
    case 'u32':
    case 'u64':
    case 'usize':
      return deserializeInt(value, schema);
    case 'f32':
    case 'f64':
      return deserializeFloat(value, schema.type);
    case 'option':
      return deserializeValue(value, schema.inner);
    case 'vec':
      return deserializeSeq(value, schema.inner);
    case 'map':
      return deserializeMap(value, schema.inner);
    case 'struct':
      return deserializeStruct(value, schema);
    default:
      throw new Error(`unsupported schema type: ${String(schema.type)}`);
  }
}

/**
 * Deserialize a boolean.
 * @param {DeValue} value - The value to deserialize.
 * @returns {boolean} The boolean.
 */
function deserializeBool(value) {
  if (value.kind === 'Boolean') {
    return value.value;
  }
  throw new DecodeError(`invalid type: ${unexpected(value)}, expected a boolean`, value.span);
}

/**
 * Deserialize a string.
 * @param {DeValue} value - The value to deserialize.
 * @returns {string} The string.
 */
function deserializeString(value) {
  if (value.kind === 'String') {
    return value.text;
  }
  throw new DecodeError(`invalid type: ${unexpected(value)}, expected a string`, value.span);
}

/**
 * Deserialize an integer, following serde's visitor chain.
 * @param {DeValue} value - The value to deserialize.
 * @param {Schema} schema - The schema of the integer.
 * @returns {number | bigint} The integer.
 */
function deserializeInt(value, schema) {
  const expecting = schema.type;
  if (value.kind !== 'Integer') {
    throw new DecodeError(`invalid type: ${unexpected(value)}, expected ${expecting}`, value.span);
  }
  const text = value.text;
  const radix = value.radix;
  const asI64 = parseIntRadix(text, radix, i64Range);
  if (asI64 !== null) {
    return convertSigned(asI64, schema, value.span);
  }
  const asU64 = parseIntRadix(text, radix, u64Range);
  if (asU64 !== null) {
    return convertUnsigned(asU64, schema, value.span);
  }
  const asI128 = parseIntRadix(text, radix, i128Range);
  if (asI128 !== null) {
    throw new DecodeError(
      `invalid type: integer \`${asI128.toString()}\` as i128, expected ${expecting}`,
      value.span,
    );
  }
  const asU128 = parseIntRadix(text, radix, u128Range);
  if (asU128 !== null) {
    throw new DecodeError(
      `invalid type: integer \`${asU128.toString()}\` as u128, expected ${expecting}`,
      value.span,
    );
  }
  throw new DecodeError('integer number overflowed', value.span);
}

/**
 * Convert a value that fit an `i64` to the schema's type.
 * @param {bigint} value - The integer.
 * @param {Schema} schema - The schema of the integer.
 * @param {{start: number, end: number}} span - The span of the value.
 * @returns {number | bigint} The integer.
 */
function convertSigned(value, schema, span) {
  const [min, max] = signedRange(schema);
  if (value < min || value > max) {
    throw new DecodeError(
      `invalid value: integer \`${value.toString()}\`, expected ${String(schema.type)}`,
      span,
    );
  }
  return toJsInt(value);
}

/**
 * Convert a value that fit a `u64` to the schema's type.
 * @param {bigint} value - The integer.
 * @param {Schema} schema - The schema of the integer.
 * @param {{start: number, end: number}} span - The span of the value.
 * @returns {number | bigint} The integer.
 */
function convertUnsigned(value, schema, span) {
  const [, max] = signedRange(schema);
  if (value > max || (schema.unsigned && value < 0n)) {
    throw new DecodeError(
      `invalid value: integer \`${value.toString()}\`, expected ${String(schema.type)}`,
      span,
    );
  }
  return toJsInt(value);
}

/**
 * The signed range of an integer schema.
 * @param {Schema} schema - The schema of the integer.
 * @returns {[bigint, bigint]} The minimum and maximum.
 */
function signedRange(schema) {
  switch (schema.type) {
    case 'i8':
      return [-0x80n, 0x7fn];
    case 'i16':
      return [-0x8000n, 0x7fffn];
    case 'i32':
      return [-0x80000000n, 0x7fffffffn];
    case 'isize':
    case 'i64':
      return [-0x8000000000000000n, 0x7fffffffffffffffn];
    case 'u8':
      return [0n, 0xffn];
    case 'u16':
      return [0n, 0xffffn];
    case 'u32':
      return [0n, 0xffffffffn];
    case 'usize':
    case 'u64':
      return [0n, 0xffffffffffffffffn];
    default:
      throw new Error(`not an integer: ${String(schema.type)}`);
  }
}

/**
 * Convert an integer to a JavaScript number or bigint.
 * @param {bigint} value - The integer.
 * @returns {number | bigint} The integer.
 */
function toJsInt(value) {
  if (value >= -0x800000000000n && value <= 0x7fffffffffffn) {
    return Number(value);
  }
  return value;
}

/**
 * The `i64` range check.
 * @param {bigint} value - The integer.
 * @returns {boolean} True when the integer fits an `i64`.
 */
function i64Range(value) {
  return value >= -0x8000000000000000n && value <= 0x7fffffffffffffffn;
}

/**
 * The `u64` range check.
 * @param {bigint} value - The integer.
 * @returns {boolean} True when the integer fits a `u64`.
 */
function u64Range(value) {
  return value >= 0n && value <= 0xffffffffffffffffn;
}

/**
 * The `i128` range check.
 * @param {bigint} value - The integer.
 * @returns {boolean} True when the integer fits an `i128`.
 */
function i128Range(value) {
  return (
    value >= -0x80000000000000000000000000000000n && value <= 0x7fffffffffffffffffffffffffffffffn
  );
}

/**
 * The `u128` range check.
 * @param {bigint} value - The integer.
 * @returns {boolean} True when the integer fits a `u128`.
 */
function u128Range(value) {
  return value >= 0n && value <= 0xffffffffffffffffffffffffffffffffn;
}

/**
 * Parse an integer the way Rust's `from_str_radix` does.
 * @param {string} text - The text to parse.
 * @param {number} radix - The radix of the integer.
 * @param {(value: bigint) => boolean} range - The range the integer must fit.
 * @returns {bigint | null} The integer, or null when it does not fit.
 */
function parseIntRadix(text, radix, range) {
  if (text.length === 0) {
    return null;
  }
  let index = 0;
  let negative = false;
  if (text[0] === '+') {
    index = 1;
  } else if (text[0] === '-') {
    negative = true;
    index = 1;
  }
  if (index >= text.length) {
    return null;
  }
  let value = 0n;
  for (; index < text.length; index++) {
    const digit = digitValue(text.charCodeAt(index));
    if (digit < 0 || digit >= radix) {
      return null;
    }
    value = value * BigInt(radix) + BigInt(digit);
  }
  const signed = negative ? -value : value;
  if (!range(signed)) {
    return null;
  }
  return signed;
}

/**
 * The value of a digit character.
 * @param {number} code - The character code.
 * @returns {number} The digit value, or -1.
 */
function digitValue(code) {
  if (code >= 0x30 && code <= 0x39) {
    return code - 0x30;
  }
  if (code >= 0x61 && code <= 0x7a) {
    return code - 0x61 + 10;
  }
  if (code >= 0x41 && code <= 0x5a) {
    return code - 0x41 + 10;
  }
  return -1;
}

/**
 * Deserialize a float.
 * @param {DeValue} value - The value to deserialize.
 * @param {string} expecting - The name of the float type.
 * @returns {number} The float.
 */
function deserializeFloat(value, expecting) {
  if (value.kind === 'Integer') {
    const asI64 = parseIntRadix(value.text, value.radix, i64Range);
    if (asI64 !== null) {
      return expecting === 'f32' ? roundToF32(Number(asI64)) : Number(asI64);
    }
    const asU64 = parseIntRadix(value.text, value.radix, u64Range);
    if (asU64 !== null) {
      return expecting === 'f32' ? roundToF32(Number(asU64)) : Number(asU64);
    }
    const asI128 = parseIntRadix(value.text, value.radix, i128Range);
    if (asI128 !== null) {
      throw new DecodeError(
        `invalid type: integer \`${asI128.toString()}\` as i128, expected ${expecting}`,
        value.span,
      );
    }
    const asU128 = parseIntRadix(value.text, value.radix, u128Range);
    if (asU128 !== null) {
      throw new DecodeError(
        `invalid type: integer \`${asU128.toString()}\` as u128, expected ${expecting}`,
        value.span,
      );
    }
    throw new DecodeError('integer number overflowed', value.span);
  }
  if (value.kind !== 'Float') {
    throw new DecodeError(`invalid type: ${unexpected(value)}, expected ${expecting}`, value.span);
  }
  const parsed = parseRustF64(value.text);
  if (parsed === null) {
    throw new DecodeError('floating-point number overflowed', value.span);
  }
  if (expecting === 'f32') {
    return roundToF32(parsed);
  }
  return parsed;
}

/**
 * Parse an integer value the way the `toml` crate turns it into a number.
 * @param {DeValue} value - The integer value.
 * @returns {number} The number.
 * @throws {DecodeError} When the integer does not fit any Rust integer.
 */
function parseInteger(value) {
  const asI64 = parseIntRadix(value.text, value.radix, i64Range);
  if (asI64 !== null) {
    return Number(asI64);
  }
  const asU64 = parseIntRadix(value.text, value.radix, u64Range);
  if (asU64 !== null) {
    return Number(asU64);
  }
  const asI128 = parseIntRadix(value.text, value.radix, i128Range);
  if (asI128 !== null) {
    return Number(asI128);
  }
  const asU128 = parseIntRadix(value.text, value.radix, u128Range);
  if (asU128 !== null) {
    return Number(asU128);
  }
  throw new DecodeError('integer number overflowed', value.span);
}

/**
 * Deserialize an array.
 * @param {DeValue} value - The value to deserialize.
 * @param {Schema} schema - The schema of the items.
 * @returns {unknown[]} The array.
 */
function deserializeSeq(value, schema) {
  if (value.kind !== 'Array') {
    throw new DecodeError(`invalid type: ${unexpected(value)}, expected a sequence`, value.span);
  }
  const items = [];
  for (const item of value.items) {
    items.push(deserializeValue(item, schema));
  }
  return items;
}

/**
 * Deserialize a map.
 * @param {DeValue} value - The value to deserialize.
 * @param {Schema} schema - The schema of the values.
 * @returns {Object} The map.
 */
function deserializeMap(value, schema) {
  if (value.kind !== 'Table') {
    throw new DecodeError(`invalid type: ${unexpected(value)}, expected a map`, value.span);
  }
  const map = {};
  for (const [key, entry] of value.table.sortedEntries()) {
    map[key] = deserializeValue(entry.value, schema);
  }
  return map;
}

/**
 * Deserialize a struct.
 * @param {DeValue} value - The value to deserialize.
 * @param {Schema} schema - The schema of the struct.
 * @returns {Object} The struct.
 */
function deserializeStruct(value, schema) {
  if (value.kind === 'Array') {
    return deserializeStructFromSeq(value, schema);
  }
  if (value.kind !== 'Table') {
    throw new DecodeError(
      `invalid type: ${unexpected(value)}, expected struct ${schema.name}`,
      value.span,
    );
  }
  const fieldNames = Object.keys(schema.fields);
  /** @type {Map<string, unknown>} */
  const values = new Map();
  for (const [key, entry] of value.table.sortedEntries()) {
    if (Object.prototype.hasOwnProperty.call(schema.fields, key)) {
      values.set(key, deserializeValue(entry.value, schema.fields[key]));
    } else {
      deserializeIgnored(entry.value);
    }
  }
  const result = {};
  for (const name of fieldNames) {
    if (values.has(name)) {
      result[name] = values.get(name);
    } else if (schema.fields[name].type === 'option') {
      result[name] = null;
    } else {
      throw new DecodeError(`missing field \`${name}\``, value.span);
    }
  }
  return result;
}

/**
 * Deserialize a struct from a sequence of values, the way serde's
 * `visit_seq` assigns struct fields by position.
 * @param {DeValue} value - The sequence to deserialize.
 * @param {Schema} schema - The schema of the struct.
 * @returns {Object} The struct.
 */
function deserializeStructFromSeq(value, schema) {
  const fieldNames = Object.keys(schema.fields);
  const expecting = `struct ${schema.name} with ${
    fieldNames.length === 1 ? '1 element' : `${fieldNames.length} elements`
  }`;
  const result = {};
  for (const [index, name] of fieldNames.entries()) {
    const item = value.items[index];
    if (item === undefined) {
      throw new DecodeError(`invalid length ${index}, expected ${expecting}`, value.span);
    }
    result[name] = deserializeValue(item, schema.fields[name]);
  }
  return result;
}

/**
 * Walk a value the way serde's `IgnoredAny` does, so an unreadable number is
 * still reported.
 * @param {DeValue} value - The value to walk.
 * @returns {void}
 */
function deserializeIgnored(value) {
  switch (value.kind) {
    case 'Integer':
      parseInteger(value);
      return;
    case 'Float': {
      const parsed = parseRustF64(value.text);
      if (parsed === null) {
        throw new DecodeError('floating-point number overflowed', value.span);
      }
      return;
    }
    case 'Array':
      for (const item of value.items) {
        deserializeIgnored(item);
      }
      return;
    case 'Table':
      for (const [, entry] of value.table.sortedEntries()) {
        deserializeIgnored(entry.value);
      }
      return;
    default:
      return;
  }
}

/**
 * The unexpected description of a value, as serde reports it.
 * @param {DeValue} value - The value.
 * @returns {string} The description.
 */
function unexpected(value) {
  switch (value.kind) {
    case 'String':
      return `string ${debugStr(value.text)}`;
    case 'Integer': {
      const asI64 = parseIntRadix(value.text, value.radix, i64Range);
      const asU64 = asI64 === null ? parseIntRadix(value.text, value.radix, u64Range) : null;
      const number = asI64 !== null ? asI64 : asU64;
      return number === null
        ? `integer \`${value.text}\``
        : `integer \`${number.toString()}\``;
    }
    case 'Float': {
      const parsed = parseRustF64(value.text);
      return `floating point \`${parsed === null ? value.text : withDecimalPoint(parsed)}\``;
    }
    case 'Boolean':
      return `boolean \`${value.value ? 'true' : 'false'}\``;
    case 'Datetime':
      return 'map';
    case 'Array':
      return 'sequence';
    default:
      return 'map';
  }
}

/**
 * Format a float the way serde's `WithDecimalPoint` does.
 * @param {number} value - The float.
 * @returns {string} The formatted float.
 */
function withDecimalPoint(value) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  const display = displayF64(value);
  if (display.includes('.')) {
    return display;
  }
  return `${display}.0`;
}
