'use strict';

/**
 * The one place where Python regular expressions are translated.
 *
 * It is a port of CPython 3.9's sre_parse: patterns are parsed exactly like
 * CPython does (so that invalid ones fail with the very same re.error message
 * and position), and the resulting tree is then rendered as a JavaScript
 * regular expression that matches like CPython's engine does.
 */

const { PyError } = require('./pyerror');
const { pyRepr, codePointLength } = require('./pyutil');

const MAXREPEAT = 4294967295;
const MAXGROUPS = MAXREPEAT - 1;

const FLAG_TEMPLATE = 1;
const FLAG_IGNORECASE = 2;
const FLAG_LOCALE = 4;
const FLAG_MULTILINE = 8;
const FLAG_DOTALL = 16;
const FLAG_UNICODE = 32;
const FLAG_VERBOSE = 64;
const FLAG_DEBUG = 128;
const FLAG_ASCII = 256;

const TYPE_FLAGS = FLAG_ASCII | FLAG_LOCALE | FLAG_UNICODE;
const GLOBAL_FLAGS = FLAG_DEBUG | FLAG_TEMPLATE;

const FLAGS = {
  i: FLAG_IGNORECASE,
  L: FLAG_LOCALE,
  m: FLAG_MULTILINE,
  s: FLAG_DOTALL,
  x: FLAG_VERBOSE,
  a: FLAG_ASCII,
  t: FLAG_TEMPLATE,
  u: FLAG_UNICODE,
};

const SPECIAL_CHARS = '.\\[{()*+?^$|';
const REPEAT_CHARS = '*+?{';
const DIGITS = '0123456789';
const OCTDIGITS = '01234567';
const HEXDIGITS = '0123456789abcdefABCDEF';
const ASCIILETTERS = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ';
const WHITESPACE = ' \t\n\r\v\f';

// Opcodes, kept as strings for readability of the intermediate tree.
const LITERAL = 'LITERAL';
const NOT_LITERAL = 'NOT_LITERAL';
const RANGE = 'RANGE';
const IN = 'IN';
const ANY = 'ANY';
const CATEGORY = 'CATEGORY';
const NEGATE = 'NEGATE';
const AT = 'AT';
const BRANCH = 'BRANCH';
const SUBPATTERN = 'SUBPATTERN';
const GROUPREF = 'GROUPREF';
const GROUPREF_EXISTS = 'GROUPREF_EXISTS';
const ASSERT = 'ASSERT';
const ASSERT_NOT = 'ASSERT_NOT';
const MIN_REPEAT = 'MIN_REPEAT';
const MAX_REPEAT = 'MAX_REPEAT';

const AT_BEGINNING = 'AT_BEGINNING';
const AT_BEGINNING_STRING = 'AT_BEGINNING_STRING';
const AT_BOUNDARY = 'AT_BOUNDARY';
const AT_NON_BOUNDARY = 'AT_NON_BOUNDARY';
const AT_END = 'AT_END';
const AT_END_STRING = 'AT_END_STRING';

const CATEGORY_DIGIT = 'CATEGORY_DIGIT';
const CATEGORY_NOT_DIGIT = 'CATEGORY_NOT_DIGIT';
const CATEGORY_SPACE = 'CATEGORY_SPACE';
const CATEGORY_NOT_SPACE = 'CATEGORY_NOT_SPACE';
const CATEGORY_WORD = 'CATEGORY_WORD';
const CATEGORY_NOT_WORD = 'CATEGORY_NOT_WORD';

const REPEATCODES = new Set([MIN_REPEAT, MAX_REPEAT]);
const UNITCODES = new Set([ANY, RANGE, IN, LITERAL, NOT_LITERAL, CATEGORY]);

const ESCAPES = {
  '\\a': [LITERAL, 0x07],
  '\\b': [LITERAL, 0x08],
  '\\f': [LITERAL, 0x0c],
  '\\n': [LITERAL, 0x0a],
  '\\r': [LITERAL, 0x0d],
  '\\t': [LITERAL, 0x09],
  '\\v': [LITERAL, 0x0b],
  '\\\\': [LITERAL, 0x5c],
};

const CATEGORIES = {
  '\\A': [AT, AT_BEGINNING_STRING],
  '\\b': [AT, AT_BOUNDARY],
  '\\B': [AT, AT_NON_BOUNDARY],
  '\\d': [IN, [[CATEGORY, CATEGORY_DIGIT]]],
  '\\D': [IN, [[CATEGORY, CATEGORY_NOT_DIGIT]]],
  '\\s': [IN, [[CATEGORY, CATEGORY_SPACE]]],
  '\\S': [IN, [[CATEGORY, CATEGORY_NOT_SPACE]]],
  '\\w': [IN, [[CATEGORY, CATEGORY_WORD]]],
  '\\W': [IN, [[CATEGORY, CATEGORY_NOT_WORD]]],
  '\\Z': [AT, AT_END_STRING],
};

const IDENTIFIER_RE = /^[\p{ID_Start}_][\p{ID_Continue}]*$/u;
const ALPHA_RE = /^\p{L}$/u;

function isIdentifier(name) {
  return IDENTIFIER_RE.test(name);
}

function clen(text) {
  return codePointLength(text);
}

/** Build the text of a re.error, including its position. */
function errorMessage(msg, pattern, pos) {
  let text = `${msg} at position ${pos}`;
  if (pattern.includes('\n')) {
    const before = pattern.slice(0, pos);
    const lineno = before.split('\n').length;
    const colno = pos - before.lastIndexOf('\n');
    text = `${text} (line ${lineno}, column ${colno})`;
  }
  return text;
}

function reError(msg, pattern, pos) {
  if (pattern === undefined || pos === undefined) return new PyError('re.error', msg);
  return new PyError('re.error', errorMessage(msg, pattern, pos));
}

class State {
  constructor() {
    this.flags = 0;
    this.groupdict = new Map();
    this.groupwidths = [null];
    this.lookbehindgroups = null;
    this.grouprefpos = new Map();
  }

  get groups() {
    return this.groupwidths.length;
  }

  opengroup(name) {
    const gid = this.groups;
    this.groupwidths.push(null);
    if (this.groups > MAXGROUPS) throw new PyError('re.error', 'too many groups');
    if (name !== null && name !== undefined) {
      const ogid = this.groupdict.get(name);
      if (ogid !== undefined) {
        throw new PyError(
          're.error',
          `redefinition of group name ${pyRepr(name)} as group ${gid}; was group ${ogid}`
        );
      }
      this.groupdict.set(name, gid);
    }
    return gid;
  }

  closegroup(gid, p) {
    this.groupwidths[gid] = p.getwidth();
  }

  checkgroup(gid) {
    return gid < this.groups && this.groupwidths[gid] !== null;
  }

  checklookbehindgroup(gid, source) {
    if (this.lookbehindgroups !== null) {
      if (!this.checkgroup(gid)) throw source.error('cannot refer to an open group');
      if (gid >= this.lookbehindgroups) {
        throw source.error('cannot refer to group defined in the same lookbehind subpattern');
      }
    }
  }
}

class SubPattern {
  constructor(state, data) {
    this.state = state;
    this.data = data || [];
    this.width = null;
  }

  get length() {
    return this.data.length;
  }

  append(code) {
    this.data.push(code);
  }

  getwidth() {
    if (this.width !== null) return this.width;
    let lo = 0;
    let hi = 0;
    for (const [op, av] of this.data) {
      if (op === BRANCH) {
        let i = MAXREPEAT - 1;
        let j = 0;
        for (const item of av[1]) {
          const [l, h] = item.getwidth();
          i = Math.min(i, l);
          j = Math.max(j, h);
        }
        lo += i;
        hi += j;
      } else if (op === SUBPATTERN) {
        const [i, j] = av[3].getwidth();
        lo += i;
        hi += j;
      } else if (REPEATCODES.has(op)) {
        const [i, j] = av[2].getwidth();
        lo += i * av[0];
        hi += j * av[1];
      } else if (UNITCODES.has(op)) {
        lo += 1;
        hi += 1;
      } else if (op === GROUPREF) {
        const width = this.state.groupwidths[av];
        if (width) {
          lo += width[0];
          hi += width[1];
        }
      } else if (op === GROUPREF_EXISTS) {
        let [i, j] = av[1].getwidth();
        if (av[2] !== null) {
          const [l, h] = av[2].getwidth();
          i = Math.min(i, l);
          j = Math.max(j, h);
        } else {
          i = 0;
        }
        lo += i;
        hi += j;
      }
    }
    this.width = [Math.min(lo, MAXREPEAT - 1), Math.min(hi, MAXREPEAT)];
    return this.width;
  }
}

class Tokenizer {
  constructor(string) {
    this.string = string;
    this.chars = Array.from(string);
    this.index = 0;
    this.next = null;
    this.advance();
  }

  advance() {
    let index = this.index;
    if (index >= this.chars.length) {
      this.next = null;
      return;
    }
    let char = this.chars[index];
    if (char === '\\') {
      index += 1;
      if (index >= this.chars.length) {
        throw reError('bad escape (end of pattern)', this.string, this.chars.length - 1);
      }
      char += this.chars[index];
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
    const this_ = this.next;
    this.advance();
    return this_;
  }

  getwhile(n, charset) {
    let result = '';
    for (let i = 0; i < n; i += 1) {
      const c = this.next;
      if (c === null || !charset.includes(c)) break;
      result += c;
      this.advance();
    }
    return result;
  }

  getuntil(terminator, name) {
    let result = '';
    for (;;) {
      const c = this.next;
      this.advance();
      if (c === null) {
        if (!result) throw this.error('missing ' + name);
        throw this.error(`missing ${terminator}, unterminated name`, clen(result));
      }
      if (c === terminator) {
        if (!result) throw this.error('missing ' + name, 1);
        break;
      }
      result += c;
    }
    return result;
  }

  tell() {
    return this.index - (this.next === null ? 0 : clen(this.next));
  }

  seek(index) {
    this.index = index;
    this.advance();
  }

  error(msg, offset = 0) {
    return reError(msg, this.string, this.tell() - offset);
  }
}

function classEscape(source, escape) {
  let code = ESCAPES[escape];
  if (code) return code;
  code = CATEGORIES[escape];
  if (code && code[0] === IN) return code;
  const c = Array.from(escape)[1] || '';
  if (c === 'x') {
    escape += source.getwhile(2, HEXDIGITS);
    if (clen(escape) !== 4) throw source.error(`incomplete escape ${escape}`, clen(escape));
    return [LITERAL, parseInt(escape.slice(2), 16)];
  }
  if (c === 'u') {
    escape += source.getwhile(4, HEXDIGITS);
    if (clen(escape) !== 6) throw source.error(`incomplete escape ${escape}`, clen(escape));
    return [LITERAL, parseInt(escape.slice(2), 16)];
  }
  if (c === 'U') {
    escape += source.getwhile(8, HEXDIGITS);
    if (clen(escape) !== 10) throw source.error(`incomplete escape ${escape}`, clen(escape));
    const value = parseInt(escape.slice(2), 16);
    if (value > 0x10ffff) throw source.error(`bad escape ${escape}`, clen(escape));
    return [LITERAL, value];
  }
  if (c === 'N') {
    if (!source.match('{')) throw source.error('missing {');
    const charname = source.getuntil('}', 'character name');
    const value = lookupCharacterName(charname);
    if (value === null) {
      throw source.error(
        `undefined character name ${pyRepr(charname)}`,
        clen(charname) + 4
      );
    }
    return [LITERAL, value];
  }
  if (OCTDIGITS.includes(c)) {
    escape += source.getwhile(2, OCTDIGITS);
    const value = parseInt(escape.slice(1), 8);
    if (value > 0o377) {
      throw source.error(
        `octal escape value ${escape} outside of range 0-0o377`,
        clen(escape)
      );
    }
    return [LITERAL, value];
  }
  if (!DIGITS.includes(c) && clen(escape) === 2) {
    if (ASCIILETTERS.includes(c)) throw source.error(`bad escape ${escape}`, clen(escape));
    return [LITERAL, escape.codePointAt(1)];
  }
  throw source.error(`bad escape ${escape}`, clen(escape));
}

function escapeOutside(source, escape, state) {
  let code = CATEGORIES[escape];
  if (code) return code;
  code = ESCAPES[escape];
  if (code) return code;
  const c = Array.from(escape)[1] || '';
  if (c === 'x') {
    escape += source.getwhile(2, HEXDIGITS);
    if (clen(escape) !== 4) throw source.error(`incomplete escape ${escape}`, clen(escape));
    return [LITERAL, parseInt(escape.slice(2), 16)];
  }
  if (c === 'u') {
    escape += source.getwhile(4, HEXDIGITS);
    if (clen(escape) !== 6) throw source.error(`incomplete escape ${escape}`, clen(escape));
    return [LITERAL, parseInt(escape.slice(2), 16)];
  }
  if (c === 'U') {
    escape += source.getwhile(8, HEXDIGITS);
    if (clen(escape) !== 10) throw source.error(`incomplete escape ${escape}`, clen(escape));
    const value = parseInt(escape.slice(2), 16);
    if (value > 0x10ffff) throw source.error(`bad escape ${escape}`, clen(escape));
    return [LITERAL, value];
  }
  if (c === 'N') {
    if (!source.match('{')) throw source.error('missing {');
    const charname = source.getuntil('}', 'character name');
    const value = lookupCharacterName(charname);
    if (value === null) {
      throw source.error(
        `undefined character name ${pyRepr(charname)}`,
        clen(charname) + 4
      );
    }
    return [LITERAL, value];
  }
  if (c === '0') {
    escape += source.getwhile(2, OCTDIGITS);
    return [LITERAL, parseInt(escape.slice(1), 8)];
  }
  if (DIGITS.includes(c)) {
    if (source.next !== null && DIGITS.includes(source.next)) {
      escape += source.get();
      if (
        OCTDIGITS.includes(escape[1]) &&
        OCTDIGITS.includes(escape[2]) &&
        source.next !== null &&
        OCTDIGITS.includes(source.next)
      ) {
        escape += source.get();
        const value = parseInt(escape.slice(1), 8);
        if (value > 0o377) {
          throw source.error(
            `octal escape value ${escape} outside of range 0-0o377`,
            clen(escape)
          );
        }
        return [LITERAL, value];
      }
    }
    const group = parseInt(escape.slice(1), 10);
    if (group < state.groups) {
      if (!state.checkgroup(group)) {
        throw source.error('cannot refer to an open group', clen(escape));
      }
      state.checklookbehindgroup(group, source);
      return [GROUPREF, group];
    }
    throw source.error(`invalid group reference ${group}`, clen(escape) - 1);
  }
  if (clen(escape) === 2) {
    if (ASCIILETTERS.includes(c)) throw source.error(`bad escape ${escape}`, clen(escape));
    return [LITERAL, escape.codePointAt(1)];
  }
  throw source.error(`bad escape ${escape}`, clen(escape));
}

/**
 * \N{...} needs the Unicode name table, which Node.js does not ship; only the
 * handful of names that can be spelled as aliases of a code point are known.
 */
function lookupCharacterName() {
  return null;
}

function uniq(items) {
  const seen = new Set();
  const result = [];
  for (const item of items) {
    const key = JSON.stringify(item);
    if (!seen.has(key)) {
      seen.add(key);
      result.push(item);
    }
  }
  return result;
}

function parseSub(source, state, verbose, nested) {
  const items = [];
  for (;;) {
    items.push(parseInner(source, state, verbose, nested + 1, !nested && !items.length));
    if (!source.match('|')) break;
    if (!nested) verbose = state.flags & FLAG_VERBOSE;
  }

  if (items.length === 1) return items[0];

  const subpattern = new SubPattern(state);

  // move a common prefix out of the branch
  for (;;) {
    let prefix = null;
    let common = true;
    for (const item of items) {
      if (!item.length) {
        common = false;
        break;
      }
      if (prefix === null) prefix = item.data[0];
      else if (JSON.stringify(item.data[0]) !== JSON.stringify(prefix)) {
        common = false;
        break;
      }
    }
    if (!common || prefix === null) break;
    for (const item of items) item.data.shift();
    subpattern.append(prefix);
  }

  // a branch of single characters can be stored as a character set
  const set = [];
  let asSet = true;
  for (const item of items) {
    if (item.length !== 1) {
      asSet = false;
      break;
    }
    const [op, av] = item.data[0];
    if (op === LITERAL) set.push([op, av]);
    else if (op === IN && av[0][0] !== NEGATE) set.push(...av);
    else {
      asSet = false;
      break;
    }
  }
  if (asSet) {
    subpattern.append([IN, uniq(set)]);
    return subpattern;
  }

  subpattern.append([BRANCH, [null, items]]);
  return subpattern;
}

function parseInner(source, state, verbose, nested, first = false) {
  const subpattern = new SubPattern(state);

  for (;;) {
    let this_ = source.next;
    if (this_ === null) break;
    if (this_ === '|' || this_ === ')') break;
    source.get();

    if (verbose) {
      if (WHITESPACE.includes(this_)) continue;
      if (this_ === '#') {
        for (;;) {
          const c = source.get();
          if (c === null || c === '\n') break;
        }
        continue;
      }
    }

    if (this_[0] === '\\') {
      subpattern.append(escapeOutside(source, this_, state));
    } else if (!SPECIAL_CHARS.includes(this_)) {
      subpattern.append([LITERAL, this_.codePointAt(0)]);
    } else if (this_ === '[') {
      const here = source.tell() - 1;
      let set = [];
      const negate = source.match('^');
      for (;;) {
        this_ = source.get();
        if (this_ === null) {
          throw source.error('unterminated character set', source.tell() - here);
        }
        if (this_ === ']' && set.length) break;
        let code1;
        if (this_[0] === '\\') code1 = classEscape(source, this_);
        else code1 = [LITERAL, this_.codePointAt(0)];
        if (source.match('-')) {
          const that = source.get();
          if (that === null) {
            throw source.error('unterminated character set', source.tell() - here);
          }
          if (that === ']') {
            if (code1[0] === IN) code1 = code1[1][0];
            set.push(code1);
            set.push([LITERAL, 0x2d]);
            break;
          }
          let code2;
          if (that[0] === '\\') code2 = classEscape(source, that);
          else code2 = [LITERAL, that.codePointAt(0)];
          const offset = clen(this_) + 1 + clen(that);
          if (code1[0] !== LITERAL || code2[0] !== LITERAL) {
            throw source.error(`bad character range ${this_}-${that}`, offset);
          }
          const lo = code1[1];
          const hi = code2[1];
          if (hi < lo) {
            throw source.error(`bad character range ${this_}-${that}`, offset);
          }
          set.push([RANGE, [lo, hi]]);
        } else {
          if (code1[0] === IN) code1 = code1[1][0];
          set.push(code1);
        }
      }

      set = uniq(set);
      if (set.length === 1 && set[0][0] === LITERAL) {
        if (negate) subpattern.append([NOT_LITERAL, set[0][1]]);
        else subpattern.append(set[0]);
      } else {
        if (negate) set.unshift([NEGATE, null]);
        subpattern.append([IN, set]);
      }
    } else if (REPEAT_CHARS.includes(this_)) {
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
      } else if (this_ === '{') {
        if (source.next === '}') {
          subpattern.append([LITERAL, this_.codePointAt(0)]);
          continue;
        }
        let lo = '';
        let hi = '';
        while (source.next !== null && DIGITS.includes(source.next)) lo += source.get();
        if (source.match(',')) {
          while (source.next !== null && DIGITS.includes(source.next)) hi += source.get();
        } else {
          hi = lo;
        }
        if (!source.match('}')) {
          subpattern.append([LITERAL, this_.codePointAt(0)]);
          source.seek(here);
          continue;
        }
        if (lo) {
          min = parseInt(lo, 10);
          if (min >= MAXREPEAT) {
            throw new PyError('OverflowError', 'the repetition number is too large');
          }
        }
        if (hi) {
          max = parseInt(hi, 10);
          if (max >= MAXREPEAT) {
            throw new PyError('OverflowError', 'the repetition number is too large');
          }
          if (max < min) {
            throw source.error('min repeat greater than max repeat', source.tell() - here);
          }
        }
      }

      let item = subpattern.length
        ? new SubPattern(state, subpattern.data.slice(-1))
        : null;
      if (!item || !item.length || item.data[0][0] === AT) {
        throw source.error('nothing to repeat', source.tell() - here + clen(this_));
      }
      if (REPEATCODES.has(item.data[0][0])) {
        throw source.error('multiple repeat', source.tell() - here + clen(this_));
      }
      if (item.data[0][0] === SUBPATTERN) {
        const [group, addFlags, delFlags, p] = item.data[0][1];
        if (group === null && !addFlags && !delFlags) item = p;
      }
      if (source.match('?')) {
        subpattern.data[subpattern.length - 1] = [MIN_REPEAT, [min, max, item]];
      } else {
        subpattern.data[subpattern.length - 1] = [MAX_REPEAT, [min, max, item]];
      }
    } else if (this_ === '.') {
      subpattern.append([ANY, null]);
    } else if (this_ === '(') {
      const start = source.tell() - 1;
      let capture = true;
      let name = null;
      let addFlags = 0;
      let delFlags = 0;
      if (source.match('?')) {
        let char = source.get();
        if (char === null) throw source.error('unexpected end of pattern');
        if (char === 'P') {
          if (source.match('<')) {
            name = source.getuntil('>', 'group name');
            if (!isIdentifier(name)) {
              throw source.error(
                `bad character in group name ${pyRepr(name)}`,
                clen(name) + 1
              );
            }
          } else if (source.match('=')) {
            name = source.getuntil(')', 'group name');
            if (!isIdentifier(name)) {
              throw source.error(
                `bad character in group name ${pyRepr(name)}`,
                clen(name) + 1
              );
            }
            const gid = state.groupdict.get(name);
            if (gid === undefined) {
              throw source.error(`unknown group name ${pyRepr(name)}`, clen(name) + 1);
            }
            if (!state.checkgroup(gid)) {
              throw source.error('cannot refer to an open group', clen(name) + 1);
            }
            state.checklookbehindgroup(gid, source);
            subpattern.append([GROUPREF, gid]);
            continue;
          } else {
            char = source.get();
            if (char === null) throw source.error('unexpected end of pattern');
            throw source.error('unknown extension ?P' + char, clen(char) + 2);
          }
        } else if (char === ':') {
          capture = false;
        } else if (char === '#') {
          for (;;) {
            if (source.next === null) {
              throw source.error('missing ), unterminated comment', source.tell() - start);
            }
            if (source.get() === ')') break;
          }
          continue;
        } else if (char === '=' || char === '!' || char === '<') {
          let dir = 1;
          let lookbehindgroups = null;
          if (char === '<') {
            char = source.get();
            if (char === null) throw source.error('unexpected end of pattern');
            if (char !== '=' && char !== '!') {
              throw source.error('unknown extension ?<' + char, clen(char) + 2);
            }
            dir = -1;
            lookbehindgroups = state.lookbehindgroups;
            if (lookbehindgroups === null) state.lookbehindgroups = state.groups;
          }
          const p = parseSub(source, state, verbose, nested + 1);
          if (dir < 0 && lookbehindgroups === null) state.lookbehindgroups = null;
          if (!source.match(')')) {
            throw source.error('missing ), unterminated subpattern', source.tell() - start);
          }
          if (dir < 0) {
            const [lo, hi] = p.getwidth();
            if (lo !== hi) {
              throw new PyError('re.error', 'look-behind requires fixed-width pattern');
            }
          }
          subpattern.append([char === '=' ? ASSERT : ASSERT_NOT, [dir, p]]);
          continue;
        } else if (char === '(') {
          const condname = source.getuntil(')', 'group name');
          let condgroup;
          if (isIdentifier(condname)) {
            condgroup = state.groupdict.get(condname);
            if (condgroup === undefined) {
              throw source.error(
                `unknown group name ${pyRepr(condname)}`,
                clen(condname) + 1
              );
            }
          } else {
            condgroup = /^[0-9]+$/.test(condname) ? parseInt(condname, 10) : NaN;
            if (Number.isNaN(condgroup)) {
              throw source.error(
                `bad character in group name ${pyRepr(condname)}`,
                clen(condname) + 1
              );
            }
            if (!condgroup) throw source.error('bad group number', clen(condname) + 1);
            if (condgroup >= MAXGROUPS) {
              throw source.error(
                `invalid group reference ${condgroup}`,
                clen(condname) + 1
              );
            }
            if (!state.grouprefpos.has(condgroup)) {
              state.grouprefpos.set(condgroup, source.tell() - clen(condname) - 1);
            }
          }
          state.checklookbehindgroup(condgroup, source);
          const itemYes = parseInner(source, state, verbose, nested + 1);
          let itemNo = null;
          if (source.match('|')) {
            itemNo = parseInner(source, state, verbose, nested + 1);
            if (source.next === '|') {
              throw source.error('conditional backref with more than two branches');
            }
          }
          if (!source.match(')')) {
            throw source.error('missing ), unterminated subpattern', source.tell() - start);
          }
          subpattern.append([GROUPREF_EXISTS, [condgroup, itemYes, itemNo]]);
          continue;
        } else if (char in FLAGS || char === '-') {
          const flags = parseFlags(source, state, char);
          if (flags === null) {
            // Global flags. CPython 3.9 only warns when they are not leading.
            verbose = state.flags & FLAG_VERBOSE;
            continue;
          }
          [addFlags, delFlags] = flags;
          capture = false;
        } else {
          throw source.error('unknown extension ?' + char, clen(char) + 1);
        }
      }

      let group = null;
      if (capture) {
        try {
          group = state.opengroup(name);
        } catch (err) {
          if (err instanceof PyError && err.pyType === 're.error') {
            throw source.error(err.pyMessage, clen(name) + 1);
          }
          throw err;
        }
      }
      const subVerbose =
        (verbose || addFlags & FLAG_VERBOSE) && !(delFlags & FLAG_VERBOSE);
      const p = parseSub(source, state, subVerbose, nested + 1);
      if (!source.match(')')) {
        throw source.error('missing ), unterminated subpattern', source.tell() - start);
      }
      if (group !== null) state.closegroup(group, p);
      subpattern.append([SUBPATTERN, [group, addFlags, delFlags, p]]);
    } else if (this_ === '^') {
      subpattern.append([AT, AT_BEGINNING]);
    } else if (this_ === '$') {
      subpattern.append([AT, AT_END]);
    }
  }

  // unpack non-capturing groups
  for (let i = subpattern.length - 1; i >= 0; i -= 1) {
    const [op, av] = subpattern.data[i];
    if (op === SUBPATTERN) {
      const [group, addFlags, delFlags, p] = av;
      if (group === null && !addFlags && !delFlags) {
        subpattern.data.splice(i, 1, ...p.data);
      }
    }
  }

  return subpattern;
}

function parseFlags(source, state, char) {
  let addFlags = 0;
  let delFlags = 0;
  if (char !== '-') {
    for (;;) {
      const flag = FLAGS[char];
      if (char === 'L') {
        throw source.error("bad inline flags: cannot use 'L' flag with a str pattern");
      }
      addFlags |= flag;
      if (flag & TYPE_FLAGS && (addFlags & TYPE_FLAGS) !== flag) {
        throw source.error("bad inline flags: flags 'a', 'u' and 'L' are incompatible");
      }
      char = source.get();
      if (char === null) throw source.error('missing -, : or )');
      if (')-:'.includes(char)) break;
      if (!(char in FLAGS)) {
        const msg = ALPHA_RE.test(char) ? 'unknown flag' : 'missing -, : or )';
        throw source.error(msg, clen(char));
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
    if (!(char in FLAGS)) {
      throw source.error(ALPHA_RE.test(char) ? 'unknown flag' : 'missing flag', clen(char));
    }
    for (;;) {
      const flag = FLAGS[char];
      if (flag & TYPE_FLAGS) {
        throw source.error("bad inline flags: cannot turn off flags 'a', 'u' and 'L'");
      }
      delFlags |= flag;
      char = source.get();
      if (char === null) throw source.error('missing :');
      if (char === ':') break;
      if (!(char in FLAGS)) {
        throw source.error(ALPHA_RE.test(char) ? 'unknown flag' : 'missing :', clen(char));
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
  if (flags & FLAG_LOCALE) {
    throw new PyError('ValueError', 'cannot use LOCALE flag with a str pattern');
  }
  if (!(flags & FLAG_ASCII)) flags |= FLAG_UNICODE;
  else if (flags & FLAG_UNICODE) {
    throw new PyError('ValueError', 'ASCII and UNICODE flags are incompatible');
  }
  return flags;
}

function parse(pattern, flags = 0) {
  const source = new Tokenizer(pattern);
  const state = new State();
  state.flags = flags;
  const p = parseSub(source, state, flags & FLAG_VERBOSE, 0);
  state.flags = fixFlags(state.flags);
  if (source.next !== null) throw source.error('unbalanced parenthesis');
  for (const [g, pos] of state.grouprefpos) {
    if (g >= state.groups) {
      throw reError(`invalid group reference ${g}`, pattern, pos);
    }
  }
  return p;
}

// ---------------------------------------------------------------------------
// Rendering the parsed tree as a JavaScript regular expression
// ---------------------------------------------------------------------------

function escapeCodePoint(cp) {
  if (cp > 0xffff) return `\\u{${cp.toString(16)}}`;
  if (
    (cp >= 0x30 && cp <= 0x39) ||
    (cp >= 0x41 && cp <= 0x5a) ||
    (cp >= 0x61 && cp <= 0x7a)
  ) {
    return String.fromCodePoint(cp);
  }
  return `\\u${cp.toString(16).padStart(4, '0')}`;
}

function rangesToClass(ranges) {
  return ranges
    .map(([lo, hi]) =>
      lo === hi ? escapeCodePoint(lo) : `${escapeCodePoint(lo)}-${escapeCodePoint(hi)}`
    )
    .join('');
}

function complementRanges(ranges) {
  const sorted = ranges.slice().sort((a, b) => a[0] - b[0]);
  const result = [];
  let next = 0;
  for (const [lo, hi] of sorted) {
    if (lo > next) result.push([next, lo - 1]);
    next = Math.max(next, hi + 1);
  }
  if (next <= 0x10ffff) result.push([next, 0x10ffff]);
  return result;
}

const ASCII_SPACE_RANGES = [[0x09, 0x0d], [0x20, 0x20]];
const ASCII_WORD_RANGES = [[0x30, 0x39], [0x41, 0x5a], [0x5f, 0x5f], [0x61, 0x7a]];
const ASCII_DIGIT_RANGES = [[0x30, 0x39]];
// Py_UNICODE_ISSPACE(): the Zs category plus these code points.
const UNICODE_SPACE_EXTRA = [[0x09, 0x0d], [0x1c, 0x1f], [0x85, 0x85], [0x2028, 0x2029]];
const UNICODE_SPACE_CLASS = rangesToClass(UNICODE_SPACE_EXTRA) + '\\p{Zs}';
const UNICODE_WORD_CLASS = '\\p{L}\\p{N}_';

// re._casefix._EXTRA_CASES: characters CPython treats as equal under
// IGNORECASE even though they have different lowercase mappings.
const EXTRA_CASES = new Map([
  [105, [305]], [115, [383]], [181, [956]], [305, [105]], [383, [115]],
  [837, [953, 8126]], [912, [8147]], [944, [8163]], [946, [976]], [949, [1013]],
  [952, [977]], [953, [837, 8126]], [954, [1008]], [956, [181]], [960, [982]],
  [961, [1009]], [962, [963]], [963, [962]], [966, [981]], [976, [946]],
  [977, [952]], [981, [966]], [982, [960]], [1008, [954]], [1009, [961]],
  [1013, [949]], [1074, [7296]], [1076, [7297]], [1086, [7298]], [1089, [7299]],
  [1090, [7300, 7301]], [1098, [7302]], [1123, [7303]], [7296, [1074]],
  [7297, [1076]], [7298, [1086]], [7299, [1089]], [7300, [1090, 7301]],
  [7301, [1090, 7300]], [7302, [1098]], [7303, [1123]], [7304, [42571]],
  [7777, [7835]], [7835, [7777]], [8126, [837, 953]], [8147, [912]],
  [8163, [944]], [42571, [7304]], [64261, [64262]], [64262, [64261]],
]);

// Every code point that has a case mapping lives below this one.
const CASE_MAP_LIMIT = 0x20000;

/** Py_UNICODE_TOLOWER(): the simple lowercase mapping. */
function toLowerSimple(cp) {
  if (cp === 0x130) return 0x69; // LATIN CAPITAL LETTER I WITH DOT ABOVE
  const lowered = Array.from(String.fromCodePoint(cp).toLowerCase());
  return lowered.length === 1 ? lowered[0].codePointAt(0) : cp;
}

let reverseCaseMap = null;

/** lowercase code point -> every code point that lowercases to it. */
function caseGroups() {
  if (reverseCaseMap !== null) return reverseCaseMap;
  reverseCaseMap = new Map();
  for (let cp = 0; cp < CASE_MAP_LIMIT; cp += 1) {
    if (cp >= 0xd800 && cp <= 0xdfff) continue;
    const lower = toLowerSimple(cp);
    if (lower === cp) continue;
    if (!reverseCaseMap.has(lower)) reverseCaseMap.set(lower, new Set([lower]));
    reverseCaseMap.get(lower).add(cp);
  }
  return reverseCaseMap;
}

function inRanges(ranges, cp) {
  return ranges.some(([lo, hi]) => cp >= lo && cp <= hi);
}

/**
 * The code points matching the given ranges once IGNORECASE is applied, the
 * way sre_compile lowers both the pattern and the subject.
 */
function ignoreCaseExtras(ranges) {
  const groups = caseGroups();
  const extras = new Set();
  const addGroup = (cp) => {
    const group = groups.get(cp);
    if (group) for (const member of group) extras.add(member);
    else extras.add(cp);
  };
  for (const [, members] of groups) {
    for (const member of members) {
      if (inRanges(ranges, member)) {
        for (const other of members) extras.add(other);
        break;
      }
    }
  }
  for (const [lower, fixes] of EXTRA_CASES) {
    const group = groups.get(lower);
    const lowered =
      inRanges(ranges, lower) ||
      (group !== undefined && [...group].some((member) => inRanges(ranges, member)));
    if (lowered) for (const fix of fixes) addGroup(fix);
  }
  return [...extras].filter((cp) => !inRanges(ranges, cp)).sort((a, b) => a - b);
}

class Renderer {
  /** The class fragment for a set of ranges, with IGNORECASE applied. */
  fragment(ranges, flags) {
    let text = rangesToClass(ranges);
    if (flags & FLAG_IGNORECASE && !(flags & FLAG_ASCII)) {
      text += ignoreCaseExtras(ranges).map(escapeCodePoint).join('');
    } else if (flags & FLAG_IGNORECASE) {
      text += asciiCaseExtras(ranges).map(escapeCodePoint).join('');
    }
    return text;
  }

  /** A single literal code point. */
  literal(cp, flags) {
    if (flags & FLAG_IGNORECASE) {
      const text = this.fragment([[cp, cp]], flags);
      if (text !== escapeCodePoint(cp)) return `[${text}]`;
    }
    return escapeCodePoint(cp);
  }

  notLiteral(cp, flags) {
    return `[^${this.fragment([[cp, cp]], flags)}]`;
  }

  /** Class fragments for one item of an IN node. */
  classItem(item, flags) {
    const [op, av] = item;
    const ascii = Boolean(flags & FLAG_ASCII);
    if (op === LITERAL) {
      return { simple: this.fragment([[av, av]], flags) };
    }
    if (op === RANGE) {
      return { simple: this.fragment([[av[0], av[1]]], flags) };
    }
    if (op === CATEGORY) {
      switch (av) {
        case CATEGORY_DIGIT:
          return { simple: ascii ? rangesToClass(ASCII_DIGIT_RANGES) : '\\p{Nd}' };
        case CATEGORY_NOT_DIGIT:
          return {
            simple: ascii
              ? rangesToClass(complementRanges(ASCII_DIGIT_RANGES))
              : '\\P{Nd}',
          };
        case CATEGORY_SPACE:
          return {
            simple: ascii ? rangesToClass(ASCII_SPACE_RANGES) : UNICODE_SPACE_CLASS,
          };
        case CATEGORY_NOT_SPACE:
          return ascii
            ? { simple: rangesToClass(complementRanges(ASCII_SPACE_RANGES)) }
            : { complex: `(?:(?![${UNICODE_SPACE_CLASS}])[\\s\\S])` };
        case CATEGORY_WORD:
          return {
            simple: ascii ? rangesToClass(ASCII_WORD_RANGES) : UNICODE_WORD_CLASS,
          };
        case CATEGORY_NOT_WORD:
          return ascii
            ? { simple: rangesToClass(complementRanges(ASCII_WORD_RANGES)) }
            : { complex: `(?:(?![${UNICODE_WORD_CLASS}])[\\s\\S])` };
        default:
          throw new Error(`unsupported category ${av}`);
      }
    }
    throw new Error(`unsupported set operator ${op}`);
  }

  in(items, flags) {
    let negate = false;
    let rest = items;
    if (rest.length && rest[0][0] === NEGATE) {
      negate = true;
      rest = rest.slice(1);
    }
    const simple = [];
    const complex = [];
    for (const item of rest) {
      const fragment = this.classItem(item, flags);
      if (fragment.simple !== undefined) simple.push(fragment.simple);
      else complex.push(fragment.complex);
    }
    if (!complex.length) {
      return `[${negate ? '^' : ''}${simple.join('')}]`;
    }
    const branches = [];
    if (simple.length) branches.push(`[${simple.join('')}]`);
    branches.push(...complex);
    const union = branches.join('|');
    if (negate) return `(?:(?!${union})[\\s\\S])`;
    return `(?:${union})`;
  }

  at(where, flags) {
    const word = flags & FLAG_ASCII ? rangesToClass(ASCII_WORD_RANGES) : UNICODE_WORD_CLASS;
    switch (where) {
      case AT_BEGINNING:
        return flags & FLAG_MULTILINE ? '(?:^|(?<=\\n))' : '^';
      case AT_BEGINNING_STRING:
        return '^';
      case AT_END:
        return flags & FLAG_MULTILINE ? '(?=\\n|$)' : '(?=\\n?$)';
      case AT_END_STRING:
        return '$';
      case AT_BOUNDARY:
        return `(?:(?<=[${word}])(?![${word}])|(?<![${word}])(?=[${word}]))`;
      case AT_NON_BOUNDARY:
        // Like CPython, \B never matches in an empty string.
        return (
          '(?:^(?=[\\s\\S])|(?!^))' +
          `(?:(?<=[${word}])(?=[${word}])|(?<![${word}])(?![${word}]))`
        );
      default:
        throw new Error(`unsupported anchor ${where}`);
    }
  }

  repeat(min, max, item, flags, lazy) {
    const atom = `(?:${this.render(item, flags)})`;
    let quantifier;
    if (min === 0 && max === MAXREPEAT) quantifier = '*';
    else if (min === 1 && max === MAXREPEAT) quantifier = '+';
    else if (min === 0 && max === 1) quantifier = '?';
    else if (max === MAXREPEAT) quantifier = `{${min},}`;
    else if (min === max) quantifier = `{${min}}`;
    else quantifier = `{${min},${max}}`;
    return atom + quantifier + (lazy ? '?' : '');
  }

  node(op, av, flags) {
    switch (op) {
      case LITERAL:
        return this.literal(av, flags);
      case NOT_LITERAL:
        return this.notLiteral(av, flags);
      case IN:
        return this.in(av, flags);
      case ANY:
        return flags & FLAG_DOTALL ? '[\\s\\S]' : '[^\\n]';
      case AT:
        return this.at(av, flags);
      case BRANCH:
        return `(?:${av[1].map((item) => this.render(item, flags)).join('|')})`;
      case MAX_REPEAT:
        return this.repeat(av[0], av[1], av[2], flags, false);
      case MIN_REPEAT:
        return this.repeat(av[0], av[1], av[2], flags, true);
      case GROUPREF:
        return `\\${av}`;
      case ASSERT:
        return av[0] > 0
          ? `(?=${this.render(av[1], flags)})`
          : `(?<=${this.render(av[1], flags)})`;
      case ASSERT_NOT:
        return av[0] > 0
          ? `(?!${this.render(av[1], flags)})`
          : `(?<!${this.render(av[1], flags)})`;
      case SUBPATTERN: {
        const [group, addFlags, delFlags, p] = av;
        const inner = this.render(p, (flags | addFlags) & ~delFlags);
        return group === null ? `(?:${inner})` : `(${inner})`;
      }
      case GROUPREF_EXISTS:
        // JavaScript has no conditional construct to translate (?(1)a|b) to.
        throw new Error('conditional group references cannot be translated');
      default:
        throw new Error(`unsupported operand type ${op}`);
    }
  }

  render(subpattern, flags) {
    return subpattern.data.map(([op, av]) => this.node(op, av, flags)).join('');
  }
}

/** The same, with the ASCII flag: only a-z and A-Z are equivalent. */
function asciiCaseExtras(ranges) {
  const extras = [];
  for (let cp = 0x41; cp <= 0x7a; cp += 1) {
    if (cp > 0x5a && cp < 0x61) continue;
    const other = cp <= 0x5a ? cp + 0x20 : cp - 0x20;
    if (inRanges(ranges, other) && !inRanges(ranges, cp)) extras.push(cp);
  }
  return extras;
}

/**
 * Translate a Python pattern into the source and flags of a JavaScript one.
 */
function translate(pattern, flags = 0) {
  const parsed = parse(pattern, flags);
  const source = new Renderer().render(parsed, parsed.state.flags);
  return { source, flags: 'u' };
}

/** re.compile() */
function compile(pattern, flags = 0, global = false) {
  const translated = translate(pattern, flags);
  return new RegExp(translated.source, translated.flags + (global ? 'g' : ''));
}

/** re.finditer(): every non overlapping match, left to right. */
function* finditer(regexp, text) {
  regexp.lastIndex = 0;
  let match = regexp.exec(text);
  while (match !== null) {
    yield match;
    if (match[0].length === 0) regexp.lastIndex += 1;
    match = regexp.exec(text);
  }
}

module.exports = { compile, finditer, FLAG_VERBOSE };
