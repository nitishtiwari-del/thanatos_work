/**
 * A port of the pattern translation parts of wcmatch's `_wcparse` that
 * bump-my-version exercises: pathname patterns with `GLOBSTAR`, `SPLIT`,
 * `EXTGLOB` and `NODOTDIR` on a Unix-style, case-sensitive file system.
 */

const { compile: reCompile, escape: reEscape } = require("../py/regex.js");

// Flags, mirroring wcmatch's values.
const CASE = 0x0001;
const IGNORECASE = 0x0002;
const RAWCHARS = 0x0004;
const NEGATE = 0x0008;
const MINUSNEGATE = 0x0010;
const PATHNAME = 0x0020;
const DOTMATCH = 0x0040;
const EXTMATCH = 0x0080;
const GLOBSTAR = 0x0100;
const BRACE = 0x0200;
const REALPATH = 0x0400;
const FOLLOW = 0x0800;
const SPLIT = 0x1000;
const MATCHBASE = 0x2000;
const NODIR = 0x4000;
const NEGATEALL = 0x8000;
const FORCEWIN = 0x10000;
const FORCEUNIX = 0x20000;
const GLOBTILDE = 0x40000;
const NOUNIQUE = 0x80000;
const NODOTDIR = 0x100000;
const GLOBSTARLONG = 0x200000;
const NUMRANGE = 0x400000;
const CAPTURE = 0x800000;

// Internal flags.
const TRANSLATE = 0x100000000;
const ANCHOR = 0x200000000;
const EXTMATCHBASE = 0x400000000;
const NOABSOLUTE = 0x800000000;
const NO_GLOBSTAR_CAPTURE = 0x1000000000;

const FLAG_MASK =
  CASE |
  IGNORECASE |
  RAWCHARS |
  NEGATE |
  MINUSNEGATE |
  PATHNAME |
  DOTMATCH |
  EXTMATCH |
  GLOBSTAR |
  GLOBSTARLONG |
  BRACE |
  REALPATH |
  FOLLOW |
  MATCHBASE |
  NODIR |
  NEGATEALL |
  FORCEWIN |
  FORCEUNIX |
  GLOBTILDE |
  SPLIT |
  NOUNIQUE |
  NODOTDIR |
  NUMRANGE |
  CAPTURE |
  TRANSLATE |
  ANCHOR |
  EXTMATCHBASE |
  NOABSOLUTE |
  NO_GLOBSTAR_CAPTURE;

const CASE_FLAGS = IGNORECASE | CASE;

// Magic character sets.
const MAGIC_DEF = ["*", "?", "[", "]", "\\"];
const MAGIC_SPLIT = ["|"];
const MAGIC_NEGATE = ["!"];
const MAGIC_MINUS_NEGATE = ["-"];
const MAGIC_TILDE = ["~"];
const MAGIC_EXTMATCH = ["(", ")"];
const MAGIC_NUMRANGE = ["<", ">"];
const MAGIC_BRACE = ["{", "}"];
const MAGIC_WIN_DRIVE = ["\\"];
const MAGIC_UNIX_DRIVE = [];

const NEGATIVE_SYM = ["!"];
const MINUS_NEGATIVE_SYM = ["-"];
const ROUND_BRACKET = ["("];
const EXT_TYPES = ["*", "?", "+", "@", "!"];
const SET_OPERATORS = ["&", "~", "|"];

const RE_EXT_GROUP = /[@*+?!]\(/;
const RE_POSIX = /\[:(alnum|alpha|ascii|blank|cntrl|digit|graph|lower|print|punct|space|upper|word|xdigit):\]/;
const RE_EMPTY_EXT_SLOTS = /[|]+/;
const RE_ANCHOR = /^\/+/;
const RE_MAGIC_ESCAPE = /([-!~*?()|[\]{}]|(?<!\\)(?:(?:\\{2})*)\\(?!\\))/g;

/** The POSIX character classes, in Unicode. */
const POSIX_PROPERTIES = {
  "^alnum": "\x00-\x2f\x3a-\x40\x5c\x5b-\x60\x7b-\u0010ffff",
  "^alpha": "\x00-\x40\x5b-\x60\x7b-\u0010ffff",
  "^ascii": "\x80-\u0010ffff",
  "^blank": "\x00-\x08\x0a-\x1f\x21-\u0010ffff",
  "^cntrl": "\x20-\x5c\x7e\x80-\u0010ffff",
  "^digit": "\x00-\x2f\x3a-\u0010ffff",
  "^graph": "\x00-\x20\x7f-\u0010ffff",
  "^lower": "\x00-\x60\x7b-\u0010ffff",
  "^print": "\x00-\x1f\x7f-\u0010ffff",
  "^punct": "\x00-\x20\x30-\x39\x41-\x5a\x61-\x7a\x7f-\u0010ffff",
  "^space": "\x00-\x08\x0e-\x1f\x21-\u0010ffff",
  "^upper": "\x00-\x40\x5c\x5b-\u0010ffff",
  "^word": "\x00-\x2f\x3a-\x40\x5c\x5b-\x5e\x60\x7b-\u0010ffff",
  "^xdigit": "\x00-\x2f\x3a-\x40\x47-\x60\x67-\u0010ffff",
  alnum: "\x30-\x39\x41-\x5a\x61-\x7a",
  alpha: "\x41-\x5a\x61-\x7a",
  ascii: "\x00-\x7f",
  blank: "\x09\x20",
  cntrl: "\x00-\x1f\x7f",
  digit: "\x30-\x39",
  graph: "\x21-\x7e",
  lower: "\x61-\x7a",
  print: "\x20-\x7e",
  punct: "\x21-\x2f\x3a-\x40\x5b-\x60\x7b-\x7e",
  space: "\x09-\x0d\x20",
  upper: "\x41-\x5a",
  word: "\x30-\x39\x41-\x5a\x5f\x61-\x7a",
  xdigit: "\x30-\x39\x41-\x46\x61-\x66",
};

/**
 * Retrieve a POSIX character class, like `posix.get_posix_property`.
 *
 * @param {string} value The class name.
 * @returns {string} The regex fragment.
 */
function getPosixProperty(value) {
  const property = POSIX_PROPERTIES[value];
  if (property === undefined) {
    throw new Error(`'${value} is not a valid posix property`);
  }
  return property;
}

/**
 * Check whether the flags request Unix style path logic.
 *
 * The port always runs on a Unix-like platform.
 *
 * @param {number} flags The flags.
 * @returns {boolean} Whether Unix style is used.
 */
function isUnixStyle(flags) {
  return (flags & FORCEWIN) === 0;
}

/**
 * Whether the match is case sensitive, like `is_case_sensitive`.
 *
 * @param {number} flags The flags.
 * @returns {boolean} Whether case matters.
 */
function isCaseSensitive(flags) {
  if ((flags & FORCEWIN) !== 0) return false;
  if ((flags & FORCEUNIX) !== 0) return true;
  return true;
}

/**
 * Parse the flags for case sensitivity, like `get_case`.
 *
 * @param {number} flags The flags.
 * @returns {boolean} Whether case matters.
 */
function getCase(flags) {
  if ((flags & CASE_FLAGS) === 0) return isCaseSensitive(flags);
  if ((flags & CASE) !== 0) return true;
  return false;
}

/**
 * Strip the negation flags, like `no_negate_flags`.
 *
 * @param {number} flags The flags.
 * @returns {number} The flags.
 */
function noNegateFlags(flags) {
  let out = flags;
  if ((out & NEGATE) !== 0) out ^= NEGATE;
  if ((out & NEGATEALL) !== 0) out ^= NEGATEALL;
  return out;
}

/**
 * Whether a pattern is negative, like `is_negative`.
 *
 * @param {string} pattern The pattern.
 * @param {number} flags The flags.
 * @returns {boolean} Whether it is negative.
 */
function isNegative(pattern, flags) {
  if ((flags & MINUSNEGATE) !== 0) {
    return (flags & NEGATE) !== 0 && MINUS_NEGATIVE_SYM.includes(pattern.slice(0, 1));
  } else if ((flags & EXTMATCH) !== 0) {
    return (
      (flags & NEGATE) !== 0 && NEGATIVE_SYM.includes(pattern.slice(0, 1)) && !ROUND_BRACKET.includes(pattern.slice(1, 2))
    );
  }
  return (flags & NEGATE) !== 0 && NEGATIVE_SYM.includes(pattern.slice(0, 1));
}

/**
 * Get the magic character sets for a pattern, like `_get_magic_symbols`.
 *
 * @param {string} pattern The pattern (unused here, kept for parity).
 * @param {boolean} unix Whether Unix style is used.
 * @param {number} flags The flags.
 * @returns {[string[], string[]]} The magic symbols and drive magic symbols.
 */
function getMagicSymbols(pattern, unix, flags) {
  const magicDrive = unix ? [...MAGIC_UNIX_DRIVE] : [...MAGIC_WIN_DRIVE];
  const magic = [...MAGIC_DEF];
  if ((flags & BRACE) !== 0) {
    magic.push(...MAGIC_BRACE);
    magicDrive.push(...MAGIC_BRACE);
  }
  if ((flags & SPLIT) !== 0) {
    magic.push(...MAGIC_SPLIT);
    magicDrive.push(...MAGIC_SPLIT);
  }
  if ((flags & GLOBTILDE) !== 0) {
    magic.push(...MAGIC_TILDE);
  }
  if ((flags & EXTMATCH) !== 0) {
    magic.push(...MAGIC_EXTMATCH);
  }
  if ((flags & NUMRANGE) !== 0) {
    magic.push(...MAGIC_NUMRANGE);
  }
  if ((flags & NEGATE) !== 0) {
    if ((flags & MINUSNEGATE) !== 0) {
      magic.push(...MAGIC_MINUS_NEGATE);
    } else {
      magic.push(...MAGIC_NEGATE);
    }
  }
  return [magic, magicDrive];
}

/**
 * Whether a pattern contains magic, like `is_magic`.
 *
 * @param {string} pattern The pattern.
 * @param {number} flags The flags.
 * @returns {boolean} Whether it is magic.
 */
function isMagic(pattern, flags) {
  let magical = false;
  const unix = isUnixStyle(flags);
  const [magic] = getMagicSymbols(pattern, unix, flags);
  for (const c of magic) {
    if (pattern.includes(c)) {
      magical = true;
      break;
    }
  }
  return magical;
}

/**
 * Escape a pattern, like `_wcparse.escape` for Unix paths.
 *
 * @param {string} pattern The pattern.
 * @returns {string} The escaped pattern.
 */
function escapePattern(pattern) {
  const escaped = pattern.split("\\").join("\\\\");
  return escaped.replace(RE_MAGIC_ESCAPE, "\\$1");
}

/**
 * A character iterator mirroring wcmatch's `util.StringIter`.
 *
 * The index points just after the character most recently returned by `next`.
 */
class StringIter {
  /**
   * @param {string} string The string.
   */
  constructor(string) {
    this.string = string;
    this.index = 0;
  }

  /**
   * The next character, or null at the end.
   *
   * @returns {string|null} The character.
   */
  next() {
    if (this.index >= this.string.length) return null;
    const char = this.string[this.index];
    this.index += 1;
    return char;
  }

  /**
   * Perform an anchored regex match at the current character's position.
   *
   * @param {RegExp} pattern The pattern.
   * @param {boolean} [update] Whether to advance the index on match.
   * @returns {RegExpMatchArray|null} The match.
   */
  match(pattern, update = true) {
    const m = stickyExec(pattern, this.string, this.index - 1);
    if (m !== null && update) {
      this.index = this.index - 1 + m[0].length;
    }
    return m;
  }

  /**
   * Perform an anchored regex match at the index, without consuming a character.
   *
   * @param {RegExp} pattern The pattern.
   * @param {boolean} [update] Whether to advance the index on match.
   * @returns {RegExpMatchArray|null} The match.
   */
  matchNext(pattern, update = true) {
    const m = stickyExec(pattern, this.string, this.index);
    if (m !== null && update) {
      this.index = this.index + m[0].length;
    }
    return m;
  }

  /**
   * Advance the index.
   *
   * @param {number} count The count.
   */
  advance(count) {
    this.index += count;
  }

  /**
   * Rewind the index.
   *
   * @param {number} count The count.
   */
  rewind(count) {
    this.index -= count;
  }
}

/** A marker for a promoted extended group. */
class ExtPromote {
  /**
   * @param {string} value The group type.
   */
  constructor(value) {
    this.value = value;
  }
}

/** A marker for the inverse pattern placeholder. */
class InvPlaceholder {
  /**
   * @param {string} star The star fragment to close with.
   */
  constructor(star) {
    this.star = star;
  }
}

/** A marker for an atomic star. */
class AtomicStar {
  /**
   * @param {string} value The star fragment.
   */
  constructor(value) {
    this.value = value;
  }
}

/** A marker for a top level extended glob group. */
class ExtGroup {
  /**
   * @param {string} value The regex fragment.
   */
  constructor(value) {
    this.value = value;
  }
}

/** The exception raised when a path separator appears in a character group. */
class PathNameException extends Error {}

/** The exception raised at the end of iteration. */
class StopIteration extends Error {}

/** The exception raised when a dot is handled specially. */
class DotException extends Error {}

/**
 * Execute a regex anchored at a position, like Python's `re.match(string, pos)`.
 *
 * @param {RegExp} pattern The pattern.
 * @param {string} string The string.
 * @param {number} pos The position.
 * @returns {RegExpMatchArray|null} The match.
 */
function stickyExec(pattern, string, pos) {
  const sticky = new RegExp(pattern.source, `${pattern.flags.replace(/[gy]/g, "")}y`);
  sticky.lastIndex = pos;
  return sticky.exec(string);
}

/** The extended group reduction map. */
const EXT_REDUCE = {
  "@": { parent: ["@", "?", "*", "+", "!"], empty: [] },
  "?": { parent: ["@", "?", "*", "+", "!"], empty: ["@", "+", "!"] },
  "*": { parent: ["*", "+"], empty: ["+"] },
  "+": { parent: ["*", "+"], empty: [] },
  "!": { parent: [], empty: [] },
};

/** The extended group promotion map. */
const EXT_PROMOTE = {
  "@": { "?": "?", "*": "*", "+": "+", "!": "!" },
  "?": { "@": "?", "*": "*", "+": "*" },
  "*": { "@": "*" },
  "+": { "@": "+", "?": "*", "*": "*" },
  "!": { "@": "!", "!": "@" },
};

/**
 * Split a pattern on `|` respecting extended glob groups, like `WcSplit`.
 */
class WcSplit {
  /**
   * @param {string} pattern The pattern.
   * @param {number} flags The flags.
   */
  constructor(pattern, flags) {
    this.pattern = pattern;
    this.pathname = (flags & PATHNAME) !== 0;
    this.extend = (flags & EXTMATCH) !== 0;
    this.unix = isUnixStyle(flags);
    this.bslashAbort = !this.unix;
    this.badSequence = -1;
  }

  /**
   * Handle a character group.
   *
   * @param {StringIter} i The iterator.
   */
  sequence(i) {
    let c = i.next();
    if (c === "!" || c === "^") c = i.next();
    if (c === "-" || c === "]") c = i.next();
    while (c !== "]" && c !== null) {
      if (c === "\\") {
        this.references(i, true);
      } else if (c === "/") {
        if (this.pathname) throw new StopIteration();
      } else if (c === "[") {
        const m = i.match(RE_POSIX);
        if (m !== null) {
          // Match already advanced the index.
        }
      }
      c = i.next();
    }
    if (c === null) throw new StopIteration();
  }

  /**
   * Handle references.
   *
   * @param {StringIter} i The iterator.
   * @param {boolean} [sequence] Whether inside a character group.
   */
  references(i, sequence = false) {
    const c = i.next();
    if (c === "\\") {
      if (sequence && this.bslashAbort) throw new PathNameException();
    } else if (c === "/") {
      if (sequence && this.pathname) throw new PathNameException();
    }
  }

  /**
   * Parse an extended pattern list, like `parse_extend`.
   *
   * @param {string} c The opening character.
   * @param {StringIter} i The iterator.
   * @returns {boolean} Whether the list was parsed.
   */
  parseExtend(c, i) {
    const index = i.index;
    if (i.match(RE_EXT_GROUP) === null) {
      i.rewind(i.index - index);
      return false;
    }
    const badSequence = this.badSequence;
    let success = true;
    try {
      let cur = c;
      while (cur !== ")") {
        cur = i.next();
        if (cur === null) throw new StopIteration();
        if (!this.extend) throw new StopIteration();
        if (EXT_TYPES.includes(cur)) {
          if (this.parseExtend(cur, i)) continue;
        }
        if (cur === "\\") {
          try {
            this.references(i);
          } catch (e) {
            if (!(e instanceof StopIteration)) throw e;
          }
        } else if (cur === "[" && (this.badSequence === -1 || i.index > this.badSequence)) {
          const index2 = i.index;
          try {
            this.sequence(i);
          } catch (e) {
            if (!(e instanceof StopIteration)) throw e;
            this.badSequence = i.index;
            i.rewind(i.index - index2);
          }
        }
      }
    } catch (e) {
      if (!(e instanceof StopIteration)) throw e;
      success = false;
      i.rewind(i.index - index);
      this.badSequence = badSequence;
      this.extend = false;
    }
    return success;
  }

  /**
   * Split the pattern.
   *
   * @returns {string[]} The pieces.
   */
  split() {
    const pattern = this.pattern;
    const pieces = [];
    let start = -1;
    const i = new StringIter(pattern);
    let c = i.next();
    while (c !== null) {
      if (this.extend && EXT_TYPES.includes(c) && this.parseExtend(c, i)) {
        c = i.next();
        continue;
      }
      if (c === "|") {
        pieces.push(pattern.slice(start + 1, i.index - 1));
        start = i.index - 1;
      } else if (c === "\\") {
        const index = i.index;
        try {
          this.references(i);
        } catch (e) {
          if (!(e instanceof StopIteration)) throw e;
          i.rewind(i.index - index);
        }
      } else if (c === "[" && (this.badSequence === -1 || i.index > this.badSequence)) {
        const index = i.index;
        try {
          this.sequence(i);
        } catch (e) {
          if (!(e instanceof StopIteration)) throw e;
          this.badSequence = i.index;
          i.rewind(i.index - index);
        }
      }
      c = i.next();
    }
    if (start < pattern.length) {
      pieces.push(pattern.slice(start + 1));
    }
    return pieces;
  }
}

/**
 * Split a pattern on `|`, like `_wcparse.split`.
 *
 * @param {string} pattern The pattern.
 * @param {number} flags The flags.
 * @returns {string[]} The pieces.
 */
function splitPattern(pattern, flags) {
  if ((flags & SPLIT) !== 0) {
    return new WcSplit(pattern, flags).split();
  }
  return [pattern];
}

/**
 * Split a pattern into pieces, like `expand` without brace or tilde expansion.
 *
 * @param {string} pattern The pattern.
 * @param {number} flags The flags.
 * @returns {string[]} The expanded patterns.
 */
function expand(pattern, flags) {
  return splitPattern(pattern, flags);
}

/**
 * The wildcard pattern parser, mirroring wcmatch's `WcParse`.
 */
class WcParse {
  /**
   * @param {string} pattern The pattern.
   * @param {number} flags The flags.
   */
  constructor(pattern, flags = 0) {
    this.pattern = pattern;
    this.noAbs = (flags & NOABSOLUTE) !== 0;
    this.pathname = (flags & PATHNAME) !== 0;
    this.globstarlong = this.pathname && (flags & GLOBSTARLONG) !== 0;
    this.globstar = this.pathname && (this.globstarlong || (flags & GLOBSTAR) !== 0);
    this.follow = (flags & FOLLOW) !== 0;
    this.realpath = (flags & REALPATH) !== 0 && this.pathname;
    this.isTranslate = (flags & TRANSLATE) !== 0;
    this.negate = (flags & NEGATE) !== 0;
    this.globstarCapture = this.realpath && !this.isTranslate && (flags & NO_GLOBSTAR_CAPTURE) === 0;
    this.dot = (flags & DOTMATCH) !== 0;
    this.extend = (flags & EXTMATCH) !== 0;
    this.matchbase = (flags & MATCHBASE) !== 0;
    this.extmatchbase = (flags & EXTMATCHBASE) !== 0;
    this.anchor = (flags & ANCHOR) !== 0;
    this.nodotdir = (flags & NODOTDIR) !== 0;
    this.numrange = (flags & NUMRANGE) !== 0;
    this.capture = this.isTranslate && (flags & CAPTURE) !== 0;
    this.caseSensitive = getCase(flags);
    this.inList = false;
    this.emittedStar = -1;
    this.invNest = false;
    this.flags = flags;
    this.invExt = 0;
    this.unix = isUnixStyle(flags);
    this.badSequence = -1;
    this.extEmpty = false;
    this.bslashAbort = false;
    this.matchDotDir = false;
    this.dirStart = false;
    this.afterStart = false;
    this.sep = "[/]";
    this.pathEop = "(?:$|[/])";
    this.noDir = "(?!(?:(?<=[/])|(?<=^))(?:\\.{1,2})(?:$|[/]))";
    this.seqPath = "(?![/])";
    this.seqPathDot = "(?![/.])";
    this.seqPathGroupDot = "(?!(?:(?<=[/])|(?<=^))\\.)";
    this.pathStar = "[^/]*?";
    this.pathStarDot1 = `${this.noDir}${this.pathStar}`;
    this.pathStarDot2 = `${this.noDir}(?:(?!\\.)${this.pathStar})?`;
    this.pathGstarDot1 = "(?:(?!(?:[/]|^)(?:\\.{1,2})($|[/])).)*?";
    this.pathGstarDot2 = "(?:(?!(?:[/]|^)\\.).)*?";
    this.needChar = this.pathname ? "(?=[^/])" : "(?=.)";
  }

  /**
   * Set the tracker for the character after the start of a directory.
   */
  setAfterStart() {
    this.afterStart = true;
    this.dirStart = false;
  }

  /**
   * Set the directory start state.
   */
  setStartDir() {
    this.dirStart = true;
    this.afterStart = false;
  }

  /**
   * Reset the directory tracker.
   */
  resetDirTrack() {
    this.dirStart = false;
    this.afterStart = false;
  }

  /**
   * Update the directory state.
   */
  updateDirState() {
    if (this.dirStart && !this.afterStart) {
      this.setAfterStart();
    } else if (!this.dirStart && this.afterStart) {
      this.resetDirTrack();
    }
  }

  /**
   * The restriction for an extended slash.
   *
   * @returns {string} The fragment.
   */
  restrictExtendedSlash() {
    return this.pathname ? this.seqPath : "";
  }

  /**
   * The restriction for a sequence, like `_restrict_sequence`.
   *
   * @param {Array} current The current output.
   * @returns {string} The fragment.
   */
  restrictSequence(current) {
    const afterExt = current.length > 0 && current[current.length - 1] instanceof ExtGroup;
    let value;
    if (this.pathname) {
      if (this.afterStart && !this.dot) {
        value = this.inList ? this.seqPathGroupDot : this.seqPathDot;
      } else if (afterExt && !this.dot) {
        value = this.seqPathGroupDot + this.seqPath;
      } else {
        value = this.seqPath;
      }
      if (this.afterStart && !afterExt) {
        value = this.noDir + value;
      }
    } else {
      value = this.afterStart && !this.dot ? (this.inList ? "(?!(?<=^)\\.)" : "(?![.])") : "";
      if (afterExt && !this.dot && !this.afterStart) {
        value = "(?!(?<=^)\\.)";
      }
    }
    this.resetDirTrack();
    return value;
  }

  /**
   * Check a sequence range, removing backwards ranges.
   *
   * @param {string[]} result The result parts.
   * @param {string} last The last character.
   * @returns {boolean} Whether a range was removed.
   */
  sequenceRangeCheck(result, last) {
    let removed = false;
    const first = result[result.length - 2];
    const v1 = first.length > 1 ? first.charCodeAt(1) : first.charCodeAt(0);
    const v2 = last.length > 1 ? last.charCodeAt(1) : last.charCodeAt(0);
    if (v2 < v1) {
      result.pop();
      result.pop();
      removed = true;
    } else {
      result.push(last);
    }
    return removed;
  }

  /**
   * Handle a POSIX class, like `_handle_posix`.
   *
   * @param {StringIter} i The iterator.
   * @param {string[]} result The result parts.
   * @param {number} endRange The end of a range.
   * @returns {boolean} Whether a class was consumed.
   */
  handlePosix(i, result, endRange) {
    let lastPosix = false;
    const m = i.match(RE_POSIX);
    if (m !== null) {
      lastPosix = true;
      if (endRange && i.index - 1 >= endRange) {
        result[result.length - 1] = `\\${result[result.length - 1]}`;
      }
      result.push(getPosixProperty(m[1]));
    }
    return lastPosix;
  }

  /**
   * Handle a character group, like `_sequence`.
   *
   * @param {StringIter} i The iterator.
   * @param {Array} current The current output.
   * @returns {string} The regex fragment.
   */
  sequence(i, current) {
    const result = ["["];
    let endRange = 0;
    let escapeHyphen = -1;
    let removed = false;
    let lastPosix = false;
    let c = i.next();
    if (c === null) throw new StopIteration();
    if (c === "!" || c === "^") {
      result.push("^");
      c = i.next();
    }
    if (c === "[") {
      lastPosix = this.handlePosix(i, result, 0);
      if (!lastPosix) result.push(reEscape(c));
      c = i.next();
    } else if (c === "-" || c === "]") {
      result.push(reEscape(c));
      c = i.next();
    }
    while (c !== "]") {
      if (c === null) throw new StopIteration();
      if (c === "-") {
        if (lastPosix) {
          result.push(`\\${c}`);
          lastPosix = false;
        } else if (i.index - 1 > escapeHyphen) {
          result.push(c);
          escapeHyphen = i.index + 1;
          endRange = i.index;
        } else if (endRange && i.index - 1 >= endRange) {
          if (this.sequenceRangeCheck(result, `\\${c}`)) removed = true;
          endRange = 0;
        } else {
          result.push(`\\${c}`);
        }
        c = i.next();
        continue;
      }
      lastPosix = false;
      if (c === "[") {
        lastPosix = this.handlePosix(i, result, endRange);
        if (lastPosix) {
          c = i.next();
          continue;
        }
      }
      let value;
      if (c === "\\") {
        try {
          value = this.references(i, true);
        } catch (e) {
          if (e instanceof DotException) {
            value = reEscape(i.next());
          } else if (e instanceof PathNameException) {
            throw new StopIteration();
          } else {
            throw e;
          }
        }
      } else if (c === "/") {
        if (this.pathname) throw new StopIteration();
        value = c;
      } else if (SET_OPERATORS.includes(c)) {
        value = `\\${c}`;
      } else {
        value = c;
      }
      if (endRange && i.index - 1 >= endRange) {
        if (this.sequenceRangeCheck(result, value)) removed = true;
        endRange = 0;
      } else {
        result.push(value);
      }
      c = i.next();
    }
    result.push("]");
    if (removed) {
      const value = result.join("");
      if (value === "[]") {
        result.splice(0, result.length, "(?!)");
      } else if (value === "[^]") {
        result.splice(0, result.length, "[\\s\\S]");
      } else {
        result.splice(0, result.length, value);
      }
    }
    if (this.pathname || this.afterStart || (current.length > 0 && current[current.length - 1] instanceof ExtGroup)) {
      return this.restrictSequence(current) + result.join("");
    }
    return result.join("");
  }

  /**
   * Handle references, like `_references`.
   *
   * @param {StringIter} i The iterator.
   * @param {boolean} [sequence] Whether inside a character group.
   * @returns {string} The fragment.
   */
  references(i, sequence = false) {
    let value = "";
    const c = i.next();
    if (c === null) throw new StopIteration();
    if (c === "\\") {
      if (sequence && this.bslashAbort) throw new PathNameException();
      value = "\\\\";
      if (this.bslashAbort) {
        if (!this.inList) {
          value = "[/]+";
          this.setStartDir();
        } else {
          value = this.restrictExtendedSlash() + "[/]";
        }
      }
    } else if (c === "/") {
      if (sequence && this.pathname) throw new PathNameException();
      if (this.pathname) {
        if (!this.inList) {
          value = "[/]+";
          this.setStartDir();
        } else {
          value = this.restrictExtendedSlash() + "[/]";
        }
      } else {
        value = this.sep;
      }
    } else if (c === ".") {
      i.rewind(1);
      throw new DotException();
    } else {
      value = reEscape(c);
    }
    return value;
  }

  /**
   * Handle a dot, like `_handle_dot`.
   *
   * @param {StringIter} i The iterator.
   * @param {Array} current The current output.
   */
  handleDot(i, current) {
    let isCurrent = true;
    let isPrevious = false;
    if (this.afterStart && this.pathname && this.nodotdir) {
      const index = i.index;
      try {
        while (true) {
          const c = i.next();
          if (c === null) throw new StopIteration();
          if (c === "." && isCurrent) {
            isPrevious = true;
            isCurrent = false;
          } else if (c === "." && isPrevious) {
            isPrevious = false;
            throw new StopIteration();
          } else if ((c === "|" || c === ")") && this.inList) {
            throw new StopIteration();
          } else if (c === "\\") {
            try {
              this.references(i, true);
              isCurrent = false;
              isPrevious = false;
              throw new StopIteration();
            } catch (e) {
              if (e instanceof DotException) {
                if (isCurrent) {
                  isPrevious = true;
                  isCurrent = false;
                  const c2 = i.next();
                  if (c2 === null) throw new StopIteration();
                } else {
                  isPrevious = false;
                  throw new StopIteration();
                }
              } else if (e instanceof PathNameException) {
                throw new StopIteration();
              } else {
                throw e;
              }
            }
          } else if (c === "/") {
            throw new StopIteration();
          } else {
            isCurrent = false;
            isPrevious = false;
            throw new StopIteration();
          }
        }
      } catch (e) {
        if (!(e instanceof StopIteration)) throw e;
        i.rewind(i.index - index);
      }
    }
    if (!isCurrent && !isPrevious) {
      current.push(`(?!\\.[.]?${this.pathEop})\\.`);
    } else {
      current.push(reEscape("."));
    }
  }

  /**
   * Handle a star, like `_handle_star`.
   *
   * @param {StringIter} i The iterator.
   * @param {Array} current The current output.
   */
  handleStar(i, current) {
    const afterExt = current.length > 0 && current[current.length - 1] instanceof ExtGroup;
    let star;
    let globstar;
    let capture = this.globstarCapture;
    if (this.pathname) {
      if (this.afterStart && !this.dot) {
        star = this.pathStarDot2;
        globstar = this.pathGstarDot2;
      } else if (this.afterStart) {
        star = this.pathStarDot1;
        globstar = this.pathGstarDot1;
      } else {
        star = this.pathStar;
        if (afterExt && !this.dot) current.push(this.seqPathGroupDot);
        globstar = this.pathGstarDot1;
      }
    } else {
      if (this.afterStart && !this.dot) {
        star = "(?![.]).*?";
      } else if (afterExt && !this.dot) {
        current.push("(?!(?<=^)\\.)");
        star = ".*?";
      } else {
        star = ".*?";
      }
      globstar = "";
    }
    let value = star;

    if (this.afterStart && this.globstar && !this.inList) {
      let skip = true;
      try {
        let c = i.next();
        if (c === null) throw new StopIteration();
        if (c !== "*" || (this.extend && i.match(RE_EXT_GROUP) !== null)) {
          i.rewind(1);
          throw new StopIteration();
        }
        skip = false;
        if (this.globstarlong) {
          c = i.next();
          if (c === null || c !== "*" || (this.extend && i.match(RE_EXT_GROUP) !== null)) {
            i.rewind(1);
            throw new StopIteration();
          }
          capture = false;
        }
      } catch (e) {
        if (!(e instanceof StopIteration)) throw e;
      }

      if (capture) globstar = `(${globstar})`;

      if (!skip) {
        try {
          const index = i.index;
          let c = i.next();
          if (c === null) throw new StopIteration();
          if (c === "\\") {
            try {
              this.references(i, true);
            } catch (e) {
              if (e instanceof DotException) {
                // Ignore: assume two single stars.
              } else if (e instanceof PathNameException) {
                value = globstar;
                this.matchbase = false;
              } else if (e instanceof StopIteration) {
                value = globstar;
              } else {
                throw e;
              }
            }
          } else if (c === "/") {
            value = globstar;
            this.matchbase = false;
          }
          if (value !== globstar) i.rewind(i.index - index);
        } catch (e) {
          if (!(e instanceof StopIteration)) throw e;
          value = globstar;
        }
      }
    }

    if (value !== globstar) {
      if (this.afterStart) value = this.needChar + value;
      // Consume duplicate stars, but leave a star that opens an extended group.
      try {
        let c = i.next();
        if (c === null) throw new StopIteration();
        while (c === "*" && !(this.extend && i.match(RE_EXT_GROUP) !== null)) {
          c = i.next();
          if (c === null) throw new StopIteration();
        }
        i.rewind(1);
      } catch (e) {
        if (!(e instanceof StopIteration)) throw e;
      }
    }

    this.resetDirTrack();
    if (value === globstar) {
      const sep = `(?:^|$|[/])+`;
      const last = current[current.length - 1];
      if (last !== sep) {
        if (last === "") {
          current[current.length - 1] = value;
        } else {
          current[current.length - 1] = `(?=[/])`;
          current.push(value);
        }
        this.consumePathSep(i);
        current.push(sep);
      }
      this.setStartDir();
    } else {
      if (!this.inList) {
        if (this.emittedStar === -1) this.emittedStar = current.length;
        value = new AtomicStar(value);
      }
      current.push(value);
    }
  }

  /**
   * Clean up inverse group placeholders, like `clean_up_inverse`.
   *
   * @param {Array} current The current output.
   * @param {boolean} [nested] Whether nested.
   */
  cleanUpInverse(current, nested = false) {
    if (!this.invExt) return;
    let index = current.length - 1;
    while (index >= 0) {
      if (current[index] instanceof InvPlaceholder) {
        const content = current.slice(index + 1);
        if (!nested) content.push(this.pathname ? this.pathEop : "$");
        current[index] = `${content.map((x) => (typeof x === "string" ? x : x.value)).join("")})${current[index].star})`;
        this.invExt -= 1;
      }
      index -= 1;
    }
  }

  /**
   * Parse an extended pattern list, like `parse_extend`.
   *
   * @param {string} c The opening character.
   * @param {StringIter} i The iterator.
   * @param {Array} current The current output.
   * @param {boolean} [resetDot] Whether to reset the dot tracking.
   * @param {string} [parent] The parent group type.
   * @returns {boolean} Whether the list was parsed.
   */
  parseExtend(c, i, current, resetDot = false, parent = "") {
    let listType = c;
    const index = i.index;
    if (i.match(RE_EXT_GROUP) === null) {
      i.rewind(i.index - index);
      return false;
    }

    const tempExtEmpty = this.extEmpty;
    const badSequence = this.badSequence;
    const tempDirStart = this.dirStart;
    const tempAfterStart = this.afterStart;
    let tempInList = this.inList;
    const tempInvExt = this.invExt;
    const tempInvNest = this.invNest;
    this.extEmpty = false;
    this.inList = true;
    this.invNest = listType === "!";

    if (resetDot) this.matchDotDir = false;

    let success = true;
    const extended = [];
    try {
      let cur = c;
      while (cur !== ")") {
        cur = i.next();
        if (cur === null) throw new StopIteration();
        if (!this.extend) throw new StopIteration();

        if (EXT_TYPES.includes(cur)) {
          if (this.parseExtend(cur, i, extended, false, listType)) continue;
        }

        if (cur === "*") {
          this.handleStar(i, extended);
        } else if (cur === ".") {
          this.handleDot(i, extended);
          if (this.afterStart) {
            this.matchDotDir = this.dot && !this.nodotdir;
            this.resetDirTrack();
          }
        } else if (cur === "?") {
          extended.push(this.restrictSequence(extended) + ".");
        } else if (cur === "/") {
          if (this.pathname) extended.push(this.restrictExtendedSlash());
          extended.push(this.sep);
        } else if (cur === "|") {
          if (extended.length === 0 || extended[extended.length - 1] === "|") {
            if (!this.extEmpty) {
              extended.push(cur);
              this.extEmpty = true;
            }
          } else {
            extended.push(cur);
          }
          if (i.matchNext(RE_EMPTY_EXT_SLOTS) !== null && !this.extEmpty) {
            extended.push("|");
            this.extEmpty = true;
          }
          if (tempAfterStart) this.setStartDir();
        } else if (cur === "\\") {
          try {
            extended.push(this.references(i));
          } catch (e) {
            if (e instanceof DotException) {
              continue;
            } else if (e instanceof StopIteration) {
              // Ignore.
            } else {
              throw e;
            }
          }
        } else if (cur === "[" && (this.badSequence === -1 || i.index > this.badSequence)) {
          const subindex = i.index;
          try {
            extended.push(this.sequence(i, extended));
          } catch (e) {
            if (!(e instanceof StopIteration)) throw e;
            this.badSequence = i.index;
            i.rewind(i.index - subindex);
            extended.push(reEscape("["));
          }
        } else if (cur !== ")") {
          extended.push(reEscape(cur));
        }
        this.updateDirState();
      }

      if (extended.length > 1 && extended[extended.length - 1] === "|" && extended[extended.length - 2] === "|") {
        extended.pop();
      }

      const groupStart = current.length === 0;
      const slotStart = groupStart || current[current.length - 1] === "|";
      let groupEnd = false;
      let slotEnd = false;
      const end = i.next();
      if (end !== null) {
        groupEnd = end === ")";
        slotEnd = groupEnd || end === "|";
        i.rewind(1);
      }
      const emptySlot = slotStart && slotEnd;
      const onlyChild = parent !== "" && groupStart && groupEnd;
      const extReduce = EXT_REDUCE[listType];
      const promoteExt = EXT_PROMOTE[parent] || {};

      if (!this.capture && extended.length > 0 && extended[extended.length - 1] instanceof ExtPromote) {
        const t = String(extended.pop().value);
        listType = t;
        this.invNest = t === "!";
      }

      if (!tempInList && tempAfterStart) current.push(this.noDir);

      if (!this.capture && onlyChild && listType in promoteExt) {
        current.push(...extended);
        const t = promoteExt[listType];
        current.push(new ExtPromote(t));
        tempInList = false;
      } else if (!this.capture && extReduce.parent.includes(parent) && emptySlot) {
        current.push(...extended);
        if (extReduce.empty.includes(parent) && !tempExtEmpty) {
          current.push("|");
          if (!groupEnd) current.push("|");
          tempExtEmpty = true;
        }
      } else if (listType === "?") {
        current.push(new ExtGroup(`(?:${extended.map((x) => (typeof x === "string" ? x : x.value)).join("")})?`));
      } else if (listType === "*") {
        current.push(new ExtGroup(`(?:${extended.map((x) => (typeof x === "string" ? x : x.value)).join("")})*`));
      } else if (listType === "+") {
        current.push(new ExtGroup(`(?:${extended.map((x) => (typeof x === "string" ? x : x.value)).join("")})+`));
      } else if (listType === "@") {
        current.push(new ExtGroup(`(?:${extended.map((x) => (typeof x === "string" ? x : x.value)).join("")})`));
      } else if (listType === "!") {
        this.invExt += 1;
        // If pattern is at the end, anchor the match to the end.
        current.push(new ExtGroup(`(?:(?!(?:${extended.map((x) => (typeof x === "string" ? x : x.value)).join("")})`));
        let star;
        if (this.pathname) {
          if (!tempAfterStart || this.matchDotDir) {
            star = this.pathStar;
          } else if (tempAfterStart && !this.dot) {
            star = this.pathStarDot2;
          } else {
            star = this.pathStarDot1;
          }
        } else {
          star = !tempAfterStart || this.dot ? ".*?" : "(?![.]).*?";
        }
        if (tempAfterStart) star = this.needChar + star;
        // Place holder for closing, but store the proper star
        // so we know which one to use.
        current.push(new InvPlaceholder(star));
      }

      if (tempInList) {
        this.cleanUpInverse(current, tempInvNest && this.invNest);
      }
    } catch (e) {
      if (!(e instanceof StopIteration)) throw e;
      success = false;
      i.rewind(i.index - index);
      this.extend = false;
      this.invExt = tempInvExt;
      this.badSequence = badSequence;
      this.dirStart = tempDirStart;
      this.afterStart = tempAfterStart;
    }

    this.inList = tempInList;
    this.invNest = tempInvNest;
    this.extEmpty = tempExtEmpty;

    if (success) this.resetDirTrack();

    return success;
  }

  /**
   * Consume consecutive path separators, like `consume_path_sep`.
   *
   * @param {StringIter} i The iterator.
   */
  consumePathSep(i) {
    try {
      let c = "/";
      while (c === "/") {
        c = i.next();
        if (c === null) throw new StopIteration();
      }
      i.rewind(1);
    } catch (e) {
      if (!(e instanceof StopIteration)) throw e;
    }
  }

  /**
   * Wrap single stars in atomic groups, like `atomic_stars`.
   *
   * @param {Array} parts The output parts.
   */
  atomicStars(parts) {
    if (this.emittedStar === -1) return;
    let start = -1;
    for (let r = this.emittedStar; r < parts.length; r += 1) {
      const part = parts[r];
      if (start === -1) {
        if (part instanceof AtomicStar) start = r;
      } else if (part instanceof ExtGroup) {
        parts[start] = parts[start].value;
        start = -1;
      } else if (part instanceof AtomicStar) {
        const end = r - 1;
        parts[start] = `(?>${parts[start].value}`;
        parts[end] = `${typeof parts[end] === "string" ? parts[end] : parts[end].value})`;
        start = r;
      }
    }
    if (start > -1) parts[start] = parts[start].value;
    this.emittedStar = -1;
  }

  /**
   * Start parsing the pattern, like `root`.
   *
   * @param {string} pattern The pattern.
   * @param {Array} current The output.
   */
  rootParse(pattern, current) {
    this.setAfterStart();
    const i = new StringIter(pattern);
    let rootSpecified = false;
    if (this.pathname && pattern.startsWith("/")) rootSpecified = true;

    if (this.noAbs && rootSpecified) throw new Error("The pattern must be a relative path pattern");

    if (rootSpecified) {
      this.matchbase = false;
      this.extmatchbase = false;
    }

    if (!rootSpecified && this.realpath) {
      current.push("(?!/)");
      current.push("");
    }

    let c = i.next();
    while (c !== null) {
      if (this.extend && EXT_TYPES.includes(c) && this.parseExtend(c, i, current, true)) {
        this.updateDirState();
        c = i.next();
        continue;
      }
      if (c === ".") {
        this.handleDot(i, current);
      } else if (c === "*") {
        this.handleStar(i, current);
      } else if (c === "?") {
        current.push(this.restrictSequence(current) + ".");
      } else if (c === "/") {
        if (this.pathname) {
          this.setStartDir();
          this.atomicStars(current);
          this.cleanUpInverse(current);
          current.push("[/]+");
          this.consumePathSep(i);
          this.matchbase = false;
        } else {
          current.push(this.sep);
        }
      } else if (c === "\\") {
        const index = i.index;
        try {
          const value = this.references(i);
          if (this.dirStart) {
            this.atomicStars(current);
            this.cleanUpInverse(current);
            this.consumePathSep(i);
            this.matchbase = false;
          }
          current.push(value);
        } catch (e) {
          if (e instanceof DotException) {
            c = i.next();
            continue;
          } else if (e instanceof StopIteration) {
            i.rewind(i.index - index);
          } else {
            throw e;
          }
        }
      } else if (c === "[" && (this.badSequence === -1 || i.index > this.badSequence)) {
        const index = i.index;
        try {
          current.push(this.sequence(i, current));
        } catch (e) {
          if (!(e instanceof StopIteration)) throw e;
          this.badSequence = i.index;
          i.rewind(i.index - index);
          current.push(reEscape(c));
        }
      } else {
        current.push(reEscape(c));
      }
      this.updateDirState();
      c = i.next();
    }

    this.atomicStars(current);
    this.cleanUpInverse(current);

    if (this.pathname) current.push("[/]*?");
  }

  /**
   * Parse the pattern into a regex, like `_parse`.
   *
   * @param {string} p The pattern.
   * @returns {string} The regex source.
   */
  parsePattern(p) {
    const result = [""];
    const prepend = [""];

    if (this.anchor) {
      if (RE_ANCHOR.exec(p) !== null) {
        p = p.replace(/^\/+/, "");
        this.matchbase = false;
        this.extmatchbase = false;
      }
    }

    if (this.matchbase || this.extmatchbase) {
      const globstar = this.globstar;
      this.globstar = true;
      this.rootParse("**", prepend);
      this.globstar = globstar;
    }

    if (p === "\\") p = "";

    if (p) this.rootParse(p, result);

    let out = result;
    if (p && (this.matchbase || this.extmatchbase)) {
      out = [...prepend, ...result];
    }

    const caseFlag = this.caseSensitive ? "" : "i";
    return `^(?s${caseFlag}:${out.map((x) => (typeof x === "string" ? x : x.value)).join("")})$`;
  }

  /**
   * Parse the pattern list, like `parse`.
   *
   * @returns {string} The regex source.
   */
  parse() {
    return this.parsePattern(this.pattern);
  }
}

module.exports = {
  ANCHOR,
  AtomicStar,
  BRACE,
  CAPTURE,
  CASE,
  DotException,
  DOTMATCH,
  EXTMATCH,
  EXTMATCHBASE,
  EXT_PROMOTE,
  EXT_REDUCE,
  EXT_TYPES,
  ExtGroup,
  ExtPromote,
  FLAG_MASK,
  FOLLOW,
  FORCEUNIX,
  FORCEWIN,
  GLOBSTAR,
  GLOBSTARLONG,
  GLOBTILDE,
  IGNORECASE,
  InvPlaceholder,
  MATCHBASE,
  MINUSNEGATE,
  NEGATE,
  NEGATEALL,
  NODIR,
  NODOTDIR,
  NOUNIQUE,
  NOABSOLUTE,
  NO_GLOBSTAR_CAPTURE,
  NUMRANGE,
  PATHNAME,
  PathNameException,
  RAWCHARS,
  REALPATH,
  RE_EMPTY_EXT_SLOTS,
  RE_EXT_GROUP,
  RE_MAGIC_ESCAPE,
  RE_POSIX,
  SPLIT,
  StopIteration,
  StringIter,
  TRANSLATE,
  WcParse,
  WcSplit,
  escapePattern,
  expand,
  getCase,
  getMagicSymbols,
  getPosixProperty,
  isMagic,
  isNegative,
  isUnixStyle,
  noNegateFlags,
  splitPattern,
  stickyExec,
};
