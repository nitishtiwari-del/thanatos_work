/**
 * The serializer of the `serde_yaml` crate: a schema-driven walk that feeds
 * events to the libyaml emitter.
 * @module yaml-ser
 */

import {
  Emitter,
  EventType,
  ScalarStyle,
} from './yaml-emitter.js';
import { SCALAR_RANGES, compareUtf8, displayInt, ryuF32, ryuF64, toBigInt } from '../rust.js';

/**
 * Serialize a value as a YAML document, like `serde_yaml::to_string`.
 * @param {unknown} value - The value to serialize.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {string} The YAML text.
 * @throws {Error} When the value does not match the schema.
 */
export function serializeDocument(value, schema) {
  const emitter = new Emitter();
  emitter.emit({ type: EventType.STREAM_START });
  const serializer = new Serializer(emitter);
  serializer.serializeValue(value, schema);
  return emitter.flushToString();
}

/**
 * The schema-driven serializer, mirroring serde's `Serializer` for the value
 * kinds our schemas describe.
 */
class Serializer {
  /**
   * Create a serializer.
   * @param {Emitter} emitter - The emitter to write with.
   */
  constructor(emitter) {
    this.emitter = emitter;
    this.depth = 0;
  }

  /**
   * Emit a scalar event.
   * @param {string} value - The scalar text.
   * @param {string} style - The style to write it in.
   * @returns {void}
   */
  emitScalar(value, style) {
    this.valueStart();
    this.emitter.emit({
      type: EventType.SCALAR,
      scalar: { value, style },
      tag: undefined,
      plainImplicit: true,
      quotedImplicit: true,
    });
    this.valueEnd();
  }

  /**
   * Note the start of a value, starting a document at the root.
   * @returns {void}
   */
  valueStart() {
    if (this.depth === 0) {
      this.emitter.emit({ type: EventType.DOCUMENT_START, implicit: true });
    }
    this.depth += 1;
  }

  /**
   * Note the end of a value, ending the document at the root.
   * @returns {void}
   */
  valueEnd() {
    this.depth -= 1;
    if (this.depth === 0) {
      this.emitter.emit({ type: EventType.DOCUMENT_END, implicit: true });
    }
  }

  /**
   * Serialize a value against its schema.
   * @param {unknown} value - The value to serialize.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {void}
   * @throws {Error} When the value does not match the schema.
   */
  serializeValue(value, schema) {
    switch (schema.type) {
      case 'bool':
        checkBool(value);
        this.emitScalar(value ? 'true' : 'false', ScalarStyle.PLAIN);
        return;
      case 'string':
        checkString(value);
        this.emitScalar(value, inferScalarStyle(value));
        return;
      case 'f32':
      case 'f64': {
        checkFloat(value);
        if (Number.isNaN(value)) {
          this.emitScalar('.nan', ScalarStyle.PLAIN);
          return;
        }
        if (value === Number.POSITIVE_INFINITY) {
          this.emitScalar('.inf', ScalarStyle.PLAIN);
          return;
        }
        if (value === Number.NEGATIVE_INFINITY) {
          this.emitScalar('-.inf', ScalarStyle.PLAIN);
          return;
        }
        // An f32 field holds the value rounded to the nearest f32.
        const text =
          schema.type === 'f32'
            ? ryuF32(Math.fround(/** @type {number} */ (value)))
            : ryuF64(/** @type {number} */ (value));
        this.emitScalar(text, ScalarStyle.PLAIN);
        return;
      }
      case 'option':
        if (value === null || value === undefined) {
          this.emitScalar('null', ScalarStyle.PLAIN);
          return;
        }
        this.serializeValue(value, schema.inner);
        return;
      case 'vec':
        this.serializeSeq(value, schema);
        return;
      case 'map':
        this.serializeMap(value, schema);
        return;
      case 'struct':
        this.serializeStruct(value, schema);
        return;
      default:
        this.serializeInteger(value, schema);
    }
  }

  /**
   * Serialize an integer against its schema.
   * @param {unknown} value - The value to serialize.
   * @param {import('../schema.js').Schema} schema - The schema of the integer.
   * @returns {void}
   * @throws {Error} When the value is not an integer of the schema's type.
   */
  serializeInteger(value, schema) {
    const num = integerValue(value, schema);
    this.emitScalar(displayInt(num), ScalarStyle.PLAIN);
  }

  /**
   * Serialize a sequence against its schema.
   * @param {unknown} value - The value to serialize.
   * @param {import('../schema.js').Schema} schema - The schema of the elements.
   * @returns {void}
   * @throws {Error} When the value is not a sequence.
   */
  serializeSeq(value, schema) {
    if (!Array.isArray(value)) {
      throw new Error(`invalid type: ${describeUnexpected(value)}, expected a sequence`);
    }
    this.valueStart();
    this.emitter.emit({ type: EventType.SEQUENCE_START, implicit: true, tag: undefined });
    for (const item of value) {
      this.serializeValue(item, schema.inner);
    }
    this.emitter.emit({ type: EventType.SEQUENCE_END });
    this.valueEnd();
  }

  /**
   * Serialize a map against its schema, its keys in byte order.
   * @param {unknown} value - The value to serialize.
   * @param {import('../schema.js').Schema} schema - The schema of the values.
   * @returns {void}
   * @throws {Error} When the value is not a map.
   */
  serializeMap(value, schema) {
    if (typeof value !== 'object' || value === null || Array.isArray(value)) {
      throw new Error(`invalid type: ${describeUnexpected(value)}, expected a map`);
    }
    this.valueStart();
    this.emitter.emit({ type: EventType.MAPPING_START, implicit: true, tag: undefined });
    for (const key of Object.keys(value).sort(compareUtf8)) {
      checkString(key);
      this.emitScalar(key, inferScalarStyle(key));
      this.serializeValue(value[key], schema.inner);
    }
    this.emitter.emit({ type: EventType.MAPPING_END });
    this.valueEnd();
  }

  /**
   * Serialize a struct against its schema.
   * @param {unknown} value - The value to serialize.
   * @param {import('../schema.js').Schema} schema - The schema of the struct.
   * @returns {void}
   * @throws {Error} When the value is not the struct.
   */
  serializeStruct(value, schema) {
    if (typeof value !== 'object' || value === null || Array.isArray(value)) {
      throw new Error(
        `invalid type: ${describeUnexpected(value)}, expected struct ${schema.name}`,
      );
    }
    this.valueStart();
    this.emitter.emit({ type: EventType.MAPPING_START, implicit: true, tag: undefined });
    for (const key of Object.keys(schema.fields)) {
      this.emitScalar(key, inferScalarStyle(key));
      this.serializeValue(value[key], schema.fields[key]);
    }
    this.emitter.emit({ type: EventType.MAPPING_END });
    this.valueEnd();
  }
}

/**
 * The style a string is written in, following `serde_yaml`'s inference.
 * @param {string} value - The string.
 * @returns {string} The style.
 */
export function inferScalarStyle(value) {
  if (value.includes('\n')) {
    return ScalarStyle.LITERAL;
  }
  // A string that would parse as null, a boolean, an integer or a float is
  // quoted so it reads back as the string.
  if (value === '' || isYamlNull(value)) {
    return ScalarStyle.SINGLE_QUOTED;
  }
  if (parseYamlBool(value) !== null) {
    return ScalarStyle.SINGLE_QUOTED;
  }
  if (visitYamlInt(value)) {
    return ScalarStyle.SINGLE_QUOTED;
  }
  if (!digitsButNotNumber(value) && parseYamlF64(value) !== null) {
    return ScalarStyle.SINGLE_QUOTED;
  }
  if (digitsButNotNumber(value)) {
    return ScalarStyle.SINGLE_QUOTED;
  }
  return ScalarStyle.ANY;
}

/**
 * Whether a string is the null of the YAML grammar.
 * @param {string} value - The string.
 * @returns {boolean} True for null.
 */
export function isYamlNull(value) {
  return value === 'null' || value === 'Null' || value === 'NULL' || value === '~';
}

/**
 * Parse a string as a YAML boolean.
 * @param {string} value - The string.
 * @returns {boolean | null} The boolean, or null.
 */
export function parseYamlBool(value) {
  switch (value) {
    case 'true':
    case 'True':
    case 'TRUE':
      return true;
    case 'false':
    case 'False':
    case 'FALSE':
      return false;
    default:
      return null;
  }
}

/**
 * Check a string against the YAML integer grammar of the crate.
 * @param {string} value - The string.
 * @returns {boolean} True when the string is an integer.
 */
export function visitYamlInt(value) {
  return (
    parseUnsignedInt(value, 'u64') !== null ||
    parseNegativeInt(value, 'i64') !== null ||
    parseUnsignedInt(value, 'u128') !== null ||
    parseNegativeInt(value, 'i128') !== null
  );
}

/**
 * Parse an unsigned integer the way the crate does.
 * @param {string} scalar - The text.
 * @param {string} type - The integer type to parse as.
 * @returns {bigint | null} The integer, or null.
 */
export function parseUnsignedInt(scalar, type) {
  const unpositive = scalar.startsWith('+') ? scalar.slice(1) : scalar;
  if (unpositive.startsWith('+') || unpositive.startsWith('-')) {
    return null;
  }
  for (const [prefix, radix] of [
    ['0x', 16],
    ['0o', 8],
    ['0b', 2],
  ]) {
    if (unpositive.startsWith(prefix)) {
      const rest = unpositive.slice(2);
      if (rest.startsWith('+') || rest.startsWith('-')) {
        return null;
      }
      const value = fromStrRadix(rest, radix);
      if (value !== null && inRange(value, type)) {
        return value;
      }
    }
  }
  if (digitsButNotNumber(scalar)) {
    return null;
  }
  const value = fromStrRadix(unpositive, 10);
  if (value === null || !inRange(value, type)) {
    return null;
  }
  return value;
}

/**
 * Parse a negative integer the way the crate does.
 * @param {string} scalar - The text.
 * @param {string} type - The integer type to parse as.
 * @returns {bigint | null} The integer, or null.
 */
export function parseNegativeInt(scalar, type) {
  for (const [prefix, radix] of [
    ['0x', 16],
    ['0o', 8],
    ['0b', 2],
  ]) {
    if (scalar.startsWith('-' + prefix)) {
      const value = fromStrRadix('-' + scalar.slice(3), radix);
      if (value !== null && inRange(value, type)) {
        return value;
      }
    }
  }
  if (digitsButNotNumber(scalar)) {
    return null;
  }
  const value = fromStrRadix(scalar, 10);
  if (value === null || !inRange(value, type)) {
    return null;
  }
  return value;
}

/**
 * Whether a scalar of digits with a leading zero is a string, not a number.
 * @param {string} scalar - The text.
 * @returns {boolean} True for digits but not a number.
 */
export function digitsButNotNumber(scalar) {
  const stripped = scalar.startsWith('-') || scalar.startsWith('+') ? scalar.slice(1) : scalar;
  return stripped.length > 1 && stripped.startsWith('0') && /^\d+$/.test(stripped.slice(1));
}

/**
 * Parse a string as a float the way the crate does.
 * @param {string} scalar - The text.
 * @returns {number | null} The float, or null.
 */
export function parseYamlF64(scalar) {
  let unpositive = scalar;
  if (scalar.startsWith('+')) {
    unpositive = scalar.slice(1);
    if (unpositive.startsWith('+') || unpositive.startsWith('-')) {
      return null;
    }
  }
  if (unpositive === '.inf' || unpositive === '.Inf' || unpositive === '.INF') {
    return Number.POSITIVE_INFINITY;
  }
  if (scalar === '-.inf' || scalar === '-.Inf' || scalar === '-.INF') {
    return Number.NEGATIVE_INFINITY;
  }
  if (unpositive === '.nan' || unpositive === '.NaN' || unpositive === '.NAN') {
    return Number.NaN;
  }
  const float = rustParseF64(unpositive);
  if (float !== null && Number.isFinite(float)) {
    return float;
  }
  return null;
}

/**
 * Parse a string as Rust's `f64::from_str` does, rejecting the forms it
 * rejects.
 * @param {string} text - The text.
 * @returns {number | null} The float, or null when the text is not a float.
 */
function rustParseF64(text) {
  if (!/^[+-]?(inf|infinity)$/i.test(text)) {
    if (!/^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$/.test(text)) {
      return null;
    }
  }
  const value = Number(text);
  return Number.isNaN(value) ? null : value;
}

/**
 * Parse digits in a radix the way Rust's `from_str_radix` does, which takes no
 * underscores and a leading sign.
 * @param {string} text - The digits.
 * @param {number} radix - The radix.
 * @returns {bigint | null} The integer, or null when the digits are invalid.
 */
export function fromStrRadix(text, radix) {
  if (text === '') {
    return null;
  }
  let negative = false;
  let digits = text;
  if (digits.startsWith('+')) {
    digits = digits.slice(1);
  } else if (digits.startsWith('-')) {
    negative = true;
    digits = digits.slice(1);
  }
  if (digits === '') {
    return null;
  }
  let value = 0n;
  for (const ch of digits) {
    const digit = digitValue(ch);
    if (digit < 0 || digit >= radix) {
      return null;
    }
    value = value * BigInt(radix) + BigInt(digit);
  }
  return negative ? -value : value;
}

/**
 * The value of a digit character.
 * @param {string} ch - The character.
 * @returns {number} The value, or -1 when it is not a digit.
 */
function digitValue(ch) {
  if (ch >= '0' && ch <= '9') {
    return ch.charCodeAt(0) - 48;
  }
  if (ch >= 'a' && ch <= 'z') {
    return ch.charCodeAt(0) - 87;
  }
  if (ch >= 'A' && ch <= 'Z') {
    return ch.charCodeAt(0) - 55;
  }
  return -1;
}

/**
 * Whether a value is in the range of an integer type.
 * @param {bigint} value - The value.
 * @param {string} type - The integer type.
 * @returns {boolean} True when in range.
 */
function inRange(value, type) {
  switch (type) {
    case 'u64':
      return value >= 0n && value <= 2n ** 64n - 1n;
    case 'i64':
      return value >= -(2n ** 63n) && value <= 2n ** 63n - 1n;
    case 'u128':
      return value >= 0n && value <= 2n ** 128n - 1n;
    case 'i128':
      return value >= -(2n ** 127n) && value <= 2n ** 127n - 1n;
    default:
      return false;
  }
}

/**
 * Check that a value is a boolean.
 * @param {unknown} value - The value.
 * @returns {void}
 * @throws {Error} When the value is not a boolean.
 */
function checkBool(value) {
  if (typeof value !== 'boolean') {
    throw new Error(`invalid type: ${describeUnexpected(value)}, expected a boolean`);
  }
}

/**
 * Check that a value is a string.
 * @param {unknown} value - The value.
 * @returns {void}
 * @throws {Error} When the value is not a string.
 */
function checkString(value) {
  if (typeof value !== 'string') {
    throw new Error(`invalid type: ${describeUnexpected(value)}, expected a string`);
  }
}

/**
 * Check that a value is a number.
 * @param {unknown} value - The value.
 * @returns {void}
 * @throws {Error} When the value is not a number.
 */
function checkFloat(value) {
  if (typeof value !== 'number') {
    throw new Error(`invalid type: ${describeUnexpected(value)}, expected f32 or f64`);
  }
}

/**
 * Check that a value is an integer of a schema's type and return it.
 * @param {unknown} value - The value.
 * @param {import('../schema.js').Schema} schema - The schema of the integer.
 * @returns {bigint} The integer.
 * @throws {Error} When the value is not an integer of the schema's type.
 */
function integerValue(value, schema) {
  let num;
  if (typeof value === 'number' && Number.isInteger(value)) {
    num = toBigInt(value);
  } else if (typeof value === 'bigint') {
    num = value;
  } else {
    throw new Error(`invalid type: ${describeUnexpected(value)}, expected ${schema.type}`);
  }
  const [min, max] = SCALAR_RANGES[schema.type];
  if (num < min || num > max) {
    throw new Error(`invalid value: integer \`${displayInt(num)}\`, expected ${schema.type}`);
  }
  return num;
}

/**
 * Describe a value the way serde does in an invalid type error.
 * @param {unknown} value - The value to describe.
 * @returns {string} The description.
 */
function describeUnexpected(value) {
  if (value === null || value === undefined) return 'unit value';
  if (typeof value === 'boolean') return `boolean \`${value}\``;
  if (typeof value === 'number') {
    return Number.isInteger(value) ? `integer \`${value}\`` : 'floating point value';
  }
  if (typeof value === 'bigint') return `integer \`${value}\``;
  if (typeof value === 'string') return `string ${debugStr(value)}`;
  if (Array.isArray(value)) return 'sequence';
  return 'map';
}

/**
 * Format a string as Rust's `{:?}` does for the strings serde reports.
 * @param {string} value - The string.
 * @returns {string} The formatted string.
 */
function debugStr(value) {
  let out = '"';
  for (const ch of value) {
    switch (ch) {
      case '"':
        out += '\\"';
        break;
      case '\\':
        out += '\\\\';
        break;
      case '\n':
        out += '\\n';
        break;
      case '\r':
        out += '\\r';
        break;
      case '\t':
        out += '\\t';
        break;
      default: {
        const code = /** @type {number} */ (ch.codePointAt(0));
        if (code < 0x20 || code === 0x7f) {
          out += `\\u{${code.toString(16)}}`;
        } else {
          out += ch;
        }
      }
    }
  }
  return out + '"';
}
