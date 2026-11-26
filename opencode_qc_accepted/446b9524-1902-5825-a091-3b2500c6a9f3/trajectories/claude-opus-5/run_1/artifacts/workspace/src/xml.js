'use strict';

/**
 * Just enough of xml.etree.ElementTree to read a Burp export: a tree of
 * elements with text, and expat's errors with their reason, line and column.
 */

const { PyError } = require('./pyerror');

const WHITESPACE = ' \t\r\n';
const TOKEN_TERMINATORS = '>),|[% \t\r\n';

const ENTITIES = { lt: '<', gt: '>', amp: '&', apos: "'", quot: '"' };

const NAME_START = /[A-Za-z_:\u00C0-\u02FF\u0370-\u037D\u037F-\u1FFF\u200C-\u200D\u2070-\u218F\u2C00-\u2FEF\u3001-\uD7FF\uF900-\uFDCF\uFDF0-\uFFFD]/;
const NAME_CHAR = /[A-Za-z0-9_:.\-\u00B7\u00C0-\u02FF\u0300-\u036F\u0370-\u037D\u037F-\u1FFF\u200C-\u200D\u203F-\u2040\u2070-\u218F\u2C00-\u2FEF\u3001-\uD7FF\uF900-\uFDCF\uFDF0-\uFFFD]/;

class Element {
  constructor(tag, attrib) {
    this.tag = tag;
    this.attrib = attrib;
    this.text = null;
    this.tail = null;
    this.children = [];
  }

  /** Element.find(), limited to a plain child tag name. */
  find(tag) {
    for (const child of this.children) {
      if (child.tag === tag) return child;
    }
    return null;
  }

  [Symbol.iterator]() {
    return this.children[Symbol.iterator]();
  }
}

class Parser {
  constructor(text) {
    this.text = text;
    this.pos = 0;
    this.root = null;
    this.stack = [];
  }

  error(reason, pos) {
    const before = this.text.slice(0, pos);
    const newline = before.lastIndexOf('\n');
    const line = before.split('\n').length;
    const column = pos - newline - 1;
    const err = new PyError(
      'xml.etree.ElementTree.ParseError',
      `${reason}: line ${line}, column ${column}`
    );
    err.position = [line, column];
    return err;
  }

  parse() {
    const text = this.text;
    while (this.pos < text.length) {
      if (text[this.pos] === '<') this.markup();
      else this.characters();
    }
    if (this.stack.length) throw this.error('no element found', text.length);
    if (this.root === null) throw this.error('no element found', text.length);
    return this.root;
  }

  characters() {
    const start = this.pos;
    let index = this.text.indexOf('<', start);
    if (index < 0) index = this.text.length;
    if (!this.stack.length) {
      this.outsideElement();
      return;
    }
    const data = this.text.slice(start, index);
    this.pos = index;
    this.addText(this.replaceEntities(data, start));
  }

  /**
   * expat's prolog tokenizer: outside the root element only whitespace and
   * markup are allowed, and how it complains depends on the token it scanned.
   */
  outsideElement() {
    const text = this.text;
    let pos = this.pos;
    while (pos < text.length && WHITESPACE.includes(text[pos])) pos += 1;
    this.pos = pos;
    if (pos >= text.length || text[pos] === '<') return;

    const start = pos;
    const reason =
      this.root === null ? 'syntax error' : 'junk after document element';
    const char = text[pos];

    if (char === '"' || char === "'") {
      if (text.indexOf(char, pos + 1) < 0) throw this.error('unclosed token', start);
      throw this.error(reason, start);
    }
    if (char === '%') throw this.error('illegal parameter entity reference', start);
    if ('>),|[]()#'.includes(char)) throw this.error(reason, start);
    if (NAME_CHAR.test(char)) {
      pos += 1;
      while (pos < text.length && NAME_CHAR.test(text[pos])) pos += 1;
      if (pos >= text.length || TOKEN_TERMINATORS.includes(text[pos])) {
        throw this.error(reason, start);
      }
      throw this.error('not well-formed (invalid token)', pos);
    }
    throw this.error('not well-formed (invalid token)', start);
  }

  replaceEntities(data, start) {
    let out = '';
    let index = 0;
    for (;;) {
      const amp = data.indexOf('&', index);
      if (amp < 0) {
        out += data.slice(index);
        return out;
      }
      out += data.slice(index, amp);
      const semi = data.indexOf(';', amp);
      const name = semi < 0 ? '' : data.slice(amp + 1, semi);
      if (semi < 0 || name === '' || /[<&\s]/.test(name)) {
        const invalid = data.slice(amp + 1).search(/[^A-Za-z0-9#x]/);
        throw this.error(
          'not well-formed (invalid token)',
          start + amp + 1 + (invalid < 0 ? data.length - amp - 1 : invalid)
        );
      }
      if (name.startsWith('#')) {
        const value = name.startsWith('#x')
          ? parseInt(name.slice(2), 16)
          : parseInt(name.slice(1), 10);
        if (Number.isNaN(value) || !/^#(\d+|x[0-9A-Fa-f]+)$/.test(name)) {
          const bad = name.startsWith('#x') ? amp + 3 : amp + 2;
          throw this.error('not well-formed (invalid token)', start + bad);
        }
        out += String.fromCodePoint(value);
      } else if (ENTITIES[name] !== undefined) {
        out += ENTITIES[name];
      } else {
        throw this.error('undefined entity', start + amp);
      }
      index = semi + 1;
    }
  }

  addText(data) {
    if (!data) return;
    const parent = this.stack[this.stack.length - 1];
    if (parent.children.length) {
      const last = parent.children[parent.children.length - 1];
      last.tail = (last.tail || '') + data;
    } else {
      parent.text = (parent.text || '') + data;
    }
  }

  markup() {
    const text = this.text;
    const start = this.pos;
    if (text.startsWith('<!--', start)) {
      const end = text.indexOf('-->', start + 4);
      if (end < 0) throw this.error('unclosed token', start);
      this.pos = end + 3;
      return;
    }
    if (text.startsWith('<![CDATA[', start)) {
      const end = text.indexOf(']]>', start + 9);
      if (end < 0) throw this.error('unclosed CDATA section', text.length);
      if (!this.stack.length) throw this.error('syntax error', start);
      this.addText(text.slice(start + 9, end));
      this.pos = end + 3;
      return;
    }
    if (text.startsWith('<?', start)) {
      const end = text.indexOf('?>', start + 2);
      if (end < 0) throw this.error('unclosed token', start);
      this.pos = end + 2;
      return;
    }
    if (text.startsWith('<!', start)) {
      const end = text.indexOf('>', start + 2);
      if (end < 0) throw this.error('unclosed token', start);
      this.pos = end + 1;
      return;
    }
    if (text.startsWith('</', start)) {
      this.endTag(start);
      return;
    }
    this.startTag(start);
  }

  readName(pos) {
    if (pos >= this.text.length || !NAME_START.test(this.text[pos])) {
      if (pos >= this.text.length) throw this.error('unclosed token', this.pos);
      throw this.error('not well-formed (invalid token)', pos);
    }
    let end = pos + 1;
    while (end < this.text.length && NAME_CHAR.test(this.text[end])) end += 1;
    return [this.text.slice(pos, end), end];
  }

  startTag(start) {
    const text = this.text;
    if (this.root !== null && !this.stack.length) {
      throw this.error('junk after document element', start);
    }
    const [name, afterName] = this.readName(start + 1);
    let pos = afterName;
    const attrib = new Map();
    for (;;) {
      const spaceStart = pos;
      while (pos < text.length && /\s/.test(text[pos])) pos += 1;
      if (pos >= text.length) throw this.error('unclosed token', start);
      if (text[pos] === '>') {
        pos += 1;
        break;
      }
      if (text.startsWith('/>', pos)) {
        pos += 2;
        this.openElement(name, attrib, start, true);
        this.pos = pos;
        return;
      }
      if (pos === spaceStart) throw this.error('not well-formed (invalid token)', pos);
      const [attrName, afterAttr] = this.readName(pos);
      pos = afterAttr;
      while (pos < text.length && /\s/.test(text[pos])) pos += 1;
      if (text[pos] !== '=') throw this.error('not well-formed (invalid token)', pos);
      pos += 1;
      while (pos < text.length && /\s/.test(text[pos])) pos += 1;
      const quote = text[pos];
      if (quote !== '"' && quote !== "'") {
        throw this.error('not well-formed (invalid token)', pos);
      }
      const end = text.indexOf(quote, pos + 1);
      if (end < 0) throw this.error('unclosed token', start);
      const value = this.replaceEntities(text.slice(pos + 1, end), pos + 1);
      if (attrib.has(attrName)) throw this.error('duplicate attribute', afterAttr - attrName.length);
      attrib.set(attrName, value);
      pos = end + 1;
    }
    this.openElement(name, attrib, start, false);
    this.pos = pos;
  }

  openElement(name, attrib, start, selfClosing) {
    if (name.includes(':') && !name.startsWith('xml:')) {
      throw this.error('unbound prefix', start);
    }
    const element = new Element(name, attrib);
    if (this.stack.length) {
      this.stack[this.stack.length - 1].children.push(element);
    } else if (this.root === null) {
      this.root = element;
    } else {
      throw this.error('junk after document element', start);
    }
    if (!selfClosing) this.stack.push(element);
  }

  endTag(start) {
    const [name, afterName] = this.readName(start + 2);
    let pos = afterName;
    while (pos < this.text.length && /\s/.test(this.text[pos])) pos += 1;
    if (pos >= this.text.length) throw this.error('unclosed token', start);
    if (this.text[pos] !== '>') throw this.error('not well-formed (invalid token)', pos);
    const open = this.stack[this.stack.length - 1];
    if (!open || open.tag !== name) {
      throw this.error('mismatched tag', start + 2);
    }
    this.stack.pop();
    this.pos = pos + 1;
  }
}

/** xml.etree.ElementTree.fromstring() */
function fromstring(text) {
  return new Parser(text).parse();
}

module.exports = { fromstring };
