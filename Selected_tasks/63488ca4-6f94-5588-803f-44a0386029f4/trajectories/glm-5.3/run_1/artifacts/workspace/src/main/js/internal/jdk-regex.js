/**
 * The two `java.util.regex.Pattern`s that the original parser uses, with the
 * JDK's character classes (`\s` and `\w` are ASCII-only in Java, since the
 * patterns are compiled without the UNICODE_CHARACTER_CLASS flag), and the
 * JDK's `$` behaviour (it also matches just before a *final* line terminator).
 *
 *   WHITE_SPACE_REGEX   = "^\s*$"
 *   DOTENV_ENTRY_REGEX  = "^\s*([\w.\-]+)\s*(=)\s*('[^']*'|\"[^\"]*\"|[^#]*)?\s*(#.*)?$"
 *
 * Both are matched with `Matcher.matches()`, i.e. against the entire input.
 */

import { dollarMatchesAt } from "./jdk-string.js";

/** Java's `\s` (ASCII only): space, \t, \n, \x0B, \f, \r. */
const IS_JAVA_S = (c) => c === 0x20 || (c >= 0x09 && c <= 0x0d);

/** Java's `\w` (ASCII only): [A-Za-z_0-9]. */
const IS_JAVA_W = (c) =>
  (c >= 0x41 && c <= 0x5a) ||
  (c >= 0x61 && c <= 0x7a) ||
  (c >= 0x30 && c <= 0x39) ||
  c === 0x5f;

/** A key character: `[\w.\-]`. */
const IS_KEY_CHAR = (c) => IS_JAVA_W(c) || c === 0x2e || c === 0x2d;

/** Java's `.`: any character except a line terminator. */
const IS_JAVA_DOT = (c) =>
  !(c === 0x0a || c === 0x0d || c === 0x85 || c === 0x2028 || c === 0x2029);

/**
 * `^\s*$` matched with `Matcher.matches()`: the whole string must consist of
 * Java-`\s` characters (the anchors add nothing a whole-input match doesn't
 * already require).
 * @param {string} s
 * @returns {boolean}
 */
export function isWhiteSpacePattern(s) {
  const n = s.length;
  let i = 0;
  while (i < n && IS_JAVA_S(s.charCodeAt(i))) i++;
  return i === n;
}

/**
 * Does `\s*(#.*)?$` match at `pos` in `s`, the tail of DOTENV_ENTRY_REGEX?
 *
 * The greedy `\s*` takes as much whitespace as it can, then the optional
 * comment group tries to match: `#` followed by `.*`, which stops at the first
 * line terminator; `$` must then match at the end of the input or just before
 * the final line terminator. If that fails, the comment group matches nothing
 * and `$` has to match right after the whitespace. Giving whitespace back to
 * the value group cannot help: the comment group would then start at
 * whitespace and `$` would match in the middle of the input.
 *
 * @param {string} s
 * @param {number} pos
 * @returns {boolean}
 */
function matchesTail(s, pos) {
  const n = s.length;
  let q = pos;
  while (q < n && IS_JAVA_S(s.charCodeAt(q))) q++;
  if (q < n && s[q] === "#") {
    let r = q + 1;
    while (r < n && IS_JAVA_DOT(s.charCodeAt(r))) r++;
    if (r === n || dollarMatchesAt(s, r)) return true;
  }
  return q === n || dollarMatchesAt(s, q);
}

/**
 * Matches DOTENV_ENTRY_REGEX against the whole of `s`, the way
 * `Matcher.matches()` does, and returns what `group(1)` and `group(3)` would
 * contain, or `null` when the string does not match.
 *
 * The value group is `('[^']*'|"[^"]*"|[^#]*)?`, tried in that order at the
 * position after the separator and its whitespace: a quoted alternative ends
 * at the first closing quote of its kind, and only when the rest of the
 * pattern cannot follow does the engine fall through to `[^#]*`, which ends at
 * the first `#` or at the end of the input. The group can always match, so it
 * always participates (possibly with an empty match).
 *
 * @param {string} s
 * @returns {{ key: string, value: string } | null}
 */
export function matchDotenvEntry(s) {
  const n = s.length;

  // ^\s*
  let p = 0;
  while (p < n && IS_JAVA_S(s.charCodeAt(p))) p++;

  // ([\w.\-]+)
  const keyStart = p;
  while (p < n && IS_KEY_CHAR(s.charCodeAt(p))) p++;
  if (p === keyStart) return null;
  const key = s.substring(keyStart, p);

  // \s*(=)
  while (p < n && IS_JAVA_S(s.charCodeAt(p))) p++;
  if (p >= n || s[p] !== "=") return null;
  p++; // consume '='

  // \s* before the value group
  while (p < n && IS_JAVA_S(s.charCodeAt(p))) p++;

  // ('[^']*'|"[^"]*"|[^#]*)?
  if (p < n && (s[p] === "'" || s[p] === '"')) {
    const quote = s[p];
    let q = p + 1;
    while (q < n && s[q] !== quote) q++;
    if (q < n && matchesTail(s, q + 1)) {
      return { key, value: s.substring(p, q + 1) };
    }
  }
  const valueStart = p;
  while (p < n && s[p] !== "#") p++;
  if (matchesTail(s, p)) {
    return { key, value: s.substring(valueStart, p) };
  }
  return null;
}
