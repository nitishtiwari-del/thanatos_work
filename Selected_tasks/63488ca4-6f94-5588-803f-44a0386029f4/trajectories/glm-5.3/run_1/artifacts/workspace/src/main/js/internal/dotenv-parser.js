/**
 * The original's `DotenvParser`, which turns the lines of a .env file into
 * entries, including its `QuotedStringValidator`.
 */

import { DotenvException } from "./dotenv-exceptions.js";
import { isWhiteSpacePattern, matchDotenvEntry } from "./jdk-regex.js";
import { trim, substring } from "./jdk-string.js";

/** The parser's `isQuoted` predicate, applied to the trimmed value. */
function isQuoted(s) {
  return s.length > 1 && s.startsWith('"') && s.endsWith('"');
}

/** `QuotedStringValidator.startsWithQuote` */
function startsWithQuote(s) {
  return s.startsWith('"');
}

/** `QuotedStringValidator.endsWithQuote` */
function endsWithQuote(s) {
  return s.endsWith('"');
}

/** `QuotedStringValidator.isNotQuoted` */
function isNotQuoted(s) {
  return !startsWithQuote(s) && !endsWithQuote(s);
}

/** `QuotedStringValidator.doesNotStartAndEndWithQuote` */
function doesNotStartAndEndWithQuote(s) {
  return s.length === 1 || !(startsWithQuote(s) && endsWithQuote(s));
}

/**
 * `QuotedStringValidator.hasUnescapedQuote`: true when a double-quoted value
 * holds a double quote that is not escaped with a backslash.
 */
function hasUnescapedQuote(s) {
  const content = s.substring(1, s.length - 1);
  for (let i = 0; i < content.length; i++) {
    if (content[i] === '"' && (i === 0 || content[i - 1] !== "\\")) {
      return true;
    }
  }
  return false;
}

/** `QuotedStringValidator.isValid` */
function isValid(input) {
  const s = trim(input);
  if (isNotQuoted(s)) {
    return true;
  }
  if (doesNotStartAndEndWithQuote(s)) {
    return false;
  }
  return !hasUnescapedQuote(s);
}

/**
 * `QuotedStringValidator.stripQuotes`. The original trims the value and then
 * takes the substring of the *untrimmed* length, which is what the JDK's
 * `String.substring(int, int)` does on the trimmed string.
 */
function stripQuotes(input) {
  const tr = trim(input);
  if (!isQuoted(tr)) return tr;
  return substring(tr, 1, input.length - 1);
}

/** The parser's `isComment` predicate. */
function isComment(line) {
  return line.startsWith("#") || line.startsWith("////");
}

/** The parser's `isBlank` predicate: `s == null || s.trim().isEmpty()`. */
function isBlank(line) {
  return line === null || trim(line).length === 0;
}

/** The parser's `isWhiteSpace` predicate: the whole line is Java `\s`. */
function isWhiteSpace(line) {
  return isWhiteSpacePattern(line);
}

/**
 * (Internal) Parses the .env file.
 *
 * @param {string[]} lines the lines of the .env file
 * @param {boolean} throwIfMalformed if true, throws when an entry is malformed
 * @returns {{ key: string, value: string }[]} the entries
 * @throws {DotenvException} if a malformed entry is found and not ignored
 */
export function parse(lines, throwIfMalformed) {
  const entries = [];
  let currentEntry = "";

  for (const line of lines) {
    if (currentEntry === "" && (isWhiteSpace(line) || isComment(line) || isBlank(line))) {
      continue;
    }

    currentEntry += line;

    const entry = matchDotenvEntry(currentEntry);
    if (entry === null) {
      if (throwIfMalformed) {
        throw new DotenvException("Malformed entry " + currentEntry);
      }
      currentEntry = "";
      continue;
    }

    const value = entry.value;
    if (startsWithQuote(value) && !endsWithQuote(value)) {
      // A quoted value continues on the following lines
      currentEntry += "\n";
      continue;
    }
    if (!isValid(entry.value)) {
      if (throwIfMalformed) {
        throw new DotenvException("Malformed entry, unmatched quotes " + line);
      }
      currentEntry = "";
      continue;
    }
    entries.push({ key: entry.key, value: stripQuotes(entry.value) });
    currentEntry = "";
  }

  return entries;
}
