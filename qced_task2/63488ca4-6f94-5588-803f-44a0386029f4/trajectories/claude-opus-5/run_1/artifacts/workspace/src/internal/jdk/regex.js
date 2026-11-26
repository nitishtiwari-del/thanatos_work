/**
 * Java regular expression character classes, as JavaScript regex source.
 *
 * Java's `java.util.regex` classes differ from JavaScript's: `\s` is ASCII only,
 * and `.` also excludes U+0085, U+2028 and U+2029. The `u` flag is never used so
 * that both engines work on UTF-16 code units.
 */

/** Java's `\s`. */
export const JAVA_SPACE = "[ \\t\\n\\x0B\\f\\r]";

/** Java's `\w` (ASCII, same as JavaScript's `\w` without the `u` flag). */
export const JAVA_WORD = "\\w";

/** Java's `.`: any code unit but a line terminator. */
export const JAVA_DOT = "[^\\n\\r\\u0085\\u2028\\u2029]";

/**
 * Java's `Matcher.matches()`: the pattern must match the whole input. Patterns
 * built here end with `$`, which under `matches()` can only succeed at the end of
 * the input, so a JavaScript full match is equivalent.
 */
export function matches(pattern, text) {
  const match = pattern.exec(text);
  return match !== null && match[0].length === text.length;
}
