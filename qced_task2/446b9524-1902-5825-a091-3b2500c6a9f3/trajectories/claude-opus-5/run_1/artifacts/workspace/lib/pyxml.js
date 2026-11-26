'use strict';

/**
 * The slice of `xml.etree.ElementTree` the Burp input of this tool needs.
 *
 * The original reads a Burp "Save selected items" export through
 * ElementTree, which parses with expat. Malformed exports therefore end the
 * run with xml.etree.ElementTree.ParseError, whose message carries expat's
 * reason and the line and column at which expat stopped, so this parser
 * reports the same reasons at the same positions.
 *
 * Columns are counted in characters; expat counts them in bytes, which only
 * differs for lines that contain non-ASCII text.
 */

const { ParseError } = require('./errors');

const NAME_START = /[A-Za-z_:\u00c0-\u02ff\u0370-\u1fff\u2070-\ud7ff\uf900-\ufdcf\ufdf0-\ufffd]/;
const NAME_CHAR = /[-A-Za-z0-9._:\u00b7\u00c0-\u02ff\u0300-\u036f\u0370-\u1fff\u200c\u200d\u2070-\u218f\u2c00-\ud7ff\uf900-\ufdcf\ufdf0-\ufffd]/;
const WHITESPACE = /[ \t\r\n]/;
// Tokens expat recognises in the prolog but cannot accept there
const MISPLACED_TOKENS = '>()[]|,';
// Tokens expat cannot finish reading on its own
const UNCLOSED_TOKENS = '"\'#%';

const ENTITIES = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'" };

class Element {
  constructor(tag, attrib) {
    this.tag = tag;
    this.attrib = attrib;
    this.text = null;
    this.children = [];
  }

  /** ElementTree's find() for a direct child tag. */
  find(tag) {
    return this.children.find((child) => child.tag === tag) ?? null;
  }

  *[Symbol.iterator]() {
    yield* this.children;
  }
}

class Parser {
  constructor(text) {
    this.text = text;
    this.index = 0;
  }

  get done() {
    return this.index >= this.text.length;
  }

  peek(offset = 0) {
    return this.text[this.index + offset];
  }

  startsWith(prefix) {
    return this.text.startsWith(prefix, this.index);
  }

  fail(reason, index = this.index) {
    const consumed = this.text.slice(0, index);
    const lastBreak = consumed.lastIndexOf('\n');
    const line = consumed.split('\n').length;
    const column = Array.from(consumed.slice(lastBreak + 1)).length;
    throw new ParseError(reason, line, column);
  }

  skipWhitespace() {
    while (!this.done && WHITESPACE.test(this.peek())) {
      this.index += 1;
    }
  }

  /** Comments, processing instructions and doctype declarations. */
  skipMarkupDeclaration() {
    const start = this.index;
    if (this.startsWith('<!--')) {
      const end = this.text.indexOf('-->', this.index + 4);
      if (end === -1) {
        this.fail('unclosed token', start);
      }
      this.index = end + 3;
      return true;
    }
    if (this.startsWith('<?')) {
      const end = this.text.indexOf('?>', this.index + 2);
      if (end === -1) {
        this.fail('unclosed token', start);
      }
      this.index = end + 2;
      return true;
    }
    if (this.startsWith('<!DOCTYPE')) {
      this.index += '<!DOCTYPE'.length;
      let depth = 0;
      while (!this.done) {
        const char = this.peek();
        this.index += 1;
        if (char === '[') {
          depth += 1;
        } else if (char === ']') {
          depth -= 1;
        } else if (char === '>' && depth <= 0) {
          return true;
        }
      }
      this.fail('unclosed token', start);
    }
    return false;
  }

  parseName() {
    const start = this.index;
    while (!this.done && NAME_CHAR.test(this.peek())) {
      this.index += 1;
    }
    return this.text.slice(start, this.index);
  }

  /** Read everything before the root element, erroring like expat does. */
  parseProlog() {
    for (;;) {
      this.skipWhitespace();
      if (this.done) {
        this.fail('no element found');
      }
      if (this.skipMarkupDeclaration()) {
        continue;
      }
      if (this.peek() !== '<') {
        const char = this.peek();
        if (MISPLACED_TOKENS.includes(char)) {
          this.fail('syntax error');
        }
        if (UNCLOSED_TOKENS.includes(char)) {
          this.fail('unclosed token');
        }
        if (!NAME_CHAR.test(char)) {
          this.fail('not well-formed (invalid token)');
        }
        // a name is a token expat knows but cannot accept in the prolog
        const start = this.index;
        this.parseName();
        if (!this.done && !WHITESPACE.test(this.peek())) {
          this.fail('not well-formed (invalid token)');
        }
        this.fail('syntax error', start);
      }
      if (this.startsWith('<![CDATA[') || this.startsWith('<!')) {
        this.fail('syntax error');
      }
      if (this.index + 1 >= this.text.length) {
        this.fail('unclosed token');
      }
      if (!NAME_START.test(this.peek(1))) {
        this.fail('not well-formed (invalid token)', this.index + 1);
      }
      return;
    }
  }

  parseStartTag() {
    const start = this.index;
    this.index += 1; // '<'
    const tag = this.parseName();
    const attrib = {};
    for (;;) {
      const hadWhitespace = WHITESPACE.test(this.peek() ?? '');
      this.skipWhitespace();
      if (this.done) {
        this.fail('unclosed token', start);
      }
      if (this.peek() === '>') {
        this.index += 1;
        return { tag, attrib, empty: false };
      }
      if (this.startsWith('/>')) {
        this.index += 2;
        return { tag, attrib, empty: true };
      }
      if (!hadWhitespace || !NAME_START.test(this.peek())) {
        this.fail('not well-formed (invalid token)');
      }
      const nameStart = this.index;
      const name = this.parseName();
      this.skipWhitespace();
      if (this.peek() !== '=') {
        this.fail('not well-formed (invalid token)');
      }
      this.index += 1;
      this.skipWhitespace();
      const quote = this.peek();
      if (quote !== '"' && quote !== "'") {
        this.fail('not well-formed (invalid token)');
      }
      this.index += 1;
      const end = this.text.indexOf(quote, this.index);
      if (end === -1) {
        this.fail('unclosed token', start);
      }
      const value = this.text.slice(this.index, end);
      this.index = end + 1;
      if (name in attrib) {
        this.fail('duplicate attribute', nameStart);
      }
      attrib[name] = this.replaceEntities(value, nameStart);
    }
  }

  replaceEntities(text, offset) {
    return text.replace(/&(#?\w+);?/g, (match, name, position) => {
      const resolved = this.resolveEntity(match, name);
      if (resolved === null) {
        this.fail('undefined entity', offset + position);
      }
      return resolved;
    });
  }

  resolveEntity(reference, name) {
    if (!reference.endsWith(';')) {
      return null;
    }
    if (name.startsWith('#x') || name.startsWith('#X')) {
      return String.fromCodePoint(parseInt(name.slice(2), 16));
    }
    if (name.startsWith('#')) {
      return String.fromCodePoint(parseInt(name.slice(1), 10));
    }
    return ENTITIES[name] ?? null;
  }

  /** Read an element and everything it contains. */
  parseElement() {
    const { tag, attrib, empty } = this.parseStartTag();
    const element = new Element(tag, attrib);
    if (empty) {
      return element;
    }

    const appendText = (text) => {
      if (element.children.length === 0) {
        element.text = (element.text ?? '') + text;
      }
    };

    for (;;) {
      if (this.done) {
        this.fail('no element found');
      }
      if (this.peek() !== '<') {
        if (this.peek() === '&') {
          const start = this.index;
          const match = /^&(#?\w+);?/.exec(this.text.slice(this.index));
          const resolved = match === null ? null : this.resolveEntity(match[0], match[1]);
          if (resolved === null) {
            this.fail('undefined entity', start);
          }
          this.index += match[0].length;
          appendText(resolved);
          continue;
        }
        appendText(this.peek());
        this.index += 1;
        continue;
      }
      if (this.startsWith('<![CDATA[')) {
        const end = this.text.indexOf(']]>', this.index + 9);
        if (end === -1) {
          this.fail('unclosed CDATA section');
        }
        appendText(this.text.slice(this.index + 9, end));
        this.index = end + 3;
        continue;
      }
      if (this.startsWith('</')) {
        const nameStart = this.index + 2;
        this.index = nameStart;
        const name = this.parseName();
        this.skipWhitespace();
        if (this.peek() !== '>') {
          this.fail('not well-formed (invalid token)');
        }
        this.index += 1;
        if (name !== tag) {
          this.fail('mismatched tag', nameStart);
        }
        return element;
      }
      if (this.skipMarkupDeclaration()) {
        continue;
      }
      if (this.index + 1 >= this.text.length) {
        this.fail('unclosed token');
      }
      if (!NAME_START.test(this.peek(1))) {
        this.fail('not well-formed (invalid token)', this.index + 1);
      }
      element.children.push(this.parseElement());
    }
  }

  /** Only whitespace, comments and processing instructions may follow. */
  parseEpilog() {
    for (;;) {
      this.skipWhitespace();
      if (this.done) {
        return;
      }
      if (this.startsWith('<!--') || this.startsWith('<?')) {
        this.skipMarkupDeclaration();
        continue;
      }
      this.fail('junk after document element');
    }
  }
}

/** ElementTree.fromstring(): parse a document and return its root element. */
function fromString(text) {
  const parser = new Parser(text);
  parser.parseProlog();
  const root = parser.parseElement();
  parser.parseEpilog();
  return root;
}

module.exports = { fromString, Element };
