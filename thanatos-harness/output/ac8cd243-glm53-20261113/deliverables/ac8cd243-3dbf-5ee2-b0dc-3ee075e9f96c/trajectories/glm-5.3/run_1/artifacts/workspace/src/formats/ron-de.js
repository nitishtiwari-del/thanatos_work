/**
 * The RON deserializer, mirroring the `ron` crate's parser and the
 * schema-driven walk of a document, with the spans of its errors.
 * @module ron-de
 */

import { SCALAR_RANGES, roundToF32 } from '../rust.js';
import { isXidContinue, isXidStart } from '../xid-tables.js';

/**
 * The kinds of error the `ron` crate reports, with the text each displays.
 * @enum {string}
 */
export const ErrorCode = {
  EOF: 'Unexpected end of RON',
  EXPECTED_ARRAY: 'Expected opening `[`',
  EXPECTED_ARRAY_END: 'Expected closing `]`',
  EXPECTED_ATTRIBUTE: 'Expected an `#![enable(...)]` attribute',
  EXPECTED_ATTRIBUTE_END: 'Expected closing `)]` after the enable attribute',
  EXPECTED_BOOLEAN: 'Expected boolean',
  EXPECTED_COMMA: 'Expected comma',
  EXPECTED_CHAR: 'Expected char',
  EXPECTED_BYTE_LITERAL: 'Expected byte literal',
  EXPECTED_FLOAT: 'Expected float',
  FLOAT_UNDERSCORE: 'Unexpected underscore in float',
  EXPECTED_INTEGER: 'Expected integer',
  EXPECTED_OPTION: 'Expected option',
  EXPECTED_OPTION_END: 'Expected closing `)`',
  EXPECTED_MAP: 'Expected opening `{`',
  EXPECTED_MAP_COLON: 'Expected colon',
  EXPECTED_MAP_END: 'Expected closing `}`',
  EXPECTED_STRUCT_LIKE: 'Expected opening `(`',
  EXPECTED_STRUCT_LIKE_END: 'Expected closing `)`',
  EXPECTED_UNIT: 'Expected unit',
  EXPECTED_STRING: 'Expected string',
  EXPECTED_BYTE_STRING: 'Expected byte string',
  EXPECTED_STRING_END: 'Expected end of string',
  EXPECTED_IDENTIFIER: 'Expected identifier',
  INTEGER_OUT_OF_BOUNDS: 'Integer is out of bounds',
  UNCLOSED_BLOCK_COMMENT: 'Unclosed block comment',
  UNCLOSED_LINE_COMMENT:
    '`ron::value::RawValue` cannot end in unclosed line comment, try using a block comment or adding a newline',
  UNDERSCORE_AT_BEGINNING: 'Unexpected leading underscore in a number',
  TRAILING_CHARACTERS: 'Non-whitespace trailing characters',
  EXPECTED_RAW_VALUE: 'Expected a `ron::value::RawValue`',
  EXCEEDED_RECURSION_LIMIT:
    'Exceeded recursion limit, try increasing `ron::Options::recursion_limit` and using `serde_stacker` to protect against a stack overflow',
  EXPECTED_RANGE_SYNTAX: 'Expected `..` or `..=` for range syntax',
};

/**
 * Whether a character may start an identifier.
 * @param {string} char - The character.
 * @returns {boolean} True for a start character.
 */
export function isIdentFirstChar(char) {
  return char === '_' || isXidStart(char.codePointAt(0));
}

/**
 * Whether a character may appear in a raw identifier.
 * @param {string} char - The character.
 * @returns {boolean} True for a raw identifier character.
 */
export function isIdentRawChar(char) {
  const code = char.codePointAt(0);
  return (
    char === '.' || char === '+' || char === '-' || isXidContinue(code)
  );
}

/**
 * Whether a character is a space the parser skips.
 * @param {string} char - The character.
 * @returns {boolean} True for whitespace.
 */
function isWhitespaceChar(char) {
  return ' \t\n\r\u{0b}\u{0c}\u{85}\u{200e}\u{200f}\u{2028}\u{2029}'.includes(char);
}

/**
 * Whether a character is a whitespace a string continuation may skip.
 * @param {string} char - The character.
 * @returns {boolean} True for continuation whitespace.
 */
function isStringContinuationWhitespace(char) {
  return char === ' ' || char === '\t' || char === '\n' || char === '\r';
}

/**
 * Whether a character may be part of an integer literal.
 * @param {string} char - The character.
 * @returns {boolean} True for an integer character.
 */
function isIntChar(char) {
  return /[0-9a-fA-F_]/.test(char);
}

/**
 * Whether a character may be part of a float literal.
 * @param {string} char - The character.
 * @returns {boolean} True for a float character.
 */
function isFloatChar(char) {
  return /[0-9eE.+\-_]/.test(char);
}

/**
 * Decode one hexadecimal digit.
 * @param {string} char - The character.
 * @returns {number} The digit value, or -1 when the character is not a digit.
 */
function decodeHexDigit(char) {
  const code = char.charCodeAt(0);
  if (code >= 0x30 && code <= 0x39) return code - 0x30;
  if (code >= 0x61 && code <= 0x66) return 10 + code - 0x61;
  if (code >= 0x41 && code <= 0x46) return 10 + code - 0x41;
  return -1;
}

/**
 * Describe a character the way Rust's `Debug` does.
 * @param {string} char - The character.
 * @returns {string} The debug text.
 */
function debugChar(char) {
  const code = char.codePointAt(0);
  if (code === 0x09) return `'\\t'`;
  if (code === 0x0a) return `'\\n'`;
  if (code === 0x0d) return `'\\r'`;
  if (code === 0x5c) return `'\\\\'`;
  if (code === 0x27) return `'\\''`;
  if (DEBUG_ESCAPED.has(code)) return `'\\u{${code.toString(16)}}'`;
  return `'${char}'`;
}

/**
 * Describe a string the way Rust's `Debug` does.
 * @param {string} value - The string.
 * @returns {string} The debug text.
 */
function debugString(value) {
  let out = '"';
  for (const char of value) {
    const code = char.codePointAt(0);
    if (code === 0x00) {
      out += '\\0';
    } else if (code === 0x09) {
      out += '\\t';
    } else if (code === 0x0a) {
      out += '\\n';
    } else if (code === 0x0d) {
      out += '\\r';
    } else if (code === 0x5c) {
      out += '\\\\';
    } else if (code === 0x27) {
      out += "\\'";
    } else if (code === 0x22) {
      out += '\\"';
    } else if (DEBUG_ESCAPED.has(code)) {
      out += `\\u{${code.toString(16)}}`;
    } else {
      out += char;
    }
  }
  return `${out}"`;
}

/**
 * The code points that `Debug` escapes, from Rust's `char::escape_debug`.
 * @type {Set<number>}
 */
const DEBUG_ESCAPED = new Set();
for (const [start, end] of [
  [1, 31], [127, 160], [173, 173], [768, 879], [888, 889], [896, 899], [907, 907], [909, 909],
  [930, 930], [1155, 1161], [1328, 1328], [1367, 1368], [1419, 1420], [1424, 1469], [1471, 1471],
]) {
  for (let code = start; code <= end; code++) {
    DEBUG_ESCAPED.add(code);
  }
}

/**
 * An error with a span, the way the `ron` crate reports it.
 */
export class RonError extends Error {
  /**
   * Build an error with the code the `ron` crate reports.
   * @param {string} code - The error code, one of `ErrorCode` or another text.
   */
  constructor(code) {
    super(code);
    /** @type {string} The error code. */
    this.code = code;
    /** @type {string | null} The display text, span included. */
    this.display = null;
  }
}

/**
 * Format a position the way the `ron` crate does.
 * @param {{line: number, col: number}} position - The position.
 * @returns {string} The `line:col` text.
 */
function formatPosition(position) {
  return `${position.line}:${position.col}`;
}

/**
 * The cursor over a RON document, tracking the position before the last
 * whitespace so errors report the right span.
 */
class Cursor {
  constructor() {
    /** @type {number} The current offset, in code points. */
    this.cursor = 0;
    /** @type {number} The offset before the last whitespace. */
    this.preWsCursor = 0;
    /** @type {number} The length of the last whitespace. */
    this.lastWsLen = 0;
  }
}

/**
 * The RON parser, a port of the `ron` crate's `Parser`.
 */
class Parser {
  /**
   * Build a parser over a document.
   * @param {string} src - The document.
   */
  constructor(src) {
    /** @type {string[]} The document's code points. */
    this.chars = [...src];
    /** @type {Cursor} The cursor. */
    this.cursor = new Cursor();
    /** @type {Cursor} The cursor before the last advance. */
    this.prevCursor = new Cursor();
  }

  /**
   * The code points from the cursor on.
   * @returns {string[]} The rest of the document.
   */
  src() {
    return this.chars.slice(this.cursor.cursor);
  }

  /**
   * The rest of the document as text.
   * @returns {string} The text from the cursor on.
   */
  srcText() {
    return this.chars.slice(this.cursor.cursor).join('');
  }

  /**
   * Move the cursor, remembering where it was.
   * @param {number} count - The code points to move by.
   * @returns {void}
   */
  advance(count) {
    this.prevCursor = { ...this.cursor };
    this.cursor.cursor += count;
  }

  /**
   * Set the cursor back to a saved position.
   * @param {Cursor} cursor - The position to return to.
   * @returns {void}
   */
  setCursor(cursor) {
    this.cursor = { ...cursor };
  }

  /**
   * The next character, without moving.
   * @returns {string | null} The character, or null at the end.
   */
  peekChar() {
    return this.cursor.cursor < this.chars.length ? this.chars[this.cursor.cursor] : null;
  }

  /**
   * The next character, or an end-of-input error.
   * @returns {string} The character.
   * @throws {RonError} At the end of the document.
   */
  peekCharOrEof() {
    const char = this.peekChar();
    if (char === null) {
      throw this.error(ErrorCode.EOF);
    }
    return char;
  }

  /**
   * Read the next character, moving the cursor.
   * @returns {string} The character.
   * @throws {RonError} At the end of the document.
   */
  nextChar() {
    const char = this.peekCharOrEof();
    this.cursor.cursor += 1;
    return char;
  }

  /**
   * Whether the document continues with a character.
   * @param {string} char - The character to check.
   * @returns {boolean} True when it does.
   */
  checkChar(char) {
    return this.peekChar() === char;
  }

  /**
   * Whether the document continues with a text.
   * @param {string} text - The text to check.
   * @returns {boolean} True when it does.
   */
  checkStr(text) {
    const rest = this.chars;
    let at = this.cursor.cursor;
    for (const char of text) {
      if (at >= rest.length || rest[at] !== char) {
        return false;
      }
      at += 1;
    }
    return true;
  }

  /**
   * Consume a text when the document continues with it.
   * @param {string} text - The text to consume.
   * @returns {boolean} True when it was consumed.
   */
  consumeStr(text) {
    if (this.checkStr(text)) {
      this.advance([...text].length);
      return true;
    }
    return false;
  }

  /**
   * Consume a character when the document continues with it.
   * @param {string} char - The character to consume.
   * @returns {boolean} True when it was consumed.
   */
  consumeChar(char) {
    if (this.checkChar(char)) {
      this.advance(1);
      return true;
    }
    return false;
  }

  /**
   * The length of the run of characters that pass a test.
   * @param {(char: string) => boolean} test - The test.
   * @param {number} [from] - The offset to start at, relative to the cursor.
   * @returns {number} The length of the run.
   */
  charsWhile(test, from = 0) {
    let count = 0;
    const rest = this.chars;
    let at = this.cursor.cursor + from;
    while (at < rest.length && test(rest[at])) {
      count += 1;
      at += 1;
    }
    return count;
  }

  /**
   * Skip whitespace and comments.
   * @returns {void}
   * @throws {RonError} On an unclosed block comment.
   */
  skipWs() {
    if (
      this.cursor.lastWsLen !== UNCLOSED_LINE &&
      this.cursor.preWsCursor + this.cursor.lastWsLen < this.cursor.cursor
    ) {
      this.cursor.preWsCursor = this.cursor.cursor;
    }
    if (this.cursor.cursor >= this.chars.length) {
      return;
    }
    for (;;) {
      this.advance(this.charsWhile(isWhitespaceChar));
      const comment = this.skipComment();
      if (comment === null) {
        break;
      }
      if (comment === 'unclosed-line') {
        this.cursor.lastWsLen = UNCLOSED_LINE;
        return;
      }
    }
    this.cursor.lastWsLen = this.cursor.cursor - this.cursor.preWsCursor;
  }

  /**
   * Skip one comment when the document continues with one.
   * @returns {string | null} The comment kind, or null for none.
   * @throws {RonError} On an unclosed block comment or missing input.
   */
  skipComment() {
    if (!this.consumeChar('/')) {
      return null;
    }
    const char = this.nextChar();
    if (char === '/') {
      const bytes = this.charsWhile((c) => c !== '\n');
      this.advance(bytes);
      if (this.cursor.cursor >= this.chars.length) {
        return 'unclosed-line';
      }
      return 'line';
    }
    if (char !== '*') {
      throw this.error(`Unexpected char ${debugChar(char)}`);
    }
    let depth = 1;
    while (depth > 0) {
      const run = this.charsWhile((c) => c !== '/' && c !== '*');
      if (this.cursor.cursor >= this.chars.length) {
        throw this.error(ErrorCode.UNCLOSED_BLOCK_COMMENT);
      }
      this.advance(run);
      if (this.consumeStr('/*')) {
        depth += 1;
      } else if (this.consumeStr('*/')) {
        depth -= 1;
      } else {
        try {
          this.nextChar();
        } catch {
          throw this.error(ErrorCode.UNCLOSED_BLOCK_COMMENT);
        }
      }
    }
    return 'block';
  }

  /**
   * Consume a comma with the whitespace around it.
   * @returns {boolean} Whether a comma was consumed.
   * @throws {RonError} On whitespace errors.
   */
  comma() {
    this.skipWs();
    if (this.consumeChar(',')) {
      this.skipWs();
      return true;
    }
    return false;
  }

  /**
   * Whether the document continues with an identifier.
   * @param {string} ident - The identifier to check.
   * @returns {boolean} True when the identifier is next.
   */
  checkIdent(ident) {
    return this.checkStr(ident) && !this.checkIdentOtherChar([...ident].length);
  }

  /**
   * Whether the character after a run continues an identifier.
   * @param {number} index - The offset to check at, relative to the cursor.
   * @returns {boolean} True when the character continues an identifier.
   */
  checkIdentOtherChar(index) {
    const at = this.cursor.cursor + index;
    if (at >= this.chars.length) {
      return false;
    }
    return isXidContinue(this.chars[at].codePointAt(0));
  }

  /**
   * Consume an identifier when the document continues with it.
   * @param {string} ident - The identifier to consume.
   * @returns {boolean} True when it was consumed.
   */
  consumeIdent(ident) {
    if (this.checkIdent(ident)) {
      this.advance([...ident].length);
      return true;
    }
    return false;
  }

  /**
   * Parse an identifier.
   * @returns {string} The identifier.
   * @throws {RonError} When there is no identifier.
   */
  identifier() {
    const first = this.peekCharOrEof();
    if (!isIdentFirstChar(first)) {
      if (isIdentRawChar(first)) {
        const length = this.charsWhile(isIdentRawChar);
        throw this.suggestError(this.src().slice(0, length).join(''));
      }
      throw this.error(ErrorCode.EXPECTED_IDENTIFIER);
    }
    if (
      this.checkStr('b"') ||
      this.checkStr("b'") ||
      this.checkStr('br#') ||
      this.checkStr('br"') ||
      this.checkStr('r"') ||
      this.checkStr('r#"') ||
      this.checkStr('r##')
    ) {
      throw this.error(ErrorCode.EXPECTED_IDENTIFIER);
    }
    let length;
    if (this.checkStr('r#')) {
      const backup = { ...this.cursor };
      this.advance(2);
      const next = this.peekChar();
      if (next === null || !isIdentRawChar(next)) {
        this.setCursor(backup);
        throw this.error(ErrorCode.EXPECTED_IDENTIFIER);
      }
      length = this.charsWhile(isIdentRawChar);
    } else if (first === 'r') {
      const std = this.charsWhile((c) => isXidContinue(c.codePointAt(0)));
      const raw = this.charsWhile(isIdentRawChar);
      if (raw > std) {
        throw this.suggestError(this.src().slice(0, raw).join(''));
      }
      length = std;
    } else {
      const std = 1 + this.charsWhile((c) => isXidContinue(c.codePointAt(0)), 1);
      const raw = this.charsWhile(isIdentRawChar);
      if (raw > std) {
        throw this.suggestError(this.src().slice(0, raw).join(''));
      }
      length = std;
    }
    const ident = this.src().slice(0, length).join('');
    this.advance(length);
    return ident;
  }

  /**
   * Skip an identifier without reporting errors.
   * @returns {string | null} The identifier, or null when there is none.
   */
  skipIdentifier() {
    if (
      this.checkStr('b"') ||
      this.checkStr("b'") ||
      this.checkStr('br#') ||
      this.checkStr('br"') ||
      this.checkStr('r"') ||
      this.checkStr('r#"') ||
      this.checkStr('r##')
    ) {
      return null;
    }
    if (this.checkStr('r#')) {
      const length = this.charsWhile(isIdentRawChar, 2);
      if (length > 0) {
        const ident = this.src().slice(2, 2 + length).join('');
        this.advance(2 + length);
        return ident;
      }
      return null;
    }
    const char = this.peekChar();
    if (char !== null && isIdentFirstChar(char)) {
      const length = 1 + this.charsWhile((c) => isXidContinue(c.codePointAt(0)), 1);
      const ident = this.src().slice(0, length).join('');
      this.advance(length);
      return ident;
    }
    return null;
  }

  /**
   * Parse a boolean.
   * @returns {boolean} The boolean.
   * @throws {RonError} When there is no boolean.
   */
  bool() {
    if (this.consumeIdent('true')) {
      return true;
    }
    if (this.consumeIdent('false')) {
      return false;
    }
    throw this.error(ErrorCode.EXPECTED_BOOLEAN);
  }

  /**
   * Parse an integer for a type, checking its range.
   * @param {string} type - The Rust type name, one of the schema integer kinds.
   * @returns {bigint} The integer.
   * @throws {RonError} When there is no integer or it is out of range.
   */
  integer(type) {
    const startOffset = this.cursor.cursor;
    let isNegative = false;
    const first = this.peekCharOrEof();
    if (first === '+') {
      this.skipNextChar();
    } else if (first === '-') {
      this.skipNextChar();
      isNegative = true;
    } else if (first === 'b' && this.checkStr("b'")) {
      this.advance(2);
      const char = this.nextChar();
      let byte;
      if (char === '\\') {
        const escaped = this.parseEscape(true);
        if (escaped.length !== 1 || escaped.charCodeAt(0) > 0x7f) {
          throw this.error('Unexpected Unicode escape in byte literal');
        }
        byte = escaped.charCodeAt(0);
      } else if (char.length === 1 && char.charCodeAt(0) < 0x80) {
        byte = char.charCodeAt(0);
      } else {
        throw this.error(ErrorCode.EXPECTED_BYTE_LITERAL);
      }
      if (!this.consumeChar("'")) {
        throw this.error(ErrorCode.EXPECTED_BYTE_LITERAL);
      }
      return this.checkIntegerRange(BigInt(byte), type);
    }
    const sign = isNegative ? -1n : 1n;
    let base = 10;
    if (this.consumeStr('0b')) {
      base = 2;
    } else if (this.consumeStr('0o')) {
      base = 8;
    } else if (this.consumeStr('0x')) {
      base = 16;
    }
    const numBytes = this.charsWhile(isIntChar);
    if (this.src()[numBytes] === 'i' || this.src()[numBytes] === 'u') {
      const intCursor = { ...this.cursor };
      this.advance(numBytes);
      const suffixMatch = this.src().join('').match(/^(i8|i16|i32|i64|u8|u16|u32|u64)/);
      if (suffixMatch !== null) {
        const suffix = suffixMatch[0];
        this.advance([...suffix].length);
        const suffixEnd = this.cursor.cursor;
        const literal = this.chars.slice(startOffset, suffixEnd).join('');
        this.setCursor(intCursor);
        let value;
        try {
          value = this.parseInteger(sign, base, suffix);
        } catch (error) {
          if (
            error instanceof RonError &&
            (error.code === ErrorCode.UNDERSCORE_AT_BEGINNING ||
              error.code.startsWith('Invalid digit '))
          ) {
            throw error;
          }
          this.skipIdentifier();
          throw error;
        }
        this.skipIdentifier();
        if (type !== null && suffix !== integerAlias(type)) {
          const bits = integerBits(type);
          const signed = type.startsWith('u') ? 'unsigned' : 'signed';
          throw this.error(
            `Expected an ${bits}-bit ${signed} integer but found ${literal} instead`,
          );
        }
        return value;
      }
      this.setCursor(intCursor);
    }
    return this.parseInteger(sign, base, type === null ? 'i64' : type);
  }

  /**
   * Read the digits of an integer and check them against a type.
   * @param {bigint} sign - The sign of the integer.
   * @param {number} base - The base of the digits.
   * @param {string} type - The Rust type name the digits must fit.
   * @returns {bigint} The integer.
   * @throws {RonError} When there is no integer or it is out of range.
   */
  parseInteger(sign, base, type) {
    const numBytes = this.charsWhile(isIntChar);
    if (numBytes === 0) {
      throw this.error(ErrorCode.EXPECTED_INTEGER);
    }
    if (this.checkChar('_')) {
      throw this.error(ErrorCode.UNDERSCORE_AT_BEGINNING);
    }
    const digits = this.src().slice(0, numBytes).join('');
    const value = this.parseIntegerDigits(digits, base, sign);
    return this.checkIntegerRange(value, type);
  }

  /**
   * Turn digits in a base into an integer, moving the cursor past them.
   * @param {string} digits - The digits, underscores included.
   * @param {number} base - The base.
   * @param {bigint} sign - The sign.
   * @returns {bigint} The integer.
   * @throws {RonError} On an invalid digit.
   */
  parseIntegerDigits(digits, base, sign) {
    let value = 0n;
    let consumed = 0;
    for (const char of digits) {
      if (char === '_') {
        consumed += 1;
        continue;
      }
      const digit = decodeHexDigit(char);
      if (digit < 0 || digit >= base) {
        this.advance(consumed);
        throw this.error(`Invalid digit ${debugChar(char)} for base ${base} integers`);
      }
      consumed += char.length;
      value = value * BigInt(base) + BigInt(digit);
    }
    this.advance(digits.length);
    return sign * value;
  }

  /**
   * Check an integer against the range of a type.
   * @param {bigint} value - The integer.
   * @param {string} type - The Rust type name.
   * @returns {bigint} The integer.
   * @throws {RonError} When the integer is out of range.
   */
  checkIntegerRange(value, type) {
    const [min, max] = SCALAR_RANGES[type];
    if (value < min || value > max) {
      throw this.error(ErrorCode.INTEGER_OUT_OF_BOUNDS);
    }
    return value;
  }

  /**
   * Skip the next character, moving the cursor without a trace.
   * @returns {void}
   */
  skipNextChar() {
    this.peekCharOrEof();
    this.cursor.cursor += 1;
  }

  /**
   * Parse a float.
   * @returns {number} The float.
   * @throws {RonError} When there is no float.
   */
  float() {
    for (const [literal, value] of [
      ['inf', Infinity],
      ['+inf', Infinity],
      ['-inf', -Infinity],
      ['NaN', NaN],
      ['+NaN', NaN],
      ['-NaN', NaN],
    ]) {
      if (this.consumeIdent(literal)) {
        return value;
      }
      for (const suffix of ['f32', 'f64']) {
        if (this.checkStr(literal + suffix) && !this.checkIdentOtherChar([...(literal + suffix)].length)) {
          this.advance([...(literal + suffix)].length);
          return value;
        }
      }
    }
    const rawBytes = this.charsWhile(isFloatChar);
    const src = this.src().slice(0, rawBytes).join('');
    const dot = src.indexOf('..');
    const numBytes = dot >= 0 ? dot : rawBytes;
    if (numBytes === 0) {
      throw this.error(ErrorCode.EXPECTED_FLOAT);
    }
    if (this.checkChar('_')) {
      throw this.error(ErrorCode.UNDERSCORE_AT_BEGINNING);
    }
    let text = '';
    let allowUnderscore = false;
    const chars = this.src().slice(0, numBytes);
    for (const char of chars) {
      if (char === '_') {
        if (!allowUnderscore) {
          throw this.error(ErrorCode.FLOAT_UNDERSCORE);
        }
        continue;
      }
      if (/[0-9eE]/.test(char)) {
        allowUnderscore = true;
      } else if (char === '.') {
        allowUnderscore = false;
      }
      text += char;
    }
    if (this.src()[numBytes] === 'f') {
      const backup = { ...this.cursor };
      this.advance(numBytes);
      for (const suffix of ['f32', 'f64']) {
        if (this.consumeIdent(suffix)) {
          const value = Number(text);
          if (Number.isNaN(value)) {
            throw this.error(ErrorCode.EXPECTED_FLOAT);
          }
          return suffix === 'f32' ? roundToF32(value) : value;
        }
      }
      this.setCursor(backup);
    }
    const value = Number(text);
    if (Number.isNaN(value)) {
      throw this.error(ErrorCode.EXPECTED_FLOAT);
    }
    this.advance(numBytes);
    return value;
  }

  /**
   * Parse a string.
   * @returns {string} The string.
   * @throws {RonError} When there is no string.
   */
  string() {
    if (this.consumeChar('"')) {
      return this.escapedString();
    }
    if (this.consumeChar('r')) {
      return this.rawString();
    }
    throw this.error(ErrorCode.EXPECTED_STRING);
  }

  /**
   * Parse the rest of an escaped string.
   * @returns {string} The string.
   * @throws {RonError} On an invalid escape or missing quote.
   */
  escapedString() {
    const rest = this.chars.slice(this.cursor.cursor);
    const strEnd = rest.indexOf('"');
    if (strEnd < 0) {
      throw this.error(ErrorCode.EXPECTED_STRING_END);
    }
    const escape = rest.slice(0, strEnd).indexOf('\\');
    if (escape < 0) {
      const text = rest.slice(0, strEnd).join('');
      this.advance(strEnd + 1);
      return text;
    }
    let out = rest.slice(0, escape).join('');
    let i = escape;
    for (;;) {
      this.advance(i + 1);
      if (!this.consumeStringContinuation()) {
        out += this.parseEscape(false);
      }
      const src = this.chars.slice(this.cursor.cursor);
      const next = src.findIndex((char) => char === '"' || char === '\\');
      if (next < 0) {
        throw this.error(ErrorCode.EXPECTED_STRING_END);
      }
      out += src.slice(0, next).join('');
      if (src[next] === '\\') {
        i = next;
        continue;
      }
      this.advance(next + 1);
      return out;
    }
  }

  /**
   * Consume a string continuation after its backslash.
   * @returns {boolean} Whether a continuation was consumed.
   * @throws {RonError} At the end of the document.
   */
  consumeStringContinuation() {
    let length = 0;
    if (this.checkStr('\r\n')) {
      length = 2;
    } else if (this.checkChar('\n')) {
      length = 1;
    } else {
      return false;
    }
    this.advance(length);
    const whitespace = this.charsWhile(isStringContinuationWhitespace);
    this.advance(whitespace);
    return true;
  }

  /**
   * Parse the rest of a raw string.
   * @returns {string} The string.
   * @throws {RonError} On a missing quote or end marker.
   */
  rawString() {
    const hashes = this.charsWhile((c) => c === '#');
    this.advance(hashes);
    if (!this.consumeChar('"')) {
      throw this.error(ErrorCode.EXPECTED_STRING);
    }
    const ending = '"' + '#'.repeat(hashes);
    const at = this.chars.slice(this.cursor.cursor).join('').indexOf(ending);
    if (at < 0) {
      throw this.error(ErrorCode.EXPECTED_STRING_END);
    }
    const text = this.chars.slice(this.cursor.cursor, this.cursor.cursor + at).join('');
    this.advance(at + [...ending].length);
    return text;
  }

  /**
   * Parse one escape sequence.
   * @param {boolean} isChar - Whether the escape is in a character literal.
   * @returns {string} The escaped text.
   * @throws {RonError} On an invalid escape.
   */
  parseEscape(isChar) {
    const char = this.nextChar();
    switch (char) {
      case "'":
        return "'";
      case '"':
        return '"';
      case '\\':
        return '\\';
      case 'n':
        return '\n';
      case 'r':
        return '\r';
      case 't':
        return '\t';
      case '0':
        return '\0';
      case 'x': {
        const first = this.decodeAsciiEscape();
        if (first < 0x80) {
          return String.fromCharCode(first);
        }
        if (isChar) {
          throw this.error('Not a valid byte-escaped Unicode character');
        }
        let bytes = [first];
        for (let i = 1; i < 4; i++) {
          if (!this.consumeStr('\\x')) {
            throw this.error('Not a valid byte-escaped Unicode character');
          }
          bytes.push(this.decodeAsciiEscape());
          if (bytes[0] >= 0xc0 && bytes[0] < 0xe0 && bytes.length === 2) {
            return String.fromCharCode(((bytes[0] & 0x1f) << 6) | (bytes[1] & 0x3f));
          }
          if (bytes[0] >= 0xe0 && bytes[0] < 0xf0 && bytes.length === 3) {
            return String.fromCharCode(
              ((bytes[0] & 0x0f) << 12) | ((bytes[1] & 0x3f) << 6) | (bytes[2] & 0x3f),
            );
          }
          if (bytes[0] >= 0xf0 && bytes.length === 4) {
            const point =
              ((bytes[0] & 0x07) << 18) |
              ((bytes[1] & 0x3f) << 12) |
              ((bytes[2] & 0x3f) << 6) |
              (bytes[3] & 0x3f);
            return String.fromCodePoint(point);
          }
        }
        throw this.error('Not a valid byte-escaped Unicode character');
      }
      case 'u': {
        if (!this.consumeChar('{')) {
          throw this.error('Missing { in Unicode escape');
        }
        let value = 0;
        let digits = 0;
        while (digits < 6) {
          const byte = this.peekCharOrEof();
          if (byte === '}') {
            break;
          }
          this.advance(1);
          digits += 1;
          const digit = decodeHexDigit(byte);
          if (digit < 0) {
            throw this.error('Non-hex digit found');
          }
          value = value * 16 + digit;
        }
        if (digits === 0) {
          throw this.error('Expected 1-6 digits, got 0 digits in Unicode escape');
        }
        if (!this.consumeChar('}')) {
          throw this.error('No } at the end of Unicode escape');
        }
        if (value > 0x10ffff || (value >= 0xd800 && value <= 0xdfff)) {
          throw this.error('Not a valid Unicode-escaped character');
        }
        return String.fromCodePoint(value);
      }
      default:
        throw this.error('Unknown escape character');
    }
  }

  /**
   * Parse two hexadecimal digits of an escape.
   * @returns {number} The byte.
   * @throws {RonError} On a non-hex digit.
   */
  decodeAsciiEscape() {
    let value = 0;
    for (let i = 0; i < 2; i++) {
      const char = this.nextChar();
      const digit = decodeHexDigit(char);
      if (digit < 0) {
        throw this.error('Non-hex digit found');
      }
      value = value * 16 + digit;
    }
    return value;
  }

  /**
   * Build the error of an identifier that needs its raw form.
   * @param {string} ident - The identifier found.
   * @returns {RonError} The error.
   */
  suggestError(ident) {
    const error = this.error(
      `Found invalid std identifier ${debugString(ident)}, try the raw identifier \`r#${ident}\` instead`,
    );
    error.found = ident;
    return error;
  }

  /**
   * Whether a character can start a number.
   * @returns {boolean} True when a number follows.
   */
  checkNumberStart() {
    const char = this.peekChar();
    if (char === null) {
      return false;
    }
    if ('0123456789+-.'.includes(char)) {
      return true;
    }
    return char === 'b' && this.checkStr("b'");
  }

  /**
   * Whether the bytes from the cursor are a float, the crate's
   * `next_bytes_is_float`: a float when the float characters reach further
   * than the integer characters.
   * @returns {boolean} True when a float follows.
   */
  nextBytesIsFloat() {
    const char = this.peekChar();
    if (char === null) {
      return false;
    }
    const skip = char === '+' || char === '-' ? 1 : 0;
    const rawFloatLen = this.charsWhile(isFloatChar, skip);
    const floatRun = this.src().slice(skip, skip + rawFloatLen).join('');
    const dot = floatRun.indexOf('..');
    const validFloatLen = dot >= 0 ? Math.min(dot, rawFloatLen) : rawFloatLen;
    const validIntLen = this.charsWhile(isIntChar, skip);
    return validFloatLen > validIntLen;
  }

  /**
   * Parse a character literal.
   * @returns {string} The character.
   * @throws {RonError} When there is no character literal.
   */
  charLiteral() {
    if (!this.consumeChar("'")) {
      throw this.error(ErrorCode.EXPECTED_CHAR);
    }
    let char = this.nextChar();
    if (char === '\\') {
      char = this.parseEscape(true);
    }
    if (!this.consumeChar("'")) {
      throw this.error(ErrorCode.EXPECTED_CHAR);
    }
    return char;
  }

  /**
   * Parse a byte string, the `b"..."` form.
   * @returns {string} The text of the bytes.
   * @throws {RonError} When there is no byte string.
   */
  byteString() {
    if (this.checkStr("b'")) {
      this.advance(2);
      const char = this.nextChar();
      if (char === '\\') {
        this.parseEscape(false);
      }
      if (!this.consumeChar("'")) {
        throw this.error(ErrorCode.EXPECTED_BYTE_LITERAL);
      }
      return '';
    }
    if (!this.consumeChar('b')) {
      throw this.error(ErrorCode.EXPECTED_BYTE_STRING);
    }
    const raw = this.consumeChar('r');
    const hashes = this.charsWhile((c) => c === '#');
    this.advance(hashes);
    if (!this.consumeChar('"')) {
      throw this.error(ErrorCode.EXPECTED_BYTE_STRING);
    }
    if (raw) {
      const ending = '"' + '#'.repeat(hashes);
      const text = this.chars.slice(this.cursor.cursor).join('');
      const at = text.indexOf(ending);
      if (at < 0) {
        throw this.error(ErrorCode.EXPECTED_STRING_END);
      }
      this.advance(at + [...ending].length);
      return text.slice(0, at);
    }
    let out = '';
    for (;;) {
      const char = this.peekCharOrEof();
      if (char === '"') {
        this.advance(1);
        return out;
      }
      if (char === '\\') {
        this.advance(1);
        if (this.consumeStringContinuation()) {
          continue;
        }
        out += this.parseEscape(false);
        continue;
      }
      out += char;
      this.advance(1);
    }
  }

  /**
   * Build an error for the code the `ron` crate reports.
   * @param {string} code - The error code.
   * @returns {RonError} The error.
   */
  error(code) {
    return new RonError(code);
  }

  /**
   * Build the spanned display text of an error, from where the parser's
   * cursor is now.
   * @param {RonError} error - The error to span.
   * @returns {string} The display text.
   */
  spanError(error) {
    const start = this.positionAt(this.prevCursor.cursor);
    const end = this.positionAt(this.cursor.cursor);
    if (start.line === end.line && start.col === end.col) {
      return `${formatPosition(start)}: ${error.code}`;
    }
    return `${formatPosition(start)}-${formatPosition(end)}: ${error.code}`;
  }

  /**
   * The position of a cursor offset.
   * @param {number} offset - The offset, in code points.
   * @returns {{line: number, col: number}} The position.
   */
  positionAt(offset) {
    let line = 1;
    let col = 1;
    for (let i = 0; i < offset && i < this.chars.length; i++) {
      if (this.chars[i] === '\n') {
        line += 1;
        col = 1;
      } else {
        col += 1;
      }
    }
    return { line, col };
  }
}

/**
 * The marker for whitespace that ends in an unclosed line comment.
 * @type {number}
 */
const UNCLOSED_LINE = Number.MAX_SAFE_INTEGER;

/**
 * The suffix type a schema type parses as, `isize` standing for `i64`.
 * @param {string} type - The schema type name.
 * @returns {string} The type the literal is parsed as.
 */
function integerAlias(type) {
  if (type === 'isize') return 'i64';
  if (type === 'usize') return 'u64';
  return type;
}

/**
 * The bit width the error text of an integer type reports.
 * @param {string} type - The schema type name.
 * @returns {number} The bit width.
 */
function integerBits(type) {
  const alias = integerAlias(type);
  return Number(alias.slice(1));
}

/**
 * Deserialize a RON document against a schema.
 * @param {string} text - The document.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {unknown} The decoded value.
 * @throws {RonError} When the document does not decode.
 */
export function parse(text, schema) {
  const parser = new Parser(text);
  try {
    parser.skipWs();
    // The document may start with attributes, which the crate accepts.
    for (;;) {
      const attribute = readAttribute(parser);
      if (attribute === null) {
        break;
      }
      parser.skipWs();
    }
    const deserializer = new Deserializer(parser);
    const value = deserializer.deserialize(schema);
    parser.skipWs();
    if (parser.cursor.cursor < parser.chars.length) {
      throw parser.error(ErrorCode.TRAILING_CHARACTERS);
    }
    return value;
  } catch (error) {
    if (error instanceof RonError) {
      error.display = parser.spanError(error);
    }
    throw error;
  }
}

/**
 * Read one document attribute, like `#![enable(unwrap_newtypes)]`.
 * @param {Parser} parser - The parser.
 * @returns {string | null} The attribute, or null when there is none.
 * @throws {RonError} On a malformed attribute.
 */
function readAttribute(parser) {
  if (!parser.checkChar('#')) {
    return null;
  }
  if (!(parser.consumeStr('#') && parser.consumeStr('!') && parser.consumeStr('['))) {
    throw parser.error(ErrorCode.EXPECTED_ATTRIBUTE);
  }
  parser.skipWs();
  if (parser.consumeIdent('enable')) {
    parser.skipWs();
    if (!parser.consumeStr('(')) {
      throw parser.error(ErrorCode.EXPECTED_ATTRIBUTE);
    }
    parser.skipWs();
    for (;;) {
      const ident = parser.identifier();
      if (!EXTENSIONS.has(ident)) {
        throw parser.error(`No RON extension named \`${ident}\``);
      }
      const comma = parser.comma();
      if (!comma || !parser.checkIdentOtherChar(0)) {
        break;
      }
    }
    parser.skipWs();
    if (!(parser.consumeStr(')') && parser.consumeStr(']'))) {
      throw parser.error(ErrorCode.EXPECTED_ATTRIBUTE_END);
    }
    return 'extensions';
  }
  if (parser.consumeIdent('type') || parser.consumeIdent('schema')) {
    parser.skipWs();
    if (!parser.consumeStr('=')) {
      throw parser.error(ErrorCode.EXPECTED_ATTRIBUTE);
    }
    parser.skipWs();
    parser.string();
    parser.skipWs();
    if (!parser.consumeStr(']')) {
      throw parser.error(ErrorCode.EXPECTED_ATTRIBUTE_END);
    }
    return 'ignored';
  }
  throw parser.error(ErrorCode.EXPECTED_ATTRIBUTE);
}

/**
 * The extensions the crate knows by name.
 * @type {Set<string>}
 */
const EXTENSIONS = new Set([
  'unwrap_newtypes',
  'unwrap_variant_newtypes',
  'implicit_some',
  'explicit_struct_names',
  'prefer_shorter_floats',
]);

/**
 * The deserializer walking a document for a schema, a port of the `ron`
 * crate's `Deserializer` for the types our schemas stand for.
 */
class Deserializer {
  /**
   * Build a deserializer over a parser.
   * @param {Parser} parser - The parser.
   */
  constructor(parser) {
    /** @type {Parser} The parser. */
    this.parser = parser;
    /** @type {number} The remaining recursion budget. */
    this.recursionLimit = 128;
  }

  /**
   * Deserialize a value for a schema.
   * @param {import('../schema.js').Schema} schema - The schema.
   * @returns {unknown} The value.
   * @throws {RonError} When the value does not decode.
   */
  deserialize(schema) {
    return this.deserializeInner(schema);
  }

  /**
   * Run a deserialization inside the recursion limit.
   * @template T
   * @param {() => T} walk - The walk to guard.
   * @returns {T} The walk's result.
   * @throws {RonError} When the limit is exceeded.
   */
  guarded(walk) {
    if (this.recursionLimit === 0) {
      throw this.parser.error(ErrorCode.EXCEEDED_RECURSION_LIMIT);
    }
    this.recursionLimit -= 1;
    try {
      return walk();
    } finally {
      this.recursionLimit += 1;
    }
  }

  /**
   * Deserialize a value for a schema, without the guard.
   * @param {import('../schema.js').Schema} schema - The schema.
   * @returns {unknown} The value.
   * @throws {RonError} When the value does not decode.
   */
  deserializeInner(schema) {
    switch (schema.type) {
      case 'bool':
        return this.parser.bool();
      case 'string': {
        const value = this.parser.string();
        return value;
      }
      case 'f32':
      case 'f64': {
        const value = this.parser.float();
        return schema.type === 'f32' ? roundToF32(value) : value;
      }
      case 'option':
        return this.deserializeOption(schema);
      case 'vec':
        return this.deserializeSeq(schema);
      case 'map':
        return this.deserializeMap(schema);
      case 'struct':
        return this.deserializeStruct(schema);
      default: {
        const value = this.parser.integer(schema.type);
        return Number.isSafeInteger(Number(value)) ? Number(value) : value;
      }
    }
  }

  /**
   * Deserialize an option.
   * @param {import('../schema.js').Schema} schema - The option's schema.
   * @returns {unknown} The value.
   * @throws {RonError} When the option does not decode.
   */
  deserializeOption(schema) {
    const parser = this.parser;
    if (parser.consumeIdent('None')) {
      return null;
    }
    if (parser.consumeIdent('Some')) {
      parser.skipWs();
      if (!parser.consumeChar('(')) {
        throw parser.error(ErrorCode.EXPECTED_OPTION);
      }
      parser.skipWs();
      const value = this.guarded(() => this.deserializeInner(schema.inner));
      parser.comma();
      if (!parser.consumeChar(')')) {
        throw parser.error(ErrorCode.EXPECTED_OPTION_END);
      }
      return value;
    }
    throw parser.error(ErrorCode.EXPECTED_OPTION);
  }

  /**
   * Deserialize a sequence.
   * @param {import('../schema.js').Schema} schema - The sequence's schema.
   * @returns {unknown[]} The elements.
   * @throws {RonError} When the sequence does not decode.
   */
  deserializeSeq(schema) {
    const parser = this.parser;
    if (!parser.consumeChar('[')) {
      throw parser.error(ErrorCode.EXPECTED_ARRAY);
    }
    const items = [];
    let hadComma = true;
    this.guarded(() => {
      for (;;) {
        const hasElement = this.hasElement(hadComma, ']');
        if (!hasElement) {
          return;
        }
        items.push(this.guarded(() => this.deserializeInner(schema.inner)));
        hadComma = parser.comma();
      }
    });
    parser.skipWs();
    if (!parser.consumeChar(']')) {
      throw parser.error(ErrorCode.EXPECTED_ARRAY_END);
    }
    return items;
  }

  /**
   * Deserialize a map.
   * @param {import('../schema.js').Schema} schema - The map's schema.
   * @returns {Object} The map.
   * @throws {RonError} When the map does not decode.
   */
  deserializeMap(schema) {
    const parser = this.parser;
    if (!parser.consumeChar('{')) {
      throw parser.error(ErrorCode.EXPECTED_MAP);
    }
    /** @type {[string, unknown][]} */
    const entries = [];
    let hadComma = true;
    this.guarded(() => {
      for (;;) {
        const hasElement = this.hasElement(hadComma, '}');
        if (!hasElement) {
          return;
        }
        const key = this.guarded(() => this.deserializeInner({ type: 'string' }));
        parser.skipWs();
        if (!parser.consumeChar(':')) {
          throw parser.error(ErrorCode.EXPECTED_MAP_COLON);
        }
        parser.skipWs();
        const value = this.guarded(() => this.deserializeInner(schema.inner));
        entries.push([key, value]);
        hadComma = parser.comma();
      }
    });
    parser.skipWs();
    if (!parser.consumeChar('}')) {
      throw parser.error(ErrorCode.EXPECTED_MAP_END);
    }
    return entriesToMap(entries);
  }

  /**
   * Deserialize a struct.
   * @param {import('../schema.js').Schema} schema - The struct's schema.
   * @returns {Object} The struct.
   * @throws {RonError} When the struct does not decode.
   */
  deserializeStruct(schema) {
    const parser = this.parser;
    this.consumeStructName(schema.name);
    parser.skipWs();
    if (!parser.consumeChar('(')) {
      throw parser.error(namedStructLike(schema.name));
    }
    const fields = Object.keys(schema.fields);
    /** @type {Object} */
    const result = {};
    const seen = new Set();
    let hadComma = true;
    this.guarded(() => {
      this.deserializeStructFields(schema, fields, result, seen);
    });
    for (const field of fields) {
      if (!seen.has(field)) {
        if (schema.fields[field].type === 'option') {
          result[field] = null;
          continue;
        }
        throw parser.error(
          `Unexpected missing field named ${identifierText(field)} in ${identifierText(schema.name)}`,
        );
      }
    }
    parser.skipWs();
    if (!parser.consumeChar(')')) {
      throw parser.error(ErrorCode.EXPECTED_STRUCT_LIKE_END);
    }
    return result;
  }

  /**
   * Read the fields of a struct body, inside the recursion guard.
   * @param {import('../schema.js').Schema} schema - The struct's schema.
   * @param {string[]} fields - The field names.
   * @param {Object} result - The value built so far.
   * @param {Set<string>} seen - The fields already read.
   * @returns {void}
   * @throws {RonError} When the body does not decode.
   */
  deserializeStructFields(schema, fields, result, seen) {
    const parser = this.parser;
    let hadComma = true;
    for (;;) {
      const hasElement = this.hasElement(hadComma, ')');
      if (!hasElement) {
        return;
      }
      const field = this.guarded(() => parser.identifier());
      if (!fields.includes(field)) {
        // The derived visitor ignores fields it does not know.
        parser.skipWs();
        if (!parser.consumeChar(':')) {
          throw parser.error(ErrorCode.EXPECTED_MAP_COLON);
        }
        parser.skipWs();
        this.guarded(() => this.skipAny());
        hadComma = parser.comma();
        continue;
      }
      if (seen.has(field)) {
        throw parser.error(
          `Unexpected duplicate field named ${identifierText(field)} in ${identifierText(schema.name)}`,
        );
      }
      seen.add(field);
      parser.skipWs();
      if (!parser.consumeChar(':')) {
        throw parser.error(ErrorCode.EXPECTED_MAP_COLON);
      }
      parser.skipWs();
      const value = this.guarded(() => this.deserializeInner(schema.fields[field]));
      result[field] = value;
      hadComma = parser.comma();
    }
  }

  /**
   * Consume the name of a struct, checking it against the expected one.
   * @param {string} name - The expected struct name.
   * @returns {boolean} Whether a name was consumed.
   * @throws {RonError} When the name does not match.
   */
  consumeStructName(name) {
    const parser = this.parser;
    if (!parser.checkIdentOtherChar(0)) {
      return false;
    }
    let found;
    try {
      found = parser.identifier();
    } catch (error) {
      if (error instanceof RonError && error.found !== undefined && error.found === name) {
        throw error;
      }
      throw parser.error(namedStructLike(name));
    }
    if (name.length === 0) {
      throw parser.error(namedStructLike(name));
    }
    if (found !== name) {
      throw parser.error(
        `Expected struct ${identifierText(name)} but found ${identifierText(found)}`,
      );
    }
    return true;
  }

  /**
   * Skip a value of any type, the `deserialize_any` the derived visitors use
   * for fields they ignore.
   * @returns {void}
   * @throws {RonError} When the value does not parse.
   */
  skipAny() {
    const parser = this.parser;
    if (parser.consumeIdent('true') || parser.consumeIdent('false')) {
      return;
    }
    if (parser.consumeIdent('Some')) {
      parser.skipWs();
      if (!parser.consumeChar('(')) {
        throw parser.error(ErrorCode.EXPECTED_OPTION);
      }
      parser.skipWs();
      this.guarded(() => this.skipAny());
      parser.comma();
      if (!parser.consumeChar(')')) {
        throw parser.error(ErrorCode.EXPECTED_OPTION_END);
      }
      return;
    }
    if (parser.consumeIdent('None')) {
      return;
    }
    if (parser.consumeStr('()')) {
      return;
    }
    if (
      parser.consumeIdent('inf') ||
      parser.consumeIdent('inff32') ||
      parser.consumeIdent('inff64') ||
      parser.consumeIdent('NaN') ||
      parser.consumeIdent('NaNf32') ||
      parser.consumeIdent('NaNf64')
    ) {
      return;
    }
    const ident = parser.skipIdentifier();
    if (ident !== null) {
      parser.skipWs();
      this.skipAnyStruct();
      return;
    }
    const char = parser.peekCharOrEof();
    switch (char) {
      case '(':
        this.skipAnyStruct();
        return;
      case '[':
        this.skipAnySeq();
        return;
      case '{':
        this.skipAnyMap();
        return;
      case '"':
      case 'r':
        parser.string();
        return;
      case "'":
        parser.charLiteral();
        return;
      case 'b':
        parser.byteString();
        return;
      default: {
        if (!'0123456789+-.'.includes(char)) {
          throw parser.error(`Unexpected char ${debugChar(char)}`);
        }
        this.skipAnyNumber();
      }
    }
  }

  /**
   * Skip a struct or tuple value, deciding between the two the way the crate's
   * `check_struct_type` does.
   * @returns {void}
   * @throws {RonError} When the value does not parse.
   */
  skipAnyStruct() {
    const parser = this.parser;
    if (!parser.consumeChar('(')) {
      // A struct name alone is a unit value.
      return;
    }
    parser.skipWs();
    if (parser.checkChar(')')) {
      parser.consumeChar(')');
      return;
    }
    const backup = { ...parser.cursor };
    const ident = parser.skipIdentifier();
    if (ident !== null) {
      parser.skipWs();
      if (parser.checkChar(':')) {
        // A struct with named fields, guarded like `handle_struct_after_name`.
        let hadComma = true;
        this.guarded(() => {
          for (;;) {
            const hasElement = this.hasElement(hadComma, ')');
            if (!hasElement) {
              return;
            }
            parser.identifier();
            parser.skipWs();
            if (!parser.consumeChar(':')) {
              throw parser.error(ErrorCode.EXPECTED_MAP_COLON);
            }
            parser.skipWs();
            this.guarded(() => this.skipAny());
            hadComma = parser.comma();
          }
        });
        parser.skipWs();
        if (!parser.consumeChar(')')) {
          throw parser.error(ErrorCode.EXPECTED_STRUCT_LIKE_END);
        }
        return;
      }
      parser.setCursor(backup);
    }
    // A tuple of values, guarded like `deserialize_tuple`.
    let hadComma = true;
    this.guarded(() => {
      for (;;) {
        const hasElement = this.hasElement(hadComma, ')');
        if (!hasElement) {
          return;
        }
        this.guarded(() => this.skipAny());
        hadComma = parser.comma();
      }
    });
    parser.skipWs();
    if (!parser.consumeChar(')')) {
      throw parser.error(ErrorCode.EXPECTED_STRUCT_LIKE_END);
    }
  }

  /**
   * Skip a sequence value.
   * @returns {void}
   * @throws {RonError} When the value does not parse.
   */
  skipAnySeq() {
    const parser = this.parser;
    if (!parser.consumeChar('[')) {
      throw parser.error(ErrorCode.EXPECTED_ARRAY);
    }
    let hadComma = true;
    this.guarded(() => {
      for (;;) {
        const hasElement = this.hasElement(hadComma, ']');
        if (!hasElement) {
          return;
        }
        this.guarded(() => this.skipAny());
        hadComma = parser.comma();
      }
    });
    parser.skipWs();
    if (!parser.consumeChar(']')) {
      throw parser.error(ErrorCode.EXPECTED_ARRAY_END);
    }
  }

  /**
   * Skip a map value, whose keys and values are of any type.
   * @returns {void}
   * @throws {RonError} When the value does not parse.
   */
  skipAnyMap() {
    const parser = this.parser;
    if (!parser.consumeChar('{')) {
      throw parser.error(ErrorCode.EXPECTED_MAP);
    }
    let hadComma = true;
    this.guarded(() => {
      for (;;) {
        const hasElement = this.hasElement(hadComma, '}');
        if (!hasElement) {
          return;
        }
        this.guarded(() => this.skipAny());
        parser.skipWs();
        if (!parser.consumeChar(':')) {
          throw parser.error(ErrorCode.EXPECTED_MAP_COLON);
        }
        parser.skipWs();
        this.guarded(() => this.skipAny());
        hadComma = parser.comma();
      }
    });
    parser.skipWs();
    if (!parser.consumeChar('}')) {
      throw parser.error(ErrorCode.EXPECTED_MAP_END);
    }
  }

  /**
   * Skip a number, which may be an integer that overflows and so is read as a
   * float, or carry a range like `1..2`.
   * @returns {void}
   * @throws {RonError} When the number does not parse.
   */
  skipAnyNumber() {
    const parser = this.parser;
    if (
      parser.consumeIdent('inf') ||
      parser.consumeIdent('inff32') ||
      parser.consumeIdent('inff64') ||
      parser.consumeIdent('NaN') ||
      parser.consumeIdent('NaNf32') ||
      parser.consumeIdent('NaNf64')
    ) {
      return;
    }
    if (parser.nextBytesIsFloat()) {
      parser.float();
    } else {
      const backup = { ...parser.cursor };
      let integerError = null;
      let integerCursor = null;
      try {
        parser.integer(null);
      } catch (error) {
        integerError = error;
        integerCursor = { ...parser.cursor };
      }
      if (integerError !== null) {
        // An integer that does not fit is read as a float instead, and the
        // cursor returns to where the integer failed when it does not.
        parser.setCursor(backup);
        let floatError = null;
        try {
          parser.float();
        } catch (error) {
          floatError = error;
        }
        if (floatError !== null || parser.cursor.cursor < integerCursor.cursor) {
          parser.setCursor(integerCursor);
          throw integerError;
        }
      }
    }
    if (parser.consumeStr('..=')) {
      this.skipAnyNumber();
      return;
    }
    if (parser.consumeStr('..')) {
      if (parser.checkNumberStart()) {
        this.skipAnyNumber();
      }
    }
  }

  /**
   * Check whether a compound has another member, the `CommaSeparated`
   * protocol of the `ron` crate.
   * @param {boolean} hadComma - Whether the last member was followed by a comma.
   * @param {string} terminator - The character that closes the compound.
   * @returns {boolean} True when another member follows.
   * @throws {RonError} When a member is neither followed by a comma nor closed.
   */
  hasElement(hadComma, terminator) {
    const parser = this.parser;
    parser.skipWs();
    const isTerminator = parser.checkChar(terminator);
    if (hadComma) {
      return !isTerminator;
    }
    if (!isTerminator) {
      throw parser.error(ErrorCode.EXPECTED_COMMA);
    }
    return false;
  }
}

/**
 * Build a map from its entries, sorted by the UTF-8 order of the keys.
 * @param {[string, unknown][]} entries - The entries.
 * @returns {Object} The map.
 */
function entriesToMap(entries) {
  const sorted = [...entries].sort(([a], [b]) => compareBytes(a, b));
  /** @type {Object} */
  const out = {};
  for (const [key, value] of sorted) {
    out[key] = value;
  }
  return out;
}

/**
 * Compare two strings by the order of their code points.
 * @param {string} a - The first string.
 * @param {string} b - The second string.
 * @returns {number} The order of the strings.
 */
function compareBytes(a, b) {
  const aIt = a[Symbol.iterator]();
  const bIt = b[Symbol.iterator]();
  for (;;) {
    const aNext = aIt.next();
    const bNext = bIt.next();
    if (aNext.done && bNext.done) return 0;
    if (aNext.done) return -1;
    if (bNext.done) return 1;
    const cmp = aNext.value.codePointAt(0) - bNext.value.codePointAt(0);
    if (cmp !== 0) return cmp;
  }
}

/**
 * Format a name as the `ron` crate's `Identifier` display.
 * @param {string} name - The name.
 * @returns {string} The text.
 */
function identifierText(name) {
  if (name.length === 0 || ![...name].every(isIdentRawChar)) {
    return `${debugString(name)}_[invalid identifier]`;
  }
  const chars = [...name];
  if (!isIdentFirstChar(chars[0]) || !chars.slice(1).every((c) => isXidContinue(c.codePointAt(0)))) {
    return `\`r#${name}\``;
  }
  return `\`${name}\``;
}

/**
 * The error text of a missing opening parenthesis for a struct.
 * @param {string} name - The struct's name.
 * @returns {string} The text.
 */
function namedStructLike(name) {
  if (name.length === 0) {
    return 'Expected only opening `(`, no name, for un-nameable struct';
  }
  return `Expected opening \`(\` for struct ${identifierText(name)}`;
}

