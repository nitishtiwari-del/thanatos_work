'use strict';

import { InputMismatchException, NoSuchElementException } from './longmath.js';
import { parseDouble, parseLong } from './jdouble.js';

// Java's Character.isWhitespace.
export function isJavaWhitespace(cp) {
  if (cp === 0x09 || cp === 0x0a || cp === 0x0b || cp === 0x0c || cp === 0x0d ||
      cp === 0x1c || cp === 0x1d || cp === 0x1e || cp === 0x1f || cp === 0x20) {
    return true;
  }
  if (cp < 0x2000) return false;
  // Space separators (Zs) that are not non-breaking:
  if (cp === 0x1680 || cp === 0x205f || cp === 0x3000) return true;
  if (cp >= 0x2000 && cp <= 0x200a && cp !== 0x2007) return true;
  return false;
}

// The JDK 8 Scanner float pattern for the US locale:
//   ([+-]?(NaN|Infinity|((digits|groupedDigits)(decimal digits)?|decimal digits)
//          ([eE][+-]?digits)?)[fFdD]?)
// where digits is \p{javaDigit}+ (Unicode decimal digits) and groupedDigits is
// \p{javaDigit}{1,3}(,\p{javaDigit}{3})*. The pattern must match a whole token.
const DIGIT = '\\p{Nd}';
const FLOAT_PATTERN = new RegExp(
  '^(?:' +
  '(?:[+-]?(?:' + DIGIT + '+|' + DIGIT + '{1,3}(?:,' + DIGIT + '{3})*)(?:\\.' + DIGIT + '+)?' +
  '|\\.' + DIGIT + '+)' +
  '(?:[eE][+-]?' + DIGIT + '+)?[fFdD]?' +
  '|[+-]?(?:NaN|Infinity)' +
  ')$', 'u');

// Java Scanner emulation for the two configurations used by the original:
//   - delimiter "[ ,\r\n]" (log scanning), with useLocale(Locale.US)
//   - the default whitespace delimiter (input file reading)
export class Scanner {
  constructor(text, delimiter) {
    this.text = text;
    this.len = text.length;
    this.pos = 0;
    if (delimiter === 'default') {
      this.delim = 'whitespace';
    } else {
      this.delim = 'csv'; // [ ,\r\n]
    }
  }

  isDelim(cp) {
    if (this.delim === 'whitespace') return isJavaWhitespace(cp);
    return cp === 0x20 || cp === 0x2c || cp === 0x0d || cp === 0x0a;
  }

  skipDelimiters() {
    let p = this.pos;
    while (p < this.len && this.isDelim(this.text.charCodeAt(p))) p++;
    return p;
  }

  // Returns the next complete token (between delimiters) or null if the input
  // is exhausted. Does not consume.
  peekToken() {
    const start = this.skipDelimiters();
    if (start >= this.len) return null;
    let end = start;
    while (end < this.len && !this.isDelim(this.text.charCodeAt(end))) end++;
    return this.text.slice(start, end);
  }

  // hasNext(Pattern): true if the next complete token fully matches the pattern.
  // The pattern is a RegExp (full match) or a predicate on the token.
  static matchToken(pattern, token) {
    if (pattern instanceof RegExp) {
      // Java's matches() anchors at the beginning but not the end, so anchor it:
      const re = new RegExp('^(?:' + pattern.source + ')$', pattern.flags);
      return re.test(token);
    }
    return pattern(token);
  }

  hasNext(pattern) {
    const t = this.peekToken();
    return t !== null && Scanner.matchToken(pattern, t);
  }

  // next() / next(Pattern).
  next(pattern) {
    const token = this.peekToken();
    if (token === null) {
      throw new NoSuchElementException('null');
    }
    if (pattern && !Scanner.matchToken(pattern, token)) {
      throw new InputMismatchException();
    }
    this.pos = this.skipDelimiters() + token.length;
    return token;
  }

  // --- float/double token matching (Locale.US) ---
  matchesFloat(token) {
    return FLOAT_PATTERN.test(token);
  }

  hasNextDouble() {
    const t = this.peekToken();
    return t !== null && this.matchesFloat(t);
  }

  nextDouble() {
    const t = this.peekToken();
    if (t === null) {
      throw new NoSuchElementException('null');
    }
    if (!this.matchesFloat(t)) {
      throw new InputMismatchException();
    }
    this.pos = this.skipDelimiters() + t.length;
    return this.parseFloatToken(t);
  }

  parseFloatToken(token) {
    // The Scanner strips the [fFdD] suffix and the grouping separators, then
    // hands the result to Double.parseDouble (which is ASCII-only):
    let s = token;
    if (/[fFdD]$/.test(s)) {
      s = s.slice(0, -1);
    }
    s = s.replace(/,/g, '');
    return parseDouble(s);
  }

  // --- line support ---
  hasNextLine() {
    return this.pos < this.len;
  }

  nextLine() {
    if (this.pos >= this.len) {
      throw new NoSuchElementException('No line found');
    }
    let p = this.pos;
    while (p < this.len) {
      const c = this.text.charCodeAt(p);
      if (c === 0x0a) {
        const line = this.text.slice(this.pos, p);
        this.pos = p + 1;
        return line;
      }
      if (c === 0x0d) {
        const line = this.text.slice(this.pos, p);
        this.pos = p + 1;
        if (this.pos < this.len && this.text.charCodeAt(this.pos) === 0x0a) {
          this.pos++;
        }
        return line;
      }
      // Unicode line separators (part of Java's line separator pattern):
      if (c === 0x85 || c === 0x2028 || c === 0x2029) {
        const line = this.text.slice(this.pos, p);
        this.pos = p + 1;
        return line;
      }
      p++;
    }
    const line = this.text.slice(this.pos, this.len);
    this.pos = this.len;
    return line;
  }
}
