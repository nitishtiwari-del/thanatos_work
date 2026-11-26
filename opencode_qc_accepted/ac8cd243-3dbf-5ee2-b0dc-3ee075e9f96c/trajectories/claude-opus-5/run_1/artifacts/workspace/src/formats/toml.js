import { tomlFloat } from './numbers.js';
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
import { decodeTomlValue } from './toml-decode.js';
import { parseTomlDocument } from './toml-parse.js';
import { encodeTomlKey, encodeTomlString } from './toml-strings.js';

const PARSE_MESSAGES = {
  'duplicate-key': () => 'duplicate key',
  'duplicate-table': () => 'duplicate key',
  'redefine-as-array': () => 'duplicate key',
  'expected-equals': () => 'key with no value, expected `=`',
  'missing-value': () => 'string values must be quoted, expected literal string',
  'invalid-number': () => 'string values must be quoted, expected literal string',
  'leading-zero': () => 'unexpected leading zero, expected nothing',
  'signed-radix': () => 'integers with a radix cannot be signed',
  'expected-newline': () => 'unexpected key or value, expected newline, `#`',
  'expected-key': (extra) =>
    extra.isEquals
      ? 'unquoted keys cannot be empty, expected letters, numbers, `-`, `_`'
      : 'invalid key-value pair, expected key',
  'invalid-unquoted-key': () => 'invalid unquoted key, expected letters, numbers, `-`, `_`',
  'unclosed-array': () => 'unclosed array, expected `]`',
  'missing-comma-in-array': () => 'missing comma between array elements, expected `,`',
  'extra-comma-in-array': () => 'extra comma in array, expected value',
  'unclosed-inline-table': () => 'unclosed inline table, expected `}`',
  'missing-comma-in-inline-table': () => 'missing comma between key-value pairs, expected `,`',
  'unclosed-table': () => 'unclosed table, expected `]`',
  'unclosed-array-table': () => 'unclosed array table, expected `]]`',
  'max-depth': () => 'cannot recurse further; max recursion depth met',
  'bare-carriage-return': () => 'carriage return must be followed by newline, expected newline',
  'invalid-char-in-string': () => 'invalid value, expected nothing',
  'missing-escaped-value': () =>
    'missing escaped value, expected `b`, `e`, `f`, `n`, `r`, `\\`, `"`, `x`, `u`, `U`',
  'invalid-escape-value': () => 'invalid value, expected unicode hexadecimal value',
  'too-few-unicode-digits': () => 'too few unicode value digits, expected unicode hexadecimal value',
  'unterminated-string': (extra) => {
    if (extra.multiline) {
      return extra.escaped
        ? 'invalid multi-line basic string, expected `"`'
        : "invalid multi-line literal string, expected `'`";
    }
    return extra.escaped ? 'invalid basic string, expected `"`' : "invalid literal string, expected `'`";
  },
};

function countCodePoints(text) {
  return [...text].length;
}

function translatePosition(text, index) {
  const safeIndex = Math.min(index, Math.max(text.length - 1, 0));
  const columnOffset = index - safeIndex;
  const lineStart = text.lastIndexOf('\n', Math.max(safeIndex - 1, 0)) + 1;
  const start = safeIndex === 0 ? 0 : lineStart;
  const line = countNewlines(text.slice(0, start));
  const column = countCodePoints(text.slice(start, safeIndex)) + columnOffset;
  return { line, column };
}

function countNewlines(text) {
  let count = 0;
  for (const char of text) {
    if (char === '\n') {
      count += 1;
    }
  }
  return count;
}

/** Render a failure the way the `toml` crate's `Error` displays itself. */
function renderError(text, message, span) {
  const { line, column } = translatePosition(text, span.start);
  const lineNumber = line + 1;
  const gutter = ' '.repeat(String(lineNumber).length + 1);
  const content = text.split('\n')[line] ?? '';
  const wanted = span.carets ?? countCodePoints(text.slice(span.start, span.end));
  const available = Math.max(countCodePoints(content) - column, 0);
  const highlight = Math.max(Math.min(wanted, available), 1);
  return (
    `TOML parse error at line ${lineNumber}, column ${column + 1}\n` +
    `${gutter}|\n` +
    `${lineNumber} | ${content}\n` +
    `${gutter}|${' '.repeat(column + 1)}${'^'.repeat(highlight)}\n` +
    `${message}\n`
  );
}

function dialectFor(text) {
  return {
    maxDepth: 80,
    allowTrailingComma: true,
    permissiveKeys: true,
    parseError(code, span, extra) {
      const message = PARSE_MESSAGES[code]?.(extra) ?? 'invalid value';
      return new FormatError(renderError(text, message, span));
    },
    decodeError(message, span) {
      return new FormatError(renderError(text, message, span));
    },
  };
}

function effective(schema, value) {
  let currentSchema = schema;
  let currentValue = value;
  while (currentSchema.kind === 'option') {
    const option = readOption(currentSchema, currentValue);
    if (!option.present) {
      return null;
    }
    currentSchema = currentSchema.inner;
    currentValue = option.value;
  }
  return { schema: currentSchema, value: currentValue };
}

function strategyFor(schema, value) {
  const target = effective(schema, value);
  if (target === null) {
    return 'skip';
  }
  switch (target.schema.kind) {
    case 'map':
    case 'struct':
      return 'table';
    case 'vec': {
      const items = readSequence(target.schema, target.value);
      if (items.length === 0) {
        return 'value';
      }
      const allTables = items.every(
        (item) => strategyFor(target.schema.inner, item) === 'table',
      );
      return allTables ? 'arrayOfTables' : 'value';
    }
    default:
      return 'value';
  }
}

function entriesOf(schema, value) {
  if (schema.kind === 'struct') {
    return readStruct(schema, value).map(([field, fieldSchema, fieldValue]) => ({
      encodedKey: encodeTomlKey(field),
      schema: fieldSchema,
      value: fieldValue,
    }));
  }
  return readMap(schema, value).map(([key, entryValue]) => ({
    encodedKey: encodeTomlKey(key),
    schema: schema.inner,
    value: entryValue,
  }));
}

function writeInlineValue(schema, value, pretty) {
  const target = effective(schema, value);
  if (target === null) {
    throw new FormatError('unsupported None value');
  }
  const { schema: valueSchema, value: plain } = target;
  switch (valueSchema.kind) {
    case 'bool':
      return readBool(valueSchema, plain) ? 'true' : 'false';
    case 'string':
      return encodeTomlString(readString(valueSchema, plain));
    case 'integer':
      return readInteger(valueSchema, plain).toString();
    case 'float':
      return tomlFloat(readFloat(valueSchema, plain), valueSchema.bits);
    case 'vec': {
      const items = readSequence(valueSchema, plain);
      const multiline = pretty && items.length >= 2;
      if (multiline) {
        let out = '[';
        for (const item of items) {
          out += `\n    ${writeInlineValue(valueSchema.inner, item, pretty)},`;
        }
        return `${out}\n]`;
      }
      return `[${items.map((item) => writeInlineValue(valueSchema.inner, item, pretty)).join(', ')}]`;
    }
    default: {
      const parts = [];
      for (const entry of entriesOf(valueSchema, plain)) {
        const inner = effective(entry.schema, entry.value);
        if (inner === null) {
          continue;
        }
        parts.push(`${entry.encodedKey} = ${writeInlineValue(entry.schema, entry.value, pretty)}`);
      }
      return parts.length === 0 ? '{}' : `{ ${parts.join(', ')} }`;
    }
  }
}

function newTable(buffer, keyPath) {
  const node = {
    keyPath,
    body: '',
    hasChildren: false,
    array: false,
    position: buffer.tables.length,
  };
  buffer.tables.push(null);
  return node;
}

function writeTable(buffer, node, schema, value, pretty) {
  for (const entry of entriesOf(schema, value)) {
    const strategy = strategyFor(entry.schema, entry.value);
    if (strategy === 'skip') {
      continue;
    }
    if (strategy === 'value') {
      node.body += `${entry.encodedKey} = ${writeInlineValue(entry.schema, entry.value, pretty)}\n`;
      continue;
    }
    const parentPath = node.keyPath ?? [];
    if (strategy === 'arrayOfTables') {
      node.hasChildren = true;
      const target = effective(entry.schema, entry.value);
      for (const item of readSequence(target.schema, target.value)) {
        const element = newTable(buffer, [...parentPath, entry.encodedKey]);
        element.array = true;
        const itemTarget = effective(target.schema.inner, item);
        writeTable(buffer, element, itemTarget.schema, itemTarget.value, pretty);
      }
      continue;
    }
    node.hasChildren = true;
    const child = newTable(buffer, [...parentPath, entry.encodedKey]);
    const target = effective(entry.schema, entry.value);
    writeTable(buffer, child, target.schema, target.value, pretty);
  }
  buffer.tables[node.position] = node;
}

function requiredTable(node) {
  if (node.keyPath === null) {
    return node.body !== '';
  }
  return node.array || node.body !== '' || !node.hasChildren;
}

function renderTable(node) {
  if (node.keyPath === null) {
    return node.body;
  }
  const open = node.array ? '[[' : '[';
  const close = node.array ? ']]' : ']';
  return `${open}${node.keyPath.join('.')}${close}\n${node.body}`;
}

const SERDE_NAMES = {
  bool: 'bool',
  string: 'str',
  isize: 'i64',
  usize: 'u64',
  vec: 'array',
};

function unsupportedDocument(schema) {
  const name = SERDE_NAMES[schema.kind] ?? SERDE_NAMES[schema.name] ?? schema.name;
  return new FormatError(`unsupported ${name} type`);
}

/** Serialize a configuration value the way `toml::to_string_pretty` does. */
function serialize(value, schema) {
  const target = effective(schema, value);
  if (target === null) {
    throw new FormatError('unsupported None value');
  }
  if (target.schema.kind !== 'struct' && target.schema.kind !== 'map') {
    throw unsupportedDocument(target.schema);
  }
  const buffer = { tables: [] };
  const root = newTable(buffer, null);
  writeTable(buffer, root, target.schema, target.value, true);
  return buffer.tables
    .filter((node) => node !== null && requiredTable(node))
    .map(renderTable)
    .join('\n');
}

/** Read a configuration value out of a TOML document. */
function deserialize(text, schema) {
  const dialect = dialectFor(text);
  const tree = parseTomlDocument(text, dialect);
  return decodeTomlValue(tree, schema, dialect);
}

/** The `toml` crate's format, used by the default entry point. */
export const tomlFormat = {
  extension: 'toml',
  badDataKind: 'BadTomlData',
  serializeErrorKind: 'SerializeTomlError',
  serialize,
  deserialize,
};
