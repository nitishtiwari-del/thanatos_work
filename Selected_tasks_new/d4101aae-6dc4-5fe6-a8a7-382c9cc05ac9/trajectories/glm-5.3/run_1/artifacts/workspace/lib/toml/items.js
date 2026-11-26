/**
 * The TOML item model, mirroring tomlkit's items: trivia, keys, strings with
 * their styles, and the `item()` factory that converts plain values.
 */

/** Whitespace and comments around a value, like tomlkit's `Trivia`. */
class Trivia {
  /**
   * @param {string} indent Whitespace before a value.
   * @param {string} commentWs Whitespace after the value, before the comment.
   * @param {string} comment The comment, starting with `#`.
   * @param {string} trail The trailing newline and following blank lines.
   */
  constructor(indent = "", commentWs = "", comment = "", trail = "\n") {
    this.indent = indent;
    this.commentWs = commentWs;
    this.comment = comment;
    this.trail = trail;
  }

  /**
   * A copy of this trivia.
   *
   * @returns {Trivia} The copy.
   */
  copy() {
    return new Trivia(this.indent, this.commentWs, this.comment, this.trail);
  }
}

/** The style of a TOML string. */
const StringType = {
  SLB: { quote: '"', multiline: false, literal: false },
  MLB: { quote: '"""', multiline: true, literal: false },
  SLL: { quote: "'", multiline: false, literal: true },
  MLL: { quote: "'''", multiline: true, literal: true },
};

/** Control characters that basic strings must escape. */
const CONTROL_CHARS = new Set();
for (let c = 0; c < 0x20; c += 1) CONTROL_CHARS.add(String.fromCharCode(c));
CONTROL_CHARS.add("\x7f");

/** The compact escapes tomlkit writes, from character to escape. */
const COMPACT_ESCAPES = new Map([
  ["\b", "\\b"],
  ["\t", "\\t"],
  ["\n", "\\n"],
  ["\f", "\\f"],
  ["\r", "\\r"],
  ['"', '\\"'],
  ["\\", "\\\\"],
]);

/** The characters escaped in a single-line basic string. */
const BASIC_ESCAPES = new Set([...CONTROL_CHARS, '"', "\\"]);

/**
 * Escape a string like tomlkit's `escape_string`.
 *
 * @param {string} text The string.
 * @param {Set<string>} escapeSequences The sequences to escape.
 * @returns {string} The escaped text.
 */
function escapeString(text, escapeSequences = BASIC_ESCAPES) {
  const found = [];
  for (const seq of escapeSequences) {
    if (text.includes(seq)) found.push(seq);
  }
  const result = [];
  let start = 0;
  let i = 0;
  while (i < text.length) {
    for (const seq of found) {
      if (text.startsWith(seq, i)) {
        if (start !== i) result.push(text.slice(start, i));
        start = i + seq.length;
        result.push(compactEscape(seq));
        i += seq.length - 1;
      }
    }
    i += 1;
  }
  if (start !== text.length) result.push(text.slice(start));
  return result.join("");
}

/**
 * The escape for a sequence, falling back to unicode escapes.
 *
 * @param {string} seq The sequence.
 * @returns {string} The escape text.
 */
function compactEscape(seq) {
  const compact = COMPACT_ESCAPES.get(seq);
  if (compact !== undefined) return compact;
  let out = "";
  for (const ch of seq) out += `\\u${ch.codePointAt(0).toString(16).padStart(4, "0")}`;
  return out;
}

/** A base class for TOML items. */
class Item {
  /**
   * @param {Trivia} trivia The item's trivia.
   */
  constructor(trivia) {
    this.trivia = trivia;
  }

  /**
   * The plain Python-style value of the item.
   */
  get value() {
    throw new Error("not implemented");
  }

  /**
   * Render the item as TOML text.
   *
   * @returns {string} The text.
   */
  asString() {
    throw new Error("not implemented");
  }
}

/** A TOML string, with its style. */
class TomlString extends Item {
  /**
   * @param {string} style The `StringType` entry.
   * @param {string} value The unescaped value.
   * @param {string} original The escaped text between the quotes.
   * @param {Trivia} trivia The trivia.
   */
  constructor(style, value, original, trivia) {
    super(trivia);
    this.style = style;
    this._value = value;
    this.original = original;
  }

  /**
   * The string's value.
   */
  get value() {
    return this._value;
  }

  /**
   * Render the string with its quotes.
   *
   * @returns {string} The text.
   */
  asString() {
    return `${this.style.quote}${this.original}${this.style.quote}`;
  }
}

/** A TOML integer. */
class Integer extends Item {
  /**
   * @param {number} value The value.
   * @param {string} original The original text.
   * @param {Trivia} trivia The trivia.
   */
  constructor(value, original, trivia) {
    super(trivia);
    this._value = value;
    this.original = original;
  }

  /**
   * The integer's value.
   */
  get value() {
    return this._value;
  }

  /**
   * Render the integer.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.original;
  }
}

/** A TOML float. */
class FloatItem extends Item {
  /**
   * @param {number} value The value.
   * @param {string} original The original text.
   * @param {Trivia} trivia The trivia.
   */
  constructor(value, original, trivia) {
    super(trivia);
    this._value = value;
    this.original = original;
  }

  /**
   * The float's value.
   */
  get value() {
    return this._value;
  }

  /**
   * Render the float.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.original;
  }
}

/** A TOML boolean. */
class Bool extends Item {
  /**
   * @param {boolean} value The value.
   * @param {string} original The original text.
   * @param {Trivia} trivia The trivia.
   */
  constructor(value, original, trivia) {
    super(trivia);
    this._value = value;
    this.original = original;
  }

  /**
   * The boolean's value.
   */
  get value() {
    return this._value;
  }

  /**
   * The boolean's truthiness.
   */
  get truth() {
    return this._value;
  }

  /**
   * Render the boolean.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.original;
  }
}

/** A TOML date, time or datetime. */
class DateTimeItem extends Item {
  /**
   * @param {object} value The value as a plain object with `date` and `time` parts.
   * @param {string} original The original text.
   * @param {Trivia} trivia The trivia.
   */
  constructor(value, original, trivia) {
    super(trivia);
    this._value = value;
    this.original = original;
  }

  /**
   * The datetime's value.
   */
  get value() {
    return this._value;
  }

  /**
   * Render the datetime.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.original;
  }
}

/** A key, with its original text and separator. */
class Key {
  /**
   * @param {string} key The key name.
   * @param {object} [type] The key type: bare, basic or literal.
   * @param {string} [sep] The separator between the key and the value.
   */
  constructor(key, type = { name: "bare", quote: "" }, sep = null, original = null) {
    this.key = key;
    this.type = type;
    this.sep = sep === null ? " = " : sep;
    this._original = original;
  }

  /**
   * Render the key with its quotes.
   *
   * @returns {string} The text.
   */
  asString() {
    if (this._original !== null) return this._original;
    if (this.type.name === "basic") return `"${this.key}"`;
    if (this.type.name === "literal") return `'${this.key}'`;
    return this.key;
  }

  /**
   * Whether the key is dotted.
   */
  get isDotted() {
    return false;
  }
}

/** A dotted key, holding a list of key parts. */
class DottedKey extends Key {
  /**
   * @param {Key[]} parts The key parts.
   * @param {string} [sep] The separator between the key and the value.
   */
  constructor(parts, sep = null, original = null) {
    super(parts.map((part) => part.key).join("."), { name: "dotted" }, sep, original);
    this.parts = parts;
  }

  /**
   * Render the dotted key.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.parts.map((part) => part.asString()).join(".");
  }

  /**
   * Whether the key is dotted.
   */
  get isDotted() {
    return true;
  }
}

/** A key type for bare keys. */
const KEY_BARE = { name: "bare", quote: "" };

/** A key type for basic (double-quoted) keys. */
const KEY_BASIC = { name: "basic", quote: '"' };

/** A key type for literal (single-quoted) keys. */
const KEY_LITERAL = { name: "literal", quote: "'" };

/**
 * Create a single key like tomlkit's `SingleKey`, quoting when needed.
 *
 * @param {string} name The key name.
 * @param {object} [type] The key type.
 * @returns {Key} The key.
 */
function singleKey(name, type = null) {
  if (type !== null) return new Key(name, type);
  if (/^[A-Za-z0-9_-]+$/.test(name)) return new Key(name, KEY_BARE);
  return new Key(name, KEY_BASIC);
}

/** The empty value tomlkit uses for removed items. */
class NullItem extends Item {
  /**
   * @param {Trivia} [trivia] The trivia.
   */
  constructor(trivia = new Trivia("", "", "", "")) {
    super(trivia);
  }

  /**
   * The null value.
   */
  get value() {
    return null;
  }

  /**
   * Render nothing.
   *
   * @returns {string} The text.
   */
  asString() {
    return "";
  }
}

/** Whitespace between items, kept verbatim. */
class Whitespace extends Item {
  /**
   * @param {string} text The whitespace text.
   */
  constructor(text) {
    super(new Trivia("", "", "", ""));
    this.text = text;
    /** Whether the whitespace was created programmatically, like `_is_fixed`. */
    this.isFixed = false;
  }

  /**
   * The whitespace's value.
   */
  get value() {
    return null;
  }

  /**
   * Render the whitespace.
   *
   * @returns {string} The text.
   */
  asString() {
    return this.text;
  }
}

/**
 * Whether a string can be written as a bare key.
 *
 * @param {string} name The key name.
 * @returns {boolean} Whether it is bare.
 */
function isBareKey(name) {
  return /^[A-Za-z0-9_-]+$/.test(name);
}

module.exports = {
  BASIC_ESCAPES,
  Bool,
  CONTROL_CHARS,
  DateTimeItem,
  DottedKey,
  FloatItem,
  Integer,
  Item,
  Key,
  KEY_BARE,
  KEY_BASIC,
  KEY_LITERAL,
  NullItem,
  StringType,
  TomlString,
  Trivia,
  Whitespace,
  escapeString,
  isBareKey,
  singleKey,
};
