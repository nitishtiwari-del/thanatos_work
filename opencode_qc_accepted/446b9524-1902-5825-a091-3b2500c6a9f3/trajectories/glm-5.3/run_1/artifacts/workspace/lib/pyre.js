'use strict';
/*
 * Translation of the parser's AST into a JavaScript RegExp, plus the small
 * pattern API the tool needs (search and iteration over matches).
 *
 * See pyre_parse.js for the supported syntax and its error messages.
 */

const parseMod = require('./pyre_parse');
const matchMod = require('./pyre_match');
const { RegexError } = require('./pycompat');

const {
  Sequence, Alternation, Literal, Category, CharSet, Any, At, Repeat, Group,
  Assertion, GroupRef, Condition, RANGE, MAXREPEAT,
  IGNORECASE, MULTILINE, DOTALL, VERBOSE, ASCII,
} = parseMod;

// ---------------------------------------------------------------------------
// Python's character class shorthands.
//   inner: source that can be embedded in a JavaScript character class
//   cls:   the shorthand as a class on its own (negated forms only)
// ---------------------------------------------------------------------------

const SPACE_UNICODE_INNER = '\\t\\n\\x0b\\f\\r\\x1c-\\x1f\\x85\\p{Z}';
const SPACE_ASCII_INNER = '\\t\\n\\x0b\\f\\r ';
const WORD_UNICODE_INNER = '\\p{L}\\p{N}_';
const WORD_ASCII_INNER = 'A-Za-z0-9_';

function categoryInfo(which, ascii) {
  const spaceInner = ascii ? SPACE_ASCII_INNER : SPACE_UNICODE_INNER;
  const wordInner = ascii ? WORD_ASCII_INNER : WORD_UNICODE_INNER;
  switch (which) {
    case 'd': return { inner: ascii ? '0-9' : '\\p{Nd}' };
    case 's': return { inner: spaceInner };
    case 'w': return { inner: wordInner };
    case 'D': return { cls: '[' + (ascii ? '^0-9' : '^\\p{Nd}') + ']' };
    case 'S': return { cls: '[^' + spaceInner + ']' };
    case 'W': return { cls: '[^' + wordInner + ']' };
    default: throw new Error('unknown category ' + which);
  }
}

function wordInnerFor(flags) {
  return (flags & ASCII) ? WORD_ASCII_INNER : WORD_UNICODE_INNER;
}

/** Escape a code point for use as a literal outside a character class. */
function literalSource(cp) {
  if (cp >= 0xd800 && cp <= 0xdfff) {
    // Lone surrogates cannot be written in a JavaScript regex with the u
    // flag; no string this tool searches can contain one either.
    return '(?!)';
  }
  if (cp > 0xffff) {
    return '\\u{' + cp.toString(16) + '}';
  }
  return '\\u' + cp.toString(16).padStart(4, '0');
}

/** Escape a code point for use inside a character class. */
function classChar(cp) {
  if (cp > 0xffff) {
    return '\\u{' + cp.toString(16) + '}';
  }
  return '\\u' + cp.toString(16).padStart(4, '0');
}

/** The code points CPython's IGNORECASE accepts for a literal code point. */
function caseVariants(cp) {
  const ch = String.fromCodePoint(cp);
  const variants = [cp];
  const lower = ch.toLowerCase();
  if (lower.length === 1 && lower.codePointAt(0) !== cp) variants.push(lower.codePointAt(0));
  const upper = ch.toUpperCase();
  if (upper.length === 1 && upper.codePointAt(0) !== cp) variants.push(upper.codePointAt(0));
  return variants;
}

// ---------------------------------------------------------------------------
// Emitter
// ---------------------------------------------------------------------------

class Emitter {
  constructor(globalFlags) {
    this.globalFlags = globalFlags;
    // When the pattern as a whole is case insensitive, JavaScript's "i" flag
    // is used; case insensitivity limited to a group is expanded in place.
    this.useIFlag = (globalFlags & IGNORECASE) !== 0;
  }

  emit(node, flags) {
    if (node instanceof Sequence) {
      return node.items.map((item) => this.emit(item, flags)).join('');
    }
    if (node instanceof Alternation) {
      const branches = node.branches.map((branch) => this.emit(branch, flags));
      return '(?:' + branches.join('|') + ')';
    }
    if (node instanceof Literal) {
      if (!this.useIFlag && (flags & IGNORECASE)) {
        return '[' + caseVariants(node.cp).map(classChar).join('') + ']';
      }
      return literalSource(node.cp);
    }
    if (node instanceof Category) {
      const info = categoryInfo(node.which, (flags & ASCII) !== 0);
      return info.cls === undefined ? '[' + info.inner + ']' : info.cls;
    }
    if (node instanceof Any) {
      return (flags & DOTALL) ? '[\\s\\S]' : '[^\\n]';
    }
    if (node instanceof At) {
      return this.anchor(node.kind, flags);
    }
    if (node instanceof CharSet) {
      return this.charSet(node, flags);
    }
    if (node instanceof Repeat) {
      return this.repeat(node, flags);
    }
    if (node instanceof Group) {
      const innerFlags = (flags | node.addFlags) & ~node.delFlags;
      const body = this.emit(node.child, innerFlags);
      if (node.index === null) {
        return '(?:' + body + ')';
      }
      if (node.name !== null && JS_GROUP_NAME.test(node.name)) {
        return '(?<' + node.name + '>' + body + ')';
      }
      // Names JavaScript cannot express keep their group number.
      return '(' + body + ')';
    }
    if (node instanceof Assertion) {
      const body = this.emit(node.child, flags);
      switch (node.kind) {
        case '=': return '(?=' + body + ')';
        case '!': return '(?!' + body + ')';
        case '<=': return '(?<=' + body + ')';
        case '<!': return '(?<!' + body + ')';
        default: throw new Error('unknown assertion ' + node.kind);
      }
    }
    if (node instanceof GroupRef) {
      // A backreference to a group that did not take part in the match
      // matches the empty string in JavaScript as it does in Python.
      return '\\' + node.index;
    }
    if (node instanceof Condition) {
      throw new Error('conditionals are matched by the interpreter');
    }
    throw new Error('unsupported node ' + node.constructor.name);
  }

  anchor(kind, flags) {
    switch (kind) {
      case 'begin_string': return '^';
      case 'end_string': return '$';
      case 'caret': return (flags & MULTILINE) ? '(?:^|(?<=\\n))' : '^';
      case 'dollar': return (flags & MULTILINE) ? '(?:(?=\\n)|$)' : '(?=\\n?$)';
      case 'word_boundary': {
        const word = wordInnerFor(flags);
        return '(?:(?<![' + word + '])(?=[' + word + '])|(?<=[' + word + '])(?![' + word + ']))';
      }
      case 'non_word_boundary': {
        const word = wordInnerFor(flags);
        return '(?:(?<=[' + word + '])(?=[' + word + '])|(?<![' + word + '])(?![' + word + ']))';
      }
      default: throw new Error('unknown anchor ' + kind);
    }
  }

  /**
   * Emit a character set.  Sets holding a negated shorthand (\D, \S, \W)
   * cannot be written as a single JavaScript class and become alternations.
   */
  charSet(node, flags) {
    const ascii = (flags & ASCII) !== 0;
    const ignorecase = !this.useIFlag && (flags & IGNORECASE) !== 0;
    const embeddable = [];
    const separate = [];
    let hasNegatedShorthand = false;

    for (const item of node.items) {
      if (Array.isArray(item)) {
        const lo = item[1];
        const hi = item[2];
        embeddable.push(ignorecase ? this.expandRange(lo, hi)
          : classChar(lo) + '-' + classChar(hi));
      } else if (item instanceof Category) {
        const info = categoryInfo(item.which, ascii);
        if (info.inner === undefined) {
          hasNegatedShorthand = true;
          separate.push(info.cls);
        } else {
          embeddable.push(info.inner);
        }
      } else if (item instanceof Literal) {
        if (item.cp >= 0xd800 && item.cp <= 0xdfff) {
          // Lone surrogates never occur in the strings this tool searches.
          continue;
        }
        embeddable.push(ignorecase
          ? caseVariants(item.cp).map(classChar).join('')
          : classChar(item.cp));
      }
    }

    if (!hasNegatedShorthand) {
      if (embeddable.length === 0) {
        // Every member was a lone surrogate, so the set matches nothing.
        return node.negate ? '[\\s\\S]' : '(?!)';
      }
      const body = embeddable.join('');
      return node.negate ? '[^' + body + ']' : '[' + body + ']';
    }

    const members = separate.slice();
    if (embeddable.length > 0) members.push('[' + embeddable.join('') + ']');
    const union = members.length === 1 ? members[0] : '(?:' + members.join('|') + ')';
    if (!node.negate) return union;
    return '(?!' + union + ')[\\s\\S]';
  }

  expandRange(lo, hi) {
    if (hi - lo > 0x1000) {
      // Wide range: keep it and fold in the case variants of the bounds.
      const extra = [];
      for (const ch of [String.fromCodePoint(lo), String.fromCodePoint(hi)]) {
        for (const mapped of [ch.toLowerCase(), ch.toUpperCase()]) {
          const cp = mapped.codePointAt(0);
          if (mapped.length === 1 && (cp < lo || cp > hi) && !(cp >= 0xd800 && cp <= 0xdfff)) {
            extra.push(classChar(cp));
          }
        }
      }
      return classChar(lo) + '-' + classChar(hi) + extra.join('');
    }
    let out = '';
    for (let cp = lo; cp <= hi; cp++) {
      for (const variant of caseVariants(cp)) out += classChar(variant);
    }
    return out;
  }

  repeat(node, flags) {
    // Assertions have to be grouped before they can be quantified.
    const needsGroup = node.child instanceof Assertion || node.child instanceof Condition;
    const body = needsGroup ? '(?:' + this.emit(node.child, flags) + ')' : this.emit(node.child, flags);
    let quant;
    if (node.min === 0 && node.max === MAXREPEAT) quant = '*';
    else if (node.min === 1 && node.max === MAXREPEAT) quant = '+';
    else if (node.min === 0 && node.max === 1) quant = '?';
    else if (node.min === node.max) quant = '{' + node.min + '}';
    else quant = '{' + node.min + ',' + (node.max === MAXREPEAT ? '' : node.max) + '}';
    if (node.lazy) quant += '?';
    return body + quant;
  }
}

// ECMAScript group names are identifier names; Python identifiers are a
// superset in a few corner cases (handled by falling back to numbers).
const JS_GROUP_NAME = /^[A-Za-z_$\u00aa\u00b5\u00ba\p{L}\p{Nl}][A-Za-z0-9_$\u200c\u200d\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}]*$/u;

// ---------------------------------------------------------------------------
// Compiled patterns and matches
// ---------------------------------------------------------------------------

/** The parts of CPython's re.Match the tool uses. */
class Match {
  constructor(exec) {
    this.exec = exec;
  }
  group(n) {
    const value = this.exec[n === undefined ? 0 : n];
    return value === undefined ? null : value;
  }
  start() { return this.exec.index; }
  end() { return this.exec.index + this.exec[0].length; }
}

/** A stand-in for a match object: the tool only asks whether there is one. */
const FOUND = new Match(['']);

class Pattern {
  constructor(regex, groupCount, parsed) {
    this.regex = regex;
    // Number of explicit capture groups (Python's re.Pattern.groups).
    this.groups = groupCount;
    // Patterns with a conditional are matched by the interpreter in
    // pyre_match.js; nothing else needs the parsed tree.
    this.parsed = parsed === undefined ? null : parsed;
  }

  search(string) {
    if (this.parsed !== null) {
      return matchMod.search(this.parsed, string) ? FOUND : null;
    }
    this.regex.lastIndex = 0;
    const exec = this.regex.exec(string);
    const match = exec === null ? null : new Match(exec);
    this.regex.lastIndex = 0;
    return match;
  }

  /** All non overlapping matches, like CPython's finditer. */
  finditer(string) {
    if (this.parsed !== null) {
      throw new Error('iteration is only supported for translated patterns');
    }
    const result = [];
    // matchAll inherits lastIndex from the regex, so start from the top.
    this.regex.lastIndex = 0;
    for (const exec of string.matchAll(this.regex)) {
      result.push(new Match(exec));
    }
    this.regex.lastIndex = 0;
    return result;
  }
}

/** Every lookbehind must have a fixed width, as CPython requires. */
function checkLookbehind(node, pattern) {
  if (node instanceof Assertion) {
    if (node.kind === '<=' || node.kind === '<!') {
      const width = parseMod.widthOf(node.child, pattern.state);
      if (width[0] !== width[1]) {
        throw new RegexError('look-behind requires fixed-width pattern', pattern, null);
      }
    }
    checkLookbehind(node.child, pattern);
    return;
  }
  if (node instanceof Sequence) {
    for (const item of node.items) checkLookbehind(item, pattern);
  } else if (node instanceof Alternation) {
    for (const branch of node.branches) checkLookbehind(branch, pattern);
  } else if (node instanceof Repeat) {
    checkLookbehind(node.child, pattern);
  } else if (node instanceof Group) {
    checkLookbehind(node.child, pattern);
  } else if (node instanceof Condition) {
    checkLookbehind(node.yes, pattern);
    if (node.no !== null) checkLookbehind(node.no, pattern);
  }
}

/**
 * Compile a Python pattern.
 *
 * @param {string} pattern the pattern text
 * @param {number} flags re.VERBOSE etc.
 */
function compile(pattern, flags) {
  const parsed = parseMod.parsePattern(pattern, flags === undefined ? 0 : flags);
  checkLookbehind(parsed.ast, pattern);
  if (matchMod.needsInterpreter(parsed.ast)) {
    // Conditionals carry group state no regular expression can see.
    return new Pattern(null, parsed.state.groups - 1, parsed);
  }
  const emitter = new Emitter(parsed.state.flags);
  const source = emitter.emit(parsed.ast, parsed.state.flags);
  let regex;
  try {
    regex = new RegExp(source, 'gu' + (emitter.useIFlag ? 'i' : ''));
  } catch (e) {
    // A pattern CPython accepts but JavaScript cannot express.
    throw new RegexError('cannot translate pattern: ' + e.message, pattern, null);
  }
  return new Pattern(regex, parsed.state.groups - 1);
}

module.exports = {
  compile, Pattern, Match, RegexError,
  IGNORECASE, MULTILINE, DOTALL, VERBOSE, ASCII,
};
