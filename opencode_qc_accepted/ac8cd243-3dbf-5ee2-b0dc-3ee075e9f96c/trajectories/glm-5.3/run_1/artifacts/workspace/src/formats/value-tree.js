/**
 * The typed value tree standing in for serde's serialization calls.
 *
 * Every format module walks this tree, so the load and store logic of the
 * package works the same for all entry points.
 * @module value-tree
 */

import { compareUtf8, debugStr, roundToF32, SCALAR_RANGES, toBigInt } from '../rust.js';

/**
 * @typedef {import('../schema.js').Schema} Schema
 */

/**
 * @typedef {Object} TypedValue
 * @property {string} kind - One of bool, i8..u64, isize, usize, f32, f64, str,
 * none, some, seq, map, struct.
 * @property {unknown} [value] - The scalar value.
 * @property {TypedValue} [inner] - The wrapped value of an option.
 * @property {TypedValue[]} [items] - The items of a sequence.
 * @property {[string, TypedValue][]} [entries] - The entries of a map or
 * struct, in order.
 * @property {string} [name] - The struct name.
 */

/**
 * Build the typed value tree of a value for a schema.
 *
 * The tree mirrors the calls serde would make for the matching Rust type; a
 * value that does not fit the schema raises an error describing the mismatch.
 * @param {unknown} value - The value to describe.
 * @param {Schema} schema - The schema of the value.
 * @returns {TypedValue} The typed value tree.
 */
export function buildTree(value, schema) {
  switch (schema.type) {
    case 'bool':
      if (typeof value !== 'boolean') {
        throw mismatch(value, 'a boolean');
      }
      return { kind: 'bool', value };

    case 'string':
      if (typeof value !== 'string') {
        throw mismatch(value, 'a string');
      }
      return { kind: 'str', value };

    case 'i8':
    case 'i16':
    case 'i32':
    case 'i64':
    case 'isize':
    case 'u8':
    case 'u16':
    case 'u32':
    case 'u64':
    case 'usize': {
      const int = expectInteger(value);
      const [min, max] = SCALAR_RANGES[schema.type];
      if (int < min || int > max) {
        throw outOfRange(int, schema.type);
      }
      return { kind: schema.type, value: int };
    }

    case 'f32':
      if (typeof value !== 'number') {
        throw mismatch(value, 'f32');
      }
      return { kind: 'f32', value: roundToF32(value) };

    case 'f64':
      if (typeof value !== 'number') {
        throw mismatch(value, 'f64');
      }
      return { kind: 'f64', value };

    case 'option':
      if (value === null || value === undefined) {
        return { kind: 'none' };
      }
      return { kind: 'some', inner: buildTree(value, schema.inner) };

    case 'vec': {
      if (!Array.isArray(value)) {
        throw mismatch(value, 'a sequence');
      }
      return { kind: 'seq', items: value.map((item) => buildTree(item, schema.inner)) };
    }

    case 'map': {
      if (typeof value !== 'object' || value === null || Array.isArray(value)) {
        throw mismatch(value, 'a map');
      }
      const entries = Object.entries(value).map(([key, item]) => [
        key,
        buildTree(item, schema.inner),
      ]);
      entries.sort((a, b) => compareUtf8(a[0], b[0]));
      return { kind: 'map', entries };
    }

    case 'struct': {
      if (typeof value !== 'object' || value === null || Array.isArray(value)) {
        throw mismatch(value, `struct ${schema.name}`);
      }
      const entries = [];
      for (const field of Object.keys(schema.fields)) {
        if (!Object.prototype.hasOwnProperty.call(value, field)) {
          throw missingField(field);
        }
        entries.push([field, buildTree(value[field], schema.fields[field])]);
      }
      return { kind: 'struct', name: schema.name, entries };
    }

    default:
      throw new TypeError(`unknown schema type ${schema.type}`);
  }
}

/**
 * Read an integer value as a BigInt.
 * @param {unknown} value - The value to read.
 * @returns {bigint} The integer value.
 */
function expectInteger(value) {
  if (typeof value === 'bigint') {
    return value;
  }
  if (typeof value === 'number' && Number.isInteger(value)) {
    return toBigInt(value);
  }
  throw new Error(`invalid type: ${unexpected(value)}, expected an integer`);
}

/**
 * Build the serialization error of a type mismatch.
 * @param {unknown} value - The value that does not fit.
 * @param {string} expected - The description of the expected type.
 * @returns {Error} The error.
 */
function mismatch(value, expected) {
  return new Error(`invalid type: ${unexpected(value)}, expected ${expected}`);
}

/**
 * Build the serialization error of a value outside its type's range.
 * @param {bigint} int - The out-of-range integer.
 * @param {string} ty - The Rust type name.
 * @returns {Error} The error.
 */
function outOfRange(int, ty) {
  return new Error(`invalid value: integer \`${int}\`, expected ${ty}`);
}

/**
 * Build the serialization error of a missing struct field.
 * @param {string} field - The missing field name.
 * @returns {Error} The error.
 */
function missingField(field) {
  return new Error(`invalid value: missing field \`${field}\``);
}

/**
 * Describe a JavaScript value the way serde describes unexpected input.
 * @param {unknown} value - The value to describe.
 * @returns {string} The description.
 */
export function unexpected(value) {
  if (value === null || value === undefined) return 'unit value';
  if (typeof value === 'boolean') return `boolean \`${value}\``;
  if (typeof value === 'number') {
    if (Number.isInteger(value)) {
      return `integer \`${value}\``;
    }
    return `floating point \`${withDecimalPoint(value)}\``;
  }
  if (typeof value === 'bigint') return `integer \`${value}\``;
  if (typeof value === 'string') return `string ${debugStr(value)}`;
  if (Array.isArray(value)) return 'sequence';
  return 'map';
}

/**
 * Format a float with a decimal point, as serde does.
 * @param {number} value - The float.
 * @returns {string} The formatted float.
 */
function withDecimalPoint(value) {
  const text = String(value);
  return text.includes('.') ? text : `${text}.0`;
}
