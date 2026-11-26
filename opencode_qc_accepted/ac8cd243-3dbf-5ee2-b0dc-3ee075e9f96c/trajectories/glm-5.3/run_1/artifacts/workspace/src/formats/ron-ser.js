/**
 * The RON serializer, mirroring the `ron` crate's `to_string_pretty` with
 * `PrettyConfig::default`.
 * @module ron-ser
 */

import { debugF32, debugF64 } from '../rust.js';
import { DEBUG_ESCAPED_RANGES } from '../unicode-tables.js';
import { isXidContinue, isXidStart } from '../xid-tables.js';
import { buildTree } from './value-tree.js';

/** @typedef {import('./value-tree.js').TypedValue} TypedValue */

/**
 * The pretty layout settings, the `ron` crate's defaults.
 * @type {{newLine: string, indentor: string, separator: string}}
 */
const PRETTY = { newLine: '\n', indentor: '    ', separator: ' ' };

/**
 * The words that cannot be an identifier on their own.
 * @type {string[]}
 */
const RESERVED = [
  'true',
  'false',
  'Some',
  'None',
  'inf',
  'inff32',
  'inff64',
  'NaN',
  'NaNf32',
  'NaNf64',
];

/**
 * The recursion limit the `ron` crate works with.
 * @type {number}
 */
const RECURSION_LIMIT = 128;

/**
 * Encode a value as a pretty RON document.
 * @param {unknown} value - The value to encode.
 * @param {import('../schema.js').Schema} schema - The schema of the value.
 * @returns {string} The RON text.
 */
export function serialize(value, schema) {
  const serializer = new Serializer();
  serializer.writeRoot(buildTree(value, schema));
  return serializer.output.join('');
}

/**
 * The RON serializer state, the output text and the pretty indentation.
 */
class Serializer {
  constructor() {
    /** @type {string[]} The output, as pieces. */
    this.output = [];
    /** @type {number} The current indentation. */
    this.indent = 0;
    /** @type {boolean | null} Whether the compound being written is empty. */
    this.isEmpty = null;
    /** @type {number} The remaining recursion budget. */
    this.recursionLimit = RECURSION_LIMIT;
  }

  /**
   * Guard the recursion limit around writing a nested value.
   * @param {() => void} write - The write to guard.
   * @returns {void}
   */
  guarded(write) {
    if (this.recursionLimit === 0) {
      throw new Error('exceeded recursion limit');
    }
    this.recursionLimit -= 1;
    try {
      write();
    } finally {
      this.recursionLimit += 1;
    }
  }

  /**
   * Write the text of a value, guarded like the crate's member writes.
   * @param {TypedValue} tree - The value to write.
   * @returns {void}
   */
  serialize(tree) {
    this.guarded(() => this.serializeInner(tree));
  }

  /**
   * Write the top-level value, which the crate leaves unguarded.
   * @param {TypedValue} tree - The value to write.
   * @returns {void}
   */
  writeRoot(tree) {
    this.serializeInner(tree);
  }

  /**
   * Write the text of a value, without the recursion guard.
   * @param {TypedValue} tree - The value to write.
   * @returns {void}
   */
  serializeInner(tree) {
    switch (tree.kind) {
      case 'bool':
        this.output.push(tree.value ? 'true' : 'false');
        break;
      case 'f32':
        this.output.push(encodeFloat32(tree.value));
        break;
      case 'f64':
        this.output.push(encodeFloat64(tree.value));
        break;
      case 'str':
        this.output.push(escapeString(tree.value));
        break;
      case 'none':
        this.output.push('None');
        break;
      case 'some':
        this.output.push('Some(');
        this.serialize(tree.inner);
        this.output.push(')');
        break;
      case 'seq':
        this.writeCompound('[', tree.items, ']', (item, first) => {
          if (!first) {
            this.output.push(',', PRETTY.newLine);
          }
          this.writeIndent();
          this.serialize(item);
        });
        break;
      case 'map':
        this.output.push('{');
        this.startIndent(tree.entries.length === 0);
        try {
          let firstMap = true;
          for (const [key, item] of tree.entries) {
            if (!firstMap) {
              this.output.push(',', PRETTY.newLine);
            }
            firstMap = false;
            this.writeIndent();
            this.output.push(escapeString(key), ':', PRETTY.separator);
            this.serialize(item);
          }
          this.endIndent(firstMap);
        } finally {
          this.recursionLimit += 1;
        }
        this.output.push('}');
        break;
      case 'struct': {
        this.validateIdentifier(tree.name);
        this.output.push('(');
        this.startIndent(tree.entries.length === 0);
        try {
          let first = true;
          for (const [field, item] of tree.entries) {
            if (!first) {
              this.output.push(',', PRETTY.newLine);
            }
            first = false;
            this.writeIndent();
            this.writeIdentifier(field);
            this.output.push(':', PRETTY.separator);
            this.serialize(item);
          }
          this.endIndent(first);
        } finally {
          this.recursionLimit += 1;
        }
        this.output.push(')');
        break;
      }
      default:
        this.output.push(String(tree.value));
        break;
    }
  }

  /**
   * Write a compound with the pretty layout of a sequence.
   * @param {string} open - The opening text.
   * @param {TypedValue[]} items - The elements.
   * @param {string} close - The closing text.
   * @param {(item: TypedValue, first: boolean) => void} writeItem - The write of one element.
   * @returns {void}
   */
  writeCompound(open, items, close, writeItem) {
    this.output.push(open);
    this.startIndent(items.length === 0);
    try {
      let first = true;
      for (const item of items) {
        writeItem(item, first);
        first = false;
      }
      this.endIndent(first);
    } finally {
      // The crate's `Compound::drop` gives a budget unit back.
      this.recursionLimit += 1;
    }
    this.output.push(close);
  }

  /**
   * Write the newline that opens a non-empty compound.
   * @param {boolean} empty - Whether the compound has no members.
   * @returns {void}
   */
  startIndent(empty) {
    this.isEmpty = empty;
    this.indent += 1;
    if (!empty) {
      this.output.push(PRETTY.newLine);
    }
  }

  /**
   * Write the trailing member separator and the indentation that closes a
   * compound.
   * @param {boolean} empty - Whether the compound had no members.
   * @returns {void}
   */
  endIndent(empty) {
    if (!empty) {
      this.output.push(',', PRETTY.newLine);
    }
    this.indent -= 1;
    this.isEmpty = null;
    if (!empty) {
      this.output.push(PRETTY.indentor.repeat(Math.max(this.indent, 0)));
    }
  }

  /**
   * Write the indentation before a member.
   * @returns {void}
   */
  writeIndent() {
    this.output.push(PRETTY.indentor.repeat(this.indent));
  }

  /**
   * Write an identifier, raw when it is not a plain identifier.
   * @param {string} name - The identifier to write.
   * @returns {void}
   */
  writeIdentifier(name) {
    this.validateIdentifier(name);
    const chars = [...name];
    if (
      chars.length === 0 ||
      !isIdentFirstChar(chars[0]) ||
      !chars.slice(1).every((c) => isXidContinue(c.codePointAt(0))) ||
      RESERVED.includes(name)
    ) {
      this.output.push('r#');
    }
    this.output.push(name);
  }

  /**
   * Check that an identifier can be written, raw form included.
   * @param {string} name - The identifier to check.
   * @returns {void}
   */
  validateIdentifier(name) {
    if (name.length === 0 || ![...name].every((c) => isIdentRawChar(c.codePointAt(0)))) {
      throw new Error(`Invalid identifier ${name}`);
    }
  }
}

/**
 * Whether a character may start an identifier.
 * @param {string} char - The character.
 * @returns {boolean} True for a start character.
 */
function isIdentFirstChar(char) {
  return char === '_' || isXidStart(char.codePointAt(0));
}

/**
 * Whether a character may appear in a raw identifier.
 * @param {number} code - The code point.
 * @returns {boolean} True for a raw identifier character.
 */
function isIdentRawChar(code) {
  return code === 0x2e || code === 0x2b || code === 0x2d || isXidContinue(code);
}

/**
 * Format a 32-bit float the way RON writes it.
 * @param {number} value - The value an `f32` holds.
 * @returns {string} The RON text.
 */
function encodeFloat32(value) {
  if (Number.isNaN(value) && 1 / value < 0) {
    return `-${debugF32(value)}`;
  }
  return debugF32(value);
}

/**
 * Format a 64-bit float the way RON writes it.
 * @param {number} value - The float.
 * @returns {string} The RON text.
 */
function encodeFloat64(value) {
  if (Number.isNaN(value) && 1 / value < 0) {
    return `-${debugF64(value)}`;
  }
  return debugF64(value);
}

/**
 * Escape a string the way `char::escape_debug` does, in quotes.
 * @param {string} value - The string to escape.
 * @returns {string} The escaped string.
 */
export function escapeString(value) {
  let out = '"';
  for (const char of value) {
    const code = char.codePointAt(0);
    if (code === 0x00) {
      out += '\\0';
    } else if (code === 0x09) {
      out += '\\t';
    } else if (code === 0x0a) {
      out += '\\n';
    } else if (code === 0x0d) {
      out += '\\r';
    } else if (code === 0x5c) {
      out += '\\\\';
    } else if (code === 0x27) {
      out += "\\'";
    } else if (code === 0x22) {
      out += '\\"';
    } else if (inRanges(code, DEBUG_ESCAPED_RANGES)) {
      out += `\\u{${code.toString(16)}}`;
    } else {
      out += char;
    }
  }
  return `${out}"`;
}

/**
 * Check that a code point is in a table of ranges.
 * @param {number} code - The code point.
 * @param {[number, number][]} table - The ranges.
 * @returns {boolean} True when the code point is in one of the ranges.
 */
function inRanges(code, table) {
  let low = 0;
  let high = table.length - 1;
  while (low <= high) {
    const mid = (low + high) >> 1;
    const range = table[mid];
    if (code < range[0]) {
      high = mid - 1;
    } else if (code > range[1]) {
      low = mid + 1;
    } else {
      return true;
    }
  }
  return false;
}
