/**
 * A TOML reader.
 *
 * The scanner walks the document once and builds a tree of tables, arrays and
 * scalars, each with the span it covers, so that the TOML entry points can
 * report failures where their Rust crates report them. Dialect objects supply
 * the wording and the recursion limit of the crate they stand for.
 */

const BARE_KEY = /[A-Za-z0-9_-]/;
// The lexer of the `toml` crate reads a whole run of characters as one key and
// only looks at what is in it once the pair around it has parsed.
const PERMISSIVE_KEY = /[^\s=.[\]{},#'"]/;
const TOKEN_CHARACTER = /[=.[\]{},:'"#\n\r]/;
const DIGITS = { 10: /[0-9]/, 16: /[0-9A-Fa-f]/, 8: /[0-7]/, 2: /[01]/ };
const DATE_TIME =
  /^\d{4}-\d{2}-\d{2}([Tt ]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})?)?$|^\d{2}:\d{2}:\d{2}(\.\d+)?$/;

function table(span, details) {
  return {
    kind: 'table',
    entries: new Map(),
    inline: false,
    explicit: false,
    dotted: false,
    span,
    ...details,
  };
}

function scalar(type, value, span, text) {
  return { kind: 'scalar', type, value, span, text };
}

class Scanner {
  constructor(text, dialect) {
    this.text = text;
    this.at = 0;
    this.dialect = dialect;
    this.depth = 0;
    this.lastEnd = 0;
  }

  fail(code, span, extra) {
    throw this.dialect.parseError(code, span, {
      at: this.at,
      found: this.found(),
      char: this.peek() ?? '',
      ...extra,
    });
  }

  peek(offset = 0) {
    return this.text[this.at + offset];
  }

  done() {
    return this.at >= this.text.length;
  }

  starts(text) {
    return this.text.startsWith(text, this.at);
  }

  span(start, end = this.at) {
    return { start, end };
  }

  here() {
    return { start: this.at, end: this.at };
  }

  after() {
    return { start: this.at + 1, end: this.at + 2 };
  }

  afterLastToken() {
    return { start: this.lastEnd, end: this.lastEnd + 1 };
  }

  found() {
    if (this.done()) {
      return 'eof';
    }
    const char = this.peek();
    if (char === '\n') {
      return 'a newline';
    }
    if (char === '=') {
      return 'an equals';
    }
    if (char === ',') {
      return 'a comma';
    }
    if (char === '.') {
      return 'a period';
    }
    if (char === '[') {
      return 'a left bracket';
    }
    if (char === ']') {
      return 'a right bracket';
    }
    if (char === '{') {
      return 'a left brace';
    }
    if (char === '}') {
      return 'a right brace';
    }
    if (char === '"' || char === "'") {
      return 'a string';
    }
    if (char === '#') {
      return 'a comment';
    }
    if (char === ':') {
      return 'a colon';
    }
    return 'an identifier';
  }

  skipSpaces() {
    while (this.peek() === ' ' || this.peek() === '\t') {
      this.at += 1;
    }
  }

  skipComment() {
    if (this.peek() !== '#') {
      return;
    }
    while (!this.done() && this.peek() !== '\n') {
      if (this.peek() === '\r' && this.peek(1) !== '\n') {
        this.fail('bare-carriage-return', this.after());
      }
      this.at += 1;
    }
  }

  skipNewline() {
    if (this.peek() === '\r') {
      if (this.peek(1) !== '\n') {
        this.fail('bare-carriage-return', this.after());
      }
      this.at += 2;
      return true;
    }
    if (this.peek() === '\n') {
      this.at += 1;
      return true;
    }
    return false;
  }

  skipBlanks() {
    for (;;) {
      this.skipSpaces();
      this.skipComment();
      if (!this.skipNewline()) {
        return;
      }
    }
  }

  requireLineEnd() {
    this.skipSpaces();
    if (this.peek() === '#') {
      this.skipComment();
    }
    if (this.done()) {
      return;
    }
    if (!this.skipNewline()) {
      this.fail('expected-newline', this.span(this.at, this.at + 1), { found: this.found() });
    }
  }

  // ---- keys -------------------------------------------------------------

  readSimpleKey() {
    const start = this.at;
    const char = this.peek();
    if (char === '"' || char === "'") {
      const value = this.readString();
      return { key: value.value, span: this.span(start) };
    }
    const pattern = this.dialect.permissiveKeys ? PERMISSIVE_KEY : BARE_KEY;
    while (!this.done() && pattern.test(this.peek())) {
      this.at += 1;
    }
    if (this.at === start) {
      this.fail('expected-key', this.span(start, start + 1), {
        char: char ?? '',
        isEquals: char === '=',
        isToken: char === undefined || TOKEN_CHARACTER.test(char) || /\s/.test(char),
      });
    }
    return { key: this.text.slice(start, this.at), span: this.span(start), unquoted: true };
  }

  /** Check that the unquoted keys of a pair hold only key characters. */
  validateKeys(path) {
    if (!this.dialect.permissiveKeys) {
      return;
    }
    for (const part of path) {
      if (part.unquoted !== true) {
        continue;
      }
      for (let index = 0; index < part.key.length; index += 1) {
        if (!BARE_KEY.test(part.key[index])) {
          const at = part.span.start + index;
          // The `toml` crate marks the character in bytes, as the input holds it.
          const carets = Buffer.byteLength(String.fromCodePoint(part.key.codePointAt(index)), 'utf8');
          this.fail(
            'invalid-unquoted-key',
            { start: at, end: at + 1, carets },
            { key: part.key, char: part.key[index] },
          );
        }
      }
    }
  }

  readKeyPath() {
    const parts = [this.readSimpleKey()];
    for (;;) {
      this.skipSpaces();
      if (this.peek() !== '.') {
        return parts;
      }
      this.at += 1;
      this.skipSpaces();
      parts.push(this.readSimpleKey());
    }
  }

  // ---- strings ----------------------------------------------------------

  readString() {
    const start = this.at;
    if (this.starts('"""')) {
      return this.readMultiline('"""', true, start);
    }
    if (this.starts("'''")) {
      return this.readMultiline("'''", false, start);
    }
    if (this.peek() === '"') {
      return this.readSingleLine('"', true, start);
    }
    return this.readSingleLine("'", false, start);
  }

  readSingleLine(quote, escaped, start) {
    this.at += 1;
    let value = '';
    for (;;) {
      if (this.done() || this.peek() === '\n' || this.peek() === '\r') {
        this.fail('unterminated-string', this.span(this.at, this.at + 1), {
          multiline: false,
          escaped,
          start,
          atEof: this.done(),
        });
      }
      const char = this.peek();
      if (char === quote) {
        this.at += 1;
        return { value, span: this.span(start) };
      }
      if (escaped && char === '\\') {
        value += this.readEscape();
        continue;
      }
      this.rejectControl(char, escaped);
      value += char;
      this.at += char.length;
    }
  }

  readMultiline(fence, escaped, start) {
    this.at += 3;
    if (this.peek() === '\r' && this.peek(1) === '\n') {
      this.at += 2;
    } else if (this.peek() === '\n') {
      this.at += 1;
    }
    let value = '';
    for (;;) {
      if (this.done()) {
        this.fail('unterminated-string', this.span(this.at, this.at + 1), {
          multiline: true,
          escaped,
          start,
          atEof: true,
        });
      }
      if (this.starts(fence)) {
        this.at += 3;
        // Up to two extra quotes belong to the content.
        let extra = 0;
        while (extra < 2 && this.peek() === fence[0]) {
          value += fence[0];
          this.at += 1;
          extra += 1;
        }
        return { value, span: this.span(start) };
      }
      const char = this.peek();
      if (escaped && char === '\\') {
        const next = this.peek(1);
        if (next === '\n' || next === '\r' || next === ' ' || next === '\t') {
          const lineEndAt = this.at + 1;
          let cursor = this.at + 1;
          while (this.text[cursor] === ' ' || this.text[cursor] === '\t') {
            cursor += 1;
          }
          if (this.text[cursor] === '\n' || this.text[cursor] === '\r') {
            this.at = cursor;
            while (
              this.peek() === ' ' ||
              this.peek() === '\t' ||
              this.peek() === '\n' ||
              this.peek() === '\r'
            ) {
              this.at += 1;
            }
            continue;
          }
          this.at = lineEndAt;
          this.fail('invalid-escape', this.span(this.at, this.at + 1), { char: this.peek() });
        }
        value += this.readEscape();
        continue;
      }
      if (char === '\n') {
        value += char;
        this.at += 1;
        continue;
      }
      if (char === '\r') {
        if (this.peek(1) !== '\n') {
          this.fail('bare-carriage-return', this.after());
        }
        value += '\r\n';
        this.at += 2;
        continue;
      }
      this.rejectControl(char, escaped);
      value += char;
      this.at += char.length;
    }
  }

  rejectControl(char, escaped) {
    const code = char.codePointAt(0);
    if ((code < 0x20 && char !== '\t') || code === 0x7f) {
      this.fail(escaped ? 'invalid-char-in-string' : 'invalid-char-in-string', this.here(), {
        char,
      });
    }
  }

  readEscape() {
    const escapeAt = this.at;
    this.at += 1;
    const char = this.peek();
    const simple = { b: '\b', t: '\t', n: '\n', f: '\f', r: '\r', '"': '"', '\\': '\\', e: '\u001b' };
    if (simple[char] !== undefined) {
      this.at += 1;
      return simple[char];
    }
    if (char === 'u' || char === 'U' || char === 'x') {
      const width = char === 'u' ? 4 : char === 'U' ? 8 : 2;
      this.at += 1;
      const digitsStart = this.at;
      let text = '';
      while (text.length < width && !this.done() && DIGITS[16].test(this.peek())) {
        text += this.peek();
        this.at += 1;
      }
      if (text.length < width) {
        this.fail('too-few-unicode-digits', this.span(digitsStart, digitsStart + 1), {
          escapeAt,
          char: this.peek() ?? '',
        });
      }
      const code = Number.parseInt(text, 16);
      if (code > 0x10ffff || (code >= 0xd800 && code <= 0xdfff)) {
        this.fail('invalid-escape-value', this.span(digitsStart, digitsStart + 1), {
          code,
          escapeAt,
        });
      }
      return String.fromCodePoint(code);
    }
    this.fail('missing-escaped-value', this.span(escapeAt + 1, escapeAt + 2), {
      char: char ?? '',
    });
    return '';
  }

  // ---- values -----------------------------------------------------------

  readValue() {
    this.skipSpaces();
    if (this.done() || this.peek() === '\n' || this.peek() === '\r') {
      this.fail('missing-value', this.span(this.at, this.at + 1), { found: this.found() });
    }
    const start = this.at;
    const char = this.peek();
    if (char === '"' || char === "'") {
      const { value, span } = this.readString();
      return scalar('string', value, span, this.text.slice(span.start, span.end));
    }
    if (char === '[') {
      return this.readArray();
    }
    if (char === '{') {
      return this.readInlineTable();
    }
    if (this.starts('true')) {
      this.at += 4;
      return scalar('boolean', true, this.span(start), 'true');
    }
    if (this.starts('false')) {
      this.at += 5;
      return scalar('boolean', false, this.span(start), 'false');
    }
    return this.readNumberOrDate(start);
  }

  readArray() {
    const start = this.at;
    this.at += 1;
    this.enter(this.span(start, start + 1));
    const items = [];
    for (;;) {
      this.skipArrayBlanks();
      if (this.done()) {
        this.fail('unclosed-array', this.span(this.at, this.at + 1), { found: this.found() });
      }
      if (this.peek() === ']') {
        this.at += 1;
        this.leave();
        return { kind: 'array', items, tables: false, span: this.span(start) };
      }
      if (this.peek() === ',') {
        this.fail('extra-comma-in-array', this.span(this.at, this.at + 1), {
          found: this.found(),
        });
      }
      items.push(this.readValue());
      this.lastEnd = this.at;
      this.skipArrayBlanks();
      if (this.peek() === ',') {
        this.at += 1;
        continue;
      }
      if (this.peek() === ']') {
        this.at += 1;
        this.leave();
        return { kind: 'array', items, tables: false, span: this.span(start) };
      }
      if (this.done()) {
        this.fail('unclosed-array', this.afterLastToken(), { found: this.found() });
      }
      this.fail('missing-comma-in-array', this.span(this.at, this.at + 1), {
        found: this.found(),
      });
    }
  }

  skipArrayBlanks() {
    for (;;) {
      this.skipSpaces();
      if (this.peek() === '#') {
        this.skipComment();
        continue;
      }
      if (!this.skipNewline()) {
        return;
      }
    }
  }

  readInlineTable() {
    const start = this.at;
    this.at += 1;
    this.enter(this.span(start, start + 1));
    const node = table(this.span(start), { inline: true, explicit: true });
    this.skipSpaces();
    if (this.peek() === '}') {
      this.at += 1;
      this.leave();
      node.span = this.span(start);
      return node;
    }
    for (;;) {
      this.skipSpaces();
      const path = this.readKeyPath();
      this.skipSpaces();
      if (this.peek() !== '=') {
        this.fail('expected-equals', this.span(this.at, this.at + 1), { found: this.found() });
      }
      this.at += 1;
      this.validateKeys(path);
      const value = this.readValue();
      this.insert(node, path, value, { dotted: true });
      this.lastEnd = this.at;
      this.skipSpaces();
      if (this.peek() === ',') {
        this.at += 1;
        this.skipSpaces();
        if (this.peek() === '}') {
          if (!this.dialect.allowTrailingComma) {
            this.fail('expected-key', this.span(this.at, this.at + 1), { isToken: true });
          }
          this.at += 1;
          this.leave();
          node.span = this.span(start);
          return node;
        }
        continue;
      }
      if (this.peek() === '}') {
        this.at += 1;
        this.leave();
        node.span = this.span(start);
        return node;
      }
      if (this.done() || this.peek() === '\n' || this.peek() === '\r') {
        this.fail('unclosed-inline-table', this.afterLastToken(), { found: this.found() });
      }
      this.fail('missing-comma-in-inline-table', this.span(this.at, this.at + 1), {
        found: this.found(),
      });
    }
  }

  enter(span) {
    this.depth += 1;
    if (this.dialect.maxDepth !== undefined && this.depth > this.dialect.maxDepth) {
      this.fail('max-depth', span, {});
    }
  }

  leave() {
    this.depth -= 1;
  }

  readNumberOrDate(start) {
    let end = start;
    while (end < this.text.length && /[-+_.:0-9A-Za-z]/.test(this.text[end])) {
      end += 1;
    }
    // A date-time may hold a single space between the date and the time.
    const spaceDate = /^\d{4}-\d{2}-\d{2}$/.test(this.text.slice(start, end));
    if (spaceDate && this.text[end] === ' ' && /^\d{2}:\d{2}/.test(this.text.slice(end + 1))) {
      let after = end + 1;
      while (after < this.text.length && /[-+_.:0-9A-Za-z]/.test(this.text[after])) {
        after += 1;
      }
      end = after;
    }
    const text = this.text.slice(start, end);
    if (text === '') {
      this.fail('missing-value', this.span(start, start + 1), { found: this.found() });
    }
    this.at = end;
    const span = this.span(start, end);
    if (DATE_TIME.test(text)) {
      return scalar('datetime', text, span, text);
    }
    return this.parseNumber(text, span);
  }

  parseNumber(text, span) {
    const special = {
      inf: Infinity,
      '+inf': Infinity,
      '-inf': -Infinity,
      nan: NaN,
      '+nan': NaN,
      '-nan': NaN,
    };
    if (Object.hasOwn(special, text)) {
      return scalar('float', special[text], span, text);
    }
    const signed = /^[+-]/.test(text);
    const body = signed ? text.slice(1) : text;
    const radixPrefix = /^0([xob])/.exec(body);
    if (radixPrefix) {
      if (signed) {
        this.fail('signed-radix', span, { text });
      }
      const radix = { x: 16, o: 8, b: 2 }[radixPrefix[1]];
      const digits = body.slice(2);
      this.checkDigits(digits, radix, span, text);
      const value = BigInt(`0${radixPrefix[1]}${digits.replaceAll('_', '')}`);
      this.checkIntegerRange(value, span, text);
      return scalar('integer', value, span, text);
    }
    if (/^[0-9](_?[0-9])*$/.test(body)) {
      if (body.length > 1 && body[0] === '0') {
        this.fail('leading-zero', { start: span.start, end: span.start + 1 }, { text });
      }
      const value = BigInt((signed ? text[0] : '') + body.replaceAll('_', ''));
      this.checkIntegerRange(value, span, text);
      return scalar('integer', value, span, text);
    }
    const float = /^(?:[0-9](?:_?[0-9])*)(?:\.[0-9](?:_?[0-9])*)?(?:[eE][+-]?[0-9](?:_?[0-9])*)?$/;
    if (float.test(body) && /[.eE]/.test(body)) {
      if (/^0[0-9]/.test(body)) {
        this.fail('leading-zero', { start: span.start, end: span.start + 1 }, { text });
      }
      const value = Number((signed ? text[0] : '') + body.replaceAll('_', ''));
      return scalar('float', value, span, text);
    }
    this.fail('invalid-number', span, { text });
    return undefined;
  }

  checkIntegerRange(value, span, text) {
    const limit = this.dialect.integerLimit;
    if (limit !== undefined && (value < limit.min || value > limit.max)) {
      this.fail('invalid-number', span, { text });
    }
  }

  checkDigits(digits, radix, span, text) {
    if (digits === '' || !new RegExp(`^[${radix === 16 ? '0-9A-Fa-f' : radix === 8 ? '0-7' : '01'}](_?[${radix === 16 ? '0-9A-Fa-f' : radix === 8 ? '0-7' : '01'}])*$`).test(digits)) {
      this.fail('invalid-number', span, { text });
    }
  }

  // ---- document ---------------------------------------------------------

  /** Insert a value under a (possibly dotted) key path. */
  insert(root, path, value, options = {}) {
    const context = options.path ?? [];
    let node = root;
    for (let index = 0; index < path.length - 1; index += 1) {
      const { key, span } = path[index];
      const existing = node.entries.get(key);
      if (existing === undefined) {
        const child = table(span, { dotted: Boolean(options.dotted), inline: node.inline });
        node.entries.set(key, { value: child, keySpan: span });
        node = child;
        continue;
      }
      const child = existing.value;
      if (child.kind !== 'table' || (child.inline && !options.dotted) || child.explicit) {
        this.fail('duplicate-key', span, { key, path: [...context, ...path.slice(0, index)] });
      }
      node = child;
    }
    const last = path[path.length - 1];
    if (node.entries.has(last.key)) {
      this.fail('duplicate-key', last.span, {
        key: last.key,
        path: [...context, ...path.slice(0, -1)],
      });
    }
    node.entries.set(last.key, { value, keySpan: last.span });
  }

  /** Walk to the table a `[header]` names, creating implicit tables. */
  tableFor(root, path, arrayOfTables, headerStart) {
    let node = root;
    for (let index = 0; index < path.length - 1; index += 1) {
      const { key, span } = path[index];
      const existing = node.entries.get(key);
      if (existing === undefined) {
        const child = table(span, {});
        node.entries.set(key, { value: child, keySpan: span });
        node = child;
        continue;
      }
      let child = existing.value;
      if (child.kind === 'array' && child.tables) {
        child = child.items[child.items.length - 1];
      }
      if (child.kind !== 'table' || child.inline || child.dotted) {
        this.fail('duplicate-key', span, { key, path: path.slice(0, index), headerStart });
      }
      node = child;
    }
    const last = path[path.length - 1];
    const existing = node.entries.get(last.key);
    if (arrayOfTables) {
      if (existing === undefined) {
        const array = { kind: 'array', items: [], tables: true, span: last.span };
        node.entries.set(last.key, { value: array, keySpan: last.span });
        const element = table(last.span, { explicit: true });
        array.items.push(element);
        return element;
      }
      if (existing.value.kind !== 'array' || !existing.value.tables) {
        this.fail('redefine-as-array', last.span, {
          key: last.key,
          path: path.slice(0, -1),
          headerStart,
        });
      }
      const element = table(last.span, { explicit: true });
      existing.value.items.push(element);
      return element;
    }
    if (existing === undefined) {
      const child = table(last.span, { explicit: true });
      node.entries.set(last.key, { value: child, keySpan: last.span });
      return child;
    }
    const child = existing.value;
    const tableLike = child.kind === 'table' && !child.inline && !child.dotted;
    const arrayOfTablesHere = child.kind === 'array' && child.tables;
    if (!tableLike && !arrayOfTablesHere) {
      this.fail('duplicate-key', last.span, {
        key: last.key,
        path: path.slice(0, -1),
        headerStart,
      });
    }
    if (!tableLike || child.explicit) {
      this.fail('duplicate-table', last.span, {
        key: last.key,
        path: [...path.slice(0, -1), last],
        headerStart,
      });
    }
    child.explicit = true;
    return child;
  }

  parseDocument() {
    const root = table({ start: 0, end: this.text.length }, { explicit: true });
    root.hasLines = false;
    let current = root;
    let currentPath = [];
    this.skipBlanks();
    while (!this.done()) {
      if (this.peek() === '[') {
        const headerStart = this.at;
        this.at += 1;
        const arrayOfTables = this.peek() === '[';
        if (arrayOfTables) {
          this.at += 1;
        }
        this.skipSpaces();
        const path = this.readKeyPath();
        this.skipSpaces();
        const closing = arrayOfTables ? ']]' : ']';
        if (!this.starts(closing)) {
          this.fail(arrayOfTables ? 'unclosed-array-table' : 'unclosed-table', {
            start: this.at,
            end: this.at + 1,
          }, { found: this.found(), start: headerStart });
        }
        this.at += closing.length;
        root.hasLines = true;
        this.validateKeys(path);
        root.lastHeaderStart = headerStart;
        current = this.tableFor(root, path, arrayOfTables, headerStart);
        currentPath = path;
        this.requireLineEnd();
      } else {
        const path = this.readKeyPath();
        this.skipSpaces();
        if (this.peek() !== '=') {
          this.fail('expected-equals', { start: this.at, end: this.at + 1 }, {
            found: this.found(),
            path: currentPath,
          });
        }
        this.at += 1;
        root.hasLines = true;
        this.validateKeys(path);
        const value = this.readValue();
        this.insert(current, path, value, { dotted: true, path: currentPath });
        this.requireLineEnd();
      }
      this.skipBlanks();
    }
    return root;
  }
}

/** Read a TOML document into a tree of tables, arrays and scalars. */
export function parseTomlDocument(text, dialect) {
  return new Scanner(text, dialect).parseDocument();
}
