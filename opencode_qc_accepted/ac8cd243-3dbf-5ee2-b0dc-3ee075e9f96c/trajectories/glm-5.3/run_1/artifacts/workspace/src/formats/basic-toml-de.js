/**
 * The deserializer of the `basic-toml` crate, a port of its `de.rs`.
 *
 * The document is split into tables that a map visitor then walks, driven by
 * the schema, so failures carry the same key context and location as the
 * crate's.
 * @module basic-toml-de
 */

import { TokenError, Tokenizer, describe } from './basic-toml-tokens.js';
import { SCALAR_RANGES, compareUtf8, debugStr, roundToF32 } from '../rust.js';

/**
 * A span of a key.
 * @typedef {{spanStart: number, spanEnd: number, text: string}} KeyPart
 */

/**
 * A parsed value.
 * @typedef {Object} Value
 * @property {string} e The kind of value: `integer`, `float`, `boolean`,
 *                      `string`, `array`, `inline table` or `dotted table`.
 * @property {bigint} [integer] The integer value.
 * @property {number} [float] The float value.
 * @property {boolean} [boolean] The boolean value.
 * @property {string} [string] The string value.
 * @property {Array.<[KeyPart, Value]>} [entries] The table entries.
 * @property {Array.<Value>} [items] The array items.
 * @property {number} start The byte offset the value starts at.
 * @property {number} end The byte offset the value ends at.
 */

/**
 * A table of the document.
 * @typedef {Object} Table
 * @property {number} at The byte offset of the table header.
 * @property {KeyPart[]} header The header parts.
 * @property {Array.<[KeyPart, Value]> | null} entries The key-value pairs.
 * @property {boolean} array Whether the table is part of an array of tables.
 */

/**
 * A schema that accepts any value, standing in for serde's `IgnoredAny`.
 * @type {import('../schema.js').Schema}
 */
const IGNORED = Object.freeze({ type: 'ignored' });

/**
 * The error of a document that does not decode, mirroring the crate's
 * `de::Error`.
 */
export class DeError extends Error {
  /**
   * Create a decoding error.
   * @param {string} message - The `Display` text of the failure.
   * @param {number | null} [at] - The byte offset of the failure, if known.
   */
  constructor(message, at = null) {
    super(message);
    this.at = at;
    /** @type {string[]} The keys the failure is nested under. */
    this.keys = [];
    /** @type {number | null} The zero-based line of the failure. */
    this.line = null;
    /** @type {number} The zero-based column of the failure. */
    this.col = 0;
  }

  /**
   * Fill in the offset of the failure when it has none.
   * @param {() => number | null} at - The provider of the offset.
   * @returns {void}
   */
  fixOffset(at) {
    if (this.at === null) {
      this.at = at();
    }
  }

  /**
   * Fill in the line and column of the failure.
   * @param {(at: number) => [number, number]} toLinecol - The location of an offset.
   * @returns {void}
   */
  fixLinecol(toLinecol) {
    if (this.at !== null) {
      const [line, col] = toLinecol(this.at);
      this.line = line;
      this.col = col;
    }
  }

  /**
   * Note the key a failure happened under.
   * @param {string} key - The key.
   * @returns {void}
   */
  addKeyContext(key) {
    this.keys.unshift(key);
  }

  /**
   * The `Display` text of the failure.
   * @returns {string} The message with its key context and location.
   */
  display() {
    let text = this.message;
    if (this.keys.length > 0) {
      text += ` for key \`${this.keys.join('.')}\``;
    }
    if (this.line !== null) {
      text += ` at line ${this.line + 1} column ${this.col + 1}`;
    }
    return text;
  }
}

/**
 * Decode a TOML document into a value checked against a schema.
 * @param {string} text - The document to decode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The decoded value.
 * @throws {DeError} When the document does not decode.
 */
export function parseDocument(text, schema) {
  const de = new Deserializer(text);
  const tables = de.tables();
  const tableIndices = buildTableIndices(tables);
  const tablePindices = buildTablePindices(tables);
  try {
    return new TableSource(de, tables, tableIndices, tablePindices, {
      depth: 0,
      cur: 0,
      curParent: 0,
      max: tables.length,
      array: false,
      entries: [],
      root: true,
    }).deserialize(schema);
  } catch (error) {
    if (!(error instanceof DeError)) {
      throw error;
    }
    error.fixOffset(() => (tables.length > 0 ? tables[tables.length - 1].at : null));
    error.fixLinecol((at) => de.toLinecol(at));
    throw error;
  }
}

/**
 * Build an index of the tables by their full header.
 * @param {Table[]} tables - The tables of the document.
 * @returns {Map<string, number[]>} The index.
 */
function buildTableIndices(tables) {
  const map = new Map();
  for (let i = 0; i < tables.length; i++) {
    const key = headerKey(tables[i].header, tables[i].header.length);
    if (!map.has(key)) {
      map.set(key, []);
    }
    map.get(key).push(i);
  }
  return map;
}

/**
 * Build an index of the tables by every prefix of their header.
 * @param {Table[]} tables - The tables of the document.
 * @returns {Map<string, number[]>} The index.
 */
function buildTablePindices(tables) {
  const map = new Map();
  for (let i = 0; i < tables.length; i++) {
    const header = tables[i].header;
    for (let len = 0; len <= header.length; len++) {
      const key = headerKey(header, len);
      if (!map.has(key)) {
        map.set(key, []);
      }
      map.get(key).push(i);
    }
  }
  return map;
}

/**
 * The index key of a header prefix.
 * @param {KeyPart[]} header - The header.
 * @param {number} length - The number of parts to use.
 * @returns {string} The key.
 */
function headerKey(header, length) {
  return JSON.stringify(header.slice(0, length).map((part) => part.text));
}

/**
 * The source of the tables of a document, playing the role of the crate's
 * `MapVisitor`.
 */
class TableSource {
  /**
   * Create a table source.
   * @param {Deserializer} de - The deserializer of the document.
   * @param {Table[]} tables - The tables of the document.
   * @param {Map<string, number[]>} tableIndices - The index by header.
   * @param {Map<string, number[]>} tablePindices - The index by header prefix.
   * @param {{depth: number, cur: number, curParent: number, max: number,
   *          array: boolean, entries: Array.<[KeyPart, Value]>, root?: boolean}} state
   *        The state of the visitor.
   */
  constructor(de, tables, tableIndices, tablePindices, state) {
    this.de = de;
    this.tables = tables;
    this.tableIndices = tableIndices;
    this.tablePindices = tablePindices;
    this.depth = state.depth;
    this.cur = state.cur;
    this.curParent = state.curParent;
    this.max = state.max;
    this.array = state.array;
    this.entries = state.entries;
    this.root = state.root === true;
    this.entryIndex = 0;
    /** @type {Value | null} */
    this.nextValue = null;
    /** @type {string | null} */
    this.lastKey = null;
    /** @type {Set<string>} */
    this.keys = new Set();
  }

  /**
   * The next key of the source.
   * @returns {string | null} The key, or null at the end.
   * @throws {DeError} When a key repeats or a table is redefined.
   */
  nextKey() {
    if (this.curParent === this.max || this.cur === this.max) {
      return null;
    }
    for (;;) {
      if (this.entryIndex < this.entries.length) {
        const [keyPart, value] = this.entries[this.entryIndex++];
        if (this.keys.has(keyPart.text)) {
          throw new DeError(`duplicate key: \`${keyPart.text}\``, keyPart.spanStart);
        }
        this.keys.add(keyPart.text);
        this.nextValue = value;
        this.lastKey = keyPart.text;
        return keyPart.text;
      }

      const prefix = headerKey(this.tables[this.curParent].header, this.depth);
      const entries = this.tablePindices.get(prefix);
      let pos = null;
      if (entries !== undefined) {
        const start = lowerBound(entries, this.cur);
        if (start !== entries.length && entries[start] >= this.cur) {
          for (let i = start; i < entries.length && entries[i] < this.max; i++) {
            if (this.tables[entries[i]].entries !== null) {
              pos = entries[i];
              break;
            }
          }
        }
      }
      if (pos === null) {
        return null;
      }
      this.cur = pos;

      if (this.curParent !== pos) {
        if (headersEqual(this.tables[this.curParent].header, this.tables[pos].header)) {
          throw new DeError(
            `redefinition of table \`${this.tables[pos].header.map((k) => k.text).join('.')}\``,
            this.tables[pos].at,
          );
        }
        const parentLen = this.tables[this.curParent].header.length;
        const curLen = this.tables[pos].header.length;
        if (curLen < parentLen) {
          this.curParent = pos;
        }
      }

      const table = this.tables[pos];
      if (this.depth !== table.header.length) {
        const keyPart = table.header[this.depth];
        if (this.keys.has(keyPart.text)) {
          throw new DeError(`duplicate key: \`${keyPart.text}\``, keyPart.spanStart);
        }
        this.keys.add(keyPart.text);
        this.lastKey = keyPart.text;
        return keyPart.text;
      }
      if (table.array) {
        throw new DeError('table redefined as array', table.at);
      }
      this.entries = /** @type {Array.<[KeyPart, Value]>} */ (table.entries);
      table.entries = null;
      this.entryIndex = 0;
    }
  }

  /**
   * Deserialize the value of the key that was just returned.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {DeError} When the value does not match the schema.
   */
  nextValueSeed(schema) {
    if (this.nextValue !== null) {
      const value = this.nextValue;
      this.nextValue = null;
      try {
        return new ValueSource(value).deserialize(schema);
      } catch (error) {
        if (error instanceof DeError && this.lastKey !== null) {
          error.addKeyContext(this.lastKey);
        }
        throw error;
      }
    }

    const array =
      this.tables[this.cur].array && this.depth === this.tables[this.cur].header.length - 1;
    this.cur += 1;
    const source = new TableSource(this.de, this.tables, this.tableIndices, this.tablePindices, {
      depth: this.depth + (array ? 0 : 1),
      cur: 0,
      curParent: this.cur - 1,
      max: this.max,
      array,
      entries: [],
    });
    try {
      return source.deserialize(schema);
    } catch (error) {
      if (error instanceof DeError) {
        error.addKeyContext(this.tables[this.cur - 1].header[this.depth].text);
      }
      throw error;
    }
  }

  /**
   * The next element of an array of tables.
   * @param {import('../schema.js').Schema} schema - The schema of the element.
   * @returns {{ended: boolean, value?: unknown}} The element, or the end.
   * @throws {DeError} When the element does not match the schema.
   */
  nextElementSeed(schema) {
    if (this.curParent === this.max) {
      return { ended: true };
    }
    const header = headerKey(
      this.tables[this.curParent].header,
      this.tables[this.curParent].header.length,
    );
    const startIdx = this.curParent + 1;
    const entries = this.tableIndices.get(header);
    let next = this.max;
    if (entries !== undefined) {
      const start = lowerBound(entries, startIdx);
      if (start !== entries.length && entries[start] >= startIdx) {
        for (let i = start; i < entries.length && entries[i] < this.max; i++) {
          if (this.tables[entries[i]].array) {
            next = entries[i];
            break;
          }
        }
      }
    }
    const source = new TableSource(this.de, this.tables, this.tableIndices, this.tablePindices, {
      depth: this.depth + 1,
      cur: 0,
      curParent: this.curParent,
      max: next,
      array: false,
      entries: /** @type {Array.<[KeyPart, Value]>} */ (this.tables[this.curParent].entries),
    });
    this.tables[this.curParent].entries = null;
    const value = source.deserialize(schema);
    this.curParent = next;
    return { ended: false, value };
  }

  /**
   * Deserialize the source against a schema, playing the role of serde's
   * `deserialize_any`.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {DeError} When the value does not match the schema.
   */
  deserialize(schema) {
    if (this.array) {
      return this.deserializeSeq(schema);
    }
    switch (schema.type) {
      case 'struct':
        return this.visitStruct(schema);
      case 'map':
        return this.visitMap(schema);
      case 'option':
        if (this.root) {
          throw new DeError('invalid type: map, expected option');
        }
        return this.deserialize(schema.inner);
      case 'ignored':
        return this.visitIgnored();
      case 'vec':
        throw new DeError('invalid type: map, expected a sequence');
      default:
        throw new DeError(`invalid type: map, expected ${expectingOf(schema)}`);
    }
  }

  /**
   * Deserialize the source as a sequence of tables.
   * @param {import('../schema.js').Schema} schema - The schema of the elements.
   * @returns {unknown} The decoded value.
   * @throws {DeError} When the elements do not match the schema.
   */
  deserializeSeq(schema) {
    if (schema.type === 'vec') {
      const out = [];
      for (;;) {
        const element = this.nextElementSeed(schema.inner);
        if (element.ended) {
          break;
        }
        out.push(element.value);
      }
      return out;
    }
    if (schema.type === 'option') {
      return this.deserialize(schema.inner);
    }
    if (schema.type === 'struct') {
      // A struct from a sequence assigns its fields by position.
      const names = Object.keys(schema.fields);
      const result = {};
      let index = 0;
      for (const name of names) {
        const element = this.nextElementSeed(schema.fields[name]);
        if (element.ended) {
          throw new DeError(
            `invalid length ${index}, expected struct ${schema.name} with ${
              names.length === 1 ? '1 element' : `${names.length} elements`
            }`,
          );
        }
        result[name] = element.value;
        index += 1;
      }
      return result;
    }
    if (schema.type === 'ignored') {
      for (;;) {
        if (this.nextElementSeed(IGNORED).ended) {
          return null;
        }
      }
    }
    throw new DeError(`invalid type: sequence, expected ${expectingOf(schema)}`);
  }

  /**
   * Deserialize the source as a struct.
   * @param {import('../schema.js').Schema} schema - The schema of the struct.
   * @returns {Object} The struct.
   * @throws {DeError} When a field is missing or has the wrong type.
   */
  visitStruct(schema) {
    /** @type {Map<string, unknown>} */
    const values = new Map();
    for (;;) {
      const key = this.nextKey();
      if (key === null) {
        break;
      }
      if (Object.prototype.hasOwnProperty.call(schema.fields, key)) {
        values.set(key, this.nextValueSeed(schema.fields[key]));
      } else {
        this.nextValueSeed(IGNORED);
      }
    }
    const result = {};
    for (const name of Object.keys(schema.fields)) {
      if (values.has(name)) {
        result[name] = values.get(name);
      } else if (schema.fields[name].type === 'option') {
        result[name] = null;
      } else {
        throw new DeError(`missing field \`${name}\``);
      }
    }
    return result;
  }

  /**
   * Deserialize the source as a map.
   * @param {import('../schema.js').Schema} schema - The schema of the map.
   * @returns {Object} The map.
   * @throws {DeError} When a value has the wrong type.
   */
  visitMap(schema) {
    const entries = [];
    for (;;) {
      const key = this.nextKey();
      if (key === null) {
        break;
      }
      entries.push([key, this.nextValueSeed(schema.inner)]);
    }
    // A BTreeMap iterates its keys in order.
    entries.sort((a, b) => compareUtf8(a[0], b[0]));
    const result = {};
    for (const [key, value] of entries) {
      result[key] = value;
    }
    return result;
  }

  /**
   * Consume the source without checking it against a schema.
   * @returns {null} Nothing.
   * @throws {DeError} When the source itself is malformed.
   */
  visitIgnored() {
    for (;;) {
      const key = this.nextKey();
      if (key === null) {
        return null;
      }
      this.nextValueSeed(IGNORED);
    }
  }
}

/**
 * The source of one parsed value, playing the role of the crate's
 * `ValueDeserializer`.
 */
class ValueSource {
  /**
   * Create a value source.
   * @param {Value} value - The parsed value.
   */
  constructor(value) {
    this.value = value;
    this.entries =
      value.e === 'inline table' || value.e === 'dotted table'
        ? /** @type {Array.<[KeyPart, Value]>} */ (value.entries)
        : [];
    this.entryIndex = 0;
    /** @type {Value | null} */
    this.nextValue = null;
    /** @type {Set<string>} */
    this.keys = new Set();
  }

  /**
   * The next key of an inline or dotted table.
   * @returns {string | null} The key, or null at the end.
   * @throws {DeError} When a key repeats.
   */
  nextKey() {
    if (this.entryIndex >= this.entries.length) {
      return null;
    }
    const [keyPart, value] = this.entries[this.entryIndex++];
    if (this.keys.has(keyPart.text)) {
      throw new DeError(`duplicate key: \`${keyPart.text}\``, keyPart.spanStart);
    }
    this.keys.add(keyPart.text);
    this.nextValue = value;
    return keyPart.text;
  }

  /**
   * Deserialize the value of the key that was just returned.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {DeError} When the value does not match the schema.
   */
  nextValueSeed(schema) {
    const value = /** @type {Value} */ (this.nextValue);
    this.nextValue = null;
    return new ValueSource(value).deserialize(schema);
  }

  /**
   * Deserialize the value against a schema.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {DeError} When the value does not match the schema.
   */
  deserialize(schema) {
    if (this.value.e === 'array') {
      // A sequence hands failures to the schema without attributing them to
      // the sequence itself; the elements' own sources set their offsets.
      return this.deserializeArray(schema);
    }
    try {
      return this.deserializeInner(schema);
    } catch (error) {
      if (error instanceof DeError) {
        error.fixOffset(() => this.value.start);
      }
      throw error;
    }
  }

  /**
   * Deserialize a sequence against a schema.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {DeError} When the value does not match the schema.
   */
  deserializeArray(schema) {
    switch (schema.type) {
      case 'vec': {
        const out = [];
        for (const item of this.value.items) {
          out.push(new ValueSource(item).deserialize(schema.inner));
        }
        return out;
      }
      case 'struct':
        return this.visitStructFromSeq(schema);
      case 'option':
        return this.deserializeArray(schema.inner);
      case 'ignored':
        for (const item of this.value.items) {
          new ValueSource(item).deserialize(schema);
        }
        return null;
      default:
        throw invalidType(this.value, expectingOf(schema));
    }
  }

  /**
   * Deserialize the value against a schema, without the error location.
   * @param {import('../schema.js').Schema} schema - The schema of the value.
   * @returns {unknown} The decoded value.
   * @throws {DeError} When the value does not match the schema.
   */
  deserializeInner(schema) {
    const value = this.value;
    switch (schema.type) {
      case 'bool':
        if (value.e === 'boolean') {
          return value.boolean;
        }
        throw invalidType(value, 'a boolean');
      case 'string':
        if (value.e === 'string') {
          return value.string;
        }
        throw invalidType(value, 'a string');
      case 'f32':
      case 'f64': {
        if (value.e === 'float') {
          return schema.type === 'f32' ? roundToF32(value.float) : value.float;
        }
        if (value.e === 'integer') {
          const asFloat = Number(value.integer);
          return schema.type === 'f32' ? roundToF32(asFloat) : asFloat;
        }
        throw invalidType(value, schema.type);
      }
      case 'option':
        return new ValueSource(value).deserializeInner(schema.inner);
      case 'vec':
        throw invalidType(value, 'a sequence');
      case 'map':
        if (value.e === 'inline table' || value.e === 'dotted table') {
          return this.visitMap(schema);
        }
        throw invalidType(value, 'a map');
      case 'struct':
        if (value.e === 'inline table' || value.e === 'dotted table') {
          return this.visitStruct(schema);
        }
        throw invalidType(value, `struct ${schema.name}`);
      case 'ignored':
        this.visitIgnoredValue(value);
        return null;
      default:
        return this.visitInteger(value, schema);
    }
  }

  /**
   * Deserialize an integer against a schema, following serde's visitors.
   * @param {Value} value - The value to deserialize.
   * @param {import('../schema.js').Schema} schema - The schema of the integer.
   * @returns {number | bigint} The integer.
   * @throws {DeError} When the value is not an integer of the schema's type.
   */
  visitInteger(value, schema) {
    if (value.e !== 'integer') {
      throw invalidType(value, schema.type);
    }
    const num = /** @type {bigint} */ (value.integer);
    const [min, max] = SCALAR_RANGES[schema.type];
    if (num < min || num > max) {
      throw new DeError(`invalid value: integer \`${num}\`, expected ${schema.type}`);
    }
    if (Number.isSafeInteger(Number(num))) {
      return Number(num);
    }
    return num;
  }

  /**
   * Consume a value without checking it against a schema, still walking the
   * entries of tables for their duplicate keys.
   * @param {Value} value - The value to consume.
   * @returns {void}
   * @throws {DeError} When a key repeats.
   */
  visitIgnoredValue(value) {
    if (value.e === 'array') {
      for (const item of value.items) {
        this.visitIgnoredValue(item);
      }
      return;
    }
    if (value.e === 'inline table' || value.e === 'dotted table') {
      for (;;) {
        const key = this.nextKey();
        if (key === null) {
          break;
        }
        const next = /** @type {Value} */ (this.nextValue);
        this.nextValue = null;
        new ValueSource(next).visitIgnoredValue(next);
      }
    }
  }

  /**
   * Deserialize the value as a struct.
   * @param {import('../schema.js').Schema} schema - The schema of the struct.
   * @returns {Object} The struct.
   * @throws {DeError} When a field is missing or has the wrong type.
   */
  visitStruct(schema) {
    /** @type {Map<string, unknown>} */
    const values = new Map();
    for (;;) {
      const key = this.nextKey();
      if (key === null) {
        break;
      }
      if (Object.prototype.hasOwnProperty.call(schema.fields, key)) {
        values.set(key, this.nextValueSeed(schema.fields[key]));
      } else {
        this.nextValueSeed(IGNORED);
      }
    }
    const result = {};
    for (const name of Object.keys(schema.fields)) {
      if (values.has(name)) {
        result[name] = values.get(name);
      } else if (schema.fields[name].type === 'option') {
        result[name] = null;
      } else {
        throw new DeError(`missing field \`${name}\``);
      }
    }
    return result;
  }

  /**
   * Deserialize the value as a map.
   * @param {import('../schema.js').Schema} schema - The schema of the map.
   * @returns {Object} The map.
   * @throws {DeError} When a value has the wrong type.
   */
  visitMap(schema) {
    const entries = [];
    for (;;) {
      const key = this.nextKey();
      if (key === null) {
        break;
      }
      entries.push([key, this.nextValueSeed(schema.inner)]);
    }
    entries.sort((a, b) => compareUtf8(a[0], b[0]));
    const result = {};
    for (const [key, value] of entries) {
      result[key] = value;
    }
    return result;
  }

  /**
   * Deserialize the value as a struct from a sequence, assigning the fields
   * by position.
   * @param {import('../schema.js').Schema} schema - The schema of the struct.
   * @returns {Object} The struct.
   * @throws {DeError} When the sequence is too short or a value has the wrong
   * type.
   */
  visitStructFromSeq(schema) {
    const names = Object.keys(schema.fields);
    const result = {};
    let count = 0;
    for (const name of names) {
      const item = this.value.items[count];
      if (item === undefined) {
        throw new DeError(
          `invalid length ${count}, expected struct ${schema.name} with ${
            names.length === 1 ? '1 element' : `${names.length} elements`
          }`,
        );
      }
      result[name] = new ValueSource(item).deserialize(schema.fields[name]);
      count += 1;
    }
    if (this.value.items.length > count) {
      throw new DeError(
        `invalid length ${this.value.items.length}, expected fewer elements in array`,
      );
    }
    return result;
  }
}

/**
 * The deserializer of a document, playing the role of the crate's
 * `Deserializer`.
 */
class Deserializer {
  /**
   * Create a deserializer.
   * @param {string} input - The document.
   */
  constructor(input) {
    this.input = input;
    this.tokens = new Tokenizer(input);
  }

  /**
   * Split the document into its tables.
   * @returns {Table[]} The tables.
   * @throws {DeError} When the document is malformed.
   */
  tables() {
    /** @type {Table[]} */
    const tables = [];
    /** @type {Table} */
    let curTable = { at: 0, header: [], entries: null, array: false };
    for (;;) {
      const line = this.line();
      if (line === null) {
        break;
      }
      if (line.kind === 'table') {
        if (curTable.header.length > 0 || curTable.entries !== null) {
          tables.push(curTable);
        }
        curTable = { at: line.at, header: [], entries: [], array: line.array };
        for (;;) {
          let part;
          try {
            part = line.header.next();
          } catch (error) {
            throw this.tokenError(error);
          }
          if (part === null) {
            break;
          }
          curTable.header.push(part);
        }
      } else {
        if (curTable.entries === null) {
          curTable.entries = [];
        }
        this.addDottedKey(line.key, line.value, curTable.entries);
      }
    }
    if (curTable.header.length > 0 || curTable.entries !== null) {
      tables.push(curTable);
    }
    return tables;
  }

  /**
   * Read the next line of the document.
   * @returns {{kind: 'table', at: number, header: Header, array: boolean} |
   *           {kind: 'keyValue', key: KeyPart[], value: Value} | null} The line.
   * @throws {DeError} When the document is malformed.
   */
  line() {
    for (;;) {
      this.tokens.eatWhitespace();
      if (this.eatComment()) {
        continue;
      }
      if (this.eat('Newline')) {
        continue;
      }
      break;
    }
    const peeked = this.peek();
    if (peeked === null) {
      return null;
    }
    if (peeked.kind === 'LeftBracket') {
      return this.tableHeader();
    }
    return this.keyValue();
  }

  /**
   * Read a table header line.
   * @returns {{kind: 'table', at: number, header: Header, array: boolean}} The line.
   * @throws {DeError} When the header is malformed.
   */
  tableHeader() {
    const start = this.tokens.current();
    this.expect('LeftBracket');
    const array = this.eat('LeftBracket');
    const header = new Header(this.tokens.pos, array, this.input);
    this.tokens.skipToNewline();
    return { kind: 'table', at: start, header, array };
  }

  /**
   * Read a key-value line.
   * @returns {{kind: 'keyValue', key: KeyPart[], value: Value}} The line.
   * @throws {DeError} When the line is malformed.
   */
  keyValue() {
    const key = this.dottedKey();
    this.tokens.eatWhitespace();
    this.expect('Equals');
    this.tokens.eatWhitespace();
    const value = this.value();
    this.tokens.eatWhitespace();
    if (!this.eatComment()) {
      this.eatNewlineOrEof();
    }
    return { kind: 'keyValue', key, value };
  }

  /**
   * Read a value.
   * @returns {Value} The value.
   * @throws {DeError} When the value is malformed.
   */
  value() {
    const at = this.tokens.current();
    const token = this.next();
    if (token === null) {
      throw this.eof();
    }
    const { span, kind } = token;
    if (kind === 'String') {
      return {
        e: 'string',
        string: /** @type {string} */ (token.val),
        start: span.start,
        end: span.end,
      };
    }
    if (kind === 'Keylike') {
      const key = /** @type {string} */ (token.text);
      if (key === 'true') {
        return { e: 'boolean', boolean: true, start: span.start, end: span.end };
      }
      if (key === 'false') {
        return { e: 'boolean', boolean: false, start: span.start, end: span.end };
      }
      return this.parseKeylike(at, span, key);
    }
    if (kind === 'Plus') {
      return this.numberLeadingPlus(span);
    }
    if (kind === 'LeftBrace') {
      const table = this.inlineTable();
      return { e: 'inline table', entries: table.entries, start: span.start, end: table.end };
    }
    if (kind === 'LeftBracket') {
      const array = this.array();
      return { e: 'array', items: array.items, start: span.start, end: array.end };
    }
    throw this.error(at, `expected a value, found ${describe(kind)}`);
  }

  /**
   * Read a keylike token as a value.
   * @param {number} at - The offset the value starts at.
   * @param {{start: number, end: number}} span - The span of the token.
   * @param {string} key - The text of the token.
   * @returns {Value} The value.
   * @throws {DeError} When the token is not a value.
   */
  parseKeylike(at, span, key) {
    if (key === 'inf' || key === 'nan') {
      return this.number(span, key, span.start);
    }
    const first = key[0];
    if (first === '-' || (first >= '0' && first <= '9')) {
      return this.number(span, key, span.start);
    }
    throw this.error(at, 'invalid TOML value, did you mean to use a quoted string?');
  }

  /**
   * Read a number.
   * @param {{start: number, end: number}} span - The span of the number.
   * @param {string} s - The text of the number.
   * @param {number} textStart - The byte offset of the text.
   * @returns {Value} The value.
   * @throws {DeError} When the number is invalid.
   */
  number(span, s, textStart) {
    const integer = (num) =>
      /** @type {Value} */ ({ e: 'integer', integer: num, start: span.start, end: span.end });
    const float = (num) =>
      /** @type {Value} */ ({ e: 'float', float: num, start: span.start, end: span.end });
    if (s.startsWith('0x')) {
      return integer(this.integer(s.slice(2), 16, textStart + 2));
    }
    if (s.startsWith('0o')) {
      return integer(this.integer(s.slice(2), 8, textStart + 2));
    }
    if (s.startsWith('0b')) {
      return integer(this.integer(s.slice(2), 2, textStart + 2));
    }
    if (s.includes('e') || s.includes('E')) {
      return float(this.float(s, null, textStart, 0));
    }
    if (this.eat('Period')) {
      const at = this.tokens.current();
      const next = this.next();
      if (next !== null && next.kind === 'Keylike') {
        // A split float takes the span of its fraction.
        const floatSpan = next.span;
        const value = this.float(
          s,
          /** @type {string} */ (next.text),
          textStart,
          next.span.start,
        );
        return {
          e: 'float',
          float: value,
          start: floatSpan.start,
          end: floatSpan.end,
        };
      }
      throw this.error(at, 'invalid number');
    }
    if (s === 'inf') {
      return float(Number.POSITIVE_INFINITY);
    }
    if (s === '-inf') {
      return float(Number.NEGATIVE_INFINITY);
    }
    if (s === 'nan') {
      return float(Number.NaN);
    }
    if (s === '-nan') {
      return float(Number.NaN);
    }
    return integer(this.integer(s, 10, textStart));
  }

  /**
   * Read a number with a leading plus.
   * @param {{start: number, end: number}} span - The span of the plus.
   * @returns {Value} The value.
   * @throws {DeError} When the number is invalid.
   */
  numberLeadingPlus(span) {
    const startToken = this.tokens.current();
    const next = this.next();
    if (next !== null && next.kind === 'Keylike') {
      return this.number(
        { start: span.start, end: next.span.end },
        /** @type {string} */ (next.text),
        next.span.start,
      );
    }
    throw this.error(startToken, 'invalid number');
  }

  /**
   * Parse an integer in a radix.
   * @param {string} s - The digits.
   * @param {number} radix - The radix.
   * @param {number} start - The byte offset of the digits.
   * @returns {bigint} The integer.
   * @throws {DeError} When the integer is invalid.
   */
  integer(s, radix, start) {
    const allowSign = radix === 10;
    const allowLeadingZeros = radix !== 10;
    const parsed = this.parseInteger(s, allowSign, allowLeadingZeros, radix, start);
    if (parsed.suffix !== '') {
      throw this.error(start, 'invalid number');
    }
    const num = parseI64(parsed.prefix, radix);
    if (num === null) {
      throw this.error(start, 'invalid number');
    }
    return num;
  }

  /**
   * Split an integer into its digits and the rest of the token.
   * @param {string} s - The digits to parse.
   * @param {boolean} allowSign - Whether a sign may lead.
   * @param {boolean} allowLeadingZeros - Whether leading zeros are allowed.
   * @param {number} radix - The radix.
   * @param {number} start - The byte offset of the digits.
   * @returns {{prefix: string, suffix: string, end: number}} The digits, the
   * rest and the offset the rest starts at.
   * @throws {DeError} When the integer is invalid.
   */
  parseInteger(s, allowSign, allowLeadingZeros, radix, start) {
    let first = true;
    let firstZero = false;
    let underscore = false;
    let end = s.length;
    for (let i = 0; i < s.length; i++) {
      const c = s[i];
      const at = i + start;
      if (i === 0 && (c === '+' || c === '-') && allowSign) {
        continue;
      }
      if (c === '0' && first) {
        firstZero = true;
      } else if (isDigitOfRadix(c, radix)) {
        if (!first && firstZero && !allowLeadingZeros) {
          throw this.error(at, 'invalid number');
        }
        underscore = false;
      } else if (c === '_' && first) {
        throw this.error(at, 'invalid number');
      } else if (c === '_' && !underscore) {
        underscore = true;
      } else {
        end = i;
        break;
      }
      first = false;
    }
    if (first || underscore) {
      throw this.error(start, 'invalid number');
    }
    return { prefix: s.slice(0, end), suffix: s.slice(end), end: start + end };
  }

  /**
   * Parse a float from its parts.
   * @param {string} s - The integral part.
   * @param {string | null} afterDecimal - The fraction, if the number was split.
   * @param {number} start - The byte offset of the integral part.
   * @param {number} afterStart - The byte offset of the fraction.
   * @returns {number} The float.
   * @throws {DeError} When the float is invalid.
   */
  float(s, afterDecimal, start, afterStart) {
    const integral = this.parseInteger(s, true, false, 10, start);
    let suffix = integral.suffix;
    let fraction = null;
    if (afterDecimal !== null) {
      if (suffix !== '') {
        throw this.error(start, 'invalid number');
      }
      const parsed = this.parseInteger(afterDecimal, false, true, 10, afterStart);
      fraction = parsed.prefix;
      suffix = parsed.suffix;
    }
    let exponent = null;
    if (suffix.startsWith('e') || suffix.startsWith('E')) {
      let parsed;
      if (suffix.length === 1) {
        this.eat('Plus');
        const next = this.next();
        if (next === null || next.kind !== 'Keylike') {
          throw this.error(start, 'invalid number');
        }
        parsed = this.parseInteger(
          /** @type {string} */ (next.text),
          false,
          true,
          10,
          next.span.start,
        );
      } else {
        parsed = this.parseInteger(suffix.slice(1), true, true, 10, integral.end + 1);
      }
      if (parsed.suffix !== '') {
        throw this.error(start, 'invalid number');
      }
      exponent = parsed.prefix;
    } else if (suffix !== '') {
      throw this.error(start, 'invalid number');
    }
    let number = integral.prefix.replace(/^\+/, '').replaceAll('_', '');
    if (fraction !== null) {
      number += '.' + fraction.replaceAll('_', '');
    }
    if (exponent !== null) {
      number += 'E' + exponent.replaceAll('_', '');
    }
    const parsed = Number(number);
    if (number === '' || Number.isNaN(parsed) || !Number.isFinite(parsed)) {
      throw this.error(start, 'invalid number');
    }
    return parsed;
  }

  /**
   * Read an inline table.
   * @returns {{entries: Array.<[KeyPart, Value]>, end: number}} The table.
   * @throws {DeError} When the table is malformed.
   */
  inlineTable() {
    /** @type {Array.<[KeyPart, Value]>} */
    const entries = [];
    this.tokens.eatWhitespace();
    let closed = this.eatSpanned('RightBrace');
    if (closed !== null) {
      return { entries, end: closed.end };
    }
    for (;;) {
      const key = this.dottedKey();
      this.tokens.eatWhitespace();
      this.expect('Equals');
      this.tokens.eatWhitespace();
      const value = this.value();
      this.addDottedKey(key, value, entries);
      this.tokens.eatWhitespace();
      closed = this.eatSpanned('RightBrace');
      if (closed !== null) {
        return { entries, end: closed.end };
      }
      this.expect('Comma');
      this.tokens.eatWhitespace();
    }
  }

  /**
   * Read an array.
   * @returns {{items: Value[], end: number}} The array.
   * @throws {DeError} When the array is malformed.
   */
  array() {
    /** @type {Value[]} */
    const items = [];
    const intermediate = () => {
      for (;;) {
        this.tokens.eatWhitespace();
        if (!this.eat('Newline') && !this.eatComment()) {
          break;
        }
      }
    };
    for (;;) {
      intermediate();
      const closed = this.eatSpanned('RightBracket');
      if (closed !== null) {
        return { items, end: closed.end };
      }
      items.push(this.value());
      intermediate();
      if (!this.eat('Comma')) {
        break;
      }
    }
    intermediate();
    const span = this.expectSpanned('RightBracket');
    return { items, end: span.end };
  }

  /**
   * Read a table key.
   * @returns {KeyPart} The key.
   * @throws {DeError} When the token is not a key.
   */
  tableKey() {
    try {
      const key = this.tokens.tableKey();
      return { spanStart: key.span.start, spanEnd: key.span.end, text: key.val };
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Read a dotted key.
   * @returns {KeyPart[]} The key parts.
   * @throws {DeError} When the key is malformed.
   */
  dottedKey() {
    const result = [this.tableKey()];
    this.tokens.eatWhitespace();
    while (this.eat('Period')) {
      this.tokens.eatWhitespace();
      result.push(this.tableKey());
      this.tokens.eatWhitespace();
    }
    return result;
  }

  /**
   * Store a value under a dotted key.
   * @param {KeyPart[]} keyParts - The parts of the key.
   * @param {Value} value - The value.
   * @param {Array.<[KeyPart, Value]>} entries - The entries to store in.
   * @returns {void}
   * @throws {DeError} When a part names a non-table value.
   */
  addDottedKey(keyParts, value, entries) {
    const key = keyParts[0];
    const rest = keyParts.slice(1);
    if (rest.length === 0) {
      entries.push([key, value]);
      return;
    }
    for (const [existingKey, existing] of entries) {
      if (existingKey.text === key.text) {
        if (existing.e === 'dotted table') {
          this.addDottedKey(rest, value, /** @type {Value} */ (existing).entries);
          return;
        }
        throw this.error(existing.start, 'dotted key attempted to extend non-table type');
      }
    }
    /** @type {Value} */
    const tableValue = { e: 'dotted table', entries: [], start: value.start, end: value.end };
    entries.push([key, tableValue]);
    this.addDottedKey(rest, value, tableValue.entries);
  }

  /**
   * Skip a comment.
   * @returns {boolean} Whether a comment was skipped.
   * @throws {DeError} When the comment is not followed by a newline.
   */
  eatComment() {
    try {
      return this.tokens.eatComment();
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Consume a newline or the end of the input.
   * @returns {void}
   * @throws {DeError} When another token follows.
   */
  eatNewlineOrEof() {
    try {
      this.tokens.eatNewlineOrEof();
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Consume the next token when it matches.
   * @param {string} expected - The kind of the token to eat.
   * @returns {boolean} Whether the token was eaten.
   * @throws {DeError} When the input is malformed.
   */
  eat(expected) {
    try {
      return this.tokens.eat(expected);
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Consume the next token when it matches, returning its span.
   * @param {string} expected - The kind of the token to eat.
   * @returns {{start: number, end: number} | null} The span of the token.
   * @throws {DeError} When the input is malformed.
   */
  eatSpanned(expected) {
    try {
      return this.tokens.eatSpanned(expected);
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Consume the next token, requiring it to match.
   * @param {string} expected - The kind of the token to expect.
   * @returns {void}
   * @throws {DeError} When the next token differs.
   */
  expect(expected) {
    try {
      this.tokens.expect(expected);
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Consume the next token, requiring it to match, and return its span.
   * @param {string} expected - The kind of the token to expect.
   * @returns {{start: number, end: number}} The span of the token.
   * @throws {DeError} When the next token differs.
   */
  expectSpanned(expected) {
    try {
      return this.tokens.expectSpanned(expected);
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Consume the next token.
   * @returns {import('./basic-toml-tokens.js').Token | null} The token.
   * @throws {DeError} When the input is malformed.
   */
  next() {
    try {
      return this.tokens.next();
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * Peek the next token.
   * @returns {import('./basic-toml-tokens.js').Token | null} The token.
   * @throws {DeError} When the input is malformed.
   */
  peek() {
    try {
      return this.tokens.peek();
    } catch (error) {
      throw this.tokenError(error);
    }
  }

  /**
   * The error for the end of the input.
   * @returns {DeError} The error.
   */
  eof() {
    return this.error(this.input.length, 'unexpected eof encountered');
  }

  /**
   * Convert a tokenizer error into a decoding error.
   * @param {unknown} error - The error to convert.
   * @returns {DeError} The decoding error.
   */
  tokenError(error) {
    if (error instanceof TokenError) {
      return this.error(error.at, error.message);
    }
    throw error;
  }

  /**
   * Build a decoding error at an offset.
   * @param {number} at - The byte offset of the failure.
   * @param {string} message - The `Display` text of the failure.
   * @returns {DeError} The error, with its location filled in.
   */
  error(at, message) {
    const error = new DeError(message, at);
    error.fixLinecol((offset) => this.toLinecol(offset));
    return error;
  }

  /**
   * Convert a byte offset into a line and column.
   * @param {number} offset - The byte offset.
   * @returns {[number, number]} The zero-based line and column.
   */
  toLinecol(offset) {
    let cur = 0;
    const lines = this.input.split('\n');
    const count = this.input.endsWith('\n') ? lines.length - 1 : lines.length;
    for (let i = 0; i < count; i++) {
      if (cur + lines[i].length + 1 > offset) {
        return [i, offset - cur];
      }
      cur += lines[i].length + 1;
    }
    return [count, 0];
  }
}

/**
 * The header of a table, read from the tokens of its line.
 */
class Header {
  /**
   * Create a header reader.
   * @param {number} pos - The position the header starts at.
   * @param {boolean} array - Whether the table is part of an array of tables.
   * @param {string} input - The document.
   */
  constructor(pos, array, input) {
    this.tokens = new Tokenizer(input);
    this.tokens.pos = pos;
    this.array = array;
    this.first = true;
    this.done = false;
  }

  /**
   * Read the next part of the header.
   * @returns {KeyPart | null} The part, or null at the end of the header.
   * @throws {TokenError} When the header is malformed.
   */
  next() {
    if (this.done) {
      return null;
    }
    this.tokens.eatWhitespace();
    if (this.first || this.tokens.eat('Period')) {
      this.first = false;
      this.tokens.eatWhitespace();
      const key = this.tokens.tableKey();
      return { spanStart: key.span.start, spanEnd: key.span.end, text: key.val };
    }
    this.tokens.expect('RightBracket');
    if (this.array) {
      this.tokens.expect('RightBracket');
    }
    this.tokens.eatWhitespace();
    if (!this.tokens.eatComment()) {
      this.tokens.eatNewlineOrEof();
    }
    this.done = true;
    return null;
  }
}

/**
 * Parse an integer string in a radix, as an `i64`.
 * @param {string} text - The digits, possibly with a sign and underscores.
 * @param {number} radix - The radix.
 * @returns {bigint | null} The integer, or null when it does not fit an `i64`.
 */
function parseI64(text, radix) {
  const cleaned = text.replaceAll('_', '').replace(/^\+/, '');
  if (cleaned === '' || cleaned === '-') {
    return null;
  }
  let negative = false;
  let digits = cleaned;
  if (digits.startsWith('-')) {
    negative = true;
    digits = digits.slice(1);
  }
  let value = 0n;
  for (const ch of digits) {
    const digit = digitValue(ch);
    if (digit < 0 || digit >= radix) {
      return null;
    }
    value = value * BigInt(radix) + BigInt(digit);
  }
  const signed = negative ? -value : value;
  if (signed < -(2n ** 63n) || signed > 2n ** 63n - 1n) {
    return null;
  }
  return signed;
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
 * Whether a character is a digit of a radix.
 * @param {string} ch - The character.
 * @param {number} radix - The radix.
 * @returns {boolean} True for a digit.
 */
function isDigitOfRadix(ch, radix) {
  const value = digitValue(ch);
  return value >= 0 && value < radix;
}

/**
 * Compare the headers of two tables.
 * @param {KeyPart[]} a - First header.
 * @param {KeyPart[]} b - Second header.
 * @returns {boolean} True when the headers are equal.
 */
function headersEqual(a, b) {
  if (a.length !== b.length) {
    return false;
  }
  for (let i = 0; i < a.length; i++) {
    if (a[i].text !== b[i].text) {
      return false;
    }
  }
  return true;
}

/**
 * The first index at or after a value in a sorted list.
 * @param {number[]} entries - The sorted list.
 * @param {number} value - The value to find.
 * @returns {number} The index.
 */
function lowerBound(entries, value) {
  let lo = 0;
  let hi = entries.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (entries[mid] < value) {
      lo = mid + 1;
    } else {
      hi = mid;
    }
  }
  return lo;
}

/**
 * The `expected` text of a schema, as serde reports it.
 * @param {import('../schema.js').Schema} schema - The schema.
 * @returns {string} The text.
 */
function expectingOf(schema) {
  switch (schema.type) {
    case 'bool':
      return 'a boolean';
    case 'string':
      return 'a string';
    case 'option':
      return 'option';
    case 'vec':
      return 'a sequence';
    case 'map':
      return 'a map';
    case 'struct':
      return `struct ${schema.name}`;
    default:
      return schema.type;
  }
}

/**
 * Build an invalid type error for a parsed value.
 * @param {Value} value - The value.
 * @param {string} expected - What was expected.
 * @returns {DeError} The error.
 */
function invalidType(value, expected) {
  return new DeError(`invalid type: ${typeName(value)}, expected ${expected}`);
}

/**
 * The type name of a parsed value, as serde reports it.
 * @param {Value} value - The value.
 * @returns {string} The name.
 */
function typeName(value) {
  switch (value.e) {
    case 'integer':
      return `integer \`${value.integer}\``;
    case 'float':
      return `floating point \`${displayFloat(value.float)}\``;
    case 'boolean':
      return `boolean \`${value.boolean}\``;
    case 'string':
      return `string ${debugStr(value.string)}`;
    case 'array':
      return 'sequence';
    default:
      return 'map';
  }
}

/**
 * Format a float the way serde's `Unexpected::Float` does.
 * @param {number} value - The float.
 * @returns {string} The text.
 */
function displayFloat(value) {
  if (Number.isNaN(value)) {
    return 'NaN';
  }
  if (value === Number.POSITIVE_INFINITY) {
    return 'inf';
  }
  if (value === Number.NEGATIVE_INFINITY) {
    return '-inf';
  }
  const text = String(value);
  return text.includes('.') || text.includes('e') ? text : text + '.0';
}
