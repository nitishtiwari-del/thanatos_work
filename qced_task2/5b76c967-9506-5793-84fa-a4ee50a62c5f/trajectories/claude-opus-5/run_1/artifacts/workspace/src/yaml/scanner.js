// Port of the yaml-rust 0.4.5 scanner (src/scanner.rs).

export const TScalarStyle = {
  Plain: 'Plain',
  SingleQuoted: 'SingleQuoted',
  DoubleQuoted: 'DoubleQuoted',
  Literal: 'Literal',
  Foled: 'Foled',
};

export const TokenType = {
  StreamStart: 'StreamStart',
  StreamEnd: 'StreamEnd',
  VersionDirective: 'VersionDirective',
  TagDirective: 'TagDirective',
  DocumentStart: 'DocumentStart',
  DocumentEnd: 'DocumentEnd',
  BlockSequenceStart: 'BlockSequenceStart',
  BlockMappingStart: 'BlockMappingStart',
  BlockEnd: 'BlockEnd',
  FlowSequenceStart: 'FlowSequenceStart',
  FlowSequenceEnd: 'FlowSequenceEnd',
  FlowMappingStart: 'FlowMappingStart',
  FlowMappingEnd: 'FlowMappingEnd',
  BlockEntry: 'BlockEntry',
  FlowEntry: 'FlowEntry',
  Key: 'Key',
  Value: 'Value',
  Alias: 'Alias',
  Anchor: 'Anchor',
  Tag: 'Tag',
  Scalar: 'Scalar',
};

export function marker(index, line, col) {
  return { index, line, col };
}

export class ScanError extends Error {
  constructor(mark, info) {
    super(`${info} at line ${mark.line} column ${mark.col + 1}`);
    this.name = 'ScanError';
    this.mark = { ...mark };
    this.info = info;
  }
}

function token(mark, type, value) {
  return { mark: { ...mark }, type, value };
}

const isZ = (c) => c === '\0';
const isBreak = (c) => c === '\n' || c === '\r';
const isBreakz = (c) => isBreak(c) || isZ(c);
const isBlank = (c) => c === ' ' || c === '\t';
const isBlankz = (c) => isBlank(c) || isBreakz(c);
const isDigit = (c) => c >= '0' && c <= '9';
const isAlpha = (c) =>
  (c >= '0' && c <= '9') ||
  (c >= 'a' && c <= 'z') ||
  (c >= 'A' && c <= 'Z') ||
  c === '_' ||
  c === '-';
const isHex = (c) => (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
const isFlow = (c) => c === ',' || c === '[' || c === ']' || c === '{' || c === '}';

function asHex(c) {
  if (c >= '0' && c <= '9') return c.codePointAt(0) - 0x30;
  if (c >= 'a' && c <= 'f') return c.codePointAt(0) - 0x61 + 10;
  return c.codePointAt(0) - 0x41 + 10;
}

function utf8Len(codePoint) {
  if (codePoint < 0x80) return 1;
  if (codePoint < 0x800) return 2;
  if (codePoint < 0x10000) return 3;
  return 4;
}

function isValidScalarValue(code) {
  return code <= 0x10ffff && !(code >= 0xd800 && code <= 0xdfff);
}

/** A growable string, standing in for Rust's `String` locals. */
class Buf {
  constructor() {
    this.s = '';
  }

  push(c) {
    this.s += c;
  }

  pushStr(other) {
    this.s += other;
  }

  clear() {
    this.s = '';
  }

  isEmpty() {
    return this.s.length === 0;
  }
}

export class Scanner {
  constructor(source) {
    this.chars = Array.from(source);
    this.pos = 0;
    this.mark = marker(0, 1, 0);
    this.tokens = [];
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

  /** Iterator protocol of the Rust scanner: the next token, or null on end/error. */
  next() {
    if (this.error !== null) return null;
    try {
      return this.nextToken();
    } catch (error) {
      if (error instanceof ScanError) {
        this.error = error;
        return null;
      }
      throw error;
    }
  }

  getError() {
    return this.error;
  }

  streamStarted() {
    return this.streamStartProduced;
  }

  streamEnded() {
    return this.streamEndProduced;
  }

  at(offset) {
    const c = this.chars[this.pos + offset];
    return c === undefined ? '\0' : c;
  }

  ch() {
    return this.at(0);
  }

  chIs(c) {
    return this.at(0) === c;
  }

  skip() {
    const c = this.at(0);
    this.pos += 1;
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

  readBreak(buf) {
    if (this.at(0) === '\r' && this.at(1) === '\n') {
      buf.push('\n');
      this.skip();
      this.skip();
    } else {
      buf.push('\n');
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

  nextToken() {
    if (this.streamEndProduced) return null;

    if (!this.tokenAvailable) this.fetchMoreTokens();

    const t = this.tokens.shift();
    this.tokenAvailable = false;
    this.tokensParsed += 1;

    if (t.type === TokenType.StreamEnd) this.streamEndProduced = true;
    return t;
  }

  fetchMoreTokens() {
    for (;;) {
      let needMore = false;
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

      if (!needMore) break;
      this.fetchNextToken();
    }
    this.tokenAvailable = true;
  }

  fetchNextToken() {
    if (!this.streamStartProduced) {
      this.fetchStreamStart();
      return;
    }
    this.skipToNextToken();
    this.staleSimpleKeys();

    this.unrollIndent(this.mark.col);

    if (isZ(this.ch())) {
      this.fetchStreamEnd();
      return;
    }

    if (this.mark.col === 0 && this.chIs('%')) {
      this.fetchDirective();
      return;
    }

    if (
      this.mark.col === 0 &&
      this.at(0) === '-' &&
      this.at(1) === '-' &&
      this.at(2) === '-' &&
      isBlankz(this.at(3))
    ) {
      this.fetchDocumentIndicator(TokenType.DocumentStart);
      return;
    }

    if (
      this.mark.col === 0 &&
      this.at(0) === '.' &&
      this.at(1) === '.' &&
      this.at(2) === '.' &&
      isBlankz(this.at(3))
    ) {
      this.fetchDocumentIndicator(TokenType.DocumentEnd);
      return;
    }

    const c = this.at(0);
    const nc = this.at(1);
    switch (c) {
      case '[':
        this.fetchFlowCollectionStart(TokenType.FlowSequenceStart);
        return;
      case '{':
        this.fetchFlowCollectionStart(TokenType.FlowMappingStart);
        return;
      case ']':
        this.fetchFlowCollectionEnd(TokenType.FlowSequenceEnd);
        return;
      case '}':
        this.fetchFlowCollectionEnd(TokenType.FlowMappingEnd);
        return;
      case ',':
        this.fetchFlowEntry();
        return;
      case '*':
        this.fetchAnchor(true);
        return;
      case '&':
        this.fetchAnchor(false);
        return;
      case '!':
        this.fetchTag();
        return;
      case "'":
        this.fetchFlowScalar(true);
        return;
      case '"':
        this.fetchFlowScalar(false);
        return;
      default:
        break;
    }

    if (c === '-' && isBlankz(nc)) {
      this.fetchBlockEntry();
    } else if (c === '?' && isBlankz(nc)) {
      this.fetchKey();
    } else if (
      c === ':' &&
      (isBlankz(nc) ||
        (this.flowLevel > 0 && (isFlow(nc) || this.mark.index === this.adjacentValueAllowedAt)))
    ) {
      this.fetchValue();
    } else if (c === '|' && this.flowLevel === 0) {
      this.fetchBlockScalar(true);
    } else if (c === '>' && this.flowLevel === 0) {
      this.fetchBlockScalar(false);
    } else if (c === '-' && !isBlankz(nc)) {
      this.fetchPlainScalar();
    } else if ((c === ':' || c === '?') && !isBlankz(nc) && this.flowLevel === 0) {
      this.fetchPlainScalar();
    } else if (c === '%' || c === '@' || c === '`') {
      throw new ScanError(this.mark, `unexpected character: \`${c}'`);
    } else {
      this.fetchPlainScalar();
    }
  }

  staleSimpleKeys() {
    for (const sk of this.simpleKeys) {
      if (sk.possible && (sk.mark.line < this.mark.line || sk.mark.index + 1024 < this.mark.index)) {
        if (sk.required) throw new ScanError(this.mark, "simple key expect ':'");
        sk.possible = false;
      }
    }
  }

  skipToNextToken() {
    for (;;) {
      const c = this.ch();
      if (c === ' ') {
        this.skip();
      } else if (c === '\t' && (this.flowLevel > 0 || !this.simpleKeyAllowed)) {
        this.skip();
      } else if (c === '\n' || c === '\r') {
        this.skipLine();
        if (this.flowLevel === 0) this.allowSimpleKey();
      } else if (c === '#') {
        while (!isBreakz(this.ch())) this.skip();
      } else {
        break;
      }
    }
  }

  fetchStreamStart() {
    const mark = { ...this.mark };
    this.indent = -1;
    this.streamStartProduced = true;
    this.allowSimpleKey();
    this.tokens.push(token(mark, TokenType.StreamStart));
    this.simpleKeys.push({ possible: false, required: false, tokenNumber: 0, mark: marker(0, 0, 0) });
  }

  fetchStreamEnd() {
    if (this.mark.col !== 0) {
      this.mark.col = 0;
      this.mark.line += 1;
    }

    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.disallowSimpleKey();

    this.tokens.push(token(this.mark, TokenType.StreamEnd));
  }

  fetchDirective() {
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.disallowSimpleKey();

    this.tokens.push(this.scanDirective());
  }

  scanDirective() {
    const startMark = { ...this.mark };
    this.skip();

    const name = this.scanDirectiveName();
    let tok;
    if (name === 'YAML') {
      tok = this.scanVersionDirectiveValue(startMark);
    } else if (name === 'TAG') {
      tok = this.scanTagDirectiveValue(startMark);
    } else {
      while (!isBreakz(this.ch())) this.skip();
      tok = token(startMark, TokenType.TagDirective, { handle: '', prefix: '' });
    }

    while (isBlank(this.ch())) this.skip();

    if (this.ch() === '#') {
      while (!isBreakz(this.ch())) this.skip();
    }

    if (!isBreakz(this.ch())) {
      throw new ScanError(
        startMark,
        'while scanning a directive, did not find expected comment or line break'
      );
    }

    if (isBreak(this.ch())) this.skipLine();

    return tok;
  }

  scanVersionDirectiveValue(mark) {
    while (isBlank(this.ch())) this.skip();

    const major = this.scanVersionDirectiveNumber(mark);

    if (this.ch() !== '.') {
      throw new ScanError(
        mark,
        "while scanning a YAML directive, did not find expected digit or '.' character"
      );
    }
    this.skip();

    const minor = this.scanVersionDirectiveNumber(mark);
    return token(mark, TokenType.VersionDirective, { major, minor });
  }

  scanDirectiveName() {
    const startMark = { ...this.mark };
    let string = '';
    while (isAlpha(this.ch())) {
      string += this.ch();
      this.skip();
    }

    if (string.length === 0) {
      throw new ScanError(
        startMark,
        'while scanning a directive, could not find expected directive name'
      );
    }

    if (!isBlankz(this.ch())) {
      throw new ScanError(
        startMark,
        'while scanning a directive, found unexpected non-alphabetical character'
      );
    }

    return string;
  }

  scanVersionDirectiveNumber(mark) {
    let val = 0;
    let length = 0;
    while (isDigit(this.ch())) {
      if (length + 1 > 9) {
        throw new ScanError(
          mark,
          'while scanning a YAML directive, found extremely long version number'
        );
      }
      length += 1;
      val = val * 10 + (this.ch().codePointAt(0) - 0x30);
      this.skip();
    }

    if (length === 0) {
      throw new ScanError(
        mark,
        'while scanning a YAML directive, did not find expected version number'
      );
    }

    return val;
  }

  scanTagDirectiveValue(mark) {
    while (isBlank(this.ch())) this.skip();
    const handle = this.scanTagHandle(true, mark);

    while (isBlank(this.ch())) this.skip();

    const prefix = this.scanTagUri('', mark);

    if (isBlankz(this.ch())) {
      return token(mark, TokenType.TagDirective, { handle, prefix });
    }
    throw new ScanError(mark, 'while scanning TAG, did not find expected whitespace or line break');
  }

  fetchTag() {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    this.tokens.push(this.scanTag());
  }

  scanTag() {
    const startMark = { ...this.mark };
    let handle = '';
    let suffix;

    if (this.at(1) === '<') {
      this.skip();
      this.skip();
      suffix = this.scanTagUri('', startMark);

      if (this.ch() !== '>') {
        throw new ScanError(startMark, "while scanning a tag, did not find the expected '>'");
      }
      this.skip();
    } else {
      handle = this.scanTagHandle(false, startMark);
      if (handle.length >= 2 && handle.startsWith('!') && handle.endsWith('!')) {
        suffix = this.scanTagUri('', startMark);
      } else {
        suffix = this.scanTagUri(handle, startMark);
        handle = '!';
        if (suffix.length === 0) {
          handle = '';
          suffix = '!';
        }
      }
    }

    if (isBlankz(this.ch())) {
      return token(startMark, TokenType.Tag, { handle, suffix });
    }
    throw new ScanError(
      startMark,
      'while scanning a tag, did not find expected whitespace or line break'
    );
  }

  scanTagHandle(directive, mark) {
    let string = '';
    if (this.ch() !== '!') {
      throw new ScanError(mark, "while scanning a tag, did not find expected '!'");
    }

    string += this.ch();
    this.skip();

    while (isAlpha(this.ch())) {
      string += this.ch();
      this.skip();
    }

    if (this.ch() === '!') {
      string += this.ch();
      this.skip();
    } else if (directive && string !== '!') {
      throw new ScanError(mark, "while parsing a tag directive, did not find expected '!'");
    }
    return string;
  }

  scanTagUri(head, mark) {
    const headChars = Array.from(head);
    let length = headChars.reduce((acc, c) => acc + utf8Len(c.codePointAt(0)), 0);
    let string = '';

    if (length > 1) string += headChars.slice(1).join('');

    for (;;) {
      const c = this.ch();
      const allowed =
        ';/?:@&'.includes(c) || "=+$,.!~*'()[]".includes(c) || c === '%' || isAlpha(c);
      if (!allowed) break;

      if (c === '%') {
        string += this.scanUriEscapes(mark);
      } else {
        string += c;
        this.skip();
      }

      length += 1;
    }

    if (length === 0) {
      throw new ScanError(mark, 'while parsing a tag, did not find expected tag URI');
    }

    return string;
  }

  scanUriEscapes(mark) {
    let width = 0;
    let code = 0;
    for (;;) {
      if (!(this.ch() === '%' && isHex(this.at(1)) && isHex(this.at(2)))) {
        throw new ScanError(mark, 'while parsing a tag, did not find URI escaped octet');
      }

      const octet = (asHex(this.at(1)) << 4) + asHex(this.at(2));
      if (width === 0) {
        if ((octet & 0x80) === 0x00) width = 1;
        else if ((octet & 0xe0) === 0xc0) width = 2;
        else if ((octet & 0xf0) === 0xe0) width = 3;
        else if ((octet & 0xf8) === 0xf0) width = 4;
        else throw new ScanError(mark, 'while parsing a tag, found an incorrect leading UTF-8 octet');
        code = octet;
      } else {
        if ((octet & 0xc0) !== 0x80) {
          throw new ScanError(mark, 'while parsing a tag, found an incorrect trailing UTF-8 octet');
        }
        code = code * 256 + octet;
      }

      this.skip();
      this.skip();
      this.skip();

      width -= 1;
      if (width === 0) break;
    }

    if (!isValidScalarValue(code)) {
      throw new ScanError(mark, 'while parsing a tag, found an invalid UTF-8 codepoint');
    }
    return String.fromCodePoint(code);
  }

  fetchAnchor(alias) {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    this.tokens.push(this.scanAnchor(alias));
  }

  scanAnchor(alias) {
    let string = '';
    const startMark = { ...this.mark };

    this.skip();
    while (isAlpha(this.ch())) {
      string += this.ch();
      this.skip();
    }

    const c = this.ch();
    const badFollow = !(isBlankz(c) || "?:,]}%@`".includes(c));
    if (string.length === 0 || badFollow) {
      throw new ScanError(
        startMark,
        'while scanning an anchor or alias, did not find expected alphabetic or numeric character'
      );
    }

    return token(startMark, alias ? TokenType.Alias : TokenType.Anchor, string);
  }

  fetchFlowCollectionStart(tokenKind) {
    this.saveSimpleKey();
    this.increaseFlowLevel();
    this.allowSimpleKey();

    const startMark = { ...this.mark };
    this.skip();

    this.tokens.push(token(startMark, tokenKind));
  }

  fetchFlowCollectionEnd(tokenKind) {
    this.removeSimpleKey();
    this.decreaseFlowLevel();
    this.disallowSimpleKey();

    const startMark = { ...this.mark };
    this.skip();

    this.tokens.push(token(startMark, tokenKind));
  }

  fetchFlowEntry() {
    this.removeSimpleKey();
    this.allowSimpleKey();

    const startMark = { ...this.mark };
    this.skip();

    this.tokens.push(token(startMark, TokenType.FlowEntry));
  }

  increaseFlowLevel() {
    this.simpleKeys.push({ possible: false, required: false, tokenNumber: 0, mark: marker(0, 0, 0) });
    if (this.flowLevel === 255) throw new ScanError(this.mark, 'recursion limit exceeded');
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
      if (!this.simpleKeyAllowed) {
        throw new ScanError(this.mark, 'block sequence entries are not allowed in this context');
      }
      const mark = { ...this.mark };
      this.rollIndent(mark.col, null, TokenType.BlockSequenceStart, mark);
    } else {
      throw new ScanError(this.mark, '"-" is only valid inside a block');
    }
    this.removeSimpleKey();
    this.allowSimpleKey();

    const startMark = { ...this.mark };
    this.skip();

    this.tokens.push(token(startMark, TokenType.BlockEntry));
  }

  fetchDocumentIndicator(t) {
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.disallowSimpleKey();

    const mark = { ...this.mark };

    this.skip();
    this.skip();
    this.skip();

    this.tokens.push(token(mark, t));
  }

  fetchBlockScalar(literal) {
    this.saveSimpleKey();
    this.allowSimpleKey();
    this.tokens.push(this.scanBlockScalar(literal));
  }

  scanBlockScalar(literal) {
    let startMark = { ...this.mark };
    let chomping = 0;
    let increment = 0;
    const indent = { value: 0 };
    let leadingBlank = false;

    const string = new Buf();
    const leadingBreak = new Buf();
    const trailingBreaks = new Buf();

    this.skip();

    if (this.ch() === '+' || this.ch() === '-') {
      chomping = this.ch() === '+' ? 1 : -1;
      this.skip();
      if (isDigit(this.ch())) {
        if (this.ch() === '0') {
          throw new ScanError(
            startMark,
            'while scanning a block scalar, found an indentation indicator equal to 0'
          );
        }
        increment = this.ch().codePointAt(0) - 0x30;
        this.skip();
      }
    } else if (isDigit(this.ch())) {
      if (this.ch() === '0') {
        throw new ScanError(
          startMark,
          'while scanning a block scalar, found an indentation indicator equal to 0'
        );
      }
      increment = this.ch().codePointAt(0) - 0x30;
      this.skip();
      if (this.ch() === '+' || this.ch() === '-') {
        chomping = this.ch() === '+' ? 1 : -1;
        this.skip();
      }
    }

    while (isBlank(this.ch())) this.skip();

    if (this.ch() === '#') {
      while (!isBreakz(this.ch())) this.skip();
    }

    if (!isBreakz(this.ch())) {
      throw new ScanError(
        startMark,
        'while scanning a block scalar, did not find expected comment or line break'
      );
    }

    if (isBreak(this.ch())) this.skipLine();

    if (increment > 0) {
      indent.value = this.indent >= 0 ? this.indent + increment : increment;
    }
    this.blockScalarBreaks(indent, trailingBreaks);

    startMark = { ...this.mark };

    while (this.mark.col === indent.value && !isZ(this.ch())) {
      const trailingBlank = isBlank(this.ch());
      if (!literal && !leadingBreak.isEmpty() && !leadingBlank && !trailingBlank) {
        if (trailingBreaks.isEmpty()) string.push(' ');
        leadingBreak.clear();
      } else {
        string.pushStr(leadingBreak.s);
        leadingBreak.clear();
      }

      string.pushStr(trailingBreaks.s);
      trailingBreaks.clear();

      leadingBlank = isBlank(this.ch());

      while (!isBreakz(this.ch())) {
        string.push(this.ch());
        this.skip();
      }
      if (isZ(this.ch())) break;

      this.readBreak(leadingBreak);
      this.blockScalarBreaks(indent, trailingBreaks);
    }

    if (chomping !== -1) string.pushStr(leadingBreak.s);
    if (chomping === 1) string.pushStr(trailingBreaks.s);

    const style = literal ? TScalarStyle.Literal : TScalarStyle.Foled;
    return token(startMark, TokenType.Scalar, { style, value: string.s });
  }

  blockScalarBreaks(indent, breaks) {
    let maxIndent = 0;
    for (;;) {
      while ((indent.value === 0 || this.mark.col < indent.value) && this.at(0) === ' ') {
        this.skip();
      }

      if (this.mark.col > maxIndent) maxIndent = this.mark.col;

      if ((indent.value === 0 || this.mark.col < indent.value) && this.at(0) === '\t') {
        throw new ScanError(
          this.mark,
          'while scanning a block scalar, found a tab character where an indentation space is expected'
        );
      }

      if (!isBreak(this.ch())) break;

      this.readBreak(breaks);
    }

    if (indent.value === 0) {
      indent.value = maxIndent;
      if (indent.value < this.indent + 1) indent.value = this.indent + 1;
      if (indent.value < 1) indent.value = 1;
    }
  }

  fetchFlowScalar(single) {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    const tok = this.scanFlowScalar(single);
    this.adjacentValueAllowedAt = this.mark.index;
    this.tokens.push(tok);
  }

  scanFlowScalar(single) {
    const startMark = { ...this.mark };

    const string = new Buf();
    const leadingBreak = new Buf();
    const trailingBreaks = new Buf();
    const whitespaces = new Buf();
    let leadingBlanks;

    this.skip();

    for (;;) {
      if (
        this.mark.col === 0 &&
        ((this.at(0) === '-' && this.at(1) === '-' && this.at(2) === '-') ||
          (this.at(0) === '.' && this.at(1) === '.' && this.at(2) === '.')) &&
        isBlankz(this.at(3))
      ) {
        throw new ScanError(
          startMark,
          'while scanning a quoted scalar, found unexpected document indicator'
        );
      }

      if (isZ(this.ch())) {
        throw new ScanError(startMark, 'while scanning a quoted scalar, found unexpected end of stream');
      }

      leadingBlanks = false;

      while (!isBlankz(this.ch())) {
        const c = this.ch();
        if (c === "'" && this.at(1) === "'" && single) {
          string.push("'");
          this.skip();
          this.skip();
        } else if ((c === "'" && single) || (c === '"' && !single)) {
          break;
        } else if (c === '\\' && !single && isBreak(this.at(1))) {
          this.skip();
          this.skipLine();
          leadingBlanks = true;
          break;
        } else if (c === '\\' && !single) {
          this.scanEscapeSequence(string, startMark);
        } else {
          string.push(c);
          this.skip();
        }
      }

      if ((this.ch() === "'" && single) || (this.ch() === '"' && !single)) break;

      while (isBlank(this.ch()) || isBreak(this.ch())) {
        if (isBlank(this.ch())) {
          if (leadingBlanks) {
            this.skip();
          } else {
            whitespaces.push(this.ch());
            this.skip();
          }
        } else if (leadingBlanks) {
          this.readBreak(trailingBreaks);
        } else {
          whitespaces.clear();
          this.readBreak(leadingBreak);
          leadingBlanks = true;
        }
      }

      if (leadingBlanks) {
        if (leadingBreak.isEmpty()) {
          string.pushStr(leadingBreak.s);
          string.pushStr(trailingBreaks.s);
          trailingBreaks.clear();
          leadingBreak.clear();
        } else {
          if (trailingBreaks.isEmpty()) {
            string.push(' ');
          } else {
            string.pushStr(trailingBreaks.s);
            trailingBreaks.clear();
          }
          leadingBreak.clear();
        }
      } else {
        string.pushStr(whitespaces.s);
        whitespaces.clear();
      }
    }

    this.skip();

    const style = single ? TScalarStyle.SingleQuoted : TScalarStyle.DoubleQuoted;
    return token(startMark, TokenType.Scalar, { style, value: string.s });
  }

  scanEscapeSequence(string, startMark) {
    const simple = {
      0: '\0',
      a: '\x07',
      b: '\x08',
      t: '\t',
      '\t': '\t',
      n: '\n',
      v: '\x0b',
      f: '\x0c',
      r: '\x0d',
      e: '\x1b',
      ' ': '\x20',
      '"': '"',
      "'": "'",
      '\\': '\\',
      N: '\u0085',
      _: '\u00a0',
      L: '\u2028',
      P: '\u2029',
    };
    const lengths = { x: 2, u: 4, U: 8 };

    const esc = this.at(1);
    let codeLength = 0;
    if (Object.hasOwn(simple, esc)) {
      string.push(simple[esc]);
    } else if (Object.hasOwn(lengths, esc)) {
      codeLength = lengths[esc];
    } else {
      throw new ScanError(startMark, 'while parsing a quoted scalar, found unknown escape character');
    }
    this.skip();
    this.skip();

    if (codeLength > 0) {
      let value = 0;
      for (let i = 0; i < codeLength; i += 1) {
        if (!isHex(this.at(i))) {
          throw new ScanError(
            startMark,
            'while parsing a quoted scalar, did not find expected hexadecimal number'
          );
        }
        value = value * 16 + asHex(this.at(i));
      }

      if (!isValidScalarValue(value)) {
        throw new ScanError(
          startMark,
          'while parsing a quoted scalar, found invalid Unicode character escape code'
        );
      }
      string.push(String.fromCodePoint(value));

      for (let i = 0; i < codeLength; i += 1) this.skip();
    }
  }

  fetchPlainScalar() {
    this.saveSimpleKey();
    this.disallowSimpleKey();

    this.tokens.push(this.scanPlainScalar());
  }

  scanPlainScalar() {
    const indent = this.indent + 1;
    const startMark = { ...this.mark };

    const string = new Buf();
    const leadingBreak = new Buf();
    const trailingBreaks = new Buf();
    const whitespaces = new Buf();
    let leadingBlanks = false;

    for (;;) {
      if (
        this.mark.col === 0 &&
        ((this.at(0) === '-' && this.at(1) === '-' && this.at(2) === '-') ||
          (this.at(0) === '.' && this.at(1) === '.' && this.at(2) === '.')) &&
        isBlankz(this.at(3))
      ) {
        break;
      }

      if (this.ch() === '#') break;

      while (!isBlankz(this.ch())) {
        const c = this.ch();
        if (c === ':' && (isBlankz(this.at(1)) || (this.flowLevel > 0 && isFlow(this.at(1))))) break;
        if (isFlow(c) && this.flowLevel > 0) break;

        if (leadingBlanks || !whitespaces.isEmpty()) {
          if (leadingBlanks) {
            if (leadingBreak.isEmpty()) {
              string.pushStr(leadingBreak.s);
              string.pushStr(trailingBreaks.s);
              trailingBreaks.clear();
              leadingBreak.clear();
            } else {
              if (trailingBreaks.isEmpty()) {
                string.push(' ');
              } else {
                string.pushStr(trailingBreaks.s);
                trailingBreaks.clear();
              }
              leadingBreak.clear();
            }
            leadingBlanks = false;
          } else {
            string.pushStr(whitespaces.s);
            whitespaces.clear();
          }
        }

        string.push(c);
        this.skip();
      }

      if (!(isBlank(this.ch()) || isBreak(this.ch()))) break;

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
        } else if (leadingBlanks) {
          this.readBreak(trailingBreaks);
        } else {
          whitespaces.clear();
          this.readBreak(leadingBreak);
          leadingBlanks = true;
        }
      }

      if (this.flowLevel === 0 && this.mark.col < indent) break;
    }

    if (leadingBlanks) this.allowSimpleKey();

    return token(startMark, TokenType.Scalar, { style: TScalarStyle.Plain, value: string.s });
  }

  fetchKey() {
    const startMark = { ...this.mark };
    if (this.flowLevel === 0) {
      if (!this.simpleKeyAllowed) {
        throw new ScanError(this.mark, 'mapping keys are not allowed in this context');
      }
      this.rollIndent(startMark.col, null, TokenType.BlockMappingStart, startMark);
    }

    this.removeSimpleKey();

    if (this.flowLevel === 0) this.allowSimpleKey();
    else this.disallowSimpleKey();

    this.skip();
    this.tokens.push(token(startMark, TokenType.Key));
  }

  fetchValue() {
    const sk = { ...this.simpleKeys[this.simpleKeys.length - 1] };
    const startMark = { ...this.mark };
    if (sk.possible) {
      this.insertToken(sk.tokenNumber - this.tokensParsed, token(sk.mark, TokenType.Key));
      this.rollIndent(sk.mark.col, sk.tokenNumber, TokenType.BlockMappingStart, startMark);

      this.simpleKeys[this.simpleKeys.length - 1].possible = false;
      this.disallowSimpleKey();
    } else {
      if (this.flowLevel === 0) {
        if (!this.simpleKeyAllowed) {
          throw new ScanError(startMark, 'mapping values are not allowed in this context');
        }
        this.rollIndent(startMark.col, null, TokenType.BlockMappingStart, startMark);
      }

      if (this.flowLevel === 0) this.allowSimpleKey();
      else this.disallowSimpleKey();
    }
    this.skip();
    this.tokens.push(token(startMark, TokenType.Value));
  }

  rollIndent(col, number, tokenKind, mark) {
    if (this.flowLevel > 0) return;

    if (this.indent < col) {
      this.indents.push(this.indent);
      this.indent = col;
      if (number !== null) {
        this.insertToken(number - this.tokensParsed, token(mark, tokenKind));
      } else {
        this.tokens.push(token(mark, tokenKind));
      }
    }
  }

  unrollIndent(col) {
    if (this.flowLevel > 0) return;
    while (this.indent > col) {
      this.tokens.push(token(this.mark, TokenType.BlockEnd));
      this.indent = this.indents.pop();
    }
  }

  saveSimpleKey() {
    const required = this.flowLevel > 0 && this.indent === this.mark.col;
    if (this.simpleKeyAllowed) {
      const sk = {
        possible: true,
        required,
        tokenNumber: this.tokensParsed + this.tokens.length,
        mark: { ...this.mark },
      };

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
