"use strict";

/**
 * A translation layer that makes JavaScript regular expressions behave like
 * Python's `re` module for the patterns bump-my-version uses.
 */

/** Raised for the errors Python's `re` module raises. */
class RegexError extends Error {
  /** @param {string} message The error message. */
  constructor(message) {
    super(message);
    this.name = "re.error";
  }
}

const { pyRepr } = require("./repr");

const SPECIAL_CHARS = new Set("()[]{}?*+-|^$\\.&~# \t\n\r\v\f".split(""));

/**
 * Python's `re.escape`.
 *
 * @param {string} pattern The text to escape.
 * @returns {string} The escaped text.
 */
function escape(pattern) {
  let output = "";
  for (const char of pattern) {
    output += SPECIAL_CHARS.has(char) ? "\\" + char : char;
  }
  return output;
}

/**
 * Remove whitespace and comments from a verbose (`re.X`) pattern.
 *
 * @param {string} pattern The verbose pattern.
 * @returns {string} The pattern without insignificant whitespace.
 */
function stripVerbose(pattern) {
  let output = "";
  let inClass = false;
  let index = 0;
  while (index < pattern.length) {
    const char = pattern[index];
    if (char === "\\") {
      output += pattern.slice(index, index + 2);
      index += 2;
      continue;
    }
    if (inClass) {
      if (char === "]") inClass = false;
      output += char;
      index += 1;
      continue;
    }
    if (char === "[") {
      inClass = true;
      output += char;
      index += 1;
      continue;
    }
    if (char === "#") {
      while (index < pattern.length && pattern[index] !== "\n") index += 1;
      continue;
    }
    if (/\s/.test(char)) {
      index += 1;
      continue;
    }
    output += char;
    index += 1;
  }
  return output;
}

/**
 * Translate a Python pattern into JavaScript regular expression source.
 *
 * @param {string} pattern The Python pattern.
 * @param {{verbose?: boolean}} [options] Translation options.
 * @returns {{source: string, inlineFlags: string}} The translated source and
 *   any inline flags found at the start of the pattern.
 */
function translate(pattern, options = {}) {
  let source = pattern;
  let inlineFlags = "";
  const inlineMatch = /^\(\?([aiLmsux]+)\)/.exec(source);
  if (inlineMatch) {
    inlineFlags = inlineMatch[1];
    source = source.slice(inlineMatch[0].length);
  }
  const verbose = options.verbose || inlineFlags.includes("x");
  if (verbose) source = stripVerbose(source);
  let output = "";
  let index = 0;
  let inClass = false;
  while (index < source.length) {
    const char = source[index];
    if (char === "\\") {
      const next = source[index + 1];
      if (next === "Z") {
        output += "$";
        index += 2;
        continue;
      }
      if (next === "A") {
        output += "^";
        index += 2;
        continue;
      }
      output += char + (next === undefined ? "" : next);
      index += next === undefined ? 1 : 2;
      continue;
    }
    if (inClass) {
      if (char === "]") inClass = false;
      output += char;
      index += 1;
      continue;
    }
    if (char === "[") {
      inClass = true;
      output += char;
      index += 1;
      if (source[index] === "^") {
        output += "^";
        index += 1;
      }
      if (source[index] === "]") {
        output += "\\]";
        index += 1;
      }
      continue;
    }
    if (char === "(" && source.startsWith("(?P<", index)) {
      output += "(?<";
      index += 4;
      continue;
    }
    if (char === "(" && source.startsWith("(?P=", index)) {
      const end = source.indexOf(")", index);
      output += `\\k<${source.slice(index + 4, end)}>`;
      index = end + 1;
      continue;
    }
    if (char === "(" && source.startsWith("(?#", index)) {
      const end = source.indexOf(")", index);
      index = end + 1;
      continue;
    }
    output += char;
    index += 1;
  }
  return { source: output, inlineFlags };
}

/** A compiled pattern, mirroring Python's `re.Pattern`. */
class Pattern {
  /**
   * @param {string} pattern The Python pattern source.
   * @param {string} [flags] Python flag letters: `m`, `s`, `i`, `x`.
   */
  constructor(pattern, flags = "") {
    this.pattern = pattern;
    this.flags = flags;
    const { source, inlineFlags } = translate(pattern, { verbose: flags.includes("x") });
    let jsFlags = "";
    const combined = flags + inlineFlags;
    if (combined.includes("i")) jsFlags += "i";
    if (combined.includes("m")) jsFlags += "m";
    if (combined.includes("s")) jsFlags += "s";
    this.source = source;
    try {
      this.regex = new RegExp(source, jsFlags + "dg");
    } catch (error) {
      throw new RegexError(pythonizeRegexError(error, pattern));
    }
    this.groupNames = [];
    const nameMatcher = /\(\?<([A-Za-z_$][\w$]*)>/g;
    let match;
    while ((match = nameMatcher.exec(source)) !== null) this.groupNames.push(match[1]);
  }

  /** @returns {string} Python's `repr()` of the compiled pattern. */
  __repr__() {
    const names = { i: "re.IGNORECASE", m: "re.MULTILINE", s: "re.DOTALL", x: "re.VERBOSE" };
    const order = ["i", "m", "s", "x"];
    const active = order.filter((flag) => this.flags.includes(flag)).map((flag) => names[flag]);
    const flagsText = active.length ? `, ${active.join("|")}` : "";
    return `re.compile(${pyRepr(this.pattern).slice(0, 200)}${flagsText})`;
  }

  /** @returns {string} Python's `str()` of the compiled pattern. */
  __str__() {
    return this.__repr__();
  }

  /**
   * Search for the pattern anywhere in the string.
   *
   * @param {string} text The text to search.
   * @param {number} [position] The index to start at.
   * @returns {object|null} The match object or `null`.
   */
  search(text, position = 0) {
    this.regex.lastIndex = position;
    const match = this.regex.exec(text);
    return match ? new Match(match, this) : null;
  }

  /**
   * Match the pattern at the start of the string.
   *
   * @param {string} text The text to match.
   * @returns {object|null} The match object or `null`.
   */
  match(text) {
    const result = this.search(text, 0);
    return result && result.start === 0 ? result : null;
  }

  /**
   * Match the pattern against the whole string.
   *
   * @param {string} text The text to match.
   * @returns {object|null} The match object or `null`.
   */
  fullmatch(text) {
    if (this._fullRegex === undefined) {
      const flags = this.regex.flags.replace(/[gdy]/g, "");
      this._fullRegex = new RegExp(`^(?:${this.source})$`, `${flags}d`);
    }
    const match = this._fullRegex.exec(text);
    return match ? new Match(match, this) : null;
  }

  /**
   * Iterate all non-overlapping matches.
   *
   * @param {string} text The text to search.
   * @returns {object[]} The match objects.
   */
  finditer(text) {
    const matches = [];
    this.regex.lastIndex = 0;
    let match;
    let lastIndex = -1;
    while ((match = this.regex.exec(text)) !== null) {
      matches.push(new Match(match, this));
      if (match.index === this.regex.lastIndex) this.regex.lastIndex += 1;
      if (this.regex.lastIndex === lastIndex) break;
      lastIndex = this.regex.lastIndex;
    }
    return matches;
  }

  /**
   * Replace matches using a Python replacement template.
   *
   * @param {string} replacement The replacement template.
   * @param {string} text The text to process.
   * @param {number} [count] Maximum number of replacements, 0 for all.
   * @returns {string} The result.
   */
  sub(replacement, text, count = 0) {
    const matches = this.finditer(text);
    let output = "";
    let position = 0;
    let replaced = 0;
    for (const match of matches) {
      if (count && replaced >= count) break;
      output += text.slice(position, match.start);
      output += expandTemplate(replacement, match);
      position = match.end;
      replaced += 1;
    }
    output += text.slice(position);
    return output;
  }

  /**
   * Split the text by the occurrences of the pattern.
   *
   * @param {string} text The text to split.
   * @returns {string[]} The parts, including captured groups.
   */
  split(text) {
    const result = [];
    let position = 0;
    for (const match of this.finditer(text)) {
      result.push(text.slice(position, match.start));
      for (let i = 1; i < match.groups.length; i++) result.push(match.groups[i]);
      position = match.end;
    }
    result.push(text.slice(position));
    return result;
  }
}

/** A match object, mirroring Python's `re.Match`. */
class Match {
  /**
   * @param {RegExpExecArray} match The JavaScript match.
   * @param {Pattern} pattern The pattern that produced it.
   */
  constructor(match, pattern) {
    this.raw = match;
    this.pattern = pattern;
    this.start = match.index;
    this.end = match.index + match[0].length;
    this.string = match.input;
    this.groups = Array.from(match);
    this.named = match.groups ? { ...match.groups } : {};
    this.indices = match.indices || null;
  }

  /**
   * Get a group by index or name.
   *
   * @param {number|string} [key] The group index or name.
   * @returns {string|null} The group value.
   */
  group(key = 0) {
    if (typeof key === "number") {
      const value = this.groups[key];
      return value === undefined ? null : value;
    }
    const value = this.named[key];
    return value === undefined ? null : value;
  }

  /**
   * The named groups as a mapping.
   *
   * @param {*} [defaultValue] Value for groups that did not participate.
   * @returns {object} The mapping of group names to values.
   */
  groupdict(defaultValue = null) {
    const result = {};
    for (const name of this.pattern.groupNames) {
      const value = this.named[name];
      result[name] = value === undefined ? defaultValue : value;
    }
    return result;
  }

  /**
   * The start and end offsets of a group.
   *
   * @param {number|string} [key] The group index or name.
   * @returns {[number, number]} The offsets, `[-1, -1]` when unmatched.
   */
  span(key = 0) {
    if (key === 0) return [this.start, this.end];
    if (this.indices) {
      const entry = typeof key === "number" ? this.indices[key] : (this.indices.groups || {})[key];
      if (entry) return [entry[0], entry[1]];
    }
    return [-1, -1];
  }
}

/**
 * Expand a Python `re.sub` replacement template for a match.
 *
 * @param {string} template The replacement template.
 * @param {Match} match The match.
 * @returns {string} The expanded replacement.
 */
function expandTemplate(template, match) {
  let output = "";
  let index = 0;
  while (index < template.length) {
    const char = template[index];
    if (char !== "\\") {
      output += char;
      index += 1;
      continue;
    }
    const next = template[index + 1];
    if (next === undefined) throw new RegexError("bad escape (end of pattern)");
    if (next === "g") {
      if (template[index + 2] !== "<") throw new RegexError("missing <");
      const end = template.indexOf(">", index + 3);
      if (end === -1) throw new RegexError("missing >, unterminated name");
      const name = template.slice(index + 3, end);
      const value = /^\d+$/.test(name) ? match.group(parseInt(name, 10)) : match.group(name);
      output += value === null || value === undefined ? "" : value;
      index = end + 1;
      continue;
    }
    if (/\d/.test(next)) {
      let digits = "";
      let cursor = index + 1;
      while (cursor < template.length && /\d/.test(template[cursor]) && digits.length < 2) {
        digits += template[cursor];
        cursor += 1;
      }
      const groupIndex = parseInt(digits, 10);
      if (groupIndex >= match.groups.length) {
        throw new RegexError(`invalid group reference ${groupIndex} at position ${index + 1}`);
      }
      const value = match.group(groupIndex);
      output += value === null || value === undefined ? "" : value;
      index = cursor;
      continue;
    }
    const simple = { n: "\n", t: "\t", r: "\r", f: "\f", v: "\v", a: "\x07", b: "\b", "\\": "\\" };
    if (Object.prototype.hasOwnProperty.call(simple, next)) {
      output += simple[next];
      index += 2;
      continue;
    }
    if (/[A-Za-z]/.test(next)) throw new RegexError(`bad escape \\${next}`);
    output += "\\" + next;
    index += 2;
  }
  return output;
}

/**
 * Convert a JavaScript regular expression error into a Python-style message.
 *
 * @param {Error} error The JavaScript error.
 * @param {string} pattern The original pattern.
 * @returns {string} A Python-like error message.
 */
function pythonizeRegexError(error, pattern) {
  const diagnosis = diagnosePattern(pattern);
  if (diagnosis) return diagnosis;
  const message = error.message || String(error);
  return message.replace(/^Invalid regular expression: [^:]*: /, "");
}

/**
 * Scan a pattern for the syntax errors Python reports, with their positions.
 *
 * @param {string} pattern The pattern source.
 * @returns {string|null} The Python error message, or `null`.
 */
function diagnosePattern(pattern) {
  const stack = [];
  let index = 0;
  let inClass = false;
  let classStart = -1;
  let previousAtom = false;
  while (index < pattern.length) {
    const char = pattern[index];
    if (char === "\\") {
      if (index + 1 >= pattern.length) return `bad escape (end of pattern) at position ${index}`;
      index += 2;
      previousAtom = true;
      continue;
    }
    if (inClass) {
      if (char === "]") inClass = false;
      index += 1;
      continue;
    }
    if (char === "[") {
      inClass = true;
      classStart = index;
      index += 1;
      if (pattern[index] === "^") index += 1;
      if (pattern[index] === "]") index += 1;
      previousAtom = true;
      continue;
    }
    if (char === "(") {
      stack.push(index);
      index += 1;
      previousAtom = false;
      if (pattern[index] === "?") {
        const rest = pattern.slice(index);
        const named = /^\?P?<[^>]*>/.exec(rest);
        const extension = /^\?(P=[^)]*\)|#[^)]*\)|:|=|!|>|<=|<!|[aiLmsux]*[:)])/.exec(rest);
        if (named) {
          index += named[0].length;
        } else if (extension) {
          index += extension[0].length;
          if (extension[0].endsWith(")")) stack.pop();
        } else {
          index += 1;
        }
      }
      continue;
    }
    if (char === ")") {
      if (!stack.length) return `unbalanced parenthesis at position ${index}`;
      stack.pop();
      index += 1;
      previousAtom = true;
      continue;
    }
    if (char === "*" || char === "+" || char === "?") {
      if (!previousAtom) return `nothing to repeat at position ${index}`;
      index += 1;
      previousAtom = false;
      continue;
    }
    if (char === "|") {
      index += 1;
      previousAtom = false;
      continue;
    }
    index += 1;
    previousAtom = true;
  }
  if (inClass) return `unterminated character set at position ${classStart}`;
  if (stack.length) return `missing ), unterminated subpattern at position ${stack[0]}`;
  return null;
}

/**
 * Compile a Python pattern.
 *
 * @param {string} pattern The pattern source.
 * @param {string} [flags] Python flag letters.
 * @returns {Pattern} The compiled pattern.
 */
function compile(pattern, flags = "") {
  return new Pattern(pattern, flags);
}

module.exports = { compile, escape, translate, Pattern, Match, RegexError, expandTemplate };
