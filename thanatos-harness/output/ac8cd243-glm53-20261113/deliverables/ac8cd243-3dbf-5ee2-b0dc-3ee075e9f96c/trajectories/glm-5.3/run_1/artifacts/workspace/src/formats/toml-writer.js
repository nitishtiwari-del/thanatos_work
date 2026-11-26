/**
 * The TOML document serializer, mirroring the `toml` crate's
 * `to_string_pretty`.
 * @module toml-writer
 */

import { encodeF32, encodeF64, encodeKey, encodeString } from './toml-encode.js';

/** @typedef {import('./value-tree.js').TypedValue} TypedValue */

/**
 * The strategies the serializer uses for a value.
 * @enum {string}
 */
const Strategy = {
  Value: 'Value',
  Table: 'Table',
  ArrayOfTables: 'ArrayOfTables',
  Skip: 'Skip',
};

/**
 * Encode a typed value tree as a pretty TOML document.
 * @param {TypedValue} tree - The root struct to encode.
 * @returns {string} The TOML text.
 */
export function serializeDocument(tree) {
  if (tree.kind !== 'struct') {
    throw new Error(`unsupported ${tree.kind} type`);
  }
  const buffer = new Buffer();
  const table = buffer.rootTable();
  writeTable(buffer, table, tree);
  buffer.push(table);
  return buffer.intoString();
}

/**
 * The value inside an option, the way `serialize_some` walks into it.
 * @param {TypedValue} tree - The value to unwrap.
 * @returns {TypedValue} The value the option holds.
 */
function unwrap(tree) {
  return tree.kind === 'some' ? tree.inner : tree;
}

/**
 * Decide how a value is written, mirroring the `toml` crate's walk of a value.
 * @param {TypedValue} tree - The value to inspect.
 * @returns {string} One of the strategies in `Strategy`.
 */
function strategy(tree) {
  switch (tree.kind) {
    case 'struct':
    case 'map':
      return Strategy.Table;
    case 'seq': {
      const items = tree.items;
      if (items.length === 0) return Strategy.Value;
      for (const item of items) {
        if (strategy(item) !== Strategy.Table) return Strategy.Value;
      }
      return Strategy.ArrayOfTables;
    }
    case 'some':
      return strategy(tree.inner);
    case 'none':
      return Strategy.Skip;
    default:
      return Strategy.Value;
  }
}

/**
 * Write a struct or map as a table body.
 * @param {Buffer} buffer - The buffer to write through.
 * @param {Table} table - The table being written.
 * @param {TypedValue} tree - The struct or map to write.
 * @returns {void}
 */
function writeTable(buffer, table, tree) {
  for (const [key, value] of tree.entries) {
    writeEntry(buffer, table, key, value);
  }
}

/**
 * Write one entry of a table.
 * @param {Buffer} buffer - The buffer to write through.
 * @param {Table} table - The table being written.
 * @param {string} key - The raw key.
 * @param {TypedValue} value - The value of the entry.
 * @returns {void}
 */
function writeEntry(buffer, table, key, value) {
  switch (strategy(value)) {
    case Strategy.Value: {
      const dst = buffer.ensureBody(table);
      dst.push(encodeKey(key), ' ', '=', ' ');
      writeValue(dst, value);
      dst.push('\n');
      break;
    }
    case Strategy.ArrayOfTables: {
      const encodedKey = buffer.childEncodedKey(table, key);
      for (const item of value.items) {
        const child = buffer.elementTable(encodedKey);
        writeTable(buffer, child, unwrap(item));
        buffer.push(child);
      }
      break;
    }
    case Strategy.Table: {
      const child = buffer.childTable(table, key);
      writeTable(buffer, child, unwrap(value));
      buffer.push(child);
      break;
    }
    default:
      // Silently drop the key-value pair.
      break;
  }
}

/**
 * The TOML document buffer.
 *
 * Body text is written to the output; a table's late key-value pairs are
 * inserted at the offset where its children began, so they stay ahead of the
 * sub-tables that were written to the output first.
 */
class Buffer {
  constructor() {
    /** @type {string[]} The pieces of the output body. */
    this.output = [];
    /** @type {string} The joined output text. */
    this.text = '';
    /** @type {Map<string, string>} The insertions, by `offset:pos`. */
    this.insertions = new Map();
    /** @type {number} The next table position. */
    this.nextPos = 0;
  }

  /**
   * Create the root table.
   * @returns {Table} The root table.
   */
  rootTable() {
    return this.newTable('');
  }

  /**
   * Create a table for a child of a parent table.
   * @param {Table} parent - The parent table.
   * @param {string} key - The raw key of the child.
   * @returns {Table} The child table.
   */
  childTable(parent, key) {
    const encodedKey = this.childEncodedKey(parent, key);
    return this.newTable(encodedKey);
  }

  /**
   * The encoded key of a child of a parent table.
   * @param {Table} parent - The parent table.
   * @param {string} key - The raw key of the child.
   * @returns {string} The encoded key path.
   */
  childEncodedKey(parent, key) {
    const encoded = encodeKey(key);
    this.beginChildren(parent);
    return parent.encodedKey === '' ? encoded : `${parent.encodedKey}.${encoded}`;
  }

  /**
   * Create a table for an element of an array of tables.
   * @param {string} encodedKey - The encoded key of the array.
   * @returns {Table} The element table.
   */
  elementTable(encodedKey) {
    const table = this.newTable(encodedKey);
    table.isArray = true;
    return table;
  }

  /**
   * Create a table.
   * @param {string} encodedKey - The encoded key path of the table.
   * @returns {Table} The table.
   */
  newTable(encodedKey) {
    const table = new Table(encodedKey, this.nextPos);
    this.nextPos += 1;
    return table;
  }

  /**
   * Record where a table's children begin.
   * @param {Table} table - The table.
   * @returns {void}
   */
  beginChildren(table) {
    if (table.insertAt === null) {
      if (table.isArray && !table.started) {
        this.ensureBody(table);
      }
      table.insertAt = this.text.length;
    }
  }

  /**
   * The body a table's key-value pairs are written to.
   *
   * The first write also emits the table header, after a blank line when it is
   * not at the very start of the document.
   * @param {Table} table - The table.
   * @returns {Sink} The body to append to.
   */
  ensureBody(table) {
    let dst;
    let offset;
    if (table.insertAt !== null) {
      offset = table.insertAt;
      const name = `${offset}:${table.pos}`;
      if (!this.insertions.has(name)) {
        this.insertions.set(name, '');
      }
      dst = new InsertionSink(this.insertions, name);
    } else {
      offset = this.text.length;
      dst = new OutputSink(this);
    }
    if (!table.started) {
      if (offset !== 0) {
        dst.push('\n');
      }
      this.writeHeader(dst, table);
      table.started = true;
    }
    return dst;
  }

  /**
   * Write a table header into a body.
   * @param {Sink} dst - The body.
   * @param {Table} table - The table.
   * @returns {void}
   */
  writeHeader(dst, table) {
    if (table.encodedKey !== '') {
      if (table.isArray) {
        dst.push('[[', table.encodedKey, ']]', '\n');
      } else {
        dst.push('[', table.encodedKey, ']', '\n');
      }
    }
  }

  /**
   * Append to the output body.
   * @param {string} text - The text to append.
   * @returns {void}
   */
  append(text) {
    this.output.push(text);
    this.text += text;
  }

  /**
   * Finish a table, writing an empty header when it holds nothing at all.
   * @param {Table} table - The table.
   * @returns {void}
   */
  push(table) {
    if (requiredTable(table)) {
      this.ensureBody(table);
    }
  }

  /**
   * The rendered document.
   * @returns {string} The TOML text.
   */
  intoString() {
    let text = this.output.join('');
    const keys = [...this.insertions.keys()].sort(compareInsertionKeys).reverse();
    for (const key of keys) {
      const at = Number(key.slice(0, key.indexOf(':')));
      let piece = /** @type {string} */ (this.insertions.get(key));
      if (at === 0 && text.length > 0) {
        piece += '\n';
      }
      text = text.slice(0, at) + piece + text.slice(at);
    }
    return text;
  }
}

/**
 * Compare insertion keys by offset and then by table position.
 * @param {string} a - The first key.
 * @param {string} b - The second key.
 * @returns {number} The order of the keys.
 */
function compareInsertionKeys(a, b) {
  const aOffset = Number(a.slice(0, a.indexOf(':')));
  const bOffset = Number(b.slice(0, b.indexOf(':')));
  if (aOffset !== bOffset) return aOffset - bOffset;
  return Number(a.slice(a.indexOf(':') + 1)) - Number(b.slice(b.indexOf(':') + 1));
}

/**
 * The body of a table that text can be appended to.
 */
class Sink {
  /**
   * Append text to the body.
   * @param {...string} _pieces - The text to append.
   * @returns {void}
   */
  push(..._pieces) {
    throw new Error('abstract sink');
  }
}

/**
 * The body of a table writing straight to the output.
 */
class OutputSink extends Sink {
  /**
   * Create an output sink.
   * @param {Buffer} buffer - The buffer to append to.
   */
  constructor(buffer) {
    super();
    this.buffer = buffer;
  }

  /** @inheritdoc */
  push(...pieces) {
    this.buffer.append(pieces.join(''));
  }
}

/**
 * The body of a table writing into an insertion of the buffer.
 */
class InsertionSink extends Sink {
  /**
   * Create an insertion sink.
   * @param {Map<string, string>} insertions - The insertions of the buffer.
   * @param {string} name - The insertion key.
   */
  constructor(insertions, name) {
    super();
    this.insertions = insertions;
    this.name = name;
  }

  /** @inheritdoc */
  push(...pieces) {
    const previous = this.insertions.get(this.name) || '';
    this.insertions.set(this.name, previous + pieces.join(''));
  }
}

/**
 * Whether a table needs an explicit header because it holds nothing at all.
 * @param {Table} table - The table.
 * @returns {boolean} True when the header must be written.
 */
function requiredTable(table) {
  return !table.started && table.insertAt === null && table.encodedKey !== '';
}

/**
 * A table being written.
 */
class Table {
  /**
   * Create a table.
   * @param {string} encodedKey - The encoded key path.
   * @param {number} pos - The creation order of the table.
   */
  constructor(encodedKey, pos) {
    /** @type {string} The encoded key path. */
    this.encodedKey = encodedKey;
    /** @type {number} The creation order of the table. */
    this.pos = pos;
    /** @type {number | null} Where this table's children are inserted. */
    this.insertAt = null;
    /** @type {boolean} Whether the header or body has been written. */
    this.started = false;
    /** @type {boolean} Whether this is an element of an array of tables. */
    this.isArray = false;
  }
}

/**
 * Write an inline value after `key = `.
 * @param {Sink} dst - The body to write to.
 * @param {TypedValue} tree - The value to write.
 * @returns {void}
 */
function writeValue(dst, tree) {
  switch (tree.kind) {
    case 'bool':
      dst.push(tree.value ? 'true' : 'false');
      break;
    case 'str':
      dst.push(encodeString(tree.value));
      break;
    case 'f32':
      dst.push(encodeF32(tree.value));
      break;
    case 'f64':
      dst.push(encodeF64(tree.value));
      break;
    case 'i8':
    case 'i16':
    case 'i32':
    case 'i64':
    case 'isize':
    case 'u8':
    case 'u16':
    case 'u32':
    case 'u64':
    case 'usize':
      dst.push(tree.value.toString());
      break;
    case 'none':
      throw new Error('unsupported None value');
    case 'some':
      writeValue(dst, tree.inner);
      break;
    case 'seq':
      writeArray(dst, tree.items);
      break;
    case 'map':
    case 'struct':
      writeInlineTable(dst, tree.entries);
      break;
    default:
      throw new Error(`unsupported ${tree.kind} type`);
  }
}

/**
 * Write an array, with one item per line when it holds two or more items.
 * @param {Sink} dst - The body to write to.
 * @param {TypedValue[]} items - The items of the array.
 * @returns {void}
 */
function writeArray(dst, items) {
  const multiline = items.length >= 2;
  dst.push('[');
  for (let i = 0; i < items.length; i++) {
    if (multiline) {
      dst.push('\n    ');
    } else if (i > 0) {
      dst.push(', ');
    }
    writeValue(dst, items[i]);
    if (multiline) {
      dst.push(',');
    }
  }
  if (multiline) {
    dst.push('\n');
  }
  dst.push(']');
}

/**
 * Write an inline table, skipping the entries whose value is `None`.
 * @param {Sink} dst - The body to write to.
 * @param {[string, TypedValue][]} entries - The entries to write.
 * @returns {void}
 */
function writeInlineTable(dst, entries) {
  dst.push('{');
  let seenValue = false;
  for (const [key, value] of entries) {
    if (value.kind === 'none') {
      continue;
    }
    if (seenValue) {
      dst.push(',');
    }
    seenValue = true;
    dst.push(' ', encodeKey(key), ' = ');
    writeValue(dst, value);
  }
  if (seenValue) {
    dst.push(' ');
  }
  dst.push('}');
}
