/**
 * Table-like TOML items and the `item()` factory, mirroring tomlkit.
 */

const {
  BASIC_ESCAPES,
  Bool,
  DateTimeItem,
  FloatItem,
  Integer,
  Key,
  NullItem,
  StringType,
  TomlString,
  Trivia,
  Whitespace,
  escapeString,
  singleKey,
} = require("./items.js");
const { PyDateTime } = require("../py/values.js");

/** A table of values, with or without a header. */
class Table {
  /**
   * @param {object} value The container.
   * @param {Trivia} trivia The trivia.
   * @param {boolean} isAotElement Whether the table is an array-of-tables element.
   * @param {string|null} [name] The table's name.
   * @param {string|null} [displayName] The name to render in the header.
   * @param {boolean|null} [isSuperTable] Whether the table is a super table.
   */
  constructor(value, trivia, isAotElement, name = null, displayName = null, isSuperTable = null) {
    this.value = value;
    this.trivia = trivia;
    this._isAotElement = isAotElement;
    this.name = name;
    this.displayName = displayName;
    this._isSuperTable = isSuperTable;
  }

  /**
   * Whether the table is an array-of-tables element.
   */
  get isAotElement() {
    return this._isAotElement;
  }

  /**
   * Whether the table is a super table (a pure path prefix).
   */
  isSuperTable() {
    if (this._isSuperTable !== null) return this._isSuperTable;
    if (this.value.map.size === 0) return false;
    for (const [key, child] of this.value.body) {
      if (key === null) continue;
      if (!(child instanceof Table) && !(child instanceof AoT)) return false;
      if (key.isDotted) return false;
    }
    return true;
  }

  /**
   * Drop the display name, so children recompute their paths.
   */
  invalidateDisplayName() {
    this.displayName = null;
    for (const [, child] of this.value.body) {
      if (child instanceof Table || child instanceof AoT) child.invalidateDisplayName();
    }
  }

  /**
   * Get an item by key, like `Table.__getitem__`.
   *
   * @param {string} key The key.
   * @returns {*} The item.
   */
  item(key) {
    return this.value.item(key);
  }

  /**
   * Get a value by key.
   *
   * @param {string} key The key.
   * @returns {*} The value.
   */
  get(key) {
    const item = this.value.item(key);
    if (item === undefined) return undefined;
    if (item instanceof Table || item instanceof AoT || item instanceof InlineTable || item instanceof MergedFragments) return item;
    return item.value;
  }

  /**
   * Whether the table has a key.
   *
   * @param {string} key The key.
   * @returns {boolean} Whether it has the key.
   */
  has(key) {
    return this.value.has(key);
  }

  /**
   * Set a value by key, like `Table.__setitem__`.
   *
   * @param {string} key The key.
   * @param {*} value The value.
   */
  set(key, value) {
    this.value.set(key, value);
  }

  /**
   * The plain values of the table.
   */
  unwrap() {
    return this.value.unwrap();
  }

  /**
   * Render the table.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.value.asString();
  }
}

/** An array of tables. */
class AoT {
  /**
   * @param {Array} body The tables.
   * @param {string|null} [name] The array's name.
   * @param {boolean} [parsed] Whether the array was parsed.
   */
  constructor(body, name = null, parsed = false) {
    this.name = name;
    this._body = [];
    this._parsed = parsed;
    this.trivia = new Trivia("", "", "", "");
    for (const table of body) this.append(table);
  }

  /**
   * The tables.
   */
  get body() {
    return this._body;
  }

  /**
   * Append a table.
   *
   * @param {Table} table The table.
   */
  append(table) {
    this.insert(this._body.length, table);
  }

  /**
   * Insert a table, adding the blank line separators tomlkit adds.
   *
   * @param {number} index The index.
   * @param {Table} table The table.
   */
  insert(index, table) {
    if (!(table instanceof Table)) {
      throw new Error("Unsupported insert value type");
    }
    const length = this._body.length;
    if (index < 0) index += length;
    if (index < 0) index = 0;
    else if (index >= length) index = length;
    const prevTable = index > 0 && length > 0 ? this._body[index - 1] : null;
    const nextTable = index < length - 1 ? this._body[index + 1] : null;
    if (!this._parsed) {
      if (prevTable !== null && !table.trivia.indent.includes("\n")) {
        table.trivia.indent = `\n${table.trivia.indent}`;
      }
      if (nextTable !== null && !nextTable.trivia.indent.includes("\n")) {
        nextTable.trivia.indent = `\n${nextTable.trivia.indent}`;
      }
    }
    this._body.splice(index, 0, table);
  }

  /**
   * The plain values of the tables.
   */
  unwrap() {
    return this._body.map((table) => table.unwrap());
  }

  /**
   * Render the tables.
   *
   * @returns {string} The text.
   */
  asString() {
    return this._body.map((table) => table.asString()).join("");
  }

  /**
   * Drop the display names.
   */
  invalidateDisplayName() {
    for (const table of this._body) table.invalidateDisplayName();
  }
}

/** An inline table. */
class InlineTable {
  /**
   * @param {object} value The container.
   * @param {Trivia} trivia The trivia.
   */
  constructor(value, trivia) {
    this.value = value;
    this.trivia = trivia;
  }

  /**
   * The plain values.
   */
  unwrap() {
    return this.value.unwrap();
  }

  /**
   * Render the inline table.
   *
   * Parsed inline tables keep their raw text; created ones render inline.
   *
   * @returns {string} The text.
   */
  asString() {
    if (this.rawText !== undefined) return this.rawText;
    const parts = [];
    for (const [key, item] of this.value.body) {
      if (key === null) continue;
      let text = "";
      if (item.trivia.indent !== "" && !item.trivia.indent.includes("\n")) text += " ";
      text += `${key.asString()} = ${item.asString()}`;
      if (item.trivia.comment !== "") text += `${item.trivia.commentWs}${item.trivia.comment}`;
      parts.push(text);
    }
    const inner = parts.join(",");
    return `{${inner}${inner === "" ? "" : " "}}`;
  }
}

/** A TOML array. */
class ArrayItem {
  /**
   * @param {Array} items The items.
   * @param {Trivia} trivia The trivia.
   * @param {string} indent The indent for multiline arrays.
   */
  constructor(items, trivia, indent = "") {
    this.items = items;
    this.trivia = trivia;
    this.indent = indent;
  }

  /**
   * The plain values.
   */
  get value() {
    return this.items.map((item) => (item instanceof Table || item instanceof AoT || item instanceof InlineTable ? item.unwrap() : item.value));
  }

  /**
   * Render the array.
   *
   * Parsed arrays keep their raw text; created arrays render inline.
   *
   * @returns {string} The text.
   */
  asString() {
    if (this.rawText !== undefined) return this.rawText;
    if (this.items.length === 0) return "[]";
    const rendered = this.items.map((item) => item.asString());
    return `[${rendered.join(", ")}]`;
  }
}

/**
 * Whether a value is a plain object (a mapping).
 *
 * @param {*} value The value.
 * @returns {boolean} Whether it is an object.
 */
function isPlainObject(value) {
  if (value === null || typeof value !== "object" || Array.isArray(value)) return false;
  return value.constructor === Object;
}

/**
 * Create a TOML item from a plain value, like tomlkit's `item()`.
 *
 * @param {*} value The value.
 * @param {object|null} [parent] The parent item.
 * @returns {*} The item.
 */
function item(value, parent = null) {
  if (
    value instanceof Table ||
    value instanceof AoT ||
    value instanceof InlineTable ||
    value instanceof TomlString ||
    value instanceof Integer ||
    value instanceof FloatItem ||
    value instanceof Bool ||
    value instanceof DateTimeItem ||
    value instanceof ArrayItem ||
    value instanceof NullItem ||
    value instanceof Whitespace ||
    (value !== null && typeof value === "object" && typeof value.asString === "function" && typeof value.trivia === "object")
  ) {
    return value;
  }
  const { Container } = require("./container.js");
  if (value instanceof Container) {
    // Assigning a document or table to a key creates a table, like tomlkit.
    return new Table(value, new Trivia(), false);
  }
  if (typeof value === "boolean") {
    return new Bool(value, value ? "true" : "false", new Trivia());
  }
  if (typeof value === "number") {
    if (Number.isInteger(value)) {
      return new Integer(value, String(value), new Trivia());
    }
    return new FloatItem(value, pythonFloatRepr(value), new Trivia());
  }
  if (Array.isArray(value)) {
    const isTables = value.length > 0 && value.every((v) => isPlainObject(v));
    if (isTables && (parent === null || parent instanceof Table)) {
      const aot = new AoT([], null, false);
      for (const v of value) {
        aot.append(item(v, aot));
      }
      return aot;
    }
    const array = new ArrayItem([], new Trivia(), "");
    for (const v of value) {
      const child = item(v, array);
      array.items.push(child);
    }
    return array;
  }
  if (isPlainObject(value)) {
    const { Container: ContainerClass } = require("./container.js");
    if (parent instanceof ArrayItem || parent instanceof InlineTable) {
      const table = new InlineTable(new ContainerClass(true), new Trivia());
      for (const [k, v] of Object.entries(value)) {
        const child = item(v, table);
        child.trivia.trail = "";
        table.value.set(singleKey(k), child);
      }
      return table;
    }
    const isAotElement = parent instanceof AoT;
    const table = new Table(new ContainerClass(true), new Trivia(), isAotElement);
    for (const [k, v] of Object.entries(value)) {
      table.value.set(singleKey(k), item(v, table));
    }
    return table;
  }
  if (typeof value === "string") {
    return stringFromRaw(value);
  }
  if (value instanceof PyDateTime) {
    return new DateTimeItem(value, value.isoformat().replace("+00:00", "Z"), new Trivia());
  }
  throw new Error(`Unable to convert an object of ${typeof value} to a TOML item`);
}

/**
 * Create a string item, like tomlkit's `String.from_raw` with the default style.
 *
 * The default style is a single-line basic string, escaping control characters,
 * the quote character and backslashes.
 *
 * @param {string} value The string.
 * @returns {TomlString} The item.
 */
function stringFromRaw(value) {
  const escaped = escapeString(value, BASIC_ESCAPES);
  return new TomlString(StringType.SLB, value, escaped, new Trivia());
}

/**
 * Python's `repr` of a float, for rendering floats created from plain values.
 *
 * @param {number} value The value.
 * @returns {string} The text.
 */
function pythonFloatRepr(value) {
  if (Number.isNaN(value)) return "nan";
  if (value === Infinity) return "inf";
  if (value === -Infinity) return "-inf";
  let text = String(value);
  if (!text.includes(".") && !text.includes("e") && !text.includes("E")) text += ".0";
  return text;
}

/** A merged view of out-of-order table fragments, like tomlkit's proxy. */
class MergedFragments {
  /**
   * @param {Array} fragments The table fragments, in body order.
   */
  constructor(fragments) {
    this.fragments = fragments;
  }

  /**
   * The container of the fragment that has a key, or the last fragment.
   *
   * @param {string} key The key.
   * @returns {object} The container.
   */
  containerFor(key) {
    for (const fragment of this.fragments) {
      if (fragment instanceof Table && fragment.value.map.has(key)) return fragment.value;
      if (fragment instanceof MergedFragments && fragment.has(key)) return fragment;
    }
    const last = this.fragments[this.fragments.length - 1];
    return last instanceof Table ? last.value : last;
  }

  /**
   * Get an item by key.
   *
   * @param {string} key The key.
   * @returns {*} The item.
   */
  item(key) {
    return this.containerFor(key).item(key);
  }

  /**
   * Get a value by key.
   *
   * @param {string} key The key.
   * @returns {*} The value.
   */
  get(key) {
    const container = this.containerFor(key);
    const value = container instanceof MergedFragments ? container.get(key) : container.get(key);
    return value;
  }

  /**
   * Whether any fragment has a key.
   *
   * @param {string} key The key.
   * @returns {boolean} Whether it has the key.
   */
  has(key) {
    return this.fragments.some((fragment) => (fragment instanceof Table ? fragment.value.map.has(key) : fragment.has(key)));
  }

  /**
   * Set a value on the fragment that has the key, or the last fragment.
   *
   * @param {string} key The key.
   * @param {*} value The value.
   */
  set(key, value) {
    this.containerFor(key).set(key, value);
  }

  /**
   * Append a value to the last fragment.
   *
   * @param {string|object|null} key The key.
   * @param {*} value The value.
   */
  append(key, value) {
    const last = this.fragments[this.fragments.length - 1];
    if (last instanceof Table) last.value.append(key, value);
    else last.append(key, value);
  }

  /**
   * The merged plain values.
   */
  unwrap() {
    let out = {};
    for (const fragment of this.fragments) {
      const value = fragment.unwrap();
      if (isPlainObject(value)) out = deepMerge(out, value);
    }
    return out;
  }

  /**
   * Render the fragments in order.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.fragments.map((fragment) => fragment.asString()).join("");
  }
}

/**
 * Deep-merge two plain objects, like tomlkit's out-of-order proxy.
 *
 * @param {object} target The target.
 * @param {object} source The source.
 * @returns {object} The merged object.
 */
function deepMerge(target, source) {
  const out = { ...target };
  for (const [key, value] of Object.entries(source)) {
    if (Object.prototype.hasOwnProperty.call(out, key) && isPlainObject(out[key]) && isPlainObject(value)) {
      out[key] = deepMerge(out[key], value);
    } else {
      out[key] = value;
    }
  }
  return out;
}

module.exports = {
  AoT,
  ArrayItem,
  InlineTable,
  MergedFragments,
  Table,
  deepMerge,
  isPlainObject,
  item,
  stringFromRaw,
};
