'use strict';

/** html.escape() */
function htmlEscape(s, quote = true) {
  let out = s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  if (quote) out = out.replace(/"/g, '&quot;').replace(/'/g, '&#x27;');
  return out;
}

/** str.encode('ascii', 'ignore').decode('utf8') */
function asciiIgnore(s) {
  let out = '';
  for (const ch of s) {
    if (ch.codePointAt(0) < 128) out += ch;
  }
  return out;
}

const NON_PRINTABLE = /^[\p{C}\p{Z}]$/u;

/** str.isprintable() for a single character. */
function isPrintable(ch) {
  if (ch === ' ') return true;
  return !NON_PRINTABLE.test(ch);
}

function hex(n, width) {
  return n.toString(16).padStart(width, '0');
}

/** repr() of a string. */
function pyRepr(s) {
  const quote = s.includes("'") && !s.includes('"') ? '"' : "'";
  let out = quote;
  for (const ch of s) {
    const cp = ch.codePointAt(0);
    if (ch === quote || ch === '\\') out += '\\' + ch;
    else if (ch === '\n') out += '\\n';
    else if (ch === '\r') out += '\\r';
    else if (ch === '\t') out += '\\t';
    else if (!isPrintable(ch)) {
      if (cp < 0x100) out += '\\x' + hex(cp, 2);
      else if (cp < 0x10000) out += '\\u' + hex(cp, 4);
      else out += '\\U' + hex(cp, 8);
    } else out += ch;
  }
  return out + quote;
}

/** repr() of a bytes object. */
function bytesRepr(buf) {
  const s = Array.from(buf, (b) => String.fromCharCode(b)).join('');
  const quote = s.includes("'") && !s.includes('"') ? '"' : "'";
  let out = 'b' + quote;
  for (const ch of s) {
    const cp = ch.charCodeAt(0);
    if (ch === quote || ch === '\\') out += '\\' + ch;
    else if (ch === '\n') out += '\\n';
    else if (ch === '\r') out += '\\r';
    else if (ch === '\t') out += '\\t';
    else if (cp < 0x20 || cp >= 0x7f) out += '\\x' + hex(cp, 2);
    else out += ch;
  }
  return out + quote;
}

// Characters for which Py_UNICODE_ISSPACE() is true.
const PY_SPACE = /[\t\n\v\f\r\x1c-\x1f \x85\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/;
const PY_DIGIT = /\p{Nd}/u;

function decimalValue(ch) {
  if (!PY_DIGIT.test(ch)) return -1;
  const cp = ch.codePointAt(0);
  for (let value = 0; value < 10; value += 1) {
    const prev = String.fromCodePoint(cp - value - 1);
    if (!PY_DIGIT.test(prev)) return value;
  }
  return -1;
}

/**
 * int(str). Returns a BigInt, or null when ValueError would be raised.
 */
function pyInt(text) {
  let i = 0;
  let j = text.length;
  while (i < j && PY_SPACE.test(text[i])) i += 1;
  while (j > i && PY_SPACE.test(text[j - 1])) j -= 1;
  let body = text.slice(i, j);
  let negative = false;
  if (body.startsWith('+') || body.startsWith('-')) {
    negative = body[0] === '-';
    body = body.slice(1);
  }
  if (body === '') return null;
  let digits = '';
  let prevUnderscore = true; // an underscore may not come first
  for (const ch of body) {
    if (ch === '_') {
      if (prevUnderscore) return null;
      prevUnderscore = true;
      continue;
    }
    const value = decimalValue(ch);
    if (value < 0) return null;
    digits += String(value);
    prevUnderscore = false;
  }
  if (prevUnderscore) return null;
  const result = BigInt(digits);
  return negative ? -result : result;
}

/** len() of a string, which counts code points rather than UTF-16 units. */
function codePointLength(s) {
  let extra = 0;
  for (let i = 0; i < s.length; i += 1) {
    const code = s.charCodeAt(i);
    if (code >= 0xd800 && code <= 0xdbff && i + 1 < s.length) {
      const next = s.charCodeAt(i + 1);
      if (next >= 0xdc00 && next <= 0xdfff) {
        extra += 1;
        i += 1;
      }
    }
  }
  return s.length - extra;
}

module.exports = {
  htmlEscape,
  asciiIgnore,
  pyRepr,
  bytesRepr,
  pyInt,
  codePointLength,
};
