'use strict';
/*
 * xml.etree.ElementTree.fromstring for the Burp export, reporting the
 * parse errors expat reports: the same reason and the same line/column.
 */

const { PyError } = require('./pycompat');

class ParseError extends PyError {
  constructor(message, lineno, offset) {
    // CPython prints the fully qualified name in the traceback.
    super('xml.etree.ElementTree.ParseError', message + ': line ' + lineno +
      ', column ' + offset);
  }
}

class Element {
  constructor(tag, attrib) {
    this.tag = tag;
    this.attrib = attrib;
    this.text = null;
    this.tail = null;
    this.children = [];
  }

  find(tag) {
    for (const child of this.children) {
      if (child.tag === tag) return child;
    }
    return null;
  }
}

function isNameStart(ch) {
  if (/[A-Za-z_:]/.test(ch)) return true;
  if (ch.codePointAt(0) <= 0x7f) return false;
  return /[\p{L}\p{Nl}_]/u.test(ch);
}

function isNameChar(ch) {
  if (/[.\-0-9\u00b7]/.test(ch)) return true;
  return isNameStart(ch) || (ch.codePointAt(0) > 0x7f &&
    /[\p{L}\p{Nl}\p{Nd}\p{Mn}\p{Mc}\p{Pc}]/u.test(ch));
}

function isSpace(ch) {
  return ch === ' ' || ch === '\n' || ch === '\t' || ch === '\r';
}

/** The characters XML allows, as expat's checkCharRefNumber() defines them. */
function isValidXmlChar(cp) {
  if (cp === 0x09 || cp === 0x0a || cp === 0x0d) return true;
  if (cp >= 0x20 && cp <= 0xd7ff) return true;
  if (cp >= 0xe000 && cp <= 0xfffd) return true;
  if (cp >= 0x10000 && cp <= 0x10ffff) return true;
  return false;
}

/** Character data, comments, CDATA and attributes reject every other code
 * point; expat reports the offending position directly. */
function checkXmlChars(chars, from, to, parser) {
  for (let i = from; i < to; i++) {
    if (!isValidXmlChar(chars[i].codePointAt(0))) {
      parser.fail('not well-formed (invalid token)', i);
    }
  }
}

class Parser {
  // The document is handled as an array of code points, because Python
  // counts positions in characters, not UTF-16 units.
  constructor(text) {
    this.chars = Array.from(text.charCodeAt(0) === 0xfeff ? text.slice(1) : text);
    this.pos = 0;
    this.entities = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'" };
    this.prefixes = new Set();
  }

  lineCol(pos) {
    let line = 1;
    let col = 0;
    const limit = Math.min(pos, this.chars.length);
    for (let i = 0; i < limit; i++) {
      if (this.chars[i] === '\n') {
        line++;
        col = 0;
      } else {
        col++;
      }
    }
    return [line, col];
  }

  fail(message, pos) {
    const [line, col] = this.lineCol(pos === undefined ? this.pos : pos);
    throw new ParseError(message, line, col);
  }

  eof() {
    return this.pos >= this.chars.length;
  }

  at(index) {
    return index < this.chars.length ? this.chars[index] : null;
  }

  startsWith(prefix) {
    for (let i = 0; i < prefix.length; i++) {
      if (this.chars[this.pos + i] !== prefix[i]) return false;
    }
    return true;
  }

  /** Find a literal, returning -1 like String.prototype.indexOf. */
  find(needle, from) {
    outer:
    for (let i = from === undefined ? this.pos : from; i <= this.chars.length - needle.length; i++) {
      for (let j = 0; j < needle.length; j++) {
        if (this.chars[i + j] !== needle[j]) continue outer;
      }
      return i;
    }
    return -1;
  }

  skipSpace() {
    while (!this.eof() && isSpace(this.chars[this.pos])) this.pos++;
  }

  readName() {
    const start = this.pos;
    if (this.eof() || !isNameStart(this.chars[this.pos])) return null;
    this.pos++;
    while (!this.eof() && isNameChar(this.chars[this.pos])) this.pos++;
    return this.chars.slice(start, this.pos).join('');
  }

  /** The namespace prefix of a name, or null. */
  static prefixOf(name) {
    const index = name.indexOf(':');
    return index === -1 ? null : name.slice(0, index);
  }

  /**
   * The whole document: prolog, root element, epilog.
   */
  parse() {
    const root = this.parseProlog();
    this.parseEpilog();
    return root;
  }

  /** Whitespace, comments, PIs and the DOCTYPE before the root. */
  skipMisc(inProlog, documentStart) {
    for (;;) {
      this.skipSpace();
      if (this.eof()) return null;
      if (this.at(this.pos) !== '<') return this.pos;
      if (this.startsWith('<!--')) {
        this.skipComment();
      } else if (this.startsWith('<?')) {
        this.skipPI(documentStart);
      } else if (inProlog && this.startsWith('<!DOCTYPE')) {
        this.parseDoctype();
      } else {
        return this.pos;
      }
    }
  }

  parseProlog() {
    const pos = this.skipMisc(true, 0);
    if (pos === null) {
      this.fail('no element found', this.chars.length);
    }
    const next = this.at(pos + 1);
    if (this.at(pos) !== '<' || next === '/' || next === '!' || next === '?') {
      this.fail('syntax error', pos);
    }
    return this.parseDocumentElement(pos);
  }

  parseEpilog() {
    const pos = this.skipMisc(false, -1);
    if (pos !== null) {
      const second = this.at(pos + 1);
      if (this.at(pos) === '&' ||
          (this.at(pos) === '<' && second === '/')) {
        // The epilog's tokenizer rejects these tokens outright.
        this.fail('not well-formed (invalid token)', this.at(pos) === '&' ? pos : pos + 1);
      }
      this.fail('junk after document element', pos);
    }
  }

  skipComment() {
    const start = this.pos;
    const end = this.find('-->', this.pos + 4);
    if (end === -1) {
      this.fail('unclosed token', start);
    }
    checkXmlChars(this.chars, start + 4, end, this);
    this.pos = end + 3;
  }

  skipPI(documentStart) {
    const start = this.pos;
    // A processing instruction whose target is exactly "xml" is an XML or
    // text declaration; expat only accepts it as the very first thing in
    // the document and validates its pseudo-attributes.
    if (this.startsWith('<?xml') && (this.at(start + 5) === '?' ||
        isSpace(this.at(start + 5)))) {
      const end = this.find('?>', start + 2);
      if (end === -1) {
        this.fail('unclosed token', start);
      }
      if (start !== documentStart) {
        this.fail('XML or text declaration not at start of entity', start);
      }
      this.parseXmlDeclaration(start, end);
      return;
    }
    const end = this.find('?>', this.pos + 2);
    if (end === -1) {
      this.fail('unclosed token', start);
    }
    this.pos = end + 2;
  }

  /**
   * The pseudo-attributes of an XML declaration, checked in expat's order:
   * version, then encoding, then standalone, each at most once.  Failures
   * are reported where expat's scanner stopped, or at the name of a
   * pseudo-attribute it did not expect.
   */
  parseXmlDeclaration(start, end) {
    const chars = this.chars;
    const fail = (pos) => this.fail('XML declaration not well-formed', pos);
    const STAGE = { version: 0, encoding: 1, standalone: 2 };
    let i = start + 5;
    if (!isSpace(chars[i])) fail(i);
    let stage = -1;
    let sawVersion = false;
    for (;;) {
      while (i < end && isSpace(chars[i])) i++;
      if (i >= end || chars[i] === '?') break;
      // Scan one pseudo-attribute: name = "value".
      const nameStart = i;
      let j = i;
      while (j < end && isNameChar(chars[j])) j++;
      if (j === nameStart) {
        // Without any name expat blames the <?xml token itself.
        fail(start + 5);
      }
      const name = chars.slice(nameStart, j).join('');
      while (j < end && isSpace(chars[j])) j++;
      if (chars[j] !== '=') {
        fail(j);
      }
      j++;
      while (j < end && isSpace(chars[j])) j++;
      const quote = chars[j];
      if (quote !== '"' && quote !== "'") {
        fail(j);
      }
      const closing = this.find(quote, j + 1);
      if (closing === -1 || closing > end) {
        fail(j + 1);
      }
      const text = chars.slice(j + 1, closing).join('');
      if (!Object.prototype.hasOwnProperty.call(STAGE, name) ||
          STAGE[name] <= stage || (name !== 'version' && !sawVersion)) {
        fail(nameStart);
      }
      if (name === 'encoding') {
        // expat validates the encoding name character by character; an
        // empty value fails at the first character position.
        for (let k = 0; k < text.length; k++) {
          const valid = k === 0 ? /[A-Za-z]/.test(text[k])
            : /[A-Za-z0-9._-]/.test(text[k]);
          if (!valid) {
            fail(j + 1 + k);
          }
        }
        if (text === '') {
          fail(j + 1);
        }
      } else if (name === 'standalone') {
        if (text !== 'yes' && text !== 'no') {
          fail(j + 1);
        }
      }
      stage = STAGE[name];
      sawVersion = name === 'version' || sawVersion;
      i = closing + 1;
    }
    if (!sawVersion) {
      fail(start + 5);
    }
    if (chars[i] !== '?' || chars[i + 1] !== '>') {
      fail(i);
    }
    this.pos = end + 2;
  }

  startsWithAt(i, prefix) {
    for (let k = 0; k < prefix.length; k++) {
      if (this.at(i + k) !== prefix[k]) return false;
    }
    return true;
  }

  parseDoctype() {
    const start = this.pos;
    this.pos += 9;
    while (!this.eof() && this.at(this.pos) !== '>' && this.at(this.pos) !== '[') {
      this.pos++;
    }
    if (this.eof()) {
      this.fail('unclosed token', start);
    }
    if (this.at(this.pos) === '[') {
      this.pos++;
      while (!this.eof() && this.at(this.pos) !== ']') {
        if (this.startsWith('<!ENTITY')) {
          this.parseEntityDecl();
        } else if (this.at(this.pos) === '<') {
          const nestedStart = this.pos;
          const close = this.find('>', this.pos);
          if (close === -1) {
            this.fail('unclosed token', nestedStart);
          }
          this.pos = close + 1;
        } else {
          this.pos++;
        }
      }
      if (this.eof()) {
        this.fail('unclosed token', start);
      }
      this.pos++;
    }
    while (!this.eof() && this.at(this.pos) !== '>') {
      this.pos++;
    }
    if (this.eof()) {
      this.fail('unclosed token', start);
    }
    this.pos++;
  }

  parseEntityDecl() {
    const start = this.pos;
    const close = this.find('>', this.pos);
    if (close === -1) {
      this.fail('unclosed token', start);
    }
    const body = this.chars.slice(this.pos + 8, close).join('');
    const match = /^\s*([A-Za-z_:][\w.\-:]*)\s*(?:"([^"]*)"|'([^']*)')\s*$/.exec(body);
    if (match) {
      this.entities[match[1]] = match[2] !== undefined ? match[2] : match[3];
    }
    this.pos = close + 1;
  }

  /**
   * The root element and everything inside it, driven by an open element
   * stack exactly like expat's events.
   */
  parseDocumentElement(tagStart) {
    const stack = [];
    let textBuffer = '';
    for (;;) {
      if (this.eof()) {
        this.fail('no element found', this.chars.length);
      }
      const ch = this.at(this.pos);
      if (ch !== '<' && ch !== '&') {
        // Character data up to the next markup or entity reference.
        let next = this.pos;
        while (next < this.chars.length && this.chars[next] !== '<' &&
               this.chars[next] !== '&') next++;
        checkXmlChars(this.chars, this.pos, next, this);
        const chunk = this.chars.slice(this.pos, next).join('');
        const bang = chunk.indexOf(']]>');
        if (bang !== -1) {
          this.fail('not well-formed (invalid token)', this.pos + bang + 2);
        }
        textBuffer += chunk;
        this.pos = next;
        continue;
      }
      if (ch === '&') {
        const decoded = this.decodeEntity(this.chars, this.pos);
        textBuffer += decoded.text;
        this.pos = decoded.next;
        continue;
      }
      const second = this.at(this.pos + 1);
      if (second === '/') {
        this.parseEndTag(stack, textBuffer);
        textBuffer = '';
        if (stack.length === 0) {
          return this.root;
        }
        continue;
      }
      if (this.startsWith('<!--')) {
        this.skipComment();
        continue;
      }
      if (this.startsWith('<![CDATA[')) {
        const end = this.find(']]>', this.pos + 9);
        if (end === -1) {
          this.fail('unclosed CDATA section', this.chars.length);
        }
        checkXmlChars(this.chars, this.pos + 9, end, this);
        textBuffer += this.chars.slice(this.pos + 9, end).join('');
        this.pos = end + 3;
        continue;
      }
      if (this.startsWith('<?')) {
        // Inside an element an XML declaration is never at the start.
        this.skipPI(-1);
        continue;
      }
      if (second === '!') {
        this.fail('not well-formed (invalid token)', this.pos + 1);
      }
      this.parseStartTag(stack, textBuffer);
      textBuffer = '';
      if (stack.length === 0) {
        // A self-closing root element ends the document.
        return this.root;
      }
    }
  }

  /**
   * Parse the start tag at this.pos and push its element, or attach it as a
   * self-closing child. Pending character data is flushed first.
   */
  parseStartTag(stack, textBuffer) {
    if (textBuffer !== '') {
      this.flushText(stack, textBuffer);
    }
    const start = this.pos;
    this.pos++; // consume '<'
    const name = this.readName();
    if (name === null) {
      this.fail('not well-formed (invalid token)', this.pos);
    }
    const prefix = Parser.prefixOf(name);
    if (prefix !== null && !this.prefixes.has(prefix)) {
      this.fail('unbound prefix', start);
    }
    const attrib = {};
    const order = [];
    let selfClosing = false;
    for (;;) {
      this.skipSpace();
      if (this.eof()) {
        this.fail('unclosed token', start);
      }
      const ch = this.at(this.pos);
      if (ch === '>') {
        this.pos++;
        break;
      }
      if (ch === '/') {
        if (this.at(this.pos + 1) === '>') {
          this.pos += 2;
          selfClosing = true;
          break;
        }
        this.fail('not well-formed (invalid token)', this.pos + 1);
      }
      if (ch === '<') {
        this.fail('not well-formed (invalid token)', this.pos);
      }
      const attrName = this.readName();
      if (attrName === null) {
        this.fail('not well-formed (invalid token)', this.pos);
      }
      if (order.indexOf(attrName) !== -1) {
        this.fail('duplicate attribute', this.pos - attrName.length);
      }
      const attrPrefix = Parser.prefixOf(attrName);
      if (attrPrefix !== null && !this.prefixes.has(attrPrefix)) {
        this.fail('unbound prefix', start);
      }
      order.push(attrName);
      this.skipSpace();
      if (this.eof()) {
        this.fail('unclosed token', start);
      }
      if (this.at(this.pos) !== '=') {
        this.fail('not well-formed (invalid token)', this.pos);
      }
      this.pos++;
      this.skipSpace();
      if (this.eof()) {
        this.fail('unclosed token', start);
      }
      const quote = this.at(this.pos);
      if (quote !== '"' && quote !== "'") {
        this.fail('not well-formed (invalid token)', this.pos);
      }
      this.pos++;
      const valueStart = this.pos;
      while (!this.eof() && this.at(this.pos) !== quote) {
        if (this.at(this.pos) === '<') {
          this.fail('not well-formed (invalid token)', this.pos);
        }
        if (!isValidXmlChar(this.at(this.pos).codePointAt(0))) {
          this.fail('not well-formed (invalid token)', this.pos);
        }
        this.pos++;
      }
      if (this.eof()) {
        this.fail('unclosed token', start);
      }
      attrib[attrName] = this.decodeAttrValue(
        this.chars.slice(valueStart, this.pos).join(''), start);
      this.pos++;
    }
    const element = new Element(name, attrib);
    if (selfClosing) {
      if (stack.length === 0) {
        this.root = element;
      } else {
        this.attachChild(stack, element);
      }
      return element;
    }
    if (stack.length === 0) {
      this.root = element;
    } else {
      this.attachChild(stack, element);
    }
    stack.push(element);
    return element;
  }

  attachChild(stack, element) {
    stack[stack.length - 1].children.push(element);
  }

  /** Character data goes to the element's text or the last child's tail. */
  flushText(stack, text) {
    const target = stack[stack.length - 1];
    if (target.children.length === 0) {
      target.text = target.text === null ? text : target.text + text;
    } else {
      const last = target.children[target.children.length - 1];
      last.tail = last.tail === null ? text : last.tail + text;
    }
  }

  parseEndTag(stack, textBuffer) {
    if (textBuffer !== '') {
      this.flushText(stack, textBuffer);
    }
    const tagStart = this.pos;
    this.pos += 2;
    const nameStart = this.pos;
    const name = this.readName();
    if (name === null) {
      this.fail('not well-formed (invalid token)', this.pos);
    }
    if (stack.length === 0 || name !== stack[stack.length - 1].tag) {
      this.fail('mismatched tag', nameStart);
    }
    for (;;) {
      if (this.eof()) {
        this.fail('unclosed token', tagStart);
      }
      const ch = this.at(this.pos);
      if (ch === '>') {
        this.pos++;
        stack.pop();
        return;
      }
      if (isSpace(ch)) {
        this.pos++;
        continue;
      }
      this.fail('not well-formed (invalid token)', this.pos);
    }
  }

  decodeAttrValue(value, tagStart) {
    const chars = Array.from(value);
    let out = '';
    for (let i = 0; i < chars.length; i++) {
      if (chars[i] !== '&') {
        out += chars[i];
        continue;
      }
      const decoded = this.decodeEntity(chars, i, tagStart);
      out += decoded.text;
      i = decoded.next - 1;
    }
    return out;
  }

  /** &name; &#NN; &#xHH; starting at position i of `chars`. */
  decodeEntity(chars, i, tagStart) {
    const amp = i;
    i++;
    if (chars[i] === '#') {
      i++;
      let hex = false;
      if (chars[i] === 'x' || chars[i] === 'X') {
        hex = true;
        i++;
      }
      let digits = '';
      while (i < chars.length && (hex ? /[0-9a-fA-F]/ : /[0-9]/).test(chars[i])) {
        digits += chars[i];
        i++;
      }
      if (digits === '') {
        this.fail('not well-formed (invalid token)', i);
      }
      if (chars[i] !== ';') {
        this.fail('not well-formed (invalid token)', i);
      }
      const value = parseInt(digits, hex ? 16 : 10);
      if (!isValidXmlChar(value)) {
        this.fail('reference to invalid character number', amp);
      }
      return { text: String.fromCodePoint(value), next: i + 1 };
    }
    const nameStart = i;
    if (i >= chars.length || !isNameStart(chars[i])) {
      this.fail('not well-formed (invalid token)', i);
    }
    i++;
    while (i < chars.length && isNameChar(chars[i])) i++;
    const name = chars.slice(nameStart, i).join('');
    if (chars[i] !== ';') {
      this.fail('not well-formed (invalid token)', i);
    }
    if (Object.prototype.hasOwnProperty.call(this.entities, name)) {
      return { text: this.entities[name], next: i + 1 };
    }
    // In character data expat reports the ampersand; inside an attribute
    // value it reports the enclosing tag.
    this.fail('undefined entity', tagStart === undefined ? amp : tagStart);
  }
}

function fromstring(text) {
  const parser = new Parser(text);
  return parser.parse();
}

module.exports = { fromstring, ParseError, Element };
