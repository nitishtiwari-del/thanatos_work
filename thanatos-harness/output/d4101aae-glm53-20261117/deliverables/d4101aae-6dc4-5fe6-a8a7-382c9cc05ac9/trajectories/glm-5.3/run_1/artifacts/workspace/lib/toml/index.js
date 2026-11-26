/**
 * The TOML API, mirroring the parts of tomlkit that bump-my-version uses:
 * parse, dumps, documents, tables, and value access.
 */

const { Parser, TomlParseError } = require("./parser.js");
const { Container } = require("./container.js");
const { Table, AoT, InlineTable, ArrayItem, item } = require("./items2.js");
const {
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
  singleKey,
} = require("./items.js");

/** A TOML document. */
class TOMLDocument extends Container {
  /**
   * @param {boolean} [parsed] Whether the document was parsed.
   */
  constructor(parsed = false) {
    super(parsed);
  }
}

/**
 * Parse a TOML document, like `tomlkit.parse`.
 *
 * @param {string} text The TOML text.
 * @returns {TOMLDocument} The document.
 */
function parse(text) {
  const parser = new Parser(text);
  const container = parser.parse();
  const document = new TOMLDocument(false);
  document.body = container.body;
  document.map = container.map;
  return document;
}

/**
 * Render a document as TOML text, like `tomlkit.dumps`.
 *
 * @param {*} document The document or value.
 * @returns {string} The text.
 */
function dumps(document) {
  if (document instanceof Container) {
    return document.asString();
  }
  return item(document).asString();
}

/**
 * Convert a tomlkit value into a plain JavaScript value: mappings become
 * plain objects, arrays become arrays and scalars become primitives.
 *
 * @param {*} value The tomlkit value.
 * @returns {*} The plain value.
 */
function toPlain(value) {
  if (value === null || value === undefined) return value;
  if (value instanceof Container) return containerToPlain(value);
  if (value instanceof Table) return containerToPlain(value.value);
  if (value instanceof InlineTable) return containerToPlain(value.value);
  if (value instanceof AoT) return value.body.map((table) => toPlain(table));
  if (value instanceof ArrayItem) return value.value.map((v) => toPlain(v));
  if (Array.isArray(value)) return value.map((v) => toPlain(v));
  if (typeof value === "object" && value.value !== undefined) {
    return toPlain(value.value);
  }
  return value;
}

/**
 * Convert a tomlkit container into a plain object.
 *
 * @param {Container} container The container.
 * @returns {object} The plain object.
 */
function containerToPlain(container) {
  const out = {};
  for (const key of container.keys) {
    out[key] = toPlain(container.get(key));
  }
  return out;
}

/**
 * Create an empty document, like `tomlkit.document`.
 *
 * @returns {TOMLDocument} The document.
 */
function document() {
  return new TOMLDocument(false);
}

/**
 * Unwrap a document into plain values, like tomlkit's `unwrap`.
 *
 * @param {*} value The document or item.
 * @returns {*} The plain values.
 */
function unwrap(value) {
  if (value instanceof Container) return value.unwrap();
  if (value instanceof Table || value instanceof AoT || value instanceof InlineTable) return value.unwrap();
  if (value instanceof ArrayItem) return value.value;
  return value.value;
}

module.exports = {
  AoT,
  ArrayItem,
  Bool,
  Container,
  DateTimeItem,
  FloatItem,
  InlineTable,
  Integer,
  Key,
  NullItem,
  Parser,
  StringType,
  Table,
  TOMLDocument,
  TomlParseError,
  TomlString,
  Trivia,
  Whitespace,
  document,
  dumps,
  item,
  parse,
  singleKey,
  toPlain,
  unwrap,
};
