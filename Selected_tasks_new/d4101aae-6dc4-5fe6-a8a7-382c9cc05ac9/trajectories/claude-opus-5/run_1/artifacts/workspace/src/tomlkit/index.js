"use strict";

/**
 * A style preserving TOML parser and writer, modelled on tomlkit: parsing keeps
 * the original text of every item so that a document round-trips byte for byte,
 * and only the values that are replaced are re-rendered.
 */

const { PyDateTime } = require("../py/datetime");

/** Raised for invalid TOML, like tomlkit's `TOMLKitError`. */
class TOMLKitError extends Error {
  /** @param {string} message The error message. */
  constructor(message) {
    super(message);
    this.name = "TOMLKitError";
  }
}

const COMPACT_ESCAPES = {
  "\b": "\\b",
  "\t": "\\t",
  "\n": "\\n",
  "\f": "\\f",
  "\r": "\\r",
  '"': '\\"',
  "\\": "\\\\",
};

/**
 * Escape a string for a basic (double quoted) TOML string.
 *
 * @param {string} value The string value.
 * @returns {string} The escaped text without the quotes.
 */
function escapeString(value) {
  let output = "";
  for (const char of value) {
    const code = char.codePointAt(0);
    if (Object.prototype.hasOwnProperty.call(COMPACT_ESCAPES, char)) output += COMPACT_ESCAPES[char];
    else if (code < 0x20 || code === 0x7f) output += "\\u" + code.toString(16).padStart(4, "0");
    else output += char;
  }
  return output;
}

/** A scalar TOML value with its original text. */
class TomlValue {
  /**
   * @param {string} raw The original text.
   * @param {*} data The parsed value.
   */
  constructor(raw, data) {
    this.raw = raw;
    this.data = data;
  }

  /** @returns {string} The rendered text. */
  render() {
    return this.raw;
  }

  /** @returns {*} The plain value. */
  unwrap() {
    return this.data;
  }
}

/** A TOML array that keeps the text of its items. */
class TomlArray extends TomlValue {
  /**
   * @param {string} raw The original text.
   * @param {TomlValue[]} items The item values.
   */
  constructor(raw, items) {
    super(raw, null);
    this.items = items;
  }

  /** @returns {Array} The plain values. */
  unwrap() {
    return this.items.map((item) => item.unwrap());
  }
}

/** A TOML inline table that keeps the text of its entries. */
class TomlInlineTable extends TomlValue {
  /**
   * @param {string} raw The original text.
   * @param {Array<[string[], TomlValue]>} entries The key paths and values.
   */
  constructor(raw, entries) {
    super(raw, null);
    this.entries = entries;
  }

  /** @returns {object} The plain values. */
  unwrap() {
    const result = {};
    for (const [keyParts, value] of this.entries) {
      let target = result;
      for (let index = 0; index < keyParts.length - 1; index++) {
        const key = keyParts[index];
        if (!target[key] || typeof target[key] !== "object") target[key] = {};
        target = target[key];
      }
      target[keyParts[keyParts.length - 1]] = value.unwrap();
    }
    return result;
  }
}

/** A key-value entry of a TOML document. */
class KeyValueEntry {
  /**
   * @param {object} parts The raw parts of the entry.
   */
  constructor({ indent, keyRaw, keyParts, sep, value, trail }) {
    this.type = "kv";
    this.indent = indent;
    this.keyRaw = keyRaw;
    this.keyParts = keyParts;
    this.sep = sep;
    this.value = value;
    this.trail = trail;
  }

  /** @returns {string} The rendered text. */
  render() {
    return this.indent + this.keyRaw + this.sep + this.value.render() + this.trail;
  }
}

/** A whitespace or comment entry. */
class WhitespaceEntry {
  /** @param {string} raw The original text. */
  constructor(raw) {
    this.type = "ws";
    this.raw = raw;
  }

  /** @returns {string} The rendered text. */
  render() {
    return this.raw;
  }
}

/** A table header entry, e.g. `[tool.bumpversion]`. */
class TableEntry {
  /**
   * @param {object} parts The raw parts of the header.
   */
  constructor({ raw, keyParts, isArray }) {
    this.type = "table";
    this.raw = raw;
    this.keyParts = keyParts;
    this.isArray = isArray;
    this.body = [];
  }

  /** @returns {string} The rendered text. */
  render() {
    return this.raw + this.body.map((entry) => entry.render()).join("");
  }
}

/** A parsed TOML document. */
class TomlDocument {
  constructor() {
    this.body = [];
  }

  /** @returns {string} The rendered document. */
  render() {
    return this.body.map((entry) => entry.render()).join("");
  }

  /** @returns {object} The document as plain JavaScript values. */
  unwrap() {
    const result = {};
    const ensure = (path, isArray = false) => {
      let target = result;
      for (let index = 0; index < path.length; index++) {
        const key = path[index];
        const last = index === path.length - 1;
        if (last && isArray) {
          if (!Array.isArray(target[key])) target[key] = [];
          const entry = {};
          target[key].push(entry);
          return entry;
        }
        if (Array.isArray(target[key])) {
          target = target[key][target[key].length - 1];
          continue;
        }
        if (!target[key] || typeof target[key] !== "object") target[key] = {};
        target = target[key];
      }
      return target;
    };
    const applyEntries = (container, entries) => {
      for (const entry of entries) {
        if (entry.type !== "kv") continue;
        let target = container;
        for (let index = 0; index < entry.keyParts.length - 1; index++) {
          const key = entry.keyParts[index];
          if (!target[key] || typeof target[key] !== "object") target[key] = {};
          target = target[key];
        }
        target[entry.keyParts[entry.keyParts.length - 1]] = entry.value.unwrap();
      }
    };
    applyEntries(result, this.body.filter((entry) => entry.type === "kv"));
    for (const entry of this.body) {
      if (entry.type !== "table") continue;
      const container = ensure(entry.keyParts, entry.isArray);
      applyEntries(container, entry.body);
    }
    return result;
  }

  /**
   * Find the key-value entry at a dotted path.
   *
   * @param {string[]} path The key path.
   * @returns {{entry: KeyValueEntry, container: object}|null} The entry, or `null`.
   */
  findEntry(path) {
    const matchEntries = (entries, prefix) => {
      for (const entry of entries) {
        if (entry.type !== "kv") continue;
        const full = [...prefix, ...entry.keyParts];
        if (full.length === path.length && full.every((part, index) => part === path[index])) {
          return entry;
        }
      }
      return null;
    };
    const direct = matchEntries(this.body, []);
    if (direct) return direct;
    for (const entry of this.body) {
      if (entry.type !== "table" || entry.isArray) continue;
      const found = matchEntries(entry.body, entry.keyParts);
      if (found) return found;
    }
    return null;
  }

  /**
   * Get the value at a dotted path.
   *
   * @param {string[]} path The key path.
   * @returns {*} The plain value, or `undefined`.
   */
  getPath(path) {
    let current = this.unwrap();
    for (const key of path) {
      if (current === null || typeof current !== "object" || !(key in current)) return undefined;
      current = current[key];
    }
    return current;
  }

  /**
   * Set a string value at a dotted path, creating the key or table if needed.
   *
   * @param {string[]} path The key path.
   * @param {*} value The new value.
   */
  setPath(path, value) {
    const entry = this.findEntry(path);
    if (entry) {
      entry.value = renderValue(value);
      return;
    }
    const tablePath = path.slice(0, -1);
    const key = path[path.length - 1];
    let table = this.body.find(
      (item) =>
        item.type === "table" &&
        !item.isArray &&
        item.keyParts.length === tablePath.length &&
        item.keyParts.every((part, index) => part === tablePath[index])
    );
    if (!table) {
      table = new TableEntry({
        raw: `[${tablePath.map((part) => renderKey(part)).join(".")}]\n`,
        keyParts: tablePath,
        isArray: false,
      });
      this.body.push(table);
    }
    table.body.push(
      new KeyValueEntry({
        indent: "",
        keyRaw: renderKey(key),
        keyParts: [key],
        sep: " = ",
        value: renderValue(value),
        trail: "\n",
      })
    );
  }
}

/** Render a bare key, quoting it when necessary. */
function renderKey(key) {
  if (/^[A-Za-z0-9_-]+$/.test(key)) return key;
  return `"${escapeString(key)}"`;
}

/**
 * Render a plain JavaScript value as a TOML value, as tomlkit's `item()` does.
 *
 * @param {*} value The value.
 * @returns {TomlValue} The rendered value.
 */
function renderValue(value) {
  if (value instanceof TomlValue) return value;
  if (typeof value === "boolean") return new TomlValue(value ? "true" : "false", value);
  if (typeof value === "bigint") return new TomlValue(value.toString(), value);
  if (typeof value === "number") return new TomlValue(String(value), value);
  if (typeof value === "string") return new TomlValue(`"${escapeString(value)}"`, value);
  if (value === null || value === undefined) return new TomlValue('""', "");
  if (value instanceof PyDateTime) return new TomlValue(value.isoformat(), value);
  if (Array.isArray(value)) {
    const items = value.map((item) => renderValue(item));
    return new TomlArray(`[${items.map((item) => item.render()).join(", ")}]`, items);
  }
  if (value && typeof value === "object") {
    const entries = Object.entries(value).map(([key, item]) => [[key], renderValue(item)]);
    const raw = `{${entries.map(([keyParts, item]) => `${renderKey(keyParts[0])} = ${item.render()}`).join(", ")}}`;
    return new TomlInlineTable(raw, entries);
  }
  throw new TOMLKitError(`Invalid type ${typeof value}`);
}

/** A cursor over the TOML source. */
class Parser {
  /** @param {string} text The TOML source. */
  constructor(text) {
    this.text = text;
    this.index = 0;
  }

  /** @returns {boolean} Is the cursor at the end? */
  get atEnd() {
    return this.index >= this.text.length;
  }

  /** @returns {string} The current character. */
  peek(offset = 0) {
    return this.text[this.index + offset];
  }

  /** Consume characters while the predicate holds and return them. */
  takeWhile(predicate) {
    const start = this.index;
    while (!this.atEnd && predicate(this.text[this.index])) this.index += 1;
    return this.text.slice(start, this.index);
  }

  /** Consume horizontal whitespace. */
  takeSpaces() {
    return this.takeWhile((char) => char === " " || char === "\t");
  }

  /** Consume a comment and the end of line, returning the raw text. */
  takeTrail() {
    let raw = this.takeSpaces();
    if (this.peek() === "#") {
      raw += this.takeWhile((char) => char !== "\n");
    }
    if (this.peek() === "\r" && this.peek(1) === "\n") {
      raw += "\r\n";
      this.index += 2;
    } else if (this.peek() === "\n") {
      raw += "\n";
      this.index += 1;
    }
    return raw;
  }
}

/** Is the character the start of a key? */
function isKeyStart(char) {
  return char !== undefined && char !== "\n" && char !== "\r" && char !== "#" && char !== "[";
}

/**
 * Parse a key, returning the raw text and the key parts.
 *
 * @param {Parser} parser The parser.
 * @returns {{raw: string, parts: string[]}} The key.
 */
function parseKey(parser) {
  const start = parser.index;
  const parts = [];
  for (;;) {
    parser.takeSpaces();
    const char = parser.peek();
    if (char === '"' || char === "'") {
      const value = parseString(parser);
      parts.push(value.data);
    } else {
      const bare = parser.takeWhile((item) => /[A-Za-z0-9_-]/.test(item));
      if (!bare) throw new TOMLKitError(`Empty key at ${parser.index}`);
      parts.push(bare);
    }
    parser.takeSpaces();
    if (parser.peek() === ".") {
      parser.index += 1;
      continue;
    }
    break;
  }
  return { raw: parser.text.slice(start, parser.index), parts };
}

/** Parse a quoted string value. */
function parseString(parser) {
  const start = parser.index;
  const quote = parser.peek();
  const triple = parser.text.startsWith(quote.repeat(3), parser.index);
  const delimiter = triple ? quote.repeat(3) : quote;
  parser.index += delimiter.length;
  let value = "";
  if (triple) {
    if (parser.peek() === "\n") parser.index += 1;
    else if (parser.peek() === "\r" && parser.peek(1) === "\n") parser.index += 2;
  }
  for (;;) {
    if (parser.atEnd) throw new TOMLKitError("Unterminated string");
    if (parser.text.startsWith(delimiter, parser.index)) {
      if (triple) {
        let extra = 0;
        while (parser.text[parser.index + delimiter.length + extra] === quote && extra < 2) extra += 1;
        value += quote.repeat(extra);
        parser.index += extra;
      }
      parser.index += delimiter.length;
      break;
    }
    const char = parser.peek();
    if (quote === '"' && char === "\\") {
      const next = parser.peek(1);
      if (triple && (next === "\n" || (next === "\r" && parser.peek(2) === "\n") || /[ \t]/.test(next))) {
        parser.index += 1;
        parser.takeWhile((item) => /[ \t\r\n]/.test(item));
        continue;
      }
      parser.index += 2;
      const simple = { b: "\b", t: "\t", n: "\n", f: "\f", r: "\r", '"': '"', "\\": "\\", e: "\x1b" };
      if (Object.prototype.hasOwnProperty.call(simple, next)) value += simple[next];
      else if (next === "u") {
        value += String.fromCodePoint(parseInt(parser.text.slice(parser.index, parser.index + 4), 16));
        parser.index += 4;
      } else if (next === "U") {
        value += String.fromCodePoint(parseInt(parser.text.slice(parser.index, parser.index + 8), 16));
        parser.index += 8;
      } else {
        throw new TOMLKitError(`Invalid escape \\${next}`);
      }
      continue;
    }
    value += char;
    parser.index += 1;
  }
  return new TomlValue(parser.text.slice(start, parser.index), value);
}

const DATETIME_RE =
  /^\d{4}-\d{2}-\d{2}([Tt ]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})?)?|^\d{2}:\d{2}:\d{2}(\.\d+)?/;

/** Parse any TOML value. */
function parseValue(parser) {
  const char = parser.peek();
  if (char === '"' || char === "'") return parseString(parser);
  if (char === "[") return parseArray(parser);
  if (char === "{") return parseInlineTable(parser);
  const start = parser.index;
  const rest = parser.text.slice(parser.index);
  const dateMatch = DATETIME_RE.exec(rest);
  if (dateMatch) {
    parser.index += dateMatch[0].length;
    const raw = parser.text.slice(start, parser.index);
    const isoText = raw.replace(" ", "T");
    const hasZone = /([Zz]|[+-]\d{2}:\d{2})$/.test(isoText);
    const date = new Date(hasZone ? isoText : `${isoText}Z`);
    return new TomlValue(raw, new PyDateTime(date, hasZone));
  }
  const token = parser.takeWhile((item) => !/[\s,\]}#]/.test(item));
  if (token === "true") return new TomlValue(token, true);
  if (token === "false") return new TomlValue(token, false);
  if (/^[+-]?(0|[1-9](_?\d)*)$/.test(token)) return new TomlValue(token, BigInt(token.replace(/_/g, "")));
  if (/^0x[0-9A-Fa-f_]+$/.test(token)) return new TomlValue(token, BigInt(token.replace(/_/g, "")));
  if (/^0o[0-7_]+$/.test(token)) return new TomlValue(token, BigInt(parseInt(token.slice(2).replace(/_/g, ""), 8)));
  if (/^0b[01_]+$/.test(token)) return new TomlValue(token, BigInt(parseInt(token.slice(2).replace(/_/g, ""), 2)));
  if (/^[+-]?(inf|nan)$/.test(token)) {
    const value = token.includes("nan") ? NaN : token.startsWith("-") ? -Infinity : Infinity;
    return new TomlValue(token, value);
  }
  if (/^[+-]?(\d(_?\d)*)(\.\d(_?\d)*)?([eE][+-]?\d(_?\d)*)?$/.test(token)) {
    return new TomlValue(token, parseFloat(token.replace(/_/g, "")));
  }
  throw new TOMLKitError(`Invalid value '${token}' at ${start}`);
}

/** Parse an array value. */
function parseArray(parser) {
  const start = parser.index;
  parser.index += 1;
  const items = [];
  for (;;) {
    parser.takeWhile((char) => /[\s]/.test(char));
    if (parser.peek() === "#") {
      parser.takeWhile((char) => char !== "\n");
      continue;
    }
    if (parser.atEnd) throw new TOMLKitError("Unterminated array");
    if (parser.peek() === "]") {
      parser.index += 1;
      break;
    }
    items.push(parseValue(parser));
    parser.takeWhile((char) => /[\s]/.test(char));
    if (parser.peek() === "#") {
      parser.takeWhile((char) => char !== "\n");
      continue;
    }
    if (parser.peek() === ",") parser.index += 1;
  }
  return new TomlArray(parser.text.slice(start, parser.index), items);
}

/** Parse an inline table value. */
function parseInlineTable(parser) {
  const start = parser.index;
  parser.index += 1;
  const entries = [];
  for (;;) {
    parser.takeWhile((char) => /[\s]/.test(char));
    if (parser.atEnd) throw new TOMLKitError("Unterminated inline table");
    if (parser.peek() === "}") {
      parser.index += 1;
      break;
    }
    const key = parseKey(parser);
    parser.takeSpaces();
    if (parser.peek() !== "=") throw new TOMLKitError(`Expected '=' at ${parser.index}`);
    parser.index += 1;
    parser.takeSpaces();
    const value = parseValue(parser);
    entries.push([key.parts, value]);
    parser.takeWhile((char) => /[\s]/.test(char));
    if (parser.peek() === ",") parser.index += 1;
  }
  return new TomlInlineTable(parser.text.slice(start, parser.index), entries);
}

/**
 * Parse a TOML document.
 *
 * @param {string} text The TOML source.
 * @returns {TomlDocument} The parsed document.
 */
function parse(text) {
  const parser = new Parser(text);
  const document = new TomlDocument();
  let currentBody = document.body;
  while (!parser.atEnd) {
    const start = parser.index;
    const spaces = parser.takeSpaces();
    const char = parser.peek();
    if (char === undefined) {
      if (spaces) currentBody.push(new WhitespaceEntry(spaces));
      break;
    }
    if (char === "\n" || char === "\r" || char === "#") {
      parser.index = start;
      const raw = parser.takeTrail();
      currentBody.push(new WhitespaceEntry(raw));
      continue;
    }
    if (char === "[") {
      const isArray = parser.peek(1) === "[";
      parser.index += isArray ? 2 : 1;
      const key = parseKey(parser);
      parser.takeSpaces();
      if (!parser.text.startsWith(isArray ? "]]" : "]", parser.index)) {
        throw new TOMLKitError(`Unclosed table header at ${parser.index}`);
      }
      parser.index += isArray ? 2 : 1;
      const trail = parser.takeTrail();
      const table = new TableEntry({
        raw: parser.text.slice(start, parser.index),
        keyParts: key.parts,
        isArray,
      });
      document.body.push(table);
      currentBody = table.body;
      continue;
    }
    if (!isKeyStart(char)) throw new TOMLKitError(`Unexpected character '${char}' at ${parser.index}`);
    const key = parseKey(parser);
    const sepStart = parser.index;
    parser.takeSpaces();
    if (parser.peek() !== "=") throw new TOMLKitError(`Expected '=' at ${parser.index}`);
    parser.index += 1;
    parser.takeSpaces();
    const sep = parser.text.slice(sepStart, parser.index);
    const value = parseValue(parser);
    const trail = parser.takeTrail();
    currentBody.push(
      new KeyValueEntry({ indent: spaces, keyRaw: key.raw, keyParts: key.parts, sep, value, trail })
    );
  }
  checkDuplicateKeys(document);
  return document;
}

/**
 * Reject documents that define the same key twice, as TOML requires.
 *
 * @param {TomlDocument} document The parsed document.
 */
function checkDuplicateKeys(document) {
  const defined = new Map();
  const claim = (path, kind) => {
    const key = path.join("\u0000");
    const existing = defined.get(key);
    if (existing !== undefined && !(existing === "aot" && kind === "aot")) {
      throw new TOMLKitError(`Key "${path.join(".")}" already exists.`);
    }
    defined.set(key, kind);
  };
  const claimValues = (prefix, entries) => {
    for (const entry of entries) {
      if (entry.type !== "kv") continue;
      claim([...prefix, ...entry.keyParts], "value");
    }
  };
  claimValues([], document.body);
  let arrayIndex = 0;
  for (const entry of document.body) {
    if (entry.type !== "table") continue;
    if (entry.isArray) {
      claim(entry.keyParts, "aot");
      claimValues([...entry.keyParts, `\u0001${arrayIndex++}`], entry.body);
    } else {
      claim(entry.keyParts, "table");
      claimValues(entry.keyParts, entry.body);
    }
  }
}

/**
 * Render a document back to TOML.
 *
 * @param {TomlDocument} document The document.
 * @returns {string} The TOML text.
 */
function dumps(document) {
  return document.render();
}

/**
 * Create an empty document.
 *
 * @returns {TomlDocument} The new document.
 */
function createDocument() {
  return new TomlDocument();
}

module.exports = {
  parse,
  dumps,
  createDocument,
  TomlDocument,
  TomlValue,
  TomlArray,
  TomlInlineTable,
  TOMLKitError,
  escapeString,
  renderValue,
};
