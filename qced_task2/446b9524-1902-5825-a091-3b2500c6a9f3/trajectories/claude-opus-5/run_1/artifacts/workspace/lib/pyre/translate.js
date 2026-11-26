'use strict';

/**
 * Translation of a parsed Python pattern into an equivalent JavaScript
 * regular expression. Everything where the two engines disagree -- the
 * string anchors, `$` before a trailing newline, the Unicode aware character
 * classes and word boundaries, the dot and scoped case insensitivity -- is
 * resolved in favour of Python.
 */

const { ReError } = require('../errors');
const { codePoints } = require('../pystr');
const { FLAG, MAXREPEAT, MAXCODEPOINT, getWidth } = require('./parse');

// ---------------------------------------------------------------------------
// Translation of the parse tree into a JavaScript regular expression
// ---------------------------------------------------------------------------

const WORD_UNICODE = '\\p{L}\\p{N}_';
const WORD_ASCII = 'a-zA-Z0-9_';
const DIGIT_ASCII_RANGES = [[0x30, 0x39]];
const WORD_ASCII_RANGES = [
  [0x30, 0x39],
  [0x41, 0x5a],
  [0x5f, 0x5f],
  [0x61, 0x7a],
];
const SPACE_ASCII_RANGES = [
  [0x09, 0x0d],
  [0x20, 0x20],
];
// Python's Unicode \s, which also covers the C1 separators and NEL
const SPACE_UNICODE_RANGES = [
  [0x09, 0x0d],
  [0x1c, 0x20],
  [0x85, 0x85],
  [0xa0, 0xa0],
  [0x1680, 0x1680],
  [0x2000, 0x200a],
  [0x2028, 0x2029],
  [0x202f, 0x202f],
  [0x205f, 0x205f],
  [0x3000, 0x3000],
];

// Characters Python's IGNORECASE treats as equal although they are not each
// other's simple case mapping (sre_compile._equivalences).
const CASE_EQUIVALENCES = [
  [0x69, 0x131],
  [0x73, 0x17f],
  [0xb5, 0x3bc],
  [0x345, 0x3b9, 0x1fbe],
  [0x390, 0x1fd3],
  [0x3b0, 0x1fe3],
  [0x3b2, 0x3d0],
  [0x3b5, 0x3f5],
  [0x3b8, 0x3d1, 0x3f4],
  [0x3ba, 0x3f0],
  [0x3c0, 0x3d6],
  [0x3c1, 0x3f1],
  [0x3c2, 0x3c3],
  [0x3c6, 0x3d5],
  [0x1e60, 0x1e61, 0x1e9b],
  [0x1c80, 0x412, 0x432],
  [0x1c81, 0x434, 0x414],
  [0x1c82, 0x43e, 0x41e],
  [0x1c83, 0x441, 0x421],
  [0x1c84, 0x1c85, 0x442, 0x422],
  [0x1c86, 0x44a, 0x42a],
  [0x1c87, 0x463, 0x462],
  [0x1c88, 0xa64b, 0xa64a],
  [0x1e9e, 0xdf],
  [0xfb05, 0xfb06],
];

// Expanding a case insensitive range character by character is only sensible
// for ranges of a reasonable size.
const MAX_CASE_EXPANDED_RANGE = 0x1000;

function invertRanges(ranges) {
  const sorted = [...ranges].sort((a, b) => a[0] - b[0]);
  const inverted = [];
  let next = 0;
  for (const [lo, hi] of sorted) {
    if (lo > next) {
      inverted.push([next, lo - 1]);
    }
    next = Math.max(next, hi + 1);
  }
  if (next <= MAXCODEPOINT) {
    inverted.push([next, MAXCODEPOINT]);
  }
  return inverted;
}

function escapeCodePoint(cp) {
  if ((cp >= 0x30 && cp <= 0x39) || (cp >= 0x41 && cp <= 0x5a) || (cp >= 0x61 && cp <= 0x7a)) {
    return String.fromCodePoint(cp);
  }
  if (cp <= 0xff) {
    return '\\x' + cp.toString(16).padStart(2, '0');
  }
  if (cp <= 0xffff) {
    return '\\u' + cp.toString(16).padStart(4, '0');
  }
  return '\\u{' + cp.toString(16) + '}';
}

function rangesToClassContent(ranges) {
  return ranges
    .map(([lo, hi]) =>
      lo === hi ? escapeCodePoint(lo) : `${escapeCodePoint(lo)}-${escapeCodePoint(hi)}`
    )
    .join('');
}

function wordClass(flags) {
  return flags & FLAG.ASCII ? `[${WORD_ASCII}]` : `[${WORD_UNICODE}]`;
}

/**
 * A character category as either character class content or, when the
 * category cannot be written inside a JavaScript class, a standalone
 * alternative matching a single character.
 */
function categorySource(name, flags) {
  const ascii = flags & FLAG.ASCII;
  switch (name) {
    case 'digit':
      return { content: ascii ? rangesToClassContent(DIGIT_ASCII_RANGES) : '\\p{Nd}' };
    case 'not_digit':
      return {
        content: ascii ? rangesToClassContent(invertRanges(DIGIT_ASCII_RANGES)) : '\\P{Nd}',
      };
    case 'space':
      return {
        content: rangesToClassContent(ascii ? SPACE_ASCII_RANGES : SPACE_UNICODE_RANGES),
      };
    case 'not_space':
      return {
        content: rangesToClassContent(
          invertRanges(ascii ? SPACE_ASCII_RANGES : SPACE_UNICODE_RANGES)
        ),
      };
    case 'word':
      return { content: ascii ? WORD_ASCII : WORD_UNICODE };
    case 'not_word':
      return ascii
        ? { content: rangesToClassContent(invertRanges(WORD_ASCII_RANGES)) }
        : { alternative: `[^${WORD_UNICODE}]` };
    default:
      throw new Error(`unsupported category ${name}`);
  }
}

function caseEquivalents(cp) {
  const char = String.fromCodePoint(cp);
  const equivalents = new Set([cp]);
  for (const variant of [char.toLowerCase(), char.toUpperCase()]) {
    if (codePoints(variant).length === 1) {
      equivalents.add(variant.codePointAt(0));
    }
  }
  for (const group of CASE_EQUIVALENCES) {
    if (group.includes(cp)) {
      for (const member of group) {
        equivalents.add(member);
      }
    }
  }
  return [...equivalents];
}

function literalClassContent(cp, flags, ctx) {
  if (ctx.expandCase && flags & FLAG.IGNORECASE) {
    return caseEquivalents(cp).map(escapeCodePoint).join('');
  }
  return escapeCodePoint(cp);
}

function rangeClassContent(lo, hi, flags, ctx) {
  const content = `${escapeCodePoint(lo)}-${escapeCodePoint(hi)}`;
  if (!(ctx.expandCase && flags & FLAG.IGNORECASE) || hi - lo > MAX_CASE_EXPANDED_RANGE) {
    return content;
  }
  const extra = new Set();
  for (let cp = lo; cp <= hi; cp += 1) {
    for (const equivalent of caseEquivalents(cp)) {
      if (equivalent < lo || equivalent > hi) {
        extra.add(equivalent);
      }
    }
  }
  return content + [...extra].map(escapeCodePoint).join('');
}

function renderClass(items, flags, ctx) {
  let negate = false;
  const content = [];
  const alternatives = [];
  for (const item of items) {
    switch (item.type) {
      case 'negate':
        negate = true;
        break;
      case 'literal':
        content.push(literalClassContent(item.ch, flags, ctx));
        break;
      case 'range':
        content.push(rangeClassContent(item.lo, item.hi, flags, ctx));
        break;
      case 'category': {
        const source = categorySource(item.name, flags);
        if (source.content !== undefined) {
          content.push(source.content);
        } else {
          alternatives.push(source.alternative);
        }
        break;
      }
      default:
        throw new Error(`unsupported character set item ${item.type}`);
    }
  }

  if (!alternatives.length) {
    return `[${negate ? '^' : ''}${content.join('')}]`;
  }
  // A character set is the union of its parts, which lets categories that
  // cannot live inside a JavaScript class be written as alternatives.
  const union = (content.length ? [`[${content.join('')}]`] : []).concat(alternatives).join('|');
  return negate ? `(?:(?!${union})[\\s\\S])` : `(?:${union})`;
}

function renderAt(kind, flags) {
  const multiline = flags & FLAG.MULTILINE;
  switch (kind) {
    case 'beginning':
      return multiline ? '(?:(?<![\\s\\S])|(?<=\\n))' : '(?<![\\s\\S])';
    case 'end':
      // Python's $ also matches just before a newline at the end of the string
      return multiline ? '(?:(?=\\n)|(?![\\s\\S]))' : '(?=\\n?(?![\\s\\S]))';
    case 'beginning_string':
      return '(?<![\\s\\S])';
    case 'end_string':
      return '(?![\\s\\S])';
    case 'boundary': {
      const word = wordClass(flags);
      return `(?:(?<!${word})(?=${word})|(?<=${word})(?!${word}))`;
    }
    case 'non_boundary': {
      const word = wordClass(flags);
      // Python's \B never matches in an empty string, hence the guard
      return (
        '(?:(?<=[\\s\\S])|(?=[\\s\\S]))' +
        `(?:(?<=${word})(?=${word})|(?<!${word})(?!${word}))`
      );
    }
    default:
      throw new Error(`unsupported anchor ${kind}`);
  }
}

function renderQuantifier(node) {
  if (node.min === 0 && node.max === MAXREPEAT) {
    return '*';
  }
  if (node.min === 1 && node.max === MAXREPEAT) {
    return '+';
  }
  if (node.min === 0 && node.max === 1) {
    return '?';
  }
  if (node.max === MAXREPEAT) {
    return `{${node.min},}`;
  }
  if (node.min === node.max) {
    return `{${node.min}}`;
  }
  return `{${node.min},${node.max}}`;
}

function renderNode(node, flags, ctx) {
  switch (node.type) {
    case 'literal': {
      if (ctx.expandCase && flags & FLAG.IGNORECASE) {
        const equivalents = caseEquivalents(node.ch);
        if (equivalents.length > 1) {
          return `[${equivalents.map(escapeCodePoint).join('')}]`;
        }
      }
      return escapeCodePoint(node.ch);
    }
    case 'any':
      return flags & FLAG.DOTALL ? '[\\s\\S]' : '[^\\n]';
    case 'in':
      return renderClass(node.items, flags, ctx);
    case 'at':
      return renderAt(node.kind, flags);
    case 'branch':
      return `(?:${node.items.map((item) => renderNodes(item, flags, ctx)).join('|')})`;
    case 'max_repeat':
    case 'min_repeat': {
      const inner = renderNodes(node.item, flags, ctx);
      const lazy = node.type === 'min_repeat' ? '?' : '';
      return `(?:${inner})${renderQuantifier(node)}${lazy}`;
    }
    case 'subpattern': {
      const inner = renderNodes(node.p, (flags | node.addFlags) & ~node.delFlags, ctx);
      if (node.group === null) {
        return `(?:${inner})`;
      }
      const name = ctx.groupNames.get(node.group);
      return name === undefined ? `(${inner})` : `(?<${name}>${inner})`;
    }
    case 'groupref':
      return `\\${node.group}`;
    case 'assert':
    case 'assert_not': {
      if (node.dir < 0) {
        const [lo, hi] = getWidth(node.p);
        if (lo !== hi) {
          throw new ReError('look-behind requires fixed-width pattern');
        }
      }
      const inner = renderNodes(node.p, flags, ctx);
      if (node.dir > 0) {
        return node.type === 'assert' ? `(?=${inner})` : `(?!${inner})`;
      }
      return node.type === 'assert' ? `(?<=${inner})` : `(?<!${inner})`;
    }
    case 'groupref_exists':
      throw new Error('conditional group references are not supported');
    default:
      throw new Error(`unsupported pattern element ${node.type}`);
  }
}

function renderNodes(nodes, flags, ctx) {
  return nodes.map((node) => renderNode(node, flags, ctx)).join('');
}
/** Build the JavaScript RegExp that matches like the Python pattern. */
function toRegExp({ nodes, state }) {
  const groupNames = new Map();
  for (const [name, gid] of state.groupdict) {
    groupNames.set(gid, name);
  }
  const ctx = { groupNames, expandCase: state.scopedIgnorecase };
  const source = renderNodes(nodes, state.flags, ctx);
  const flags = state.flags & FLAG.IGNORECASE && !ctx.expandCase ? 'ui' : 'u';
  return new RegExp(source, flags);
}

module.exports = { toRegExp };
