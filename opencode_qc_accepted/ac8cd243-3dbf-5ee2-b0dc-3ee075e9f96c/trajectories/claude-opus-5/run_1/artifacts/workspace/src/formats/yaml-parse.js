/**
 * A YAML reader.
 *
 * The parser covers the YAML that the writer of this package and other
 * configuration tools produce: block mappings and sequences, flow collections,
 * plain and quoted scalars, block scalars, anchors, aliases and tags. Failures
 * carry the mark libyaml would report so that the entry point can phrase them
 * the way serde_yaml does.
 */

/** A document nested too deeply for the reader of serde_yaml to walk. */
class YamlRecursionError extends Error {
  constructor(mark) {
    super('recursion limit exceeded');
    this.name = 'YamlRecursionError';
    this.mark = mark;
  }
}

const RECURSION_LIMIT = 128;
const PARSE_DEPTH_LIMIT = 3000;

class YamlSyntaxError extends Error {
  constructor(problem, mark, context, contextMark) {
    super(problem);
    this.name = 'YamlSyntaxError';
    this.problem = problem;
    this.mark = mark;
    this.context = context;
    this.contextMark = contextMark;
  }
}

class Parser {
  constructor(text) {
    this.text = text;
    this.at = 0;
    this.anchors = new Map();
    this.depth = 0;
    this.limitMark = undefined;
  }

  /**
   * Keep track of how deeply collections nest.
   *
   * serde_yaml stops at 128 levels; the mark of the level that goes past it is
   * kept, and a document far deeper than that is given up on right away so that
   * the reader does not run out of stack.
   */
  enter(mark) {
    this.depth += 1;
    if (this.depth === RECURSION_LIMIT + 1) {
      this.limitMark = mark;
    }
    if (this.depth > PARSE_DEPTH_LIMIT) {
      throw new YamlRecursionError(this.limitMark ?? mark);
    }
  }

  leave() {
    this.depth -= 1;
  }

  mark(index = this.at) {
    const safe = Math.min(index, this.text.length);
    const lineStart = this.text.lastIndexOf('\n', Math.max(safe - 1, 0)) + 1;
    const start = safe === 0 ? 0 : lineStart;
    let line = 0;
    for (const char of this.text.slice(0, start)) {
      if (char === '\n') {
        line += 1;
      }
    }
    const column = [...this.text.slice(start, safe)].length;
    return { line, column };
  }

  fail(problem, index = this.at, context, contextIndex) {
    throw new YamlSyntaxError(
      problem,
      this.mark(index),
      context,
      contextIndex === undefined ? undefined : this.mark(contextIndex),
    );
  }

  peek(offset = 0) {
    return this.text[this.at + offset];
  }

  done() {
    return this.at >= this.text.length;
  }

  column() {
    const lineStart = this.text.lastIndexOf('\n', Math.max(this.at - 1, 0));
    return this.at - (this.at === 0 ? 0 : lineStart + 1);
  }

  skipSpaces() {
    while (this.peek() === ' ' || this.peek() === '\t') {
      this.at += 1;
    }
  }

  rejectIndentationTab() {
    let cursor = this.at;
    while (this.text[cursor] === ' ') {
      cursor += 1;
    }
    if (this.text[cursor] === '\t' && this.column() === 0) {
      this.fail(
        'found character that cannot start any token',
        cursor,
        'while scanning for the next token',
        cursor,
      );
    }
  }

  atLineEnd() {
    return this.done() || this.peek() === '\n' || this.peek() === '\r';
  }

  skipLineEnd() {
    if (this.peek() === '\r') {
      this.at += 1;
    }
    if (this.peek() === '\n') {
      this.at += 1;
    }
  }

  skipComment() {
    if (this.peek() === '#') {
      while (!this.atLineEnd()) {
        this.at += 1;
      }
    }
  }

  /** Move to the next line that holds content. */
  skipToContent() {
    for (;;) {
      this.rejectIndentationTab();
      this.skipSpaces();
      this.skipComment();
      if (this.atLineEnd() && !this.done()) {
        this.skipLineEnd();
        continue;
      }
      return;
    }
  }

  atDocumentMarker() {
    if (this.column() !== 0) {
      return undefined;
    }
    if (this.text.startsWith('---', this.at) && isBlankAt(this.text, this.at + 3)) {
      return 'start';
    }
    if (this.text.startsWith('...', this.at) && isBlankAt(this.text, this.at + 3)) {
      return 'end';
    }
    return undefined;
  }

  /** Read the first document of the stream, and whether another one follows. */
  parseStream() {
    const documents = [];
    this.skipToContent();
    while (!this.done() && documents.length < 2) {
      while (this.column() === 0 && this.peek() === '%') {
        while (!this.atLineEnd()) {
          this.at += 1;
        }
        this.skipToContent();
      }
      const marker = this.atDocumentMarker();
      if (marker === 'start') {
        this.at += 3;
        this.skipToContent();
        if (this.done() || this.atDocumentMarker() !== undefined) {
          documents.push(null);
          continue;
        }
      } else if (marker === 'end') {
        this.at += 3;
        this.skipToContent();
        continue;
      }
      if (this.done()) {
        break;
      }
      if (documents.length === 1) {
        // One document is enough to know that there is more than one.
        documents.push(null);
        break;
      }
      documents.push(this.parseBlockNode(-1));
      this.skipToContent();
      if (!this.done()) {
        documents.push(null);
        break;
      }
    }
    return documents;
  }

  properties() {
    let anchor;
    let tag;
    for (;;) {
      if (this.peek() === '&') {
        const start = this.at + 1;
        this.at += 1;
        while (!this.done() && /[^\s,[\]{}]/.test(this.peek())) {
          this.at += 1;
        }
        anchor = this.text.slice(start, this.at);
        this.skipSpaces();
        continue;
      }
      if (this.peek() === '!') {
        const start = this.at;
        this.at += 1;
        while (!this.done() && /[^\s,[\]{}]/.test(this.peek())) {
          this.at += 1;
        }
        tag = this.text.slice(start, this.at);
        this.skipSpaces();
        continue;
      }
      return { anchor, tag };
    }
  }

  withAnchor(anchor, node) {
    if (anchor !== undefined) {
      this.anchors.set(anchor, node);
    }
    return node;
  }

  parseAlias() {
    const start = this.at;
    this.at += 1;
    const nameStart = this.at;
    while (!this.done() && /[^\s,[\]{}]/.test(this.peek())) {
      this.at += 1;
    }
    const name = this.text.slice(nameStart, this.at);
    const node = this.anchors.get(name);
    if (node === undefined) {
      throw new YamlSyntaxError('unknown anchor', this.mark(start + 1), undefined, undefined);
    }
    return node;
  }

  parseBlockNode(blockIndent, allowMapping = true) {
    this.skipToContent();
    const indent = this.column();
    if (this.peek() === '*') {
      return this.parseAlias();
    }
    const { anchor, tag } = this.properties();
    if (this.atLineEnd() && !this.done()) {
      // The properties stood alone on their line; the node follows.
      const save = this.at;
      this.skipToContent();
      if (this.done()) {
        return this.withAnchor(anchor, scalar('', 'plain', tag, this.mark(save)));
      }
      if (this.atDocumentMarker() !== undefined) {
        return this.withAnchor(anchor, scalar('', 'plain', tag, this.mark(save)));
      }
      return this.withAnchor(anchor, this.parseBlockNode(blockIndent));
    }
    if (this.peek() === '-' && isBlankAt(this.text, this.at + 1)) {
      return this.withAnchor(anchor, this.parseBlockSequence(this.column(), tag));
    }
    if (this.peek() === '[' || this.peek() === '{') {
      const node = this.parseFlowNode();
      this.withAnchor(anchor, node);
      return node;
    }
    if (this.peek() === '|' || this.peek() === '>') {
      return this.withAnchor(anchor, this.parseBlockScalar(blockIndent, tag));
    }
    // Either a block mapping or a scalar.
    const startLine = this.mark().line;
    const scalarNode = this.parseFlowScalar(blockIndent, true);
    this.skipSpaces();
    if (this.peek() === ':' && isBlankAt(this.text, this.at + 1)) {
      const sameLine = this.mark().line === startLine;
      if (!allowMapping || !sameLine) {
        this.fail('mapping values are not allowed in this context', this.at);
      }
      return this.withAnchor(anchor, this.parseBlockMapping(indent, scalarNode, tag));
    }
    scalarNode.tag = scalarNode.tag ?? tag;
    return this.withAnchor(anchor, scalarNode);
  }

  parseBlockSequence(indent, tag) {
    const mark = this.mark();
    this.enter(mark);
    const items = [];
    for (;;) {
      this.skipToContent();
      if (this.done() || this.atDocumentMarker() !== undefined) {
        break;
      }
      if (this.column() !== indent || this.peek() !== '-' || !isBlankAt(this.text, this.at + 1)) {
        break;
      }
      this.at += 1;
      this.skipSpaces();
      if (this.atLineEnd()) {
        const save = this.at;
        this.skipToContent();
        if (this.done() || this.column() <= indent || this.atDocumentMarker() !== undefined) {
          items.push(scalar('', 'plain', undefined, this.mark(save)));
          continue;
        }
        items.push(this.parseBlockNode(indent + 1));
        continue;
      }
      items.push(this.parseBlockNode(indent));
    }
    this.leave();
    return { type: 'sequence', items, tag, mark };
  }

  parseBlockMapping(indent, firstKey, tag) {
    const mark = firstKey.mark;
    this.enter(mark);
    const entries = [];
    let key = firstKey;
    for (;;) {
      this.skipSpaces();
      if (this.peek() !== ':') {
        this.fail('did not find expected key', this.at);
      }
      this.at += 1;
      this.skipSpaces();
      if (this.atLineEnd()) {
        const save = this.at;
        this.skipToContent();
        if (this.done() || this.atDocumentMarker() !== undefined) {
          entries.push([key, scalar('', 'plain', undefined, this.mark(save))]);
          break;
        }
        const valueIndent = this.column();
        if (valueIndent > indent) {
          entries.push([key, this.parseBlockNode(valueIndent - 1)]);
        } else if (
          valueIndent === indent &&
          this.peek() === '-' &&
          isBlankAt(this.text, this.at + 1)
        ) {
          // A sequence under a mapping key may share its indentation.
          entries.push([key, this.parseBlockSequence(indent, undefined)]);
        } else {
          entries.push([key, scalar('', 'plain', undefined, this.mark(save))]);
        }
      } else {
        entries.push([key, this.parseBlockNode(indent, false)]);
      }
      this.skipToContent();
      if (this.done() || this.atDocumentMarker() !== undefined) {
        break;
      }
      if (this.column() !== indent) {
        break;
      }
      if (this.peek() === '*') {
        key = this.parseAlias();
      } else {
        this.properties();
        if (this.peek() === '?' && isBlankAt(this.text, this.at + 1)) {
          this.at += 1;
          this.skipSpaces();
        }
        key = this.parseFlowScalar(indent, true);
      }
    }
    this.leave();
    return { type: 'mapping', entries, tag, mark };
  }

  parseBlockScalar(minIndent, tag) {
    const mark = this.mark();
    const folded = this.peek() === '>';
    this.at += 1;
    let chomping = 'clip';
    let explicitIndent;
    for (;;) {
      const char = this.peek();
      if (char === '-') {
        chomping = 'strip';
        this.at += 1;
      } else if (char === '+') {
        chomping = 'keep';
        this.at += 1;
      } else if (char !== undefined && /[1-9]/.test(char)) {
        explicitIndent = Number(char);
        this.at += 1;
      } else {
        break;
      }
    }
    this.skipSpaces();
    this.skipComment();
    this.skipLineEnd();

    const lines = [];
    let blockIndent = explicitIndent === undefined ? undefined : minIndent + explicitIndent;
    for (;;) {
      if (this.done()) {
        break;
      }
      const lineStart = this.at;
      let cursor = this.at;
      while (this.text[cursor] === ' ') {
        cursor += 1;
      }
      const lineIndent = cursor - lineStart;
      const isEmpty = this.text[cursor] === '\n' || this.text[cursor] === '\r' || cursor >= this.text.length;
      if (!isEmpty) {
        if (blockIndent === undefined) {
          blockIndent = lineIndent;
        }
        if (lineIndent < blockIndent) {
          break;
        }
      }
      let end = cursor;
      while (end < this.text.length && this.text[end] !== '\n') {
        end += 1;
      }
      const content = isEmpty ? '' : this.text.slice(lineStart + (blockIndent ?? 0), end);
      lines.push(content.replace(/\r$/, ''));
      this.at = end;
      this.skipLineEnd();
      if (this.done()) {
        break;
      }
    }

    let value = '';
    if (folded) {
      let previousWasContent = false;
      for (const line of lines) {
        if (line === '') {
          value += '\n';
          previousWasContent = false;
          continue;
        }
        if (previousWasContent) {
          value += line.startsWith(' ') ? `\n${line}` : ` ${line}`;
        } else {
          value += line;
        }
        previousWasContent = true;
      }
      if (previousWasContent) {
        value += '\n';
      }
    } else {
      value = lines.map((line) => `${line}\n`).join('');
    }
    value = value.replace(/\n+$/, (breaks) => (chomping === 'keep' ? breaks : '\n'));
    if (chomping === 'strip') {
      value = value.replace(/\n+$/, '');
    }
    return scalar(value, folded ? 'folded' : 'literal', tag, mark);
  }

  parseFlowNode() {
    this.skipToContent();
    if (this.peek() === '*') {
      return this.parseAlias();
    }
    const { anchor, tag } = this.properties();
    if (this.peek() === '[') {
      const mark = this.mark();
      this.enter(mark);
      this.at += 1;
      const items = [];
      for (;;) {
        this.skipToContent();
        if (this.done()) {
          break;
        }
        if (this.peek() === ']') {
          this.at += 1;
          break;
        }
        items.push(this.parseFlowNode());
        this.skipToContent();
        if (this.peek() === ',') {
          this.at += 1;
          continue;
        }
        if (this.peek() === ']') {
          this.at += 1;
          break;
        }
        if (this.done()) {
          break;
        }
        this.fail("did not find expected ',' or ']'", this.at);
      }
      this.leave();
      return this.withAnchor(anchor, { type: 'sequence', items, tag, mark });
    }
    if (this.peek() === '{') {
      const mark = this.mark();
      this.enter(mark);
      this.at += 1;
      const entries = [];
      for (;;) {
        this.skipToContent();
        if (this.done()) {
          break;
        }
        if (this.peek() === '}') {
          this.at += 1;
          break;
        }
        if (this.peek() === '?') {
          this.at += 1;
          this.skipSpaces();
        }
        const key = this.parseFlowNode();
        this.skipToContent();
        let value = scalar('', 'plain', undefined, this.mark());
        if (this.peek() === ':') {
          this.at += 1;
          this.skipToContent();
          if (this.peek() !== ',' && this.peek() !== '}') {
            value = this.parseFlowNode();
          }
        }
        entries.push([key, value]);
        this.skipToContent();
        if (this.peek() === ',') {
          this.at += 1;
          continue;
        }
        if (this.peek() === '}') {
          this.at += 1;
          break;
        }
        if (this.done()) {
          break;
        }
        this.fail("did not find expected ',' or '}'", this.at);
      }
      this.leave();
      return this.withAnchor(anchor, { type: 'mapping', entries, tag, mark });
    }
    const node = this.parseFlowScalar(this.column(), false);
    node.tag = node.tag ?? tag;
    return this.withAnchor(anchor, node);
  }

  parseFlowScalar(indent, blockContext) {
    const mark = this.mark();
    const start = this.at;
    if (this.peek() === "'") {
      return scalar(this.readSingleQuoted(start), 'single', undefined, mark);
    }
    if (this.peek() === '"') {
      return scalar(this.readDoubleQuoted(start), 'double', undefined, mark);
    }
    return scalar(this.readPlain(indent, blockContext), 'plain', undefined, mark);
  }

  readSingleQuoted(start) {
    this.at += 1;
    let value = '';
    for (;;) {
      if (this.done()) {
        this.fail(
          'found unexpected end of stream',
          this.at,
          'while scanning a quoted scalar',
          start,
        );
      }
      const char = this.peek();
      if (char === "'") {
        if (this.peek(1) === "'") {
          value += "'";
          this.at += 2;
          continue;
        }
        this.at += 1;
        return value;
      }
      if (char === '\n' || char === '\r') {
        value += this.readQuotedLineBreak();
        continue;
      }
      value += char;
      this.at += char.length;
    }
  }

  readDoubleQuoted(start) {
    this.at += 1;
    let value = '';
    for (;;) {
      if (this.done()) {
        this.fail(
          'found unexpected end of stream',
          this.at,
          'while scanning a quoted scalar',
          start,
        );
      }
      const char = this.peek();
      if (char === '"') {
        this.at += 1;
        return value;
      }
      if (char === '\\') {
        value += this.readEscape();
        continue;
      }
      if (char === '\n' || char === '\r') {
        value += this.readQuotedLineBreak();
        continue;
      }
      value += char;
      this.at += char.length;
    }
  }

  readQuotedLineBreak() {
    this.skipLineEnd();
    let breaks = '';
    for (;;) {
      this.skipSpaces();
      if (this.peek() === '\n' || this.peek() === '\r') {
        breaks += '\n';
        this.skipLineEnd();
        continue;
      }
      return breaks === '' ? ' ' : breaks;
    }
  }

  readEscape() {
    this.at += 1;
    const char = this.peek();
    const simple = {
      '0': '\0',
      a: '\u0007',
      b: '\b',
      t: '\t',
      '\t': '\t',
      n: '\n',
      v: '\u000b',
      f: '\f',
      r: '\r',
      e: '\u001b',
      ' ': ' ',
      '"': '"',
      '/': '/',
      '\\': '\\',
      N: '\u0085',
      _: '\u00a0',
      L: '\u2028',
      P: '\u2029',
    };
    if (simple[char] !== undefined) {
      this.at += 1;
      return simple[char];
    }
    if (char === 'x' || char === 'u' || char === 'U') {
      const width = char === 'x' ? 2 : char === 'u' ? 4 : 8;
      this.at += 1;
      const digits = this.text.slice(this.at, this.at + width);
      if (!new RegExp(`^[0-9A-Fa-f]{${width}}$`).test(digits)) {
        this.fail(
          'did not find expected hexdecimal number',
          this.at,
          'while parsing a quoted scalar',
          this.at,
        );
      }
      this.at += width;
      return String.fromCodePoint(Number.parseInt(digits, 16));
    }
    if (char === '\n' || char === '\r') {
      this.skipLineEnd();
      this.skipSpaces();
      return '';
    }
    this.fail('found unknown escape character', this.at, 'while parsing a quoted scalar', this.at);
    return '';
  }

  readPlain(indent, blockContext) {
    let value = '';
    let pendingBreaks = 0;
    for (;;) {
      const lineStart = this.at;
      let text = '';
      while (!this.atLineEnd()) {
        const char = this.peek();
        if (char === '#' && (this.at === lineStart || /[ \t]/.test(this.text[this.at - 1]))) {
          break;
        }
        if (char === ':' && isBlankAt(this.text, this.at + 1)) {
          break;
        }
        if (!blockContext && ',[]{}'.includes(char)) {
          break;
        }
        text += char;
        this.at += char.length;
      }
      text = text.replace(/[ \t]+$/, '');
      let commented = false;
      if (pendingBreaks > 0 && text !== '') {
        value += pendingBreaks === 1 ? ' ' : '\n'.repeat(pendingBreaks - 1);
      }
      value += text;
      if (text !== '') {
        pendingBreaks = 0;
      }
      this.skipSpaces();
      if (this.peek() === '#') {
        commented = true;
        this.skipComment();
      }
      if (!blockContext || this.done() || commented) {
        return value;
      }
      if (this.peek() === ':' && isBlankAt(this.text, this.at + 1)) {
        return value;
      }
      if (!this.atLineEnd()) {
        return value;
      }
      // A plain scalar may continue on the following, more indented lines.
      const save = this.at;
      let cursor = this.at;
      let breaks = 0;
      for (;;) {
        if (cursor >= this.text.length) {
          this.at = save;
          return value;
        }
        if (this.text[cursor] === '\r') {
          if (this.text[cursor + 1] !== '\n') {
            breaks += 1;
          }
          cursor += 1;
          continue;
        }
        if (this.text[cursor] === '\n') {
          breaks += 1;
          cursor += 1;
          continue;
        }
        let spaces = 0;
        while (this.text[cursor + spaces] === ' ') {
          spaces += 1;
        }
        const next = this.text[cursor + spaces];
        if (next === '\n' || next === '\r') {
          cursor += spaces;
          continue;
        }
        if (next === '#' || spaces <= indent || next === undefined) {
          this.at = save;
          return value;
        }
        if (this.text.startsWith('---', cursor + spaces) || this.text.startsWith('...', cursor + spaces)) {
          this.at = save;
          return value;
        }
        this.at = cursor + spaces;
        pendingBreaks = breaks;
        break;
      }
    }
  }
}

function isBlankAt(text, index) {
  const char = text[index];
  return char === undefined || char === ' ' || char === '\t' || char === '\n' || char === '\r';
}

function scalar(value, style, tag, mark) {
  return { type: 'scalar', value, style, tag, mark };
}

/** Read every document of a YAML stream into nodes. */
export function parseYamlStream(text) {
  return new Parser(text).parseStream();
}

export { YamlRecursionError, YamlSyntaxError };
