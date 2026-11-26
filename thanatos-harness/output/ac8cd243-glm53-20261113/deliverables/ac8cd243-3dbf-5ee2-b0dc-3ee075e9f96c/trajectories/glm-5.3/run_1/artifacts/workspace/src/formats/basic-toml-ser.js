/**
 * The serializer of the `basic-toml` crate, a port of its `ser.rs`.
 *
 * The serializer is a state machine that emits values, tables and arrays of
 * tables in the order the type presents them.
 * @module basic-toml-ser
 */

import { SCALAR_RANGES, compareUtf8, displayF32, displayF64, displayInt } from '../rust.js';

/**
 * The end of the state chain.
 * @typedef {{kind: 'end'}} EndState
 */

/**
 * A table state.
 * @typedef {{kind: 'table', key: string, parent: State, first: {value: boolean},
 *           tableEmitted: {value: boolean}}} TableState
 */

/**
 * An array state.
 * @typedef {{kind: 'array', parent: State, first: {value: boolean},
 *           type: {value: string | null}, len: number | null}} ArrayState
 */

/** @typedef {EndState | TableState | ArrayState} State */

/**
 * The error of the serializer, mirroring the crate's `ser::Error`.
 */
export class SerError extends Error {}

/**
 * The serializer writing a value as TOML.
 *
 * The destination is an array of string pieces; `text` joins them.
 */
class Serializer {
  /**
   * Create a serializer.
   * @param {string[]} dst - The destination pieces.
   * @param {State} state - The state the value is written in.
   */
  constructor(dst, state) {
    this.dst = dst;
    this.state = state;
  }

  /**
   * Write a scalar value preceded by its key.
   * @param {string} text - The `Display` text of the value.
   * @param {string} type - The kind of array the value appears in.
   * @returns {void}
   */
  display(text, type) {
    this.emitKey(type);
    this.dst.push(text);
    if (this.state.kind === 'table') {
      this.dst.push('\n');
    }
  }

  /**
   * Write a string value preceded by its key.
   * @param {string} value - The string.
   * @returns {void}
   */
  serializeStr(value) {
    this.emitKey('Started');
    this.emitStr(value);
    if (this.state.kind === 'table') {
      this.dst.push('\n');
    }
  }

  /**
   * Write a float value the way the crate does.
   * @param {number} value - The float.
   * @param {boolean} is32 - Whether the value is an `f32`.
   * @returns {void}
   */
  serializeFloat(value, is32) {
    this.emitKey('Started');
    const text = is32 ? displayF32(value) : displayF64(value);
    if (Number.isNaN(value)) {
      this.dst.push('nan');
    } else if (value === 0) {
      this.dst.push(Object.is(value, -0) ? '-0.0' : '0.0');
    } else {
      this.dst.push(text);
      if (value % 1.0 === 0.0) {
        this.dst.push('.0');
      }
    }
    if (this.state.kind === 'table') {
      this.dst.push('\n');
    }
  }

  /**
   * Write the key a value is written for.
   * @param {string} type - The kind of array the value appears in.
   * @returns {void}
   */
  emitKey(type) {
    this.arrayType(type);
    this.doEmitKey(this.state);
  }

  /**
   * Record the kind of array being written.
   * @param {string} type - The kind of array the value appears in.
   * @returns {void}
   */
  arrayType(type) {
    if (this.state.kind === 'array' && this.state.type.value === null) {
      this.state.type.value = type;
    }
  }

  /**
   * Write the key a value is written for.
   * @param {State} state - The state to write the key of.
   * @returns {void}
   */
  doEmitKey(state) {
    if (state.kind === 'end') {
      return;
    }
    if (state.kind === 'array') {
      if (state.first.value) {
        this.doEmitKey(state.parent);
      }
      this.emitArray(state.first);
      return;
    }
    if (state.tableEmitted.value) {
      throw new SerError('values must be emitted before tables');
    }
    if (state.first.value) {
      this.emitTableHeader(state.parent);
      state.first.value = false;
    }
    this.escapeKey(state.key);
    this.dst.push(' = ');
  }

  /**
   * Write the separator of an array.
   * @param {{value: boolean}} first - Whether this is the first element.
   * @returns {void}
   */
  emitArray(first) {
    this.dst.push(first.value ? '[' : ', ');
  }

  /**
   * Write a key, bare when it can be.
   * @param {string} key - The key.
   * @returns {void}
   */
  escapeKey(key) {
    const ok =
      key.length > 0 &&
      [...key].every((c) => /[a-zA-Z0-9-_]/.test(c));
    if (ok) {
      this.dst.push(key);
    } else {
      this.emitStr(key);
    }
  }

  /**
   * Write a quoted string with the crate's escapes.
   * @param {string} value - The string.
   * @returns {void}
   */
  emitStr(value) {
    this.dst.push('"');
    for (const ch of value) {
      switch (ch) {
        case '\b':
          this.dst.push('\\b');
          break;
        case '\t':
          this.dst.push('\\t');
          break;
        case '\n':
          this.dst.push('\\n');
          break;
        case '\f':
          this.dst.push('\\f');
          break;
        case '\r':
          this.dst.push('\\r');
          break;
        case '"':
          this.dst.push('\\"');
          break;
        case '\\':
          this.dst.push('\\\\');
          break;
        default: {
          const code = /** @type {number} */ (ch.codePointAt(0));
          if (code <= 0x1f || code === 0x7f) {
            this.dst.push(`\\u${code.toString(16).toUpperCase().padStart(4, '0')}`);
          } else {
            this.dst.push(ch);
          }
        }
      }
    }
    this.dst.push('"');
  }

  /**
   * Write the header of a table or array of tables.
   * @param {State} state - The state the table is opened in.
   * @returns {void}
   */
  emitTableHeader(state) {
    if (state.kind === 'end') {
      return;
    }
    const arrayOfTables = state.kind === 'array';

    // An array of tables cannot omit the headers of its ancestors.
    let p = state;
    if (state.kind === 'array' && state.first.value) {
      p = state.parent;
    }
    while (p.kind === 'table') {
      const parent = p.parent;
      const first = p.first;
      p = parent;
      if (!first.value) {
        break;
      }
      if (parent.kind === 'array' && parent.parent.kind === 'table') {
        this.emitTableHeader(parent);
        break;
      }
    }

    if (state.kind === 'table') {
      if (!state.first.value) {
        // A table that is not the first in the document starts on its own line.
        this.dst.push('\n');
      }
    } else if (!state.first.value) {
      // An array item that is not the first starts on its own line.
      this.dst.push('\n');
    } else if (state.parent.kind === 'table' && !state.parent.first.value) {
      this.dst.push('\n');
    }

    this.dst.push('[');
    if (arrayOfTables) {
      this.dst.push('[');
    }
    this.emitKeyPart(state);
    if (arrayOfTables) {
      this.dst.push(']');
    }
    this.dst.push(']\n');
  }

  /**
   * Write the key parts of a table header, from the outside in.
   * @param {State} state - The state to write the key parts of.
   * @returns {boolean} Whether the key was the first part.
   */
  emitKeyPart(state) {
    if (state.kind === 'array') {
      return this.emitKeyPart(state.parent);
    }
    if (state.kind === 'end') {
      return true;
    }
    state.tableEmitted.value = true;
    const first = this.emitKeyPart(state.parent);
    if (!first) {
      this.dst.push('.');
    }
    this.escapeKey(state.key);
    return false;
  }
}

/**
 * Serialize a value as a TOML document.
 * @param {unknown} value - The value to serialize.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {string} The TOML text.
 * @throws {SerError} When the value cannot be serialized.
 */
export function serializeDocument(value, schema) {
  const dst = [];
  const ser = new Serializer(dst, { kind: 'end' });
  serializeValue(value, schema, ser);
  return dst.join('');
}

/**
 * Serialize a value with a serializer.
 * @param {unknown} value - The value to serialize.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @param {Serializer} ser - The serializer to write with.
 * @returns {void}
 * @throws {SerError} When the value cannot be serialized.
 */
function serializeValue(value, schema, ser) {
  switch (schema.type) {
    case 'bool':
      checkType(value, schema);
      ser.display(value ? 'true' : 'false', 'Started');
      return;
    case 'string':
      checkType(value, schema);
      ser.serializeStr(value);
      return;
    case 'f32':
    case 'f64':
      checkType(value, schema);
      ser.serializeFloat(value, schema.type === 'f32');
      return;
    case 'option':
      if (value === null || value === undefined) {
        throw new SerError('unsupported None value');
      }
      serializeValue(value, schema.inner, ser);
      return;
    case 'vec':
      serializeSeq(value, schema, ser);
      return;
    case 'map':
      serializeMap(value, schema, ser);
      return;
    case 'struct':
      serializeStruct(value, schema, ser);
      return;
    default:
      serializeInteger(value, schema, ser);
  }
}

/**
 * Serialize an integer with a serializer.
 * @param {unknown} value - The value to serialize.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @param {Serializer} ser - The serializer to write with.
 * @returns {void}
 * @throws {SerError} When the value is not an integer of the schema's type.
 */
function serializeInteger(value, schema, ser) {
  const num = checkInteger(value, schema);
  ser.display(displayInt(num), 'Started');
}

/**
 * Serialize a sequence with a serializer.
 * @param {unknown} value - The value to serialize.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @param {Serializer} ser - The serializer to write with.
 * @returns {void}
 * @throws {SerError} When a value cannot be serialized.
 */
function serializeSeq(value, schema, ser) {
  if (!Array.isArray(value)) {
    throw new SerError(`invalid type: ${describeValue(value)}, expected a sequence`);
  }
  const first = { value: true };
  const type = { value: null };
  const state = { kind: 'array', parent: ser.state, first, type, len: value.length };
  const inner = new Serializer(ser.dst, state);
  for (const item of value) {
    serializeValue(item, schema.inner, inner);
    first.value = false;
  }
  endSeq(ser, first, type);
}

/**
 * Finish a sequence.
 * @param {Serializer} ser - The serializer the sequence was started in.
 * @param {{value: boolean}} first - Whether an element was written.
 * @param {{value: string | null}} type - The kind of array that was written.
 * @returns {void}
 */
function endSeq(ser, first, type) {
  if (type.value === 'StartedAsATable') {
    return;
  }
  if (type.value === 'Started') {
    ser.dst.push(']');
  } else {
    ser.emitKey('Started');
    ser.dst.push('[]');
  }
  if (ser.state.kind === 'table') {
    ser.dst.push('\n');
  }
}

/**
 * Serialize a map with a serializer.
 * @param {unknown} value - The value to serialize.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @param {Serializer} ser - The serializer to write with.
 * @returns {void}
 * @throws {SerError} When a value cannot be serialized.
 */
function serializeMap(value, schema, ser) {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    throw new SerError(`invalid type: ${describeValue(value)}, expected a map`);
  }
  const first = { value: true };
  const tableEmitted = { value: false };
  for (const key of sortedKeys(value)) {
    const state = {
      kind: 'table',
      key,
      parent: ser.state,
      first,
      tableEmitted,
    };
    try {
      serializeValue(value[key], schema.inner, new Serializer(ser.dst, state));
      first.value = false;
    } catch (error) {
      if (error instanceof SerError && error.message === 'unsupported None value') {
        continue;
      }
      throw error;
    }
  }
  if (first.value) {
    ser.emitTableHeader(ser.state);
  }
}

/**
 * Serialize a struct with a serializer.
 * @param {unknown} value - The value to serialize.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @param {Serializer} ser - The serializer to write with.
 * @returns {void}
 * @throws {SerError} When a value cannot be serialized.
 */
function serializeStruct(value, schema, ser) {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    throw new SerError(`invalid type: ${describeValue(value)}, expected struct ${schema.name}`);
  }
  const first = { value: true };
  const tableEmitted = { value: false };
  for (const key of Object.keys(schema.fields)) {
    const state = {
      kind: 'table',
      key,
      parent: ser.state,
      first,
      tableEmitted,
    };
    try {
      serializeValue(value[key], schema.fields[key], new Serializer(ser.dst, state));
      first.value = false;
    } catch (error) {
      if (error instanceof SerError && error.message === 'unsupported None value') {
        continue;
      }
      throw error;
    }
  }
  if (first.value) {
    ser.emitTableHeader(ser.state);
  }
}

/**
 * Check that a value has the type a schema describes.
 * @param {unknown} value - The value to check.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {void}
 * @throws {SerError} When the value has another type.
 */
function checkType(value, schema) {
  if (schema.type === 'bool') {
    if (typeof value !== 'boolean') {
      throw new SerError(`invalid type: ${describeValue(value)}, expected a boolean`);
    }
    return;
  }
  if (schema.type === 'string') {
    if (typeof value !== 'string') {
      throw new SerError(`invalid type: ${describeValue(value)}, expected a string`);
    }
    return;
  }
  if (typeof value !== 'number') {
    throw new SerError(`invalid type: ${describeValue(value)}, expected ${schema.type}`);
  }
}

/**
 * Check that a value is an integer of a schema's type.
 * @param {unknown} value - The value to check.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {bigint} The integer.
 * @throws {SerError} When the value is not an integer of the schema's type.
 */
function checkInteger(value, schema) {
  const [min, max] = SCALAR_RANGES[schema.type];
  let num;
  if (typeof value === 'number' && Number.isInteger(value)) {
    num = BigInt(value);
  } else if (typeof value === 'bigint') {
    num = value;
  } else {
    throw new SerError(`invalid type: ${describeValue(value)}, expected ${schema.type}`);
  }
  if (num < min || num > max) {
    throw new SerError(`invalid value: integer \`${displayInt(num)}\`, expected ${schema.type}`);
  }
  return num;
}

/**
 * Describe a value the way serde does in an invalid type error.
 * @param {unknown} value - The value to describe.
 * @returns {string} The description.
 */
function describeValue(value) {
  if (value === null || value === undefined) return 'unit value';
  if (typeof value === 'boolean') return `boolean \`${value}\``;
  if (typeof value === 'number' || typeof value === 'bigint') {
    return Number.isInteger(Number(value)) ? `integer \`${displayInt(value)}\`` : 'floating point value';
  }
  if (typeof value === 'string') return `string ${JSON.stringify(value)}`;
  if (Array.isArray(value)) return 'sequence';
  return 'map';
}

/**
 * Sort the keys of an object in UTF-8 byte order.
 * @param {Object} value - The object.
 * @returns {string[]} The sorted keys.
 */
function sortedKeys(value) {
  return Object.keys(value).sort(compareUtf8);
}
