// Port of yaml-rust 0.4.5 (scanner, parser and `YamlLoader`), the YAML reader the Rust version of
// vivid used for both themes and the filetype database.  Error texts, scalar typing, mapping order
// and key identity follow that crate, because they are visible in vivid's output.

import { yamlParsingError } from './errors.js';

export const PLAIN = 'plain';
const SINGLE_QUOTED = 'single-quoted';
const DOUBLE_QUOTED = 'double-quoted';
const LITERAL = 'literal';
const FOLDED = 'folded';

const TOKEN = {
  streamStart: 'stream-start',
  streamEnd: 'stream-end',
  versionDirective: 'version-directive',
  tagDirective: 'tag-directive',
  documentStart: 'document-start',
  documentEnd: 'document-end',
  blockSequenceStart: 'block-sequence-start',
  blockMappingStart: 'block-mapping-start',
  blockEnd: 'block-end',
  flowSequenceStart: 'flow-sequence-start',
  flowSequenceEnd: 'flow-sequence-end',
  flowMappingStart: 'flow-mapping-start',
  flowMappingEnd: 'flow-mapping-end',
  blockEntry: 'block-entry',
  flowEntry: 'flow-entry',
  key: 'key',
  value: 'value',
  alias: 'alias',
  anchor: 'anchor',
  tag: 'tag',
  scalar: 'scalar',
};

const EVENT = {
  streamStart: 'stream-start',
  streamEnd: 'stream-end',
  documentStart: 'document-start',
  documentEnd: 'document-end',
  alias: 'alias',
  scalar: 'scalar',
  sequenceStart: 'sequence-start',
  sequenceEnd: 'sequence-end',
  mappingStart: 'mapping-start',
  mappingEnd: 'mapping-end',
};

class ScanError extends Error {
  constructor(mark, info) {
    super(info);
    this.name = 'ScanError';
    this.mark = mark;
    this.info = info;
  }
}

function scanError(mark, info) {
  return new ScanError({ ...mark }, info);
}

function isZ(c) {
  return c === '\0';
}

function isBreak(c) {
  return c === '\n' || c === '\r';
}

function isBreakz(c) {
  return isBreak(c) || isZ(c);
}

function isBlank(c) {
  return c === ' ' || c === '\t';
}

function isBlankz(c) {
  return isBlank(c) || isBreakz(c);
}

function isDigit(c) {
  return c >= '0' && c <= '9';
}

function isAlpha(c) {
  return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c === '_' || c === '-';
}

function isHex(c) {
  return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
}

function asHex(c) {
  if (c >= '0' && c <= '9') {
    return c.codePointAt(0) - 0x30;
  }
  if (c >= 'a' && c <= 'f') {
    return c.codePointAt(0) - 0x61 + 10;
  }
  return c.codePointAt(0) - 0x41 + 10;
}

function isFlow(c) {
  return c === ',' || c === '[' || c === ']' || c === '{' || c === '}';
}

class Scanner {
  constructor(characters) {
    this.characters = characters;
    this.position = 0;
    this.mark = { index: 0, line: 1, col: 0 };
    this.tokens = [];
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

  at(offset) {
    const character = this.characters[this.position + offset];
    return character === undefined ? '\0' : character;
  }

  ch() {
    return this.at(0);
  }

  skip() {
    const character = this.at(0);
    this.position += 1;
    this.mark.index += 1;
    if (character === '\n') {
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

  readBreak() {
    if (this.at(0) === '\r' && this.at(1) === '\n') {
      this.skip();
      this.skip();
    } else {
      this.skip();
    }
    return '\n';
  }

  insertToken(position, token) {
    this.tokens.splice(position, 0, token);
  }

  allowSimpleKey() {
    this.simpleKeyAllowed = true;
  }

  disallowSimpleKey() {
    this.simpleKeyAllowed = false;
  }

  nextToken() {
    if (this.streamEndProduced) {
      return null;
    }
    if (!this.tokenAvailable) {
      this.fetchMoreTokens();
    }
    const token = this.tokens.shift();
    this.tokenAvailable = false;
    this.tokensParsed += 1;
    if (token.type === TOKEN.streamEnd) {
      this.streamEndProduced = true;
    }
    return token;
  }

  fetchMoreTokens() {
    for (;;) {
      let needMore = false;
      if (this.tokens.length === 0) {
        needMore = true;
      } else {
        this.staleSimpleKeys();
        for (const key of this.simpleKeys) {
          if (key.possible && key.tokenNumber === this.tokensParsed) {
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

    if (this.mark.col === 0 && this.ch() === '%') {
      this.fetchDirective();
      return;
    }

    if (this.mark.col === 0 && this.at(0) === '-' && this.at(1) === '-' && this.at(2) === '-' && isBlankz(this.at(3))) {
      this.fetchDocumentIndicator(TOKEN.documentStart);
      return;
    }

    if (this.mark.col === 0 && this.at(0) === '.' && this.at(1) === '.' && this.at(2) === '.' && isBlankz(this.at(3))) {
      this.fetchDocumentIndicator(TOKEN.documentEnd);
      return;
    }

    const c = this.at(0);
    const nc = this.at(1);
    if (c === '[') {
      this.fetchFlowCollectionStart(TOKEN.flowSequenceStart);
    } else if (c === '{') {
      this.fetchFlowCollectionStart(TOKEN.flowMappingStart);
    } else if (c === ']') {
      this.fetchFlowCollectionEnd(TOKEN.flowSequenceEnd);
    } else if (c === '}') {
      this.fetchFlowCollectionEnd(TOKEN.flowMappingEnd);
    } else if (c === ',') {
      this.fetchFlowEntry();
    } else if (c === '-' && isBlankz(nc)) {
      this.fetchBlockEntry();
    } else if (c === '?' && isBlankz(nc)) {
      this.fetchKey();
    } else if (
      c === ':' &&
      (isBlankz(nc) || (this.flowLevel > 0 && (isFlow(nc) || this.mark.index === this.adjacentValueAllowedAt)))
    ) {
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
    } else if (c === '-' && !isBlankz(nc)) {
      this.fetchPlainScalar();
    } else if ((c === ':' || c === '?') && !isBlankz(nc) && this.flowLevel === 0) {
      this.fetchPlainScalar();
    } else if (c === '%' || c === '@' || c === '`') {
      throw scanError(this.mark, `unexpected character: \`${c}'`);
    } else {
      this.fetchPlainScalar();
    }
  }

  staleSimpleKeys() {
    for (const key of this.simpleKeys) {
      if (key.possible && (key.mark.line < this.mark.line || key.mark.index + 1024 < this.mark.index)) {
        if (key.required) {
          throw scanError(this.mark, "simple key expect ':'");
        }
        key.possible = false;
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
        if (this.flowLevel === 0) {
          this.allowSimpleKey();
        }
      } else if (c === '#') {
        while (!isBreakz(this.ch())) {
          this.skip();
        }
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
    this.tokens.push({ mark, type: TOKEN.streamStart });
    this.simpleKeys.push(newSimpleKey({ index: 0, line: 0, col: 0 }));
  }

  fetchStreamEnd() {
    if (this.mark.col !== 0) {
      this.mark.col = 0;
      this.mark.line += 1;
    }
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.disallowSimpleKey();
    this.tokens.push({ mark: { ...this.mark }, type: TOKEN.streamEnd });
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
    let token;
    if (name === 'YAML') {
      token = this.scanVersionDirectiveValue(startMark);
    } else if (name === 'TAG') {
      token = this.scanTagDirectiveValue(startMark);
    } else {
      while (!isBreakz(this.ch())) {
        this.skip();
      }
      token = { mark: startMark, type: TOKEN.tagDirective, handle: '', prefix: '' };
    }

    while (isBlank(this.ch())) {
      this.skip();
    }

    if (this.ch() === '#') {
      while (!isBreakz(this.ch())) {
        this.skip();
      }
    }

    if (!isBreakz(this.ch())) {
      throw scanError(startMark, 'while scanning a directive, did not find expected comment or line break');
    }

    if (isBreak(this.ch())) {
      this.skipLine();
    }

    return token;
  }

  scanVersionDirectiveValue(mark) {
    while (isBlank(this.ch())) {
      this.skip();
    }
    const major = this.scanVersionDirectiveNumber(mark);
    if (this.ch() !== '.') {
      throw scanError(mark, "while scanning a YAML directive, did not find expected digit or '.' character");
    }
    this.skip();
    const minor = this.scanVersionDirectiveNumber(mark);
    return { mark, type: TOKEN.versionDirective, major, minor };
  }

  scanDirectiveName() {
    const startMark = { ...this.mark };
    let name = '';
    while (isAlpha(this.ch())) {
      name += this.ch();
      this.skip();
    }
    if (name.length === 0) {
      throw scanError(startMark, 'while scanning a directive, could not find expected directive name');
    }
    if (!isBlankz(this.ch())) {
      throw scanError(startMark, 'while scanning a directive, found unexpected non-alphabetical character');
    }
    return name;
  }

  scanVersionDirectiveNumber(mark) {
    let value = 0;
    let length = 0;
    while (isDigit(this.ch())) {
      if (length + 1 > 9) {
        throw scanError(mark, 'while scanning a YAML directive, found extremely long version number');
      }
      length += 1;
      value = value * 10 + (this.ch().codePointAt(0) - 0x30);
      this.skip();
    }
    if (length === 0) {
      throw scanError(mark, 'while scanning a YAML directive, did not find expected version number');
    }
    return value;
  }

  scanTagDirectiveValue(mark) {
    while (isBlank(this.ch())) {
      this.skip();
    }
    const handle = this.scanTagHandle(true, mark);
    while (isBlank(this.ch())) {
      this.skip();
    }
    const prefix = this.scanTagUri(true, '', mark);
    if (isBlankz(this.ch())) {
      return { mark, type: TOKEN.tagDirective, handle, prefix };
    }
    throw scanError(mark, 'while scanning TAG, did not find expected whitespace or line break');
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
      suffix = this.scanTagUri(false, '', startMark);
      if (this.ch() !== '>') {
        throw scanError(startMark, "while scanning a tag, did not find the expected '>'");
      }
      this.skip();
    } else {
      handle = this.scanTagHandle(false, startMark);
      if (handle.length >= 2 && handle.startsWith('!') && handle.endsWith('!')) {
        suffix = this.scanTagUri(false, '', startMark);
      } else {
        suffix = this.scanTagUri(false, handle, startMark);
        handle = '!';
        if (suffix.length === 0) {
          handle = '';
          suffix = '!';
        }
      }
    }

    if (isBlankz(this.ch())) {
      return { mark: startMark, type: TOKEN.tag, handle, suffix };
    }
    throw scanError(startMark, 'while scanning a tag, did not find expected whitespace or line break');
  }

  scanTagHandle(directive, mark) {
    let text = '';
    if (this.ch() !== '!') {
      throw scanError(mark, "while scanning a tag, did not find expected '!'");
    }
    text += this.ch();
    this.skip();
    while (isAlpha(this.ch())) {
      text += this.ch();
      this.skip();
    }
    if (this.ch() === '!') {
      text += this.ch();
      this.skip();
    } else if (directive && text !== '!') {
      throw scanError(mark, "while parsing a tag directive, did not find expected '!'");
    }
    return text;
  }

  scanTagUri(directive, head, mark) {
    let length = head.length;
    let text = '';
    if (length > 1) {
      text += head.slice(1);
    }

    for (;;) {
      const c = this.ch();
      if (!(";/?:@&=+$,.!~*'()[]%".includes(c) || isAlpha(c))) {
        break;
      }
      if (c === '%') {
        text += this.scanUriEscapes(directive, mark);
      } else {
        text += c;
        this.skip();
      }
      length += 1;
    }

    if (length === 0) {
      throw scanError(mark, 'while parsing a tag, did not find expected tag URI');
    }
    return text;
  }

  scanUriEscapes(directive, mark) {
    let width = 0;
    let code = 0;
    for (;;) {
      if (!(this.ch() === '%' && isHex(this.at(1)) && isHex(this.at(2)))) {
        throw scanError(mark, 'while parsing a tag, did not find URI escaped octet');
      }
      const octet = (asHex(this.at(1)) << 4) + asHex(this.at(2));
      if (width === 0) {
        if ((octet & 0x80) === 0x00) {
          width = 1;
        } else if ((octet & 0xe0) === 0xc0) {
          width = 2;
        } else if ((octet & 0xf0) === 0xe0) {
          width = 3;
        } else if ((octet & 0xf8) === 0xf0) {
          width = 4;
        } else {
          throw scanError(mark, 'while parsing a tag, found an incorrect leading UTF-8 octet');
        }
        code = octet;
      } else {
        if ((octet & 0xc0) !== 0x80) {
          throw scanError(mark, 'while parsing a tag, found an incorrect trailing UTF-8 octet');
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
    const character = codePointToString(code);
    if (character === null) {
      throw scanError(mark, 'while parsing a tag, found an invalid UTF-8 codepoint');
    }
    return character;
  }

  fetchAnchor(alias) {
    this.saveSimpleKey();
    this.disallowSimpleKey();
    this.tokens.push(this.scanAnchor(alias));
  }

  scanAnchor(alias) {
    let name = '';
    const startMark = { ...this.mark };
    this.skip();
    while (isAlpha(this.ch())) {
      name += this.ch();
      this.skip();
    }
    const c = this.ch();
    const terminated = isBlankz(c) || '?:,]}%@`'.includes(c);
    if (name.length === 0 || !terminated) {
      throw scanError(
        startMark,
        'while scanning an anchor or alias, did not find expected alphabetic or numeric character',
      );
    }
    return { mark: startMark, type: alias ? TOKEN.alias : TOKEN.anchor, name };
  }

  fetchFlowCollectionStart(type) {
    this.saveSimpleKey();
    this.increaseFlowLevel();
    this.allowSimpleKey();
    const startMark = { ...this.mark };
    this.skip();
    this.tokens.push({ mark: startMark, type });
  }

  fetchFlowCollectionEnd(type) {
    this.removeSimpleKey();
    this.decreaseFlowLevel();
    this.disallowSimpleKey();
    const startMark = { ...this.mark };
    this.skip();
    this.tokens.push({ mark: startMark, type });
  }

  fetchFlowEntry() {
    this.removeSimpleKey();
    this.allowSimpleKey();
    const startMark = { ...this.mark };
    this.skip();
    this.tokens.push({ mark: startMark, type: TOKEN.flowEntry });
  }

  increaseFlowLevel() {
    this.simpleKeys.push(newSimpleKey({ index: 0, line: 0, col: 0 }));
    if (this.flowLevel === 255) {
      throw scanError(this.mark, 'recursion limit exceeded');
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
      if (!this.simpleKeyAllowed) {
        throw scanError(this.mark, 'block sequence entries are not allowed in this context');
      }
      const mark = { ...this.mark };
      this.rollIndent(mark.col, null, TOKEN.blockSequenceStart, mark);
    } else {
      throw scanError(this.mark, '"-" is only valid inside a block');
    }
    this.removeSimpleKey();
    this.allowSimpleKey();
    const startMark = { ...this.mark };
    this.skip();
    this.tokens.push({ mark: startMark, type: TOKEN.blockEntry });
  }

  fetchDocumentIndicator(type) {
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.disallowSimpleKey();
    const mark = { ...this.mark };
    this.skip();
    this.skip();
    this.skip();
    this.tokens.push({ mark, type });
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
    let indent = 0;
    let trailingBlank;
    let leadingBlank = false;

    let text = '';
    let leadingBreak = '';
    let trailingBreaks = '';

    this.skip();

    if (this.ch() === '+' || this.ch() === '-') {
      chomping = this.ch() === '+' ? 1 : -1;
      this.skip();
      if (isDigit(this.ch())) {
        if (this.ch() === '0') {
          throw scanError(startMark, 'while scanning a block scalar, found an indentation indicator equal to 0');
        }
        increment = this.ch().codePointAt(0) - 0x30;
        this.skip();
      }
    } else if (isDigit(this.ch())) {
      if (this.ch() === '0') {
        throw scanError(startMark, 'while scanning a block scalar, found an indentation indicator equal to 0');
      }
      increment = this.ch().codePointAt(0) - 0x30;
      this.skip();
      if (this.ch() === '+' || this.ch() === '-') {
        chomping = this.ch() === '+' ? 1 : -1;
        this.skip();
      }
    }

    while (isBlank(this.ch())) {
      this.skip();
    }

    if (this.ch() === '#') {
      while (!isBreakz(this.ch())) {
        this.skip();
      }
    }

    if (!isBreakz(this.ch())) {
      throw scanError(startMark, 'while scanning a block scalar, did not find expected comment or line break');
    }

    if (isBreak(this.ch())) {
      this.skipLine();
    }

    if (increment > 0) {
      indent = this.indent >= 0 ? this.indent + increment : increment;
    }

    let breaks = this.blockScalarBreaks(indent);
    indent = breaks.indent;
    trailingBreaks += breaks.breaks;

    startMark = { ...this.mark };

    while (this.mark.col === indent && !isZ(this.ch())) {
      trailingBlank = isBlank(this.ch());
      if (!literal && leadingBreak.length !== 0 && !leadingBlank && !trailingBlank) {
        if (trailingBreaks.length === 0) {
          text += ' ';
        }
        leadingBreak = '';
      } else {
        text += leadingBreak;
        leadingBreak = '';
      }

      text += trailingBreaks;
      trailingBreaks = '';

      leadingBlank = isBlank(this.ch());

      while (!isBreakz(this.ch())) {
        text += this.ch();
        this.skip();
      }

      if (isZ(this.ch())) {
        break;
      }

      leadingBreak += this.readBreak();

      breaks = this.blockScalarBreaks(indent);
      indent = breaks.indent;
      trailingBreaks += breaks.breaks;
    }

    if (chomping !== -1) {
      text += leadingBreak;
    }
    if (chomping === 1) {
      text += trailingBreaks;
    }

    return { mark: startMark, type: TOKEN.scalar, style: literal ? LITERAL : FOLDED, value: text };
  }

  blockScalarBreaks(indent) {
    let maxIndent = 0;
    let breaks = '';
    for (;;) {
      while ((indent === 0 || this.mark.col < indent) && this.at(0) === ' ') {
        this.skip();
      }
      if (this.mark.col > maxIndent) {
        maxIndent = this.mark.col;
      }
      if ((indent === 0 || this.mark.col < indent) && this.at(0) === '\t') {
        throw scanError(
          this.mark,
          'while scanning a block scalar, found a tab character where an indentation space is expected',
        );
      }
      if (!isBreak(this.ch())) {
        break;
      }
      breaks += this.readBreak();
    }

    if (indent === 0) {
      indent = maxIndent;
      if (indent < this.indent + 1) {
        indent = this.indent + 1;
      }
      if (indent < 1) {
        indent = 1;
      }
    }
    return { indent, breaks };
  }

  fetchFlowScalar(single) {
    this.saveSimpleKey();
    this.disallowSimpleKey();
    const token = this.scanFlowScalar(single);
    this.adjacentValueAllowedAt = this.mark.index;
    this.tokens.push(token);
  }

  scanFlowScalar(single) {
    const startMark = { ...this.mark };

    let text = '';
    let leadingBreak = '';
    let trailingBreaks = '';
    let whitespaces = '';
    let leadingBlanks;

    this.skip();

    outer: for (;;) {
      if (
        this.mark.col === 0 &&
        ((this.at(0) === '-' && this.at(1) === '-' && this.at(2) === '-') ||
          (this.at(0) === '.' && this.at(1) === '.' && this.at(2) === '.')) &&
        isBlankz(this.at(3))
      ) {
        throw scanError(startMark, 'while scanning a quoted scalar, found unexpected document indicator');
      }

      if (isZ(this.ch())) {
        throw scanError(startMark, 'while scanning a quoted scalar, found unexpected end of stream');
      }

      leadingBlanks = false;

      while (!isBlankz(this.ch())) {
        const c = this.ch();
        if (c === "'" && this.at(1) === "'" && single) {
          text += "'";
          this.skip();
          this.skip();
        } else if (c === "'" && single) {
          break;
        } else if (c === '"' && !single) {
          break;
        } else if (c === '\\' && !single && isBreak(this.at(1))) {
          this.skip();
          this.skipLine();
          leadingBlanks = true;
          break;
        } else if (c === '\\' && !single) {
          let codeLength = 0;
          const escape = this.at(1);
          if (escape === '0') {
            text += '\0';
          } else if (escape === 'a') {
            text += '\x07';
          } else if (escape === 'b') {
            text += '\x08';
          } else if (escape === 't' || escape === '\t') {
            text += '\t';
          } else if (escape === 'n') {
            text += '\n';
          } else if (escape === 'v') {
            text += '\x0b';
          } else if (escape === 'f') {
            text += '\x0c';
          } else if (escape === 'r') {
            text += '\x0d';
          } else if (escape === 'e') {
            text += '\x1b';
          } else if (escape === ' ') {
            text += '\x20';
          } else if (escape === '"') {
            text += '"';
          } else if (escape === "'") {
            text += "'";
          } else if (escape === '\\') {
            text += '\\';
          } else if (escape === 'N') {
            text += '\u0085';
          } else if (escape === '_') {
            text += '\u00a0';
          } else if (escape === 'L') {
            text += '\u2028';
          } else if (escape === 'P') {
            text += '\u2029';
          } else if (escape === 'x') {
            codeLength = 2;
          } else if (escape === 'u') {
            codeLength = 4;
          } else if (escape === 'U') {
            codeLength = 8;
          } else {
            throw scanError(startMark, 'while parsing a quoted scalar, found unknown escape character');
          }
          this.skip();
          this.skip();
          if (codeLength > 0) {
            let value = 0;
            for (let i = 0; i < codeLength; i += 1) {
              if (!isHex(this.at(i))) {
                throw scanError(
                  startMark,
                  'while parsing a quoted scalar, did not find expected hexadecimal number',
                );
              }
              value = (value << 4) + asHex(this.at(i));
            }
            const character = codePointToString(value);
            if (character === null) {
              throw scanError(
                startMark,
                'while parsing a quoted scalar, found invalid Unicode character escape code',
              );
            }
            text += character;
            for (let i = 0; i < codeLength; i += 1) {
              this.skip();
            }
          }
        } else {
          text += c;
          this.skip();
        }
      }

      if ((this.ch() === "'" && single) || (this.ch() === '"' && !single)) {
        break outer;
      }

      while (isBlank(this.ch()) || isBreak(this.ch())) {
        if (isBlank(this.ch())) {
          if (leadingBlanks) {
            this.skip();
          } else {
            whitespaces += this.ch();
            this.skip();
          }
        } else if (leadingBlanks) {
          trailingBreaks += this.readBreak();
        } else {
          whitespaces = '';
          leadingBreak += this.readBreak();
          leadingBlanks = true;
        }
      }

      if (leadingBlanks) {
        if (leadingBreak.length === 0) {
          text += leadingBreak;
          text += trailingBreaks;
          trailingBreaks = '';
          leadingBreak = '';
        } else {
          if (trailingBreaks.length === 0) {
            text += ' ';
          } else {
            text += trailingBreaks;
            trailingBreaks = '';
          }
          leadingBreak = '';
        }
      } else {
        text += whitespaces;
        whitespaces = '';
      }
    }

    this.skip();

    return {
      mark: startMark,
      type: TOKEN.scalar,
      style: single ? SINGLE_QUOTED : DOUBLE_QUOTED,
      value: text,
    };
  }

  fetchPlainScalar() {
    this.saveSimpleKey();
    this.disallowSimpleKey();
    this.tokens.push(this.scanPlainScalar());
  }

  scanPlainScalar() {
    const indent = this.indent + 1;
    const startMark = { ...this.mark };

    let text = '';
    let leadingBreak = '';
    let trailingBreaks = '';
    let whitespaces = '';
    let leadingBlanks = false;

    outer: for (;;) {
      if (
        this.mark.col === 0 &&
        ((this.at(0) === '-' && this.at(1) === '-' && this.at(2) === '-') ||
          (this.at(0) === '.' && this.at(1) === '.' && this.at(2) === '.')) &&
        isBlankz(this.at(3))
      ) {
        break;
      }

      if (this.ch() === '#') {
        break;
      }

      while (!isBlankz(this.ch())) {
        const c = this.ch();
        if (c === ':' && (isBlankz(this.at(1)) || (this.flowLevel > 0 && isFlow(this.at(1))))) {
          break;
        }
        if (this.flowLevel > 0 && (c === ',' || c === '[' || c === ']' || c === '{' || c === '}')) {
          break;
        }

        if (leadingBlanks || whitespaces.length !== 0) {
          if (leadingBlanks) {
            if (leadingBreak.length === 0) {
              text += leadingBreak;
              text += trailingBreaks;
              trailingBreaks = '';
              leadingBreak = '';
            } else {
              if (trailingBreaks.length === 0) {
                text += ' ';
              } else {
                text += trailingBreaks;
                trailingBreaks = '';
              }
              leadingBreak = '';
            }
            leadingBlanks = false;
          } else {
            text += whitespaces;
            whitespaces = '';
          }
        }

        text += c;
        this.skip();
      }

      if (!(isBlank(this.ch()) || isBreak(this.ch()))) {
        break outer;
      }

      while (isBlank(this.ch()) || isBreak(this.ch())) {
        if (isBlank(this.ch())) {
          if (leadingBlanks && this.mark.col < indent && this.ch() === '\t') {
            throw scanError(startMark, 'while scanning a plain scalar, found a tab');
          }
          if (leadingBlanks) {
            this.skip();
          } else {
            whitespaces += this.ch();
            this.skip();
          }
        } else if (leadingBlanks) {
          trailingBreaks += this.readBreak();
        } else {
          whitespaces = '';
          leadingBreak += this.readBreak();
          leadingBlanks = true;
        }
      }

      if (this.flowLevel === 0 && this.mark.col < indent) {
        break;
      }
    }

    if (leadingBlanks) {
      this.allowSimpleKey();
    }

    return { mark: startMark, type: TOKEN.scalar, style: PLAIN, value: text };
  }

  fetchKey() {
    const startMark = { ...this.mark };
    if (this.flowLevel === 0) {
      if (!this.simpleKeyAllowed) {
        throw scanError(this.mark, 'mapping keys are not allowed in this context');
      }
      this.rollIndent(startMark.col, null, TOKEN.blockMappingStart, startMark);
    }

    this.removeSimpleKey();

    if (this.flowLevel === 0) {
      this.allowSimpleKey();
    } else {
      this.disallowSimpleKey();
    }

    this.skip();
    this.tokens.push({ mark: startMark, type: TOKEN.key });
  }

  fetchValue() {
    const simpleKey = this.simpleKeys[this.simpleKeys.length - 1];
    const startMark = { ...this.mark };
    if (simpleKey.possible) {
      this.insertToken(simpleKey.tokenNumber - this.tokensParsed, {
        mark: { ...simpleKey.mark },
        type: TOKEN.key,
      });
      this.rollIndent(simpleKey.mark.col, simpleKey.tokenNumber, TOKEN.blockMappingStart, startMark);
      this.simpleKeys[this.simpleKeys.length - 1].possible = false;
      this.disallowSimpleKey();
    } else {
      if (this.flowLevel === 0) {
        if (!this.simpleKeyAllowed) {
          throw scanError(startMark, 'mapping values are not allowed in this context');
        }
        this.rollIndent(startMark.col, null, TOKEN.blockMappingStart, startMark);
      }
      if (this.flowLevel === 0) {
        this.allowSimpleKey();
      } else {
        this.disallowSimpleKey();
      }
    }
    this.skip();
    this.tokens.push({ mark: startMark, type: TOKEN.value });
  }

  rollIndent(col, number, type, mark) {
    if (this.flowLevel > 0) {
      return;
    }
    if (this.indent < col) {
      this.indents.push(this.indent);
      this.indent = col;
      const token = { mark: { ...mark }, type };
      if (number === null) {
        this.tokens.push(token);
      } else {
        this.insertToken(number - this.tokensParsed, token);
      }
    }
  }

  unrollIndent(col) {
    if (this.flowLevel > 0) {
      return;
    }
    while (this.indent > col) {
      this.tokens.push({ mark: { ...this.mark }, type: TOKEN.blockEnd });
      this.indent = this.indents.pop();
    }
  }

  saveSimpleKey() {
    const required = this.flowLevel > 0 && this.indent === this.mark.col;
    if (this.simpleKeyAllowed) {
      const key = newSimpleKey({ ...this.mark });
      key.possible = true;
      key.required = required;
      key.tokenNumber = this.tokensParsed + this.tokens.length;

      this.removeSimpleKey();
      this.simpleKeys.pop();
      this.simpleKeys.push(key);
    }
  }

  removeSimpleKey() {
    const last = this.simpleKeys[this.simpleKeys.length - 1];
    if (last.possible && last.required) {
      throw scanError(this.mark, 'simple key expected');
    }
    last.possible = false;
  }
}

function newSimpleKey(mark) {
  return { possible: false, required: false, tokenNumber: 0, mark };
}

function codePointToString(code) {
  if (code > 0x10ffff || (code >= 0xd800 && code <= 0xdfff)) {
    return null;
  }
  return String.fromCodePoint(code);
}

const STATE = {
  streamStart: 'stream-start',
  implicitDocumentStart: 'implicit-document-start',
  documentStart: 'document-start',
  documentContent: 'document-content',
  documentEnd: 'document-end',
  blockNode: 'block-node',
  blockSequenceFirstEntry: 'block-sequence-first-entry',
  blockSequenceEntry: 'block-sequence-entry',
  indentlessSequenceEntry: 'indentless-sequence-entry',
  blockMappingFirstKey: 'block-mapping-first-key',
  blockMappingKey: 'block-mapping-key',
  blockMappingValue: 'block-mapping-value',
  flowSequenceFirstEntry: 'flow-sequence-first-entry',
  flowSequenceEntry: 'flow-sequence-entry',
  flowSequenceEntryMappingKey: 'flow-sequence-entry-mapping-key',
  flowSequenceEntryMappingValue: 'flow-sequence-entry-mapping-value',
  flowSequenceEntryMappingEnd: 'flow-sequence-entry-mapping-end',
  flowMappingFirstKey: 'flow-mapping-first-key',
  flowMappingKey: 'flow-mapping-key',
  flowMappingValue: 'flow-mapping-value',
  flowMappingEmptyValue: 'flow-mapping-empty-value',
  end: 'end',
};

function emptyScalar() {
  return { type: EVENT.scalar, value: '~', style: PLAIN, anchorId: 0, tag: null };
}

function emptyScalarWithAnchor(anchorId, tag) {
  return { type: EVENT.scalar, value: '', style: PLAIN, anchorId, tag };
}

class Parser {
  constructor(characters) {
    this.scanner = new Scanner(characters);
    this.states = [];
    this.state = STATE.streamStart;
    this.token = null;
    this.current = null;
    this.anchors = new Map();
    this.anchorId = 1;
  }

  next() {
    if (this.current === null) {
      return this.parse();
    }
    const current = this.current;
    this.current = null;
    return current;
  }

  peekToken() {
    if (this.token === null) {
      this.token = this.scanNextToken();
    }
    return this.token;
  }

  scanNextToken() {
    const token = this.scanner.nextToken();
    if (token === null) {
      throw scanError(this.scanner.mark, 'unexpected eof');
    }
    return token;
  }

  fetchToken() {
    const token = this.token;
    this.token = null;
    return token;
  }

  skip() {
    this.token = null;
  }

  popState() {
    this.state = this.states.pop();
  }

  pushState(state) {
    this.states.push(state);
  }

  parse() {
    if (this.state === STATE.end) {
      return { event: { type: EVENT.streamEnd }, mark: { ...this.scanner.mark } };
    }
    return this.stateMachine();
  }

  load(receiver) {
    if (!this.scanner.streamStartProduced) {
      const first = this.next();
      receiver.onEvent(first.event, first.mark);
    }
    if (this.scanner.streamEndProduced) {
      receiver.onEvent({ type: EVENT.streamEnd }, { ...this.scanner.mark });
      return;
    }
    for (;;) {
      const next = this.next();
      if (next.event.type === EVENT.streamEnd) {
        receiver.onEvent(next.event, next.mark);
        return;
      }
      this.anchors.clear();
      this.loadDocument(next.event, next.mark, receiver);
    }
  }

  loadDocument(firstEvent, mark, receiver) {
    receiver.onEvent(firstEvent, mark);

    const node = this.next();
    this.loadNode(node.event, node.mark, receiver);

    const end = this.next();
    receiver.onEvent(end.event, end.mark);
  }

  loadNode(firstEvent, mark, receiver) {
    if (firstEvent.type === EVENT.alias || firstEvent.type === EVENT.scalar) {
      receiver.onEvent(firstEvent, mark);
    } else if (firstEvent.type === EVENT.sequenceStart) {
      receiver.onEvent(firstEvent, mark);
      this.loadSequence(receiver);
    } else if (firstEvent.type === EVENT.mappingStart) {
      receiver.onEvent(firstEvent, mark);
      this.loadMapping(receiver);
    }
  }

  loadMapping(receiver) {
    let key = this.next();
    while (key.event.type !== EVENT.mappingEnd) {
      this.loadNode(key.event, key.mark, receiver);
      const value = this.next();
      this.loadNode(value.event, value.mark, receiver);
      key = this.next();
    }
    receiver.onEvent(key.event, key.mark);
  }

  loadSequence(receiver) {
    let item = this.next();
    while (item.event.type !== EVENT.sequenceEnd) {
      this.loadNode(item.event, item.mark, receiver);
      item = this.next();
    }
    receiver.onEvent(item.event, item.mark);
  }

  stateMachine() {
    switch (this.state) {
      case STATE.streamStart:
        return this.streamStart();
      case STATE.implicitDocumentStart:
        return this.documentStart(true);
      case STATE.documentStart:
        return this.documentStart(false);
      case STATE.documentContent:
        return this.documentContent();
      case STATE.documentEnd:
        return this.documentEnd();
      case STATE.blockNode:
        return this.parseNode(true, false);
      case STATE.blockMappingFirstKey:
        return this.blockMappingKey(true);
      case STATE.blockMappingKey:
        return this.blockMappingKey(false);
      case STATE.blockMappingValue:
        return this.blockMappingValue();
      case STATE.blockSequenceFirstEntry:
        return this.blockSequenceEntry(true);
      case STATE.blockSequenceEntry:
        return this.blockSequenceEntry(false);
      case STATE.flowSequenceFirstEntry:
        return this.flowSequenceEntry(true);
      case STATE.flowSequenceEntry:
        return this.flowSequenceEntry(false);
      case STATE.flowMappingFirstKey:
        return this.flowMappingKey(true);
      case STATE.flowMappingKey:
        return this.flowMappingKey(false);
      case STATE.flowMappingValue:
        return this.flowMappingValue(false);
      case STATE.indentlessSequenceEntry:
        return this.indentlessSequenceEntry();
      case STATE.flowSequenceEntryMappingKey:
        return this.flowSequenceEntryMappingKey();
      case STATE.flowSequenceEntryMappingValue:
        return this.flowSequenceEntryMappingValue();
      case STATE.flowSequenceEntryMappingEnd:
        return this.flowSequenceEntryMappingEnd();
      default:
        return this.flowMappingValue(true); // STATE.flowMappingEmptyValue
    }
  }

  streamStart() {
    const token = this.peekToken();
    if (token.type === TOKEN.streamStart) {
      this.state = STATE.implicitDocumentStart;
      this.skip();
      return { event: { type: EVENT.streamStart }, mark: token.mark };
    }
    throw scanError(token.mark, 'did not find expected <stream-start>');
  }

  documentStart(implicit) {
    if (!implicit) {
      while (this.peekToken().type === TOKEN.documentEnd) {
        this.skip();
      }
    }

    const token = this.peekToken();
    if (token.type === TOKEN.streamEnd) {
      this.state = STATE.end;
      this.skip();
      return { event: { type: EVENT.streamEnd }, mark: token.mark };
    }
    if (
      token.type === TOKEN.versionDirective ||
      token.type === TOKEN.tagDirective ||
      token.type === TOKEN.documentStart
    ) {
      return this.explicitDocumentStart();
    }
    if (implicit) {
      this.processDirectives();
      this.pushState(STATE.documentEnd);
      this.state = STATE.blockNode;
      return { event: { type: EVENT.documentStart }, mark: token.mark };
    }
    return this.explicitDocumentStart();
  }

  processDirectives() {
    for (;;) {
      const type = this.peekToken().type;
      if (type !== TOKEN.versionDirective && type !== TOKEN.tagDirective) {
        break;
      }
      this.skip();
    }
  }

  explicitDocumentStart() {
    this.processDirectives();
    const token = this.peekToken();
    if (token.type === TOKEN.documentStart) {
      this.pushState(STATE.documentEnd);
      this.state = STATE.documentContent;
      this.skip();
      return { event: { type: EVENT.documentStart }, mark: token.mark };
    }
    throw scanError(token.mark, 'did not find expected <document start>');
  }

  documentContent() {
    const token = this.peekToken();
    if (
      token.type === TOKEN.versionDirective ||
      token.type === TOKEN.tagDirective ||
      token.type === TOKEN.documentStart ||
      token.type === TOKEN.documentEnd ||
      token.type === TOKEN.streamEnd
    ) {
      this.popState();
      return { event: emptyScalar(), mark: token.mark };
    }
    return this.parseNode(true, false);
  }

  documentEnd() {
    const token = this.peekToken();
    const mark = token.mark;
    if (token.type === TOKEN.documentEnd) {
      this.skip();
    }
    this.state = STATE.documentStart;
    return { event: { type: EVENT.documentEnd }, mark };
  }

  registerAnchor(name) {
    const id = this.anchorId;
    this.anchorId += 1;
    this.anchors.set(name, id);
    return id;
  }

  parseNode(block, indentlessSequence) {
    let anchorId = 0;
    let tag = null;

    let token = this.peekToken();
    if (token.type === TOKEN.alias) {
      this.popState();
      const aliasToken = this.fetchToken();
      const id = this.anchors.get(aliasToken.name);
      if (id === undefined) {
        throw scanError(aliasToken.mark, 'while parsing node, found unknown anchor');
      }
      return { event: { type: EVENT.alias, id }, mark: aliasToken.mark };
    }
    if (token.type === TOKEN.anchor) {
      const anchorToken = this.fetchToken();
      anchorId = this.registerAnchor(anchorToken.name);
      if (this.peekToken().type === TOKEN.tag) {
        tag = this.fetchToken();
      }
    } else if (token.type === TOKEN.tag) {
      tag = this.fetchToken();
      if (this.peekToken().type === TOKEN.anchor) {
        const anchorToken = this.fetchToken();
        anchorId = this.registerAnchor(anchorToken.name);
      }
    }

    token = this.peekToken();
    if (token.type === TOKEN.blockEntry && indentlessSequence) {
      this.state = STATE.indentlessSequenceEntry;
      return { event: { type: EVENT.sequenceStart, anchorId }, mark: token.mark };
    }
    if (token.type === TOKEN.scalar) {
      this.popState();
      const scalar = this.fetchToken();
      return {
        event: { type: EVENT.scalar, value: scalar.value, style: scalar.style, anchorId, tag },
        mark: scalar.mark,
      };
    }
    if (token.type === TOKEN.flowSequenceStart) {
      this.state = STATE.flowSequenceFirstEntry;
      return { event: { type: EVENT.sequenceStart, anchorId }, mark: token.mark };
    }
    if (token.type === TOKEN.flowMappingStart) {
      this.state = STATE.flowMappingFirstKey;
      return { event: { type: EVENT.mappingStart, anchorId }, mark: token.mark };
    }
    if (token.type === TOKEN.blockSequenceStart && block) {
      this.state = STATE.blockSequenceFirstEntry;
      return { event: { type: EVENT.sequenceStart, anchorId }, mark: token.mark };
    }
    if (token.type === TOKEN.blockMappingStart && block) {
      this.state = STATE.blockMappingFirstKey;
      return { event: { type: EVENT.mappingStart, anchorId }, mark: token.mark };
    }
    if (tag !== null || anchorId > 0) {
      this.popState();
      return { event: emptyScalarWithAnchor(anchorId, tag), mark: token.mark };
    }
    throw scanError(token.mark, 'while parsing a node, did not find expected node content');
  }

  blockMappingKey(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    const token = this.peekToken();
    if (token.type === TOKEN.key) {
      this.skip();
      const next = this.peekToken();
      if (next.type === TOKEN.key || next.type === TOKEN.value || next.type === TOKEN.blockEnd) {
        this.state = STATE.blockMappingValue;
        return { event: emptyScalar(), mark: next.mark };
      }
      this.pushState(STATE.blockMappingValue);
      return this.parseNode(true, true);
    }
    if (token.type === TOKEN.value) {
      this.state = STATE.blockMappingValue;
      return { event: emptyScalar(), mark: token.mark };
    }
    if (token.type === TOKEN.blockEnd) {
      this.popState();
      this.skip();
      return { event: { type: EVENT.mappingEnd }, mark: token.mark };
    }
    throw scanError(token.mark, 'while parsing a block mapping, did not find expected key');
  }

  blockMappingValue() {
    const token = this.peekToken();
    if (token.type === TOKEN.value) {
      this.skip();
      const next = this.peekToken();
      if (next.type === TOKEN.key || next.type === TOKEN.value || next.type === TOKEN.blockEnd) {
        this.state = STATE.blockMappingKey;
        return { event: emptyScalar(), mark: next.mark };
      }
      this.pushState(STATE.blockMappingKey);
      return this.parseNode(true, true);
    }
    this.state = STATE.blockMappingKey;
    return { event: emptyScalar(), mark: token.mark };
  }

  flowMappingKey(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    let token = this.peekToken();
    let mark = token.mark;
    if (token.type !== TOKEN.flowMappingEnd) {
      if (!first) {
        token = this.peekToken();
        if (token.type === TOKEN.flowEntry) {
          this.skip();
        } else {
          throw scanError(token.mark, "while parsing a flow mapping, did not find expected ',' or '}'");
        }
      }

      token = this.peekToken();
      if (token.type === TOKEN.key) {
        this.skip();
        const next = this.peekToken();
        if (
          next.type === TOKEN.value ||
          next.type === TOKEN.flowEntry ||
          next.type === TOKEN.flowMappingEnd
        ) {
          this.state = STATE.flowMappingValue;
          return { event: emptyScalar(), mark: next.mark };
        }
        this.pushState(STATE.flowMappingValue);
        return this.parseNode(false, false);
      }
      if (token.type === TOKEN.value) {
        this.state = STATE.flowMappingValue;
        return { event: emptyScalar(), mark: token.mark };
      }
      if (token.type !== TOKEN.flowMappingEnd) {
        this.pushState(STATE.flowMappingEmptyValue);
        return this.parseNode(false, false);
      }
    }

    this.popState();
    this.skip();
    return { event: { type: EVENT.mappingEnd }, mark };
  }

  flowMappingValue(empty) {
    let mark;
    if (empty) {
      mark = this.peekToken().mark;
      this.state = STATE.flowMappingKey;
      return { event: emptyScalar(), mark };
    }
    const token = this.peekToken();
    mark = token.mark;
    if (token.type === TOKEN.value) {
      this.skip();
      const next = this.peekToken().type;
      if (next !== TOKEN.flowEntry && next !== TOKEN.flowMappingEnd) {
        this.pushState(STATE.flowMappingKey);
        return this.parseNode(false, false);
      }
    }
    this.state = STATE.flowMappingKey;
    return { event: emptyScalar(), mark };
  }

  flowSequenceEntry(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    let token = this.peekToken();
    if (token.type === TOKEN.flowSequenceEnd) {
      this.popState();
      this.skip();
      return { event: { type: EVENT.sequenceEnd }, mark: token.mark };
    }
    if (!first) {
      if (token.type === TOKEN.flowEntry) {
        this.skip();
      } else {
        throw scanError(token.mark, "while parsing a flow sequence, expected ',' or ']'");
      }
    }
    token = this.peekToken();
    if (token.type === TOKEN.flowSequenceEnd) {
      this.popState();
      this.skip();
      return { event: { type: EVENT.sequenceEnd }, mark: token.mark };
    }
    if (token.type === TOKEN.key) {
      this.state = STATE.flowSequenceEntryMappingKey;
      this.skip();
      return { event: { type: EVENT.mappingStart, anchorId: 0 }, mark: token.mark };
    }
    this.pushState(STATE.flowSequenceEntry);
    return this.parseNode(false, false);
  }

  indentlessSequenceEntry() {
    let token = this.peekToken();
    if (token.type !== TOKEN.blockEntry) {
      this.popState();
      return { event: { type: EVENT.sequenceEnd }, mark: token.mark };
    }
    this.skip();
    token = this.peekToken();
    if (
      token.type === TOKEN.blockEntry ||
      token.type === TOKEN.key ||
      token.type === TOKEN.value ||
      token.type === TOKEN.blockEnd
    ) {
      this.state = STATE.indentlessSequenceEntry;
      return { event: emptyScalar(), mark: token.mark };
    }
    this.pushState(STATE.indentlessSequenceEntry);
    return this.parseNode(true, false);
  }

  blockSequenceEntry(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    const token = this.peekToken();
    if (token.type === TOKEN.blockEnd) {
      this.popState();
      this.skip();
      return { event: { type: EVENT.sequenceEnd }, mark: token.mark };
    }
    if (token.type === TOKEN.blockEntry) {
      this.skip();
      const next = this.peekToken();
      if (next.type === TOKEN.blockEntry || next.type === TOKEN.blockEnd) {
        this.state = STATE.blockSequenceEntry;
        return { event: emptyScalar(), mark: next.mark };
      }
      this.pushState(STATE.blockSequenceEntry);
      return this.parseNode(true, false);
    }
    throw scanError(token.mark, "while parsing a block collection, did not find expected '-' indicator");
  }

  flowSequenceEntryMappingKey() {
    const token = this.peekToken();
    if (
      token.type === TOKEN.value ||
      token.type === TOKEN.flowEntry ||
      token.type === TOKEN.flowSequenceEnd
    ) {
      this.skip();
      this.state = STATE.flowSequenceEntryMappingValue;
      return { event: emptyScalar(), mark: token.mark };
    }
    this.pushState(STATE.flowSequenceEntryMappingValue);
    return this.parseNode(false, false);
  }

  flowSequenceEntryMappingValue() {
    const token = this.peekToken();
    if (token.type === TOKEN.value) {
      this.skip();
      this.state = STATE.flowSequenceEntryMappingValue;
      const next = this.peekToken();
      if (next.type === TOKEN.flowEntry || next.type === TOKEN.flowSequenceEnd) {
        this.state = STATE.flowSequenceEntryMappingEnd;
        return { event: emptyScalar(), mark: next.mark };
      }
      this.pushState(STATE.flowSequenceEntryMappingEnd);
      return this.parseNode(false, false);
    }
    this.state = STATE.flowSequenceEntryMappingEnd;
    return { event: emptyScalar(), mark: token.mark };
  }

  flowSequenceEntryMappingEnd() {
    this.state = STATE.flowSequenceEntry;
    return { event: { type: EVENT.mappingEnd }, mark: { ...this.scanner.mark } };
  }
}

// `Yaml` values.  Each value is `{ kind, value }`; mappings keep insertion order and compare keys
// by type and value, like `LinkedHashMap<Yaml, Yaml>`.

export const KIND = {
  real: 'real',
  integer: 'integer',
  string: 'string',
  boolean: 'boolean',
  array: 'array',
  hash: 'hash',
  null: 'null',
  badValue: 'bad-value',
};

export const BAD_VALUE = { kind: KIND.badValue };
const NULL_VALUE = { kind: KIND.null };

export function yamlString(value) {
  return { kind: KIND.string, value };
}

export class YamlHash {
  constructor() {
    this.entries = new Map();
  }

  get(key) {
    const entry = this.entries.get(keyOf(key));
    return entry === undefined ? undefined : entry.value;
  }

  has(key) {
    return this.entries.has(keyOf(key));
  }

  // `LinkedHashMap::insert` moves an existing key to the back of the iteration order.
  insert(key, value) {
    const identity = keyOf(key);
    const existing = this.entries.get(identity);
    if (existing === undefined) {
      this.entries.set(identity, { key, value });
    } else {
      this.entries.delete(identity);
      this.entries.set(identity, { key: existing.key, value });
    }
  }

  pairs() {
    return [...this.entries.values()].map((entry) => [entry.key, entry.value]);
  }
}

function keyOf(value) {
  switch (value.kind) {
    case KIND.string:
      return `s:${value.value}`;
    case KIND.integer:
      return `i:${value.value}`;
    case KIND.real:
      return `r:${value.value}`;
    case KIND.boolean:
      return `b:${value.value}`;
    case KIND.null:
      return 'n';
    case KIND.badValue:
      return 'x';
    case KIND.array:
      return `[${value.value.map((item) => keyOf(item)).join(',')}]`;
    default:
      return `{${value.value
        .pairs()
        .map(([key, item]) => `${keyOf(key)}:${keyOf(item)}`)
        .join(',')}}`;
  }
}

// `Yaml::as_str`: only a YAML string answers.
export function asString(value) {
  return value !== undefined && value.kind === KIND.string ? value.value : null;
}

export function isHash(value) {
  return value.kind === KIND.hash;
}

// `Index<&str> for Yaml`.
export function index(value, key) {
  if (value.kind !== KIND.hash) {
    return BAD_VALUE;
  }
  const found = value.value.get(yamlString(key));
  return found === undefined ? BAD_VALUE : found;
}

const INTEGER_PATTERN = /^[+-]?[0-9]+$/;
const FLOAT_PATTERN = /^[+-]?(inf|infinity|nan|([0-9]+\.?[0-9]*|\.[0-9]+)(e[+-]?[0-9]+)?)$/i;
const I64_MIN = -(2n ** 63n);
const I64_MAX = 2n ** 63n - 1n;

// `i64::from_str_radix`, which accepts a leading sign.
function parseInteger(text, radix) {
  let digits = text;
  let negative = false;
  if (digits.startsWith('+')) {
    digits = digits.slice(1);
  } else if (digits.startsWith('-')) {
    digits = digits.slice(1);
    negative = true;
  }
  if (digits.length === 0) {
    return null;
  }
  const allowed = '0123456789abcdefghijklmnopqrstuvwxyz'.slice(0, radix);
  let value = 0n;
  for (const character of digits.toLowerCase()) {
    const digit = allowed.indexOf(character);
    if (digit < 0) {
      return null;
    }
    value = value * BigInt(radix) + BigInt(digit);
  }
  if (negative) {
    value = -value;
  }
  return value >= I64_MIN && value <= I64_MAX ? value : null;
}

// Rust's `f64::from_str`, as far as "is this a float?" goes.
function isFloat(text) {
  if (text === '.inf' || text === '.Inf' || text === '.INF') {
    return true;
  }
  if (text === '+.inf' || text === '+.Inf' || text === '+.INF') {
    return true;
  }
  if (text === '-.inf' || text === '-.Inf' || text === '-.INF') {
    return true;
  }
  if (text === '.nan' || text === 'NaN' || text === '.NAN') {
    return true;
  }
  return FLOAT_PATTERN.test(text);
}

// `Yaml::from_str`: the type of a plain, untagged scalar.
export function yamlFromString(text) {
  if (text.startsWith('0x')) {
    const value = parseInteger(text.slice(2), 16);
    if (value !== null) {
      return { kind: KIND.integer, value };
    }
  }
  if (text.startsWith('0o')) {
    const value = parseInteger(text.slice(2), 8);
    if (value !== null) {
      return { kind: KIND.integer, value };
    }
  }
  if (text.startsWith('+')) {
    const value = INTEGER_PATTERN.test(text.slice(1)) ? parseInteger(text.slice(1), 10) : null;
    if (value !== null) {
      return { kind: KIND.integer, value };
    }
  }
  if (text === '~' || text === 'null') {
    return NULL_VALUE;
  }
  if (text === 'true') {
    return { kind: KIND.boolean, value: true };
  }
  if (text === 'false') {
    return { kind: KIND.boolean, value: false };
  }
  if (INTEGER_PATTERN.test(text)) {
    const value = parseInteger(text, 10);
    if (value !== null) {
      return { kind: KIND.integer, value };
    }
  }
  if (isFloat(text)) {
    return { kind: KIND.real, value: text };
  }
  return yamlString(text);
}

function taggedScalar(value, tag) {
  if (tag.handle !== '!!') {
    return yamlString(value);
  }
  switch (tag.suffix) {
    case 'bool':
      if (value === 'true') {
        return { kind: KIND.boolean, value: true };
      }
      if (value === 'false') {
        return { kind: KIND.boolean, value: false };
      }
      return BAD_VALUE;
    case 'int': {
      const parsed = INTEGER_PATTERN.test(value) ? parseInteger(value, 10) : null;
      return parsed === null ? BAD_VALUE : { kind: KIND.integer, value: parsed };
    }
    case 'float':
      return isFloat(value) ? { kind: KIND.real, value } : BAD_VALUE;
    case 'null':
      return value === '~' || value === 'null' ? NULL_VALUE : BAD_VALUE;
    default:
      return yamlString(value);
  }
}

class Loader {
  constructor() {
    this.documents = [];
    this.documentStack = [];
    this.keyStack = [];
    this.anchorMap = new Map();
  }

  onEvent(event) {
    switch (event.type) {
      case EVENT.documentStart:
        break;
      case EVENT.documentEnd:
        if (this.documentStack.length === 0) {
          this.documents.push(BAD_VALUE);
        } else {
          this.documents.push(this.documentStack.pop().node);
        }
        break;
      case EVENT.sequenceStart:
        this.documentStack.push({ node: { kind: KIND.array, value: [] }, anchorId: event.anchorId });
        break;
      case EVENT.sequenceEnd:
        this.insertNewNode(this.documentStack.pop());
        break;
      case EVENT.mappingStart:
        this.documentStack.push({ node: { kind: KIND.hash, value: new YamlHash() }, anchorId: event.anchorId });
        this.keyStack.push(BAD_VALUE);
        break;
      case EVENT.mappingEnd:
        this.keyStack.pop();
        this.insertNewNode(this.documentStack.pop());
        break;
      case EVENT.scalar: {
        let node;
        if (event.style !== PLAIN) {
          node = yamlString(event.value);
        } else if (event.tag !== null && event.tag !== undefined) {
          node = taggedScalar(event.value, event.tag);
        } else {
          node = yamlFromString(event.value);
        }
        this.insertNewNode({ node, anchorId: event.anchorId });
        break;
      }
      case EVENT.alias: {
        const node = this.anchorMap.has(event.id) ? this.anchorMap.get(event.id) : BAD_VALUE;
        this.insertNewNode({ node, anchorId: 0 });
        break;
      }
      default:
        break;
    }
  }

  insertNewNode(entry) {
    if (entry.anchorId > 0) {
      this.anchorMap.set(entry.anchorId, entry.node);
    }
    if (this.documentStack.length === 0) {
      this.documentStack.push(entry);
      return;
    }
    const parent = this.documentStack[this.documentStack.length - 1];
    if (parent.node.kind === KIND.array) {
      parent.node.value.push(entry.node);
    } else if (parent.node.kind === KIND.hash) {
      const currentKey = this.keyStack[this.keyStack.length - 1];
      if (currentKey.kind === KIND.badValue) {
        this.keyStack[this.keyStack.length - 1] = entry.node;
      } else {
        this.keyStack[this.keyStack.length - 1] = BAD_VALUE;
        parent.node.value.insert(currentKey, entry.node);
      }
    }
  }
}

// `YamlLoader::load_from_str`, with vivid's error text.
export function loadYaml(contents) {
  const parser = new Parser(Array.from(contents));
  const loader = new Loader();
  try {
    parser.load(loader);
  } catch (error) {
    if (error instanceof ScanError) {
      throw yamlParsingError(error.info, error.mark.line, error.mark.col);
    }
    throw error;
  }
  return loader.documents;
}
