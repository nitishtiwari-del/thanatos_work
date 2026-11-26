/**
 * The schema builders standing in for Rust's serde types.
 * @module schema
 */

/** @type {symbol} Brand marking a schema object. */
const SCHEMA = Symbol('confy.schema');

/**
 * Check that a value is a schema.
 * @param {unknown} value - The value to check.
 * @param {string} what - Name of the argument, for the error message.
 * @returns {Schema} The schema.
 */
function expectSchema(value, what) {
  if (typeof value !== 'object' || value === null || !(SCHEMA in value)) {
    throw new TypeError(`expected a schema built with t, got ${describe(value)} (argument '${what}')`);
  }
  return /** @type {Schema} */ (value);
}

/**
 * Describe a value for a TypeError message.
 * @param {unknown} value - The value to describe.
 * @returns {string} A short description.
 */
function describe(value) {
  if (value === undefined) return 'undefined';
  if (value === null) return 'null';
  if (typeof value === 'object') return Array.isArray(value) ? 'an array' : 'an object';
  return `a ${typeof value}`;
}

/**
 * @typedef {Object} Schema
 * @property {string} type The kind of type this schema describes.
 * @property {Schema} [inner] The inner type of options, vectors and maps.
 * @property {string} [name] The struct name.
 * @property {{[field: string]: Schema}} [fields] The struct fields, in order.
 */

/**
 * The schema builders standing in for Rust's serde types.
 *
 * Each call returns a schema describing one Rust type; pass the schema to the
 * load and store functions of any entry point.
 * @readonly
 */
export const t = Object.freeze({
  /**
   * Build a schema for Rust's `bool`.
   * @returns {Schema} The schema.
   */
  bool: () => make('bool'),

  /**
   * Build a schema for Rust's `String`.
   * @returns {Schema} The schema.
   */
  string: () => make('string'),

  /**
   * Build a schema for Rust's `i8`.
   * @returns {Schema} The schema.
   */
  i8: () => make('i8'),

  /**
   * Build a schema for Rust's `i16`.
   * @returns {Schema} The schema.
   */
  i16: () => make('i16'),

  /**
   * Build a schema for Rust's `i32`.
   * @returns {Schema} The schema.
   */
  i32: () => make('i32'),

  /**
   * Build a schema for Rust's `i64`.
   * @returns {Schema} The schema.
   */
  i64: () => make('i64'),

  /**
   * Build a schema for Rust's `isize`.
   * @returns {Schema} The schema.
   */
  isize: () => make('isize'),

  /**
   * Build a schema for Rust's `u8`.
   * @returns {Schema} The schema.
   */
  u8: () => make('u8'),

  /**
   * Build a schema for Rust's `u16`.
   * @returns {Schema} The schema.
   */
  u16: () => make('u16'),

  /**
   * Build a schema for Rust's `u32`.
   * @returns {Schema} The schema.
   */
  u32: () => make('u32'),

  /**
   * Build a schema for Rust's `u64`.
   * @returns {Schema} The schema.
   */
  u64: () => make('u64'),

  /**
   * Build a schema for Rust's `usize`.
   * @returns {Schema} The schema.
   */
  usize: () => make('usize'),

  /**
   * Build a schema for Rust's `f32`.
   * @returns {Schema} The schema.
   */
  f32: () => make('f32'),

  /**
   * Build a schema for Rust's `f64`.
   * @returns {Schema} The schema.
   */
  f64: () => make('f64'),

  /**
   * Build a schema for Rust's `Option<T>`.
   * @param {Schema} inner - The schema of `T`.
   * @returns {Schema} The schema.
   */
  option: (inner) => make('option', expectSchema(inner, 'inner')),

  /**
   * Build a schema for Rust's `Vec<T>`.
   * @param {Schema} inner - The schema of `T`.
   * @returns {Schema} The schema.
   */
  vec: (inner) => make('vec', expectSchema(inner, 'inner')),

  /**
   * Build a schema for a `BTreeMap<String, T>`.
   * @param {Schema} inner - The schema of `T`.
   * @returns {Schema} The schema.
   */
  map: (inner) => make('map', expectSchema(inner, 'inner')),

  /**
   * Build a schema for a struct with the given fields, in the order they are
   * given.
   * @param {string} name - The struct name.
   * @param {{[field: string]: Schema}} fields - The field schemas.
   * @returns {Schema} The schema.
   */
  struct: (name, fields) => {
    if (typeof name !== 'string') {
      throw new TypeError(`struct name must be a string, got ${describe(name)}`);
    }
    if (typeof fields !== 'object' || fields === null || Array.isArray(fields)) {
      throw new TypeError(`struct fields must be an object, got ${describe(fields)}`);
    }
    const copy = {};
    for (const key of Object.keys(fields)) {
      copy[key] = expectSchema(fields[key], `field '${key}'`);
    }
    return make('struct', undefined, { name, fields: copy });
  },
});

/**
 * Build a schema object.
 * @param {string} type - The schema type.
 * @param {Schema} [inner] - The inner schema, if any.
 * @param {{name: string, fields: {[field: string]: Schema}}} [struct] - The struct parts.
 * @returns {Schema} The schema.
 */
function make(type, inner, struct) {
  const schema = { [SCHEMA]: true, type };
  if (inner !== undefined) schema.inner = inner;
  if (struct !== undefined) {
    schema.name = struct.name;
    schema.fields = struct.fields;
  }
  return Object.freeze(schema);
}

/**
 * Check that a value is a schema and return it.
 * @param {unknown} value - The value to check.
 * @returns {Schema} The schema.
 */
export function requireSchema(value) {
  return expectSchema(value, 'schema');
}

/**
 * The default value of a schema, used when no configuration file exists.
 * @param {Schema} schema - The schema to build a default value for.
 * @returns {unknown} The default value.
 */
export function defaultValue(schema) {
  switch (schema.type) {
    case 'bool':
      return false;
    case 'string':
      return '';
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
      return 0;
    case 'f32':
    case 'f64':
      return 0;
    case 'option':
      return null;
    case 'vec':
      return [];
    case 'map':
      return {};
    case 'struct': {
      const out = {};
      for (const field of Object.keys(schema.fields)) {
        out[field] = defaultValue(schema.fields[field]);
      }
      return out;
    }
    default:
      throw new TypeError(`unknown schema type ${schema.type}`);
  }
}
