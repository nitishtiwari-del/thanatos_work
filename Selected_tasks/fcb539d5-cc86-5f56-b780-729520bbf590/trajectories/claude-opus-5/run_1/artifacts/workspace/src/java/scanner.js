'use strict';

// A faithful enough java.util.Scanner (Locale.US) for the two ways jHiccup
// scans text: the whitespace delimited input files of HiccupMeter and the
// "[ ,\r\n]" delimited histogram logs of HdrHistogram.
//
// The behaviours that matter and are reproduced here: a token is the text up to
// the next delimiter match after skipping (at most) one leading delimiter match,
// so consecutive delimiters produce empty tokens; a token that does not match
// the requested pattern raises InputMismatchException without consuming it;
// nextLine() consumes through the next line terminator and fails with
// NoSuchElementException("No line found") at the end of the input.

const {
  noSuchElementException,
  inputMismatchException,
  isJavaThrowable,
} = require('./throwable');
const { parseDouble } = require('./lang');

// Character.isWhitespace(): the Unicode space characters other than the
// non-breaking ones, plus the ASCII control characters Java treats as space.
const JAVA_WHITESPACE = '[\\t\\n\\u000B\\f\\r\\u001C\\u001D\\u001E\\u001F \\u1680'
  + '\\u2000-\\u2006\\u2008-\\u200A\\u2028\\u2029\\u205F\\u3000]+';
const LOG_DELIMITER = '[ ,\\r\\n]';

const LINE_TERMINATORS = ['\r\n', '\n', '\r', '\u2028', '\u2029', '\u0085'];

const DIGIT = '(?:[0-9]|\\p{Nd})';
const GROUPED_NUMERAL = `(?:(?![0])${DIGIT}${DIGIT}?${DIGIT}?(?:,${DIGIT}${DIGIT}${DIGIT})+)`;
const NUMERAL = `(?:${DIGIT}+|${GROUPED_NUMERAL})`;
const DECIMAL_NUMERAL = `(?:${NUMERAL}|${NUMERAL}\\.${DIGIT}*|\\.${DIGIT}+)`;
const EXPONENT = `(?:[eE][+-]?${DIGIT}+)?`;
const NON_NUMBER = '(?:NaN|Infinity|\\u221E)';
const HEX_FLOAT = '(?:[+-]?0[xX][0-9a-fA-F]*\\.[0-9a-fA-F]+(?:[pP][-+]?[0-9]+)?)';
const FLOAT_PATTERN = new RegExp(
  `^(?:[+-]?${DECIMAL_NUMERAL}${EXPONENT}|${HEX_FLOAT}|[+-]?${NON_NUMBER})$`,
  'u',
);

class Scanner {
  constructor(text, delimiter = JAVA_WHITESPACE) {
    this.text = text;
    this.position = 0;
    this.delimiterSticky = new RegExp(delimiter, 'guy');
    this.delimiterSearch = new RegExp(delimiter, 'gu');
  }

  /** Skips at most one delimiter match at the current position. */
  skipDelimiter() {
    this.delimiterSticky.lastIndex = this.position;
    const match = this.delimiterSticky.exec(this.text);
    if (match && match[0].length > 0) {
      this.position += match[0].length;
    }
  }

  tokenEnd() {
    this.delimiterSearch.lastIndex = this.position;
    const match = this.delimiterSearch.exec(this.text);
    return match ? match.index : this.text.length;
  }

  /** Scanner.next() / next(Pattern) */
  next(pattern) {
    this.skipDelimiter();
    if (this.position === this.text.length) {
      throw noSuchElementException();
    }
    const end = this.tokenEnd();
    const token = this.text.substring(this.position, end);
    if (pattern !== undefined && !matchesWholly(pattern, token)) {
      throw inputMismatchException();
    }
    this.position = end;
    return token;
  }

  /** Scanner.hasNext() / hasNext(Pattern) */
  hasNext(pattern) {
    const saved = this.position;
    try {
      this.next(pattern);
      return true;
    } catch (error) {
      if (isJavaThrowable(error, 'java.util.NoSuchElementException')) {
        return false;
      }
      throw error;
    } finally {
      this.position = saved;
    }
  }

  /** Scanner.nextDouble() */
  nextDouble() {
    const saved = this.position;
    const token = this.next(FLOAT_PATTERN);
    try {
      return parseDouble(processFloatToken(token));
    } catch (error) {
      if (isJavaThrowable(error, 'java.lang.NumberFormatException')) {
        this.position = saved;
        throw inputMismatchException(error.javaMessage);
      }
      throw error;
    }
  }

  /** Scanner.hasNextDouble() */
  hasNextDouble() {
    const saved = this.position;
    try {
      this.nextDouble();
      return true;
    } catch (error) {
      if (isJavaThrowable(error, 'java.util.NoSuchElementException')) {
        return false;
      }
      throw error;
    } finally {
      this.position = saved;
    }
  }

  /** Scanner.hasNextLine() */
  hasNextLine() {
    return this.position < this.text.length;
  }

  /** Scanner.nextLine() */
  nextLine() {
    if (this.position >= this.text.length) {
      throw noSuchElementException('No line found');
    }
    let end = this.text.length;
    let terminatorLength = 0;
    for (let index = this.position; index < this.text.length; index++) {
      const terminator = LINE_TERMINATORS.find(
        (candidate) => this.text.startsWith(candidate, index),
      );
      if (terminator) {
        end = index;
        terminatorLength = terminator.length;
        break;
      }
    }
    const line = this.text.substring(this.position, end);
    this.position = end + terminatorLength;
    return line;
  }
}

function matchesWholly(pattern, token) {
  const match = pattern.exec(token);
  return match !== null && match[0].length === token.length;
}

/** Scanner.processFloatToken() for Locale.US. */
function processFloatToken(token) {
  let result = token.split(',').join('');
  let negative = false;
  if (result.startsWith('-')) {
    result = result.substring(1);
    negative = true;
  }
  if (result === '\u221E') {
    result = 'Infinity';
  }
  return negative ? `-${result}` : result;
}

module.exports = { Scanner, JAVA_WHITESPACE, LOG_DELIMITER };
