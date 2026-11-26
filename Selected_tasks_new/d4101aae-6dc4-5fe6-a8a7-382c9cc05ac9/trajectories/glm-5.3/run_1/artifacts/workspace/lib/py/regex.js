/**
 * A port of the parts of Python's `re` module that bump-my-version relies on:
 * pattern compilation with Python's syntax and error messages, searching,
 * iteration, and substitution with Python's replacement-template syntax.
 *
 * Patterns are parsed the way `sre_parse` does (raising the same errors) and
 * translated to JavaScript regular expressions, which share the backtracking
 * semantics. Group numbers are remapped so that capture groups inserted for
 * the translation do not disturb Python's numbering.
 */

const MAXREPEAT = 4294967295;

const RE_FLAG_IGNORECASE = 1 << 0;
const RE_FLAG_LOCALE = 1 << 1;
const RE_FLAG_MULTILINE = 1 << 2;
const RE_FLAG_DOTALL = 1 << 3;
const RE_FLAG_VERBOSE = 1 << 4;
const RE_FLAG_DEBUG = 1 << 5;
const RE_FLAG_UNICODE = 1 << 6;
const RE_FLAG_ASCII = 1 << 7;
const RE_FLAG_TEMPLATE = 1 << 8;

/** Flag to ignore case. */
const I = RE_FLAG_IGNORECASE;
/** Flag for multiline `^` and `$`. */
const M = RE_FLAG_MULTILINE;
/** Flag to make `.` match newline. */
const S = RE_FLAG_DOTALL;
/** Flag for verbose patterns. */
const X = RE_FLAG_VERBOSE;
/** Flag for ASCII-only classes. */
const A = RE_FLAG_ASCII;

const SPECIAL_CHARS = new Set(".\\[{()*+?^$|".split(""));
const REPEAT_CHARS = new Set("*+?{".split(""));
const DIGITS = new Set("0123456789".split(""));
const OCTDIGITS = new Set("01234567".split(""));
const HEXDIGITS = new Set("0123456789abcdefABCDEF".split(""));
const ASCIILETTERS = new Set("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ".split(""));
const WHITESPACE = new Set(" \t\n\r\v\f".split(""));

/** Simple escapes and the characters they stand for. */
const ESCAPES = {
  a: "\x07",
  b: "\b",
  f: "\f",
  n: "\n",
  r: "\r",
  t: "\t",
  v: "\v",
  "\\": "\\",
};

/** Characters that `re.escape` escapes. */
const ESCAPE_SPECIAL = new Set("()[]{}?*+-|^$\\.&~# \t\n\r\v\f".split(""));

/**
 * An error compiling or using a pattern, mirroring `re.error`.
 *
 * The message is formatted the way `re.error.__init__` does: with the
 * position, and with the line and column when the pattern has newlines.
 */
class PyReError extends Error {
  /**
   * @param {string} msg The message.
   * @param {string|null} [pattern] The pattern that failed.
   * @param {number} [pos] The position in the pattern, or -1 when unknown.
   */
  constructor(msg, pattern = null, pos = -1) {
    let text = msg;
    if (pattern !== null && pos !== -1) {
      text = `${msg} at position ${pos}`;
      const newline = countOccurrences(pattern, "\n", 0, pos) + 1;
      const lastNewline = pos > 0 ? pattern.lastIndexOf("\n", pos - 1) : -1;
      const column = pos - lastNewline;
      if (pattern.includes("\n")) {
        text = `${text} (line ${newline}, column ${column})`;
      }
    }
    super(text);
    this.name = "error";
    this.msg = msg;
    this.pattern = pattern;
    this.pos = pattern !== null && pos !== -1 ? pos : null;
    this.lineno = null;
    this.colno = null;
  }
}

/**
 * Count the occurrences of a character in a slice, like `str.count`.
 *
 * @param {string} string The string.
 * @param {string} char The character.
 * @param {number} start The start of the slice.
 * @param {number} end The end of the slice.
 * @returns {number} The count.
 */
function countOccurrences(string, char, start, end) {
  let count = 0;
  for (let i = start; i < end && i < string.length; i += 1) {
    if (string[i] === char) count += 1;
  }
  return count;
}

/**
 * The tokenizer used by the parser, mirroring `sre_parse.Tokenizer`.
 *
 * The next token is a single character, except after a backslash, where it is
 * the backslash and the following character together.
 */
class Tokenizer {
  /**
   * @param {string} string The text to tokenize.
   */
  constructor(string) {
    this.string = string;
    this.index = 0;
    this.next = null;
    this.advance();
  }

  /**
   * Advance to the next token, raising for a trailing backslash.
   */
  advance() {
    const index = this.index;
    if (index >= this.string.length) {
      this.next = null;
      return;
    }
    let char = this.string[index];
    if (char === "\\") {
      if (index + 1 >= this.string.length) {
        throw new PyReError("bad escape (end of pattern)", this.string, this.string.length - 1);
      }
      char += this.string[index + 1];
      this.index = index + 2;
    } else {
      this.index = index + 1;
    }
    this.next = char;
  }

  /**
   * Consume the next token if it is exactly the given text.
   *
   * @param {string} character The text.
   * @returns {boolean} Whether it matched.
   */
  match(character) {
    if (character === this.next) {
      this.advance();
      return true;
    }
    return false;
  }

  /**
   * Consume and return the next token.
   *
   * @returns {string|null} The token.
   */
  get() {
    const value = this.next;
    this.advance();
    return value;
  }

  /**
   * Consume up to `count` single characters of the given set.
   *
   * @param {number} count The maximum number of characters.
   * @param {Set<string>} charset The allowed characters.
   * @returns {string} The consumed characters.
   */
  getwhile(count, charset) {
    let result = "";
    for (let i = 0; i < count; i += 1) {
      if (this.next === null || this.next.length !== 1 || !charset.has(this.next)) break;
      result += this.next;
      this.advance();
    }
    return result;
  }

  /**
   * Consume characters until `terminator`, mirroring `getuntil`.
   *
   * @param {string} terminator The terminator character.
   * @param {string} [what] The name of the thing being read.
   * @returns {string} The consumed characters.
   */
  getuntil(terminator, what = "pattern") {
    let result = "";
    while (true) {
      const c = this.next;
      this.advance();
      if (c === null) {
        if (!result) {
          this.error(`missing ${what}`);
        }
        this.error(`missing ${terminator}, unterminated name`, result.length);
      }
      if (c === terminator) {
        if (!result) {
          this.error(`missing ${what}`, 1);
        }
        return result;
      }
      result += c;
    }
  }

  /**
   * Raise an error at an offset back from the current position, like
   * `sre_parse.Tokenizer.error`.
   *
   * @param {string} msg The message.
   * @param {number} [offset] The offset back from the current position.
   * @returns {never}
   */
  error(msg, offset = 0) {
    throw new PyReError(msg, this.string, this.tell() - offset);
  }

  /**
   * The position just after everything consumed, like `sre_parse.Tokenizer.tell`.
   *
   * @returns {number} The position.
   */
  tell() {
    return this.index - (this.next === null ? 0 : this.next.length);
  }

  /**
   * Move to a position.
   *
   * @param {number} index The position.
   */
  seek(index) {
    this.index = index;
    this.advance();
  }
}

/** AST node operations. */
const LITERAL = "LITERAL";
const ANY = "ANY";
const IN = "IN";
const RANGE = "RANGE";
const CATEGORY = "CATEGORY";
const AT = "AT";
const BRANCH = "BRANCH";
const SUBPATTERN = "SUBPATTERN";
const GROUPREF = "GROUPREF";
const MAX_REPEAT = "MAX_REPEAT";
const MIN_REPEAT = "MIN_REPEAT";
const POSSESSIVE_REPEAT = "POSSESSIVE_REPEAT";
const ATOMIC_GROUP = "ATOMIC_GROUP";
const GROUPREF_EXISTS = "GROUPREF_EXISTS";
const ASSERT = "ASSERT";
const ASSERT_NOT = "ASSERT_NOT";

/** Nodes that may be repeated. */
const REPEATCODES = new Set([MAX_REPEAT, MIN_REPEAT, POSSESSIVE_REPEAT]);
/** Nodes with unit width. */
const UNITCODES = new Set([ANY, RANGE, IN, LITERAL]);

/** Category letters inside classes. */
const CATEGORY_LETTERS = new Set(["d", "D", "s", "S", "w", "W"]);

/**
 * Format a string the way Python's `%r` does.
 *
 * @param {string} value The value.
 * @returns {string} The repr.
 */
function pyReprString(value) {
  const single = value.includes("'") && !value.includes('"');
  const quote = single ? '"' : "'";
  let body = "";
  for (const ch of value) {
    if (ch === "\\") body += "\\\\";
    else if (ch === quote) body += `\\${quote}`;
    else if (ch === "\n") body += "\\n";
    else if (ch === "\r") body += "\\r";
    else if (ch === "\t") body += "\\t";
    else body += ch;
  }
  return `${quote}${body}${quote}`;
}

/**
 * Check a group name like `sre_parse.Tokenizer.checkgroupname`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {string} name The name.
 * @param {number} offset The offset to add to the name length for the error position.
 */
function checkGroupName(source, name, offset) {
  if (!/^[\p{L}_][\p{L}\p{Nd}_]*$/u.test(name)) {
    source.error(`bad character in group name ${pyReprString(name)}`, name.length + offset);
  }
}

/**
 * The parse state, mirroring `sre_parse.State`.
 */
class ParseState {
  constructor() {
    this.flags = 0;
    /** @type {Map<string, number>} */
    this.groupdict = new Map();
    this.groupwidths = [null];
    this.grouprefpos = {};
    this.lookbehindgroups = null;
  }

  /**
   * The number of groups so far (including group 0).
   */
  get groups() {
    return this.groupwidths.length;
  }
}

/**
 * Parse a pattern into nodes, like `sre_parse.parse`.
 *
 * @param {string} pattern The pattern text.
 * @param {number} flags The Python flags.
 * @returns {{nodes: Array, state: ParseState}} The nodes and the state.
 */
function parsePattern(pattern, flags) {
  const source = new Tokenizer(pattern);
  const state = new ParseState();
  state.flags = flags;
  const verbose = (flags & RE_FLAG_VERBOSE) !== 0;
  const nodes = parseSub(source, state, verbose, 0);
  if (source.next !== null) {
    source.error("unbalanced parenthesis");
  }
  for (const [gid, pos] of Object.entries(state.grouprefpos)) {
    if (Number(gid) >= state.groups) {
      throw new PyReError(`invalid group reference ${gid}`, pattern, pos);
    }
  }
  return { nodes, state };
}

/**
 * Parse an alternation, like `_parse_sub`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {ParseState} state The parse state.
 * @param {boolean} verbose Whether verbose mode is on.
 * @param {number} nested The nesting level.
 * @returns {Array} The nodes.
 */
function parseSub(source, state, verbose, nested) {
  const items = [];
  while (true) {
    items.push(parseSeq(source, state, verbose, nested + 1, !nested && items.length === 0));
    if (!source.match("|")) break;
    if (!nested) {
      verbose = (state.flags & RE_FLAG_VERBOSE) !== 0;
    }
  }
  if (items.length === 1) return items[0];
  return [{ op: BRANCH, items }];
}

/**
 * Parse a sequence, like `_parse`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {ParseState} state The parse state.
 * @param {boolean} verbose Whether verbose mode is on.
 * @param {number} nested The nesting level.
 * @param {boolean} first Whether this is at the very start of the pattern.
 * @returns {Array} The nodes.
 */
function parseSeq(source, state, verbose, nested, first) {
  /** @type {Array} */
  const subpattern = [];

  while (true) {
    const this_ = source.next;
    if (this_ === null) break;
    if (this_ === "|" || this_ === ")") break;
    source.get();

    if (verbose) {
      if (WHITESPACE.has(this_)) continue;
      if (this_ === "#") {
        while (true) {
          const c = source.next;
          if (c === null || c === "\n") break;
          source.get();
        }
        continue;
      }
    }

    if (this_[0] === "\\") {
      subpattern.push(parseEscape(source, this_, state));
    } else if (!SPECIAL_CHARS.has(this_)) {
      subpattern.push({ op: LITERAL, ch: this_ });
    } else if (this_ === "[") {
      subpattern.push(parseClass(source));
    } else if (REPEAT_CHARS.has(this_)) {
      applyRepeat(source, subpattern, this_);
    } else if (this_ === ".") {
      subpattern.push({ op: ANY });
    } else if (this_ === "(") {
      const node = parseGroup(source, state, verbose, nested, first, subpattern);
      if (node !== null) subpattern.push(node);
    } else if (this_ === "^") {
      subpattern.push({ op: AT, kind: "^" });
    } else if (this_ === "$") {
      subpattern.push({ op: AT, kind: "$" });
    }
  }

  // Unpack plain non-capturing groups.
  for (let i = subpattern.length - 1; i >= 0; i -= 1) {
    const node = subpattern[i];
    if (node.op === SUBPATTERN && node.group === null && !node.addFlags && !node.delFlags) {
      subpattern.splice(i, 1, ...node.body);
    }
  }
  return subpattern;
}

/**
 * Parse a character class.
 *
 * @param {Tokenizer} source The tokenizer.
 * @returns {object} The class node.
 */
function parseClass(source) {
  const here = source.tell() - 1;
  const items = [];
  const negate = source.match("^");
  while (true) {
    let this_ = source.get();
    if (this_ === null) {
      source.error("unterminated character set", source.tell() - here);
    }
    if (this_ === "]" && items.length) break;
    let code1;
    if (this_[0] === "\\") {
      code1 = parseClassEscape(source, this_);
    } else {
      code1 = { op: LITERAL, ch: this_ };
    }
    if (source.match("-")) {
      const that = source.get();
      if (that === null) {
        source.error("unterminated character set", source.tell() - here);
      }
      if (that === "]") {
        if (code1.op === IN) code1 = code1.items[0];
        items.push(code1);
        items.push({ op: LITERAL, ch: "-" });
        break;
      }
      let code2;
      if (that[0] === "\\") {
        code2 = parseClassEscape(source, that);
      } else {
        code2 = { op: LITERAL, ch: that };
      }
      if (code1.op !== LITERAL || code2.op !== LITERAL) {
        source.error(`bad character range ${this_}-${that}`, this_.length + 1 + that.length);
      }
      if (code2.ch < code1.ch) {
        source.error(`bad character range ${this_}-${that}`, this_.length + 1 + that.length);
      }
      items.push({ op: RANGE, lo: code1.ch, hi: code2.ch });
    } else {
      if (code1.op === IN) code1 = code1.items[0];
      items.push(code1);
    }
  }
  const seen = new Set();
  const uniq = [];
  for (const item of items) {
    const key = `${item.op}:${item.ch ?? ""}${item.lo ?? ""}${item.hi ?? ""}${item.cat ?? ""}`;
    if (seen.has(key)) continue;
    seen.add(key);
    uniq.push(item);
  }
  return { op: IN, items: uniq, negate };
}

/**
 * Apply a repeat to the last item, like the repeat branch of `_parse`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {Array} subpattern The nodes so far.
 * @param {string} this_ The quantifier character.
 */
function applyRepeat(source, subpattern, this_) {
  const here = source.tell();
  let min;
  let max;
  if (this_ === "?") {
    min = 0;
    max = 1;
  } else if (this_ === "*") {
    min = 0;
    max = MAXREPEAT;
  } else if (this_ === "+") {
    min = 1;
    max = MAXREPEAT;
  } else {
    if (source.next === "}") {
      subpattern.push({ op: LITERAL, ch: this_ });
      return;
    }
    min = 0;
    max = MAXREPEAT;
    let lo = "";
    let hi = "";
    while (source.next !== null && DIGITS.has(source.next)) lo += source.get();
    if (source.match(",")) {
      while (source.next !== null && DIGITS.has(source.next)) hi += source.get();
    } else {
      hi = lo;
    }
    if (!source.match("}")) {
      subpattern.push({ op: LITERAL, ch: this_ });
      source.seek(here);
      return;
    }
    if (lo) {
      min = parseInt(lo, 10);
      if (min >= MAXREPEAT) {
        throw new PyReError("the repetition number is too large", source.string, here);
      }
    }
    if (hi) {
      max = parseInt(hi, 10);
      if (max >= MAXREPEAT) {
        throw new PyReError("the repetition number is too large", source.string, here);
      }
      if (max < min) {
        source.error("min repeat greater than max repeat", source.tell() - here);
      }
    }
  }
  let item = subpattern.length ? subpattern[subpattern.length - 1] : null;
  if (item === undefined || item === null || item.op === AT) {
    source.error("nothing to repeat", source.tell() - here + this_.length);
  }
  if (REPEATCODES.has(item.op)) {
    source.error("multiple repeat", source.tell() - here + this_.length);
  }
  let body = [item];
  if (item.op === SUBPATTERN && item.group === null && !item.addFlags && !item.delFlags) {
    body = item.body;
  }
  if (source.match("?")) {
    subpattern[subpattern.length - 1] = { op: MIN_REPEAT, min, max, body };
  } else if (source.match("+")) {
    subpattern[subpattern.length - 1] = { op: POSSESSIVE_REPEAT, min, max, body };
  } else {
    subpattern[subpattern.length - 1] = { op: MAX_REPEAT, min, max, body };
  }
}

/**
 * Parse a group construct, like the `(` branch of `_parse`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {ParseState} state The parse state.
 * @param {boolean} verbose Whether verbose mode is on.
 * @param {number} nested The nesting level.
 * @param {boolean} first Whether this is at the very start of the pattern.
 * @param {Array} subpattern The nodes so far.
 * @returns {object|null} The node, or null for constructs that add none.
 */
function parseGroup(source, state, verbose, nested, first, subpattern) {
  const start = source.tell() - 1;
  let capture = true;
  let atomic = false;
  let name = null;
  let addFlags = 0;
  let delFlags = 0;
  if (source.match("?")) {
    let char = source.get();
    if (char === null) {
      source.error("unexpected end of pattern");
    }
    if (char === "P") {
      let handled = false;
      if (source.match("<")) {
        name = source.getuntil(">", "group name");
        checkGroupName(source, name, 1);
        handled = true;
      } else if (source.match("=")) {
        name = source.getuntil(")", "group name");
        checkGroupName(source, name, 1);
        const gid = state.groupdict.get(name);
        if (gid === undefined) {
          source.error(`unknown group name ${pyReprString(name)}`, name.length + 1);
        }
        if (gid >= state.groupwidths.length || state.groupwidths[gid] === null) {
          source.error("cannot refer to an open group", name.length + 1);
        }
        checkLookbehindGroup(state, gid, source);
        return { op: GROUPREF, num: gid };
      }
      if (!handled) {
        char = source.get();
        if (char === null) {
          source.error("unexpected end of pattern");
        }
        source.error(`unknown extension ?P${char}`, char.length + 2);
      }
    } else if (char === ":") {
      capture = false;
    } else if (char === "#") {
      while (true) {
        if (source.next === null) {
          source.error("missing ), unterminated comment", source.tell() - start);
        }
        if (source.get() === ")") break;
      }
      return null;
    } else if (char === "=" || char === "!") {
      const p = parseSub(source, state, verbose, nested + 1);
      if (!source.match(")")) {
        source.error("missing ), unterminated subpattern", source.tell() - start);
      }
      return { op: char === "=" ? ASSERT : ASSERT_NOT, dir: 1, body: p };
    } else if (char === "<") {
      char = source.get();
      if (char === null) {
        source.error("unexpected end of pattern");
      }
      if (char !== "=" && char !== "!") {
        source.error(`unknown extension ?<${char}`, char.length + 2);
      }
      const lookbehindgroups = state.lookbehindgroups;
      if (lookbehindgroups === null) state.lookbehindgroups = state.groupwidths.length;
      const p = parseSub(source, state, verbose, nested + 1);
      if (lookbehindgroups === null) state.lookbehindgroups = null;
      if (!source.match(")")) {
        source.error("missing ), unterminated subpattern", source.tell() - start);
      }
      return { op: char === "=" ? ASSERT : ASSERT_NOT, dir: -1, body: p };
    } else if (char === "(") {
      const condname = source.getuntil(")", "group name");
      let condgroup;
      if (!/^[0-9]+$/.test(condname)) {
        checkGroupName(source, condname, 1);
        condgroup = state.groupdict.get(condname);
        if (condgroup === undefined) {
          source.error(`unknown group name ${pyReprString(condname)}`, condname.length + 1);
        }
      } else {
        condgroup = parseInt(condname, 10);
        if (!condgroup) {
          source.error("bad group number", condname.length + 1);
        }
        if (condgroup >= state.groupwidths.length) {
          source.error(`invalid group reference ${condgroup}`, condname.length + 1);
        }
        if (!(condgroup in state.grouprefpos)) {
          state.grouprefpos[condgroup] = source.tell() - condname.length - 1;
        }
      }
      checkLookbehindGroup(state, condgroup, source);
      const itemYes = parseSeq(source, state, verbose, nested + 1, false);
      let itemNo = null;
      if (source.match("|")) {
        itemNo = parseSeq(source, state, verbose, nested + 1, false);
        if (source.next === "|") {
          source.error("conditional backref with more than two branches");
        }
      }
      if (!source.match(")")) {
        source.error("missing ), unterminated subpattern", source.tell() - start);
      }
      return { op: GROUPREF_EXISTS, condgroup, yes: itemYes, no: itemNo };
    } else if (char === ">") {
      capture = false;
      atomic = true;
    } else if ("iLmsuxa-".includes(char)) {
      const flags = parseInlineFlags(source, state, char);
      if (flags === null) {
        if (!first || subpattern.length) {
          source.error("global flags not at the start of the expression", source.tell() - start);
        }
        return null;
      }
      [addFlags, delFlags] = flags;
      capture = false;
    } else {
      source.error(`unknown extension ?${char}`, char.length + 1);
    }
  }

  let group = null;
  if (capture) {
    const gid = state.groupwidths.length;
    if (gid > 100) {
      throw new PyReError("too many groups", source.string, -1);
    }
    state.groupwidths.push(null);
    if (name !== null) {
      const ogid = state.groupdict.get(name);
      if (ogid !== undefined) {
        source.error(
          `redefinition of group name ${pyReprString(name)} as group ${gid}; was group ${ogid}`,
          name.length + 1,
        );
      }
      state.groupdict.set(name, gid);
    }
    group = gid;
  }
  const subVerbose =
    (verbose || (addFlags & RE_FLAG_VERBOSE) !== 0) && (delFlags & RE_FLAG_VERBOSE) === 0;
  const p = parseSub(source, state, subVerbose, nested + 1);
  if (!source.match(")")) {
    source.error("missing ), unterminated subpattern", source.tell() - start);
  }
  if (group !== null) {
    state.groupwidths[group] = getWidth(p);
  }
  if (atomic) {
    return { op: ATOMIC_GROUP, body: p };
  }
  return { op: SUBPATTERN, group, name, addFlags, delFlags, body: p };
}

/**
 * Check a backreference to a group inside a lookbehind.
 *
 * @param {ParseState} state The parse state.
 * @param {number} gid The group number.
 * @param {Tokenizer} source The tokenizer.
 */
function checkLookbehindGroup(state, gid, source) {
  if (state.lookbehindgroups !== null) {
    if (gid >= state.groupwidths.length || state.groupwidths[gid] === null) {
      source.error("cannot refer to an open group");
    }
    if (gid >= state.lookbehindgroups) {
      source.error("cannot refer to group defined in the same lookbehind subpattern");
    }
  }
}

/**
 * Parse inline flags, like `_parse_flags`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {ParseState} state The parse state.
 * @param {string} char The first flag character.
 * @returns {[number, number]|null} The added and removed flags, or null for global flags.
 */
function parseInlineFlags(source, state, char) {
  let addFlags = 0;
  let delFlags = 0;
  if (char !== "-") {
    while (true) {
      if (char === "L") {
        source.error("bad inline flags: cannot use 'L' flag with a str pattern");
      }
      const flag = FLAG_LETTERS[char];
      addFlags |= flag;
      if (flag & (RE_FLAG_ASCII | RE_FLAG_LOCALE | RE_FLAG_UNICODE)) {
        if ((addFlags & (RE_FLAG_ASCII | RE_FLAG_LOCALE | RE_FLAG_UNICODE)) !== flag) {
          source.error("bad inline flags: flags 'a', 'u' and 'L' are incompatible");
        }
      }
      char = source.get();
      if (char === null) {
        source.error("missing -, : or )");
      }
      if (char === ")" || char === "-" || char === ":") break;
      if (!(char in FLAG_LETTERS)) {
        if (/[a-zA-Z]/.test(char)) source.error("unknown flag", 1);
        else source.error("missing -, : or )");
      }
    }
  }
  if (char === ")") {
    state.flags |= addFlags;
    return null;
  }
  if (addFlags & RE_FLAG_DEBUG) {
    source.error("bad inline flags: cannot turn on global flag", 1);
  }
  if (char === "-") {
    char = source.get();
    if (char === null) {
      source.error("missing flag");
    }
    if (!(char in FLAG_LETTERS)) {
      if (/[a-zA-Z]/.test(char)) source.error("unknown flag", 1);
      else source.error("missing flag");
    }
    while (true) {
      const flag = FLAG_LETTERS[char];
      if (flag & (RE_FLAG_ASCII | RE_FLAG_LOCALE | RE_FLAG_UNICODE)) {
        source.error("bad inline flags: cannot turn off flags 'a', 'u' and 'L'");
      }
      delFlags |= flag;
      char = source.get();
      if (char === null) {
        source.error("missing :");
      }
      if (char === ":") break;
      if (!(char in FLAG_LETTERS)) {
        if (/[a-zA-Z]/.test(char)) source.error("unknown flag", 1);
        else source.error("missing :");
      }
    }
  }
  if (delFlags & RE_FLAG_DEBUG) {
    source.error("bad inline flags: cannot turn off global flag", 1);
  }
  if (addFlags & delFlags) {
    source.error("bad inline flags: flag turned on and off", 1);
  }
  return [addFlags, delFlags];
}

/** Inline flag letters and their values. */
const FLAG_LETTERS = {
  i: RE_FLAG_IGNORECASE,
  L: RE_FLAG_LOCALE,
  m: RE_FLAG_MULTILINE,
  s: RE_FLAG_DOTALL,
  x: RE_FLAG_VERBOSE,
  a: RE_FLAG_ASCII,
  t: RE_FLAG_TEMPLATE,
  u: RE_FLAG_UNICODE,
};

/**
 * Parse an escape outside a character class, like `_escape`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {string} escape The escape so far (the backslash).
 * @param {ParseState} state The parse state.
 * @returns {object} The node.
 */
function parseEscape(source, escape, state) {
  const c = escape[1] ?? "";
  if (c === "A") return { op: AT, kind: "A" };
  if (c === "b") return { op: AT, kind: "b" };
  if (c === "B") return { op: AT, kind: "B" };
  if (c === "Z") return { op: AT, kind: "Z" };
  if (CATEGORY_LETTERS.has(c)) {
    return { op: IN, items: [{ op: CATEGORY, cat: c }], negate: false };
  }
  if (ESCAPES[c] !== undefined) {
    return { op: LITERAL, ch: ESCAPES[c] };
  }
  if (c === "x" || c === "u" || c === "U") {
    const count = c === "x" ? 2 : c === "u" ? 4 : 8;
    const hex = source.getwhile(count, HEXDIGITS);
    if (hex.length !== count) {
      source.error(`incomplete escape \\${c}${hex}`, 2 + hex.length);
    }
    const code = parseInt(hex, 16);
    if (code > 0x10ffff) {
      throw new PyReError(`\\${c}${hex} out of range`, source.string, -1);
    }
    return { op: LITERAL, ch: String.fromCodePoint(code) };
  }
  if (c === "N") {
    if (!source.match("{")) {
      source.error("missing {");
    }
    const charname = source.getuntil("}", "character name");
    source.error(`undefined character name ${pyReprString(charname)}`, charname.length + 4);
  }
  if (c === "0") {
    const oct = c + source.getwhile(2, OCTDIGITS);
    return { op: LITERAL, ch: String.fromCharCode(parseInt(oct, 8)) };
  }
  if (DIGITS.has(c)) {
    let escapeText = escape;
    if (source.next !== null && source.next.length === 1 && DIGITS.has(source.next)) {
      escapeText += source.get();
      if (
        OCTDIGITS.has(escapeText[1]) &&
        escapeText[2] !== undefined &&
        OCTDIGITS.has(escapeText[2]) &&
        source.next !== null &&
        OCTDIGITS.has(source.next)
      ) {
        escapeText += source.get();
        const value = parseInt(escapeText.slice(1), 8);
        if (value > 0o377) {
          source.error(
            `octal escape value ${escapeText} outside of range 0-0o377`,
            escapeText.length,
          );
        }
        return { op: LITERAL, ch: String.fromCharCode(value) };
      }
    }
    const group = parseInt(escapeText.slice(1), 10);
    if (group < state.groupwidths.length) {
      if (state.groupwidths[group] === null) {
        source.error("cannot refer to an open group", escapeText.length);
      }
      checkLookbehindGroup(state, group, source);
      return { op: GROUPREF, num: group };
    }
    source.error(`invalid group reference ${group}`, escapeText.length - 1);
  }
  if (ASCIILETTERS.has(c)) {
    source.error(`bad escape \\${c}`, 2);
  }
  return { op: LITERAL, ch: c };
}

/**
 * Parse an escape inside a character class, like `_class_escape`.
 *
 * @param {Tokenizer} source The tokenizer.
 * @param {string} escape The escape so far (the backslash).
 * @returns {object} The node.
 */
function parseClassEscape(source, escape) {
  const c = escape[1] ?? "";
  if (ESCAPES[c] !== undefined) {
    return { op: LITERAL, ch: ESCAPES[c] };
  }
  if (CATEGORY_LETTERS.has(c)) {
    return { op: IN, items: [{ op: CATEGORY, cat: c }], negate: false };
  }
  if (c === "x" || c === "u" || c === "U") {
    const count = c === "x" ? 2 : c === "u" ? 4 : 8;
    const hex = source.getwhile(count, HEXDIGITS);
    if (hex.length !== count) {
      source.error(`incomplete escape \\${c}${hex}`, 2 + hex.length);
    }
    const code = parseInt(hex, 16);
    if (code > 0x10ffff) {
      throw new PyReError(`\\${c}${hex} out of range`, source.string, -1);
    }
    return { op: LITERAL, ch: String.fromCodePoint(code) };
  }
  if (c === "N") {
    if (!source.match("{")) {
      source.error("missing {");
    }
    const charname = source.getuntil("}", "character name");
    source.error(`undefined character name ${pyReprString(charname)}`, charname.length + 4);
  }
  if (OCTDIGITS.has(c)) {
    const oct = c + source.getwhile(2, OCTDIGITS);
    return { op: LITERAL, ch: String.fromCharCode(parseInt(oct, 8)) };
  }
  if (DIGITS.has(c)) {
    source.error(`bad escape \\${c}`, 2);
  }
  if (ASCIILETTERS.has(c)) {
    source.error(`bad escape \\${c}`, 2);
  }
  return { op: LITERAL, ch: c };
}

/**
 * The width of a node list, like `SubPattern.getwidth`.
 *
 * @param {Array} nodes The nodes.
 * @returns {[number, number]} The (minimum, maximum) width.
 */
function getWidth(nodes) {
  let lo = 0;
  let hi = 0;
  for (const node of nodes) {
    if (node.op === BRANCH) {
      let i = Infinity;
      let j = 0;
      for (const item of node.items) {
        const [l, h] = getWidth(item);
        i = Math.min(i, l);
        j = Math.max(j, h);
      }
      lo += i;
      hi += j;
    } else if (node.op === ATOMIC_GROUP || node.op === SUBPATTERN) {
      const [l, h] = getWidth(node.body);
      lo += l;
      hi += h;
    } else if (node.op === MAX_REPEAT || node.op === MIN_REPEAT || node.op === POSSESSIVE_REPEAT) {
      const [l, h] = getWidth(node.body);
      lo += l * node.min;
      hi += node.max === MAXREPEAT && h ? Infinity : hi + h * node.max;
    } else if (UNITCODES.has(node.op)) {
      lo += 1;
      hi += 1;
    }
  }
  return [lo, hi];
}

  /**
   * Translate AST nodes into a JavaScript regular expression.
   *
   * Capture groups keep Python's numbering through `groupMap`; groups added by
   * the translation are named and never exposed.
   */
  class Emitter {
    /**
     * @param {ParseState} state The parse state.
     * @param {number} flags The Python flags.
     */
    constructor(state, flags) {
      this.state = state;
      this.flags = flags;
      this.parts = [];
      /** @type {Map<number, number>} */
      this.groupMap = new Map();
      /** @type {Map<number, string>} */
      this.groupNames = new Map();
      this.ascii = (flags & RE_FLAG_ASCII) !== 0;
      this.dotall = (flags & RE_FLAG_DOTALL) !== 0;
      this.multiline = (flags & RE_FLAG_MULTILINE) !== 0;
      this.jsFlags = "u";
      if ((flags & RE_FLAG_IGNORECASE) !== 0) this.jsFlags += "i";
      if (this.multiline) this.jsFlags += "m";
    }

    /**
     * Emit a list of nodes.
     *
     * @param {Array} nodes The nodes.
     */
    emit(nodes) {
      for (const node of nodes) this.emitNode(node);
    }

    /**
     * Escape a literal character for outside a class.
     *
     * @param {string} ch The character.
     * @returns {string} The escaped character.
     */
    literal(ch) {
      if ("^$.*+?()[]{}|\\".includes(ch)) return `\\${ch}`;
      if (ch === "\n") return "\\n";
      if (ch === "\r") return "\\r";
      if (ch === "\t") return "\\t";
      if (ch === "\v") return "\\v";
      if (ch === "\f") return "\\f";
      return ch;
    }

    /**
     * Escape a literal character for inside a class.
     *
     * @param {string} ch The character.
     * @returns {string} The escaped character.
     */
    classLiteral(ch) {
      if ("]\\^-[[".includes(ch)) return `\\${ch}`;
      if (ch === "\n") return "\\n";
      if (ch === "\r") return "\\r";
      if (ch === "\t") return "\\t";
      if (ch === "\v") return "\\v";
      if (ch === "\f") return "\\f";
      return ch;
    }

    /**
     * Emit the text for a category inside or outside a class.
     *
     * @param {string} cat The category letter.
     * @param {boolean} inClass Whether we are inside a class.
     * @returns {string} The text.
     */
    categoryText(cat, inClass) {
      if (this.ascii) {
        const map = {
          d: "0-9",
          D: "^0-9",
          s: " \\t\\n\\r\\f\\v",
          S: "^ \\t\\n\\r\\f\\v",
          w: "0-9A-Za-z_",
          W: "^0-9A-Za-z_",
        };
        const body = map[cat];
        if (inClass) return body;
        return cat === cat.toUpperCase() ? `[^${body}]` : `[${body}]`;
      }
      if (inClass && cat === cat.toLowerCase()) {
        return cat;
      }
      const map = {
        d: "\\p{Nd}",
        D: "\\P{Nd}",
        s: "\\s",
        S: "\\S",
        w: "[\\p{L}\\p{M}\\p{Nd}\\p{Pc}]",
        W: "[^\\p{L}\\p{M}\\p{Nd}\\p{Pc}]",
      };
      return map[cat];
    }

    /**
     * Emit one node.
     *
     * @param {object} node The node.
     */
    emitNode(node) {
      switch (node.op) {
        case LITERAL:
          this.parts.push(this.literal(node.ch));
          break;
        case ANY:
          this.parts.push(this.dotall ? "[\\s\\S]" : "[^\\n]");
          break;
        case IN: {
          if (!node.negate && node.items.length === 1 && node.items[0].op === CATEGORY) {
            this.parts.push(this.categoryText(node.items[0].cat, false));
            break;
          }
          let body = "";
          for (const item of node.items) {
            if (item.op === LITERAL) body += this.classLiteral(item.ch);
            else if (item.op === RANGE) {
              body += `${this.classLiteral(item.lo)}-${this.classLiteral(item.hi)}`;
            } else if (item.op === CATEGORY) {
              body += this.categoryText(item.cat, true);
            }
          }
          this.parts.push(`[${node.negate ? "^" : ""}${body}]`);
          break;
        }
        case AT:
          this.parts.push(this.anchorText(node.kind));
          break;
        case SUBPATTERN: {
          const jsGroup = this.groupMap.size + 1;
          this.groupMap.set(node.group, jsGroup);
          if (node.name !== null) {
            this.groupNames.set(node.group, node.name);
            this.parts.push(`(?<${node.name}>`);
          } else {
            this.parts.push("(");
          }
          const savedDotall = this.dotall;
          const savedMultiline = this.multiline;
          if (node.addFlags) {
            if (node.addFlags & RE_FLAG_DOTALL) this.dotall = true;
            if (node.addFlags & RE_FLAG_MULTILINE) this.multiline = true;
          }
          if (node.delFlags) {
            if (node.delFlags & RE_FLAG_DOTALL) this.dotall = false;
            if (node.delFlags & RE_FLAG_MULTILINE) this.multiline = false;
          }
          this.emit(node.body);
          this.dotall = savedDotall;
          this.multiline = savedMultiline;
          this.parts.push(")");
          break;
        }
        case GROUPREF: {
          const name = this.groupNames.get(node.num);
          if (name !== undefined) {
            this.parts.push(`\\k<${name}>`);
          } else {
            this.parts.push(`\\${this.groupMap.get(node.num)}`);
          }
          break;
        }
        case MAX_REPEAT:
        case MIN_REPEAT:
        case POSSESSIVE_REPEAT: {
          let inner = this.emitIsolated(node.body);
          if (node.body.length !== 1 || node.body[0].op === MAX_REPEAT || node.body[0].op === MIN_REPEAT || node.body[0].op === POSSESSIVE_REPEAT) {
            inner = `(?:${inner})`;
          }
          this.parts.push(inner);
          this.parts.push(this.quantifier(node.min, node.max));
          if (node.op === MIN_REPEAT) this.parts.push("?");
          break;
        }
        case BRANCH: {
          const branches = node.items.map((item) => this.emitIsolated(item));
          this.parts.push(`(?:${branches.join("|")})`);
          break;
        }
        case ASSERT:
          if (node.dir === -1) {
            this.parts.push("(?<=");
          } else {
            this.parts.push("(?=");
          }
          this.emit(node.body);
          this.parts.push(")");
          break;
        case ASSERT_NOT:
          if (node.dir === -1) {
            this.parts.push("(?<!");
          } else {
            this.parts.push("(?!");
          }
          this.emit(node.body);
          this.parts.push(")");
          break;
        case ATOMIC_GROUP: {
          // JavaScript has no atomic groups; the greedy approximation is used.
          const inner = this.emitIsolated(node.body);
          this.parts.push(inner);
          break;
        }
        case GROUPREF_EXISTS:
          throw new PyReError("conditional groups are not supported", "", -1);
        default:
          throw new Error(`unsupported node: ${node.op}`);
      }
    }

    /**
     * Emit nodes and return the text.
     *
     * @param {Array} nodes The nodes.
     * @returns {string} The emitted text.
     */
    emitIsolated(nodes) {
      const savedParts = this.parts;
      this.parts = [];
      this.emit(nodes);
      const text = this.parts.join("");
      this.parts = savedParts;
      return text;
    }

    /**
     * The quantifier text for a repeat.
     *
     * @param {number} min The minimum.
     * @param {number} max The maximum.
     * @returns {string} The quantifier.
     */
    quantifier(min, max) {
      if (min === 0 && max === MAXREPEAT) return "*";
      if (min === 1 && max === MAXREPEAT) return "+";
      if (min === 0 && max === 1) return "?";
      if (min === max) return `{${min}}`;
      if (max === MAXREPEAT) return `{${min},}`;
      return `{${min},${max}}`;
    }

    /**
     * Emit the text for an anchor.
     *
     * @param {string} kind The anchor kind.
     * @returns {string} The text.
     */
    anchorText(kind) {
      switch (kind) {
        case "^":
          return this.multiline ? "^" : "(?<![\\s\\S])";
        case "$":
          return this.multiline ? "$" : "(?=(?:\\n|$))";
        case "A":
          return "(?<![\\s\\S])";
        case "Z":
          return "(?![\\s\\S])";
        case "b":
        case "B": {
          const w = this.ascii ? "[0-9A-Za-z_]" : "[\\p{L}\\p{M}\\p{Nd}\\p{Pc}]";
          if (kind === "b") {
            return `(?:(?<!${w})(?=${w})|(?<=${w})(?!${w}))`;
          }
          return `(?:(?<=${w})(?=${w})|(?<!${w})(?!${w}))`;
        }
        default:
          throw new Error(`unknown anchor: ${kind}`);
      }
    }

    /**
     * Finish emitting and build the regular expression.
     *
     * @param {Array} nodes The top-level nodes.
     * @returns {RegExp} The regular expression.
     */
    build(nodes) {
      this.parts = [];
      this.emit(nodes);
      return new RegExp(this.parts.join(""), this.jsFlags);
    }
  }

  /**
   * A regular expression match, mirroring `re.Match`.
   */
  class PyMatch {
    /**
     * @param {RegExpMatchArray} match The JavaScript match.
     * @param {string} string The subject.
     * @param {PyPattern} pattern The pattern.
     */
    constructor(match, string, pattern) {
      this.match = match;
      this.string = string;
      this.pattern = pattern;
    }

    /**
     * The start of the match, or of a group.
     *
     * @param {number|string} [group] The group.
     * @returns {number} The start index.
     */
    start(group = 0) {
      if (group === 0) return this.match.index;
      const value = this.group(group);
      if (value === null) return -1;
      const idx = this.string.indexOf(value, this.match.index);
      return idx;
    }

    /**
     * The end of the match, or of a group.
     *
     * @param {number|string} [group] The group.
     * @returns {number} The end index.
     */
    end(group = 0) {
      if (group === 0) return this.match.index + this.match[0].length;
      const value = this.group(group);
      if (value === null) return -1;
      const start = this.start(group);
      return start === -1 ? -1 : start + value.length;
    }

    /**
     * The span of the match, or of a group.
     *
     * @param {number|string} [group] The group.
     * @returns {[number, number]} The span.
     */
    span(group = 0) {
      return [this.start(group), this.end(group)];
    }

    /**
     * The index of a group in the JavaScript match array.
     *
     * @param {number|string} group The group.
     * @returns {number|null} The index.
     */
    groupIndex(group) {
      if (typeof group === "number") {
        return this.pattern.emitter.groupMap.get(group) ?? null;
      }
      const number = this.pattern.groupIndex.get(group);
      if (number === undefined) return null;
      return this.pattern.emitter.groupMap.get(number) ?? null;
    }

    /**
     * The text of a group, or null when it did not participate.
     *
     * @param {number|string} [group] The group.
     * @returns {string|null} The group text.
     */
    group(group = 0) {
      if (group === 0) return this.match[0];
      const idx = this.groupIndex(group);
      if (idx === null) return null;
      const value = this.match[idx];
      return value === undefined ? null : value;
    }

    /**
     * The named groups of the match.
     *
     * @param {string} [defaultValue] The value for groups that did not participate.
     * @returns {object} The mapping of names to values.
     */
    groupdict(defaultValue = null) {
      const result = {};
      for (const [name, number] of this.pattern.groupIndex) {
        const idx = this.pattern.emitter.groupMap.get(number);
        const value = idx === undefined ? undefined : this.match[idx];
        result[name] = value === undefined ? defaultValue : value;
      }
      return result;
    }

    /**
     * Whether a group participated in the match.
     *
     * @param {number|string} group The group.
     * @returns {boolean} Whether it matched.
     */
    hasGroup(group) {
      const idx = this.groupIndex(group);
      if (idx === null) return false;
      return this.match[idx] !== undefined;
    }
  }

  /**
   * A compiled pattern, mirroring `re.Pattern`.
   */
  class PyPattern {
    /**
     * @param {string} pattern The Python pattern text.
     * @param {number} flags The Python flags.
     */
    constructor(pattern, flags) {
      this.pattern = pattern;
      this.pythonFlags = flags;
      const { nodes, state } = parsePattern(pattern, flags);
      // Global inline flags picked up while parsing apply to the whole pattern.
      const effective = flags | state.flags;
      this.flags =
        (effective & RE_FLAG_ASCII) !== 0
          ? (effective | RE_FLAG_UNICODE) & ~RE_FLAG_UNICODE
          : effective | RE_FLAG_UNICODE;
      this.state = state;
      this.emitter = new Emitter(state, this.flags);
      this.regexp = this.emitter.build(nodes);
      /** @type {Map<string, number>} */
      this.groupIndex = new Map();
      for (const [name, number] of state.groupdict) {
        this.groupIndex.set(name, number);
      }
      this.groups = state.groupwidths.length - 1;
      checkLookbehinds(nodes);
    }

    /**
     * The number of a named group.
     *
     * @param {string} name The name.
     * @returns {number} The number.
     */
    nameToNumber(name) {
      const number = this.groupIndex.get(name);
      if (number === undefined) {
        throw new PyReError(`unknown group name '${name}'`, this.pattern, -1);
      }
      return number;
    }

    /**
     * Search for the first match at or after `pos`.
     *
     * @param {string} string The subject.
     * @param {number} [pos] The position to search from.
     * @returns {PyMatch|null} The match.
     */
    search(string, pos = 0) {
      const re = this.makeGlobal();
      re.lastIndex = pos;
      const match = re.exec(string);
      if (match === null) return null;
      return new PyMatch(match, string, this);
    }

    /**
     * Match the string at the start, like `Pattern.match`.
     *
     * @param {string} string The subject.
     * @param {number} [pos] The position to match at.
     * @returns {PyMatch|null} The match.
     */
    match(string, pos = 0) {
      const re = this.makeGlobal();
      re.lastIndex = pos;
      const found = re.exec(string);
      if (found === null || found.index !== pos) return null;
      return new PyMatch(found, string, this);
    }

    /**
     * Match the whole string, like `Pattern.fullmatch`.
     *
     * @param {string} string The subject.
     * @param {number} [pos] The position to match at.
     * @returns {PyMatch|null} The match.
     */
    fullmatch(string, pos = 0) {
      // Python's fullmatch requires the whole remaining string to match, so the
      // pattern is anchored at both ends; a plain search finds only a prefix.
      const re = new RegExp(`^(?:${this.regexp.source})$`, this.regexp.flags.replace("g", ""));
      const found = re.exec(string.slice(pos));
      if (found === null) return null;
      found.index = pos;
      return new PyMatch(found, string, this);
    }

    /**
     * Make a fresh global regular expression for scanning.
     *
     * @returns {RegExp} The regular expression.
     */
    makeGlobal() {
      return new RegExp(this.regexp.source, this.regexp.flags.includes("g") ? this.regexp.flags : `${this.regexp.flags}g`);
    }

    /**
     * Iterate over all matches, with Python's empty-match rules.
     *
     * @param {string} string The subject.
     * @returns {IterableIterator<PyMatch>} The matches.
     */
    *finditer(string) {
      const re = this.makeGlobal();
      let pos = 0;
      while (pos <= string.length) {
        re.lastIndex = pos;
        const match = re.exec(string);
        if (match === null) break;
        yield new PyMatch(match, string, this);
        if (match[0] === "") {
          pos = match.index + 1;
        } else {
          pos = match.index + match[0].length;
        }
      }
    }

    /**
     * Substitute a template or function for each match, like `Pattern.sub`.
     *
     * @param {string|function(PyMatch): string} repl The replacement.
     * @param {string} string The subject.
     * @param {number} [count] The maximum number of substitutions.
     * @returns {string} The result.
     */
    sub(repl, string, count = 0) {
      return this.subn(repl, string, count)[0];
    }

    /**
     * Substitute and count, like `Pattern.subn`.
     *
     * @param {string|function(PyMatch): string} repl The replacement.
     * @param {string} string The subject.
     * @param {number} [count] The maximum number of substitutions.
     * @returns {[string, number]} The result and the number of substitutions.
     */
    subn(repl, string, count = 0) {
      const template = typeof repl === "string" ? parseTemplate(repl, this) : null;
      const re = this.makeGlobal();
      let pos = 0;
      let n = 0;
      /** @type {Array<string>} */
      const result = [];
      while (pos <= string.length) {
        if (count && n >= count) break;
        re.lastIndex = pos;
        const match = re.exec(string);
        if (match === null) break;
        const m = new PyMatch(match, string, this);
        result.push(string.slice(pos, match.index));
        if (template !== null) {
          result.push(expandTemplate(template, m));
        } else {
          result.push(repl(m));
        }
        n += 1;
        if (match[0] === "") {
          if (match.index < string.length) {
            result.push(string[match.index]);
          }
          pos = match.index + 1;
        } else {
          pos = match.index + match[0].length;
        }
      }
      if (pos <= string.length) {
        result.push(string.slice(pos));
      }
      return [result.join(""), n];
    }

    /**
     * The pattern's representation, like `re.Pattern.__repr__`.
     *
     * @returns {string} The repr.
     */
    toString() {
      const flagPart = flagText(this.flags & ~RE_FLAG_UNICODE);
      if (flagPart) {
        return `re.compile(${pyReprString(this.pattern)}, ${flagPart})`;
      }
      return `re.compile(${pyReprString(this.pattern)})`;
    }
  }

  /**
   * Check lookbehind bodies have fixed width, like the compiler does.
   *
   * @param {Array} nodes The nodes.
   */
  function checkLookbehinds(nodes) {
    for (const node of nodes) {
      if (node.op === ASSERT || node.op === ASSERT_NOT) {
        if (node.dir < 0) {
          const [lo, hi] = getWidth(node.body);
          if (lo !== hi) {
            throw new PyReError("look-behind requires fixed-width pattern");
          }
        }
        checkLookbehinds(node.body);
      } else if (node.op === SUBPATTERN || node.op === ATOMIC_GROUP) {
        checkLookbehinds(node.body);
      } else if (node.op === MAX_REPEAT || node.op === MIN_REPEAT || node.op === POSSESSIVE_REPEAT) {
        checkLookbehinds(node.body);
      } else if (node.op === BRANCH) {
        for (const item of node.items) checkLookbehinds(item);
      } else if (node.op === GROUPREF_EXISTS) {
        checkLookbehinds(node.yes ?? []);
        checkLookbehinds(node.no ?? []);
      }
    }
  }

  /**
   * The text Python uses for flags in a pattern repr.
   *
   * @param {number} flags The flags.
   * @returns {string} The text.
   */
  function flagText(flags) {
    const names = [
      [RE_FLAG_TEMPLATE, "re.TEMPLATE"],
      [RE_FLAG_IGNORECASE, "re.IGNORECASE"],
      [RE_FLAG_LOCALE, "re.LOCALE"],
      [RE_FLAG_MULTILINE, "re.MULTILINE"],
      [RE_FLAG_DOTALL, "re.DOTALL"],
      [RE_FLAG_VERBOSE, "re.VERBOSE"],
      [RE_FLAG_DEBUG, "re.DEBUG"],
      [RE_FLAG_ASCII, "re.ASCII"],
    ];
    const parts = [];
    for (const [flag, name] of names) {
      if (flags & flag) parts.push(name);
    }
    return parts.join("|");
  }

  /**
   * Parse a replacement template, like `parse_template`.
   *
   * @param {string} source The template.
   * @param {PyPattern} pattern The compiled pattern.
   * @returns {Array} Literal strings and group numbers.
   */
  function parseTemplate(source, pattern) {
    /** @type {Array} */
    const result = [];
    let literal = "";
    let i = 0;
    const addLiteral = () => {
      if (literal) {
        result.push(literal);
        literal = "";
      }
    };
    while (i < source.length) {
      const ch = source[i];
      if (ch === "\\") {
        const c = source[i + 1];
        if (c === undefined) {
          throw new PyReError("bad escape (end of pattern)", source, i);
        }
        if (c === "g") {
          i += 2;
          if (source[i] !== "<") {
            throw new PyReError("missing <", source, i);
          }
          i += 1;
          const nameStart = i;
          while (i < source.length && source[i] !== ">") i += 1;
          if (i >= source.length) {
            throw new PyReError(`missing >, unterminated name`, source, nameStart);
          }
          const name = source.slice(nameStart, i);
          i += 1;
          let index;
          if (/^[0-9]+$/.test(name)) {
            index = parseInt(name, 10);
          } else {
            if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) {
              throw new PyReError(`bad character in group name ${pyReprString(name)}`, source, nameStart);
            }
            index = pattern.groupIndex.get(name);
            if (index === undefined) {
              throw new PyTemplateIndexError(`unknown group name ${pyReprString(name)}`);
            }
          }
          if (index > pattern.groups) {
            throw new PyReError(`invalid group reference ${index}`, source, nameStart - 2);
          }
          addLiteral();
          result.push(index);
          continue;
        }
        if (c === "0") {
          let octal = "";
          i += 2;
          while (octal.length < 2 && i < source.length && OCTDIGITS.has(source[i])) {
            octal += source[i];
            i += 1;
          }
          literal += String.fromCharCode(parseInt(octal || "0", 8) & 0xff);
          continue;
        }
        if (DIGITS.has(c)) {
          let text = c;
          i += 2;
          let isOctal = false;
          if (i < source.length && DIGITS.has(source[i])) {
            text += source[i];
            i += 1;
            if (
              OCTDIGITS.has(text[0]) &&
              text[1] !== undefined &&
              OCTDIGITS.has(text[1]) &&
              i < source.length &&
              OCTDIGITS.has(source[i])
            ) {
              text += source[i];
              i += 1;
              isOctal = true;
              const value = parseInt(text, 8);
              if (value > 0o377) {
                throw new PyReError(
                  `octal escape value \\${text} outside of range 0-0o377`,
                  source,
                  i - text.length,
                );
              }
              literal += String.fromCharCode(value);
            }
          }
          if (!isOctal) {
            const index = parseInt(text, 10);
            if (index > pattern.groups) {
              throw new PyReError(`invalid group reference ${index}`, source, i - text.length - 1);
            }
            addLiteral();
            result.push(index);
          }
          continue;
        }
        if (ESCAPES[c] !== undefined) {
          literal += ESCAPES[c];
          i += 2;
          continue;
        }
        if (ASCIILETTERS.has(c)) {
          throw new PyReError(`bad escape \\${c}`, source, i);
        }
        literal += c;
        i += 2;
        continue;
      }
      literal += ch;
      i += 1;
    }
    addLiteral();
    return result;
  }

  /**
   * An index error raised while expanding a template.
   */
  class PyTemplateIndexError extends Error {
    /**
     * @param {string} msg The message.
     */
    constructor(msg) {
      super(msg);
      this.name = "IndexError";
    }
  }

  /**
   * Expand a parsed template for a match.
   *
   * @param {Array} template The parsed template.
   * @param {PyMatch} match The match.
   * @returns {string} The expanded text.
   */
  function expandTemplate(template, match) {
    let result = "";
    for (const part of template) {
      if (typeof part === "string") {
        result += part;
      } else {
        const value = match.group(part);
        result += value === null ? "" : value;
      }
    }
    return result;
  }

  /**
   * Compile a pattern, like `re.compile`.
   *
   * @param {string} pattern The pattern.
   * @param {number} [flags] The flags.
   * @returns {PyPattern} The compiled pattern.
   */
  function compile(pattern, flags = 0) {
    return new PyPattern(pattern, flags);
  }

  /**
   * Escape a literal string for use in a pattern, like `re.escape`.
   *
   * @param {string} pattern The string.
   * @returns {string} The escaped pattern.
   */
  function escape(pattern) {
    let out = "";
    for (const ch of pattern) {
      if (ESCAPE_SPECIAL.has(ch)) {
        out += `\\${ch}`;
      } else {
        out += ch;
      }
    }
    return out;
  }

  /**
   * Search a string with a pattern, like `re.search`.
   *
   * @param {string|PyPattern} pattern The pattern.
   * @param {string} string The subject.
   * @param {number} [flags] The flags.
   * @returns {PyMatch|null} The match.
   */
  function search(pattern, string, flags = 0) {
    const compiled = typeof pattern === "string" ? compile(pattern, flags) : pattern;
    return compiled.search(string);
  }

module.exports = {
  A,
  ASCIILETTERS,
  ASSERT,
  ASSERT_NOT,
  AT,
  ATOMIC_GROUP,
  BRANCH,
  CATEGORY,
  CATEGORY_LETTERS,
  DIGITS,
  Emitter,
  ESCAPES,
  ESCAPE_SPECIAL,
  GROUPREF,
  GROUPREF_EXISTS,
  I,
  IN,
  LITERAL,
  MAXREPEAT,
  MAX_REPEAT,
  MIN_REPEAT,
  M,
  POSSESSIVE_REPEAT,
  PyMatch,
  PyPattern,
  PyReError,
  PyTemplateIndexError,
  RANGE,
  RE_FLAG_ASCII,
  RE_FLAG_DEBUG,
  RE_FLAG_DOTALL,
  RE_FLAG_IGNORECASE,
  RE_FLAG_LOCALE,
  RE_FLAG_MULTILINE,
  RE_FLAG_TEMPLATE,
  RE_FLAG_UNICODE,
  RE_FLAG_VERBOSE,
  S,
  SUBPATTERN,
  Tokenizer,
  X,
  checkGroupName,
  checkLookbehindGroup,
  checkLookbehinds,
  compile,
  escape,
  expandTemplate,
  flagText,
  getWidth,
  parseClass,
  parseClassEscape,
  parseEscape,
  parseGroup,
  parseInlineFlags,
  parsePattern,
  parseSeq,
  parseSub,
  parseTemplate,
  pyReprString,
  search,
};

