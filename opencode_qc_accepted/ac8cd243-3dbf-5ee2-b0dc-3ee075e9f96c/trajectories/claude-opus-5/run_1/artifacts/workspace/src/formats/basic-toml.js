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
import { encodeBasicTomlKey, encodeBasicTomlString } from './toml-strings.js';

const NONE_VALUE = 'unsupported None value';

function noneError() {
  const error = new FormatError(NONE_VALUE);
  error.isNone = true;
  return error;
}

function cell(value) {
  return { value };
}

// ---- writing ------------------------------------------------------------
//
// `basic-toml` writes a document as it walks the value, keeping the key and
// array nesting in a chain of states. The output of that approach, quirks
// included, is reproduced here.

function emitArray(out, first) {
  out.text += first.value ? '[' : ', ';
}

function arrayType(state, type) {
  if (state.kind === 'array' && state.type.value === null) {
    state.type.value = type;
  }
}

function emitKeyPart(out, state) {
  if (state.kind === 'array') {
    return emitKeyPart(out, state.parent);
  }
  if (state.kind === 'end') {
    return true;
  }
  state.tableEmitted.value = true;
  const first = emitKeyPart(out, state.parent);
  if (!first) {
    out.text += '.';
  }
  out.text += encodeBasicTomlKey(state.key);
  return false;
}

function emitTableHeader(out, state) {
  if (state.kind === 'end') {
    return;
  }
  const arrayOfTables = state.kind === 'array';

  // Unlike `[..]`s, `[[..]]` ancestors cannot be left out.
  let walk = state;
  if (state.kind === 'array' && state.first.value) {
    walk = state.parent;
  }
  while (walk.kind === 'table') {
    const { first, parent } = walk;
    walk = parent;
    if (!first.value) {
      break;
    }
    if (parent.kind === 'array' && parent.parent.kind === 'table') {
      emitTableHeader(out, parent);
      break;
    }
  }

  if (state.kind === 'table') {
    if (!state.first.value) {
      out.text += '\n';
    }
  } else if (!state.first.value) {
    out.text += '\n';
  } else if (state.parent.kind === 'table' && !state.parent.first.value) {
    out.text += '\n';
  }

  out.text += '[';
  if (arrayOfTables) {
    out.text += '[';
  }
  emitKeyPart(out, state);
  if (arrayOfTables) {
    out.text += ']';
  }
  out.text += ']\n';
}

function emitKey(out, state, type) {
  arrayType(state, type);
  doEmitKey(out, state);
}

function doEmitKey(out, state) {
  if (state.kind === 'end') {
    return;
  }
  if (state.kind === 'array') {
    if (state.first.value) {
      doEmitKey(out, state.parent);
    }
    emitArray(out, state.first);
    return;
  }
  if (state.tableEmitted.value) {
    throw new FormatError('values must be emitted before tables');
  }
  if (state.first.value) {
    emitTableHeader(out, state.parent);
    state.first.value = false;
  }
  out.text += `${encodeBasicTomlKey(state.key)} = `;
}

function writeScalar(out, state, text) {
  emitKey(out, state, 'started');
  out.text += text;
  if (state.kind === 'table') {
    out.text += '\n';
  }
}

function writeValue(out, state, schema, value) {
  switch (schema.kind) {
    case 'bool':
      writeScalar(out, state, readBool(schema, value) ? 'true' : 'false');
      return;
    case 'string':
      emitKey(out, state, 'started');
      out.text += encodeBasicTomlString(readString(schema, value));
      if (state.kind === 'table') {
        out.text += '\n';
      }
      return;
    case 'integer':
      writeScalar(out, state, readInteger(schema, value).toString());
      return;
    case 'float':
      writeScalar(out, state, tomlFloat(readFloat(schema, value), schema.bits));
      return;
    case 'option': {
      const option = readOption(schema, value);
      if (!option.present) {
        throw noneError();
      }
      writeValue(out, state, schema.inner, option.value);
      return;
    }
    case 'vec': {
      arrayType(state, 'started');
      const first = cell(true);
      const type = cell(null);
      for (const item of readSequence(schema, value)) {
        writeValue(out, { kind: 'array', parent: state, first, type }, schema.inner, item);
        first.value = false;
      }
      if (type.value === 'startedAsATable') {
        return;
      }
      if (type.value === 'started') {
        out.text += ']';
      } else {
        emitKey(out, state, 'started');
        out.text += '[]';
      }
      if (state.kind === 'table') {
        out.text += '\n';
      }
      return;
    }
    default: {
      arrayType(state, 'startedAsATable');
      const first = cell(true);
      const tableEmitted = cell(false);
      const entries =
        schema.kind === 'struct'
          ? readStruct(schema, value)
          : readMap(schema, value).map(([key, entry]) => [key, schema.inner, entry]);
      for (const [key, entrySchema, entryValue] of entries) {
        const child = { kind: 'table', key, parent: state, first, tableEmitted };
        try {
          writeValue(out, child, entrySchema, entryValue);
        } catch (error) {
          if (error instanceof FormatError && error.isNone) {
            // `basic-toml` drops a key whose value is `None`.
            continue;
          }
          throw error;
        }
        first.value = false;
      }
      if (first.value) {
        emitTableHeader(out, state);
      }
    }
  }
}

/** Serialize a configuration value the way `basic_toml::to_string` does. */
function serialize(value, schema) {
  const out = { text: '' };
  writeValue(out, { kind: 'end' }, schema, value);
  return out.text;
}

// ---- reading ------------------------------------------------------------

function lineColumn(text, index) {
  // `basic-toml` counts columns in bytes, the way its lexer walks the input.
  const safe = Math.min(index, text.length);
  const lineStart = text.lastIndexOf('\n', Math.max(safe - 1, 0)) + 1;
  const start = safe === 0 ? 0 : lineStart;
  let line = 0;
  for (const char of text.slice(0, start)) {
    if (char === '\n') {
      line += 1;
    }
  }
  const column = Buffer.byteLength(text.slice(start, safe), 'utf8');
  return { line: line + 1, column: column + 1 };
}

function escapeDefault(char) {
  const code = char.codePointAt(0);
  const known = { '\n': '\\n', '\r': '\\r', '\t': '\\t', '\\': '\\\\', '"': '\\"', "'": "\\'" };
  if (known[char] !== undefined) {
    return known[char];
  }
  // Rust's `char::escape_default` keeps only printable ASCII as it is.
  if (code < 0x20 || code >= 0x7f) {
    return `\\u{${code.toString(16)}}`;
  }
  return char;
}

const TOKEN_START = /[\s=.,:[\]{}#'"+A-Za-z0-9_-]/;

function unexpectedCharacter(extra) {
  return extra.char !== '' && !TOKEN_START.test(extra.char);
}

const PARSE_MESSAGES = {
  'duplicate-key': (extra) => `duplicate key: \`${extra.key}\``,
  'duplicate-table': (extra) => `redefinition of table \`${extra.key}\``,
  'redefine-as-array': () => 'table redefined as array',
  'expected-equals': (extra) =>
    unexpectedCharacter(extra)
      ? `unexpected character found: \`${escapeDefault(extra.char)}\``
      : `expected an equals, found ${extra.found}`,
  'missing-value': (extra) => `expected a value, found ${extra.found}`,
  'invalid-number': () => 'invalid number',
  'leading-zero': () => 'invalid number',
  'signed-radix': () => 'invalid number',
  'expected-newline': (extra) =>
    unexpectedCharacter(extra)
      ? `unexpected character found: \`${escapeDefault(extra.char)}\``
      : `expected newline, found ${extra.found}`,
  'expected-key': (extra) =>
    extra.isToken && !unexpectedCharacter(extra)
      ? `expected a table key, found ${extra.found}`
      : `unexpected character found: \`${escapeDefault(extra.char)}\``,
  'unclosed-array': (extra) => `expected a right bracket, found ${extra.found}`,
  'missing-comma-in-array': (extra) => `expected a right bracket, found ${extra.found}`,
  'extra-comma-in-array': (extra) => `expected a value, found ${extra.found}`,
  'unclosed-inline-table': (extra) => `expected a comma, found ${extra.found}`,
  'missing-comma-in-inline-table': (extra) => `expected a comma, found ${extra.found}`,
  'unclosed-table': (extra) => `expected a right bracket, found ${extra.found}`,
  'unclosed-array-table': (extra) => `expected a right bracket, found ${extra.found}`,
  'invalid-char-in-string': (extra) =>
    `invalid character in string: \`${escapeDefault(extra.char)}\``,
  'missing-escaped-value': (extra) =>
    `invalid escape character in string: \`${escapeDefault(extra.char)}\``,
  'invalid-escape-value': (extra) => `invalid escape value: \`${extra.code}\``,
  'too-few-unicode-digits': (extra) => `invalid hex escape character in string: \`${extra.char ?? ''}\``,
  'bare-carriage-return': () => 'unexpected character found: `\\r`',
  'unterminated-string': (extra) =>
    extra.atEof ? 'unterminated string' : 'newline in string found',
};

const AT_SCANNER = new Set([
  'expected-key',
  'missing-value',
  'extra-comma-in-array',
  'expected-newline',
  'unclosed-array',
  'missing-comma-in-array',
  'unclosed-inline-table',
  'missing-comma-in-inline-table',
  'unclosed-table',
  'unclosed-array-table',
  'bare-carriage-return',
  'invalid-char-in-string',
]);

function positionFor(code, span, extra) {
  if (code === 'duplicate-table' || code === 'redefine-as-array') {
    return extra.headerStart ?? span.start;
  }
  if (code === 'unterminated-string') {
    return extra.atEof ? extra.start : extra.at;
  }
  if (code === 'invalid-escape-value') {
    return extra.escapeAt + 1;
  }
  if (code === 'leading-zero') {
    return span.start + 1;
  }
  if (AT_SCANNER.has(code)) {
    return extra.at ?? span.start;
  }
  return span.start;
}

function valuePosition(span, node, root) {
  // A float is lexed as several tokens; the error carries the last of them.
  if (node?.kind === 'scalar' && node.type === 'float' && node.text.includes('.')) {
    return span.start + node.text.lastIndexOf('.') + 1;
  }
  if (node !== undefined && node === root) {
    // A failure about the document itself is reported where its last table began.
    return root.lastHeaderStart ?? 0;
  }
  return span.start;
}

function keyContext(keys) {
  return keys.length === 0 ? '' : ` for key \`${keys.join('.')}\``;
}

const I64_LIMIT = { min: -(2n ** 63n), max: 2n ** 63n - 1n };

function dialectFor(text) {
  return {
    allowTrailingComma: false,
    integerLimit: I64_LIMIT,
    parseError(code, span, extra) {
      const message = PARSE_MESSAGES[code]?.(extra) ?? 'invalid TOML document';
      const where = lineColumn(text, positionFor(code, span, extra));
      const path = extra.path ?? [];
      const keys = path.map((part) => part.key);
      return new FormatError(
        `${message}${keyContext(keys)} at line ${where.line} column ${where.column}`,
      );
    },
    decodeError(message, span, keys, node) {
      if (this.documentRoot?.hasLines === false) {
        // Without a single line in the document there is no position to report.
        return new FormatError(`${message}${keyContext(keys)}`);
      }
      const where = lineColumn(text, valuePosition(span, node, this.documentRoot));
      return new FormatError(
        `${message}${keyContext(keys)} at line ${where.line} column ${where.column}`,
      );
    },
  };
}

/** Read a configuration value out of a TOML document, as `basic_toml` reads it. */
function deserialize(text, schema) {
  const dialect = dialectFor(text);
  const tree = parseTomlDocument(text, dialect);
  dialect.documentRoot = tree;
  if (schema.kind === 'option') {
    // The document deserializer of `basic-toml` hands a map to the visitor.
    throw dialect.decodeError('invalid type: map, expected option', { start: 0, end: 0 }, [], tree);
  }
  return decodeTomlValue(tree, schema, dialect);
}

/** The `basic-toml` crate's format, used by the `confy/basic-toml` entry point. */
export const basicTomlFormat = {
  extension: 'toml',
  badDataKind: 'BadTomlData',
  serializeErrorKind: 'SerializeTomlError',
  serialize,
  deserialize,
};
