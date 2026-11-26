import { integerFromValue } from '../schema.js';

/** The failure a format module reports, carrying the text its Rust crate reports. */
export class FormatError extends Error {
  constructor(message) {
    super(message);
    this.name = 'FormatError';
  }
}

function mismatch(schema, value) {
  return new FormatError(`a ${schema.name ?? schema.kind} value is required, got ${typeof value}`);
}

/** Read a boolean out of a configuration value. */
export function readBool(schema, value) {
  if (typeof value !== 'boolean') {
    throw mismatch(schema, value);
  }
  return value;
}

/** Read a string out of a configuration value. */
export function readString(schema, value) {
  if (typeof value !== 'string') {
    throw mismatch(schema, value);
  }
  return value;
}

/** Read an integer of the schema's type, as a BigInt. */
export function readInteger(schema, value) {
  const integer = integerFromValue(schema, value);
  if (integer === null) {
    throw new FormatError(`a ${schema.name} value is required, got ${String(value)}`);
  }
  return integer;
}

/** Read a float, rounded to the schema's precision. */
export function readFloat(schema, value) {
  if (typeof value !== 'number') {
    if (typeof value === 'bigint') {
      return schema.bits === 32 ? Math.fround(Number(value)) : Number(value);
    }
    throw mismatch(schema, value);
  }
  return schema.bits === 32 ? Math.fround(value) : value;
}

/** Whether an optional value is present, and the value it holds. */
export function readOption(schema, value) {
  if (value === null || value === undefined) {
    return { present: false, value: null };
  }
  return { present: true, value };
}

/** Read the elements of a sequence. */
export function readSequence(schema, value) {
  if (!Array.isArray(value)) {
    throw mismatch(schema, value);
  }
  return value;
}

function compareCodePoints(left, right) {
  const leftPoints = [...left].map((char) => char.codePointAt(0));
  const rightPoints = [...right].map((char) => char.codePointAt(0));
  for (let index = 0; index < Math.min(leftPoints.length, rightPoints.length); index += 1) {
    if (leftPoints[index] !== rightPoints[index]) {
      return leftPoints[index] - rightPoints[index];
    }
  }
  return leftPoints.length - rightPoints.length;
}

/** The entries of a map, ordered by their keys in UTF-8 byte order. */
export function readMap(schema, value) {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    throw mismatch(schema, value);
  }
  return Object.entries(value).sort((left, right) => compareCodePoints(left[0], right[0]));
}

/** The fields of a struct, in the order the schema declares them. */
export function readStruct(schema, value) {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    throw mismatch(schema, value);
  }
  return schema.fields.map(([field, fieldSchema]) => {
    if (!Object.hasOwn(value, field) && fieldSchema.kind !== 'option') {
      throw new FormatError(`the field \`${field}\` is missing`);
    }
    return [field, fieldSchema, value[field]];
  });
}
