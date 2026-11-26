/**
 * The TOML parser, mirroring tomlkit's parser: it captures the trivia
 * (whitespace and comments) around every item so a document can be written
 * back unchanged.
 */

const {
  Bool,
  DateTimeItem,
  DottedKey,
  FloatItem,
  Integer,
  KEY_BASIC,
  KEY_BARE,
  KEY_LITERAL,
  Key,
  NullItem,
  StringType,
  TomlString,
  Trivia,
  Whitespace,
  escapeString,
} = require("./items.js");
const { ArrayItem, AoT, InlineTable, Table, item } = require("./items2.js");
const { Container } = require("./container.js");
const { PyDateTime, PyFloat } = require("../py/values.js");

/** A parse error, like tomlkit's `TOMLKitError` subclasses. */
class TomlParseError extends Error {
  /**
   * @param {string} msg The message.
   * @param {number} line The line number.
   * @param {number} col The column.
   */
  constructor(msg, line, col) {
    super(msg);
    this.name = "TOMLKitError";
    this.line = line;
    this.col = col;
  }
}

/** A comment item, rendered with its own trivia. */
class Comment {
  /**
   * @param {Trivia} trivia The trivia.
   */
  constructor(trivia) {
    this.trivia = trivia;
  }

  /**
   * Render the comment.
   *
   * @returns {string} The text.
   */
  asString() {
    return `${this.trivia.indent}${this.trivia.comment}${this.trivia.trail}`;
  }
}

/**
 * The TOML parser.
 */
class Parser {
  /**
   * @param {string} text The TOML text.
   */
  constructor(text) {
    this.text = text;
    this.idx = 0;
    this.marker = 0;
    this.aotStack = [];
  }

  /**
   * Parse the document, like tomlkit's `parse`.
   *
   * @returns {Container} The document container.
   */
  parse() {
    const body = new Container(true);
    // Take all key-values outside of tables and arrays of tables.
    while (!this.end) {
      if (this.current === "[") break;
      const [key, item] = this.parseItem();
      if (key === null && item === null) break;
      this.appendParsed(body, key, item);
      this.mark();
    }
    // Then all tables.
    while (!this.end) {
      const [key, value] = this.parseTable();
      this.appendParsed(body, key, value);
    }
    clearParsed(body);
    return body;
  }

  /**
   * Whether the parser is at the end.
   */
  get end() {
    return this.idx >= this.text.length;
  }

  /**
   * The current character.
   */
  get current() {
    return this.text[this.idx];
  }

  /**
   * Advance one character.
   *
   * @returns {boolean} Whether the parser is not at the end.
   */
  inc() {
    this.idx += 1;
    return !this.end;
  }

  /**
   * Mark the current position for extraction.
   */
  mark() {
    this.marker = this.idx;
  }

  /**
   * Extract the text since the mark.
   *
   * @returns {string} The text.
   */
  extract() {
    return this.text.slice(this.marker, this.idx);
  }

  /**
   * Advance while the characters are in a set.
   *
   * @param {string} chars The characters.
   */
  advanceWhile(chars) {
    while (!this.end && chars.includes(this.current)) this.idx += 1;
  }

  /**
   * The current line number (1-based).
   */
  get line() {
    let count = 1;
    for (let i = 0; i < this.idx && i < this.text.length; i += 1) {
      if (this.text[i] === "\n") count += 1;
    }
    return count;
  }

  /**
   * The current column (1-based).
   */
  get col() {
    const last = this.text.lastIndexOf("\n", Math.max(0, this.idx - 1));
    return this.idx - last;
  }

  /**
   * Raise a parse error.
   *
   * @param {string} msg The message.
   * @returns {never}
   */
  fail(msg) {
    throw new TomlParseError(`${msg} at line ${this.line} col ${this.col}`, this.line, this.col);
  }

  /**
   * Parse whitespace, returning the text.
   *
   * @returns {string} The whitespace.
   */
  parseWs() {
    this.mark();
    while (!this.end && " \t".includes(this.current)) this.idx += 1;
    return this.extract();
  }

  /**
   * Parse the body of a document or table, until a new table header or the end.
   *
   * @param {Container} container The container to fill.
   * @param {Key|null} parentName The parent table's key.
   * @param {Table|null} parent The parent table.
   */
  parseBody(container, parentName, parent) {
    while (!this.end) {
      const [key, item] = this.parseItem();
      if (key !== null) {
        container.append(key, item);
        continue;
      }
      if (item !== null) {
        container.append(null, item);
        continue;
      }
      if (this.current === "[") {
        const [tableKey, table] = this.parseTable(parentName, parent);
        container.append(tableKey, table);
        continue;
      }
      break;
    }
  }

  /**
   * Parse an item: a key-value pair, a comment, whitespace, or a table header.
   *
   * @returns {[Key|null, *]} The key and item; the item is null for a table header.
   */
  parseItem() {
    this.mark();
    while (!this.end) {
      const c = this.current;
      if (c === "\n") {
        this.idx += 1;
        return [null, new Whitespace(this.extract())];
      }
      if (c === " " || c === "\t" || c === "\r") {
        if (c === "\r") {
          if (this.idx + 1 >= this.text.length || this.text[this.idx + 1] !== "\n") {
            this.fail("Control characters not allowed in comments");
          }
        }
        this.idx += 1;
        if (this.end) return [null, new Whitespace(this.extract())];
        continue;
      }
      if (c === "#") {
        const indent = this.extract();
        const [commentWs, comment, trail] = this.parseCommentTrail();
        return [null, new Comment(new Trivia(indent, commentWs, comment, trail))];
      }
      if (c === "[") {
        // Found a table: the calling function handles it, with the whitespace
        // already consumed as the header's indent.
        return [null, null];
      }
      // A key-value pair: restore to the mark so the whitespace becomes the indent.
      this.idx = this.marker;
      return this.parseKeyValue();
    }
    return [null, null];
  }

  /**
   * Parse the comment and trailing whitespace after a value.
   *
   * @param {boolean} [parseTrail] Whether to consume the newline.
   * @returns {[string, string, string]} The comment whitespace, comment and trail.
   */
  parseCommentTrail(parseTrail = true) {
    if (this.end) return ["", "", ""];
    let comment = "";
    let commentWs = "";
    this.mark();
    while (true) {
      if (this.end) break;
      const c = this.current;
      if (c === "\n") break;
      if (c === "#") {
        commentWs = this.extract();
        this.mark();
        this.idx += 1;
        while (!this.end && this.current !== "\n") {
          const code = this.text.charCodeAt(this.idx);
          if (code === 0x7f || (code <= 0x1f && code !== 0x09)) {
            this.fail("Control characters not allowed in comments");
          }
          if (!this.inc()) break;
        }
        comment = this.extract();
        this.mark();
        break;
      }
      if (c === " " || c === "\t" || c === "\r") {
        if (c === "\r") {
          if (this.idx + 1 >= this.text.length || this.text[this.idx + 1] !== "\n") {
            this.fail("Control characters not allowed in comments");
          }
        }
        this.idx += 1;
      } else {
        this.fail(`Unexpected character found: ${JSON.stringify(c)}`);
      }
      if (this.end) break;
    }
    let trail = "";
    if (parseTrail) {
      this.advanceWhile(" \t");
      if (!this.end && this.current === "\r") {
        this.idx += 1;
      }
      if (!this.end && this.current === "\n") {
        this.idx += 1;
      }
      if (this.idx !== this.marker || (!this.end && " \t".includes(this.current))) {
        trail = this.extract();
      }
    }
    return [commentWs, comment, trail];
  }

  /**
   * Parse a key: bare, basic, literal, possibly dotted, mirroring `_parse_key`.
   *
   * @returns {Key} The key.
   */
  parseKey() {
    /** @type {Key[]} */
    const parts = [];
    let original = "";
    parts.push(this.parseKeyPart());
    original += parts[0].asString();
    while (!this.end && this.current === ".") {
      this.idx += 1;
      const part = this.parseKeyPart();
      parts.push(part);
      original += `.${part.asString()}`;
    }
    if (parts.length === 1) {
      return parts[0];
    }
    return new DottedKey(parts, null, original);
  }

  /**
   * Parse a single key part, keeping its original text, like `_parse_simple_key`.
   *
   * @returns {Key} The key part.
   */
  parseKeyPart() {
    this.mark();
    this.parseWs();
    if (this.end) this.fail("Key not found in a table");
    const c = this.current;
    if (c === '"' || c === "'") {
      const string = this.parseString(c === '"' ? "basic" : "literal", false);
      const quoteText = c + string.original + c;
      this.mark();
      this.parseWs();
      const original = quoteText + this.extract();
      return new Key(string.value, c === '"' ? KEY_BASIC : KEY_LITERAL, null, original);
    }
    while (!this.end && /[A-Za-z0-9_\- ]/.test(this.current)) this.idx += 1;
    if (this.idx === this.marker) this.fail("Invalid key character");
    const original = this.extract();
    const name = original.replace(/^[ \t]+|[ \t]+$/g, "");
    if (name === "") this.fail("Empty key found");
    if (name.includes(" ") || name.includes("\t")) this.fail(`Invalid key "${name}"`);
    return new Key(name, KEY_BARE, null, original);
  }

  /**
   * Parse a key-value pair, mirroring tomlkit's `_parse_key_value`.
   *
   * The separator between the key and the value is kept verbatim, so
   * `values =[1]` keeps its shape.
   *
   * @returns {[Key, *]} The key and value item.
   */
  parseKeyValue() {
    this.mark();
    const indent = this.parseWs();
    const key = this.parseKey();
    this.mark();
    if (this.end) this.fail("Invalid statement");
    let foundEquals = this.current === "=";
    while (!this.end && " \t=".includes(this.current)) {
      if (!this.inc()) break;
      if (this.current === "=") {
        if (foundEquals) this.fail('Unexpected character found: "="');
        foundEquals = true;
      }
    }
    if (!foundEquals) this.fail(`Unexpected character found: ${JSON.stringify(this.current)}`);
    key.sep = this.extract();
    const value = this.parseValue();
    const [commentWs, comment, trail] = this.parseCommentTrail();
    if (!value.trivia.commentWs) value.trivia.commentWs = commentWs;
    value.trivia.comment = comment;
    value.trivia.trail = trail;
    value.trivia.indent = indent;
    return [key, value];
  }

  /**
   * Parse a value.
   *
   * @returns {*} The value item.
   */
  parseValue() {
    if (this.end) this.fail("Incomplete TOML document");
    const c = this.current;
    if (c === '"' || c === "'") return this.parseStringAuto();
    if (c === "[") return this.parseArray();
    if (c === "{") return this.parseInlineTable();
    return this.parseScalar();
  }

  /**
   * Parse a string, deciding single or multi-line from the delimiters.
   *
   * @returns {TomlString} The string item.
   */
  parseStringAuto() {
    const quote = this.current;
    const triple = this.text.startsWith(quote.repeat(3), this.idx);
    if (triple) {
      return this.parseMultiString(quote === '"' ? "basic" : "literal");
    }
    return this.parseString(quote === '"' ? "basic" : "literal", true);
  }

  /**
   * Parse a single-line string.
   *
   * @param {"basic"|"literal"} kind The string kind.
   * @param {boolean} failOnUnexpected Whether to fail on stray characters.
   * @returns {TomlString} The string item.
   */
  parseString(kind, failOnUnexpected = true) {
    const quote = kind === "basic" ? '"' : "'";
    const start = this.idx;
    this.idx += 1;
    let value = "";
    while (true) {
      if (this.end) this.fail("Unterminated string found");
      const c = this.current;
      if (c === quote) {
        this.idx += 1;
        const original = this.text.slice(start + 1, this.idx - 1);
        return new TomlString(
          kind === "basic" ? StringType.SLB : StringType.SLL,
          value,
          original,
          new Trivia(),
        );
      }
      if (c === "\n") this.fail("Unterminated string found");
      if (kind === "basic" && c === "\\") {
        const escape = this.parseEscape();
        value += escape;
        continue;
      }
      value += c;
      this.idx += 1;
    }
  }

  /**
   * Parse a multi-line string.
   *
   * @param {"basic"|"literal"} kind The string kind.
   * @returns {TomlString} The string item.
   */
  parseMultiString(kind) {
    const quotes = kind === "basic" ? '"""' : "'''";
    const start = this.idx;
    this.idx += 3;
    // A newline right after the opening delimiter is trimmed.
    if (!this.end && this.current === "\r" && this.text[this.idx + 1] === "\n") {
      this.idx += 1;
    }
    if (!this.end && this.current === "\n") {
      this.idx += 1;
    }
    let value = "";
    while (true) {
      if (this.end) this.fail("Unterminated string found");
      if (this.text.startsWith(quotes, this.idx)) {
        // Up to two quotes before the closing delimiter belong to the value.
        let extra = 0;
        while (extra < 2 && this.text[this.idx + 3 + extra] === quotes[0]) extra += 1;
        value += quotes[0].repeat(extra);
        this.idx += 3 + extra;
        const original = this.text.slice(start, this.idx);
        const itemValue = kind === "literal" ? value : this.unescapeMulti(value);
        const style = kind === "basic" ? StringType.MLB : StringType.MLL;
        return new TomlString(style, itemValue, original.slice(3, -3), new Trivia());
      }
      if (kind === "basic" && this.current === "\\") {
        // A backslash at the end of a line trims the following whitespace.
        const after = this.text.slice(this.idx + 1);
        const match = /^[ \t]*(\r?\n|\r)([ \t\r\n]*)/.exec(after);
        if (match) {
          // The line-ending backslash trims the newline and any following
          // whitespace and blank lines.
          this.idx += 1 + match[0].length;
          continue;
        }
        // The escapes are applied once, by `unescapeMulti`, when the string ends.
        value += this.current;
        this.idx += 1;
        continue;
      }
      value += this.current;
      this.idx += 1;
    }
  }

  /**
   * Unescape a multi-line basic string's accumulated text.
   *
   * @param {string} value The text with escapes and line-ending backslashes applied.
   * @returns {string} The unescaped value.
   */
  unescapeMulti(value) {
    let out = "";
    let i = 0;
    while (i < value.length) {
      const c = value[i];
      if (c === "\\") {
        const escape = this.unescapeChar(value, i);
        out += escape.value;
        i += escape.length;
        continue;
      }
      out += c;
      i += 1;
    }
    return out;
  }

  /**
   * Parse an escape sequence at an index.
   *
   * @param {string} body The text.
   * @param {number} i The index.
   * @returns {{value: string, length: number}} The value and length consumed.
   */
  unescapeChar(body, i) {
    const c = body[i + 1];
    const simple = { b: "\b", t: "\t", n: "\n", f: "\f", r: "\r", '"': '"', "\\": "\\", "/": "/" };
    if (simple[c] !== undefined) return { value: simple[c], length: 2 };
    if (c === "u" || c === "U") {
      const count = c === "u" ? 4 : 8;
      const hex = body.slice(i + 2, i + 2 + count);
      if (hex.length !== count || !/^[0-9a-fA-F]+$/.test(hex)) this.fail("Invalid escaped character found");
      return { value: String.fromCodePoint(parseInt(hex, 16)), length: 2 + count };
    }
    this.fail("Invalid escaped character found");
    return { value: "", length: 1 };
  }

  /**
   * Parse one escape sequence in a single-line basic string.
   *
   * @returns {string} The escaped value.
   */
  parseEscape() {
    const body = this.text;
    const i = this.idx;
    const escape = this.unescapeChar(body, i);
    this.idx += escape.length;
    return escape.value;
  }

  /**
   * Parse an integer, float, boolean, or date, mirroring tomlkit's
   * `_parse_value` for non-string, non-composite values.
   *
   * @returns {*} The item.
   */
  parseScalar() {
    this.mark();
    const c = this.current;
    if (c === "t" && this.text.startsWith("true", this.idx)) {
      this.idx += 4;
      return new Bool(true, "true", new Trivia());
    }
    if (c === "f" && this.text.startsWith("false", this.idx)) {
      this.idx += 5;
      return new Bool(false, "false", new Trivia());
    }
    if (c === "i" || c === "n" || c === "+" || c === "-") {
      const rest = this.text.slice(this.idx, this.idx + 5);
      if (/^[+-]?(inf|nan)/.test(rest)) {
        const len = rest.startsWith("inf") || rest.startsWith("nan") ? 3 : 4;
        this.idx += len;
        const raw = this.extract();
        const value = raw.endsWith("nan") ? Number.NaN : raw.startsWith("-") ? -Infinity : Infinity;
        return new FloatItem(value, raw, new Trivia());
      }
    }
    this.advanceUntil(" \t\n\r#,]}");
    const raw = this.extract();
    if (raw === "") this.fail("Invalid value");
    const loose = looseRfc3339(raw);
    if (loose !== null) {
      if (loose.date && loose.time) {
        return this.parseDateTimeItem(raw);
      }
      if (loose.date) {
        this.mark();
        this.advanceUntil("\t\n\r#,]}");
        const tailRaw = this.extract();
        const timePart = tailRaw.replace(/[ \t]+$/, "");
        const commentWs = tailRaw.slice(timePart.length);
        const item = this.parseDateTimeItem(timePart === "" ? raw : raw + timePart);
        item.trivia.commentWs = commentWs;
        return item;
      }
      return this.parseDateTimeItem(raw);
    }
    return this.parseNumber(raw);
  }

  /**
   * Parse a number's raw text into an integer or float item.
   *
   * @param {string} raw The raw text.
   * @returns {*} The item.
   */
  parseNumber(raw) {
    if (raw === "true" || raw === "false") {
      return new Bool(raw === "true", raw, new Trivia());
    }
    if (/^0[xob]/.test(raw)) {
      let value;
      if (raw.startsWith("0x")) value = parseInt(raw.slice(2).replace(/_/g, ""), 16);
      else if (raw.startsWith("0o")) value = parseInt(raw.slice(2).replace(/_/g, ""), 8);
      else value = parseInt(raw.slice(2).replace(/_/g, ""), 2);
      if (Number.isNaN(value)) this.fail("Invalid integer");
      return new Integer(value, raw, new Trivia());
    }
    if (/^[+-]?[\d_]+$/.test(raw)) {
      const value = parseInt(raw.replace(/_/g, ""), 10);
      if (Number.isNaN(value)) this.fail("Invalid integer");
      return new Integer(value, raw, new Trivia());
    }
    if (/^[+-]?[\d_]/.test(raw) && !Number.isNaN(Number(raw.replace(/_/g, "")))) {
      const value = Number(raw.replace(/_/g, ""));
      return new FloatItem(value, raw, new Trivia());
    }
    this.fail(`Invalid number: ${JSON.stringify(raw)}`);
    return null;
  }

  /**
   * Advance until one of the stop characters.
   *
   * @param {string} stops The stop characters.
   */
  advanceUntil(stops) {
    while (!this.end && !stops.includes(this.current)) this.idx += 1;
  }

  /**
   * Parse a date, time, or datetime value from its raw text.
   *
   * @param {string} raw The raw text.
   * @returns {DateTimeItem} The item.
   */
  parseDateTimeItem(raw) {
    const value = parseRfc3339(raw);
    if (value === null) this.fail(`Invalid datetime: ${JSON.stringify(raw)}`);
    return new DateTimeItem(value, raw, new Trivia());
  }

  /**
   * Parse an array, keeping its raw text.
   *
   * @returns {ArrayItem} The array item.
   */
  parseArray() {
    const start = this.idx;
    this.idx += 1;
    /** @type {Array} */
    const items = [];
    while (true) {
      if (this.end) this.fail("Unterminated array found");
      this.parseWs();
      this.skipNewlinesAndComments();
      if (!this.end && this.current === "]") {
        this.idx += 1;
        break;
      }
      const value = this.parseValue();
      items.push(value);
      this.parseWs();
      this.skipNewlinesAndComments();
      if (!this.end && this.current === ",") {
        this.idx += 1;
        continue;
      }
      if (!this.end && this.current === "]") {
        this.idx += 1;
        break;
      }
      this.fail("Unterminated array found");
    }
    const raw = this.text.slice(start, this.idx);
    const array = new ArrayItem(items, new Trivia(), "");
    array.rawText = raw;
    return array;
  }

  /**
   * Skip newlines and comments inside a multi-line structure.
   */
  skipNewlinesAndComments() {
    while (!this.end) {
      const c = this.current;
      if (c === "\n" || c === " " || c === "\t" || c === "\r") {
        this.idx += 1;
        continue;
      }
      if (c === "#") {
        while (!this.end && this.current !== "\n") this.idx += 1;
        continue;
      }
      break;
    }
  }

  /**
   * Parse an inline table, keeping its raw text.
   *
   * @returns {InlineTable} The inline table item.
   */
  parseInlineTable() {
    const start = this.idx;
    this.idx += 1;
    const container = new Container(true);
    while (true) {
      if (this.end) this.fail("Unterminated inline table found");
      this.parseWs();
      if (!this.end && this.current === "}") {
        this.idx += 1;
        break;
      }
      const [key, value] = this.parseKeyValueInline();
      container.append(key, value);
      this.parseWs();
      if (!this.end && this.current === ",") {
        this.idx += 1;
        continue;
      }
      if (!this.end && this.current === "}") {
        this.idx += 1;
        break;
      }
      this.fail("Unterminated inline table found");
    }
    const raw = this.text.slice(start, this.idx);
    const table = new InlineTable(container, new Trivia());
    table.rawText = raw;
    return table;
  }

  /**
   * Parse a key-value pair inside an inline table.
   *
   * @returns {[Key, *]} The key and value.
   */
  parseKeyValueInline() {
    const key = this.parseKey();
    this.parseWs();
    if (this.end || this.current !== "=") this.fail("Invalid inline table");
    this.idx += 1;
    this.parseWs();
    const value = this.parseValue();
    value.trivia = new Trivia("", "", "", "");
    key.sep = " = ";
    return [key, value];
  }

  /**
   * Parse a table header and its contents, mirroring tomlkit's `_parse_table`.
   *
   * @param {Key|null} [parentName] The parent's key.
   * @param {Table|null} [parent] The parent table.
   * @returns {[Key, *]} The key and the table or array of tables.
   */
  parseTable(parentName = null, parent = null) {
    if (this.current !== "[") this.fail("Internal error: not a table");
    const indent = this.extract();
    this.idx += 1;
    if (this.end) this.fail("Unexpected end of file");
    let isAot = false;
    if (this.current === "[") {
      if (!this.inc()) this.fail("Unexpected end of file");
      isAot = true;
    }
    let key = this.parseKey();
    this.parseWs();
    if (this.end || this.current !== "]") this.fail("Unexpected character found");
    this.idx += 1;
    if (isAot) {
      if (this.end || this.current !== "]") this.fail("Unexpected character found");
      this.idx += 1;
    }
    key.sep = "";
    const fullKey = key;
    const nameParts = dottedParts(key);
    const parentParts = parentName === null ? [] : dottedParts(parentName);
    const missingTable = nameParts.length > parentParts.length + 1;
    const parts = nameParts.slice(parentParts.length);

    const [commentWs, comment, trail] = this.parseCommentTrail();
    let values = new Container(true);
    let table = new Table(
      values,
      new Trivia(indent, commentWs, comment, trail),
      isAot,
      parts.length > 0 ? parts[0].key : key.key,
      dottedKeyString(nameParts),
      false,
    );
    let result = null;
    if (parts.length > 1) {
      if (missingTable) {
        table = new Table(
          new Container(true),
          new Trivia("", commentWs, comment, trail),
          isAot && this.aotStack.some((k) => keysEqual(k, parts[0])),
          parts[0].key,
          null,
          true,
        );
      }
      result = table;
      key = parts[0];
      for (let i = 0; i < parts.length - 1; i += 1) {
        const part = parts[i + 1];
        const isLast = i === parts.length - 2;
        const existing = table.value.item(part.key);
        const child =
          existing instanceof Table && existing.isSuperTable()
            ? existing
            : new Table(
                new Container(true),
                new Trivia(indent, commentWs, comment, trail),
                isAot && isLast,
                part.key,
                isLast ? dottedKeyString(nameParts) : null,
                i < parts.length - 2,
              );
        if (child !== existing) {
          if (isAot && isLast) {
            table.value.append(part, new AoT([child], table.name, true));
          } else {
            table.value.append(part, child);
          }
        }
        table = child;
        values = table.value;
      }
    } else if (parts.length === 1) {
      key = parts[0];
    }
    // Parse the items of this table, plus nested child tables.
    while (!this.end) {
      const [itemKey, item] = this.parseItem();
      if (itemKey !== null) {
        this.appendParsed(values, itemKey, item);
        continue;
      }
      if (item !== null) {
        this.appendParsed(values, null, item);
        continue;
      }
      if (this.current === "[") {
        const [, nextKey] = this.peekTable();
        if (isChildOf(fullKey, nextKey)) {
          const [childKey, childTable] = this.parseTable(fullKey, table);
          this.appendParsed(values, childKey, childTable);
          continue;
        }
        break;
      }
      break;
    }
    if (result === null) {
      result = table;
      if (isAot && (this.aotStack.length === 0 || !keysEqual(fullKey, this.aotStack[this.aotStack.length - 1]))) {
        result = this.parseAot(result, fullKey);
      }
    }
    return [key, result];
  }

  /**
   * Bundle the sibling tables of an array of tables, like `_parse_aot`.
   *
   * @param {Table} first The first table.
   * @param {Key} nameFirst The array's key.
   * @returns {AoT} The array of tables.
   */
  parseAot(first, nameFirst) {
    const payload = [first];
    this.aotStack.push(nameFirst);
    while (!this.end) {
      const [nextIsAot, nextKey] = this.peekTable();
      if (nextIsAot && keysEqual(nextKey, nameFirst)) {
        const [, table] = this.parseTable(nameFirst);
        payload.push(table);
      } else {
        break;
      }
    }
    this.aotStack.pop();
    return new AoT(payload, nameFirst.key, true);
  }

  /**
   * Append a parsed item, merging consecutive whitespace.
   *
   * @param {Container} container The container.
   * @param {Key|null} key The key.
   * @param {*} item The item.
   */
  appendParsed(container, key, item) {
    if (key === null && item instanceof Whitespace) {
      const last = container.body[container.body.length - 1];
      if (last !== undefined && last[1] instanceof Whitespace) {
        const start = this.idx - (last[1].text.length + item.text.length);
        container.body[container.body.length - 1] = [last[0], new Whitespace(this.text.slice(start, this.idx))];
        return;
      }
    }
    container.append(key, item);
  }

  /**
   * Peek at the next table header without consuming it, like `_peek_table`:
   * the index and marker are restored.
   *
   * @returns {[boolean, Key]} Whether it is an array of tables and its key.
   */
  peekTable() {
    const saved = this.idx;
    const savedMarker = this.marker;
    this.idx += 1;
    let isAot = false;
    if (this.current === "[") {
      isAot = true;
      this.idx += 1;
    }
    const key = this.parseKey();
    this.idx = saved;
    this.marker = savedMarker;
    return [isAot, key];
  }
}

/**
 * Clear the parsed flag on a container and its children, like tomlkit's
 * `parsing(False)` applied after parsing a document.
 *
 * @param {Container} container The container.
 */
function clearParsed(container) {
  container.parsed = false;
  for (const [, item] of container.body) {
    if (item instanceof Table) clearParsed(item.value);
    else if (item instanceof AoT) {
      for (const table of item.body) clearParsed(table.value);
    } else if (item instanceof InlineTable) {
      item.value.parsed = false;
    }
  }
}

/**
 * Split a dotted key into its parts.
 *
 * @param {Key} key The key.
 * @returns {Key[]} The parts.
 */
function dottedParts(key) {
  if (key instanceof DottedKey) return [...key.parts];
  return [key];
}

/**
 * Render a dotted key back to its text.
 *
 * @param {Key[]} parts The parts.
 * @returns {string} The text.
 */
function dottedKeyString(parts) {
  return parts.map((part) => part.asString()).join(".");
}

/**
 * Whether a key is a child of a parent key.
 *
 * @param {Key} parent The parent.
 * @param {Key} child The child.
 * @returns {boolean} Whether it is a child.
 */
function isChildOf(parent, child) {
  const parentParts = dottedParts(parent);
  const childParts = dottedParts(child);
  if (childParts.length <= parentParts.length) return false;
  for (let i = 0; i < parentParts.length; i += 1) {
    if (parentParts[i].key !== childParts[i].key) return false;
  }
  return true;
}

/**
 * Whether two keys are equal.
 *
 * @param {Key} a The first key.
 * @param {Key} b The second key.
 * @returns {boolean} Whether they are equal.
 */
function keysEqual(a, b) {
  const aParts = dottedParts(a);
  const bParts = dottedParts(b);
  if (aParts.length !== bParts.length) return false;
  for (let i = 0; i < aParts.length; i += 1) {
    if (aParts[i].key !== bParts[i].key) return false;
  }
  return true;
}

/**
 * Match a value against tomlkit's loose RFC 3339 pattern, reporting whether a
 * date and/or time is present.
 *
 * @param {string} text The text.
 * @returns {{date: boolean, time: boolean}|null} The parts found, or null.
 */
function looseRfc3339(text) {
  const match = /^(\d{4})-(\d{2})-(\d{2})([Tt ](\d{2}):(\d{2})(:(\d{2})(\.(\d+))?)?)?([Zz]|[+-]\d{2}:\d{2})?$/.exec(text);
  if (match === null) {
    const timeOnly = /^(\d{2}):(\d{2})(:(\d{2})(\.(\d+))?)?$/.exec(text);
    if (timeOnly === null) return null;
    return { date: false, time: true };
  }
  return { date: true, time: match[4] !== undefined };
}

/**
 * Parse an RFC 3339 date, time or datetime.
 *
 * @param {string} string The text.
 * @returns {object|null} The value, or null.
 */
function parseRfc3339(string) {
  const datetime = /^(\d{4})-(\d{2})-(\d{2})[Tt ](\d{2}):(\d{2})(?::(\d{2})(?:\.(\d+))?)?(Z|z|[+-]\d{2}:\d{2})?$/.exec(string);
  if (datetime) {
    const [, y, mo, d, h, mi, s, frac, tz] = datetime;
    const micro = frac !== undefined ? parseInt(frac.padEnd(6, "0").slice(0, 6), 10) : 0;
    let tzinfo = null;
    if (tz !== undefined) {
      if (tz === "Z" || tz === "z") {
        tzinfo = { offsetSeconds: 0, name: "UTC" };
      } else {
        const sign = tz[0] === "-" ? -1 : 1;
        const hours = parseInt(tz.slice(1, 3), 10);
        const minutes = parseInt(tz.slice(4, 6), 10);
        tzinfo = { offsetSeconds: sign * (hours * 3600 + minutes * 60), name: tz };
      }
    }
    return new PyDateTime(Number(y), Number(mo), Number(d), Number(h), Number(mi), Number(s ?? 0), micro, tzinfo);
  }
  const date = /^(\d{4})-(\d{2})-(\d{2})$/.exec(string);
  if (date) {
    const value = new PyDateTime(Number(date[1]), Number(date[2]), Number(date[3]));
    return value.asDate();
  }
  const time = /^(\d{2}):(\d{2})(?::(\d{2})(?:\.(\d+))?)?$/.exec(string);
  if (time) {
    const micro = time[4] !== undefined ? parseInt(time[4].padEnd(6, "0").slice(0, 6), 10) : 0;
    return { hour: Number(time[1]), minute: Number(time[2]), second: Number(time[3] ?? 0), microsecond: micro };
  }
  return null;
}

module.exports = {
  Comment,
  Parser,
  TomlParseError,
  dottedParts,
  keysEqual,
  isChildOf,
  parseRfc3339,
};
