/**
 * The TOML lexer, a port of the `toml_parser` crate's lexer.
 *
 * Tokens carry byte offsets into the input, which later become the spans of
 * the errors the crate reports.
 * @module toml-lexer
 */

/**
 * The kinds of token the lexer produces.
 * @enum {string}
 */
export const TokenKind = {
  Dot: 'Dot',
  Equals: 'Equals',
  Comma: 'Comma',
  LeftSquareBracket: 'LeftSquareBracket',
  RightSquareBracket: 'RightSquareBracket',
  LeftCurlyBracket: 'LeftCurlyBracket',
  RightCurlyBracket: 'RightCurlyBracket',
  Whitespace: 'Whitespace',
  Comment: 'Comment',
  Newline: 'Newline',
  LiteralString: 'LiteralString',
  BasicString: 'BasicString',
  MlLiteralString: 'MlLiteralString',
  MlBasicString: 'MlBasicString',
  Atom: 'Atom',
  Eof: 'Eof',
};

/**
 * Lex a whole input into tokens, ending with an `Eof` token.
 * @param {Uint8Array} bytes - The UTF-8 bytes of the input.
 * @returns {{kind: string, start: number, end: number}[]} The tokens.
 */
export function lex(bytes) {
  const tokens = [];
  let start = 0;
  if (bytes.length >= 3 && bytes[0] === 0xef && bytes[1] === 0xbb && bytes[2] === 0xbf) {
    start = 3;
  }
  let index = start;
  while (index < bytes.length) {
    const tokenStart = index;
    const byte = bytes[index];
    let kind;
    switch (byte) {
      case 0x2e:
        index += 1;
        kind = TokenKind.Dot;
        break;
      case 0x3d:
        index += 1;
        kind = TokenKind.Equals;
        break;
      case 0x2c:
        index += 1;
        kind = TokenKind.Comma;
        break;
      case 0x5b:
        index += 1;
        kind = TokenKind.LeftSquareBracket;
        break;
      case 0x5d:
        index += 1;
        kind = TokenKind.RightSquareBracket;
        break;
      case 0x7b:
        index += 1;
        kind = TokenKind.LeftCurlyBracket;
        break;
      case 0x7d:
        index += 1;
        kind = TokenKind.RightCurlyBracket;
        break;
      case 0x20:
      case 0x09:
        while (index < bytes.length && (bytes[index] === 0x20 || bytes[index] === 0x09)) {
          index += 1;
        }
        kind = TokenKind.Whitespace;
        break;
      case 0x23: {
        while (index < bytes.length) {
          if (bytes[index] === 0x0d && index + 1 < bytes.length && bytes[index + 1] === 0x0a) {
            break;
          }
          if (bytes[index] === 0x0a) {
            break;
          }
          index += 1;
        }
        kind = TokenKind.Comment;
        break;
      }
      case 0x0d: {
        index += 1;
        if (index < bytes.length && bytes[index] === 0x0a) {
          index += 1;
        }
        kind = TokenKind.Newline;
        break;
      }
      case 0x0a:
        index += 1;
        kind = TokenKind.Newline;
        break;
      case 0x27: {
        if (startsWith(bytes, index, "'''")) {
          index += 3;
          const found = findSequence(bytes, index, "'''");
          if (found === -1) {
            index = bytes.length;
          } else {
            index = found + 3;
          }
          // The lexer may consume up to two extra quotes of the closing run.
          if (index < bytes.length && bytes[index] === 0x27) {
            index += 1;
            if (index < bytes.length && bytes[index] === 0x27) {
              index += 1;
            }
          }
          kind = TokenKind.MlLiteralString;
        } else {
          index += 1;
          const found = findQuoteOrNewline(bytes, index, 0x27);
          if (found === -1) {
            index = bytes.length;
          } else if (bytes[found] === 0x27) {
            index = found + 1;
          } else {
            index = found;
          }
          kind = TokenKind.LiteralString;
        }
        break;
      }
      case 0x22: {
        if (startsWith(bytes, index, '"""')) {
          index += 3;
          for (;;) {
            const found = findMlBasicEnd(bytes, index);
            if (found === -1) {
              index = bytes.length;
              break;
            }
            if (bytes[found] === 0x22) {
              index = found + 3;
              break;
            }
            // An escape: keep scanning after the backslash and its target.
            index = found + 1;
            if (index < bytes.length && (bytes[index] === 0x5c || bytes[index] === 0x22)) {
              index += 1;
            }
          }
          if (index < bytes.length && bytes[index] === 0x22) {
            index += 1;
            if (index < bytes.length && bytes[index] === 0x22) {
              index += 1;
            }
          }
          kind = TokenKind.MlBasicString;
        } else {
          index += 1;
          for (;;) {
            const found = findBasicEnd(bytes, index);
            if (found === -1) {
              index = bytes.length;
              break;
            }
            if (bytes[found] === 0x22) {
              index = found + 1;
              break;
            }
            if (bytes[found] === 0x0a) {
              index = found;
              break;
            }
            // An escape: keep scanning after the backslash and its target.
            index = found + 1;
            if (index < bytes.length && (bytes[index] === 0x5c || bytes[index] === 0x22)) {
              index += 1;
            }
          }
          kind = TokenKind.BasicString;
        }
        break;
      }
      default: {
        while (
          index < bytes.length &&
          ![
            0x2e, 0x3d, 0x2c, 0x5b, 0x5d, 0x7b, 0x7d, 0x20, 0x09, 0x23, 0x0d, 0x0a,
          ].includes(bytes[index])
        ) {
          index += 1;
        }
        kind = TokenKind.Atom;
        break;
      }
    }
    tokens.push({ kind, start: tokenStart, end: index });
  }
  tokens.push({ kind: TokenKind.Eof, start: bytes.length, end: bytes.length });
  return tokens;
}

/**
 * Whether the bytes at an offset start with a text.
 * @param {Uint8Array} bytes - The bytes to check.
 * @param {number} index - The offset to check at.
 * @param {string} text - The text to look for.
 * @returns {boolean} True when the bytes match.
 */
function startsWith(bytes, index, text) {
  for (let i = 0; i < text.length; i++) {
    if (index + i >= bytes.length || bytes[index + i] !== text.charCodeAt(i)) {
      return false;
    }
  }
  return true;
}

/**
 * Find the first occurrence of a text in the bytes.
 * @param {Uint8Array} bytes - The bytes to search.
 * @param {number} from - The offset to search from.
 * @param {string} text - The text to find.
 * @returns {number} The offset, or -1 when there is none.
 */
function findSequence(bytes, from, text) {
  outer: for (let i = from; i + text.length <= bytes.length; i++) {
    for (let j = 0; j < text.length; j++) {
      if (bytes[i + j] !== text.charCodeAt(j)) {
        continue outer;
      }
    }
    return i;
  }
  return -1;
}

/**
 * Find a single quote or a newline in the bytes.
 * @param {Uint8Array} bytes - The bytes to search.
 * @param {number} from - The offset to search from.
 * @param {number} quote - The quote byte to find.
 * @returns {number} The offset, or -1 when there is none.
 */
function findQuoteOrNewline(bytes, from, quote) {
  for (let i = from; i < bytes.length; i++) {
    if (bytes[i] === quote || bytes[i] === 0x0a) {
      return i;
    }
  }
  return -1;
}

/**
 * Find a closing double quote, an escape or a newline in the bytes.
 * @param {Uint8Array} bytes - The bytes to search.
 * @param {number} from - The offset to search from.
 * @returns {number} The offset, or -1 when there is none.
 */
function findBasicEnd(bytes, from) {
  for (let i = from; i < bytes.length; i++) {
    const byte = bytes[i];
    if (byte === 0x22 || byte === 0x5c || byte === 0x0a) {
      return i;
    }
  }
  return -1;
}

/**
 * Find a closing multi-line delimiter or an escape in the bytes.
 * @param {Uint8Array} bytes - The bytes to search.
 * @param {number} from - The offset to search from.
 * @returns {number} The offset, or -1 when there is none.
 */
function findMlBasicEnd(bytes, from) {
  for (let i = from; i + 2 < bytes.length; i++) {
    const byte = bytes[i];
    if (byte === 0x22) {
      if (bytes[i + 1] === 0x22 && bytes[i + 2] === 0x22) {
        return i;
      }
      // A single or double quote inside the string: skip it like the Rust
      // lexer's search for the delimiter does not stop here.
      continue;
    }
    if (byte === 0x5c) {
      return i;
    }
  }
  return -1;
}
