'use strict';

// Characters Python's str.isprintable() rejects: non printable and non ASCII
// space separators. They are escaped by repr().
const NON_PRINTABLE = /[\p{C}\p{Z}]/u;

const SHORT_ESCAPES = { '\\': '\\\\', '\n': '\\n', '\r': '\\r', '\t': '\\t' };

function escapeCodePoint(ch) {
  const cp = ch.codePointAt(0);
  if (cp <= 0xff) {
    return '\\x' + cp.toString(16).padStart(2, '0');
  }
  if (cp <= 0xffff) {
    return '\\u' + cp.toString(16).padStart(4, '0');
  }
  return '\\U' + cp.toString(16).padStart(8, '0');
}

/**
 * Python's repr() for strings: used to build error messages that quote a
 * piece of user input the way the original does.
 */
/** The characters of a string as Python sees them: one per code point. */
function codePoints(string) {
  return Array.from(string);
}

function repr(string) {
  const quote = string.includes("'") && !string.includes('"') ? '"' : "'";
  let out = quote;
  for (const ch of string) {
    if (ch === quote) {
      out += '\\' + ch;
    } else if (SHORT_ESCAPES[ch]) {
      out += SHORT_ESCAPES[ch];
    } else if (ch !== ' ' && NON_PRINTABLE.test(ch)) {
      out += escapeCodePoint(ch);
    } else {
      out += ch;
    }
  }
  return out + quote;
}

module.exports = { codePoints, repr };
