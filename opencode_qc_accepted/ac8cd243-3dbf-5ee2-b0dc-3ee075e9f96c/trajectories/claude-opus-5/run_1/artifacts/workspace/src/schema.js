const INTEGER_RANGES = {
  i8: [-128n, 127n],
  i16: [-32768n, 32767n],
  i32: [-2147483648n, 2147483647n],
  i64: [-(2n ** 63n), 2n ** 63n - 1n],
  isize: [-(2n ** 63n), 2n ** 63n - 1n],
  u8: [0n, 255n],
  u16: [0n, 65535n],
  u32: [0n, 4294967295n],
  u64: [0n, 2n ** 64n - 1n],
  usize: [0n, 2n ** 64n - 1n],
};

/** The description of a configuration type, standing in for a Rust type. */
export class Schema {
  constructor(kind, details) {
    this.kind = kind;
    Object.assign(this, details);
    Object.freeze(this);
  }
}

function integer(name) {
  const [min, max] = INTEGER_RANGES[name];
  return new Schema('integer', { name, min, max, signed: min < 0n });
}

function needSchema(schema) {
  if (!(schema instanceof Schema)) {
    throw new TypeError('a confy schema built with `t` is required');
  }
  return schema;
}

/**
 * The schema builders, standing in for Rust types: scalars, `t.option`,
 * `t.vec`, `t.map` (a `BTreeMap<String, _>`) and `t.struct`.
 */
export const t = {
  bool: () => new Schema('bool', {}),
  string: () => new Schema('string', {}),
  i8: () => integer('i8'),
  i16: () => integer('i16'),
  i32: () => integer('i32'),
  i64: () => integer('i64'),
  isize: () => integer('isize'),
  u8: () => integer('u8'),
  u16: () => integer('u16'),
  u32: () => integer('u32'),
  u64: () => integer('u64'),
  usize: () => integer('usize'),
  f32: () => new Schema('float', { name: 'f32', bits: 32 }),
  f64: () => new Schema('float', { name: 'f64', bits: 64 }),
  option: (inner) => new Schema('option', { inner: needSchema(inner) }),
  vec: (inner) => new Schema('vec', { inner: needSchema(inner) }),
  map: (inner) => new Schema('map', { inner: needSchema(inner) }),
  struct: (name, fields) => {
    if (typeof name !== 'string') {
      throw new TypeError('a struct schema needs a name');
    }
    if (fields === null || typeof fields !== 'object') {
      throw new TypeError('a struct schema needs its fields');
    }
    const entries = Object.entries(fields).map(([field, schema]) => [field, needSchema(schema)]);
    return new Schema('struct', { name, fields: entries });
  },
};

/** Check that a schema was passed to a load or store call. */
export function requireSchema(schema) {
  return needSchema(schema);
}

/** The value used when no configuration file exists yet. */
export function defaultValue(schema) {
  switch (schema.kind) {
    case 'bool':
      return false;
    case 'string':
      return '';
    case 'integer':
    case 'float':
      return 0;
    case 'option':
      return null;
    case 'vec':
      return [];
    case 'map':
      return {};
    case 'struct': {
      const value = {};
      for (const [field, fieldSchema] of schema.fields) {
        value[field] = defaultValue(fieldSchema);
      }
      return value;
    }
    default:
      throw new TypeError(`unknown schema kind ${schema.kind}`);
  }
}

/** Turn a decoded integer into a Number when it is safe, a BigInt otherwise. */
export function integerToValue(value) {
  const number = Number(value);
  return Number.isSafeInteger(number) ? number : BigInt(value);
}

/**
 * Check a value against an integer schema and return it as a BigInt, or `null`
 * when the value is not an integer of that type.
 */
export function integerFromValue(schema, value) {
  let big;
  if (typeof value === 'bigint') {
    big = value;
  } else if (typeof value === 'number' && Number.isInteger(value)) {
    big = BigInt(value);
  } else {
    return null;
  }
  return big >= schema.min && big <= schema.max ? big : null;
}
