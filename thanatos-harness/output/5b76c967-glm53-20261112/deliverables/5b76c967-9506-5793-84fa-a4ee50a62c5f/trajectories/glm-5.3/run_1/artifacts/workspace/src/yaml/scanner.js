// Port of the YAML scanner from yaml-rust 0.4.5 (scanner.rs).

export class Marker {
  constructor(index, line, col) {
    this.index = index;
    this.line = line;
    this.col = col;
  }

  clone() {
    return new Marker(this.index, this.line, this.col);
  }
}

// A scanning error with the position where it occurred. Renders like the Rust
// `ScanError`'s `Display` implementation (column is 1-based there).
export class ScanError {
  constructor(loc, info) {
    this.mark = loc;
    this.info = info;
  }

  toString() {
    return `${this.info} at line ${this.mark.line} column ${this.mark.col + 1}`;
  }
}

export const TScalarStyle = {
  Any: 'Any',
  Plain: 'Plain',
  SingleQuoted: 'SingleQuoted',
  DoubleQuoted: 'DoubleQuoted',
  Literal: 'Literal',
  Folded: 'Foled',
};

function isZ(c) {
  return c === '\0';
}

function isBreak(c) {
  return c === '\n' || c === '\r';
}

function isBreakZ(c) {
  return isBreak(c) || isZ(c);
}

function isBlank(c) {
  return c === ' ' || c === '\t';
}

function isBlankZ(c) {
  return isBlank(c) || isBreakZ(c);
}

function isDigit(c) {
  return c >= '0' && c <= '9';
}

function isAlpha(c) {
  return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
    c === '_' || c === '-';
}

function isHex(c) {
  return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
}

function asHex(c) {
  if (c >= '0' && c <= '9') {
    return c.charCodeAt(0) - 48;
  }
  if (c >= 'a' && c <= 'f') {
    return c.charCodeAt(0) - 97 + 10;
  }
  return c.charCodeAt(0) - 65 + 10;
}

function isFlow(c) {
  return c === ',' || c === '[' || c === ']' || c === '{' || c === '}';
}

// A simple key candidate (`simple_key` in the Rust source).
class SimpleKey {
  constructor(mark) {
    this.possible = false;
    this.required = false;
    this.tokenNumber = 0;
    this.mark = mark;
  }
}

export class Scanner {
  constructor(chars) {
    this.rdr = chars;
    this.rdrPos = 0;
    this.mark = new Marker(0, 1, 0);
    this.tokens = [];
    this.buffer = [];
    this.error = null;
    this.streamStartProduced = false;
    this.streamEndProduced = false;
    this.adjacentValueAllowedAt = 0;
    this.simpleKeyAllowed = true;
    this.simpleKeys = [];
    this.indent = -1;
    this.indents = [];
    this.flowLevel = 0;
    this.tokensParsed = 0;
    this.tokenAvailable = false;
  }

  getError() {
    return this.error;
  }

  // `lookahead` in the Rust source; pads the buffer with '\0' at the end of input.
  lookahead(count) {
    while (this.buffer.length < count) {
      this.buffer.push(this.rdrPos < this.rdr.length ? this.rdr[this.rdrPos] : '\0');
      this.rdrPos += 1;
    }
  }

  // The Rust code indexes the buffer directly after a lookahead. Reading past
  // the end behaves as if the input had ended (all '\0').
  at(i) {
    this.lookahead(i + 1);
    return this.buffer[i];
  }

  skip() {
    const c = this.buffer.shift();
    this.mark.index += 1;
    if (c === '\n') {
      this.mark.line += 1;
      this.mark.col = 0;
    } else {
      this.mark.col += 1;
    }
  }

  skipLine() {
    if (this.at(0) === '\r' && this.at(1) === '\n') {
      this.skip();
      this.skip();
    } else if (isBreak(this.at(0))) {
      this.skip();
    }
  }

  ch() {
    return this.at(0);
  }

  chIs(c) {
    return this.at(0) === c;
  }

  streamStarted() {
    return this.streamStartProduced;
  }

  streamEnded() {
    return this.streamEndProduced;
  }

  markNow() {
    return this.mark.clone();
  }

  readBreak(s) {
    if (this.at(0) === '\r' && this.at(1) === '\n') {
      s.push('\n');
      this.skip();
      this.skip();
    } else {
      s.push('\n');
      this.skip();
    }
  }

  insertToken(pos, tok) {
    this.tokens.splice(pos, 0, tok);
  }

  allowSimpleKey() {
    this.simpleKeyAllowed = true;
  }

  disallowSimpleKey() {
    this.simpleKeyAllowed = false;
  }

  // `fetch_next_token`
  fetchNextToken() {
    this.lookahead(1);

    if (!this.streamStartProduced) {
      this.fetchStreamStart();
      return;
    }
    this.skipToNextToken();

    this.staleSimpleKeys();

    const mark = this.mark.clone();
    this.unrollIndent(mark.col);

    this.lookahead(4);

    if (isZ(this.ch())) {
      this.fetchStreamEnd();
      return;
    }

    // Is it a directive?
    if (this.mark.col === 0 && this.chIs('%')) {
      this.fetchDirective();
      return;
    }

    if (this.mark.col === 0 && this.at(0) === '-' && this.at(1) === '-' && this.at(2) === '-' &&
      isBlankZ(this.at(3))) {
      this.fetchDocumentIndicator('DocumentStart');
      return;
    }

    if (this.mark.col === 0 && this.at(0) === '.' && this.at(1) === '.' && this.at(2) === '.' &&
      isBlankZ(this.at(3))) {
      this.fetchDocumentIndicator('DocumentEnd');
      return;
    }

    const c = this.at(0);
    const nc = this.at(1);
    if (c === '[') {
      this.fetchFlowCollectionStart('FlowSequenceStart');
    } else if (c === '{') {
      this.fetchFlowCollectionStart('FlowMappingStart');
    } else if (c === ']') {
      this.fetchFlowCollectionEnd('FlowSequenceEnd');
    } else if (c === '}') {
      this.fetchFlowCollectionEnd('FlowMappingEnd');
    } else if (c === ',') {
      this.fetchFlowEntry();
    } else if (c === '-' && isBlankZ(nc)) {
      this.fetchBlockEntry();
    } else if (c === '?' && isBlankZ(nc)) {
      this.fetchKey();
    } else if (c === ':' && (isBlankZ(nc) ||
      (this.flowLevel > 0 && (isFlow(nc) || this.mark.index === this.adjacentValueAllowedAt)))) {
      this.fetchValue();
    } else if (c === '*') {
      this.fetchAnchor(true);
    } else if (c === '&') {
      this.fetchAnchor(false);
    } else if (c === '!') {
      this.fetchTag();
    } else if (c === '|' && this.flowLevel === 0) {
      this.fetchBlockScalar(true);
    } else if (c === '>' && this.flowLevel === 0) {
      this.fetchBlockScalar(false);
    } else if (c === "'") {
      this.fetchFlowScalar(true);
    } else if (c === '"') {
      this.fetchFlowScalar(false);
    } else if (c === '%' || c === '@' || c === '`') {
      throw new ScanError(this.mark, `unexpected character: \`${c}'`);
    } else {
      // Plain scalar (covers '-', ':' and '?' in non-indicator positions too).
      this.fetchPlainScalar();
    }
  }

  // `next_token`
  nextToken() {
    if (this.streamEndProduced) {
      return null;
    }

    if (!this.tokenAvailable) {
      this.fetchMoreTokens();
    }
    const t = this.tokens.shift();
    this.tokenAvailable = false;
    this.tokensParsed += 1;

    if (t.type === 'StreamEnd') {
      this.streamEndProduced = true;
    }
    return t;
  }

  // The `Iterator` implementation in the Rust source: yields `None` after an
  // error and remembers the error.
  next() {
    if (this.error !== null) {
      return null;
    }
    try {
      return this.nextToken();
    } catch (e) {
      if (e instanceof ScanError) {
        this.error = e;
        return null;
      }
      throw e;
    }
  }

  fetchMoreTokens() {
    let needMore;
    for (;;) {
      needMore = false;
      if (this.tokens.length === 0) {
        needMore = true;
      } else {
        this.staleSimpleKeys();
        for (const sk of this.simpleKeys) {
          if (sk.possible && sk.tokenNumber === this.tokensParsed) {
            needMore = true;
            break;
          }
        }
      }

      if (!needMore) {
        break;
      }
      this.fetchNextToken();
    }
    this.tokenAvailable = true;
  }

  staleSimpleKeys() {
    for (const sk of this.simpleKeys) {
      if (sk.possible &&
        (sk.mark.line < this.mark.line || sk.mark.index + 1024 < this.mark.index)) {
        if (sk.required) {
          throw new ScanError(this.mark, "simple key expect ':'");
        }
        sk.possible = false;
      }
    }
  }

  skipToNextToken() {
    for (;;) {
      this.lookahead(1);
      const c = this.ch();
      if (c === ' ') {
        this.skip();
      } else if (c === '\t' && (this.flowLevel > 0 || !this.simpleKeyAllowed)) {
        this.skip();
      } else if (c === '\n' || c === '\r') {
        this.lookahead(2);
        this.skipLine();
        if (this.flowLevel === 0) {
          this.allowSimpleKey();
        }
      } else if (c === '#') {
        while (!isBreakZ(this.ch())) {
          this.skip();
          this.lookahead(1);
        }
      } else {
        break;
      }
    }
  }

  fetchStreamStart() {
    const mark = this.mark.clone();
    this.indent = -1;
    this.streamStartProduced = true;
    this.allowSimpleKey();
    this.tokens.push({ mark, type: 'StreamStart' });
    this.simpleKeys.push(new SimpleKey(new Marker(0, 0, 0)));
  }

  fetchStreamEnd() {
    // force new line
    if (this.mark.col !== 0) {
      this.mark.col = 0;
      this.mark.line += 1;
    }

    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.disallowSimpleKey();

    this.tokens.push({ mark: this.mark.clone(), type: 'StreamEnd' });
  }

  fetchDirective() {
    this.unrollIndent(-1);
    this.removeSimpleKey();

    this.disallowSimpleKey();

    const tok = this.scanDirective();

    this.tokens.push(tok);
  }

  scanDirective() {
    const startMark = this.mark.clone();
    this.skip();

    const name = this.scanDirectiveName();
    let tok;
    if (name === 'YAML') {
      tok = this.scanVersionDirectiveValue(startMark);
    } else if (name === 'TAG') {
      tok = this.scanTagDirectiveValue(startMark);
    } else {
      // skip current line
      this.lookahead(1);
      while (!isBreakZ(this.ch())) {
        this.skip();
        this.lookahead(1);
      }
      tok = { mark: startMark, type: 'TagDirective', handle: '', prefix: '' };
    }
    this.lookahead(1);

    while (isBlank(this.ch())) {
      this.skip();
      this.lookahead(1);
    }

    if (this.ch() === '#') {
      while (!isBreakZ(this.ch())) {
        this.skip();
        this.lookahead(1);
      }
    }

    if (!isBreakZ(this.ch())) {
      throw new ScanError(
        startMark,
        'while scanning a directive, did not find expected comment or line break',
      );
    }

    // Eat a line break
    if (isBreak(this.ch())) {
      this.lookahead(2);
      this.skipLine();
    }

    return tok;
  }

  scanVersionDirectiveValue(mark) {
    this.lookahead(1);

    while (isBlank(this.ch())) {
      this.skip();
      this.lookahead(1);
    }

    const major = this.scanVersionDirectiveNumber(mark);

    if (this.ch() !== '.') {
      throw new ScanError(
        mark,
        "while scanning a YAML directive, did not find expected digit or '.' character",
      );
    }

    this.skip();

    const minor = this.scanVersionDirectiveNumber(mark);

    return { mark, type: 'VersionDirective', major, minor };
  }

  scanDirectiveName() {
    const startMark = this.mark.clone();
    const string = [];
    this.lookahead(1);
    while (isAlpha(this.ch())) {
      string.push(this.ch());
      this.skip();
      this.lookahead(1);
    }

    if (string.length === 0) {
      throw new ScanError(
        startMark,
        'while scanning a directive, could not find expected directive name',
      );
    }

    if (!isBlankZ(this.ch())) {
      throw new ScanError(
        startMark,
        'while scanning a directive, found unexpected non-alphabetical character',
      );
    }

    return string.join('');
  }

  scanVersionDirectiveNumber(mark) {
    let val = 0;
    let length = 0;
    this.lookahead(1);
    while (isDigit(this.ch())) {
      if (length + 1 > 9) {
        throw new ScanError(
          mark,
          'while scanning a YAML directive, found extremely long version number',
        );
      }
      length += 1;
      val = val * 10 + (this.ch().charCodeAt(0) - 48);
      this.skip();
      this.lookahead(1);
    }

    if (length === 0) {
      throw new ScanError(
        mark,
        'while scanning a YAML directive, did not find expected version number',
      );
    }

    return val;
  }

  scanTagDirectiveValue(mark) {
    this.lookahead(1);
    // Eat whitespaces.
    while (isBlank(this.ch())) {
      this.skip();
      this.lookahead(1);
    }
    const handle = this.scanTagHandle(true, mark);

    this.lookahead(1);
    // Eat whitespaces.
    while (isBlank(this.ch())) {
      this.skip();
      this.lookahead(1);
    }

    const isSecondary = handle === '!!';
    const prefix = this.scanTagUri(true, isSecondary, '', mark);

    this.lookahead(1);

    if (isBlankZ(this.ch())) {
      return { mark, type: 'TagDirective', handle, prefix };
    }
    throw new ScanError(
      mark,
      'while scanning TAG, did not find expected whitespace or line break',
    );
  }

  fetchTag() {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    const tok = this.scanTag();
    this.tokens.push(tok);
  }

  scanTag() {
    const startMark = this.mark.clone();
    let handle = '';
    let suffix;
    let secondary = false;

    // Check if the tag is in the canonical form (verbatim).
    this.lookahead(2);

    if (this.at(1) === '<') {
      // Eat '!<'
      this.skip();
      this.skip();
      suffix = this.scanTagUri(false, false, '', startMark);

      if (this.ch() !== '>') {
        throw new ScanError(startMark, "while scanning a tag, did not find the expected '>'");
      }

      this.skip();
    } else {
      // The tag has either the '!suffix' or the '!handle!suffix'
      handle = this.scanTagHandle(false, startMark);
      // Check if it is, indeed, handle.
      if (handle.length >= 2 && handle.startsWith('!') && handle.endsWith('!')) {
        if (handle === '!!') {
          secondary = true;
        }
        suffix = this.scanTagUri(false, secondary, '', startMark);
      } else {
        suffix = this.scanTagUri(false, false, handle, startMark);
        handle = '!';
        // A special case: the '!' tag. Set the handle to '' and the
        // suffix to '!'.
        if (suffix.length === 0) {
          handle = '';
          suffix = '!';
        }
      }
    }

    this.lookahead(1);
    if (isBlankZ(this.ch())) {
      return { mark: startMark, type: 'Tag', handle, suffix };
    }
    throw new ScanError(
      startMark,
      'while scanning a tag, did not find expected whitespace or line break',
    );
  }

  scanTagHandle(directive, mark) {
    const string = [];
    this.lookahead(1);
    if (this.ch() !== '!') {
      throw new ScanError(mark, "while scanning a tag, did not find expected '!'");
    }

    string.push(this.ch());
    this.skip();

    this.lookahead(1);
    while (isAlpha(this.ch())) {
      string.push(this.ch());
      this.skip();
      this.lookahead(1);
    }

    // Check if the trailing character is '!' and copy it.
    if (this.ch() === '!') {
      string.push(this.ch());
      this.skip();
    } else if (directive && string.join('') !== '!') {
      // It's either the '!' tag or not really a tag handle. If it's a %TAG
      // directive, it's an error. If it's a tag token, it must be a part of
      // URI.
      throw new ScanError(mark, "while parsing a tag directive, did not find expected '!'");
    }
    return string.join('');
  }

  scanTagUri(directive, isSecondary, head, mark) {
    let length = head.length;
    const string = [];

    // Copy the head if needed.
    // Note that we don't copy the leading '!' character.
    if (length > 1) {
      for (const c of head.slice(1)) {
        string.push(c);
      }
    }

    this.lookahead(1);
    // The set of characters that may appear in URI is as follows:
    //     '0'-'9', 'A'-'Z', 'a'-'z', '_', '-', ';', '/', '?', ':', '@', '&',
    //     '=', '+', '$', ',', '.', '!', '~', '*', '\'', '(', ')', '[', ']',
    //     '%'.
    for (;;) {
      const c = this.ch();
      const isUri = c === ';' || c === '/' || c === '?' || c === ':' || c === '@' || c === '&' ||
        c === '=' || c === '+' || c === '$' || c === ',' || c === '.' || c === '!' ||
        c === '~' || c === '*' || c === "'" || c === '(' || c === ')' || c === '[' ||
        c === ']' || c === '%' || isAlpha(c);
      if (!isUri) {
        break;
      }

      // Check if it is a URI-escape sequence.
      if (c === '%') {
        string.push(this.scanUriEscapes(directive, mark));
      } else {
        string.push(c);
        this.skip();
      }

      length += 1;
      this.lookahead(1);
    }

    if (length === 0) {
      throw new ScanError(mark, 'while parsing a tag, did not find expected tag URI');
    }

    return string.join('');
  }

  scanUriEscapes(directive, mark) {
    let width = 0;
    let code = 0;
    for (;;) {
      this.lookahead(3);

      if (!(this.at(0) === '%' && isHex(this.at(1)) && isHex(this.at(2)))) {
        throw new ScanError(mark, 'while parsing a tag, did not find URI escaped octet');
      }

      const octet = (asHex(this.at(1)) << 4) + asHex(this.at(2));
      if (width === 0) {
        if ((octet & 0x80) === 0x00) {
          width = 1;
        } else if ((octet & 0xE0) === 0xC0) {
          width = 2;
        } else if ((octet & 0xF0) === 0xE0) {
          width = 3;
        } else if ((octet & 0xF8) === 0xF0) {
          width = 4;
        } else {
          throw new ScanError(
            mark,
            'while parsing a tag, found an incorrect leading UTF-8 octet',
          );
        }
        code = octet;
      } else {
        if ((octet & 0xc0) !== 0x80) {
          throw new ScanError(
            mark,
            'while parsing a tag, found an incorrect trailing UTF-8 octet',
          );
        }
        code = (code << 8) + octet;
      }

      this.skip();
      this.skip();
      this.skip();

      width -= 1;
      if (width === 0) {
        break;
      }
    }

    if (code > 0x10FFFF || (code >= 0xD800 && code <= 0xDFFF)) {
      throw new ScanError(mark, 'while parsing a tag, found an invalid UTF-8 codepoint');
    }
    return String.fromCodePoint(code);
  }

  fetchAnchor(alias) {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    const tok = this.scanAnchor(alias);

    this.tokens.push(tok);
  }

  scanAnchor(alias) {
    const string = [];
    const startMark = this.mark.clone();

    this.skip();
    this.lookahead(1);
    while (isAlpha(this.ch())) {
      string.push(this.ch());
      this.skip();
      this.lookahead(1);
    }

    const c = this.ch();
    const okEnd = isBlankZ(c) || c === '?' || c === ':' || c === ',' || c === ']' ||
      c === '}' || c === '%' || c === '@' || c === '`';
    if (string.length === 0 || !okEnd) {
      throw new ScanError(
        startMark,
        'while scanning an anchor or alias, did not find expected alphabetic or numeric character',
      );
    }

    return { mark: startMark, type: alias ? 'Alias' : 'Anchor', name: string.join('') };
  }

  fetchFlowCollectionStart(type) {
    // The indicators '[' and '{' may start a simple key.
    this.saveSimpleKey();

    this.increaseFlowLevel();

    this.allowSimpleKey();

    const startMark = this.mark.clone();
    this.skip();

    this.tokens.push({ mark: startMark, type });
  }

  fetchFlowCollectionEnd(type) {
    this.removeSimpleKey();
    this.decreaseFlowLevel();

    this.disallowSimpleKey();

    const startMark = this.mark.clone();
    this.skip();

    this.tokens.push({ mark: startMark, type });
  }

  fetchFlowEntry() {
    this.removeSimpleKey();
    this.allowSimpleKey();

    const startMark = this.mark.clone();
    this.skip();

    this.tokens.push({ mark: startMark, type: 'FlowEntry' });
  }

  increaseFlowLevel() {
    this.simpleKeys.push(new SimpleKey(new Marker(0, 0, 0)));
    // `flow_level` is a `u8`; the checked add overflows at 256 nested levels.
    if (this.flowLevel === 255) {
      throw new ScanError(this.mark, 'recursion limit exceeded');
    }
    this.flowLevel += 1;
  }

  decreaseFlowLevel() {
    if (this.flowLevel > 0) {
      this.flowLevel -= 1;
      this.simpleKeys.pop();
    }
  }

  fetchBlockEntry() {
    if (this.flowLevel === 0) {
      // Check if we are allowed to start a new entry.
      if (!this.simpleKeyAllowed) {
        throw new ScanError(this.mark, 'block sequence entries are not allowed in this context');
      }

      const mark = this.mark.clone();
      // generate BLOCK-SEQUENCE-START if indented
      this.rollIndent(mark.col, null, 'BlockSequenceStart', mark);
    } else {
      // - * only allowed in block
      throw new ScanError(this.mark, '"-" is only valid inside a block');
    }
    this.removeSimpleKey();
    this.allowSimpleKey();

    const startMark = this.mark.clone();
    this.skip();

    this.tokens.push({ mark: startMark, type: 'BlockEntry' });
  }

  fetchDocumentIndicator(type) {
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.disallowSimpleKey();

    const mark = this.mark.clone();

    this.skip();
    this.skip();
    this.skip();

    this.tokens.push({ mark, type });
  }

  fetchBlockScalar(literal) {
    this.saveSimpleKey();
    this.allowSimpleKey();
    const tok = this.scanBlockScalar(literal);

    this.tokens.push(tok);
  }

  scanBlockScalar(literal) {
    const startMark = this.mark.clone();
    let chomping = 0;
    let increment = 0;
    let indent = 0;
    let trailingBlank;
    let leadingBlank = false;

    const string = [];
    let leadingBreak = [];
    let trailingBreaks = [];

    // skip '|' or '>'
    this.skip();
    this.lookahead(1);

    if (this.ch() === '+' || this.ch() === '-') {
      if (this.ch() === '+') {
        chomping = 1;
      } else {
        chomping = -1;
      }
      this.skip();
      this.lookahead(1);
      if (isDigit(this.ch())) {
        if (this.ch() === '0') {
          throw new ScanError(
            startMark,
            'while scanning a block scalar, found an indentation indicator equal to 0',
          );
        }
        increment = this.ch().charCodeAt(0) - 48;
        this.skip();
      }
    } else if (isDigit(this.ch())) {
      if (this.ch() === '0') {
        throw new ScanError(
          startMark,
          'while scanning a block scalar, found an indentation indicator equal to 0',
        );
      }

      increment = this.ch().charCodeAt(0) - 48;
      this.skip();
      this.lookahead(1);
      if (this.ch() === '+' || this.ch() === '-') {
        if (this.ch() === '+') {
          chomping = 1;
        } else {
          chomping = -1;
        }
        this.skip();
      }
    }

    // Eat whitespaces and comments to the end of the line.
    this.lookahead(1);

    while (isBlank(this.ch())) {
      this.skip();
      this.lookahead(1);
    }

    if (this.ch() === '#') {
      while (!isBreakZ(this.ch())) {
        this.skip();
        this.lookahead(1);
      }
    }

    // Check if we are at the end of the line.
    if (!isBreakZ(this.ch())) {
      throw new ScanError(
        startMark,
        'while scanning a block scalar, did not find expected comment or line break',
      );
    }

    if (isBreak(this.ch())) {
      this.lookahead(2);
      this.skipLine();
    }

    if (increment > 0) {
      indent = this.indent >= 0 ? this.indent + increment : increment;
    }
    // Scan the leading line breaks and determine the indentation level if needed.
    const breaksResult = this.blockScalarBreaks(indent, trailingBreaks);
    indent = breaksResult.indent;
    trailingBreaks = breaksResult.breaks;

    this.lookahead(1);

    const scalarMark = this.mark.clone();

    while (this.mark.col === indent && !isZ(this.ch())) {
      // We are at the beginning of a non-empty line.
      trailingBlank = isBlank(this.ch());
      if (!literal && leadingBreak.length > 0 && !leadingBlank && !trailingBlank) {
        if (trailingBreaks.length === 0) {
          string.push(' ');
        }
        leadingBreak = [];
      } else {
        string.push(...leadingBreak);
        leadingBreak = [];
      }

      string.push(...trailingBreaks);
      trailingBreaks = [];

      leadingBlank = isBlank(this.ch());

      while (!isBreakZ(this.ch())) {
        string.push(this.ch());
        this.skip();
        this.lookahead(1);
      }
      // break on EOF
      if (isZ(this.ch())) {
        break;
      }

      this.lookahead(2);
      this.readBreak(leadingBreak);

      // Eat the following indentation spaces and line breaks.
      const more = this.blockScalarBreaks(indent, trailingBreaks);
      indent = more.indent;
      trailingBreaks = more.breaks;
    }

    // Chomp the tail.
    if (chomping !== -1) {
      string.push(...leadingBreak);
    }

    if (chomping === 1) {
      string.push(...trailingBreaks);
    }

    return {
      mark: scalarMark,
      type: 'Scalar',
      style: literal ? TScalarStyle.Literal : TScalarStyle.Folded,
      value: string.join(''),
    };
  }

  blockScalarBreaks(indent, breaks) {
    let newIndent = indent;
    let maxIndent = 0;
    let newBreaks = breaks;
    for (;;) {
      this.lookahead(1);
      while ((newIndent === 0 || this.mark.col < newIndent) && this.at(0) === ' ') {
        this.skip();
        this.lookahead(1);
      }

      if (this.mark.col > maxIndent) {
        maxIndent = this.mark.col;
      }

      // Check for a tab character messing the indentation.
      if ((newIndent === 0 || this.mark.col < newIndent) && this.at(0) === '\t') {
        throw new ScanError(
          this.mark,
          'while scanning a block scalar, found a tab character where an indentation space is expected',
        );
      }

      if (!isBreak(this.ch())) {
        break;
      }

      this.lookahead(2);
      // Consume the line break.
      const acc = [];
      this.readBreak(acc);
      newBreaks.push(...acc);
    }

    if (newIndent === 0) {
      newIndent = maxIndent;
      if (newIndent < this.indent + 1) {
        newIndent = this.indent + 1;
      }
      if (newIndent < 1) {
        newIndent = 1;
      }
    }
    return { indent: newIndent, breaks: newBreaks };
  }

  fetchFlowScalar(single) {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    const tok = this.scanFlowScalar(single);

    // From spec: To ensure JSON compatibility, if a key inside a flow mapping is JSON-like,
    // YAML allows the following value to be specified adjacent to the ":".
    this.adjacentValueAllowedAt = this.mark.index;

    this.tokens.push(tok);
  }

  scanFlowScalar(single) {
    const startMark = this.mark.clone();

    const string = [];
    let leadingBreak = [];
    let trailingBreaks = [];
    let whitespaces = [];
    let leadingBlanks;

    // Eat the left quote.
    this.skip();

    for (;;) {
      // Check for a document indicator.
      this.lookahead(4);

      if (this.mark.col === 0 && (((this.at(0) === '-') && (this.at(1) === '-') &&
        (this.at(2) === '-')) || ((this.at(0) === '.') && (this.at(1) === '.') &&
        (this.at(2) === '.'))) && isBlankZ(this.at(3))) {
        throw new ScanError(
          startMark,
          'while scanning a quoted scalar, found unexpected document indicator',
        );
      }

      if (isZ(this.ch())) {
        throw new ScanError(
          startMark,
          'while scanning a quoted scalar, found unexpected end of stream',
        );
      }

      this.lookahead(2);

      leadingBlanks = false;
      // Consume non-blank characters.

      while (!isBlankZ(this.ch())) {
        const c = this.ch();
        if (c === "'" && this.at(1) === "'" && single) {
          string.push("'");
          this.skip();
          this.skip();
        } else if (c === "'" && single) {
          break;
        } else if (c === '"' && !single) {
          break;
        } else if (c === '\\' && !single && isBreak(this.at(1))) {
          this.lookahead(3);
          this.skip();
          this.skipLine();
          leadingBlanks = true;
          break;
        } else if (c === '\\' && !single) {
          let codeLength = 0;
          const esc = this.at(1);
          if (esc === '0') {
            string.push('\0');
          } else if (esc === 'a') {
            string.push('\x07');
          } else if (esc === 'b') {
            string.push('\x08');
          } else if (esc === 't' || esc === '\t') {
            string.push('\t');
          } else if (esc === 'n') {
            string.push('\n');
          } else if (esc === 'v') {
            string.push('\x0b');
          } else if (esc === 'f') {
            string.push('\x0c');
          } else if (esc === 'r') {
            string.push('\x0d');
          } else if (esc === 'e') {
            string.push('\x1b');
          } else if (esc === ' ') {
            string.push(' ');
          } else if (esc === '"') {
            string.push('"');
          } else if (esc === "'") {
            string.push("'");
          } else if (esc === '\\') {
            string.push('\\');
          } else if (esc === 'N') {
            string.push(String.fromCodePoint(0x85));
          } else if (esc === '_') {
            string.push(String.fromCodePoint(0xA0));
          } else if (esc === 'L') {
            string.push(String.fromCodePoint(0x2028));
          } else if (esc === 'P') {
            string.push(String.fromCodePoint(0x2029));
          } else if (esc === 'x') {
            codeLength = 2;
          } else if (esc === 'u') {
            codeLength = 4;
          } else if (esc === 'U') {
            codeLength = 8;
          } else {
            throw new ScanError(
              startMark,
              'while parsing a quoted scalar, found unknown escape character',
            );
          }
          this.skip();
          this.skip();
          // Consume an arbitrary escape code.
          if (codeLength > 0) {
            this.lookahead(codeLength);
            let value = 0;
            for (let i = 0; i < codeLength; i += 1) {
              if (!isHex(this.at(i))) {
                throw new ScanError(
                  startMark,
                  'while parsing a quoted scalar, did not find expected hexadecimal number',
                );
              }
              value = (value << 4) + asHex(this.at(i));
            }

            if (value > 0x10FFFF || (value >= 0xD800 && value <= 0xDFFF)) {
              throw new ScanError(
                startMark,
                'while parsing a quoted scalar, found invalid Unicode character escape code',
              );
            }

            string.push(String.fromCodePoint(value));

            for (let i = 0; i < codeLength; i += 1) {
              this.skip();
            }
          }
        } else {
          string.push(c);
          this.skip();
        }
        this.lookahead(2);
      }
      this.lookahead(1);
      if (this.ch() === "'" && single) {
        break;
      }
      if (this.ch() === '"' && !single) {
        break;
      }

      // Consume blank characters.
      while (isBlank(this.ch()) || isBreak(this.ch())) {
        if (isBlank(this.ch())) {
          // Consume a space or a tab character.
          if (leadingBlanks) {
            this.skip();
          } else {
            whitespaces.push(this.ch());
            this.skip();
          }
        } else {
          this.lookahead(2);
          // Check if it is a first line break.
          if (leadingBlanks) {
            this.readBreak(trailingBreaks);
          } else {
            whitespaces = [];
            this.readBreak(leadingBreak);
            leadingBlanks = true;
          }
        }
        this.lookahead(1);
      }
      // Join the whitespaces or fold line breaks.
      if (leadingBlanks) {
        if (leadingBreak.length === 0) {
          string.push(...leadingBreak);
          string.push(...trailingBreaks);
          trailingBreaks = [];
          leadingBreak = [];
        } else {
          if (trailingBreaks.length === 0) {
            string.push(' ');
          } else {
            string.push(...trailingBreaks);
            trailingBreaks = [];
          }
          leadingBreak = [];
        }
      } else {
        string.push(...whitespaces);
        whitespaces = [];
      }
    }

    // Eat the right quote.
    this.skip();

    return {
      mark: startMark,
      type: 'Scalar',
      style: single ? TScalarStyle.SingleQuoted : TScalarStyle.DoubleQuoted,
      value: string.join(''),
    };
  }

  fetchPlainScalar() {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    const tok = this.scanPlainScalar();

    this.tokens.push(tok);
  }

  scanPlainScalar() {
    const indent = this.indent + 1;
    const startMark = this.mark.clone();

    const string = [];
    let leadingBreak = [];
    let trailingBreaks = [];
    let whitespaces = [];
    let leadingBlanks = false;

    for (;;) {
      // Check for a document indicator.
      this.lookahead(4);

      if (this.mark.col === 0 && (((this.at(0) === '-') && (this.at(1) === '-') &&
        (this.at(2) === '-')) || ((this.at(0) === '.') && (this.at(1) === '.') &&
        (this.at(2) === '.'))) && isBlankZ(this.at(3))) {
        break;
      }

      if (this.ch() === '#') {
        break;
      }
      while (!isBlankZ(this.ch())) {
        // indicators can end a plain scalar, see 7.3.3. Plain Style
        const c = this.ch();
        if (c === ':' && (isBlankZ(this.at(1)) ||
          (this.flowLevel > 0 && isFlow(this.at(1))))) {
          break;
        }
        if ((c === ',' || c === '[' || c === ']' || c === '{' || c === '}') &&
          this.flowLevel > 0) {
          break;
        }

        if (leadingBlanks || whitespaces.length > 0) {
          if (leadingBlanks) {
            if (leadingBreak.length === 0) {
              string.push(...leadingBreak);
              string.push(...trailingBreaks);
              trailingBreaks = [];
              leadingBreak = [];
            } else {
              if (trailingBreaks.length === 0) {
                string.push(' ');
              } else {
                string.push(...trailingBreaks);
                trailingBreaks = [];
              }
              leadingBreak = [];
            }
            leadingBlanks = false;
          } else {
            string.push(...whitespaces);
            whitespaces = [];
          }
        }

        string.push(c);
        this.skip();
        this.lookahead(2);
      }
      // is the end?
      if (!(isBlank(this.ch()) || isBreak(this.ch()))) {
        break;
      }
      this.lookahead(1);

      while (isBlank(this.ch()) || isBreak(this.ch())) {
        if (isBlank(this.ch())) {
          if (leadingBlanks && this.mark.col < indent && this.ch() === '\t') {
            throw new ScanError(startMark, 'while scanning a plain scalar, found a tab');
          }

          if (leadingBlanks) {
            this.skip();
          } else {
            whitespaces.push(this.ch());
            this.skip();
          }
        } else {
          this.lookahead(2);
          // Check if it is a first line break
          if (leadingBlanks) {
            this.readBreak(trailingBreaks);
          } else {
            whitespaces = [];
            this.readBreak(leadingBreak);
            leadingBlanks = true;
          }
        }
        this.lookahead(1);
      }

      // check indentation level
      if (this.flowLevel === 0 && this.mark.col < indent) {
        break;
      }
    }

    if (leadingBlanks) {
      this.allowSimpleKey();
    }

    return { mark: startMark, type: 'Scalar', style: TScalarStyle.Plain, value: string.join('') };
  }

  fetchKey() {
    const startMark = this.mark.clone();
    if (this.flowLevel === 0) {
      // Check if we are allowed to start a new key (not necessarily simple).
      if (!this.simpleKeyAllowed) {
        throw new ScanError(this.mark, 'mapping keys are not allowed in this context');
      }
      this.rollIndent(startMark.col, null, 'BlockMappingStart', startMark);
    }

    this.removeSimpleKey();

    if (this.flowLevel === 0) {
      this.allowSimpleKey();
    } else {
      this.disallowSimpleKey();
    }

    this.skip();
    this.tokens.push({ mark: startMark, type: 'Key' });
  }

  fetchValue() {
    const sk = this.simpleKeys[this.simpleKeys.length - 1];
    const startMark = this.mark.clone();
    if (sk.possible) {
      // insert simple key
      const tok = { mark: sk.mark, type: 'Key' };
      const tokensParsed = this.tokensParsed;
      this.insertToken(sk.tokenNumber - tokensParsed, tok);

      // Add the BLOCK-MAPPING-START token if needed.
      this.rollIndent(sk.mark.col, sk.tokenNumber, 'BlockMappingStart', startMark);

      this.simpleKeys[this.simpleKeys.length - 1].possible = false;
      this.disallowSimpleKey();
    } else {
      // The ':' indicator follows a complex key.
      if (this.flowLevel === 0) {
        if (!this.simpleKeyAllowed) {
          throw new ScanError(startMark, 'mapping values are not allowed in this context');
        }

        this.rollIndent(startMark.col, null, 'BlockMappingStart', startMark);
      }

      if (this.flowLevel === 0) {
        this.allowSimpleKey();
      } else {
        this.disallowSimpleKey();
      }
    }
    this.skip();
    this.tokens.push({ mark: startMark, type: 'Value' });
  }

  rollIndent(col, number, tok, mark) {
    if (this.flowLevel > 0) {
      return;
    }

    if (this.indent < col) {
      this.indents.push(this.indent);
      this.indent = col;
      const tokensParsed = this.tokensParsed;
      if (number !== null) {
        this.insertToken(number - tokensParsed, { mark, type: tok });
      } else {
        this.tokens.push({ mark, type: tok });
      }
    }
  }

  unrollIndent(col) {
    if (this.flowLevel > 0) {
      return;
    }
    while (this.indent > col) {
      this.tokens.push({ mark: this.mark.clone(), type: 'BlockEnd' });
      this.indent = this.indents.pop();
    }
  }

  saveSimpleKey() {
    const required = this.flowLevel > 0 && this.indent === this.mark.col;
    if (this.simpleKeyAllowed) {
      const sk = new SimpleKey(this.mark.clone());
      sk.possible = true;
      sk.required = required;
      sk.tokenNumber = this.tokensParsed + this.tokens.length;

      this.removeSimpleKey();

      this.simpleKeys.pop();
      this.simpleKeys.push(sk);
    }
  }

  removeSimpleKey() {
    const last = this.simpleKeys[this.simpleKeys.length - 1];
    if (last.possible && last.required) {
      throw new ScanError(this.mark, 'simple key expected');
    }

    last.possible = false;
  }
}
