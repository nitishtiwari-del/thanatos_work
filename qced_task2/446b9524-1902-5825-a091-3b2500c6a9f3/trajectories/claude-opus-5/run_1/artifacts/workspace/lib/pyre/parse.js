'use strict';

/**
 * A port of CPython 3.9's sre parser: it reads a Python pattern with the
 * same control flow as the original and reports invalid patterns with the
 * same re.error message and position.
 */

const { ReError, PythonError } = require('../errors');
const { codePoints, repr } = require('../pystr');

const MAXREPEAT = 4294967295;
const MAXGROUPS = 2147483647;
const MAXCODEPOINT = 0x10ffff;

const FLAG = {
  TEMPLATE: 1,
  IGNORECASE: 2,
  LOCALE: 4,
  MULTILINE: 8,
  DOTALL: 16,
  UNICODE: 32,
  VERBOSE: 64,
  DEBUG: 128,
  ASCII: 256,
};
const FLAG_CHARS = {
  i: FLAG.IGNORECASE,
  L: FLAG.LOCALE,
  m: FLAG.MULTILINE,
  s: FLAG.DOTALL,
  x: FLAG.VERBOSE,
  a: FLAG.ASCII,
  t: FLAG.TEMPLATE,
  u: FLAG.UNICODE,
};
const TYPE_FLAGS = FLAG.ASCII | FLAG.LOCALE | FLAG.UNICODE;
const GLOBAL_FLAGS = FLAG.DEBUG | FLAG.TEMPLATE;

const SPECIAL_CHARS = '.\\[{()*+?^$|';
const REPEAT_CHARS = '*+?{';
const DIGITS = new Set('0123456789');
const OCTDIGITS = new Set('01234567');
const HEXDIGITS = new Set('0123456789abcdefABCDEF');
const ASCIILETTERS = new Set('abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ');
const WHITESPACE = new Set(' \t\n\r\v\f');

const ESCAPES = {
  '\\a': 0x07,
  '\\b': 0x08,
  '\\f': 0x0c,
  '\\n': 0x0a,
  '\\r': 0x0d,
  '\\t': 0x09,
  '\\v': 0x0b,
  '\\\\': 0x5c,
};

const CATEGORIES = {
  '\\A': { type: 'at', kind: 'beginning_string' },
  '\\b': { type: 'at', kind: 'boundary' },
  '\\B': { type: 'at', kind: 'non_boundary' },
  '\\d': { type: 'in', items: [{ type: 'category', name: 'digit' }] },
  '\\D': { type: 'in', items: [{ type: 'category', name: 'not_digit' }] },
  '\\s': { type: 'in', items: [{ type: 'category', name: 'space' }] },
  '\\S': { type: 'in', items: [{ type: 'category', name: 'not_space' }] },
  '\\w': { type: 'in', items: [{ type: 'category', name: 'word' }] },
  '\\W': { type: 'in', items: [{ type: 'category', name: 'not_word' }] },
  '\\Z': { type: 'at', kind: 'end_string' },
};

const IDENTIFIER = /^[\p{ID_Start}_][\p{ID_Continue}]*$/u;

function isIdentifier(name) {
  return IDENTIFIER.test(name);
}

// ---------------------------------------------------------------------------
// Tokenizer and parser state, ported from CPython's sre_parse
// ---------------------------------------------------------------------------

class Tokenizer {
  constructor(string) {
    this.string = string;
    this.chars = codePoints(string);
    this.index = 0;
    this.next = null;
    this.advance();
  }

  advance() {
    let index = this.index;
    let char = this.chars[index];
    if (char === undefined) {
      this.next = null;
      return;
    }
    if (char === '\\') {
      index += 1;
      const escaped = this.chars[index];
      if (escaped === undefined) {
        throw new ReError('bad escape (end of pattern)', this.string, this.chars.length - 1);
      }
      char += escaped;
    }
    this.index = index + 1;
    this.next = char;
  }

  match(char) {
    if (char === this.next) {
      this.advance();
      return true;
    }
    return false;
  }

  get() {
    const current = this.next;
    this.advance();
    return current;
  }

  getwhile(n, charset) {
    let result = '';
    for (let i = 0; i < n; i += 1) {
      const c = this.next;
      if (c === null || !charset.has(c)) {
        break;
      }
      result += c;
      this.advance();
    }
    return result;
  }

  getuntil(terminator, name) {
    let result = '';
    for (;;) {
      const c = this.get();
      if (c === null) {
        if (!result) {
          throw this.error('missing ' + name);
        }
        throw this.error(`missing ${terminator}, unterminated name`, codePoints(result).length);
      }
      if (c === terminator) {
        if (!result) {
          throw this.error('missing ' + name, 1);
        }
        break;
      }
      result += c;
    }
    return result;
  }

  tell() {
    return this.index - (this.next === null ? 0 : codePoints(this.next).length);
  }

  seek(index) {
    this.index = index;
    this.advance();
  }

  error(msg, offset = 0) {
    return new ReError(msg, this.string, this.tell() - offset);
  }
}

class State {
  constructor() {
    this.flags = 0;
    this.groupdict = new Map();
    this.groupwidths = [null]; // group 0
    this.lookbehindgroups = null;
    this.scopedIgnorecase = false;
  }

  get groups() {
    return this.groupwidths.length;
  }

  opengroup(name = null) {
    const gid = this.groups;
    this.groupwidths.push(null);
    if (this.groups > MAXGROUPS) {
      throw new ReError('too many groups');
    }
    if (name !== null) {
      const ogid = this.groupdict.get(name);
      if (ogid !== undefined) {
        throw new ReError(
          `redefinition of group name ${repr(name)} as group ${gid}; was group ${ogid}`
        );
      }
      this.groupdict.set(name, gid);
    }
    return gid;
  }

  closegroup(gid, p) {
    this.groupwidths[gid] = getWidth(p);
  }

  checkgroup(gid) {
    return gid < this.groups && this.groupwidths[gid] !== null;
  }

  checklookbehindgroup(gid, source) {
    if (this.lookbehindgroups !== null) {
      if (!this.checkgroup(gid)) {
        throw source.error('cannot refer to an open group');
      }
      if (gid >= this.lookbehindgroups) {
        throw source.error('cannot refer to group defined in the same lookbehind subpattern');
      }
    }
  }
}

/** The (min, max) number of characters a subpattern can match. */
function getWidth(nodes) {
  let lo = 0;
  let hi = 0;
  for (const node of nodes) {
    switch (node.type) {
      case 'branch': {
        let i = MAXREPEAT - 1;
        let j = 0;
        for (const item of node.items) {
          const [l, h] = getWidth(item);
          i = Math.min(i, l);
          j = Math.max(j, h);
        }
        lo += i;
        hi += j;
        break;
      }
      case 'subpattern': {
        const [i, j] = getWidth(node.p);
        lo += i;
        hi += j;
        break;
      }
      case 'max_repeat':
      case 'min_repeat': {
        const [i, j] = getWidth(node.item);
        lo += i * node.min;
        hi += j * node.max;
        break;
      }
      case 'literal':
      case 'any':
      case 'in':
        lo += 1;
        hi += 1;
        break;
      case 'groupref': {
        const width = node.width;
        lo += width[0];
        hi += width[1];
        break;
      }
      case 'groupref_exists': {
        const [i, j] = getWidth(node.itemYes);
        if (node.itemNo !== null) {
          const [l, h] = getWidth(node.itemNo);
          lo += Math.min(i, l);
          hi += Math.max(j, h);
        } else {
          hi += j;
        }
        break;
      }
      default:
        break; // assertions and anchors are zero width
    }
  }
  return [Math.min(lo, MAXREPEAT - 1), Math.min(hi, MAXREPEAT)];
}

function classEscape(source, escape) {
  // handle escape code inside character class
  if (escape in ESCAPES) {
    return { type: 'literal', ch: ESCAPES[escape] };
  }
  const category = CATEGORIES[escape];
  if (category && category.type === 'in') {
    return category;
  }
  return parseCharacterEscape(source, escape, null);
}

function escapeTooShort(source, escape) {
  throw source.error(`incomplete escape ${escape}`, codePoints(escape).length);
}

/**
 * The part of Python's escape handling that is shared by expressions and
 * character classes: \x, \u, \U, \N{...}, octal escapes and single characters.
 * `state` is null inside a character class, where group references are not
 * allowed.
 */
function parseCharacterEscape(source, escape, state) {
  const c = codePoints(escape)[1] ?? '';
  if (c === 'x') {
    escape += source.getwhile(2, HEXDIGITS);
    if (escape.length !== 4) {
      escapeTooShort(source, escape);
    }
    return { type: 'literal', ch: parseInt(escape.slice(2), 16) };
  }
  if (c === 'u') {
    escape += source.getwhile(4, HEXDIGITS);
    if (escape.length !== 6) {
      escapeTooShort(source, escape);
    }
    return { type: 'literal', ch: parseInt(escape.slice(2), 16) };
  }
  if (c === 'U') {
    escape += source.getwhile(8, HEXDIGITS);
    if (escape.length !== 10) {
      escapeTooShort(source, escape);
    }
    const ch = parseInt(escape.slice(2), 16);
    if (ch > MAXCODEPOINT) {
      throw source.error(`bad escape ${escape}`, codePoints(escape).length);
    }
    return { type: 'literal', ch };
  }
  if (c === 'N') {
    if (!source.match('{')) {
      throw source.error('missing {');
    }
    const charname = source.getuntil('}', 'character name');
    throw source.error(
      `undefined character name ${repr(charname)}`,
      codePoints(charname).length + 4
    );
  }
  if (state === null && OCTDIGITS.has(c)) {
    // octal escape (up to three digits)
    escape += source.getwhile(2, OCTDIGITS);
    const ch = parseInt(escape.slice(1), 8);
    if (ch > 0o377) {
      throw source.error(
        `octal escape value ${escape} outside of range 0-0o377`,
        codePoints(escape).length
      );
    }
    return { type: 'literal', ch };
  }
  if (state !== null && c === '0') {
    escape += source.getwhile(2, OCTDIGITS);
    return { type: 'literal', ch: parseInt(escape.slice(1), 8) };
  }
  if (DIGITS.has(c)) {
    if (state === null) {
      throw source.error(`bad escape ${escape}`, codePoints(escape).length);
    }
    // octal escape *or* decimal group reference (sigh)
    if (source.next !== null && DIGITS.has(source.next)) {
      escape += source.get();
      if (
        OCTDIGITS.has(escape[1]) &&
        OCTDIGITS.has(escape[2]) &&
        source.next !== null &&
        OCTDIGITS.has(source.next)
      ) {
        // got three octal digits; this is an octal escape
        escape += source.get();
        const ch = parseInt(escape.slice(1), 8);
        if (ch > 0o377) {
          throw source.error(
            `octal escape value ${escape} outside of range 0-0o377`,
            codePoints(escape).length
          );
        }
        return { type: 'literal', ch };
      }
    }
    // not an octal escape, so this is a group reference
    const group = parseInt(escape.slice(1), 10);
    if (group < state.groups) {
      if (!state.checkgroup(group)) {
        throw source.error('cannot refer to an open group', codePoints(escape).length);
      }
      state.checklookbehindgroup(group, source);
      return { type: 'groupref', group, width: state.groupwidths[group] };
    }
    throw source.error(`invalid group reference ${group}`, codePoints(escape).length - 1);
  }
  const chars = codePoints(escape);
  if (chars.length === 2) {
    if (ASCIILETTERS.has(c)) {
      throw source.error(`bad escape ${escape}`, 2);
    }
    return { type: 'literal', ch: chars[1].codePointAt(0) };
  }
  throw source.error(`bad escape ${escape}`, chars.length);
}

function expressionEscape(source, escape, state) {
  // handle escape code in expression
  const category = CATEGORIES[escape];
  if (category) {
    return category;
  }
  if (escape in ESCAPES) {
    return { type: 'literal', ch: ESCAPES[escape] };
  }
  return parseCharacterEscape(source, escape, state);
}

function parseSub(source, state, verbose, nested) {
  // parse an alternation: a|b|c
  const items = [];
  for (;;) {
    items.push(parseSeq(source, state, verbose, nested + 1));
    if (!source.match('|')) {
      break;
    }
    if (!nested) {
      verbose = state.flags & FLAG.VERBOSE;
    }
  }
  if (items.length === 1) {
    return items[0];
  }
  return [{ type: 'branch', items }];
}

function parseSeq(source, state, verbose, nested) {
  // parse a simple pattern
  const subpattern = [];

  for (;;) {
    let this_ = source.next;
    if (this_ === null) {
      break; // end of pattern
    }
    if (this_ === '|' || this_ === ')') {
      break; // end of subpattern
    }
    source.get();

    if (verbose) {
      // skip whitespace and comments
      if (WHITESPACE.has(this_)) {
        continue;
      }
      if (this_ === '#') {
        for (;;) {
          const c = source.get();
          if (c === null || c === '\n') {
            break;
          }
        }
        continue;
      }
    }

    if (this_[0] === '\\') {
      subpattern.push(expressionEscape(source, this_, state));
    } else if (!SPECIAL_CHARS.includes(this_)) {
      subpattern.push({ type: 'literal', ch: this_.codePointAt(0) });
    } else if (this_ === '[') {
      const here = source.tell() - 1;
      // character set
      const set = [];
      const negate = source.match('^');
      for (;;) {
        this_ = source.get();
        if (this_ === null) {
          throw source.error('unterminated character set', source.tell() - here);
        }
        if (this_ === ']' && set.length) {
          break;
        }
        let code1;
        if (this_[0] === '\\') {
          code1 = classEscape(source, this_);
        } else {
          code1 = { type: 'literal', ch: this_.codePointAt(0) };
        }
        if (source.match('-')) {
          // potential range
          const that = source.get();
          if (that === null) {
            throw source.error('unterminated character set', source.tell() - here);
          }
          if (that === ']') {
            if (code1.type === 'in') {
              code1 = code1.items[0];
            }
            set.push(code1);
            set.push({ type: 'literal', ch: 0x2d });
            break;
          }
          let code2;
          if (that[0] === '\\') {
            code2 = classEscape(source, that);
          } else {
            code2 = { type: 'literal', ch: that.codePointAt(0) };
          }
          if (code1.type !== 'literal' || code2.type !== 'literal') {
            throw source.error(
              `bad character range ${this_}-${that}`,
              codePoints(this_).length + 1 + codePoints(that).length
            );
          }
          const lo = code1.ch;
          const hi = code2.ch;
          if (hi < lo) {
            throw source.error(
              `bad character range ${this_}-${that}`,
              codePoints(this_).length + 1 + codePoints(that).length
            );
          }
          set.push({ type: 'range', lo, hi });
        } else {
          if (code1.type === 'in') {
            code1 = code1.items[0];
          }
          set.push(code1);
        }
      }

      if (negate) {
        set.unshift({ type: 'negate' });
      }
      subpattern.push({ type: 'in', items: set });
    } else if (REPEAT_CHARS.includes(this_)) {
      // repeat previous item
      const here = source.tell();
      let min = 0;
      let max = MAXREPEAT;
      if (this_ === '?') {
        min = 0;
        max = 1;
      } else if (this_ === '*') {
        min = 0;
        max = MAXREPEAT;
      } else if (this_ === '+') {
        min = 1;
        max = MAXREPEAT;
      } else {
        // this_ === '{'
        if (source.next === '}') {
          subpattern.push({ type: 'literal', ch: this_.codePointAt(0) });
          continue;
        }
        let lo = '';
        let hi = '';
        while (source.next !== null && DIGITS.has(source.next)) {
          lo += source.get();
        }
        if (source.match(',')) {
          while (source.next !== null && DIGITS.has(source.next)) {
            hi += source.get();
          }
        } else {
          hi = lo;
        }
        if (!source.match('}')) {
          subpattern.push({ type: 'literal', ch: this_.codePointAt(0) });
          source.seek(here);
          continue;
        }
        if (lo) {
          min = parseInt(lo, 10);
          if (min >= MAXREPEAT) {
            throw new PythonError('OverflowError', 'the repetition number is too large');
          }
        }
        if (hi) {
          max = parseInt(hi, 10);
          if (max >= MAXREPEAT) {
            throw new PythonError('OverflowError', 'the repetition number is too large');
          }
          if (max < min) {
            throw source.error('min repeat greater than max repeat', source.tell() - here);
          }
        }
      }
      // figure out which item to repeat
      const last = subpattern.length ? subpattern[subpattern.length - 1] : null;
      if (last === null || last.type === 'at') {
        throw source.error('nothing to repeat', source.tell() - here + this_.length);
      }
      if (last.type === 'max_repeat' || last.type === 'min_repeat') {
        throw source.error('multiple repeat', source.tell() - here + this_.length);
      }
      let item = [last];
      if (last.type === 'subpattern' && last.group === null && !last.addFlags && !last.delFlags) {
        item = last.p;
      }
      const repeat = source.match('?') ? 'min_repeat' : 'max_repeat';
      subpattern[subpattern.length - 1] = { type: repeat, min, max, item };
    } else if (this_ === '.') {
      subpattern.push({ type: 'any' });
    } else if (this_ === '(') {
      const start = source.tell() - 1;
      let capture = true;
      let name = null;
      let addFlags = 0;
      let delFlags = 0;
      if (source.match('?')) {
        // options
        let char = source.get();
        if (char === null) {
          throw source.error('unexpected end of pattern');
        }
        if (char === 'P') {
          // python extensions
          if (source.match('<')) {
            // named group: skip forward to end of name
            name = source.getuntil('>', 'group name');
            if (!isIdentifier(name)) {
              throw source.error(
                `bad character in group name ${repr(name)}`,
                codePoints(name).length + 1
              );
            }
          } else if (source.match('=')) {
            // named backreference
            name = source.getuntil(')', 'group name');
            if (!isIdentifier(name)) {
              throw source.error(
                `bad character in group name ${repr(name)}`,
                codePoints(name).length + 1
              );
            }
            const gid = state.groupdict.get(name);
            if (gid === undefined) {
              throw source.error(
                `unknown group name ${repr(name)}`,
                codePoints(name).length + 1
              );
            }
            if (!state.checkgroup(gid)) {
              throw source.error('cannot refer to an open group', codePoints(name).length + 1);
            }
            state.checklookbehindgroup(gid, source);
            subpattern.push({ type: 'groupref', group: gid, width: state.groupwidths[gid] });
            continue;
          } else {
            char = source.get();
            if (char === null) {
              throw source.error('unexpected end of pattern');
            }
            throw source.error('unknown extension ?P' + char, codePoints(char).length + 2);
          }
        } else if (char === ':') {
          // non-capturing group
          capture = false;
        } else if (char === '#') {
          // comment
          for (;;) {
            if (source.next === null) {
              throw source.error('missing ), unterminated comment', source.tell() - start);
            }
            if (source.get() === ')') {
              break;
            }
          }
          continue;
        } else if (char === '=' || char === '!' || char === '<') {
          // lookahead assertions
          let dir = 1;
          let lookbehindgroups;
          if (char === '<') {
            char = source.get();
            if (char === null) {
              throw source.error('unexpected end of pattern');
            }
            if (char !== '=' && char !== '!') {
              throw source.error('unknown extension ?<' + char, codePoints(char).length + 2);
            }
            dir = -1; // lookbehind
            lookbehindgroups = state.lookbehindgroups;
            if (lookbehindgroups === null) {
              state.lookbehindgroups = state.groups;
            }
          }
          const p = parseSub(source, state, verbose, nested + 1);
          if (dir < 0 && lookbehindgroups === null) {
            state.lookbehindgroups = null;
          }
          if (!source.match(')')) {
            throw source.error('missing ), unterminated subpattern', source.tell() - start);
          }
          subpattern.push({ type: char === '=' ? 'assert' : 'assert_not', dir, p });
          continue;
        } else if (char === '(') {
          // conditional backreference group
          const condname = source.getuntil(')', 'group name');
          let condgroup;
          if (isIdentifier(condname)) {
            condgroup = state.groupdict.get(condname);
            if (condgroup === undefined) {
              throw source.error(
                `unknown group name ${repr(condname)}`,
                codePoints(condname).length + 1
              );
            }
          } else {
            if (!/^[0-9]+$/.test(condname)) {
              throw source.error(
                `bad character in group name ${repr(condname)}`,
                codePoints(condname).length + 1
              );
            }
            condgroup = parseInt(condname, 10);
            if (!condgroup) {
              throw source.error('bad group number', codePoints(condname).length + 1);
            }
            if (condgroup >= MAXGROUPS) {
              throw source.error(
                `invalid group reference ${condgroup}`,
                codePoints(condname).length + 1
              );
            }
          }
          state.checklookbehindgroup(condgroup, source);
          const itemYes = parseSeq(source, state, verbose, nested + 1);
          let itemNo = null;
          if (source.match('|')) {
            itemNo = parseSeq(source, state, verbose, nested + 1);
            if (source.next === '|') {
              throw source.error('conditional backref with more than two branches');
            }
          }
          if (!source.match(')')) {
            throw source.error('missing ), unterminated subpattern', source.tell() - start);
          }
          subpattern.push({ type: 'groupref_exists', condgroup, itemYes, itemNo });
          continue;
        } else if (char in FLAG_CHARS || char === '-') {
          // flags
          const flags = parseFlags(source, state, char);
          if (flags === null) {
            // global flags
            verbose = state.flags & FLAG.VERBOSE;
            continue;
          }
          [addFlags, delFlags] = flags;
          if ((addFlags | delFlags) & FLAG.IGNORECASE) {
            state.scopedIgnorecase = true;
          }
          capture = false;
        } else {
          throw source.error('unknown extension ?' + char, codePoints(char).length + 1);
        }
      }

      // parse group contents
      let group = null;
      if (capture) {
        try {
          group = state.opengroup(name);
        } catch (err) {
          if (err instanceof ReError) {
            throw source.error(err.msg, codePoints(name).length + 1);
          }
          throw err;
        }
      }
      const subVerbose =
        (verbose || addFlags & FLAG.VERBOSE) && !(delFlags & FLAG.VERBOSE);
      const p = parseSub(source, state, subVerbose, nested + 1);
      if (!source.match(')')) {
        throw source.error('missing ), unterminated subpattern', source.tell() - start);
      }
      if (group !== null) {
        state.closegroup(group, p);
      }
      subpattern.push({ type: 'subpattern', group, addFlags, delFlags, p });
    } else if (this_ === '^') {
      subpattern.push({ type: 'at', kind: 'beginning' });
    } else if (this_ === '$') {
      subpattern.push({ type: 'at', kind: 'end' });
    }
  }

  return subpattern;
}

function parseFlags(source, state, char) {
  let addFlags = 0;
  let delFlags = 0;
  if (char !== '-') {
    for (;;) {
      const flag = FLAG_CHARS[char];
      if (char === 'L') {
        throw source.error("bad inline flags: cannot use 'L' flag with a str pattern");
      }
      addFlags |= flag;
      if (flag & TYPE_FLAGS && (addFlags & TYPE_FLAGS) !== flag) {
        throw source.error("bad inline flags: flags 'a', 'u' and 'L' are incompatible");
      }
      char = source.get();
      if (char === null) {
        throw source.error('missing -, : or )');
      }
      if (char === ')' || char === '-' || char === ':') {
        break;
      }
      if (!(char in FLAG_CHARS)) {
        const msg = /^\p{L}$/u.test(char) ? 'unknown flag' : 'missing -, : or )';
        throw source.error(msg, codePoints(char).length);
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
    if (char === null) {
      throw source.error('missing flag');
    }
    if (!(char in FLAG_CHARS)) {
      const msg = /^\p{L}$/u.test(char) ? 'unknown flag' : 'missing flag';
      throw source.error(msg, codePoints(char).length);
    }
    for (;;) {
      const flag = FLAG_CHARS[char];
      if (flag & TYPE_FLAGS) {
        throw source.error("bad inline flags: cannot turn off flags 'a', 'u' and 'L'");
      }
      delFlags |= flag;
      char = source.get();
      if (char === null) {
        throw source.error('missing :');
      }
      if (char === ':') {
        break;
      }
      if (!(char in FLAG_CHARS)) {
        const msg = /^\p{L}$/u.test(char) ? 'unknown flag' : 'missing :';
        throw source.error(msg, codePoints(char).length);
      }
    }
  }
  if (delFlags & GLOBAL_FLAGS) {
    throw source.error('bad inline flags: cannot turn off global flag', 1);
  }
  if (addFlags & delFlags) {
    throw source.error('bad inline flags: flag turned on and off', 1);
  }
  return [addFlags, delFlags];
}

function fixFlags(flags) {
  // Check and fix flags according to the type of pattern (always str here)
  if (flags & FLAG.LOCALE) {
    throw new PythonError('ValueError', 'cannot use LOCALE flag with a str pattern');
  }
  if (!(flags & FLAG.ASCII)) {
    return flags | FLAG.UNICODE;
  }
  if (flags & FLAG.UNICODE) {
    throw new PythonError('ValueError', 'ASCII and UNICODE flags are incompatible');
  }
  return flags;
}
/** Parse a Python pattern into a tree of nodes plus the parser state. */
function parse(pattern, flags = 0) {
  const source = new Tokenizer(pattern);
  const state = new State();
  state.flags = flags;

  const nodes = parseSub(source, state, flags & FLAG.VERBOSE, 0);
  state.flags = fixFlags(state.flags);
  if (source.next !== null) {
    throw source.error('unbalanced parenthesis');
  }
  return { nodes, state };
}

module.exports = { FLAG, MAXREPEAT, MAXCODEPOINT, getWidth, parse };
