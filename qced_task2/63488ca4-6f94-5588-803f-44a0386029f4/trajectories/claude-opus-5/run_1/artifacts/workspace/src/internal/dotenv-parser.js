/**
 * (Internal) Parses .env files.
 */

import { DotenvEntry } from "../dotenv-entry.js";
import { DotenvException } from "../dotenv-exception.js";
import { IOException } from "./jdk/exceptions.js";
import { JAVA_DOT, JAVA_SPACE, JAVA_WORD, matches } from "./jdk/regex.js";
import { substring, trim } from "./jdk/strings.js";

const WHITE_SPACE_REGEX = new RegExp(`^${JAVA_SPACE}*$`);

// The follow regex matches key values.
// It supports quoted values surrounded by single or double quotes
// -  Single quotes: ['][^']*[']
//    The above regex snippet matches a value wrapped in single quotes.
//    The regex snippet does not match internal single quotes. This is present to
//    allow the trailing comment to include single quotes
// -  Double quotes: same logic as single quotes
// It ignores trailing comments
// - Trailing comment: \s*(#.*)?$
//   The above snippet ignores spaces, then captures the # and the trailing comment
const DOTENV_ENTRY_REGEX = new RegExp(
  `^${JAVA_SPACE}*([${JAVA_WORD}.\\-]+)${JAVA_SPACE}*(=)${JAVA_SPACE}*` +
    `(['][^']*[']|["][^"]*["]|[^#]*)?${JAVA_SPACE}*(#${JAVA_DOT}*)?$`,
);

const isWhiteSpace = (s) => matches(WHITE_SPACE_REGEX, s);
const isComment = (s) => s.startsWith("#") || s.startsWith("////");
const isQuoted = (s) => s.length > 1 && s.startsWith('"') && s.endsWith('"');
const isBlank = (s) => s === null || trim(s).length === 0;

function matchEntry(text) {
  const match = DOTENV_ENTRY_REGEX.exec(text);
  if (match === null || match[0].length !== text.length) {
    return null;
  }
  // The value group always takes part in a Java match, because its last
  // alternative matches the empty string; JavaScript instead drops a group whose
  // only iteration is empty, so such a group stands for the empty value.
  return new DotenvEntry(match[1], match[3] ?? "");
}

/** Internal: validates quoted strings. */
const startsWithQuote = (s) => s.startsWith('"');
const endsWithQuote = (s) => s.endsWith('"');
const isNotQuoted = (s) => !startsWithQuote(s) && !endsWithQuote(s);
const doesNotStartAndEndWithQuote = (s) =>
  s.length === 1 || !(startsWithQuote(s) && endsWithQuote(s));

function hasUnescapedQuote(s) {
  let found = false;
  // remove start end quote
  const content = substring(s, 1, s.length - 1);
  for (let i = 0; i < content.length; i++) {
    if (content.charAt(i) !== '"') {
      continue;
    }
    // Check if the quote is escaped
    if (i === 0 || content.charAt(i - 1) !== "\\") {
      found = true;
    }
  }
  return found;
}

function isValidQuoting(input) {
  const s = trim(input);
  if (isNotQuoted(s)) {
    return true;
  }
  if (doesNotStartAndEndWithQuote(s)) {
    return false;
  }
  return !hasUnescapedQuote(s);
}

function stripQuotes(input) {
  const tr = trim(input);
  return isQuoted(tr) ? substring(tr, 1, input.length - 1) : tr;
}

export class DotenvParser {
  #reader;
  #throwIfMissing;
  #throwIfMalformed;

  /**
   * Creates a dotenv parser.
   * @param {object} reader the dotenv reader
   * @param {boolean} throwIfMissing if true, throws when the .env file is missing
   * @param {boolean} throwIfMalformed if true, throws when the .env file is malformed
   */
  constructor(reader, throwIfMissing, throwIfMalformed) {
    this.#reader = reader;
    this.#throwIfMissing = throwIfMissing;
    this.#throwIfMalformed = throwIfMalformed;
  }

  /**
   * (Internal) Parses the .env file.
   * @returns {DotenvEntry[]} the entries of the .env file
   * @throws {DotenvException} if an error is encountered during the parse
   */
  parse() {
    const lines = this.#lines();
    const entries = [];

    let currentEntry = "";
    for (const line of lines) {
      if (
        currentEntry === "" &&
        (isWhiteSpace(line) || isComment(line) || isBlank(line))
      ) {
        continue;
      }

      currentEntry += line;

      const entry = matchEntry(currentEntry);
      if (entry === null) {
        if (this.#throwIfMalformed) {
          throw new DotenvException(`Malformed entry ${currentEntry}`);
        }
        currentEntry = "";
        continue;
      }

      let value = entry.getValue();
      if (startsWithQuote(value) && !endsWithQuote(value)) {
        currentEntry += "\n";
        continue;
      }
      if (!isValidQuoting(entry.getValue())) {
        if (this.#throwIfMalformed) {
          throw new DotenvException(`Malformed entry, unmatched quotes ${line}`);
        }
        currentEntry = "";
        continue;
      }
      const key = entry.getKey();
      value = stripQuotes(entry.getValue());
      entries.push(new DotenvEntry(key, value));
      currentEntry = "";
    }

    return entries;
  }

  #lines() {
    try {
      return this.#reader.read();
    } catch (error) {
      if (error instanceof DotenvException) {
        if (this.#throwIfMissing) {
          throw error;
        }
        return [];
      }
      if (error instanceof IOException) {
        throw new DotenvException(error);
      }
      throw error;
    }
  }
}
