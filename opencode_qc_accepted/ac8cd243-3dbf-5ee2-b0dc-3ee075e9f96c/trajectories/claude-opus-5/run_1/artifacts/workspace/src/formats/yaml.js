import { integerToValue } from '../schema.js';

import {
  FormatError,
  readBool,
  readFloat,
  readInteger,
  readMap,
  readOption,
  readSequence,
  readString,
  readStruct,
} from './encode.js';
import { ryuFloat } from './numbers.js';
import { expecting, withDecimalPoint } from './toml-decode.js';
import { rustDebugString } from '../rustpath.js';
import { YamlEmitter } from './yaml-emit.js';
import { parseYamlStream, YamlRecursionError, YamlSyntaxError } from './yaml-parse.js';

const I64_MIN = -(2n ** 63n);
const I64_MAX = 2n ** 63n - 1n;
const U64_MAX = 2n ** 64n - 1n;
const U128_MAX = 2n ** 128n - 1n;
const I128_MIN = -(2n ** 127n);

// ---- scalar resolution, the way serde_yaml reads plain scalars ----------

function parseNull(text) {
  return text === '' || text === 'null' || text === 'Null' || text === 'NULL' || text === '~';
}

function parseBool(text) {
  if (text === 'true' || text === 'True' || text === 'TRUE') {
    return true;
  }
  if (text === 'false' || text === 'False' || text === 'FALSE') {
    return false;
  }
  return undefined;
}

function digitsButNotNumber(text) {
  const body = text.replace(/^[-+]/, '');
  return body.length > 1 && body.startsWith('0') && /^[0-9]+$/.test(body.slice(1));
}

function parseRadix(text) {
  const unpositive = text.startsWith('+') ? text.slice(1) : text;
  const radices = [
    ['0x', 16, /^[0-9A-Fa-f]+$/],
    ['0o', 8, /^[0-7]+$/],
    ['0b', 2, /^[01]+$/],
  ];
  for (const [prefix, radix, pattern] of radices) {
    if (unpositive.startsWith(prefix)) {
      const rest = unpositive.slice(prefix.length);
      if (pattern.test(rest)) {
        return BigInt(`${prefix === '0x' ? '0x' : prefix === '0o' ? '0o' : '0b'}${rest}`) * 1n;
      }
      return undefined;
    }
    if (text.startsWith(`-${prefix}`)) {
      const rest = text.slice(prefix.length + 1);
      if (pattern.test(rest)) {
        return -BigInt(`${prefix}${rest}`);
      }
      return undefined;
    }
  }
  return undefined;
}

/** The integer a plain scalar stands for, or `undefined`. */
function parseInt(text) {
  const radix = parseRadix(text);
  if (radix !== undefined) {
    return radix;
  }
  if (digitsButNotNumber(text)) {
    return undefined;
  }
  const unpositive = text.startsWith('+') ? text.slice(1) : text;
  if (/^-?[0-9]+$/.test(unpositive) && !unpositive.startsWith('-+')) {
    return BigInt(unpositive);
  }
  return undefined;
}

/** The float a plain scalar stands for, or `undefined`. */
function parseFloat(text) {
  const unpositive = text.startsWith('+') ? text.slice(1) : text;
  if (unpositive.startsWith('+') || unpositive.startsWith('-') === false) {
    // fall through to the checks below
  }
  if (['.inf', '.Inf', '.INF'].includes(unpositive)) {
    return Infinity;
  }
  if (['-.inf', '-.Inf', '-.INF'].includes(text)) {
    return -Infinity;
  }
  if (['.nan', '.NaN', '.NAN'].includes(text)) {
    return NaN;
  }
  if (!/^[-+]?(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][-+]?[0-9]+)?$/.test(unpositive)) {
    return undefined;
  }
  const value = Number(unpositive);
  return Number.isFinite(value) ? value : undefined;
}

// ---- writing ------------------------------------------------------------

function inferStringStyle(value) {
  if (value.includes('\n')) {
    return 'literal';
  }
  if (parseNull(value) || parseBool(value) !== undefined || parseInt(value) !== undefined) {
    return 'single';
  }
  if (!digitsButNotNumber(value) && parseFloat(value) !== undefined) {
    return 'single';
  }
  return digitsButNotNumber(value) ? 'single' : 'any';
}

function scalarNode(value, style) {
  return { type: 'scalar', value, style };
}

function floatScalar(value, bits) {
  if (Number.isNaN(value)) {
    return scalarNode('.nan', 'plain');
  }
  if (!Number.isFinite(value)) {
    return scalarNode(value > 0 ? '.inf' : '-.inf', 'plain');
  }
  return scalarNode(ryuFloat(value, bits), 'plain');
}

function buildNode(schema, value) {
  switch (schema.kind) {
    case 'bool':
      return scalarNode(readBool(schema, value) ? 'true' : 'false', 'plain');
    case 'string': {
      const text = readString(schema, value);
      return scalarNode(text, inferStringStyle(text));
    }
    case 'integer':
      return scalarNode(readInteger(schema, value).toString(), 'plain');
    case 'float':
      return floatScalar(readFloat(schema, value), schema.bits);
    case 'option': {
      const option = readOption(schema, value);
      return option.present ? buildNode(schema.inner, option.value) : scalarNode('null', 'plain');
    }
    case 'vec':
      return {
        type: 'sequence',
        items: readSequence(schema, value).map((item) => buildNode(schema.inner, item)),
      };
    case 'map':
      return {
        type: 'mapping',
        entries: readMap(schema, value).map(([key, entry]) => [
          scalarNode(key, inferStringStyle(key)),
          buildNode(schema.inner, entry),
        ]),
      };
    default:
      return {
        type: 'mapping',
        entries: readStruct(schema, value).map(([field, fieldSchema, fieldValue]) => [
          scalarNode(field, inferStringStyle(field)),
          buildNode(fieldSchema, fieldValue),
        ]),
      };
  }
}

/** Serialize a configuration value the way `serde_yaml::to_string` does. */
function serialize(value, schema) {
  return new YamlEmitter().writeDocument(buildNode(schema, value));
}

// ---- reading ------------------------------------------------------------

const RECURSION_LIMIT = 128;

class YamlDecodeError extends Error {
  constructor(message, options = {}) {
    super(message);
    this.name = 'YamlDecodeError';
    this.problem = message;
    this.mark = options.mark;
    this.path = undefined;
    this.withoutPath = options.withoutPath === true;
  }
}

class Path {
  constructor(display, isRoot) {
    this.display = display;
    this.isRoot = isRoot;
  }

  static root() {
    return new Path('.', true);
  }

  key(name) {
    return new Path(this.isRoot ? name : `${this.display}.${name}`, false);
  }

  index(position) {
    return new Path(`${this.display}[${position}]`, false);
  }
}

function markOf(node) {
  return node.mark ?? { line: 0, column: 0 };
}

function unexpectedScalar(node) {
  if (node.type === 'void') {
    return 'unit value';
  }
  if (node.type === 'sequence') {
    return 'sequence';
  }
  if (node.type === 'mapping') {
    return 'map';
  }
  if (node.style !== 'plain') {
    return `string ${rustDebugString(node.value)}`;
  }
  if (parseNull(node.value)) {
    return 'unit value';
  }
  const boolean = parseBool(node.value);
  if (boolean !== undefined) {
    return `boolean \`${boolean}\``;
  }
  const integer = parseInt(node.value);
  if (integer !== undefined) {
    const suffix =
      integer >= I64_MIN && integer <= U64_MAX
        ? ''
        : integer >= 0n && integer <= U128_MAX
          ? ' as u128'
          : integer >= I128_MIN
            ? ' as i128'
            : '';
    return `integer \`${integer}\`${suffix}`;
  }
  const float = digitsButNotNumber(node.value) ? undefined : parseFloat(node.value);
  if (float !== undefined) {
    return `floating point \`${withDecimalPoint(float)}\``;
  }
  return `string ${rustDebugString(node.value)}`;
}

function isEmptyPlain(node) {
  return node.type === 'void' || (node.type === 'scalar' && node.style === 'plain' && node.value === '');
}

function isSome(node) {
  if (node.type === 'void') {
    return false;
  }
  if (node.type !== 'scalar') {
    return true;
  }
  if (node.style !== 'plain') {
    return true;
  }
  return node.value !== '' && !parseNull(node.value);
}

let remainingDepth = RECURSION_LIMIT;

function decode(node, schema, path) {
  try {
    return decodeNode(node, schema, path);
  } catch (error) {
    if (error instanceof YamlDecodeError && error.mark === undefined) {
      error.mark = markOf(node);
      error.path = path;
    }
    throw error;
  }
}

/** Read a collection, keeping the recursion limit serde_yaml applies. */
function decodeNested(node, read) {
  if (remainingDepth === 0) {
    throw new YamlDecodeError('recursion limit exceeded', {
      mark: markOf(node),
      withoutPath: true,
    });
  }
  remainingDepth -= 1;
  try {
    return read();
  } finally {
    remainingDepth += 1;
  }
}

function invalidType(node, schema) {
  return new YamlDecodeError(
    `invalid type: ${unexpectedScalar(node)}, expected ${expecting(schema)}`,
  );
}

function decodeNode(node, schema, path) {
  switch (schema.kind) {
    case 'option':
      return isSome(node) ? decode(node, schema.inner, path) : null;
    case 'bool': {
      if (node.type === 'scalar' && node.style === 'plain') {
        const boolean = parseBool(node.value);
        if (boolean !== undefined) {
          return boolean;
        }
      }
      throw invalidType(node, schema);
    }
    case 'integer': {
      if (node.type === 'scalar' && node.style === 'plain') {
        const integer = parseInt(node.value);
        // An unsigned field only reads unsigned scalars, a signed one only
        // scalars that fit an i64; anything else is a type error.
        const readable =
          integer !== undefined &&
          (schema.signed
            ? integer >= I64_MIN && integer <= I64_MAX
            : integer >= 0n && integer <= U64_MAX);
        if (readable) {
          if (integer < schema.min || integer > schema.max) {
            throw new YamlDecodeError(
              `invalid value: integer \`${integer}\`, expected ${expecting(schema)}`,
            );
          }
          return integerToValue(integer);
        }
      }
      throw invalidType(node, schema);
    }
    case 'float': {
      if (node.type === 'scalar' && node.style === 'plain') {
        const float = parseFloat(node.value);
        if (float !== undefined) {
          return schema.bits === 32 ? Math.fround(float) : float;
        }
      }
      throw invalidType(node, schema);
    }
    case 'string': {
      if (node.type !== 'scalar') {
        throw invalidType(node, schema);
      }
      return node.value;
    }
    case 'vec': {
      if (isEmptyPlain(node)) {
        return [];
      }
      if (node.type !== 'sequence') {
        throw invalidType(node, schema);
      }
      return decodeNested(node, () =>
        node.items.map((item, position) => decode(item, schema.inner, path.index(position))),
      );
    }
    case 'map': {
      const entries = mappingEntries(node, schema);
      return decodeNested(node, () => {
        const value = {};
        for (const [key, entry] of entries) {
          const name = mappingKey(key);
          value[name] = decode(entry, schema.inner, path.key(name));
        }
        return value;
      });
    }
    default: {
      const entries = mappingEntries(node, schema);
      return decodeNested(node, () => decodeStruct(entries, schema, path));
    }
  }
}

function decodeStruct(entries, schema, path) {
  const fields = new Map(schema.fields);
  const decoded = new Map();
  for (const [key, entry] of entries) {
    const name = mappingKey(key);
    const fieldSchema = fields.get(name);
    if (fieldSchema === undefined) {
      continue;
    }
    if (decoded.has(name)) {
      throw new YamlDecodeError(`duplicate field \`${name}\``);
    }
    decoded.set(name, decode(entry, fieldSchema, path.key(name)));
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
    throw new YamlDecodeError(`missing field \`${field}\``);
  }
  return value;
}

function mappingEntries(node, schema) {
  if (node.type === 'mapping') {
    return node.entries;
  }
  if (isEmptyPlain(node)) {
    return [];
  }
  throw invalidType(node, schema);
}

function mappingKey(node) {
  if (node.type !== 'scalar') {
    throw new YamlDecodeError('invalid type: map, expected a string');
  }
  return node.value;
}

function renderMark(mark) {
  return `line ${mark.line + 1} column ${mark.column + 1}`;
}

function renderDecodeError(error) {
  const path = error.path;
  const prefix =
    error.withoutPath || path === undefined || path.isRoot ? '' : `${path.display}: `;
  const mark = error.mark;
  const position =
    mark === undefined || (mark.line === 0 && mark.column === 0) ? '' : ` at ${renderMark(mark)}`;
  return `${prefix}${error.problem}${position}`;
}

function renderSyntaxError(error) {
  let text = error.problem;
  if (error.mark.line !== 0 || error.mark.column !== 0) {
    text += ` at ${renderMark(error.mark)}`;
  }
  if (error.context !== undefined) {
    text += `, ${error.context}`;
    const contextMark = error.contextMark;
    if (
      (contextMark.line !== 0 || contextMark.column !== 0) &&
      (contextMark.line !== error.mark.line || contextMark.column !== error.mark.column)
    ) {
      text += ` at ${renderMark(contextMark)}`;
    }
  }
  return text;
}

/** Read a configuration value out of a YAML document. */
function deserialize(text, schema) {
  let documents;
  try {
    documents = parseYamlStream(text);
  } catch (error) {
    if (error instanceof YamlSyntaxError) {
      throw new FormatError(renderSyntaxError(error));
    }
    if (error instanceof YamlRecursionError) {
      throw new FormatError(
        renderDecodeError(
          new YamlDecodeError('recursion limit exceeded', {
            mark: error.mark,
            withoutPath: true,
          }),
        ),
      );
    }
    throw error;
  }
  const endMark = endOfStreamMark(text);
  const node =
    documents.length === 0 || documents[0] === null
      ? { type: 'void', mark: endMark }
      : documents[0];
  let value;
  remainingDepth = RECURSION_LIMIT;
  try {
    value = decode(node, schema, Path.root());
  } catch (error) {
    if (error instanceof YamlDecodeError) {
      throw new FormatError(renderDecodeError(error));
    }
    throw error;
  }
  if (documents.length > 1) {
    throw new FormatError(
      'deserializing from YAML containing more than one document is not supported',
    );
  }
  return value;
}

function endOfStreamMark(text) {
  let line = 0;
  let column = 0;
  for (const char of text) {
    if (char === '\n') {
      line += 1;
      column = 0;
    } else {
      column += 1;
    }
  }
  return { line, column };
}

/** The `serde_yaml` crate's format, used by the `confy/yaml` entry point. */
export const yamlFormat = {
  extension: 'yml',
  badDataKind: 'BadYamlData',
  serializeErrorKind: 'SerializeYamlError',
  serialize,
  deserialize,
};
