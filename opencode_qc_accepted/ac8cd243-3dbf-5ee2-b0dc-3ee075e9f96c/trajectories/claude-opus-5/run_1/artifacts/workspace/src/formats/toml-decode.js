import { integerToValue } from '../schema.js';

import { rustDebugString } from '../rustpath.js';

const I64_MIN = -(2n ** 63n);
const U64_MAX = 2n ** 64n - 1n;

/** How serde names the type a schema expects. */
export function expecting(schema) {
  switch (schema.kind) {
    case 'bool':
      return 'a boolean';
    case 'string':
      return 'a string';
    case 'integer':
    case 'float':
      return schema.name;
    case 'option':
      return 'option';
    case 'vec':
      return 'a sequence';
    case 'map':
      return 'a map';
    case 'struct':
      return `struct ${schema.name}`;
    default:
      return 'a value';
  }
}

/** How serde prints a float inside an error message. */
export function withDecimalPoint(value) {
  const text = Number.isNaN(value)
    ? 'NaN'
    : Number.isFinite(value)
      ? decimalText(value)
      : value > 0
        ? 'inf'
        : '-inf';
  return text.includes('.') ? text : `${text}.0`;
}

function decimalText(value) {
  const exponential = value.toExponential();
  const match = /^(-?)(\d)(?:\.(\d+))?e([+-]\d+)$/.exec(exponential);
  const sign = match[1];
  const digits = match[2] + (match[3] ?? '');
  const pointPosition = Number(match[4]) + 1;
  if (pointPosition <= 0) {
    return `${sign}0.${'0'.repeat(-pointPosition)}${digits}`;
  }
  if (pointPosition >= digits.length) {
    return sign + digits + '0'.repeat(pointPosition - digits.length);
  }
  return `${sign}${digits.slice(0, pointPosition)}.${digits.slice(pointPosition)}`;
}

/** How serde names the value it was handed. */
function unexpected(node) {
  if (node.kind === 'table') {
    return 'map';
  }
  if (node.kind === 'array') {
    return 'sequence';
  }
  switch (node.type) {
    case 'boolean':
      return `boolean \`${node.value}\``;
    case 'integer':
      return `integer \`${node.value}\``;
    case 'float':
      return `floating point \`${withDecimalPoint(node.value)}\``;
    case 'string':
      return `string ${rustDebugString(node.value)}`;
    default:
      return `datetime \`${node.text}\``;
  }
}

/**
 * Check a TOML tree against a schema and return the configuration value.
 *
 * `dialect` reports failures the way the crate behind the entry point does.
 */
export function decodeTomlValue(node, schema, dialect, keys = []) {
  const invalidType = () =>
    dialect.decodeError(
      `invalid type: ${unexpected(node)}, expected ${expecting(schema)}`,
      node.span,
      keys,
      node,
    );
  switch (schema.kind) {
    case 'bool':
      if (node.kind !== 'scalar' || node.type !== 'boolean') {
        throw invalidType();
      }
      return node.value;
    case 'string':
      if (node.kind !== 'scalar' || node.type !== 'string') {
        throw invalidType();
      }
      return node.value;
    case 'integer':
      return decodeInteger(node, schema, dialect, keys, invalidType);
    case 'float':
      if (node.kind === 'scalar' && node.type === 'integer') {
        return narrowFloat(Number(node.value), schema);
      }
      if (node.kind !== 'scalar' || node.type !== 'float') {
        throw invalidType();
      }
      return narrowFloat(node.value, schema);
    case 'option':
      return decodeTomlValue(node, schema.inner, dialect, keys);
    case 'vec': {
      if (node.kind !== 'array') {
        throw invalidType();
      }
      return node.items.map((item) => decodeTomlValue(item, schema.inner, dialect, keys));
    }
    case 'map': {
      if (node.kind !== 'table') {
        throw invalidType();
      }
      const value = {};
      for (const [key, entry] of node.entries) {
        value[key] = decodeTomlValue(entry.value, schema.inner, dialect, [...keys, key]);
      }
      return value;
    }
    case 'struct': {
      if (node.kind !== 'table') {
        throw invalidType();
      }
      // serde visits the fields of the document in order and only then looks
      // for the fields that are missing.
      const fields = new Map(schema.fields);
      const decoded = new Map();
      for (const [key, entry] of node.entries) {
        const fieldSchema = fields.get(key);
        if (fieldSchema === undefined) {
          continue;
        }
        decoded.set(key, decodeTomlValue(entry.value, fieldSchema, dialect, [...keys, key]));
      }
      const value = {};
      for (const [field, fieldSchema] of schema.fields) {
        if (decoded.has(field)) {
          value[field] = decoded.get(field);
          continue;
        }
        if (fieldSchema.kind === 'option') {
          value[field] = null;
          continue;
        }
        throw dialect.decodeError(
          `missing field \`${field}\``,
          { start: node.span.start, end: node.span.start },
          keys,
        );
      }
      return value;
    }
    default:
      throw invalidType();
  }
}

function narrowFloat(value, schema) {
  return schema.bits === 32 ? Math.fround(value) : value;
}

function decodeInteger(node, schema, dialect, keys, invalidType) {
  if (node.kind !== 'scalar' || node.type !== 'integer') {
    throw invalidType();
  }
  const value = node.value;
  if (value < I64_MIN || value > U64_MAX) {
    throw dialect.decodeError(
      `invalid type: integer \`${value}\` as i128, expected ${expecting(schema)}`,
      node.span,
      keys,
      node,
    );
  }
  if (value < schema.min || value > schema.max) {
    throw dialect.decodeError(
      `invalid value: integer \`${value}\`, expected ${expecting(schema)}`,
      node.span,
      keys,
      node,
    );
  }
  return integerToValue(value);
}
