'use strict';
/*
 * Python 3.9 compatible primitives used across the LinkFinder port.
 *
 * The original tool is a Python program; this module reproduces the exact
 * semantics of the CPython helpers the tool relies on (str.encode/decode,
 * int(), html.escape, str repr, error objects and text output).
 */

const fs = require('fs');

// ---------------------------------------------------------------------------
// Errors
//
// Every failure that CPython would report as an exception is raised as a
// PyError carrying the exception name CPython would print on the last
// traceback line ("ValueError: ...").
// ---------------------------------------------------------------------------

class PyError extends Error {
  constructor(pyName, message) {
    super(message);
    this.name = pyName;
    this.pyName = pyName;
  }
  /** The last line of the equivalent CPython traceback. */
  pyLine() {
    return this.pyName + ': ' + this.message;
  }
}

/** re.error, keeps the pattern position so the message can be built lazily. */
class RegexError extends PyError {
  constructor(message, pattern, pos) {
    super('re.error', message);
    this.pattern = pattern;
    this.pos = pos === undefined ? null : pos;
    this.baseMessage = message;
    // CPython only appends the position when the pattern reports one.
    this.message = (pos === undefined || pos === null) ? message : message + ' at position ' + pos;
  }
}

class ValueError extends PyError {
  constructor(message) { super('ValueError', message); }
}

class OSError extends PyError {
  constructor(message) { super('OSError', message); }
}

class UnicodeDecodeError extends PyError {
  constructor(message) { super('UnicodeDecodeError', message); }
}

class OverflowError extends PyError {
  constructor(message) { super('OverflowError', message); }
}

// ---------------------------------------------------------------------------
// Text output.  Everything is written synchronously so that the process can
// exit with the right status code without losing buffered output.
// ---------------------------------------------------------------------------

/** When set, print() writes to this descriptor instead of stdout. */
let printSuppressed = null;

function writeSync(fd, text) {
  const buffer = Buffer.from(text, 'utf8');
  let offset = 0;
  while (offset < buffer.length) {
    offset += fs.writeSync(fd, buffer, offset, buffer.length - offset);
  }
}

/** CPython print(): write the value followed by a newline to stdout. */
function print(text) {
  if (printSuppressed !== null) {
    writeSync(printSuppressed, text + '\n');
    return;
  }
  writeSync(1, text + '\n');
}

/**
 * The original closes fd 1 and opens /dev/null over it while it saves the
 * report; this redirects print() the same way.  Returns the previous sink.
 */
function suppressPrint(fd) {
  const previous = printSuppressed;
  printSuppressed = fd === undefined ? 2 : fd;
  return previous;
}

function restorePrint(previous) {
  printSuppressed = previous;
}

/** Write text to standard error. */
function printErr(text) {
  writeSync(2, text);
}

// ---------------------------------------------------------------------------
// Character classification.  The tables below mirror the CPython helpers
// (which are driven by the Unicode database shipped with the interpreter).
// ---------------------------------------------------------------------------

// Unicode whitespace: \t\n\v\f\r, \x1c-\x1f, plus the Zs/Zl/Zp and NEL
// characters matched by str.isspace().
const SPACE_RE = /[\t\n\x0b\f\r \x1c-\x1f\x85\xa0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/u;
// Whitespace accepted by int() (Py_UNICODE_ISSPACE uses the plain ASCII
// whitespace macro below 0x80, so \x1c-\x1f are not stripped there).
const INT_SPACE_RE = /[\t\n\x0b\f\r \x85\xa0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/u;
// re's \s is str.isspace().
const IS_SPACE_RE = SPACE_RE;

// Decimal digits (category Nd).  Every Nd block in the Unicode database is a
// complete run of ten code points, so the digit value is cp - start.
const ND_STARTS = [
  0x30, 0x660, 0x6f0, 0x7c0, 0x966, 0x9e6, 0xa66, 0xae6, 0xb66, 0xbe6, 0xc66,
  0xce6, 0xd66, 0xde6, 0xe50, 0xed0, 0xf20, 0x1040, 0x1090, 0x17e0, 0x1810,
  0x1946, 0x19d0, 0x1a80, 0x1a90, 0x1b50, 0x1bb0, 0x1c40, 0x1c50, 0xa620,
  0xa8d0, 0xa900, 0xa9d0, 0xa9f0, 0xaa50, 0xabf0, 0xff10, 0x104a0, 0x10d30,
  0x11066, 0x110f0, 0x11136, 0x111d0, 0x112f0, 0x11450, 0x114d0, 0x11650,
  0x116c0, 0x11730, 0x118e0, 0x11950, 0x11c50, 0x11d50, 0x11da0, 0x16a60,
  0x16ac0, 0x16b50, 0x1d7ce, 0x1d7d8, 0x1d7e2, 0x1d7ec, 0x1d7f6, 0x1e140,
  0x1e2f0, 0x1e950, 0x1fbf0,
];

/** Decimal digit value of a Nd character, or -1. */
function decimalDigit(ch) {
  const cp = ch.codePointAt(0);
  for (let i = 0; i < ND_STARTS.length; i++) {
    const start = ND_STARTS[i];
    if (cp >= start && cp < start + 10) return cp - start;
  }
  return -1;
}

function pyIsspace(ch) { return SPACE_RE.test(ch); }

// ---------------------------------------------------------------------------
// int() - CPython parses int(str) by first mapping Nd digits to ASCII digits
// and Unicode whitespace to ' ', then using the ASCII integer parser
// (underscores allowed between digits, sign allowed).
// ---------------------------------------------------------------------------

/**
 * Parse a string exactly like CPython's int(str) for base 10.
 * Returns a BigInt.
 * @param {string} str
 */
function pyInt(str) {
  // _PyUnicode_TransformDecimalAndSpaceToASCII
  let transformed = '';
  for (const ch of str) {
    const digit = decimalDigit(ch);
    if (digit >= 0) {
      transformed += String.fromCharCode(0x30 + digit);
    } else if (INT_SPACE_RE.test(ch)) {
      transformed += ' ';
    } else {
      transformed += ch;
    }
  }
  const stripped = transformed.replace(/^ +/, '').replace(/ +$/, '');
  let index = 0;
  let negative = false;
  if (index < stripped.length && (stripped[index] === '+' || stripped[index] === '-')) {
    negative = stripped[index] === '-';
    index++;
  }
  let digits = '';
  let sawDigit = false;
  let pendingUnderscore = false;
  while (index < stripped.length) {
    const ch = stripped[index];
    if (ch === '_') {
      if (!sawDigit || pendingUnderscore || index + 1 >= stripped.length) {
        throw intError(str);
      }
      pendingUnderscore = true;
    } else if (ch >= '0' && ch <= '9') {
      digits += ch;
      sawDigit = true;
      pendingUnderscore = false;
    } else {
      throw intError(str);
    }
    index++;
  }
  if (!sawDigit) throw intError(str);
  const value = BigInt(digits);
  return negative ? -value : value;
}
// argparse reports conversion failures with the type's Python name.
pyInt.pyName = 'int';

function intError(str) {
  return new ValueError('invalid literal for int() with base 10: ' + pyRepr(str));
}

// ---------------------------------------------------------------------------
// str.encode('ascii', 'ignore') / html.escape / repr
// ---------------------------------------------------------------------------

/** Drop every non-ASCII code point, like str.encode('ascii', 'ignore'). */
function asciiIgnore(str) {
  return str.replace(/[^\x00-\x7f]/g, '');
}

/** CPython html.escape(s, quote=True). */
function htmlEscape(str) {
  return str
    .replace(/&/g, '&amp;')
    .replace(/>/g, '&gt;')
    .replace(/</g, '&lt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#x27;');
}

// str.isprintable() == not one of Cc Cf Cs Co Cn Zl Zp Zs (space excepted).
const NON_PRINTABLE_RE = /[\p{Cc}\p{Cf}\p{Cs}\p{Co}\p{Zl}\p{Zp}\p{Zs}\p{Cn}]/u;

function pyRepr(str) {
  let quote = "'";
  if (str.indexOf("'") !== -1 && str.indexOf('"') === -1) {
    quote = '"';
  }
  let out = '';
  for (const ch of str) {
    if (ch === '\\') {
      out += '\\\\';
    } else if (ch === quote) {
      out += '\\' + ch;
    } else if (ch === '\n') {
      out += '\\n';
    } else if (ch === '\r') {
      out += '\\r';
    } else if (ch === '\t') {
      out += '\\t';
    } else if (ch !== ' ' && NON_PRINTABLE_RE.test(ch)) {
      const cp = ch.codePointAt(0);
      if (cp < 0x100) {
        out += '\\x' + cp.toString(16).padStart(2, '0');
      } else if (cp < 0x10000) {
        out += '\\u' + cp.toString(16).padStart(4, '0');
      } else {
        out += '\\U' + cp.toString(16).padStart(8, '0');
      }
    } else {
      out += ch;
    }
  }
  return quote + out + quote;
}

// ---------------------------------------------------------------------------
// UTF-8 decoding
//
// Buffer.toString('utf8') implements the same U+FFFD replacement policy as
// CPython's 'utf-8' decode with errors='replace' (maximal subparts).
// ---------------------------------------------------------------------------

/** bytes.decode('utf-8', 'replace') */
function decodeUtf8Replace(buffer) {
  return buffer.toString('utf8');
}

/** Build the UnicodeDecodeError for the invalid subpart buffer[start:end). */
function utf8StrictError(buffer, start, end, reason) {
  const first = buffer[start];
  const where = (end - start) === 1
    ? "byte 0x" + first.toString(16).padStart(2, '0') + ' in position ' + start
    : 'bytes in position ' + start + '-' + (end - 1);
  return new UnicodeDecodeError("'utf-8' codec can't decode " + where + ': ' + reason);
}

/**
 * bytes.decode('utf-8') - raises UnicodeDecodeError with CPython's message.
 * Positions are byte offsets, the reported span is the maximal invalid
 * subpart of the input (the well formed prefix of a broken sequence).
 */
function decodeUtf8Strict(buffer) {
  const len = buffer.length;
  let i = 0;
  while (i < len) {
    const b = buffer[i];
    if (b < 0x80) { i++; continue; }
    let seqLen = 0;
    let lo2 = 0x80;
    let hi2 = 0xbf;
    if (b < 0xc2) {
      // 0x80-0xbf continuation byte, 0xc0/0xc1 overlong: invalid starter.
      throw utf8StrictError(buffer, i, i + 1, 'invalid start byte');
    } else if (b < 0xe0) {
      seqLen = 2;
    } else if (b < 0xf0) {
      seqLen = 3;
      if (b === 0xe0) lo2 = 0xa0; // exclude overlong
      if (b === 0xed) hi2 = 0x9f; // exclude surrogates
    } else if (b < 0xf5) {
      seqLen = 4;
      if (b === 0xf0) lo2 = 0x90; // exclude overlong
      if (b === 0xf4) hi2 = 0x8f; // exclude > U+10FFFF
    } else {
      throw utf8StrictError(buffer, i, i + 1, 'invalid start byte'); // 0xf5-0xff
    }
    // Walk the continuation bytes of the sequence.
    let j = i + 1;
    for (let k = 1; k < seqLen; k++, j++) {
      if (j >= len) {
        throw utf8StrictError(buffer, i, len, 'unexpected end of data');
      }
      const c = buffer[j];
      const isContinuation = (c & 0xc0) === 0x80 && c >= lo2 && c <= hi2;
      if (!isContinuation) {
        throw utf8StrictError(buffer, i, j, 'invalid continuation byte');
      }
      // Only the second byte carries the special range constraints.
      lo2 = 0x80;
      hi2 = 0xbf;
    }
    i = j;
  }
  return buffer.toString('utf8');
}

// ---------------------------------------------------------------------------
// Code point indexing helpers.
//
// CPython strings are sequences of code points while JS strings are UTF-16
// code units.  For inputs containing astral characters the index arithmetic
// of the original tool has to be performed in code point space, so a mapping
// is built lazily when needed.
// ---------------------------------------------------------------------------

/**
 * Returns an object describing how to translate between code point indexes
 * and JS string indexes, or null when the string is entirely BMP (the common
 * and fast case where both spaces coincide).
 */
function codePointMap(str) {
  let hasAstral = false;
  for (let i = 0; i < str.length; i++) {
    const c = str.charCodeAt(i);
    if (c >= 0xd800 && c <= 0xdbff) { hasAstral = true; break; }
  }
  if (!hasAstral) return null;
  // cpIndex -> unitIndex
  const toUnit = [];
  for (let i = 0; i < str.length;) {
    toUnit.push(i);
    const c = str.charCodeAt(i);
    if (c >= 0xd800 && c <= 0xdbff && i + 1 < str.length &&
        str.charCodeAt(i + 1) >= 0xdc00 && str.charCodeAt(i + 1) <= 0xdfff) {
      i += 2;
    } else {
      i += 1;
    }
  }
  return { toUnit, cpCount: toUnit.length };
}

/** Number of code points of a string (str.__len__()). */
function codePointLength(str) {
  let count = 0;
  for (let i = 0; i < str.length;) {
    count++;
    const c = str.charCodeAt(i);
    if (c >= 0xd800 && c <= 0xdbff && i + 1 < str.length &&
        str.charCodeAt(i + 1) >= 0xdc00 && str.charCodeAt(i + 1) <= 0xdfff) {
      i += 2;
    } else {
      i += 1;
    }
  }
  return count;
}

module.exports = {
  PyError, RegexError, ValueError, OSError, UnicodeDecodeError, OverflowError,
  writeSync, print, printErr, suppressPrint, restorePrint,
  pyIsspace, decimalDigit, IS_SPACE_RE,
  pyInt,
  asciiIgnore, htmlEscape, pyRepr,
  decodeUtf8Replace, decodeUtf8Strict,
  codePointMap, codePointLength,
};
