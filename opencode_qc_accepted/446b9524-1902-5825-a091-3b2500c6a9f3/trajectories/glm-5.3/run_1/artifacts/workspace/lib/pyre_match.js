'use strict';
/*
 * A backtracking matcher over the parser's AST.
 *
 * Python's conditional construct (?(N)yes|no) picks its branch from whether
 * group N took part in the match so far.  That is a piece of engine state no
 * JavaScript regular expression can observe: a JavaScript backreference to a
 * group that did not take part matches the empty string, exactly as Python's
 * does, so no probe through a backreference can tell the two apart.  Patterns
 * that contain a conditional are therefore matched here, node by node, with
 * Python's backtracking order, its group bookkeeping and its rule that a
 * repeated item that matches the empty string ends the loop.
 */

const parseMod = require('./pyre_parse');

const {
  Sequence, Alternation, Literal, Category, CharSet, Any, At, Repeat, Group,
  Assertion, GroupRef, Condition, RANGE, MAXREPEAT,
  IGNORECASE, MULTILINE, DOTALL, ASCII,
} = parseMod;

const EMPTY = new Sequence([]);

/** Test one code point against a shorthand, honoring re.ASCII. */
function inCategory(which, cp, ascii) {
  switch (which) {
    case 'd':
      return cp >= 0x30 && cp <= 0x39;
    case 's':
      return isSpace(cp, ascii);
    case 'w':
      return isWord(cp, ascii);
    default:
      throw new Error('unknown category ' + which);
  }
}

/** The code points Python's re whitespace accepts. */
function isSpace(cp, ascii) {
  if (ascii) {
    return cp === 0x20 || (cp >= 0x09 && cp <= 0x0d);
  }
  return cp === 0x09 || cp === 0x0a || cp === 0x0b || cp === 0x0c || cp === 0x0d ||
    (cp >= 0x1c && cp <= 0x1f) || cp === 0x85 || isUnicodeSpace(cp);
}

/** \p{Z}, the separators the Unicode property table calls whitespace. */
function isUnicodeSpace(cp) {
  return cp === 0x20 || cp === 0xa0 || cp === 0x1680 ||
    (cp >= 0x2000 && cp <= 0x200a) || cp === 0x2028 || cp === 0x2029 ||
    cp === 0x202f || cp === 0x205f || cp === 0x3000;
}

function isWord(cp, ascii) {
  const ch = String.fromCodePoint(cp);
  if (ascii) {
    return /[A-Za-z0-9_]/.test(ch);
  }
  return /[\p{L}\p{N}_]/u.test(ch);
}

/** The code points Python's IGNORECASE accepts in place of a literal. */
function caseVariants(cp) {
  const ch = String.fromCodePoint(cp);
  const variants = [cp];
  const lower = ch.toLowerCase();
  if (lower.length === 1 && lower.codePointAt(0) !== cp) variants.push(lower.codePointAt(0));
  const upper = ch.toUpperCase();
  if (upper.length === 1 && upper.codePointAt(0) !== cp) variants.push(upper.codePointAt(0));
  return variants;
}

/**
 * Whether the tree holds a backreference or a conditional.  Both ask about a
 * group that may not have taken part in the match, which JavaScript's
 * backreference cannot answer: it matches the empty string where Python
 * fails the match.
 */
function needsInterpreter(node) {
  if (node instanceof GroupRef || node instanceof Condition) return true;
  if (node instanceof Sequence) return node.items.some(needsInterpreter);
  if (node instanceof Alternation) return node.branches.some(needsInterpreter);
  if (node instanceof Repeat || node instanceof Group || node instanceof Assertion) {
    return needsInterpreter(node.child);
  }
  return false;
}

/**
 * The matcher.  A node reports success by calling the continuation it was
 * given with the position it ended at; when whatever follows fails, the
 * continuation returns false and the caller restores the group marks its
 * attempt had written and tries its next alternative.
 */
class Matcher {
  constructor(string, groupCount) {
    // A Python string indexes by code point.
    this.codepoints = Array.from(string);
    this.length = this.codepoints.length;
    // Start and end of every group's last match, or null when the group has
    // not taken part in the match so far.
    this.marks = new Array(groupCount + 1).fill(null);
  }

  charAt(index) {
    return index >= 0 && index < this.length ? this.codepoints[index].codePointAt(0) : null;
  }

  /** re.search: try every starting position, leftmost first. */
  search(root, state, flags) {
    this.root = root;
    this.state = state;
    this.flags = flags;
    for (let start = 0; start <= this.length; start++) {
      if (this.matchNode(root, start, flags, () => true)) return true;
      // Marks a failed attempt left behind must not be visible to the next.
      this.marks.fill(null);
    }
    return false;
  }

  snapshot() {
    return this.marks.slice();
  }

  restore(saved) {
    this.marks = saved;
  }

  matchNode(node, pos, flags, k) {
    if (node instanceof Sequence) {
      return this.matchItems(node.items, 0, pos, flags, k);
    }
    if (node instanceof Alternation) {
      for (const branch of node.branches) {
        const saved = this.snapshot();
        if (this.matchNode(branch, pos, flags, k)) return true;
        this.restore(saved);
      }
      return false;
    }
    if (node instanceof Literal) {
      const cp = this.charAt(pos);
      if (cp === null) return false;
      if (flags & IGNORECASE) {
        if (caseVariants(node.cp).indexOf(cp) === -1) return false;
      } else if (cp !== node.cp) {
        return false;
      }
      return k(pos + 1);
    }
    if (node instanceof Category) {
      const cp = this.charAt(pos);
      if (cp === null) return false;
      if (!this.categoryHit(node.which, cp, flags)) return false;
      return k(pos + 1);
    }
    if (node instanceof Any) {
      const cp = this.charAt(pos);
      if (cp === null) return false;
      if (!(flags & DOTALL) && cp === 0x0a) return false;
      return k(pos + 1);
    }
    if (node instanceof At) {
      if (!this.atAnchor(node.kind, pos, flags)) return false;
      return k(pos);
    }
    if (node instanceof CharSet) {
      const cp = this.charAt(pos);
      if (cp === null) return false;
      if (this.inCharSet(node, cp, flags) === node.negate) return false;
      return k(pos + 1);
    }
    if (node instanceof Repeat) {
      return this.matchRepeat(node, 0, null, pos, flags, k);
    }
    if (node instanceof Group) {
      const inner = (flags | node.addFlags) & ~node.delFlags;
      if (node.index === null) {
        return this.matchNode(node.child, pos, inner, k);
      }
      const group = node.index;
      const saved = this.marks[group];
      const ok = this.matchNode(node.child, pos, inner, (end) => {
        this.marks[group] = [pos, end];
        if (k(end)) return true;
        this.marks[group] = saved;
        return false;
      });
      if (!ok) this.marks[group] = saved;
      return ok;
    }
    if (node instanceof Assertion) {
      return this.matchAssertion(node, pos, flags, k);
    }
    if (node instanceof GroupRef) {
      const mark = this.marks[node.index];
      // A group that did not take part in the match fails here, as CPython's
      // SRE_OP_GROUPREF does; one that matched matches its text again.
      if (mark === null) return false;
      const width = mark[1] - mark[0];
      for (let i = 0; i < width; i++) {
        if (this.charAt(pos + i) !== this.codepoints[mark[0] + i].codePointAt(0)) return false;
      }
      return k(pos + width);
    }
    if (node instanceof Condition) {
      const branch = this.marks[node.group] === null ? node.no : node.yes;
      return this.matchNode(branch === null ? EMPTY : branch, pos, flags, k);
    }
    throw new Error('unsupported node ' + node.constructor.name);
  }

  matchItems(items, index, pos, flags, k) {
    if (index === items.length) return k(pos);
    return this.matchNode(items[index], pos, flags,
      (next) => this.matchItems(items, index + 1, next, flags, k));
  }

  /**
   * A repeat, as CPython's MAX_UNTIL and MIN_UNTIL run it.  itemStart is
   * where the previous iteration started, null before the first one; a
   * repeat whose item just matched the empty string stops looping.
   */
  matchRepeat(node, count, itemStart, pos, flags, k) {
    const progressed = itemStart === null || itemStart !== pos;
    if (node.lazy) {
      if (count < node.min) {
        return this.matchNode(node.child, pos, flags,
          (next) => this.matchRepeat(node, count + 1, pos, next, flags, k));
      }
      if (k(pos)) return true;
      if (count >= node.max || !progressed) return false;
      const saved = this.snapshot();
      const ok = this.matchNode(node.child, pos, flags,
        (next) => this.matchRepeat(node, count + 1, pos, next, flags, k));
      if (!ok) this.restore(saved);
      return ok;
    }
    if (count < node.max && (count < node.min || progressed)) {
      const saved = this.snapshot();
      const ok = this.matchNode(node.child, pos, flags,
        (next) => this.matchRepeat(node, count + 1, pos, next, flags, k));
      if (!ok) this.restore(saved);
      if (ok) return true;
      if (count < node.min) return false;
    }
    return k(pos);
  }

  matchAssertion(node, pos, flags, k) {
    const negative = node.kind === '!' || node.kind === '<!';
    const behind = node.kind === '<=' || node.kind === '<!';
    let hit = false;
    const saved = this.snapshot();
    if (behind) {
      // CPython only accepts fixed width lookbehind bodies.
      const width = parseMod.widthOf(node.child, this.state);
      const start = pos - width[1];
      if (start >= 0) {
        hit = this.matchNode(node.child, start, flags,
          (end) => {
            if (end !== pos) return false;
            hit = true;
            return true;
          });
      }
    } else {
      hit = this.matchNode(node.child, pos, flags, () => true);
    }
    this.restore(saved);
    if (hit === negative) return false;
    return k(pos);
  }

  categoryHit(which, cp, flags) {
    const ascii = (flags & ASCII) !== 0;
    const positive = inCategory(which.toLowerCase(), cp, ascii);
    return which === which.toLowerCase() ? positive : !positive;
  }

  atAnchor(kind, pos, flags) {
    switch (kind) {
      case 'begin_string':
        return pos === 0;
      case 'end_string':
        return pos === this.length;
      case 'caret':
        return pos === 0 ||
          ((flags & MULTILINE) !== 0 && this.codepoints[pos - 1] === '\n');
      case 'dollar':
        if ((flags & MULTILINE) !== 0) {
          return pos === this.length || this.codepoints[pos] === '\n';
        }
        return pos === this.length ||
          (pos === this.length - 1 && this.codepoints[pos] === '\n');
      case 'word_boundary':
        return this.isWordBoundary(pos, flags, false);
      case 'non_word_boundary':
        return this.isWordBoundary(pos, flags, true);
      default:
        throw new Error('unknown anchor ' + kind);
    }
  }

  isWordBoundary(pos, flags, wantInside) {
    const before = pos > 0 ? this.isWordAt(pos - 1, flags) : false;
    const at = pos < this.length ? this.isWordAt(pos, flags) : false;
    return (before === at) === wantInside;
  }

  isWordAt(index, flags) {
    return inCategory('w', this.codepoints[index].codePointAt(0), (flags & ASCII) !== 0);
  }

  inCharSet(node, cp, flags) {
    if ((flags & IGNORECASE) === 0) {
      return this.rawInCharSet(node, cp, flags);
    }
    for (const variant of caseVariants(cp)) {
      if (this.rawInCharSet(node, variant, flags)) return true;
    }
    return false;
  }

  rawInCharSet(node, cp, flags) {
    for (const item of node.items) {
      if (item instanceof Literal) {
        if (item.cp === cp) return true;
      } else if (item instanceof Category) {
        if (this.categoryHit(item.which, cp, flags)) return true;
      } else if (Array.isArray(item) && item[0] === RANGE) {
        if (cp >= item[1] && cp <= item[2]) return true;
      }
    }
    return false;
  }
}

/** re.search over an already parsed pattern. */
function search(parsed, string) {
  const matcher = new Matcher(string, parsed.state.groups - 1);
  return matcher.search(parsed.ast, parsed.state, parsed.state.flags);
}

module.exports = { search, needsInterpreter };
