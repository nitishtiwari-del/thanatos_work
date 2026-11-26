/**
 * The tokenizer of the `basic-toml` crate, a direct port of its `tokens.rs`.
 *
 * The tokenizer yields spans and tokens; a span is a half-open range of byte
 * offsets into the input.
 * @module basic-toml-tokens
 */

/**
 * A span, a half-open range of byte offsets.
 * @typedef {{start: number, end: number}} Span
 */

/**
 * A token with its span.
 * @typedef {{span: Span, kind: string, text?: string, src?: string, srcStart?: number,
 *           val?: string, multiline?: boolean}} Token
 */

/**
 * The error of the tokenizer, mirroring the crate's `tokens::Error`.
 *
 * The `message` is the crate's `Display` text and `at` the byte offset of the
 * failure.
 */
export class TokenError extends Error {
  /**
   * Create a tokenizer error.
   * @param {string} message - The `Display` text of the failure.
   * @param {number} at - The byte offset of the failure.
   */
  constructor(message, at) {
    super(message);
    this.at = at;
  }
}

/**
 * The characters that may appear in an unquoted key.
 * @param {string} ch - The character to check.
 * @returns {boolean} True for a keylike character.
 */
function isKeylike(ch) {
  return (
    (ch >= 'A' && ch <= 'Z') ||
    (ch >= 'a' && ch <= 'z') ||
    (ch >= '0' && ch <= '9') ||
    ch === '-' ||
    ch === '_'
  );
}

/**
 * Whether a character may appear in the body of a string.
 * @param {string} ch - The character to check.
 * @returns {boolean} True for a tab or a visible character other than delete.
 */
function isStringChar(ch) {
  return ch === '\t' || (ch >= ' ' && ch !== '\u007f');
}

/**
 * The tokenizer of a TOML document.
 *
 * The input is consumed character by character with `\r\n` folded into a
 * single newline that keeps the byte offset of the `\r`.
 */
export class Tokenizer {
  /**
   * Create a tokenizer.
   * @param {string} input - The document.
   */
  constructor(input) {
    this.input = input;
    /** @type {[number, string][]} The characters of the input with byte offsets. */
    this.all = [];
    let offset = 0;
    for (const ch of input) {
      this.all.push([offset, ch]);
      offset += ch.length;
    }
    this.pos = 0;
    // A UTF-8 byte order mark at the start of the input is skipped.
    if (this.all.length > 0 && this.all[0][1] === '﻿') {
      this.pos = 1;
    }
  }

  /**
   * The next token, or null at the end of the input.
   * @returns {Token | null} The token.
   * @throws {TokenError} When the input is malformed.
   */
  next() {
    const one = this.one();
    if (one === null) {
      return null;
    }
    const [start, ch] = one;
    let token;
    switch (ch) {
      case '\n':
        token = { kind: 'Newline' };
        break;
      case ' ':
      case '\t':
        token = this.whitespaceToken(start);
        break;
      case '#':
        token = this.commentToken(start);
        break;
      case '=':
        token = { kind: 'Equals' };
        break;
      case '.':
        token = { kind: 'Period' };
        break;
      case ',':
        token = { kind: 'Comma' };
        break;
      case ':':
        token = { kind: 'Colon' };
        break;
      case '+':
        token = { kind: 'Plus' };
        break;
      case '{':
        token = { kind: 'LeftBrace' };
        break;
      case '}':
        token = { kind: 'RightBrace' };
        break;
      case '[':
        token = { kind: 'LeftBracket' };
        break;
      case ']':
        token = { kind: 'RightBracket' };
        break;
      case "'":
        return this.literalString(start);
      case '"':
        return this.basicString(start);
      default:
        if (isKeylike(ch)) {
          token = this.keylike(start);
        } else {
          throw new TokenError(`unexpected character found: \`${escapeDefault(ch)}\``, start);
        }
    }
    return { span: this.stepSpan(start), ...token };
  }

  /**
   * The next token without consuming it.
   * @returns {Token | null} The token.
   * @throws {TokenError} When the input is malformed.
   */
  peek() {
    const save = this.pos;
    try {
      return this.next();
    } finally {
      this.pos = save;
    }
  }

  /**
   * Consume the next token when it matches.
   * @param {string} expected - The kind of the token to eat.
   * @returns {Span | null} The span of the eaten token.
   * @throws {TokenError} When the input is malformed.
   */
  eatSpanned(expected) {
    const found = this.peek();
    if (found !== null && found.kind === expected) {
      this.next();
      return found.span;
    }
    return null;
  }

  /**
   * Consume the next token when it matches.
   * @param {string} expected - The kind of the token to eat.
   * @returns {boolean} Whether the token was eaten.
   * @throws {TokenError} When the input is malformed.
   */
  eat(expected) {
    return this.eatSpanned(expected) !== null;
  }

  /**
   * Consume the next token, requiring it to match.
   * @param {string} expected - The kind of the token to expect.
   * @returns {Span} The span of the token.
   * @throws {TokenError} When the next token differs or the input ends.
   */
  expectSpanned(expected) {
    const current = this.current();
    const found = this.next();
    if (found === null) {
      throw new TokenError(`expected ${describe(expected)}, found eof`, this.input.length);
    }
    if (found.kind !== expected) {
      throw new TokenError(
        `expected ${describe(expected)}, found ${describe(found.kind)}`,
        current,
      );
    }
    return found.span;
  }

  /**
   * Consume the next token, requiring it to match.
   * @param {string} expected - The kind of the token to expect.
   * @returns {void}
   * @throws {TokenError} When the next token differs or the input ends.
   */
  expect(expected) {
    this.expectSpanned(expected);
  }

  /**
   * Read a table key.
   * @returns {{span: Span, val: string}} The key.
   * @throws {TokenError} When the token is not a key.
   */
  tableKey() {
    const current = this.current();
    const found = this.next();
    if (found === null) {
      throw new TokenError('expected a table key, found eof', this.input.length);
    }
    if (found.kind === 'Keylike') {
      return { span: found.span, val: /** @type {string} */ (found.text) };
    }
    if (found.kind === 'String') {
      const offset = /** @type {number} */ (found.srcStart);
      if (found.multiline) {
        throw new TokenError('multiline strings are not allowed for key', offset);
      }
      const index = /** @type {string} */ (found.src).indexOf('\n');
      if (index !== -1) {
        throw new TokenError('found newline in table key', offset + index);
      }
      return { span: found.span, val: /** @type {string} */ (found.val) };
    }
    throw new TokenError(`expected a table key, found ${describe(found.kind)}`, current);
  }

  /**
   * Skip whitespace characters.
   * @returns {void}
   */
  eatWhitespace() {
    while (this.eatc(' ') || this.eatc('\t')) {
      // Keep skipping.
    }
  }

  /**
   * Skip a comment and the newline or end of the input that follows it.
   * @returns {boolean} Whether a comment was skipped.
   * @throws {TokenError} When the comment is not followed by a newline.
   */
  eatComment() {
    if (!this.eatc('#')) {
      return false;
    }
    this.commentToken(0);
    this.eatNewlineOrEof();
    return true;
  }

  /**
   * Consume a newline or the end of the input.
   * @returns {void}
   * @throws {TokenError} When another token follows.
   */
  eatNewlineOrEof() {
    const current = this.current();
    const found = this.next();
    if (found !== null && found.kind !== 'Newline') {
      throw new TokenError(`expected newline, found ${describe(found.kind)}`, current);
    }
  }

  /**
   * Skip to the end of the current line.
   * @returns {void}
   */
  skipToNewline() {
    for (;;) {
      const one = this.one();
      if (one === null || one[1] === '\n') {
        break;
      }
    }
  }

  /**
   * Consume the next character when it matches.
   * @param {string} ch - The character to eat.
   * @returns {boolean} Whether the character was consumed.
   */
  eatc(ch) {
    const next = this.peekOne();
    if (next !== null && next[1] === ch) {
      this.pos += 1;
      return true;
    }
    return false;
  }

  /**
   * The byte offset of the next character.
   * @returns {number} The offset.
   */
  current() {
    const next = this.peekOne();
    return next === null ? this.input.length : next[0];
  }

  /**
   * Read a run of whitespace characters.
   * @param {number} start - The offset of the first character.
   * @returns {{kind: string, text: string}} The token.
   */
  whitespaceToken(start) {
    while (this.eatc(' ') || this.eatc('\t')) {
      // Keep skipping.
    }
    return { kind: 'Whitespace', text: this.input.slice(start, this.current()) };
  }

  /**
   * Read a comment.
   * @param {number} start - The offset of the first character.
   * @returns {{kind: string, text: string}} The token.
   */
  commentToken(start) {
    for (;;) {
      const next = this.peekOne();
      if (next === null) {
        break;
      }
      const ch = next[1];
      if (ch !== '\t' && (ch < ' ' || ch > '\u{10ffff}')) {
        break;
      }
      this.pos += 1;
    }
    return { kind: 'Comment', text: this.input.slice(start, this.current()) };
  }

  /**
   * Read a string token.
   * @param {string} delim - The delimiter, `'` or `"`: string} newCh
   *        The handler for a character of the body.
   * @returns {Token} The string token.
   * @throws {TokenError} When the string is malformed.
   */
  readString(delim, start, newCh) {
    let multiline = false;
    if (this.eatc(delim)) {
      if (this.eatc(delim)) {
        multiline = true;
      } else {
        return {
          span: this.stepSpan(start),
          kind: 'String',
          src: this.input.slice(start, start + 2),
          srcStart: start,
          val: '',
          multiline: false,
        };
      }
    }
    const val = new MaybeString(this.input, this.current());
    let n = 0;
    for (;;) {
      n += 1;
      const one = this.one();
      if (one === null) {
        throw new TokenError('unterminated string', start);
      }
      const [i, ch] = one;
      if (ch === '\n') {
        if (multiline) {
          if (this.input[i] === '\r') {
            val.makeOwned(i);
          }
          if (n === 1) {
            val.reset(this.current());
          } else {
            val.push('\n');
          }
        } else {
          throw new TokenError('newline in string found', i);
        }
        continue;
      }
      if (ch === delim) {
        let end = i;
        if (multiline) {
          if (!this.eatc(delim)) {
            val.push(delim);
            continue;
          }
          if (!this.eatc(delim)) {
            val.push(delim);
            val.push(delim);
            continue;
          }
          if (this.eatc(delim)) {
            val.push(delim);
            end += 1;
          }
          if (this.eatc(delim)) {
            val.push(delim);
            end += 1;
          }
        }
        return {
          span: this.stepSpan(start),
          kind: 'String',
          src: this.input.slice(start, this.current()),
          srcStart: start,
          val: val.intoCow(end),
          multiline,
        };
      }
      newCh(this, val, multiline, i, ch);
    }
  }

  /**
   * Read a literal string.
   * @param {number} start - The offset of the opening delimiter.
   * @returns {Token} The string token.
   * @throws {TokenError} When the string is malformed.
   */
  literalString(start) {
    return this.readString("'", start, (_me, val, _multi, i, ch) => {
      if (isStringChar(ch)) {
        val.push(ch);
      } else {
        throw new TokenError(`invalid character in string: \`${escapeDefault(ch)}\``, i);
      }
    });
  }

  /**
   * Read a basic string.
   * @param {number} start - The offset of the opening delimiter.
   * @returns {Token} The string token.
   * @throws {TokenError} When the string is malformed.
   */
  basicString(start) {
    return this.readString('"', start, (me, val, multi, i, ch) => {
      if (ch === '\\') {
        val.makeOwned(i);
        const next = me.one();
        if (next === null) {
          throw new TokenError('unterminated string', start);
        }
        const [escapeAt, escape] = next;
        switch (escape) {
          case '"':
            val.push('"');
            return;
          case '\\':
            val.push('\\');
            return;
          case 'b':
            val.push('\b');
            return;
          case 'f':
            val.push('\f');
            return;
          case 'n':
            val.push('\n');
            return;
          case 'r':
            val.push('\r');
            return;
          case 't':
            val.push('\t');
            return;
          case 'u':
          case 'U': {
            const len = escape === 'u' ? 4 : 8;
            val.push(me.hex(start, escapeAt, len));
            return;
          }
          case ' ':
          case '\t':
          case '\n':
            if (multi) {
              if (escape !== '\n') {
                me.skipEscapeWhitespace(escapeAt, escape);
              }
              me.skipEscapeWhitespaceTail();
              return;
            }
            throw new TokenError(
              `invalid escape character in string: \`${escapeDefault(escape)}\``,
              escapeAt,
            );
          default:
            throw new TokenError(
              `invalid escape character in string: \`${escapeDefault(escape)}\``,
              escapeAt,
            );
        }
      }
      if (isStringChar(ch)) {
        val.push(ch);
      } else {
        throw new TokenError(`invalid character in string: \`${escapeDefault(ch)}\``, i);
      }
    });
  }

  /**
   * Skip the whitespace of an escaped newline, up to and including the newline.
   * @param {number} escapeAt - The offset of the escape character.
   * @param {string} escape - The escape character.
   * @returns {void}
   * @throws {TokenError} When another character is found first.
   */
  skipEscapeWhitespace(escapeAt, escape) {
    for (;;) {
      const peeked = this.peekFolded();
      if (peeked === null) {
        return;
      }
      if (peeked[1] === ' ' || peeked[1] === '\t') {
        this.pos += 1;
      } else if (peeked[1] === '\n') {
        this.one();
        break;
      } else {
        throw new TokenError(
          `invalid escape character in string: \`${escapeDefault(escape)}\``,
          escapeAt,
        );
      }
    }
  }

  /**
   * Skip the whitespace that follows an escaped newline.
   * @returns {void}
   */
  skipEscapeWhitespaceTail() {
    for (;;) {
      const peeked = this.peekFolded();
      if (peeked === null) {
        break;
      }
      if (peeked[1] === ' ' || peeked[1] === '\t' || peeked[1] === '\n') {
        this.one();
      } else {
        break;
      }
    }
  }

  /**
   * Read a hex escape of a basic string.
   * @param {number} start - The offset of the string's opening delimiter.
   * @param {number} i - The offset of the escape character.
   * @param {number} len - The number of hex digits.
   * @returns {string} The character the escape stands for.
   * @throws {TokenError} When the escape is malformed.
   */
  hex(start, i, len) {
    let buf = '';
    for (let count = 0; count < len; count++) {
      const one = this.one();
      if (one === null) {
        throw new TokenError('unterminated string', start);
      }
      const [at, ch] = one;
      if (ch <= '\u007f' && isHexDigit(ch)) {
        buf += ch;
      } else {
        throw new TokenError(
          `invalid hex escape character in string: \`${escapeDefault(ch)}\``,
          at,
        );
      }
    }
    const value = Number.parseInt(buf, 16);
    if (!isCodePoint(value)) {
      throw new TokenError(`invalid escape value: \`${value}\``, i);
    }
    return String.fromCodePoint(value);
  }

  /**
   * Read a run of keylike characters.
   * @param {number} start - The offset of the first character.
   * @returns {{kind: string, text: string}} The token.
   */
  keylike(start) {
    for (;;) {
      const next = this.peekOne();
      if (next === null || !isKeylike(next[1])) {
        break;
      }
      this.pos += 1;
    }
    return { kind: 'Keylike', text: this.input.slice(start, this.current()) };
  }

  /**
   * The span that ends just before the next character.
   * @param {number} start - The start of the span.
   * @returns {Span} The span.
   */
  stepSpan(start) {
    const next = this.peekOne();
    const end = next === null ? this.input.length : next[0];
    return { start, end };
  }

  /**
   * Peek one character without consuming or folding it.
   * @returns {[number, string] | null} The offset and character.
   */
  peekOne() {
    return this.pos < this.all.length ? this.all[this.pos] : null;
  }

  /**
   * Peek one character the way the fold presents it.
   * @returns {[number, string] | null} The offset and character.
   */
  peekFolded() {
    const next = this.peekOne();
    if (next === null) {
      return null;
    }
    const [i, c] = next;
    if (c === '\r' && this.pos + 1 < this.all.length && this.all[this.pos + 1][1] === '\n') {
      return [i, '\n'];
    }
    return [i, c];
  }

  /**
   * Take one character, folding `\r\n` into a single newline.
   * @returns {[number, string] | null} The offset and character.
   */
  one() {
    const first = this.peekOne();
    if (first === null) {
      return null;
    }
    this.pos += 1;
    const [i, c] = first;
    if (c === '\r') {
      const second = this.peekOne();
      if (second !== null && second[1] === '\n') {
        this.pos += 1;
        return [i, '\n'];
      }
    }
    return [i, c];
  }
}

/**
 * The value a string body holds: borrowed from the input until the first
 * escape makes it owned.
 */
class MaybeString {
  /**
   * Create the value of a string body.
   * @param {string} input - The document the body is borrowed from.
   * @param {number} start - The offset the body starts at.
   */
  constructor(input, start) {
    this.input = input;
    this.start = start;
    /** @type {string | null} */
    this.owned = null;
  }

  /**
   * Append a character to an owned body.
   * @param {string} ch - The character.
   * @returns {void}
   */
  push(ch) {
    if (this.owned !== null) {
      this.owned += ch;
    }
  }

  /**
   * Take ownership of the body from an offset on.
   * @param {number} end - The offset the borrowed body ends at.
   * @returns {void}
   */
  makeOwned(end) {
    if (this.owned === null) {
      this.owned = this.input.slice(this.start, end);
    }
  }

  /**
   * Borrow the body again from another offset on.
   * @param {number} start - The new offset.
   * @returns {void}
   */
  reset(start) {
    if (this.owned === null) {
      this.start = start;
    }
  }

  /**
   * The string the body holds.
   * @param {number} end - The offset the body ends at when borrowed.
   * @returns {string} The value.
   */
  intoCow(end) {
    return this.owned === null ? this.input.slice(this.start, end) : this.owned;
  }
}

/**
 * Escape a character the way Rust's `char::escape_default` does: every
 * non-ASCII character and every non-printable ASCII character becomes a
 * `\u{...}` escape.
 * @param {string} ch - The character to escape.
 * @returns {string} The escaped text.
 */
function escapeDefault(ch) {
  const code = /** @type {number} */ (ch.codePointAt(0));
  switch (ch) {
    case '\t':
      return '\\t';
    case '\r':
      return '\\r';
    case '\n':
      return '\\n';
    case "'":
      return "\\'";
    case '\\':
      return '\\\\';
    case '"':
      return '\\"';
    default:
      if (code >= 0x20 && code < 0x7f) {
        return ch;
      }
      return `\\u{${code.toString(16)}}`;
  }
}

/**
 * Whether a character is a hex digit.
 * @param {string} ch - The character to check.
 * @returns {boolean} True for a hex digit.
 */
function isHexDigit(ch) {
  return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F');
}

/**
 * Whether a number is a Unicode scalar value.
 * @param {number} value - The number to check.
 * @returns {boolean} True for a scalar value.
 */
function isCodePoint(value) {
  return value <= 0x10ffff && !(value >= 0xd800 && value <= 0xdfff);
}

/**
 * The description of a token kind, as the crate names it.
 * @param {string} kind - The token kind.
 * @returns {string} The description.
 */
export function describe(kind) {
  switch (kind) {
    case 'Keylike':
      return 'an identifier';
    case 'Equals':
      return 'an equals';
    case 'Period':
      return 'a period';
    case 'Comment':
      return 'a comment';
    case 'Newline':
      return 'a newline';
    case 'Whitespace':
      return 'whitespace';
    case 'Comma':
      return 'a comma';
    case 'RightBrace':
      return 'a right brace';
    case 'LeftBrace':
      return 'a left brace';
    case 'RightBracket':
      return 'a right bracket';
    case 'LeftBracket':
      return 'a left bracket';
    case 'String':
      return 'a string';
    case 'MultilineString':
      return 'a multiline string';
    case 'Colon':
      return 'a colon';
    case 'Plus':
      return 'a plus';
    default:
      return kind;
  }
}
