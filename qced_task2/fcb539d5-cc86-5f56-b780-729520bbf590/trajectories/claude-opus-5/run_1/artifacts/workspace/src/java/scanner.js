/**
 * The subset of `java.util.Scanner` that jHiccup's input reader and
 * HdrHistogram's log scanner rely on, including Scanner's token/line caching,
 * the empty tokens a single-character delimiter produces and the
 * `Locale.US` float grammar.
 */

import { InputMismatchException, NoSuchElementException } from './exceptions.js';
import { parseDouble } from './numbers.js';

/** `\p{javaWhitespace}`: Unicode spaces except the non-breaking ones. */
const JAVA_WHITESPACE =
  '[\\t\\n\\u000B\\f\\r\\u001C-\\u001F \\u1680\\u2000-\\u2006\\u2008-\\u200A\\u2028\\u2029\\u205F\\u3000]';
const DEFAULT_DELIMITER = `${JAVA_WHITESPACE}+`;

/** Java's `.`, which excludes the five line terminators. */
const DOT = '[^\\n\\r\\u0085\\u2028\\u2029]';
const LINE_SEPARATOR = '\\r\\n|[\\n\\r\\u2028\\u2029\\u0085]';
const LINE_PATTERN = `${DOT}*(${LINE_SEPARATOR})|${DOT}+$`;

const DIGIT = '(?:[0-9]|\\p{Nd})';
const NON_ZERO_DIGIT = '(?:(?!0)\\p{Nd})';
const EXPONENT = `(?:[eE][+-]?${DIGIT}+)?`;
const GROUPED_NUMERAL = `(?:${NON_ZERO_DIGIT}${DIGIT}?${DIGIT}?(?:,${DIGIT}${DIGIT}${DIGIT})+)`;
const NUMERAL = `(?:${DIGIT}+|${GROUPED_NUMERAL})`;
const DECIMAL_NUMERAL = `(?:${NUMERAL}|${NUMERAL}\\.${DIGIT}*|\\.${DIGIT}+)`;
/** `DecimalFormatSymbols` for `Locale.US` uses U+FFFD for NaN and U+221E for infinity. */
const NON_NUMBER = '(?:NaN|\\uFFFD|Infinity|\\u221e)';
const DECIMAL = `(?:[-+]?${DECIMAL_NUMERAL}${EXPONENT})`;
const HEX_FLOAT = '[-+]?0[xX][0-9a-fA-F]*\\.[0-9a-fA-F]+(?:[pP][-+]?[0-9]+)?';
const FLOAT_PATTERN = `${DECIMAL}|${HEX_FLOAT}|(?:[-+]?${NON_NUMBER})`;

const FIND_ANY_PATTERN = '[\\s\\S]*';

const anchoredCache = new Map();
const findCache = new Map();

function anchored(source) {
  let regex = anchoredCache.get(source);
  if (regex === undefined) {
    regex = new RegExp(`^(?:${source})$`, 'u');
    anchoredCache.set(source, regex);
  }
  return regex;
}

function searcher(source) {
  let regex = findCache.get(source);
  if (regex === undefined) {
    regex = new RegExp(source, 'gu');
    findCache.set(source, regex);
  }
  return regex;
}

class Scanner {
  constructor(text) {
    this.text = text;
    this.position = 0;
    this.delimiter = DEFAULT_DELIMITER;
    this.hasNextPattern = null;
    this.hasNextResult = null;
    this.hasNextPosition = -1;
    this.typeCache = null;
    this.lastMatchStart = -1;
  }

  useDelimiter(source) {
    this.delimiter = source;
    return this;
  }

  #clearCaches() {
    this.hasNextPattern = null;
    this.typeCache = null;
  }

  #cacheResult(pattern, result, end) {
    this.hasNextPattern = pattern;
    this.hasNextResult = result;
    this.hasNextPosition = end;
  }

  #getCachedResult() {
    this.position = this.hasNextPosition;
    this.hasNextPattern = null;
    this.hasNextPosition = -1;
    return this.hasNextResult;
  }

  /**
   * `Scanner.getCompleteTokenInBuffer`: skips one delimiter match, isolates the
   * token up to the next delimiter and requires `pattern` to match it whole.
   * Returns `null` when the token does not match, leaving the position in front
   * of the token exactly as Java does.
   */
  #completeToken(pattern) {
    const delimiter = searcher(this.delimiter);
    delimiter.lastIndex = this.position;
    const leading = delimiter.exec(this.text);
    if (leading !== null && leading.index === this.position) {
      this.position = this.position + leading[0].length;
    }
    if (this.position === this.text.length) return null;
    delimiter.lastIndex = this.position;
    const next = delimiter.exec(this.text);
    const end = next === null ? this.text.length : next.index;
    const token = this.text.substring(this.position, end);
    if (!anchored(pattern).test(token)) return null;
    this.lastMatchStart = this.position;
    this.position = end;
    return token;
  }

  #throwFor() {
    if (this.position === this.text.length) throw new NoSuchElementException();
    throw new InputMismatchException();
  }

  hasNext(pattern = FIND_ANY_PATTERN) {
    this.hasNextPattern = null;
    const saved = this.position;
    const token = this.#completeToken(pattern);
    const found = token !== null;
    if (found) this.#cacheResult(pattern, token, this.position);
    this.position = saved;
    return found;
  }

  next(pattern = FIND_ANY_PATTERN) {
    if (this.hasNextPattern === pattern) return this.#getCachedResult();
    this.#clearCaches();
    const token = this.#completeToken(pattern);
    if (token !== null) return token;
    return this.#throwFor();
  }

  hasNextLine() {
    const saved = this.position;
    const regex = searcher(LINE_PATTERN);
    regex.lastIndex = this.position;
    const match = regex.exec(this.text);
    if (match === null) return false;
    const separator = match[1];
    const line = separator === undefined
      ? match[0]
      : match[0].substring(0, match[0].length - separator.length);
    this.#cacheResult(LINE_PATTERN, line, match.index + match[0].length);
    this.position = saved;
    return true;
  }

  nextLine() {
    if (this.hasNextPattern === LINE_PATTERN) return this.#getCachedResult();
    this.#clearCaches();
    const regex = searcher(LINE_PATTERN);
    regex.lastIndex = this.position;
    const match = regex.exec(this.text);
    if (match === null) throw new NoSuchElementException('No line found');
    this.position = match.index + match[0].length;
    const separator = match[1];
    return separator === undefined
      ? match[0]
      : match[0].substring(0, match[0].length - separator.length);
  }

  /** `Scanner.processFloatToken` for `Locale.US`: drops the grouping separators. */
  static #processFloatToken(token) {
    return token.replaceAll(',', '');
  }

  hasNextDouble() {
    const found = this.hasNext(FLOAT_PATTERN);
    if (!found) return false;
    try {
      this.typeCache = parseDouble(Scanner.#processFloatToken(this.hasNextResult));
      return true;
    } catch {
      return false;
    }
  }

  nextDouble() {
    if (this.typeCache !== null) {
      const value = this.typeCache;
      this.position = this.hasNextPosition;
      this.hasNextPattern = null;
      this.typeCache = null;
      return value;
    }
    this.#clearCaches();
    const token = this.next(FLOAT_PATTERN);
    try {
      return parseDouble(Scanner.#processFloatToken(token));
    } catch (e) {
      this.position = this.lastMatchStart;
      throw new InputMismatchException(e.javaMessage ?? e.message);
    }
  }
}

export { Scanner, DEFAULT_DELIMITER, DOT as JAVA_DOT };
