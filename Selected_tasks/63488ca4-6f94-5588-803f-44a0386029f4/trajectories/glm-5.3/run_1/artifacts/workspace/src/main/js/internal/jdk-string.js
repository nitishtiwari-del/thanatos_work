/**
 * JDK string semantics that the original library depends on: `String.trim()`,
 * `String.toLowerCase()`, and the `$`/line-terminator behaviour of
 * `String.replaceFirst`, `String.replaceAll` and `java.util.regex.Pattern`.
 */

/**
 * `java.lang.String.trim()`: removes leading and trailing code units that are
 * less than or equal to U+0020. This is *not* Unicode whitespace.
 * @param {string} s
 * @returns {string}
 */
export function trim(s) {
  let start = 0;
  let end = s.length;
  while (start < end && s.charCodeAt(start) <= 0x20) start++;
  while (end > start && s.charCodeAt(end - 1) <= 0x20) end--;
  return s.substring(start, end);
}

/**
 * `String.substring(beginIndex, endIndex)`, which throws the JDK's
 * `StringIndexOutOfBoundsException` when the bounds do not hold, with its
 * message: `begin <b>, end <e>, length <n>`.
 *
 * @param {string} s
 * @param {number} beginIndex
 * @param {number} endIndex
 * @returns {string}
 */
export function substring(s, beginIndex, endIndex) {
  if (beginIndex < 0 || endIndex > s.length || beginIndex > endIndex) {
    const error = new Error(
      "begin " + beginIndex + ", end " + endIndex + ", length " + s.length
    );
    error.name = "StringIndexOutOfBoundsException";
    error.message = "begin " + beginIndex + ", end " + endIndex + ", length " + s.length;
    throw error;
  }
  return s.substring(beginIndex, endIndex);
}

/**
 * `java.lang.String.toLowerCase()` for the root locale: the Unicode simple case
 * mapping of each code point, with U+0130 expanding to U+0069 U+0307.
 * @param {string} s
 * @returns {string}
 */
export function toLowerCase(s) {
  let out = "";
  let i = 0;
  const n = s.length;
  while (i < n) {
    const codePoint = s.codePointAt(i);
    const size = codePoint > 0xffff ? 2 : 1;
    out += String.fromCodePoint(codePoint).toLowerCase();
    i += size;
  }
  return out;
}

/**
 * The line terminators recognised by `java.util.regex.Pattern`: `\n`, `\r`,
 * `\r\n`, U+0085, U+2028 and U+2029.
 *
 * `matches()`/`lookingAt()` treat `$` (without MULTILINE) as matching at the
 * end of the input, or just before one of these when it is the *final*
 * character(s) of the input.
 */
const LINE_TERMINATOR_LENGTH = (s, i) => {
  const c = s.charCodeAt(i);
  if (c === 0x0d) return s.charCodeAt(i + 1) === 0x0a ? 2 : 1;
  if (c === 0x0a || c === 0x85 || c === 0x2028 || c === 0x2029) return 1;
  return 0;
};

/** Is the character at `i` the start of a regex line terminator? */
export function isLineTerminatorAt(s, i) {
  return LINE_TERMINATOR_LENGTH(s, i) > 0;
}

/**
 * Does `$` match at position `i` in a non-MULTILINE regex over `s`
 * (i.e. `i` is the end of input, or it precedes a *final* line terminator)?
 * @param {string} s
 * @param {number} i
 * @returns {boolean}
 */
export function dollarMatchesAt(s, i) {
  if (i === s.length) return true;
  const len = LINE_TERMINATOR_LENGTH(s, i);
  if (len === 0) return false;
  return i + len === s.length;
}
