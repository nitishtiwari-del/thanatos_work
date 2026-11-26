/**
 * The TOML string and key decoder, a port of the `toml_parser` crate's
 * `decoder::string` module.
 *
 * All decoding works on the bytes of the token, with spans rebased onto the
 * whole input so the errors report input offsets.
 * @module toml-decode
 */

import { parseError } from './toml-parse.js';
import { ScalarKind, decodeUnquotedScalar } from './toml-scalar.js';

/** @typedef {{bytes: Uint8Array, start: number, end: number}} Raw */
/** @typedef {{report: (error: Object) => void}} ErrorSink */

const decoder = new TextDecoder('utf-8', { ignoreBOM: true });

/**
 * Decode a raw token into a scalar.
 * @param {Uint8Array} bytes - The input the token points into.
 * @param {number} start - The start of the token.
 * @param {number} end - The end of the token.
 * @param {string} encoding - The encoding of the token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The decoded scalar.
 */
export function decodeScalar(bytes, start, end, encoding, errors) {
  const raw = { bytes, start, end };
  switch (encoding) {
    case 'LiteralString':
      return stringScalar(decodeLiteralString(raw, errors));
    case 'BasicString':
      return stringScalar(decodeBasicString(raw, errors));
    case 'MlLiteralString':
      return stringScalar(decodeMlLiteralString(raw, errors));
    case 'MlBasicString':
      return stringScalar(decodeMlBasicString(raw, errors));
    default:
      return decodeUnquotedScalar(raw, errors);
  }
}

/**
 * Build the scalar of a decoded string.
 * @param {string} text - The decoded string.
 * @returns {{kind: string, radix: number, boolean: boolean, text: string}} The scalar.
 */
function stringScalar(text) {
  return { kind: ScalarKind.String, radix: 0, boolean: false, text };
}

/**
 * Decode a raw token into a key.
 * @param {Uint8Array} bytes - The input the token points into.
 * @param {number} start - The start of the token.
 * @param {number} end - The end of the token.
 * @param {string} encoding - The encoding of the token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {string} The decoded key.
 */
export function decodeKey(bytes, start, end, encoding, errors) {
  const raw = { bytes, start, end };
  switch (encoding) {
    case 'LiteralString':
      return decodeLiteralString(raw, errors);
    case 'BasicString':
      return decodeBasicString(raw, errors);
    case 'MlLiteralString':
      errors.report(
        parseError('keys cannot be multi-line literal strings')
          .withExpected([
            ['description', 'basic string'],
            ['description', 'literal string'],
          ])
          .withUnexpected(start, end),
      );
      return decodeMlLiteralString(raw, errors);
    case 'MlBasicString':
      errors.report(
        parseError('keys cannot be multi-line basic strings')
          .withExpected([
            ['description', 'basic string'],
            ['description', 'literal string'],
          ])
          .withUnexpected(start, end),
      );
      return decodeMlBasicString(raw, errors);
    default:
      return decodeUnquotedKey(raw, errors);
  }
}

/**
 * Decode a literal string token.
 * @param {Raw} raw - The raw token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {string} The decoded string.
 */
function decodeLiteralString(raw, errors) {
  let start = raw.start;
  let end = raw.end;
  if (raw.bytes[start] === 0x27) {
    start += 1;
  } else {
    errors.report(
      parseError('invalid literal string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', "'"]])
        .withUnexpected(raw.start, raw.start),
    );
  }
  if (end > start && raw.bytes[end - 1] === 0x27) {
    end -= 1;
  } else {
    errors.report(
      parseError('invalid literal string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', "'"]])
        .withUnexpected(raw.end, raw.end),
    );
  }
  for (let i = start; i < end; i++) {
    if (!isLiteralChar(raw.bytes[i])) {
      errors.report(
        parseError('invalid literal string')
          .withContext(raw.start, raw.end)
          .withExpected([['description', 'non-single-quote visible characters']])
          .withUnexpected(i, i),
      );
    }
  }
  return decoder.decode(raw.bytes.subarray(start, end));
}

/**
 * Whether a byte may appear in a literal string.
 * @param {number} byte - The byte to check.
 * @returns {boolean} True when the byte is allowed.
 */
function isLiteralChar(byte) {
  return (
    byte === 0x09 ||
    (byte >= 0x20 && byte <= 0x26) ||
    (byte >= 0x28 && byte <= 0x7e) ||
    byte >= 0x80
  );
}

/**
 * Decode a multi-line literal string token.
 * @param {Raw} raw - The raw token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {string} The decoded string.
 */
function decodeMlLiteralString(raw, errors) {
  let start = raw.start;
  let end = raw.end;
  if (matchesAt(raw.bytes, start, "'''")) {
    start += 3;
  } else {
    errors.report(
      parseError('invalid multi-line literal string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', "'"]])
        .withUnexpected(raw.start, raw.start),
    );
  }
  start = stripStartNewline(raw.bytes, start);
  if (matchesAt(raw.bytes, end - 3, "'''")) {
    end -= 3;
  } else {
    errors.report(
      parseError('invalid multi-line literal string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', "'"]])
        .withUnexpected(raw.end, raw.end),
    );
    while (end > start && raw.bytes[end - 1] === 0x27) {
      end -= 1;
    }
  }
  for (let i = start; i < end; i++) {
    const byte = raw.bytes[i];
    if (byte === 0x27 || byte === 0x0a) {
      continue;
    }
    if (byte === 0x0d) {
      if (!(i + 1 < end && raw.bytes[i + 1] === 0x0a)) {
        errors.report(
          parseError('carriage return must be followed by newline')
            .withContext(raw.start, raw.end)
            .withExpected([['literal', '\n']])
            .withUnexpected(i + 1, i + 1),
        );
      }
      continue;
    }
    if (!isLiteralChar(byte)) {
      errors.report(
        parseError('invalid multi-line literal string')
          .withContext(raw.start, raw.end)
          .withExpected([['description', 'non-single-quote characters']])
          .withUnexpected(i, i),
      );
    }
  }
  return decoder.decode(raw.bytes.subarray(start, end));
}

/**
 * Whether the bytes at an offset match a text.
 * @param {Uint8Array} bytes - The bytes to check.
 * @param {number} index - The offset to check at.
 * @param {string} text - The text to look for.
 * @returns {boolean} True when the bytes match.
 */
function matchesAt(bytes, index, text) {
  for (let i = 0; i < text.length; i++) {
    if (index + i >= bytes.length || bytes[index + i] !== text.charCodeAt(i)) {
      return false;
    }
  }
  return true;
}

/**
 * Strip the newline that starts a multi-line string.
 * @param {Uint8Array} bytes - The bytes to check.
 * @param {number} index - The offset to start at.
 * @returns {number} The offset after the newline.
 */
function stripStartNewline(bytes, index) {
  if (bytes[index] === 0x0d && bytes[index + 1] === 0x0a) {
    return index + 2;
  }
  if (bytes[index] === 0x0a) {
    return index + 1;
  }
  return index;
}

/**
 * Decode a basic string token.
 * @param {Raw} raw - The raw token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {string} The decoded string.
 */
function decodeBasicString(raw, errors) {
  let start = raw.start;
  let end = raw.end;
  if (raw.bytes[start] === 0x22) {
    start += 1;
  } else {
    errors.report(
      parseError('invalid basic string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '"']])
        .withUnexpected(raw.start, raw.start),
    );
  }
  if (end > start && raw.bytes[end - 1] === 0x22) {
    end -= 1;
  } else {
    errors.report(
      parseError('invalid basic string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '"']])
        .withUnexpected(raw.end, raw.end),
    );
  }
  return decodeBasicBody(raw, start, end, 'invalid basic string', errors);
}

/**
 * Decode the body of a basic string, resolving the escapes.
 * @param {Raw} raw - The raw token.
 * @param {number} start - The start of the body.
 * @param {number} end - The end of the body.
 * @param {string} invalidDescription - The error description for an invalid character.
 * @param {ErrorSink} errors - The error sink.
 * @returns {string} The decoded string.
 */
function decodeBasicBody(raw, start, end, invalidDescription, errors) {
  let output = '';
  let index = start;
  while (index < end) {
    const runEnd = basicUnescapedEnd(raw.bytes, index, end);
    if (runEnd > index) {
      output += decoder.decode(raw.bytes.subarray(index, runEnd));
      index = runEnd;
    }
    if (index >= end) {
      break;
    }
    if (raw.bytes[index] === 0x5c) {
      index += 1;
      const escape = escapeSeqChar(raw, index, end, errors);
      output += escape.char;
      index = escape.end;
      continue;
    }
    const runInvalidEnd = basicInvalidEnd(raw.bytes, index, end);
    errors.report(
      parseError(invalidDescription)
        .withContext(raw.start, raw.end)
        .withExpected([
          ['description', 'non-double-quote visible characters'],
          ['literal', '\\'],
        ])
        .withUnexpected(index, runInvalidEnd),
    );
    output += decoder.decode(raw.bytes.subarray(index, runInvalidEnd));
    index = runInvalidEnd;
  }
  return output;
}

/**
 * The end of the unescaped run a basic string body starts with.
 *
 * The run is the `basic-unescaped` set: whitespace characters, printable
 * characters except the quotation mark and the reverse solidus, and
 * non-ASCII.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {number} index - The offset to start at.
 * @param {number} end - The end of the body.
 * @returns {number} The offset after the run.
 */
function basicUnescapedEnd(bytes, index, end) {
  let i = index;
  while (i < end) {
    if (isBasicUnescaped(bytes[i])) {
      i += 1;
    } else {
      break;
    }
  }
  return i;
}

/**
 * Whether a byte is one of the `basic-unescaped` characters.
 * @param {number} byte - The byte to check.
 * @returns {boolean} True when the byte is unescaped content.
 */
function isBasicUnescaped(byte) {
  return (
    byte === 0x09 ||
    byte === 0x20 ||
    byte === 0x21 ||
    (byte >= 0x23 && byte <= 0x5b) ||
    (byte >= 0x5d && byte <= 0x7e) ||
    byte >= 0x80
  );
}

/**
 * The end of the invalid run a basic string body starts with.
 *
 * The run stops at the first byte that is either `basic-unescaped` or the
 * reverse solidus, so it only covers control bytes, the quotation mark and
 * the delete byte.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {number} index - The offset to start at.
 * @param {number} end - The end of the body.
 * @returns {number} The offset after the run.
 */
function basicInvalidEnd(bytes, index, end) {
  let i = index;
  while (i < end) {
    if (isBasicUnescaped(bytes[i]) || bytes[i] === 0x5c) {
      break;
    }
    i += 1;
  }
  return i;
}

/**
 * Resolve the escape sequence a basic string body starts with.
 * @param {Raw} raw - The raw token.
 * @param {number} index - The offset after the backslash.
 * @param {number} bodyEnd - The end of the string body.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{char: string, end: number}} The character and the offset after it.
 */
function escapeSeqChar(raw, index, bodyEnd, errors) {
  const expected = [
    ['literal', 'b'],
    ['literal', 'e'],
    ['literal', 'f'],
    ['literal', 'n'],
    ['literal', 'r'],
    ['literal', '\\'],
    ['literal', '"'],
    ['literal', 'x'],
    ['literal', 'u'],
    ['literal', 'U'],
  ];
  if (index >= bodyEnd) {
    errors.report(
      parseError('missing escaped value')
        .withContext(raw.start, raw.end)
        .withExpected(expected)
        .withUnexpected(index, index),
    );
    return { char: '\\', end: index };
  }
  const id = raw.bytes[index];
  switch (id) {
    case 0x62:
      return { char: '\b', end: index + 1 };
    case 0x65:
      return { char: '\u001b', end: index + 1 };
    case 0x66:
      return { char: '\f', end: index + 1 };
    case 0x6e:
      return { char: '\n', end: index + 1 };
    case 0x72:
      return { char: '\r', end: index + 1 };
    case 0x74:
      return { char: '\t', end: index + 1 };
    case 0x78:
      return hexescape(raw, index + 1, bodyEnd, 2, errors);
    case 0x75:
      return hexescape(raw, index + 1, bodyEnd, 4, errors);
    case 0x55:
      return hexescape(raw, index + 1, bodyEnd, 8, errors);
    case 0x5c:
      return { char: '\\', end: index + 1 };
    case 0x22:
      return { char: '"', end: index + 1 };
    default:
      errors.report(
        parseError('missing escaped value')
          .withContext(raw.start, raw.end)
          .withExpected(expected)
          .withUnexpected(index, index),
      );
      return { char: '\\', end: index + 1 };
  }
}

/**
 * Resolve a hexadecimal escape of a basic string body.
 * @param {Raw} raw - The raw token.
 * @param {number} index - The offset of the first digit.
 * @param {number} bodyEnd - The end of the string body.
 * @param {number} numDigits - The number of digits expected.
 * @param {ErrorSink} errors - The error sink.
 * @returns {{char: string, end: number}} The character and the offset after it.
 */
function hexescape(raw, index, bodyEnd, numDigits, errors) {
  let end = index;
  while (end < bodyEnd && isHexDigit(raw.bytes[end])) {
    end += 1;
  }
  const valueEnd = Math.min(end, index + numDigits);
  const value = decoder.decode(raw.bytes.subarray(index, valueEnd));
  if (value.length !== numDigits) {
    errors.report(
      parseError('too few unicode value digits')
        .withContext(raw.start, raw.end)
        .withExpected([['description', 'unicode hexadecimal value']])
        .withUnexpected(end, end),
    );
    return { char: '\ufffd', end: valueEnd };
  }
  const code = Number.parseInt(value, 16);
  if (Number.isNaN(code) || !isValidScalar(code)) {
    errors.report(
      parseError('invalid value')
        .withContext(raw.start, raw.end)
        .withExpected([['description', 'unicode hexadecimal value']])
        .withUnexpected(index, index),
    );
    return { char: '\ufffd', end: index + numDigits };
  }
  return { char: String.fromCodePoint(code), end: index + numDigits };
}

/**
 * Whether a code point is a valid Unicode scalar value.
 * @param {number} code - The code point.
 * @returns {boolean} True when the code point is a scalar value.
 */
function isValidScalar(code) {
  return code <= 0x10ffff && !(code >= 0xd800 && code <= 0xdfff);
}

/**
 * Whether a byte is a hexadecimal digit.
 * @param {number} byte - The byte to check.
 * @returns {boolean} True when the byte is a hexadecimal digit.
 */
function isHexDigit(byte) {
  return (
    (byte >= 0x30 && byte <= 0x39) ||
    (byte >= 0x41 && byte <= 0x46) ||
    (byte >= 0x61 && byte <= 0x66)
  );
}

/**
 * Decode a multi-line basic string token.
 * @param {Raw} raw - The raw token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {string} The decoded string.
 */
function decodeMlBasicString(raw, errors) {
  let start = raw.start;
  let end = raw.end;
  if (matchesAt(raw.bytes, start, '"""')) {
    start += 3;
  } else {
    errors.report(
      parseError('invalid multi-line basic string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '"']])
        .withUnexpected(raw.start, raw.start),
    );
  }
  start = stripStartNewline(raw.bytes, start);
  if (matchesAt(raw.bytes, end - 3, '"""')) {
    end -= 3;
  } else {
    errors.report(
      parseError('invalid multi-line basic string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '"']])
        .withUnexpected(raw.end, raw.end),
    );
  }
  let output = '';
  let index = start;
  while (index < end) {
    const runEnd = mlbUnescapedEnd(raw.bytes, index, end);
    if (runEnd > index) {
      output += decoder.decode(raw.bytes.subarray(index, runEnd));
      index = runEnd;
    }
    if (index >= end) {
      break;
    }
    if (raw.bytes[index] === 0x5c) {
      index += 1;
      const byte = index < end ? raw.bytes[index] : -1;
      if (byte === 0x20 || byte === 0x09 || byte === 0x0d || byte === 0x0a) {
        index = mlbEscapedNewline(raw, index, end, errors);
        continue;
      }
      const escape = escapeSeqChar(raw, index, end, errors);
      output += escape.char;
      index = escape.end;
      continue;
    }
    if (raw.bytes[index] === 0x0d) {
      let offset;
      if (index + 1 < end && raw.bytes[index + 1] === 0x0a) {
        offset = 2;
      } else {
        errors.report(
          parseError('carriage return must be followed by newline')
            .withContext(raw.start, raw.end)
            .withExpected([['literal', '\n']])
            .withUnexpected(index + 1, index + 1),
        );
        offset = 1;
      }
      output += decoder.decode(raw.bytes.subarray(index, index + offset));
      index += offset;
      continue;
    }
    const runInvalidEnd = mlbInvalidEnd(raw.bytes, index, end);
    errors.report(
      parseError('invalid multi-line basic string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '\\'], ['description', 'characters']])
        .withUnexpected(index, runInvalidEnd),
    );
    output += decoder.decode(raw.bytes.subarray(index, runInvalidEnd));
    index = runInvalidEnd;
  }
  return output;
}

/**
 * The end of the unescaped run a multi-line basic string body starts with.
 *
 * The run adds the quotation mark and the line feed to the
 * `basic-unescaped` set, since both may appear inside a multi-line string.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {number} index - The offset to start at.
 * @param {number} end - The end of the body.
 * @returns {number} The offset after the run.
 */
function mlbUnescapedEnd(bytes, index, end) {
  let i = index;
  while (i < end) {
    if (isBasicUnescaped(bytes[i]) || bytes[i] === 0x22 || bytes[i] === 0x0a) {
      i += 1;
    } else {
      break;
    }
  }
  return i;
}

/**
 * The end of the invalid run a multi-line basic string body starts with.
 *
 * The run stops at content characters, so it only covers control bytes other
 * than the ones the body allows.
 * @param {Uint8Array} bytes - The bytes of the input.
 * @param {number} index - The offset to start at.
 * @param {number} end - The end of the body.
 * @returns {number} The offset after the run.
 */
function mlbInvalidEnd(bytes, index, end) {
  let i = index;
  while (i < end) {
    const byte = bytes[i];
    if (
      isBasicUnescaped(byte) ||
      byte === 0x22 ||
      byte === 0x0a ||
      byte === 0x5c ||
      byte === 0x0d
    ) {
      break;
    }
    i += 1;
  }
  return i;
}

/**
 * Resolve the line ending escape of a multi-line basic string body.
 * @param {Raw} raw - The raw token.
 * @param {number} index - The offset of the first whitespace character.
 * @param {number} bodyEnd - The end of the string body.
 * @param {ErrorSink} errors - The error sink.
 * @returns {number} The offset after the escaped newline.
 */
function mlbEscapedNewline(raw, index, bodyEnd, errors) {
  let end = index;
  while (end < bodyEnd && (raw.bytes[end] === 0x20 || raw.bytes[end] === 0x09)) {
    end += 1;
  }
  if (end >= bodyEnd) {
    errors.report(
      parseError('invalid multi-line basic string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '\n']])
        .withUnexpected(end, end),
    );
  } else if (raw.bytes[end] === 0x0a) {
    end += 1;
  } else if (raw.bytes[end] === 0x0d) {
    if (end + 1 < bodyEnd && raw.bytes[end + 1] === 0x0a) {
      end += 2;
    } else {
      errors.report(
        parseError('carriage return must be followed by newline')
          .withContext(raw.start, raw.end)
          .withExpected([['literal', '\n']])
          .withUnexpected(end, end),
      );
    }
  } else {
    errors.report(
      parseError('invalid multi-line basic string')
        .withContext(raw.start, raw.end)
        .withExpected([['literal', '\n']])
        .withUnexpected(end, end),
    );
  }
  for (;;) {
    const lineStart = end;
    while (
      end < bodyEnd &&
      (raw.bytes[end] === 0x20 || raw.bytes[end] === 0x09 || raw.bytes[end] === 0x0a)
    ) {
      end += 1;
    }
    if (end < bodyEnd && raw.bytes[end] === 0x0d) {
      if (end + 1 < bodyEnd && raw.bytes[end + 1] === 0x0a) {
        end += 2;
      } else {
        errors.report(
          parseError('carriage return must be followed by newline')
            .withContext(raw.start, raw.end)
            .withExpected([['literal', '\n']])
            .withUnexpected(end + 1, end + 1),
        );
        end += 1;
      }
    }
    if (end === lineStart) {
      return end;
    }
  }
}

/**
 * Decode an unquoted key token.
 * @param {Raw} raw - The raw token.
 * @param {ErrorSink} errors - The error sink.
 * @returns {string} The decoded key.
 */
function decodeUnquotedKey(raw, errors) {
  if (raw.end === raw.start) {
    errors.report(
      parseError('unquoted keys cannot be empty')
        .withContext(raw.start, raw.end)
        .withExpected([
          ['description', 'letters'],
          ['description', 'numbers'],
          ['literal', '-'],
          ['literal', '_'],
        ])
        .withUnexpected(raw.start, raw.end),
    );
  }
  let span = null;
  for (let i = raw.start; i < raw.end; i++) {
    if (!isUnquotedChar(raw.bytes[i])) {
      if (span !== null) {
        if (i === span.end) {
          span = { start: span.start, end: i + 1 };
        } else {
          errors.report(
            parseError('invalid unquoted key')
              .withContext(raw.start, raw.end)
              .withExpected([
                ['description', 'letters'],
                ['description', 'numbers'],
                ['literal', '-'],
                ['literal', '_'],
              ])
              .withUnexpected(span.start, span.end),
          );
          span = { start: i, end: i + 1 };
        }
      } else {
        span = { start: i, end: i + 1 };
      }
    }
  }
  if (span !== null) {
    errors.report(
      parseError('invalid unquoted key')
        .withContext(raw.start, raw.end)
        .withExpected([
          ['description', 'letters'],
          ['description', 'numbers'],
          ['literal', '-'],
          ['literal', '_'],
        ])
        .withUnexpected(span.start, span.end),
    );
  }
  return decoder.decode(raw.bytes.subarray(raw.start, raw.end));
}

/**
 * Whether a byte may appear in an unquoted key.
 * @param {number} byte - The byte to check.
 * @returns {boolean} True when the byte is allowed.
 */
function isUnquotedChar(byte) {
  return (
    (byte >= 0x41 && byte <= 0x5a) ||
    (byte >= 0x61 && byte <= 0x7a) ||
    (byte >= 0x30 && byte <= 0x39) ||
    byte === 0x2d ||
    byte === 0x5f
  );
}
