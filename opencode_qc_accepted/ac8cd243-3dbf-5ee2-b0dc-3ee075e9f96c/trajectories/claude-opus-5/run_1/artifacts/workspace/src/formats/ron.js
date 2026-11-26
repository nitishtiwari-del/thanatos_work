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
import { tomlFloat } from './numbers.js';
import { rustDebugString } from '../rustpath.js';

const INDENT = '    ';
const RECURSION_LIMIT = 128;

const IDENT_FIRST = /^[_\p{ID_Start}]$/u;
const IDENT_CONTINUE = /^[\p{ID_Continue}]$/u;
const IDENT_RAW = /^[.+\-\p{ID_Continue}]$/u;
const WHITESPACE = /^[ \t\n\r\v\f\u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]$/u;

const RESERVED_IDENTIFIERS = [
  'true',
  'false',
  'Some',
  'None',
  'inf',
  'inff32',
  'inff64',
  'NaN',
  'NaNf32',
  'NaNf64',
];

/** A field name the way the RON writer emits it, as a raw identifier if needed. */
function writeIdentifier(name) {
  if (name === '' || ![...name].every((char) => IDENT_RAW.test(char))) {
    throw new FormatError(`Invalid identifier ${rustDebugString(name)}`);
  }
  const chars = [...name];
  const plain =
    IDENT_FIRST.test(chars[0]) &&
    chars.slice(1).every((char) => IDENT_CONTINUE.test(char)) &&
    !RESERVED_IDENTIFIERS.includes(name);
  return plain ? name : `r#${name}`;
}

/** How RON prints an identifier inside an error message. */
function identifierText(text) {
  if (text === '' || ![...text].every((char) => IDENT_RAW.test(char))) {
    return `${rustDebugString(text)}_[invalid identifier]`;
  }
  const chars = [...text];
  if (!IDENT_FIRST.test(chars[0]) || !chars.slice(1).every((char) => IDENT_CONTINUE.test(char))) {
    return `\`r#${text}\``;
  }
  return `\`${text}\``;
}

// ---- writing ------------------------------------------------------------

function escapeRonString(text) {
  let out = '"';
  for (const char of text) {
    out += escapeDebugChar(char);
  }
  return `${out}"`;
}

const DEBUG_ESCAPES = {
  '\0': '\\0',
  '\t': '\\t',
  '\r': '\\r',
  '\n': '\\n',
  '\\': '\\\\',
  '"': '\\"',
  "'": "\\'",
};

const NEEDS_ESCAPE = /^[\p{Cc}\p{Cf}\p{Cs}\p{Co}\p{Cn}\p{Zl}\p{Zp}\p{Zs}\p{Grapheme_Extend}]$/u;

/** A character the way Rust's `char::escape_debug` writes it. */
export function escapeDebugChar(char) {
  if (DEBUG_ESCAPES[char] !== undefined) {
    return DEBUG_ESCAPES[char];
  }
  if (char !== ' ' && NEEDS_ESCAPE.test(char)) {
    return `\\u{${char.codePointAt(0).toString(16)}}`;
  }
  return char;
}

function writeValue(schema, value, depth) {
  const inner = INDENT.repeat(depth + 1);
  const outer = INDENT.repeat(depth);
  switch (schema.kind) {
    case 'bool':
      return readBool(schema, value) ? 'true' : 'false';
    case 'string':
      return escapeRonString(readString(schema, value));
    case 'integer':
      return readInteger(schema, value).toString();
    case 'float': {
      const float = readFloat(schema, value);
      return Number.isNaN(float) && Object.is(Math.sign(float), -0)
        ? `-${tomlFloat(float, schema.bits)}`
        : tomlFloat(float, schema.bits);
    }
    case 'option': {
      const option = readOption(schema, value);
      return option.present
        ? `Some(${writeValue(schema.inner, option.value, depth)})`
        : 'None';
    }
    case 'vec': {
      const items = readSequence(schema, value);
      if (items.length === 0) {
        return '[]';
      }
      const body = items
        .map((item) => `${inner}${writeValue(schema.inner, item, depth + 1)},\n`)
        .join('');
      return `[\n${body}${outer}]`;
    }
    case 'map': {
      const entries = readMap(schema, value);
      if (entries.length === 0) {
        return '{}';
      }
      const body = entries
        .map(
          ([key, entry]) =>
            `${inner}${escapeRonString(key)}: ${writeValue(schema.inner, entry, depth + 1)},\n`,
        )
        .join('');
      return `{\n${body}${outer}}`;
    }
    default: {
      const fields = readStruct(schema, value);
      if (fields.length === 0) {
        return '()';
      }
      const body = fields
        .map(
          ([field, fieldSchema, fieldValue]) =>
            `${inner}${writeIdentifier(field)}: ${writeValue(fieldSchema, fieldValue, depth + 1)},\n`,
        )
        .join('');
      return `(\n${body}${outer})`;
    }
  }
}

/** Serialize a configuration value the way `ron::ser::to_string_pretty` does. */
function serialize(value, schema) {
  return writeValue(schema, value, 0);
}

// ---- reading ------------------------------------------------------------

class RonError extends Error {
  constructor(code, span) {
    super(code);
    this.name = 'RonError';
    this.code = code;
    this.span = span;
  }
}

function positionOf(text, index) {
  const upTo = text.slice(0, index);
  let line = 1;
  let column = 1;
  for (const char of upTo) {
    if (char === '\n') {
      line += 1;
      column = 1;
    } else {
      column += 1;
    }
  }
  return { line, column };
}

class RonParser {
  constructor(text) {
    this.text = text;
    this.at = 0;
    this.previous = 0;
    this.depth = 0;
  }

  fail(code) {
    throw new RonError(code, { start: this.previous, end: this.at });
  }

  peek(offset = 0) {
    return this.text[this.at + offset];
  }

  done() {
    return this.at >= this.text.length;
  }

  advance(count) {
    this.previous = this.at;
    this.at += count;
  }

  starts(text) {
    return this.text.startsWith(text, this.at);
  }

  skipWs() {
    if (this.done()) {
      return;
    }
    for (;;) {
      let length = 0;
      while (
        this.peek(length) !== undefined &&
        WHITESPACE.test(this.peek(length))
      ) {
        length += 1;
      }
      this.advance(length);
      if (this.starts('//')) {
        while (!this.done() && this.peek() !== '\n') {
          this.at += 1;
        }
        continue;
      }
      if (this.starts('/*')) {
        let depth = 0;
        while (!this.done()) {
          if (this.starts('/*')) {
            depth += 1;
            this.at += 2;
            continue;
          }
          if (this.starts('*/')) {
            depth -= 1;
            this.at += 2;
            if (depth === 0) {
              break;
            }
            continue;
          }
          this.at += 1;
        }
        if (depth !== 0) {
          this.fail('Unclosed block comment');
        }
        continue;
      }
      break;
    }
  }

  consumeChar(char) {
    if (this.peek() === char) {
      this.advance(1);
      return true;
    }
    return false;
  }

  consumeIdent(ident) {
    if (!this.starts(ident)) {
      return false;
    }
    const next = this.peek(ident.length);
    if (next !== undefined && IDENT_RAW.test(next)) {
      return false;
    }
    this.advance(ident.length);
    return true;
  }

  identifier() {
    if (this.done()) {
      this.fail('Unexpected end of RON');
    }
    const first = this.peek();
    if (!IDENT_FIRST.test(first)) {
      this.fail('Expected identifier');
    }
    let standard = 0;
    while (this.peek(standard) !== undefined && IDENT_CONTINUE.test(this.peek(standard))) {
      standard += 1;
    }
    let raw = 0;
    while (this.peek(raw) !== undefined && IDENT_RAW.test(this.peek(raw))) {
      raw += 1;
    }
    if (!this.starts('r#') && raw > standard) {
      const found = this.text.slice(this.at, this.at + raw);
      const error = new RonError(
        `Found invalid std identifier ${rustDebugString(found)}, try the raw identifier \`r#${found}\` instead`,
        { start: this.previous, end: this.at },
      );
      error.suggestRaw = true;
      throw error;
    }
    let length = 0;
    if (this.starts('r#')) {
      length = 2;
      while (this.peek(length) !== undefined && IDENT_RAW.test(this.peek(length))) {
        length += 1;
      }
      const name = this.text.slice(this.at + 2, this.at + length);
      this.advance(length);
      return name;
    }
    while (this.peek(length) !== undefined && IDENT_CONTINUE.test(this.peek(length))) {
      length += 1;
    }
    const name = this.text.slice(this.at, this.at + length);
    this.advance(length);
    return name;
  }

  enter() {
    this.depth += 1;
    if (this.depth > RECURSION_LIMIT) {
      this.fail(
        'Exceeded recursion limit, try increasing `ron::Options::recursion_limit` and using `serde_stacker` to protect against a stack overflow',
      );
    }
  }

  leave() {
    this.depth -= 1;
  }

  /** Read the `#![enable(...)]` attributes a document may start with. */
  attributes() {
    this.skipWs();
    while (this.starts('#')) {
      if (!this.starts('#![')) {
        this.fail('Expected an `#![enable(...)]` attribute');
      }
      this.advance(3);
      this.skipWs();
      const name = this.identifier();
      if (name !== 'enable') {
        this.fail('Expected an `#![enable(...)]` attribute');
      }
      this.skipWs();
      if (!this.consumeChar('(')) {
        this.fail('Expected an `#![enable(...)]` attribute');
      }
      for (;;) {
        this.skipWs();
        const extension = this.identifier();
        if (
          ![
            'unwrap_newtypes',
            'implicit_some',
            'unwrap_variant_newtypes',
            'explicit_struct_names',
          ].includes(extension)
        ) {
          this.fail(`No RON extension named ${identifierText(extension)}`);
        }
        this.skipWs();
        if (this.consumeChar(',')) {
          continue;
        }
        break;
      }
      if (!this.starts(')]')) {
        this.fail('Expected closing `)]` after the enable attribute');
      }
      this.advance(2);
      this.skipWs();
    }
  }

  number(integersOnly = false) {
    const start = this.at;
    let cursor = this.at;
    if (this.text[cursor] === '+' || this.text[cursor] === '-') {
      cursor += 1;
    }
    let base = 10;
    if (/^0[xbo]/.test(this.text.slice(cursor, cursor + 2))) {
      base = { x: 16, b: 2, o: 8 }[this.text[cursor + 1]];
      cursor += 2;
    }
    const digitStart = cursor;
    const digitPattern = base === 16 ? /[0-9A-Fa-f_]/ : base === 8 ? /[0-7_]/ : base === 2 ? /[01_]/ : /[0-9_]/;
    while (cursor < this.text.length && digitPattern.test(this.text[cursor])) {
      cursor += 1;
    }
    let isFloat = false;
    if (base === 10 && !integersOnly) {
      if (this.text[cursor] === '.') {
        isFloat = true;
        cursor += 1;
        while (cursor < this.text.length && /[0-9_]/.test(this.text[cursor])) {
          cursor += 1;
        }
      }
      if (this.text[cursor] === 'e' || this.text[cursor] === 'E') {
        const save = cursor;
        cursor += 1;
        if (this.text[cursor] === '+' || this.text[cursor] === '-') {
          cursor += 1;
        }
        if (/[0-9]/.test(this.text[cursor] ?? '')) {
          isFloat = true;
          while (cursor < this.text.length && /[0-9_]/.test(this.text[cursor])) {
            cursor += 1;
          }
        } else {
          cursor = save;
        }
      }
    }
    const body = this.text.slice(start, cursor);
    // An optional type suffix such as `i32` or `f64` follows the digits.
    const suffix = /^(?:[iu](?:8|16|32|64|128|size)|f32|f64)/.exec(this.text.slice(cursor));
    let end = cursor;
    if (suffix !== null) {
      end += suffix[0].length;
      if (suffix[0].startsWith('f')) {
        isFloat = true;
      }
    }
    if (digitStart === cursor && !isFloat) {
      return undefined;
    }
    return { text: body, isFloat, base, end, digits: this.text.slice(digitStart, cursor) };
  }

  startsNumber() {
    const char = this.peek();
    if (char === undefined) {
      return false;
    }
    return /[0-9+\-.]/.test(char);
  }

  integer(schema) {
    const parsed = this.number(true);
    const digits = parsed === undefined ? '' : parsed.digits.replaceAll('_', '');
    if (parsed === undefined || digits === '') {
      this.fail('Expected integer');
    }
    const sign = parsed.text.startsWith('-') ? -1n : 1n;
    const prefix = { 16: '0x', 8: '0o', 2: '0b', 10: '' }[parsed.base];
    const digitsStart = parsed.end - digits.length;
    this.at = digitsStart;
    this.advance(parsed.end - digitsStart);
    const value = sign * BigInt(`${prefix}${digits}`);
    if (value < schema.min || value > schema.max) {
      this.fail('Integer is out of bounds');
    }
    return integerToValue(value);
  }

  float(schema) {
    for (const [text, value] of [
      ['inf', Infinity],
      ['+inf', Infinity],
      ['-inf', -Infinity],
      ['NaN', NaN],
      ['+NaN', NaN],
      ['-NaN', NaN],
    ]) {
      if (this.starts(text)) {
        this.advance(text.length);
        return schema.bits === 32 ? Math.fround(value) : value;
      }
    }
    const parsed = this.number();
    if (parsed === undefined) {
      this.fail('Expected float');
    }
    if (parsed.text.includes('_') && parsed.isFloat) {
      this.fail('Unexpected underscore in float');
    }
    this.advance(parsed.end - this.at);
    const value = Number(parsed.text.replaceAll('_', ''));
    return schema.bits === 32 ? Math.fround(value) : value;
  }

  string() {
    if (this.starts('r"') || this.starts('r#')) {
      return this.rawString();
    }
    if (!this.consumeChar('"')) {
      this.fail('Expected string');
    }
    const start = this.at;
    let cursor = this.at;
    let value = '';
    for (;;) {
      if (cursor >= this.text.length) {
        this.at = start;
        this.fail('Expected end of string');
      }
      const char = this.text[cursor];
      if (char === '"') {
        this.at = start;
        this.advance(cursor + 1 - start);
        return value;
      }
      if (char === '\\') {
        this.at = cursor;
        value += this.escape();
        cursor = this.at;
        this.at = start;
        continue;
      }
      value += char;
      cursor += char.length;
    }
  }

  rawString() {
    let hashes = 0;
    let cursor = this.at + 1;
    while (this.text[cursor] === '#') {
      hashes += 1;
      cursor += 1;
    }
    if (this.text[cursor] !== '"') {
      this.fail('Expected string');
    }
    const terminator = `"${'#'.repeat(hashes)}`;
    const end = this.text.indexOf(terminator, cursor + 1);
    if (end === -1) {
      this.fail('Expected end of string');
    }
    const value = this.text.slice(cursor + 1, end);
    this.advance(end + terminator.length - this.at);
    return value;
  }

  escape() {
    this.at += 1;
    const char = this.peek();
    const simple = {
      '0': '\0',
      n: '\n',
      t: '\t',
      r: '\r',
      '\\': '\\',
      "'": "'",
      '"': '"',
    };
    if (simple[char] !== undefined) {
      this.at += 1;
      return simple[char];
    }
    if (char === 'x') {
      const digits = this.text.slice(this.at + 1, this.at + 3);
      if (!/^[0-9A-Fa-f]{2}$/.test(digits)) {
        this.fail('Invalid escape sequence');
      }
      this.at += 3;
      return String.fromCodePoint(Number.parseInt(digits, 16));
    }
    if (char === 'u') {
      if (this.peek(1) !== '{') {
        this.fail('Invalid escape sequence');
      }
      const closing = this.text.indexOf('}', this.at + 2);
      if (closing === -1) {
        this.fail('Invalid escape sequence');
      }
      const digits = this.text.slice(this.at + 2, closing);
      if (!/^[0-9A-Fa-f]{1,6}$/.test(digits)) {
        this.fail('Invalid escape sequence');
      }
      this.at = closing + 1;
      return String.fromCodePoint(Number.parseInt(digits, 16));
    }
    this.fail('Invalid escape sequence');
    return '';
  }

  bool() {
    if (this.consumeIdent('true')) {
      return true;
    }
    if (this.consumeIdent('false')) {
      return false;
    }
    this.fail('Expected boolean');
    return false;
  }

  /** Read past a value of any shape, for the fields a schema does not name. */
  skipValue() {
    this.skipWs();
    this.enter();
    try {
      if (this.consumeChar('[')) {
        this.skipSequence(']');
        return;
      }
      if (this.consumeChar('{')) {
        this.skipSequence('}');
        return;
      }
      if (this.consumeChar('(')) {
        this.skipSequence(')');
        return;
      }
      if (this.peek() === '"' || this.starts('r"') || this.starts('r#"')) {
        this.string();
        return;
      }
      if (this.peek() === "'") {
        this.at += 1;
        while (!this.done() && this.peek() !== "'") {
          if (this.peek() === '\\') {
            this.at += 1;
          }
          this.at += 1;
        }
        this.advance(1);
        return;
      }
      if (this.startsNumber()) {
        const parsed = this.number();
        if (parsed === undefined) {
          this.fail('Expected integer');
        }
        this.advance(parsed.end - this.at);
        return;
      }
      this.identifier();
      this.skipWs();
      if (this.consumeChar('(')) {
        this.skipSequence(')');
      }
    } finally {
      this.leave();
    }
  }

  skipSequence(closing) {
    for (;;) {
      this.skipWs();
      if (this.done()) {
        this.fail('Unexpected end of RON');
      }
      if (this.consumeChar(closing)) {
        return;
      }
      if (this.peek() === ':') {
        this.advance(1);
        continue;
      }
      if (this.consumeChar(',')) {
        continue;
      }
      this.skipValue();
      this.skipWs();
      if (this.consumeChar(',')) {
        continue;
      }
      if (this.peek() === ':') {
        this.advance(1);
        continue;
      }
      if (this.consumeChar(closing)) {
        return;
      }
      this.fail('Expected comma');
    }
  }

  /** Whether another element follows, the way ron's `has_element` decides. */
  hasElement(closing, hadComma) {
    this.skipWs();
    const atTerminator = this.peek() === closing;
    if (atTerminator) {
      return false;
    }
    if (!hadComma) {
      this.fail('Expected comma');
    }
    return true;
  }

  /** Read the comma that separates two elements, if it is there. */
  comma() {
    this.skipWs();
    if (this.consumeChar(',')) {
      this.skipWs();
      return true;
    }
    return false;
  }

  /** Read the value of a map entry, after its key. */
  entryValue(schema) {
    this.skipWs();
    if (!this.consumeChar(':')) {
      this.fail('Expected colon');
    }
    this.skipWs();
    return this.value(schema);
  }

  value(schema) {
    switch (schema.kind) {
      case 'bool':
        return this.bool();
      case 'string':
        return this.string();
      case 'integer':
        return this.integer(schema);
      case 'float':
        return this.float(schema);
      case 'option': {
        if (this.consumeIdent('None')) {
          return null;
        }
        const save = this.at;
        if (this.consumeIdent('Some')) {
          this.skipWs();
          if (this.consumeChar('(')) {
            this.enter();
            this.skipWs();
            const inner = this.value(schema.inner);
            this.leave();
            this.skipWs();
            this.consumeChar(',');
            this.skipWs();
            if (!this.consumeChar(')')) {
              this.fail('Expected closing `)`');
            }
            return inner;
          }
          this.at = save;
        }
        this.fail('Expected option');
        return null;
      }
      case 'vec': {
        if (!this.consumeChar('[')) {
          this.fail('Expected opening `[`');
        }
        this.enter();
        const items = [];
        let hadComma = true;
        for (;;) {
          if (!this.hasElement(']', hadComma)) {
            break;
          }
          // Reading an element of a collection is a step deeper for ron too.
          this.enter();
          items.push(this.value(schema.inner));
          this.leave();
          hadComma = this.comma();
        }
        this.leave();
        if (!this.consumeChar(']')) {
          this.fail('Expected closing `]`');
        }
        return items;
      }
      case 'map': {
        if (!this.consumeChar('{')) {
          this.fail('Expected opening `{`');
        }
        this.enter();
        const value = {};
        let hadComma = true;
        for (;;) {
          if (!this.hasElement('}', hadComma)) {
            break;
          }
          this.enter();
          const key = this.string();
          this.leave();
          this.enter();
          value[key] = this.entryValue(schema.inner);
          this.leave();
          hadComma = this.comma();
        }
        this.leave();
        if (!this.consumeChar('}')) {
          this.fail('Expected closing `}`');
        }
        return value;
      }
      default:
        return this.structValue(schema);
    }
  }

  structValue(schema) {
    const name = schema.name;
    if (this.peek() !== undefined && IDENT_FIRST.test(this.peek())) {
      let found;
      try {
        found = this.identifier();
      } catch (error) {
        if (error instanceof RonError && error.suggestRaw) {
          this.fail(`Expected opening \`(\` for struct ${identifierText(name)}`);
        }
        throw error;
      }
      if (found !== name) {
        this.fail(
          `Expected struct ${identifierText(name)} but found ${identifierText(found)}`,
        );
      }
      this.skipWs();
    }
    if (!this.consumeChar('(')) {
      this.fail(`Expected opening \`(\` for struct ${identifierText(name)}`);
    }
    this.enter();
    const fields = new Map(schema.fields);
    const decoded = new Map();
    let hadComma = true;
    for (;;) {
      if (!this.hasElement(')', hadComma)) {
        break;
      }
      this.enter();
      const field = this.identifier();
      this.leave();
      const fieldSchema = fields.get(field);
      if (fieldSchema !== undefined && decoded.has(field)) {
        this.fail(
          `Unexpected duplicate field named ${identifierText(field)} in ${identifierText(name)}`,
        );
      }
      this.skipWs();
      if (!this.consumeChar(':')) {
        this.fail('Expected colon');
      }
      this.skipWs();
      this.enter();
      if (fieldSchema === undefined) {
        this.skipValue();
      } else {
        decoded.set(field, this.value(fieldSchema));
      }
      this.leave();
      hadComma = this.comma();
    }
    this.leave();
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
      this.fail(
        `Unexpected missing field named ${identifierText(field)} in ${identifierText(name)}`,
      );
    }
    this.skipWs();
    if (!this.consumeChar(')')) {
      this.fail('Expected closing `)`');
    }
    return value;
  }
}

function renderSpan(text, span) {
  const start = positionOf(text, span.start);
  const end = positionOf(text, span.end);
  const startText = `${start.line}:${start.column}`;
  const endText = `${end.line}:${end.column}`;
  return startText === endText ? startText : `${startText}-${endText}`;
}

/** Read a configuration value out of a RON document. */
function deserialize(text, schema) {
  const parser = new RonParser(text);
  try {
    parser.attributes();
    const value = parser.value(schema);
    parser.skipWs();
    if (!parser.done()) {
      parser.fail('Non-whitespace trailing characters');
    }
    return value;
  } catch (error) {
    if (error instanceof RonError) {
      throw new FormatError(`${renderSpan(text, error.span)}: ${error.code}`);
    }
    throw error;
  }
}

/** The `ron` crate's format, used by the `confy/ron` entry point. */
export const ronFormat = {
  extension: 'ron',
  badDataKind: 'BadRonData',
  serializeErrorKind: 'SerializeRonError',
  serialize,
  deserialize,
};
