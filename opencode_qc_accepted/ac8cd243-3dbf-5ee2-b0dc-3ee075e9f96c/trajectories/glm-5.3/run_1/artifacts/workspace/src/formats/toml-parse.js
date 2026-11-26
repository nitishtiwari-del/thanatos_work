/**
 * The TOML document parser, a port of the `toml_parser` crate's event
 * producing parser and its whitespace validation and recursion guard.
 * @module toml-parse
 */

import { TokenKind } from './toml-lexer.js';

/**
 * The encodings a scalar or key can have.
 * @enum {string}
 */
export const Encoding = {
  LiteralString: 'LiteralString',
  BasicString: 'BasicString',
  MlLiteralString: 'MlLiteralString',
  MlBasicString: 'MlBasicString',
};

/**
 * The kinds of event the parser produces.
 * @enum {string}
 */
export const EventKind = {
  StdTableOpen: 'StdTableOpen',
  StdTableClose: 'StdTableClose',
  ArrayTableOpen: 'ArrayTableOpen',
  ArrayTableClose: 'ArrayTableClose',
  InlineTableOpen: 'InlineTableOpen',
  InlineTableClose: 'InlineTableClose',
  ArrayOpen: 'ArrayOpen',
  ArrayClose: 'ArrayClose',
  SimpleKey: 'SimpleKey',
  KeySep: 'KeySep',
  KeyValSep: 'KeyValSep',
  Scalar: 'Scalar',
  ValueSep: 'ValueSep',
  Whitespace: 'Whitespace',
  Comment: 'Comment',
  Newline: 'Newline',
  Error: 'Error',
};

/**
 * The maximum nesting depth of arrays and inline tables.
 * @type {number}
 */
export const LIMIT = 80;

/**
 * Parse a token stream into events.
 * @param {{kind: string, start: number, end: number}[]} tokens - The tokens.
 * @param {Uint8Array} bytes - The input the tokens point into.
 * @param {ErrorSink} errors - The error sink.
 * @returns {Event[]} The events.
 */
export function parseDocumentEvents(tokens, bytes, errors) {
  const events = [];
  const depth = { value: 0 };
  const push = (kind, start, end, encoding = null) => {
    events.push({ kind, encoding, start, end });
  };
  const receiver = {
    stdTableOpen: (start, end) => push(EventKind.StdTableOpen, start, end),
    stdTableClose: (start, end) => push(EventKind.StdTableClose, start, end),
    arrayTableOpen: (start, end) => push(EventKind.ArrayTableOpen, start, end),
    arrayTableClose: (start, end) => push(EventKind.ArrayTableClose, start, end),
    inlineTableOpen: (start, end) => {
      push(EventKind.InlineTableOpen, start, end);
      depth.value += 1;
      const withinDepth = depth.value <= LIMIT;
      if (!withinDepth) {
        errors.report(
          parseError('cannot recurse further; max recursion depth met').withUnexpected(start, end),
        );
      }
      return withinDepth;
    },
    inlineTableClose: (start, end) => {
      depth.value -= 1;
      push(EventKind.InlineTableClose, start, end);
    },
    arrayOpen: (start, end) => {
      push(EventKind.ArrayOpen, start, end);
      depth.value += 1;
      const withinDepth = depth.value <= LIMIT;
      if (!withinDepth) {
        errors.report(
          parseError('cannot recurse further; max recursion depth met').withUnexpected(start, end),
        );
      }
      return withinDepth;
    },
    arrayClose: (start, end) => {
      depth.value -= 1;
      push(EventKind.ArrayClose, start, end);
    },
    simpleKey: (start, end, encoding) => push(EventKind.SimpleKey, start, end, encoding),
    keySep: (start, end) => push(EventKind.KeySep, start, end),
    keyValSep: (start, end) => push(EventKind.KeyValSep, start, end),
    scalar: (start, end, encoding) => push(EventKind.Scalar, start, end, encoding),
    valueSep: (start, end) => push(EventKind.ValueSep, start, end),
    whitespace: (start, end) => push(EventKind.Whitespace, start, end),
    comment: (start, end) => {
      decodeComment(start, end, bytes, errors);
      push(EventKind.Comment, start, end);
    },
    newline: (start, end) => {
      decodeNewline(start, end, bytes, errors);
      push(EventKind.Newline, start, end);
    },
    error: (start, end) => push(EventKind.Error, start, end),
  };
  const stream = new TokenStream(tokens);
  document(stream, receiver, errors);
  eof(stream, receiver, errors);
  return events;
}

/**
 * A parse error with its spans and the expected alternatives.
 */
class ParseErrorImpl {
  /**
   * Create a parse error.
   * @param {string} description - The error message.
   */
  constructor(description) {
    this.description = description;
    this.context = null;
    this.expected = null;
    this.unexpected = null;
  }

  /**
   * Set the context span.
   * @param {number} start - The start of the span.
   * @param {number} end - The end of the span.
   * @returns {ParseErrorImpl} This error.
   */
  withContext(start, end) {
    this.context = { start, end };
    return this;
  }

  /**
   * Set the expected alternatives.
   * @param {[string, string][]} expected - The expected literals and descriptions.
   * @returns {ParseErrorImpl} This error.
   */
  withExpected(expected) {
    this.expected = expected;
    return this;
  }

  /**
   * Set the unexpected span.
   * @param {number} start - The start of the span.
   * @param {number} end - The end of the span.
   * @returns {ParseErrorImpl} This error.
   */
  withUnexpected(start, end) {
    this.unexpected = { start, end };
    return this;
  }
}

/**
 * Create a parse error.
 * @param {string} description - The error message.
 * @returns {ParseErrorImpl} The error.
 */
export function parseError(description) {
  return new ParseErrorImpl(description);
}

/**
 * Check a comment token for characters outside the allowed set.
 * @param {number} start - The start of the token.
 * @param {number} end - The end of the token.
 * @param {Uint8Array} bytes - The input.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function decodeComment(start, end, bytes, errors) {
  if (bytes[start] !== 0x23) {
    errors.report(
      parseError('missing comment start')
        .withContext(start, end)
        .withExpected([['literal', '#']])
        .withUnexpected(start, start),
    );
  }
  for (let i = start; i < end; i++) {
    const byte = bytes[i];
    const ok = byte === 0x09 || (byte >= 0x20 && byte <= 0x7e) || byte >= 0x80;
    if (!ok) {
      errors.report(
        parseError('invalid comment character')
          .withContext(start, end)
          .withExpected([['description', 'printable characters']])
          .withUnexpected(i, i),
      );
    }
  }
}

/**
 * Check a newline token for a stray carriage return.
 * @param {number} start - The start of the token.
 * @param {number} end - The end of the token.
 * @param {Uint8Array} bytes - The input.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function decodeNewline(start, end, bytes, errors) {
  if (end - start === 1 && bytes[start] === 0x0d) {
    errors.report(
      parseError('carriage return must be followed by newline')
        .withContext(start, end)
        .withExpected([['literal', '\n']])
        .withUnexpected(end, end),
    );
  }
}

/**
 * The stream of tokens with the lookahead the parser needs.
 */
class TokenStream {
  /**
   * Create a token stream.
   * @param {{kind: string, start: number, end: number}[]} tokens - The tokens.
   */
  constructor(tokens) {
    this.tokens = tokens;
    this.index = 0;
  }

  /**
   * The next token, or null at the end.
   * @returns {{kind: string, start: number, end: number} | null} The token.
   */
  next() {
    if (this.index >= this.tokens.length) {
      return null;
    }
    return this.tokens[this.index++];
  }

  /**
   * The next token without consuming it.
   * @param {number} offset - The offset to look at.
   * @returns {{kind: string, start: number, end: number} | null} The token.
   */
  first(offset = 0) {
    const index = this.index + offset;
    if (index >= this.tokens.length) {
      return null;
    }
    return this.tokens[index];
  }

  /**
   * Move the stream back by one token.
   * @returns {void}
   */
  seekBack() {
    this.index = Math.max(0, this.index - 1);
  }

  /**
   * The last token before the cursor that is not whitespace, a comment or a
   * newline.
   * @returns {{kind: string, start: number, end: number} | null} The token.
   */
  previousSignificant() {
    for (let i = this.index - 1; i >= 0; i--) {
      const token = this.tokens[i];
      if (
        token.kind !== TokenKind.Whitespace &&
        token.kind !== TokenKind.Comment &&
        token.kind !== TokenKind.Newline &&
        token.kind !== TokenKind.Eof
      ) {
        return token;
      }
    }
    return null;
  }
}

/**
 * Parse a document's tokens into events on the receiver.
 * @param {TokenStream} stream - The tokens.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function document(stream, receiver, errors) {
  for (;;) {
    const current = stream.next();
    if (current === null) {
      return;
    }
    switch (current.kind) {
      case TokenKind.LeftSquareBracket:
        onTable(stream, current, receiver, errors);
        break;
      case TokenKind.RightSquareBracket:
        onMissingStdTable(stream, current, receiver, errors);
        break;
      case TokenKind.LiteralString:
        onExpressionKey(stream, current, Encoding.LiteralString, receiver, errors);
        break;
      case TokenKind.BasicString:
        onExpressionKey(stream, current, Encoding.BasicString, receiver, errors);
        break;
      case TokenKind.MlLiteralString:
        onExpressionKey(stream, current, Encoding.MlLiteralString, receiver, errors);
        break;
      case TokenKind.MlBasicString:
        onExpressionKey(stream, current, Encoding.MlBasicString, receiver, errors);
        break;
      case TokenKind.Atom:
        onExpressionKey(stream, current, null, receiver, errors);
        break;
      case TokenKind.Equals: {
        receiver.simpleKey(current.start, current.start, null);
        onExpressionKeyValSep(stream, current, receiver, errors);
        break;
      }
      case TokenKind.Dot:
        onExpressionDot(stream, current, receiver, errors);
        break;
      case TokenKind.Comma:
      case TokenKind.RightCurlyBracket:
      case TokenKind.LeftCurlyBracket:
        onMissingExpressionKey(stream, current, receiver, errors);
        break;
      case TokenKind.Whitespace:
        receiver.whitespace(current.start, current.end);
        break;
      case TokenKind.Newline:
        receiver.newline(current.start, current.end);
        break;
      case TokenKind.Comment:
        onComment(stream, current, receiver, errors);
        break;
      case TokenKind.Eof:
        return;
    }
  }
}

/**
 * Handle a table header.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} openToken - The opening bracket.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onTable(stream, openToken, receiver, errors) {
  let isArrayTable = false;
  const second = stream.first();
  if (second !== null && second.kind === TokenKind.LeftSquareBracket) {
    stream.next();
    receiver.arrayTableOpen(openToken.start, second.end);
    isArrayTable = true;
  } else {
    receiver.stdTableOpen(openToken.start, openToken.end);
  }
  optWhitespace(stream, receiver);
  const validKey = key(stream, 'invalid table', receiver, errors);
  optWhitespace(stream, receiver);
  let success = false;
  const closeToken = stream.first();
  if (closeToken !== null && closeToken.kind === TokenKind.RightSquareBracket) {
    stream.next();
    if (isArrayTable) {
      const secondClose = stream.first();
      if (secondClose !== null && secondClose.kind === TokenKind.RightSquareBracket) {
        stream.next();
        receiver.arrayTableClose(closeToken.start, secondClose.end);
        success = true;
      } else {
        errors.report(
          parseError('unclosed array table')
            .withContext(openToken.start, closeToken.end)
            .withExpected([['literal', ']']])
            .withUnexpected(closeToken.end, closeToken.end),
        );
      }
    } else {
      receiver.stdTableClose(closeToken.start, closeToken.end);
      success = true;
    }
  } else if (validKey) {
    const lastKeyToken =
      lastNonWhitespaceBefore(stream, openToken) || openToken;
    const contextEnd = lastKeyToken !== openToken ? lastKeyToken.end : openToken.end;
    if (isArrayTable) {
      errors.report(
        parseError('unclosed array table')
          .withContext(openToken.start, contextEnd)
          .withExpected([['literal', ']]']])
          .withUnexpected(lastKeyToken.end, lastKeyToken.end),
      );
    } else {
      errors.report(
        parseError('unclosed table')
          .withContext(openToken.start, contextEnd)
          .withExpected([['literal', ']']])
          .withUnexpected(lastKeyToken.end, lastKeyToken.end),
      );
    }
  }
  if (success) {
    wsCommentNewline(stream, receiver, errors);
  } else {
    ignoreToNewline(stream, receiver, errors);
  }
}

/**
 * The last token before the cursor that is not whitespace.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} fallback - The token to
 * return when there is none.
 * @returns {{kind: string, start: number, end: number}} The token.
 */
function lastNonWhitespaceBefore(stream, fallback) {
  for (let i = stream.index - 1; i >= 0; i--) {
    const token = stream.tokens[i];
    if (token.kind !== TokenKind.Whitespace) {
      return token;
    }
  }
  return fallback;
}

/**
 * Handle a key of a table header or an expression.
 * @param {TokenStream} stream - The tokens.
 * @param {string} invalidDescription - The description for an invalid key.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {boolean} True when a key was found.
 */
function key(stream, invalidDescription, receiver, errors) {
  for (;;) {
    const current = stream.next();
    if (current === null) {
      break;
    }
    let encoding = null;
    switch (current.kind) {
      case TokenKind.RightSquareBracket:
      case TokenKind.Comment:
      case TokenKind.Equals:
      case TokenKind.Comma:
      case TokenKind.LeftSquareBracket:
      case TokenKind.LeftCurlyBracket:
      case TokenKind.RightCurlyBracket:
      case TokenKind.Newline:
      case TokenKind.Eof:
        receiver.simpleKey(current.start, current.start, null);
        stream.seekBack();
        return false;
      case TokenKind.Whitespace:
        receiver.whitespace(current.start, current.end);
        continue;
      case TokenKind.Dot:
        receiver.simpleKey(current.start, current.start, null);
        receiver.keySep(current.start, current.end);
        continue;
      case TokenKind.LiteralString:
        encoding = Encoding.LiteralString;
        break;
      case TokenKind.BasicString:
        encoding = Encoding.BasicString;
        break;
      case TokenKind.MlLiteralString:
        encoding = Encoding.MlLiteralString;
        break;
      case TokenKind.MlBasicString:
        encoding = Encoding.MlBasicString;
        break;
      case TokenKind.Atom:
        encoding = null;
        break;
    }
    receiver.simpleKey(current.start, current.end, encoding);
    return optDotKeys(stream, receiver, errors);
  }
  const previous = stream.previousSignificant();
  const previousSpan = previous === null ? { start: 0, end: 0 } : previous;
  errors.report(
    parseError(invalidDescription)
      .withContext(previousSpan.start, previousSpan.end)
      .withExpected([['description', 'key']])
      .withUnexpected(previousSpan.end, previousSpan.end),
  );
  return false;
}

/**
 * Handle a key at the start of an expression.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} keyToken - The key token.
 * @param {string} encoding - The encoding of the key.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onExpressionKey(stream, keyToken, encoding, receiver, errors) {
  receiver.simpleKey(keyToken.start, keyToken.end, encoding);
  optDotKeys(stream, receiver, errors);
  optWhitespace(stream, receiver);
  const eqToken = stream.first();
  if (eqToken === null || eqToken.kind !== TokenKind.Equals) {
    const peek = stream.first();
    if (peek !== null) {
      errors.report(
        parseError('key with no value')
          .withContext(peek.start, peek.start)
          .withExpected([['literal', '=']])
          .withUnexpected(peek.start, peek.start),
      );
    }
    ignoreToNewline(stream, receiver, errors);
    return;
  }
  stream.next();
  onExpressionKeyValSep(stream, eqToken, receiver, errors);
}

/**
 * Handle a dotted key at the start of an expression.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} dotToken - The dot token.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onExpressionDot(stream, dotToken, receiver, errors) {
  receiver.simpleKey(dotToken.start, dotToken.start, null);
  stream.seekBack();
  optDotKeys(stream, receiver, errors);
  optWhitespace(stream, receiver);
  const eqToken = stream.first();
  if (eqToken === null || eqToken.kind !== TokenKind.Equals) {
    const peek = stream.first();
    if (peek !== null) {
      errors.report(
        parseError('missing value for key')
          .withContext(peek.start, peek.start)
          .withExpected([['literal', '=']])
          .withUnexpected(peek.start, peek.start),
      );
    }
    ignoreToNewline(stream, receiver, errors);
    return;
  }
  stream.next();
  onExpressionKeyValSep(stream, eqToken, receiver, errors);
}

/**
 * Handle the assignment of a key-value pair.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} eqToken - The equals token.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onExpressionKeyValSep(stream, eqToken, receiver, errors) {
  receiver.keyValSep(eqToken.start, eqToken.end);
  optWhitespace(stream, receiver);
  value(stream, receiver, errors);
  wsCommentNewline(stream, receiver, errors);
}

/**
 * Handle the keys after a key of an expression.
 * @param {TokenStream} stream - The tokens.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {boolean} True when the keys were well formed.
 */
function optDotKeys(stream, receiver, errors) {
  optWhitespace(stream, receiver);
  let success = true;
  outer: for (;;) {
    const dotToken = stream.first();
    if (dotToken === null || dotToken.kind !== TokenKind.Dot) {
      break;
    }
    stream.next();
    receiver.keySep(dotToken.start, dotToken.end);
    for (;;) {
      const current = stream.next();
      if (current === null) {
        break;
      }
      let encoding = null;
      switch (current.kind) {
        case TokenKind.Equals:
        case TokenKind.Comma:
        case TokenKind.LeftSquareBracket:
        case TokenKind.RightSquareBracket:
        case TokenKind.LeftCurlyBracket:
        case TokenKind.RightCurlyBracket:
        case TokenKind.Comment:
        case TokenKind.Newline:
        case TokenKind.Eof:
          receiver.simpleKey(current.start, current.start, null);
          stream.seekBack();
          success = false;
          break outer;
        case TokenKind.Whitespace:
          receiver.whitespace(current.start, current.end);
          continue;
        case TokenKind.Dot:
          receiver.simpleKey(current.start, current.start, null);
          receiver.keySep(current.start, current.end);
          continue;
        case TokenKind.LiteralString:
          encoding = Encoding.LiteralString;
          break;
        case TokenKind.BasicString:
          encoding = Encoding.BasicString;
          break;
        case TokenKind.MlLiteralString:
          encoding = Encoding.MlLiteralString;
          break;
        case TokenKind.MlBasicString:
          encoding = Encoding.MlBasicString;
          break;
        case TokenKind.Atom:
          encoding = null;
          break;
      }
      receiver.simpleKey(current.start, current.end, encoding);
      optWhitespace(stream, receiver);
      continue outer;
    }
    receiver.simpleKey(dotToken.end, dotToken.end, null);
  }
  return success;
}

/**
 * Handle a value.
 * @param {TokenStream} stream - The tokens.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function value(stream, receiver, errors) {
  let current;
  for (;;) {
    current = stream.next();
    if (current === null) {
      const previous = stream.previousSignificant();
      const previousSpan = previous === null ? { start: 0, end: 0 } : previous;
      errors.report(
        parseError('missing value')
          .withContext(previousSpan.start, previousSpan.end)
          .withExpected([['description', 'value']])
          .withUnexpected(previousSpan.end, previousSpan.end),
      );
      return;
    }
    if (current.kind !== TokenKind.Equals) {
      break;
    }
    errors.report(
      parseError('extra `=`')
        .withContext(current.start, current.end)
        .withExpected([])
        .withUnexpected(current.start, current.end),
    );
    receiver.error(current.start, current.end);
  }
  switch (current.kind) {
    case TokenKind.Comment:
    case TokenKind.Comma:
    case TokenKind.Newline:
    case TokenKind.Eof:
    case TokenKind.Whitespace:
      receiver.scalar(current.start, current.start, null);
      stream.seekBack();
      break;
    case TokenKind.LeftCurlyBracket:
      onInlineTableOpen(stream, current, receiver, errors);
      break;
    case TokenKind.RightCurlyBracket:
      errors.report(
        parseError('missing inline table opening')
          .withContext(current.start, current.end)
          .withExpected([['literal', '{']])
          .withUnexpected(current.start, current.start),
      );
      receiver.inlineTableOpen(current.start, current.start);
      receiver.inlineTableClose(current.start, current.end);
      break;
    case TokenKind.LeftSquareBracket:
      onArrayOpen(stream, current, receiver, errors);
      break;
    case TokenKind.RightSquareBracket:
      errors.report(
        parseError('missing array opening')
          .withContext(current.start, current.end)
          .withExpected([['literal', '[']])
          .withUnexpected(current.start, current.start),
      );
      receiver.arrayOpen(current.start, current.start);
      receiver.arrayClose(current.start, current.end);
      break;
    case TokenKind.LiteralString:
    case TokenKind.BasicString:
    case TokenKind.MlLiteralString:
    case TokenKind.MlBasicString:
    case TokenKind.Dot:
    case TokenKind.Atom:
      onScalar(stream, current, receiver, errors);
      break;
  }
}

/**
 * Handle a scalar value, joining the atom tokens it is made of.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} scalarToken - The scalar token.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onScalar(stream, scalarToken, receiver, errors) {
  let spanStart = scalarToken.start;
  let spanEnd = scalarToken.end;
  let encoding = null;
  switch (scalarToken.kind) {
    case TokenKind.LiteralString:
      encoding = Encoding.LiteralString;
      break;
    case TokenKind.BasicString:
      encoding = Encoding.BasicString;
      break;
    case TokenKind.MlLiteralString:
      encoding = Encoding.MlLiteralString;
      break;
    case TokenKind.MlBasicString:
      encoding = Encoding.MlBasicString;
      break;
    case TokenKind.Dot:
    case TokenKind.Atom: {
      for (;;) {
        const nextToken = stream.first();
        if (nextToken === null) {
          break;
        }
        if (
          nextToken.kind === TokenKind.Comment ||
          nextToken.kind === TokenKind.Comma ||
          nextToken.kind === TokenKind.Newline ||
          nextToken.kind === TokenKind.Eof ||
          nextToken.kind === TokenKind.Equals ||
          nextToken.kind === TokenKind.LeftCurlyBracket ||
          nextToken.kind === TokenKind.RightCurlyBracket ||
          nextToken.kind === TokenKind.LeftSquareBracket ||
          nextToken.kind === TokenKind.RightSquareBracket ||
          nextToken.kind === TokenKind.LiteralString ||
          nextToken.kind === TokenKind.BasicString ||
          nextToken.kind === TokenKind.MlLiteralString ||
          nextToken.kind === TokenKind.MlBasicString
        ) {
          break;
        }
        if (nextToken.kind === TokenKind.Whitespace) {
          const second = stream.first(1);
          if (second !== null && second.kind === TokenKind.Atom) {
            spanEnd = second.end;
            stream.next();
            stream.next();
            continue;
          }
          break;
        }
        spanEnd = nextToken.end;
        stream.next();
      }
      break;
    }
  }
  receiver.scalar(spanStart, spanEnd, encoding);
}

/**
 * Handle an array value.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} arrayOpen - The opening bracket.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onArrayOpen(stream, arrayOpen, receiver, errors) {
  if (!receiver.arrayOpen(arrayOpen.start, arrayOpen.end)) {
    ignoreToValueClose(stream, TokenKind.RightSquareBracket, receiver, errors);
    return;
  }
  let state = 'NeedsValue';
  for (;;) {
    const current = stream.next();
    if (current === null) {
      break;
    }
    switch (current.kind) {
      case TokenKind.Comment:
        onComment(stream, current, receiver, errors);
        break;
      case TokenKind.Whitespace:
        receiver.whitespace(current.start, current.end);
        break;
      case TokenKind.Newline:
        receiver.newline(current.start, current.end);
        break;
      case TokenKind.Eof:
        return reportUnclosedArray(stream, arrayOpen, receiver, errors);
      case TokenKind.Comma:
        if (state === 'NeedsValue') {
          errors.report(
            parseError('extra comma in array')
              .withContext(arrayOpen.start, arrayOpen.end)
              .withExpected([['description', 'value']])
              .withUnexpected(current.start, current.end),
          );
          receiver.error(current.start, current.end);
        } else {
          receiver.valueSep(current.start, current.end);
          state = 'NeedsValue';
        }
        break;
      case TokenKind.Equals:
        errors.report(
          parseError('unexpected `=` in array')
            .withContext(arrayOpen.start, arrayOpen.end)
            .withExpected([['description', 'value'], ['literal', ']']])
            .withUnexpected(current.start, current.end),
        );
        receiver.error(current.start, current.end);
        break;
      case TokenKind.LeftCurlyBracket:
        if (state !== 'NeedsValue') {
          errors.report(
            parseError('missing comma between array elements')
              .withContext(arrayOpen.start, arrayOpen.end)
              .withExpected([['literal', ',']])
              .withUnexpected(current.start, current.start),
          );
          receiver.valueSep(current.start, current.start);
        }
        onInlineTableOpen(stream, current, receiver, errors);
        state = 'NeedsComma';
        break;
      case TokenKind.RightCurlyBracket:
        if (state !== 'NeedsValue') {
          errors.report(
            parseError('missing comma between array elements')
              .withContext(arrayOpen.start, arrayOpen.end)
              .withExpected([['literal', ',']])
              .withUnexpected(current.start, current.start),
          );
          receiver.valueSep(current.start, current.start);
        }
        errors.report(
          parseError('missing inline table opening')
            .withContext(current.start, current.end)
            .withExpected([['literal', '{']])
            .withUnexpected(current.start, current.start),
        );
        receiver.inlineTableOpen(current.start, current.start);
        receiver.inlineTableClose(current.start, current.end);
        state = 'NeedsComma';
        break;
      case TokenKind.LeftSquareBracket:
        if (state !== 'NeedsValue') {
          errors.report(
            parseError('missing comma between array elements')
              .withContext(arrayOpen.start, arrayOpen.end)
              .withExpected([['literal', ',']])
              .withUnexpected(current.start, current.start),
          );
          receiver.valueSep(current.start, current.start);
        }
        onArrayOpen(stream, current, receiver, errors);
        state = 'NeedsComma';
        break;
      case TokenKind.RightSquareBracket:
        receiver.arrayClose(current.start, current.end);
        return;
      case TokenKind.LiteralString:
      case TokenKind.BasicString:
      case TokenKind.MlLiteralString:
      case TokenKind.MlBasicString:
      case TokenKind.Dot:
      case TokenKind.Atom:
        if (state !== 'NeedsValue') {
          errors.report(
            parseError('missing comma between array elements')
              .withContext(arrayOpen.start, arrayOpen.end)
              .withExpected([['literal', ',']])
              .withUnexpected(current.start, current.start),
          );
          receiver.valueSep(current.start, current.start);
        }
        onScalar(stream, current, receiver, errors);
        state = 'NeedsComma';
        break;
    }
  }
  return reportUnclosedArray(stream, arrayOpen, receiver, errors);
}

/**
 * Report an array that was never closed.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} arrayOpen - The opening bracket.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function reportUnclosedArray(stream, arrayOpen, receiver, errors) {
  const previous = stream.previousSignificant();
  const previousSpan = previous === null ? { start: 0, end: 0 } : previous;
  errors.report(
    parseError('unclosed array')
      .withContext(arrayOpen.start, arrayOpen.end)
      .withExpected([['literal', ']']])
      .withUnexpected(previousSpan.end, previousSpan.end),
  );
  receiver.arrayClose(previousSpan.end, previousSpan.end);
}

/**
 * Handle an inline table value.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} inlineTableOpen - The opening brace.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onInlineTableOpen(stream, inlineTableOpen, receiver, errors) {
  if (!receiver.inlineTableOpen(inlineTableOpen.start, inlineTableOpen.end)) {
    ignoreToValueClose(stream, TokenKind.RightCurlyBracket, receiver, errors);
    return;
  }
  let state = 'NeedsKey';
  const expected = () => {
    switch (state) {
      case 'NeedsKey':
        return [['description', 'key']];
      case 'NeedsEquals':
        return [['literal', '=']];
      case 'NeedsValue':
        return [['description', 'value']];
      default:
        return [['literal', ',']];
    }
  };
  for (;;) {
    const current = stream.next();
    if (current === null) {
      break;
    }
    switch (current.kind) {
      case TokenKind.Comment:
        onComment(stream, current, receiver, errors);
        break;
      case TokenKind.Whitespace:
        receiver.whitespace(current.start, current.end);
        break;
      case TokenKind.Newline:
        receiver.newline(current.start, current.end);
        break;
      case TokenKind.Eof:
        return reportUnclosedInlineTable(stream, inlineTableOpen, receiver, state, errors);
      case TokenKind.Comma:
        if (state === 'NeedsComma') {
          receiver.valueSep(current.start, current.end);
          state = 'NeedsKey';
        } else {
          errors.report(
            parseError('extra comma in inline table')
              .withContext(inlineTableOpen.start, inlineTableOpen.end)
              .withExpected(expected())
              .withUnexpected(current.start, current.start),
          );
          receiver.error(current.start, current.end);
        }
        break;
      case TokenKind.Equals:
        if (state === 'NeedsKey') {
          receiver.simpleKey(current.start, current.start, null);
          receiver.keyValSep(current.start, current.end);
          state = 'NeedsValue';
        } else if (state === 'NeedsEquals') {
          receiver.keyValSep(current.start, current.end);
          state = 'NeedsValue';
        } else {
          errors.report(
            parseError('extra assignment between key-value pairs')
              .withContext(inlineTableOpen.start, inlineTableOpen.end)
              .withExpected(expected())
              .withUnexpected(current.start, current.start),
          );
          receiver.error(current.start, current.end);
        }
        break;
      case TokenKind.LeftCurlyBracket:
        if (state === 'NeedsKey' || state === 'NeedsComma') {
          errors.report(
            parseError('missing key for inline table element')
              .withContext(inlineTableOpen.start, inlineTableOpen.end)
              .withExpected(expected())
              .withUnexpected(current.start, current.start),
          );
          receiver.error(current.start, current.end);
          ignoreToValueClose(stream, TokenKind.RightCurlyBracket, receiver, errors);
        } else {
          if (state === 'NeedsEquals') {
            errors.report(
              parseError('missing assignment between key-value pairs')
                .withContext(inlineTableOpen.start, inlineTableOpen.end)
                .withExpected(expected())
                .withUnexpected(current.start, current.start),
            );
          }
          onInlineTableOpen(stream, current, receiver, errors);
          state = 'NeedsComma';
        }
        break;
      case TokenKind.RightCurlyBracket:
        if (state === 'NeedsEquals') {
          receiver.keyValSep(current.start, current.start);
          receiver.scalar(current.start, current.start, Encoding.LiteralString);
        } else if (state === 'NeedsValue') {
          receiver.scalar(current.start, current.start, Encoding.LiteralString);
        }
        receiver.inlineTableClose(current.start, current.end);
        return;
      case TokenKind.LeftSquareBracket:
        if (state === 'NeedsKey' || state === 'NeedsComma') {
          errors.report(
            parseError('missing key for inline table element')
              .withContext(inlineTableOpen.start, inlineTableOpen.end)
              .withExpected(expected())
              .withUnexpected(current.start, current.start),
          );
          receiver.error(current.start, current.end);
          ignoreToValueClose(stream, TokenKind.RightSquareBracket, receiver, errors);
        } else {
          if (state === 'NeedsEquals') {
            errors.report(
              parseError('missing assignment between key-value pairs')
                .withContext(inlineTableOpen.start, inlineTableOpen.end)
                .withExpected(expected())
                .withUnexpected(current.start, current.start),
            );
          }
          onArrayOpen(stream, current, receiver, errors);
          state = 'NeedsComma';
        }
        break;
      case TokenKind.RightSquareBracket:
        if (state === 'NeedsValue') {
          errors.report(
            parseError('missing array opening')
              .withContext(current.start, current.end)
              .withExpected([['literal', '[']])
              .withUnexpected(current.start, current.start),
          );
          receiver.arrayOpen(current.start, current.start);
          receiver.arrayClose(current.start, current.end);
          state = 'NeedsComma';
        } else {
          errors.report(
            parseError('invalid inline table element')
              .withContext(inlineTableOpen.start, inlineTableOpen.end)
              .withExpected(expected())
              .withUnexpected(current.start, current.start),
          );
          receiver.error(current.start, current.end);
        }
        break;
      case TokenKind.LiteralString:
      case TokenKind.BasicString:
      case TokenKind.MlLiteralString:
      case TokenKind.MlBasicString:
      case TokenKind.Dot:
      case TokenKind.Atom: {
        if (state === 'NeedsKey' || state === 'NeedsComma') {
          if (state === 'NeedsComma') {
            errors.report(
              parseError('missing comma between key-value pairs')
                .withContext(inlineTableOpen.start, inlineTableOpen.end)
                .withExpected(expected())
                .withUnexpected(current.start, current.start),
            );
          }
          const encoding = tokenEncoding(current.kind);
          if (current.kind === TokenKind.Dot) {
            receiver.simpleKey(current.start, current.start, encoding);
            stream.seekBack();
            optDotKeys(stream, receiver, errors);
          } else {
            receiver.simpleKey(current.start, current.end, encoding);
            optDotKeys(stream, receiver, errors);
          }
          state = 'NeedsEquals';
        } else if (state === 'NeedsEquals') {
          errors.report(
            parseError('missing assignment between key-value pairs')
              .withContext(inlineTableOpen.start, inlineTableOpen.end)
              .withExpected(expected())
              .withUnexpected(current.start, current.start),
          );
          onScalar(stream, current, receiver, errors);
          state = 'NeedsComma';
        } else {
          onScalar(stream, current, receiver, errors);
          state = 'NeedsComma';
        }
        break;
      }
    }
  }
  return reportUnclosedInlineTable(stream, inlineTableOpen, receiver, state, errors);
}

/**
 * Report an inline table that was never closed.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} inlineTableOpen - The opening brace.
 * @param {Object} receiver - The event receiver.
 * @param {string} state - The state the table ended in.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function reportUnclosedInlineTable(stream, inlineTableOpen, receiver, state, errors) {
  const previous = stream.previousSignificant();
  const previousSpan = previous === null ? { start: 0, end: 0 } : previous;
  if (state === 'NeedsEquals') {
    receiver.keyValSep(previousSpan.end, previousSpan.end);
    receiver.scalar(previousSpan.end, previousSpan.end, Encoding.LiteralString);
  } else if (state === 'NeedsValue') {
    receiver.scalar(previousSpan.end, previousSpan.end, Encoding.LiteralString);
  }
  errors.report(
    parseError('unclosed inline table')
      .withContext(inlineTableOpen.start, inlineTableOpen.end)
      .withExpected([['literal', '}']])
      .withUnexpected(previousSpan.end, previousSpan.end),
  );
  receiver.inlineTableClose(previousSpan.end, previousSpan.end);
}

/**
 * The encoding of a token kind.
 * @param {string} kind - The token kind.
 * @returns {string} The encoding.
 */
function tokenEncoding(kind) {
  switch (kind) {
    case TokenKind.LiteralString:
      return Encoding.LiteralString;
    case TokenKind.BasicString:
      return Encoding.BasicString;
    case TokenKind.MlLiteralString:
      return Encoding.MlLiteralString;
    case TokenKind.MlBasicString:
      return Encoding.MlBasicString;
    default:
      return null;
  }
}

/**
 * Skip the whitespace of a token stream.
 * @param {TokenStream} stream - The tokens.
 * @param {Object} receiver - The event receiver.
 * @returns {void}
 */
function optWhitespace(stream, receiver) {
  const token = stream.first();
  if (token !== null && token.kind === TokenKind.Whitespace) {
    stream.next();
    receiver.whitespace(token.start, token.end);
  }
}

/**
 * Consume whitespace, an optional comment and the newline that ends an
 * expression.
 * @param {TokenStream} stream - The tokens.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function wsCommentNewline(stream, receiver, errors) {
  let first = null;
  for (;;) {
    const current = stream.next();
    if (current === null) {
      return;
    }
    if (first === null) {
      first = current;
    }
    switch (current.kind) {
      case TokenKind.Dot:
      case TokenKind.Equals:
      case TokenKind.Comma:
      case TokenKind.LeftSquareBracket:
      case TokenKind.RightSquareBracket:
      case TokenKind.LeftCurlyBracket:
      case TokenKind.RightCurlyBracket:
      case TokenKind.LiteralString:
      case TokenKind.BasicString:
      case TokenKind.MlLiteralString:
      case TokenKind.MlBasicString:
      case TokenKind.Atom: {
        errors.report(
          parseError('unexpected key or value')
            .withContext(first.start, current.end)
            .withExpected([['literal', '\n'], ['literal', '#']])
            .withUnexpected(current.start, current.start),
        );
        receiver.error(current.start, current.end);
        ignoreToNewline(stream, receiver, errors);
        return;
      }
      case TokenKind.Comment:
        onComment(stream, current, receiver, errors);
        return;
      case TokenKind.Whitespace:
        receiver.whitespace(current.start, current.end);
        break;
      case TokenKind.Newline:
        receiver.newline(current.start, current.end);
        return;
      case TokenKind.Eof:
        return;
    }
  }
}

/**
 * Handle a comment and the newline that follows it.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} commentToken - The comment token.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onComment(stream, commentToken, receiver, errors) {
  receiver.comment(commentToken.start, commentToken.end);
  const current = stream.next();
  if (current === null) {
    return;
  }
  switch (current.kind) {
    case TokenKind.Dot:
    case TokenKind.Equals:
    case TokenKind.Comma:
    case TokenKind.LeftSquareBracket:
    case TokenKind.RightSquareBracket:
    case TokenKind.LeftCurlyBracket:
    case TokenKind.RightCurlyBracket:
    case TokenKind.Whitespace:
    case TokenKind.Comment:
    case TokenKind.LiteralString:
    case TokenKind.BasicString:
    case TokenKind.MlLiteralString:
    case TokenKind.MlBasicString:
    case TokenKind.Atom:
      errors.report(
        parseError('unexpected content between comment and newline')
          .withContext(commentToken.start, current.end)
          .withExpected([['literal', '\n']])
          .withUnexpected(current.start, current.start),
      );
      receiver.error(current.start, current.end);
      ignoreToNewline(stream, receiver, errors);
      break;
    case TokenKind.Newline:
      receiver.newline(current.start, current.end);
      break;
    case TokenKind.Eof:
      break;
  }
}

/**
 * Handle the trailing tokens after the last expression.
 * @param {TokenStream} stream - The tokens.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function eof(stream, receiver, errors) {
  const current = stream.next();
  if (current === null) {
    return;
  }
  switch (current.kind) {
    case TokenKind.Dot:
    case TokenKind.Equals:
    case TokenKind.Comma:
    case TokenKind.LeftSquareBracket:
    case TokenKind.RightSquareBracket:
    case TokenKind.LeftCurlyBracket:
    case TokenKind.RightCurlyBracket:
    case TokenKind.LiteralString:
    case TokenKind.BasicString:
    case TokenKind.MlLiteralString:
    case TokenKind.MlBasicString:
    case TokenKind.Atom:
    case TokenKind.Comment:
    case TokenKind.Whitespace:
    case TokenKind.Newline:
      errors.report(
        parseError('unexpected content')
          .withContext(current.start, current.end)
          .withExpected([])
          .withUnexpected(current.start, current.start),
      );
      receiver.error(current.start, current.end);
      for (;;) {
        const next = stream.next();
        if (next === null) {
          return;
        }
        if (next.kind === TokenKind.Eof) {
          continue;
        }
        receiver.error(next.start, next.end);
      }
    case TokenKind.Eof:
      break;
  }
}

/**
 * Ignore the tokens up to the end of the line.
 * @param {TokenStream} stream - The tokens.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function ignoreToNewline(stream, receiver, errors) {
  for (;;) {
    const current = stream.next();
    if (current === null) {
      return;
    }
    switch (current.kind) {
      case TokenKind.Dot:
      case TokenKind.Equals:
      case TokenKind.Comma:
      case TokenKind.LeftSquareBracket:
      case TokenKind.RightSquareBracket:
      case TokenKind.LeftCurlyBracket:
      case TokenKind.RightCurlyBracket:
      case TokenKind.LiteralString:
      case TokenKind.BasicString:
      case TokenKind.MlLiteralString:
      case TokenKind.MlBasicString:
      case TokenKind.Atom:
        receiver.error(current.start, current.end);
        break;
      case TokenKind.Comment:
        onComment(stream, current, receiver, errors);
        return;
      case TokenKind.Whitespace:
        receiver.whitespace(current.start, current.end);
        break;
      case TokenKind.Newline:
        receiver.newline(current.start, current.end);
        return;
      case TokenKind.Eof:
        return;
    }
  }
}

/**
 * Ignore the tokens up to a closing bracket, skipping nested ones.
 * @param {TokenStream} stream - The tokens.
 * @param {string} closingKind - The closing token kind.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function ignoreToValueClose(stream, closingKind, receiver, errors) {
  let arrayCount = 0;
  let inlineTableCount = 0;
  for (;;) {
    const current = stream.next();
    if (current === null) {
      return;
    }
    switch (current.kind) {
      case TokenKind.Dot:
      case TokenKind.Equals:
      case TokenKind.Comma:
      case TokenKind.LiteralString:
      case TokenKind.BasicString:
      case TokenKind.MlLiteralString:
      case TokenKind.MlBasicString:
      case TokenKind.Atom:
        receiver.error(current.start, current.end);
        break;
      case TokenKind.Comment:
        onComment(stream, current, receiver, errors);
        break;
      case TokenKind.Whitespace:
        receiver.whitespace(current.start, current.end);
        break;
      case TokenKind.Newline:
        receiver.newline(current.start, current.end);
        break;
      case TokenKind.LeftSquareBracket:
        receiver.error(current.start, current.end);
        arrayCount += 1;
        break;
      case TokenKind.RightSquareBracket:
        if (arrayCount === 0 && closingKind === TokenKind.RightSquareBracket) {
          receiver.arrayClose(current.start, current.end);
          return;
        }
        receiver.error(current.start, current.end);
        arrayCount = Math.max(0, arrayCount - 1);
        break;
      case TokenKind.LeftCurlyBracket:
        receiver.error(current.start, current.end);
        inlineTableCount += 1;
        break;
      case TokenKind.RightCurlyBracket:
        if (inlineTableCount === 0 && closingKind === TokenKind.RightCurlyBracket) {
          receiver.inlineTableClose(current.start, current.end);
          return;
        }
        receiver.error(current.start, current.end);
        inlineTableCount = Math.max(0, inlineTableCount - 1);
        break;
      case TokenKind.Eof:
        return;
    }
  }
}

/**
 * Report a key where an expression was expected.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} token - The token.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onMissingExpressionKey(stream, token, receiver, errors) {
  errors.report(
    parseError('invalid key-value pair')
      .withContext(token.start, token.end)
      .withExpected([['description', 'key']])
      .withUnexpected(token.start, token.start),
  );
  receiver.error(token.start, token.end);
  ignoreToNewline(stream, receiver, errors);
}

/**
 * Report a closing bracket where a table header was expected.
 * @param {TokenStream} stream - The tokens.
 * @param {{kind: string, start: number, end: number}} token - The token.
 * @param {Object} receiver - The event receiver.
 * @param {ErrorSink} errors - The error sink.
 * @returns {void}
 */
function onMissingStdTable(stream, token, receiver, errors) {
  errors.report(
    parseError('missing table open')
      .withContext(token.start, token.end)
      .withExpected([['literal', '[']])
      .withUnexpected(token.start, token.start),
  );
  receiver.error(token.start, token.end);
  ignoreToNewline(stream, receiver, errors);
}
