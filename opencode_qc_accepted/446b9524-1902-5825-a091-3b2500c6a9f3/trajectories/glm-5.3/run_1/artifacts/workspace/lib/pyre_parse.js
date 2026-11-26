'use strict';
/*
 * Python 3.9 `re` parser: turns a pattern into an AST.
 *
 * The parser mirrors CPython's sre parser construct by construct, including
 * its error messages and the positions those errors are reported at, so that
 * invalid patterns fail exactly like CPython 3.9 does.
 */

const { RegexError, OverflowError, pyRepr, ValueError, pyInt } = require('./pycompat');

// Flag values (CPython's SRE_FLAG_*).
const IGNORECASE = 2;
const LOCALE = 4;
const MULTILINE = 8;
const DOTALL = 16;
const UNICODE = 32;
const VERBOSE = 64;
const DEBUG = 128;
const ASCII = 256;
const TYPE_FLAGS = ASCII | LOCALE | UNICODE;
const GLOBAL_FLAGS = DEBUG | 1; // DEBUG | TEMPLATE
const MAXREPEAT = 0xffffffff;
const MAXGROUPS = 1073741823;

const FLAGS = { i: IGNORECASE, L: LOCALE, m: MULTILINE, s: DOTALL, u: UNICODE, x: VERBOSE, a: ASCII };

const SPECIAL_CHARS = '.\\[{()*+?^$|';
const REPEAT_CHARS = '*+?{';
const WHITESPACE = ' \t\n\r\v\f';
const DIGITS = '0123456789';
const OCTDIGITS = '01234567';
const HEXDIGITS = '0123456789abcdefABCDEF';
const IS_ASCII_LETTER = /[A-Za-z]/;

// ---------------------------------------------------------------------------
// Tokenizer.  A token is a single code point, or a two character escape
// ("\d", "\\", ...) when the pattern starts one.  tell() returns the index of
// the next token, which is the position error messages refer to.
// ---------------------------------------------------------------------------

/** The number of code points in a string, the way Python's len counts. */
function countCodePoints(text) {
  let count = 0;
  for (let i = 0; i < text.length; i++) {
    if (text.codePointAt(i) > 0xffff) i++;
    count++;
  }
  return count;
}

class Tokenizer {
  constructor(string) {
    this.string = string;
    // A Python string indexes by code point, so the scanner walks the
    // pattern as one; error positions then match CPython's.
    this.codepoints = Array.from(string);
    this.index = 0;
    this.next = null;
    this.advance();
  }

  advance() {
    const index = this.index;
    const codepoints = this.codepoints;
    if (index < codepoints.length) {
      let char = codepoints[index];
      if (char === '\\') {
        if (index + 1 >= codepoints.length) {
          throw new RegexError('bad escape (end of pattern)', this.string,
            this.codepoints.length - 1);
        }
        char += codepoints[index + 1];
        this.index = index + 2;
        this.next = char;
        return;
      }
      this.index = index + 1;
      this.next = char;
      return;
    }
    this.next = null;
  }

  match(char) {
    if (char === this.next) {
      this.advance();
      return true;
    }
    return false;
  }

  get() {
    const result = this.next;
    this.advance();
    return result;
  }

  getwhile(n, charset) {
    let result = '';
    for (let i = 0; i < n; i++) {
      const c = this.next;
      // CPython stops when the token is not a member of the charset, which
      // also rules out escape tokens and astral code points.
      if (c === null || charset.indexOf(c) === -1) break;
      result += c;
      this.advance();
    }
    return result;
  }

  getuntil(terminator, name) {
    let result = '';
    for (;;) {
      const c = this.next;
      if (c === null) {
        if (result === '') throw this.error('missing ' + name);
        throw this.error('missing ' + terminator + ', unterminated name', countCodePoints(result));
      }
      this.advance();
      if (c === terminator) {
        if (result === '') throw this.error('missing ' + name, 1);
        break;
      }
      result += c;
    }
    return result;
  }

  tell() {
    return this.index - (this.next === null ? 0 : countCodePoints(this.next));
  }

  seek(index) {
    this.index = index;
    this.advance();
  }

  error(msg, offset) {
    return new RegexError(msg, this.string, this.tell() - (offset === undefined ? 0 : offset));
  }
}

// ---------------------------------------------------------------------------
// Parse state
// ---------------------------------------------------------------------------

class State {
  constructor() {
    this.flags = 0;
    // Whether a global inline flag group may still appear: true until the
    // pattern has produced an atom (comments and other flag groups do not
    // count, whitespace in verbose mode does not either).
    this.globalFlagsOk = true;
    this.groups = 1; // group 0 is the whole match
    this.groupdict = new Map();
    this.openGroups = new Set();
    this.lookbehindGroups = null;
    this.grouprefpos = new Map();
    // The width of every closed group, as CPython records in groupwidths;
    // backreferences borrow the width of the group they refer to.
    this.groupwidths = [null];
  }

  checkgroup(gid) { return !this.openGroups.has(gid); }

  checklookbehindgroup(group, source) {
    if (this.lookbehindGroups !== null) {
      if (!this.checkgroup(group)) {
        throw source.error('cannot refer to an open group');
      }
      if (group >= this.lookbehindGroups) {
        throw source.error('cannot refer to group defined in the same lookbehind subpattern');
      }
    }
  }

  opengroup(name) {
    const gid = this.groups;
    this.groups += 1;
    if (this.groups > MAXGROUPS) {
      throw new RegexError('too many groups', null, null);
    }
    if (name !== null) {
      if (this.groupdict.has(name)) {
        // CPython builds this message in State.opengroup and the parser
        // re-raises it with a position attached.
        throw new GroupNameError("redefinition of group name " + pyRepr(name) +
          ' as group ' + gid + '; was group ' + this.groupdict.get(name));
      }
      this.groupdict.set(name, gid);
    }
    this.openGroups.add(gid);
    return gid;
  }

  closegroup(gid, child) {
    this.openGroups.delete(gid);
    this.groupwidths[gid] = widthOf(child, this);
  }
}

/** A group name error awaiting the position the parser will attach to it. */
class GroupNameError extends Error {
  constructor(message) {
    super(message);
    this.groupNameMessage = message;
  }
}

// ---------------------------------------------------------------------------
// AST nodes
// ---------------------------------------------------------------------------

class Sequence { constructor(items) { this.items = items; } }
class Alternation { constructor(branches) { this.branches = branches; } }
class Literal { constructor(cp) { this.cp = cp; } }
/** Category shorthands: d D s S w W. */
class Category { constructor(which) { this.which = which; } }
class CharSet { constructor(items, negate) { this.items = items; this.negate = negate; } }
class Any {}
class At { constructor(kind) { this.kind = kind; } }
class Repeat { constructor(child, min, max, lazy) { this.child = child; this.min = min; this.max = max; this.lazy = lazy; } }
/** Capturing and non capturing groups (index is null for non capturing). */
class Group { constructor(index, name, child, addFlags, delFlags) {
  this.index = index; this.name = name; this.child = child;
  this.addFlags = addFlags; this.delFlags = delFlags; } }
class Assertion { constructor(kind, child) { this.kind = kind; this.child = child; } }
class GroupRef { constructor(index) { this.index = index; } }
class Condition { constructor(group, yes, no) { this.group = group; this.yes = yes; this.no = no; } }

// Character class items are single code points, [lo, hi] ranges, or Category nodes.
const RANGE = 1;

// ---------------------------------------------------------------------------
// Escapes
// ---------------------------------------------------------------------------

const CLASS_LITERALS = { a: 7, b: 8, f: 12, n: 10, r: 13, t: 9, v: 11 };

/** Escape sequence outside a character class. */
function parseEscape(source, escape, state) {
  if (escape.length !== 2) {
    throw source.error('bad escape ' + escape, escape.length);
  }
  const c = escape[1];
  switch (c) {
    case 'd': return new Category('d');
    case 'D': return new Category('D');
    case 's': return new Category('s');
    case 'S': return new Category('S');
    case 'w': return new Category('w');
    case 'W': return new Category('W');
    case 'A': return new At('begin_string');
    case 'Z': return new At('end_string');
    case 'b': return new At('word_boundary');
    case 'B': return new At('non_word_boundary');
    default: break;
  }
  if (CLASS_LITERALS[c] !== undefined) return new Literal(CLASS_LITERALS[c]);
  if (c === 'x') {
    escape += source.getwhile(2, HEXDIGITS);
    if (escape.length !== 4) throw source.error('incomplete escape ' + escape, escape.length);
    return new Literal(parseInt(escape.slice(2), 16));
  }
  if (c === 'u') {
    escape += source.getwhile(4, HEXDIGITS);
    if (escape.length !== 6) throw source.error('incomplete escape ' + escape, escape.length);
    return new Literal(parseInt(escape.slice(2), 16));
  }
  if (c === 'U') {
    escape += source.getwhile(8, HEXDIGITS);
    if (escape.length !== 10) throw source.error('incomplete escape ' + escape, escape.length);
    const value = parseInt(escape.slice(2), 16);
    // CPython validates the code point with chr(); a value beyond a C int
    // overflows there, and anything past U+10FFFF becomes a bad escape.
    if (value >= 0x80000000) {
      throw new OverflowError('Python int too large to convert to C int');
    }
    if (value > 0x10ffff) {
      throw source.error('bad escape ' + escape, escape.length);
    }
    return new Literal(value);
  }
  if (c === 'N') {
    // Node has no Unicode character name table.
    if (!source.match('{')) throw source.error('missing {');
    const name = source.getuntil('}', 'character name');
    throw new RegexError('undefined character name ' + pyRepr(name), source.string,
      source.tell() - countCodePoints(name) - 4);
  }
  if (c === '0') {
    escape += source.getwhile(2, OCTDIGITS);
    return new Literal(parseInt(escape.slice(1), 8));
  }
  if (DIGITS.indexOf(c) !== -1) {
    // Octal escape or decimal group reference.
    if (source.next !== null && source.next.length === 1 && DIGITS.indexOf(source.next) !== -1) {
      escape += source.get();
      const nextIsOctal = source.next !== null && source.next.length === 1 &&
        OCTDIGITS.indexOf(source.next) !== -1;
      if (OCTDIGITS.indexOf(escape[1]) !== -1 && OCTDIGITS.indexOf(escape[2]) !== -1 && nextIsOctal) {
        escape += source.get();
        const value = parseInt(escape.slice(1), 8);
        if (value > 0o377) {
          throw source.error('octal escape value ' + escape + ' outside of range 0-0o377',
            escape.length);
        }
        return new Literal(value);
      }
    }
    const group = parseInt(escape.slice(1), 10);
    if (group < state.groups) {
      if (!state.checkgroup(group)) {
        throw source.error('cannot refer to an open group', escape.length);
      }
      state.checklookbehindgroup(group, source);
      return new GroupRef(group);
    }
    throw source.error('invalid group reference ' + group, escape.length - 1);
  }
  if (IS_ASCII_LETTER.test(c)) throw source.error('bad escape ' + escape, escape.length);
  return new Literal(c.codePointAt(0));
}

/** Escape sequence inside a character class. */
function parseClassEscape(source, escape) {
  const c = escape.length === 2 ? escape[1] : escape[0];
  switch (c) {
    case 'd': return new Category('d');
    case 'D': return new Category('D');
    case 's': return new Category('s');
    case 'S': return new Category('S');
    case 'w': return new Category('w');
    case 'W': return new Category('W');
    default: break;
  }
  if (CLASS_LITERALS[c] !== undefined) return new Literal(CLASS_LITERALS[c]);
  if (c === 'A' || c === 'Z' || c === 'B') {
    throw source.error('bad escape ' + escape, escape.length);
  }
  if (c === 'x') {
    escape += source.getwhile(2, HEXDIGITS);
    if (escape.length !== 4) throw source.error('incomplete escape ' + escape, escape.length);
    return new Literal(parseInt(escape.slice(2), 16));
  }
  if (c === 'u') {
    escape += source.getwhile(4, HEXDIGITS);
    if (escape.length !== 6) throw source.error('incomplete escape ' + escape, escape.length);
    return new Literal(parseInt(escape.slice(2), 16));
  }
  if (c === 'U') {
    escape += source.getwhile(8, HEXDIGITS);
    if (escape.length !== 10) throw source.error('incomplete escape ' + escape, escape.length);
    const value = parseInt(escape.slice(2), 16);
    if (value >= 0x80000000) {
      throw new OverflowError('Python int too large to convert to C int');
    }
    if (value > 0x10ffff) {
      throw source.error('bad escape ' + escape, escape.length);
    }
    return new Literal(value);
  }
  if (c === 'N') {
    if (!source.match('{')) throw source.error('missing {');
    const name = source.getuntil('}', 'character name');
    throw new RegexError('undefined character name ' + pyRepr(name), source.string,
      source.tell() - countCodePoints(name) - 4);
  }
  if (OCTDIGITS.indexOf(c) !== -1) {
    escape += source.getwhile(2, OCTDIGITS);
    const value = parseInt(escape.slice(1), 8);
    if (value > 0o377) {
      throw source.error('octal escape value ' + escape + ' outside of range 0-0o377',
        escape.length);
    }
    return new Literal(value);
  }
  if (DIGITS.indexOf(c) !== -1 || IS_ASCII_LETTER.test(c)) {
    throw source.error('bad escape ' + escape, escape.length);
  }
  return new Literal(c.codePointAt(0));
}

// ---------------------------------------------------------------------------
// Parser
// ---------------------------------------------------------------------------

/** Parse an alternation: branch|branch|... */
function parseSub(source, state, verbose, nested) {
  const items = [parseBranch(source, state, verbose, nested + 1)];
  while (source.match('|')) {
    if (!nested) verbose = (state.flags & VERBOSE) !== 0;
    if (!nested) state.globalFlagsOk = false;
    items.push(parseBranch(source, state, verbose, nested + 1));
  }
  if (items.length === 1) return items[0];
  return new Alternation(items);
}

/** Parse one branch of an alternation, stopping at | or ). */
function parseBranch(source, state, verbose, nested) {
  const items = [];

  for (;;) {
    const thisTok = source.next;
    if (thisTok === null) break;
    if (thisTok === '|' || thisTok === ')') break;
    source.get();

    // A global (?x) group turns on verbose mode for the rest of the pattern.
    if (nested === 1 && (state.flags & VERBOSE) !== 0) {
      verbose = true;
    }

    if (verbose) {
      if (thisTok.length === 1 && WHITESPACE.indexOf(thisTok) !== -1) continue;
      if (thisTok === '#') {
        for (;;) {
          const c = source.get();
          if (c === null || c === '\n') break;
        }
        continue;
      }
    }

    if (thisTok[0] === '\\') {
      items.push(parseEscape(source, thisTok, state));
      state.globalFlagsOk = false;
      continue;
    }
    if (SPECIAL_CHARS.indexOf(thisTok) === -1) {
      items.push(new Literal(thisTok.codePointAt(0)));
      state.globalFlagsOk = false;
      continue;
    }
    switch (thisTok) {
      case '[': items.push(parseClass(source)); state.globalFlagsOk = false; break;
      case '*': case '+': case '?': case '{':
        parseRepeat(source, items, thisTok);
        state.globalFlagsOk = false;
        break;
      case '.': items.push(new Any()); state.globalFlagsOk = false; break;
      case '(': if (parseGroup(source, state, items, verbose, nested)) {
        state.globalFlagsOk = false;
      }
      break;
      case '^': items.push(new At('caret')); state.globalFlagsOk = false; break;
      case '$': items.push(new At('dollar')); state.globalFlagsOk = false; break;
      default: items.push(new Literal(thisTok.codePointAt(0))); state.globalFlagsOk = false; break;
    }
  }

  if (items.length === 1) return items[0];
  return new Sequence(items);
}

function parseClass(source) {
  const start = source.tell() - 1;
  const negate = source.match('^');
  const items = [];
  let sawItem = false;
  for (;;) {
    const thisTok = source.get();
    if (thisTok === null) {
      throw source.error('unterminated character set', source.tell() - start);
    }
    if (thisTok === ']' && sawItem) break;
    sawItem = true;

    let code1;
    if (thisTok[0] === '\\') {
      code1 = parseClassEscape(source, thisTok);
    } else {
      code1 = new Literal(thisTok.codePointAt(0));
    }

    if (source.match('-')) {
      const that = source.get();
      if (that === null) {
        throw source.error('unterminated character set', source.tell() - start);
      }
      if (that === ']') {
        items.push(code1);
        items.push(new Literal(0x2d));
        break;
      }
      let code2;
      if (that[0] === '\\') {
        code2 = parseClassEscape(source, that);
      } else {
        code2 = new Literal(that.codePointAt(0));
      }
      if (!(code1 instanceof Literal) || !(code2 instanceof Literal) || code2.cp < code1.cp) {
        const msg = 'bad character range ' + thisTok + '-' + that;
        throw source.error(msg, countCodePoints(thisTok) + 1 + countCodePoints(that));
      }
      items.push([RANGE, code1.cp, code2.cp]);
    } else {
      items.push(code1);
    }
  }
  return new CharSet(items, negate);
}

function parseRepeat(source, items, thisTok) {
  // here is the position after the quantifier token, as in CPython.
  const here = source.tell();
  let min;
  let max;
  if (thisTok === '?') {
    min = 0; max = 1;
  } else if (thisTok === '*') {
    min = 0; max = MAXREPEAT;
  } else if (thisTok === '+') {
    min = 1; max = MAXREPEAT;
  } else {
    // thisTok === '{'
    if (source.next === '}') {
      items.push(new Literal(0x7b));
      return;
    }
    const bracePos = here;
    let lo = '';
    let hi = '';
    while (source.next !== null && source.next.length === 1 && DIGITS.indexOf(source.next) !== -1) {
      lo += source.get();
    }
    if (source.match(',')) {
      while (source.next !== null && source.next.length === 1 && DIGITS.indexOf(source.next) !== -1) {
        hi += source.get();
      }
    } else {
      hi = lo;
    }
    if (!source.match('}')) {
      // Not a quantifier: a literal '{' and reparse from the next char.
      items.push(new Literal(0x7b));
      source.seek(bracePos);
      return;
    }
    min = 0;
    max = MAXREPEAT;
    if (lo !== '') {
      min = parseInt(lo, 10);
      if (min >= MAXREPEAT) throw new OverflowError('the repetition number is too large');
    }
    if (hi !== '') {
      max = parseInt(hi, 10);
      if (max >= MAXREPEAT) throw new OverflowError('the repetition number is too large');
      if (max < min) {
        throw source.error('min repeat greater than max repeat', source.tell() - bracePos);
      }
    }
  }

  const item = items.length ? items[items.length - 1] : null;
  if (item === null || item instanceof At) {
    throw source.error('nothing to repeat', source.tell() - here + thisTok.length);
  }
  if (item instanceof Repeat) {
    throw source.error('multiple repeat', source.tell() - here + thisTok.length);
  }
  let lazy = false;
  if (source.match('?')) lazy = true;
  items[items.length - 1] = new Repeat(item, min, max, lazy);
}

/**
 * Parse a group.  Appends the resulting node to items.  Global inline flag
 * groups consume characters but contribute no node.
 */
function parseGroup(source, state, items, verbose, nested) {
  const start = source.tell() - 1;

  const openGroup = (name) => {
    try {
      return state.opengroup(name);
    } catch (e) {
      if (e instanceof GroupNameError) {
        throw source.error(e.groupNameMessage, name === null ? 0 : countCodePoints(name) + 1);
      }
      throw e;
    }
  };

  if (!source.match('?')) {
    const index = openGroup(null);
    const child = parseSub(source, state, verbose, nested + 1);
    if (!source.match(')')) {
      throw source.error('missing ), unterminated subpattern', source.tell() - start);
    }
    state.closegroup(index, child);
    items.push(new Group(index, null, child, 0, 0));
    return true;
  }

  let char = source.get();
  if (char === null) throw source.error('unexpected end of pattern');

  if (char === 'P') {
    if (source.match('<')) {
      const name = source.getuntil('>', 'group name');
      checkGroupName(source, name, 1);
      const index = openGroup(name);
      const child = parseSub(source, state, verbose, nested + 1);
      if (!source.match(')')) {
        throw source.error('missing ), unterminated subpattern', source.tell() - start);
      }
      state.closegroup(index, child);
      items.push(new Group(index, name, child, 0, 0));
      return true;
    }
    if (source.match('=')) {
      const name = source.getuntil(')', 'group name');
      checkGroupName(source, name, 1);
      if (!state.groupdict.has(name)) {
        throw source.error('unknown group name ' + pyRepr(name), countCodePoints(name) + 1);
      }
      const gid = state.groupdict.get(name);
      if (!state.checkgroup(gid)) {
        throw source.error('cannot refer to an open group', countCodePoints(name) + 1);
      }
      state.checklookbehindgroup(gid, source);
      items.push(new GroupRef(gid));
      return true;
    }
    const bad = source.get();
    if (bad === null) throw source.error('unexpected end of pattern');
    throw source.error('unknown extension ?P' + bad, countCodePoints(bad) + 2);
  }
  if (char === ':') {
    const child = parseSub(source, state, verbose, nested + 1);
    if (!source.match(')')) {
      throw source.error('missing ), unterminated subpattern', source.tell() - start);
    }
    items.push(new Group(null, null, child, 0, 0));
    return true;
  }
  if (char === '#') {
    for (;;) {
      if (source.next === null) {
        throw source.error('missing ), unterminated comment', source.tell() - start);
      }
      if (source.get() === ')') break;
    }
    return;
  }
  if (char === '=' || char === '!') {
    const child = parseSub(source, state, verbose, nested + 1);
    if (!source.match(')')) {
      throw source.error('missing ), unterminated subpattern', source.tell() - start);
    }
    items.push(new Assertion(char, child));
    return true;
  }
  if (char === '<') {
    const char2 = source.get();
    if (char2 === null) throw source.error('unexpected end of pattern');
    if (char2 !== '=' && char2 !== '!') {
      throw source.error('unknown extension ?<' + char2, countCodePoints(char2) + 2);
    }
    // Lookbehind: groups opened from here on cannot be referenced.
    const outerLookbehind = state.lookbehindGroups;
    if (outerLookbehind === null) {
      state.lookbehindGroups = state.groups;
    }
    const child = parseSub(source, state, verbose, nested + 1);
    if (outerLookbehind === null) {
      state.lookbehindGroups = null;
    }
    if (!source.match(')')) {
      throw source.error('missing ), unterminated subpattern', source.tell() - start);
    }
    items.push(new Assertion('<' + char2, child));
    return;
  }
  if (char === '(') {
    // Conditional backreference group: (?(group)yes|no)
    const condname = source.getuntil(')', 'group name');
    let condgroup;
    if (isIdentifier(condname)) {
      checkGroupName(source, condname, 1);
      if (!state.groupdict.has(condname)) {
        throw source.error('unknown group name ' + pyRepr(condname), countCodePoints(condname) + 1);
      }
      condgroup = state.groupdict.get(condname);
    } else {
      // CPython parses the name with int(); a failure becomes a bad name.
      let parsed = null;
      try {
        parsed = pyInt(condname);
      } catch (e) {
        if (!(e instanceof ValueError)) throw e;
      }
      if (parsed === null || parsed < 0n) {
        throw source.error('bad character in group name ' + pyRepr(condname), countCodePoints(condname) + 1);
      }
      if (parsed > 0xffffffffn) {
        throw new OverflowError('Python int too large to convert to C int');
      }
      condgroup = Number(parsed);
      if (condgroup === 0) {
        throw source.error('bad group number', countCodePoints(condname) + 1);
      }
      if (condgroup >= MAXGROUPS) {
        throw source.error('invalid group reference ' + condgroup, countCodePoints(condname) + 1);
      }
      if (!state.grouprefpos.has(condgroup)) {
        state.grouprefpos.set(condgroup, source.tell() - countCodePoints(condname) - 1);
      }
    }
    state.checklookbehindgroup(condgroup, source);
    const yes = parseBranch(source, state, verbose, nested + 1);
    let no = null;
    if (source.match('|')) {
      no = parseBranch(source, state, verbose, nested + 1);
      if (source.next === '|') {
        throw source.error('conditional backref with more than two branches');
      }
    }
    if (!source.match(')')) {
      throw source.error('missing ), unterminated subpattern', source.tell() - start);
    }
    items.push(new Condition(condgroup, yes, no));
    return true;
  }
  if (char === '>') {
    // Atomic groups are a Python 3.11 extension.
    throw source.error('unknown extension ?>', 2);
  }
  if (FLAGS[char] !== undefined || char === '-') {
    const flags = parseInlineFlags(source, state, char);
    if (flags === null) {
      // Global flags apply to the whole pattern, but only at the start.
      if (nested > 1 || !state.globalFlagsOk) {
        throw source.error('global flags not at the start of the expression',
          source.tell() - start);
      }
      return false;
    }
    const addFlags = flags[0];
    const delFlags = flags[1];
    const subVerbose = ((verbose || (addFlags & VERBOSE)) !== 0) && !(delFlags & VERBOSE);
    const child = parseSub(source, state, subVerbose, nested + 1);
    if (!source.match(')')) {
      throw source.error('missing ), unterminated subpattern', source.tell() - start);
    }
    items.push(new Group(null, null, child, addFlags, delFlags));
    return true;
  }
  throw source.error('unknown extension ?' + char, countCodePoints(char) + 1);
}

/** Parse inline flags; returns [addFlags, delFlags] or null for global flags. */
function parseInlineFlags(source, state, char) {
  let addFlags = 0;
  let delFlags = 0;
  if (char !== '-') {
    for (;;) {
      const flag = FLAGS[char];
      if (char === 'L') {
        throw source.error("bad inline flags: cannot use 'L' flag with a str pattern");
      }
      addFlags |= flag;
      if ((flag & TYPE_FLAGS) !== 0 && (addFlags & TYPE_FLAGS) !== flag) {
        throw source.error("bad inline flags: flags 'a', 'u' and 'L' are incompatible");
      }
      char = source.get();
      if (char === null) throw source.error('missing -, : or )');
      if (char === ')' || char === '-' || char === ':') break;
      if (FLAGS[char] === undefined) {
        const msg = IS_ASCII_LETTER.test(char) ? 'unknown flag' : 'missing -, : or )';
        throw source.error(msg, char.length);
      }
    }
  }
  if (char === ')') {
    state.flags |= addFlags;
    return null;
  }
  if (addFlags & GLOBAL_FLAGS) {
    throw source.error('bad inline flags: cannot turn on global flag', 1);
  }
  if (char === '-') {
    char = source.get();
    if (char === null) throw source.error('missing flag');
    if (FLAGS[char] === undefined) {
      const msg = IS_ASCII_LETTER.test(char) ? 'unknown flag' : 'missing flag';
      throw source.error(msg, char.length);
    }
    for (;;) {
      const flag = FLAGS[char];
      if ((flag & TYPE_FLAGS) !== 0) {
        throw source.error("bad inline flags: cannot turn off flags 'a', 'u' and 'L'");
      }
      delFlags |= flag;
      char = source.get();
      if (char === null) throw source.error('missing :');
      if (char === ':') break;
      if (FLAGS[char] === undefined) {
        const msg = IS_ASCII_LETTER.test(char) ? 'unknown flag' : 'missing :';
        throw source.error(msg, char.length);
      }
    }
  }
  if ((addFlags & delFlags) !== 0) {
    throw source.error('bad inline flags: flag turned on and off', 1);
  }
  return [addFlags, delFlags];
}

// Python's str.isidentifier() for group names (UAX #31 identifier syntax).
const ID_START = /^[\p{L}\p{Nl}\u1885\u1886\u2118\u212e\u309b\u309c$_]$/u;
const ID_CONTINUE = /^[\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}\u1885\u1886\u2118\u212e\u309b\u309c\u00b7\u0387\u1369-\u1371\u19da$_\u200c\u200d]$/u;

function isIdentifier(name) {
  if (name === '') return false;
  const chars = [...name];
  if (!ID_START.test(chars[0])) return false;
  for (let i = 1; i < chars.length; i++) {
    if (!ID_CONTINUE.test(chars[i])) return false;
  }
  return true;
}

function checkGroupName(source, name, offset) {
  if (!isIdentifier(name)) {
    throw source.error("bad character in group name '" + name + "'", countCodePoints(name) + offset);
  }
}

/**
 * Parse a whole pattern.  Returns { ast, state, source }.
 */
function parsePattern(pattern, flags) {
  const source = new Tokenizer(pattern);
  const state = new State();
  state.flags = flags;
  const verbose = (flags & VERBOSE) !== 0;
  const ast = parseSub(source, state, verbose, 0);
  if (source.next !== null) {
    // A ')' that closes nothing.
    throw source.error('unbalanced parenthesis');
  }
  // CPython validates the flag combination after parsing (fix_flags).
  if ((state.flags & ASCII) !== 0 && (state.flags & UNICODE) !== 0) {
    throw new ValueError('ASCII and UNICODE flags are incompatible');
  }
  if ((state.flags & LOCALE) !== 0) {
    throw new ValueError('cannot use LOCALE flag with a str pattern');
  }
  // Group references used by conditionals are validated against the total
  // number of groups, exactly as CPython does after parsing.
  for (const [group, pos] of state.grouprefpos) {
    if (group >= state.groups) {
      throw new RegexError('invalid group reference ' + group, pattern, pos);
    }
  }
  // A str pattern uses Unicode matching unless the ASCII flag is set.
  if ((state.flags & ASCII) === 0) {
    state.flags |= UNICODE;
  }
  return { ast, state };
}

// ---------------------------------------------------------------------------
// Width of a subpattern, used for lookbehind validation
// ---------------------------------------------------------------------------

function widthOf(node, state) {
  // The [lo, hi] width of a subpattern, as CPython's SubPattern.getwidth
  // computes it.  An unbounded repeat leaves hi astronomically large rather
  // than unknown, and a repeat of a zero width item is zero width.
  if (node instanceof Sequence) {
    let lo = 0;
    let hi = 0;
    for (const item of node.items) {
      const w = widthOf(item, state);
      lo += w[0];
      hi += w[1];
    }
    return [lo, hi];
  }
  if (node instanceof Alternation) {
    let lo = MAXREPEAT - 1;
    let hi = 0;
    for (const branch of node.branches) {
      const w = widthOf(branch, state);
      lo = Math.min(lo, w[0]);
      hi = Math.max(hi, w[1]);
    }
    return [lo, hi];
  }
  if (node instanceof Literal || node instanceof Category || node instanceof CharSet ||
      node instanceof Any) {
    return [1, 1];
  }
  if (node instanceof Group) return widthOf(node.child, state);
  if (node instanceof Assertion || node instanceof At) return [0, 0];
  if (node instanceof GroupRef) return state.groupwidths[node.index] || [0, 0];
  if (node instanceof Condition) {
    let [lo, hi] = widthOf(node.yes, state);
    if (node.no !== null) {
      const no = widthOf(node.no, state);
      lo = Math.min(lo, no[0]);
      hi = Math.max(hi, no[1]);
    } else {
      lo = 0;
    }
    return [lo, hi];
  }
  if (node instanceof Repeat) {
    const w = widthOf(node.child, state);
    return [w[0] * node.min, w[1] * node.max];
  }
  return [0, 0];
}

module.exports = {
  parsePattern, Tokenizer, State, RegexError, OverflowError,
  Sequence, Alternation, Literal, Category, CharSet, Any, At, Repeat, Group,
  Assertion, GroupRef, Condition, RANGE, MAXREPEAT, MAXGROUPS, widthOf,
  IGNORECASE, MULTILINE, DOTALL, VERBOSE, ASCII, UNICODE, LOCALE, DEBUG, GLOBAL_FLAGS,
};
