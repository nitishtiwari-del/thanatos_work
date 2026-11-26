/**
 * A port of libyaml's scanner, as the `unsafe-libyaml` crate transliterates
 * it for `serde_yaml`.
 *
 * The scanner turns input text into the token stream libyaml's parser walks.
 * @module yaml-scanner
 */

/**
 * The error the scanner reports, with the marks libyaml reports.
 */
export class ScannerError extends Error {
  /**
   * Create a scanner error.
   * @param {string | null} context - The context, or null.
   * @param {Mark} contextMark - The mark of the context.
   * @param {string} problem - The problem.
   * @param {Mark} problemMark - The mark of the problem.
   */
  constructor(context, contextMark, problem, problemMark) {
    super(problem);
    this.context = context;
    this.contextMark = contextMark;
    this.problemMark = problemMark;
  }
}

/**
 * A position in the input.
 */
export class Mark {
  /**
   * Create a mark.
   * @param {number} index - The character index.
   * @param {number} line - The zero-based line.
   * @param {number} column - The zero-based column.
   */
  constructor(index, line, column) {
    this.index = index;
    this.line = line;
    this.column = column;
  }
}

/** The token kinds, named as libyaml names them. */
export const TOKEN = {
  STREAM_START: 'STREAM_START',
  STREAM_END: 'STREAM_END',
  VERSION_DIRECTIVE: 'VERSION_DIRECTIVE',
  TAG_DIRECTIVE: 'TAG_DIRECTIVE',
  DOCUMENT_START: 'DOCUMENT_START',
  DOCUMENT_END: 'DOCUMENT_END',
  BLOCK_SEQUENCE_START: 'BLOCK_SEQUENCE_START',
  BLOCK_MAPPING_START: 'BLOCK_MAPPING_START',
  BLOCK_END: 'BLOCK_END',
  FLOW_SEQUENCE_START: 'FLOW_SEQUENCE_START',
  FLOW_SEQUENCE_END: 'FLOW_SEQUENCE_END',
  FLOW_MAPPING_START: 'FLOW_MAPPING_START',
  FLOW_MAPPING_END: 'FLOW_MAPPING_END',
  BLOCK_ENTRY: 'BLOCK_ENTRY',
  FLOW_ENTRY: 'FLOW_ENTRY',
  KEY: 'KEY',
  VALUE: 'VALUE',
  ALIAS: 'ALIAS',
  ANCHOR: 'ANCHOR',
  TAG: 'TAG',
  SCALAR: 'SCALAR',
};

/**
 * The styles a scalar token can have.
 * @enum {string}
 */
export const STYLE = {
  PLAIN: 'PLAIN',
  SINGLE_QUOTED: 'SINGLE_QUOTED',
  DOUBLE_QUOTED: 'DOUBLE_QUOTED',
  LITERAL: 'LITERAL',
  FOLDED: 'FOLDED',
};

/**
 * A simple key the scanner keeps track of.
 * @typedef {Object} SimpleKey
 * @property {boolean} possible
 * @property {boolean} required
 * @property {number} tokenNumber
 * @property {Mark} mark
 */

/**
 * The scanner, a port of libyaml's `yaml_parser_t` scanning half.
 */
export class Scanner {
  /**
   * Create a scanner for the input.
   * @param {string} input - The document text.
   */
  constructor(input) {
    this.input = input;
    this.mark = new Mark(0, 0, 0);
    /** @type {{type: string, startMark: Mark, endMark: Mark, value?: string,
     *          style?: string, handle?: string, suffix?: string,
     *          major?: number, minor?: number, prefix?: string}[]} */
    this.tokens = [];
    this.tokensParsed = 0;
    this.streamStartProduced = false;
    this.streamEndProduced = false;
    this.tokenAvailable = false;
    this.indent = -1;
    /** @type {number[]} */
    this.indents = [];
    this.simpleKeyAllowed = false;
    this.flowLevel = 0;
    /** @type {SimpleKey[]} */
    this.simpleKeys = [];
    this.notSimpleKeys = 0;
  }

  /**
   * Whether a character is a space or a tab.
   * @param {number} c - The character.
   * @returns {boolean} True for a blank.
   */
  static isBlank(c) {
    return c === 0x20 || c === 0x09;
  }

  /**
   * Whether a character is a line break the way libyaml's `IS_BREAK` says.
   * @param {number} c - The character.
   * @returns {boolean} True for a break.
   */
  static isBreak(c) {
    return c === 0x0d || c === 0x0a || c === 0x85 || c === 0x2028 || c === 0x2029;
  }

  /**
   * Whether a character is alphanumerical the way libyaml says.
   * @param {number} c - The character.
   * @returns {boolean} True for an alphanumerical character.
   */
  static isAlpha(c) {
    return (
      (c >= 0x30 && c <= 0x39) ||
      (c >= 0x41 && c <= 0x5a) ||
      (c >= 0x61 && c <= 0x7a) ||
      c === 0x5f ||
      c === 0x2d
    );
  }

  /**
   * The character at an offset from the current position, or the end.
   * @param {number} offset - The offset.
   * @returns {number} The character, or 0 at the end.
   */
  at(offset) {
    const pos = this.mark.index + offset;
    if (pos >= this.input.length) {
      return 0;
    }
    return /** @type {number} */ (this.input.codePointAt(pos));
  }

  /**
   * Whether the character at an offset is a blank, break or the end.
   * @param {number} offset - The offset.
   * @returns {boolean} True for a blank, break or the end.
   */
  atBlankz(offset) {
    const c = this.at(offset);
    return c === 0 || Scanner.isBlank(c) || Scanner.isBreak(c);
  }

  /**
   * A copy of the current position, so tokens keep the position they start at.
   * @returns {Mark} The copy.
   */
  snapshot() {
    return new Mark(this.mark.index, this.mark.line, this.mark.column);
  }

  /**
   * Fail with a scanner problem.
   * @param {string | null} context - The context.
   * @param {Mark} contextMark - The mark of the context.
   * @param {string} problem - The problem.
   * @returns {void}
   */
  error(context, contextMark, problem) {
    throw new ScannerError(context, contextMark, problem, this.mark);
  }

  /**
   * Move one character ahead.
   * @returns {void}
   */
  skip() {
    const c = this.at(0);
    const width = c >= 0x10000 ? 2 : 1;
    this.mark.index += width;
    this.mark.column += 1;
  }

  /**
   * Move past a line break.
   * @returns {void}
   */
  skipLine() {
    const c = this.at(0);
    if (c === 0x0d && this.at(1) === 0x0a) {
      this.mark.index += 2;
    } else if (c === 0x0d || c === 0x0a || c === 0x85) {
      this.mark.index += 1;
    } else if (c === 0x2028 || c === 0x2029) {
      this.mark.index += 1;
    } else {
      return;
    }
    this.mark.column = 0;
    this.mark.line += 1;
  }

  /**
   * Read one character and append it to a string being built.
   * @param {string[]} string - The string being built.
   * @returns {void}
   */
  read(string) {
    const c = this.at(0);
    string.push(c);
    this.skip();
  }

  /**
   * Read a line break, appending a plain newline to a string being built.
   * @param {string[]} string - The string being built.
   * @returns {void}
   */
  readLine(string) {
    const c = this.at(0);
    if (c === 0x0d && this.at(1) === 0x0a) {
      string.push(0x0a);
      this.mark.index += 2;
    } else if (c === 0x0d || c === 0x0a || c === 0x85) {
      string.push(0x0a);
      this.mark.index += 1;
    } else if (c === 0x2028 || c === 0x2029) {
      // A Unicode line separator keeps its own characters, unlike the other
      // breaks, which all read as a plain newline.
      string.push(c);
      this.mark.index += 1;
    } else {
      return;
    }
    this.mark.column = 0;
    this.mark.line += 1;
  }

  /**
   * Fetch tokens until one is ready to be parsed.
   * @returns {void}
   * @throws {ScannerError} When the input is invalid.
   */
  fetchMoreTokens() {
    for (;;) {
      let needMoreTokens = false;
      if (this.tokens.length === 0) {
        needMoreTokens = true;
      } else {
        this.staleSimpleKeys();
        for (let i = this.notSimpleKeys; i < this.simpleKeys.length; i++) {
          const simpleKey = this.simpleKeys[i];
          if (simpleKey.possible && simpleKey.tokenNumber === this.tokensParsed) {
            needMoreTokens = true;
            break;
          }
        }
      }
      if (!needMoreTokens) {
        break;
      }
      this.fetchNextToken();
    }
    this.tokenAvailable = true;
  }

  /**
   * The next token of the stream.
   * @returns {{type: string, startMark: Mark, endMark: Mark, value?: string,
   *           style?: string, handle?: string, suffix?: string,
   *           major?: number, minor?: number, prefix?: string}} The token.
   * @throws {ScannerError} When the input is invalid.
   */
  scan() {
    if (!this.tokenAvailable) {
      this.fetchMoreTokens();
    }
    const token = this.tokens.shift();
    this.tokenAvailable = false;
    this.tokensParsed += 1;
    if (/** @type {{type: string}} */ (token).type === TOKEN.STREAM_END) {
      this.streamEndProduced = true;
    }
    return /** @type {*} */ (token);
  }

  /**
   * The next token without taking it.
   * @returns {{type: string, startMark: Mark, endMark: Mark}} The token.
   * @throws {ScannerError} When the input is invalid.
   */
  peek() {
    if (!this.tokenAvailable) {
      this.fetchMoreTokens();
    }
    return /** @type {*} */ (this.tokens[0]);
  }

  /**
   * Invalidate simple keys that can no longer be keys.
   * @returns {void}
   * @throws {ScannerError} When a required key is stale.
   */
  staleSimpleKeys() {
    for (let i = this.notSimpleKeys; i < this.simpleKeys.length; i++) {
      const simpleKey = this.simpleKeys[i];
      if (
        simpleKey.possible &&
        (simpleKey.mark.line < this.mark.line || simpleKey.mark.index + 1024 < this.mark.index)
      ) {
        if (simpleKey.required) {
          this.error('while scanning a simple key', simpleKey.mark, "could not find expected ':'");
        }
        simpleKey.possible = false;
        if (i === this.notSimpleKeys) {
          this.notSimpleKeys += 1;
        }
      }
    }
  }

  /**
   * Remember the current position as a possible simple key.
   * @returns {void}
   * @throws {ScannerError} When the previous key is required.
   */
  saveSimpleKey() {
    const required = this.flowLevel === 0 && this.indent === this.mark.column;
    if (this.simpleKeyAllowed) {
      const simpleKey = {
        possible: true,
        required,
        tokenNumber: this.tokensParsed + this.tokens.length,
        mark: this.snapshot(),
      };
      this.removeSimpleKey();
      this.simpleKeys[this.simpleKeys.length - 1] = simpleKey;
      if (this.notSimpleKeys === this.simpleKeys.length) {
        this.notSimpleKeys -= 1;
      }
    }
  }

  /**
   * Invalidate the simple key of the current level.
   * @returns {void}
   * @throws {ScannerError} When the key is required.
   */
  removeSimpleKey() {
    const simpleKey = this.simpleKeys[this.simpleKeys.length - 1];
    if (simpleKey.possible && simpleKey.required) {
      this.error('while scanning a simple key', simpleKey.mark, "could not find expected ':'");
    }
    simpleKey.possible = false;
  }

  /**
   * Enter a flow collection.
   * @returns {void}
   */
  increaseFlowLevel() {
    this.simpleKeys.push({
      possible: false,
      required: false,
      tokenNumber: 0,
      mark: new Mark(0, 0, 0),
    });
    this.flowLevel += 1;
  }

  /**
   * Leave a flow collection.
   * @returns {void}
   */
  decreaseFlowLevel() {
    if (this.flowLevel !== 0) {
      this.flowLevel -= 1;
      if (this.notSimpleKeys === this.simpleKeys.length) {
        this.notSimpleKeys -= 1;
      }
      this.simpleKeys.pop();
    }
  }

  /**
   * Remember a deeper indentation, emitting a token for it.
   * @param {number} column - The column of the collection.
   * @param {number} number - The token number to insert at, or -1 for the end.
   * @param {string} type - The token to emit.
   * @param {Mark} mark - The mark to give the token.
   * @returns {void}
   */
  rollIndent(column, number, type, mark) {
    if (this.flowLevel !== 0) {
      return;
    }
    if (this.indent < column) {
      this.indents.push(this.indent);
      this.indent = column;
      // The mark may be the scanner's live position, which keeps moving, so the
      // token takes a copy of it.
      const tokenMark = new Mark(mark.index, mark.line, mark.column);
      const token = { type, startMark: tokenMark, endMark: tokenMark };
      if (number === -1) {
        this.tokens.push(token);
      } else {
        this.tokens.splice(number - this.tokensParsed, 0, token);
      }
    }
  }

  /**
   * Close deeper indentations, emitting tokens for them.
   * @param {number} column - The column to unroll to.
   * @returns {void}
   */
  unrollIndent(column) {
    if (this.flowLevel !== 0) {
      return;
    }
    while (this.indent > column) {
      const blockEndMark = this.snapshot();
      this.tokens.push({
        type: TOKEN.BLOCK_END,
        startMark: blockEndMark,
        endMark: blockEndMark,
      });
      this.indent = /** @type {number} */ (this.indents.pop());
    }
  }

  /**
   * Fetch the next token.
   * @returns {void}
   * @throws {ScannerError} When the input is invalid.
   */
  fetchNextToken() {
    if (!this.streamStartProduced) {
      this.fetchStreamStart();
      return;
    }
    this.scanToNextToken();
    this.staleSimpleKeys();
    this.unrollIndent(this.mark.column);
    if (this.at(0) === 0) {
      this.fetchStreamEnd();
      return;
    }
    if (this.mark.column === 0 && this.at(0) === 0x25) {
      this.fetchDirective();
      return;
    }
    if (
      this.mark.column === 0 &&
      this.at(0) === 0x2d &&
      this.at(1) === 0x2d &&
      this.at(2) === 0x2d &&
      this.atBlankz(3)
    ) {
      this.fetchDocumentIndicator(TOKEN.DOCUMENT_START);
      return;
    }
    if (
      this.mark.column === 0 &&
      this.at(0) === 0x2e &&
      this.at(1) === 0x2e &&
      this.at(2) === 0x2e &&
      this.atBlankz(3)
    ) {
      this.fetchDocumentIndicator(TOKEN.DOCUMENT_END);
      return;
    }
    if (this.at(0) === 0x5b) {
      this.fetchFlowCollectionStart(TOKEN.FLOW_SEQUENCE_START);
      return;
    }
    if (this.at(0) === 0x7b) {
      this.fetchFlowCollectionStart(TOKEN.FLOW_MAPPING_START);
      return;
    }
    if (this.at(0) === 0x5d) {
      this.fetchFlowCollectionEnd(TOKEN.FLOW_SEQUENCE_END);
      return;
    }
    if (this.at(0) === 0x7d) {
      this.fetchFlowCollectionEnd(TOKEN.FLOW_MAPPING_END);
      return;
    }
    if (this.at(0) === 0x2c) {
      this.fetchFlowEntry();
      return;
    }
    if (this.at(0) === 0x2d && this.atBlankz(1)) {
      this.fetchBlockEntry();
      return;
    }
    if (this.at(0) === 0x3f && (this.flowLevel !== 0 || this.atBlankz(1))) {
      this.fetchKey();
      return;
    }
    if (this.at(0) === 0x3a && (this.flowLevel !== 0 || this.atBlankz(1))) {
      this.fetchValue();
      return;
    }
    if (this.at(0) === 0x2a) {
      this.fetchAnchor(TOKEN.ALIAS);
      return;
    }
    if (this.at(0) === 0x26) {
      this.fetchAnchor(TOKEN.ANCHOR);
      return;
    }
    if (this.at(0) === 0x21) {
      this.fetchTag();
      return;
    }
    if (this.at(0) === 0x7c && this.flowLevel === 0) {
      this.fetchBlockScalar(true);
      return;
    }
    if (this.at(0) === 0x3e && this.flowLevel === 0) {
      this.fetchBlockScalar(false);
      return;
    }
    if (this.at(0) === 0x27) {
      this.fetchFlowScalar(true);
      return;
    }
    if (this.at(0) === 0x22) {
      this.fetchFlowScalar(false);
      return;
    }
    const c = this.at(0);
    const indicatorChars = [
      0x2d, 0x3f, 0x3a, 0x2c, 0x5b, 0x5d, 0x7b, 0x7d, 0x23, 0x26, 0x2a, 0x21,
      0x7c, 0x3e, 0x27, 0x22, 0x25, 0x40, 0x60,
    ];
    const plainAllowed =
      !(this.atBlankz(0) || indicatorChars.includes(c)) ||
      (c === 0x2d && !Scanner.isBlank(this.at(1))) ||
      (this.flowLevel === 0 && (c === 0x3f || c === 0x3a) && !this.atBlankz(1));
    if (plainAllowed) {
      this.fetchPlainScalar();
      return;
    }
    this.error(
      'while scanning for the next token',
      this.mark,
      'found character that cannot start any token',
    );
  }

  /**
   * Emit the stream start.
   * @returns {void}
   */
  fetchStreamStart() {
    this.indent = -1;
    this.simpleKeys.push({
      possible: false,
      required: false,
      tokenNumber: 0,
      mark: new Mark(0, 0, 0),
    });
    this.notSimpleKeys = 1;
    this.simpleKeyAllowed = true;
    this.streamStartProduced = true;
    const streamMark = this.snapshot();
    this.tokens.push({
      type: TOKEN.STREAM_START,
      startMark: streamMark,
      endMark: streamMark,
    });
  }

  /**
   * Emit the stream end.
   * @returns {void}
   * @throws {ScannerError} When the simple key is required.
   */
  fetchStreamEnd() {
    if (this.mark.column !== 0) {
      this.mark.column = 0;
      this.mark.line += 1;
    }
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.simpleKeyAllowed = false;
    const streamEndMark = this.snapshot();
    this.tokens.push({
      type: TOKEN.STREAM_END,
      startMark: streamEndMark,
      endMark: streamEndMark,
    });
  }

  /**
   * Emit a directive token.
   * @returns {void}
   * @throws {ScannerError} When the directive is invalid.
   */
  fetchDirective() {
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.simpleKeyAllowed = false;
    this.tokens.push(this.scanDirective());
  }

  /**
   * Emit a document indicator token.
   * @param {string} type - The token type.
   * @returns {void}
   * @throws {ScannerError} When the simple key is required.
   */
  fetchDocumentIndicator(type) {
    this.unrollIndent(-1);
    this.removeSimpleKey();
    this.simpleKeyAllowed = false;
    const startMark = this.snapshot();
    this.skip();
    this.skip();
    this.skip();
    this.tokens.push({ type, startMark, endMark: this.snapshot() });
  }

  /**
   * Emit the start of a flow collection.
   * @param {string} type - The token type.
   * @returns {void}
   * @throws {ScannerError} When the simple key is required.
   */
  fetchFlowCollectionStart(type) {
    this.saveSimpleKey();
    this.increaseFlowLevel();
    this.simpleKeyAllowed = true;
    const startMark = this.snapshot();
    this.skip();
    this.tokens.push({ type, startMark, endMark: this.mark });
  }

  /**
   * Emit the end of a flow collection.
   * @param {string} type - The token type.
   * @returns {void}
   * @throws {ScannerError} When the simple key is required.
   */
  fetchFlowCollectionEnd(type) {
    this.removeSimpleKey();
    this.decreaseFlowLevel();
    this.simpleKeyAllowed = false;
    const startMark = this.snapshot();
    this.skip();
    this.tokens.push({ type, startMark, endMark: this.mark });
  }

  /**
   * Emit a flow entry token.
   * @returns {void}
   * @throws {ScannerError} When the simple key is required.
   */
  fetchFlowEntry() {
    this.removeSimpleKey();
    this.simpleKeyAllowed = true;
    const startMark = this.snapshot();
    this.skip();
    this.tokens.push({ type: TOKEN.FLOW_ENTRY, startMark, endMark: this.snapshot() });
  }

  /**
   * Emit a block entry token.
   * @returns {void}
   * @throws {ScannerError} When a block entry is not allowed here.
   */
  fetchBlockEntry() {
    if (this.flowLevel === 0) {
      if (!this.simpleKeyAllowed) {
        this.error(null, this.mark, 'block sequence entries are not allowed in this context');
      }
      this.rollIndent(this.mark.column, -1, TOKEN.BLOCK_SEQUENCE_START, this.mark);
    }
    this.removeSimpleKey();
    this.simpleKeyAllowed = true;
    const startMark = this.snapshot();
    this.skip();
    this.tokens.push({ type: TOKEN.BLOCK_ENTRY, startMark, endMark: this.snapshot() });
  }

  /**
   * Emit a key token.
   * @returns {void}
   * @throws {ScannerError} When a key is not allowed here.
   */
  fetchKey() {
    if (this.flowLevel === 0) {
      if (!this.simpleKeyAllowed) {
        this.error(null, this.mark, 'mapping keys are not allowed in this context');
      }
      this.rollIndent(this.mark.column, -1, TOKEN.BLOCK_MAPPING_START, this.mark);
    }
    this.removeSimpleKey();
    this.simpleKeyAllowed = this.flowLevel === 0;
    const startMark = this.snapshot();
    this.skip();
    this.tokens.push({ type: TOKEN.KEY, startMark, endMark: this.snapshot() });
  }

  /**
   * Emit a value token, and a key token for an implicit key.
   * @returns {void}
   * @throws {ScannerError} When a value is not allowed here.
   */
  fetchValue() {
    const simpleKey = this.simpleKeys[this.simpleKeys.length - 1];
    if (simpleKey.possible) {
      this.tokens.splice(simpleKey.tokenNumber - this.tokensParsed, 0, {
        type: TOKEN.KEY,
        startMark: simpleKey.mark,
        endMark: simpleKey.mark,
      });
      this.rollIndent(simpleKey.mark.column, simpleKey.tokenNumber, TOKEN.BLOCK_MAPPING_START, simpleKey.mark);
      simpleKey.possible = false;
      this.simpleKeyAllowed = false;
    } else {
      if (this.flowLevel === 0) {
        if (!this.simpleKeyAllowed) {
          this.error(null, this.mark, 'mapping values are not allowed in this context');
        }
        this.rollIndent(this.mark.column, -1, TOKEN.BLOCK_MAPPING_START, this.mark);
      }
      this.simpleKeyAllowed = this.flowLevel === 0;
    }
    const startMark = this.snapshot();
    this.skip();
    this.tokens.push({ type: TOKEN.VALUE, startMark, endMark: this.snapshot() });
  }

  /**
   * Emit an anchor or alias token.
   * @param {string} type - The token type.
   * @returns {void}
   * @throws {ScannerError} When the anchor is invalid.
   */
  fetchAnchor(type) {
    this.saveSimpleKey();
    this.simpleKeyAllowed = false;
    this.tokens.push(this.scanAnchor(type));
  }

  /**
   * Emit a tag token.
   * @returns {void}
   * @throws {ScannerError} When the tag is invalid.
   */
  fetchTag() {
    this.saveSimpleKey();
    this.simpleKeyAllowed = false;
    this.tokens.push(this.scanTag());
  }

  /**
   * Emit a block scalar token.
   * @param {boolean} literal - Whether the scalar is literal.
   * @returns {void}
   * @throws {ScannerError} When the scalar is invalid.
   */
  fetchBlockScalar(literal) {
    this.removeSimpleKey();
    this.simpleKeyAllowed = true;
    this.tokens.push(this.scanBlockScalar(literal));
  }

  /**
   * Emit a quoted scalar token.
   * @param {boolean} single - Whether the scalar is single quoted.
   * @returns {void}
   * @throws {ScannerError} When the scalar is invalid.
   */
  fetchFlowScalar(single) {
    this.saveSimpleKey();
    this.simpleKeyAllowed = false;
    this.tokens.push(this.scanFlowScalar(single));
  }

  /**
   * Emit a plain scalar token.
   * @returns {void}
   * @throws {ScannerError} When the scalar is invalid.
   */
  fetchPlainScalar() {
    this.saveSimpleKey();
    this.simpleKeyAllowed = false;
    this.tokens.push(this.scanPlainScalar());
  }

  /**
   * Skip whitespace and comments up to the next token.
   * @returns {void}
   */
  scanToNextToken() {
    for (;;) {
      if (this.mark.column === 0 && this.at(0) === 0xfeff) {
        this.skip();
      }
      while (this.at(0) === 0x20 || ((this.flowLevel !== 0 || !this.simpleKeyAllowed) && this.at(0) === 0x09)) {
        this.skip();
      }
      if (this.at(0) === 0x23) {
        while (this.at(0) !== 0 && !Scanner.isBreak(this.at(0))) {
          this.skip();
        }
      }
      if (!Scanner.isBreak(this.at(0))) {
        break;
      }
      this.skipLine();
      if (this.flowLevel === 0) {
        this.simpleKeyAllowed = true;
      }
    }
  }

  /**
   * Scan a directive token.
   * @returns {{type: string, startMark: Mark, endMark: Mark, major?: number,
   *           minor?: number, handle?: string, prefix?: string}} The token.
   * @throws {ScannerError} When the directive is invalid.
   */
  scanDirective() {
    const startMark = this.snapshot();
    this.skip();
    const name = this.scanDirectiveName(startMark);
    let token;
    if (name === 'YAML') {
      const { major, minor } = this.scanVersionDirectiveValue(startMark);
      const endMark = this.snapshot();
      token = {
        type: TOKEN.VERSION_DIRECTIVE,
        startMark,
        endMark,
        major,
        minor,
      };
    } else if (name === 'TAG') {
      const { handle, prefix } = this.scanTagDirectiveValue(startMark);
      const endMark = this.snapshot();
      token = { type: TOKEN.TAG_DIRECTIVE, startMark, endMark, handle, prefix };
    } else {
      this.error('while scanning a directive', startMark, 'found unknown directive name');
    }
    while (Scanner.isBlank(this.at(0))) {
      this.skip();
    }
    if (this.at(0) === 0x23) {
      while (this.at(0) !== 0 && !Scanner.isBreak(this.at(0))) {
        this.skip();
      }
    }
    if (this.at(0) !== 0 && !Scanner.isBreak(this.at(0))) {
      this.error('while scanning a directive', startMark, 'did not find expected comment or line break');
    }
    if (Scanner.isBreak(this.at(0))) {
      this.skipLine();
    }
    return token;
  }

  /**
   * Scan the name of a directive.
   * @param {Mark} startMark - The mark of the directive.
   * @returns {string} The name.
   * @throws {ScannerError} When the name is invalid.
   */
  scanDirectiveName(startMark) {
    const name = [];
    while (Scanner.isAlpha(this.at(0))) {
      this.read(name);
    }
    if (name.length === 0) {
      this.error('while scanning a directive', startMark, 'could not find expected directive name');
    }
    if (!this.atBlankz(0)) {
      this.error('while scanning a directive', startMark, 'found unexpected non-alphabetical character');
    }
    return String.fromCodePoint(...name);
  }

  /**
   * Scan the value of a `%YAML` directive.
   * @param {Mark} startMark - The mark of the directive.
   * @returns {{major: number, minor: number}} The version.
   * @throws {ScannerError} When the version is invalid.
   */
  scanVersionDirectiveValue(startMark) {
    while (Scanner.isBlank(this.at(0))) {
      this.skip();
    }
    const major = this.scanVersionDirectiveNumber(startMark);
    if (this.at(0) !== 0x2e) {
      this.error('while scanning a %YAML directive', startMark, "did not find expected digit or '.' character");
    }
    this.skip();
    const minor = this.scanVersionDirectiveNumber(startMark);
    return { major, minor };
  }

  /**
   * Scan one number of a `%YAML` directive.
   * @param {Mark} startMark - The mark of the directive.
   * @returns {number} The number.
   * @throws {ScannerError} When the number is invalid.
   */
  scanVersionDirectiveNumber(startMark) {
    let value = 0;
    let length = 0;
    while (this.at(0) >= 0x30 && this.at(0) <= 0x39) {
      length += 1;
      if (length > 9) {
        this.error('while scanning a %YAML directive', startMark, 'found extremely long version number');
      }
      value = value * 10 + (this.at(0) - 0x30);
      this.skip();
    }
    if (length === 0) {
      this.error('while scanning a %YAML directive', startMark, 'did not find expected version number');
    }
    return value;
  }

  /**
   * Scan the value of a `%TAG` directive.
   * @param {Mark} startMark - The mark of the directive.
   * @returns {{handle: string, prefix: string}} The handle and prefix.
   * @throws {ScannerError} When the value is invalid.
   */
  scanTagDirectiveValue(startMark) {
    while (Scanner.isBlank(this.at(0))) {
      this.skip();
    }
    const handle = this.scanTagHandle(true, startMark);
    if (!Scanner.isBlank(this.at(0))) {
      this.error('while scanning a %TAG directive', startMark, 'did not find expected whitespace');
    }
    while (Scanner.isBlank(this.at(0))) {
      this.skip();
    }
    const prefix = this.scanTagUri(true, true, null, startMark);
    if (!this.atBlankz(0)) {
      this.error('while scanning a %TAG directive', startMark, 'did not find expected whitespace or line break');
    }
    return { handle, prefix };
  }

  /**
   * Scan an anchor or alias.
   * @param {string} type - The token type.
   * @returns {{type: string, startMark: Mark, endMark: Mark, value: string}} The token.
   * @throws {ScannerError} When the anchor is invalid.
   */
  scanAnchor(type) {
    const startMark = this.snapshot();
    this.skip();
    const value = [];
    for (;;) {
      if (!Scanner.isAlpha(this.at(0))) {
        break;
      }
      this.read(value);
    }
    const endMark = this.snapshot();
    const c = this.at(0);
    if (
      value.length === 0 ||
      !(
        this.atBlankz(0) ||
        c === 0x3f ||
        c === 0x3a ||
        c === 0x2c ||
        c === 0x5d ||
        c === 0x7d ||
        c === 0x25 ||
        c === 0x40 ||
        c === 0x60
      )
    ) {
      this.error(
        type === TOKEN.ANCHOR ? 'while scanning an anchor' : 'while scanning an alias',
        startMark,
        'did not find expected alphabetic or numeric character',
      );
    }
    return { type, startMark, endMark, value: String.fromCodePoint(...value) };
  }

  /**
   * Scan a tag.
   * @returns {{type: string, startMark: Mark, endMark: Mark, handle: string,
   *           suffix: string}} The token.
   * @throws {ScannerError} When the tag is invalid.
   */
  scanTag() {
    const startMark = this.snapshot();
    let handle;
    let suffix;
    if (this.at(1) === 0x3c) {
      handle = '';
      this.skip();
      this.skip();
      suffix = this.scanTagUri(true, false, null, startMark);
      if (this.at(0) !== 0x3e) {
        this.error('while scanning a tag', startMark, "did not find the expected '>'");
      }
      this.skip();
    } else {
      handle = this.scanTagHandle(false, startMark);
      if (handle.startsWith('!') && handle.length > 1 && handle.endsWith('!')) {
        suffix = this.scanTagUri(false, false, null, startMark);
      } else {
        suffix = this.scanTagUri(false, false, handle, startMark);
        handle = '!';
        if (suffix === '') {
          const tmp = handle;
          handle = suffix;
          suffix = tmp;
        }
      }
    }
    if (!this.atBlankz(0)) {
      if (this.flowLevel === 0 || this.at(0) !== 0x2c) {
        this.error('while scanning a tag', startMark, 'did not find expected whitespace or line break');
      }
    }
    return { type: TOKEN.TAG, startMark, endMark: this.mark, handle, suffix };
  }

  /**
   * Scan the handle of a tag.
   * @param {boolean} directive - Whether the handle is in a directive.
   * @param {Mark} startMark - The mark of the tag.
   * @returns {string} The handle.
   * @throws {ScannerError} When the handle is invalid.
   */
  scanTagHandle(directive, startMark) {
    const handle = [];
    if (this.at(0) !== 0x21) {
      this.error(
        directive ? 'while scanning a tag directive' : 'while scanning a tag',
        startMark,
        "did not find expected '!'",
      );
    }
    this.read(handle);
    while (Scanner.isAlpha(this.at(0))) {
      this.read(handle);
    }
    if (this.at(0) === 0x21) {
      this.read(handle);
    } else if (directive && !(handle.length === 1 && handle[0] === 0x21)) {
      this.error('while parsing a tag directive', startMark, "did not find expected '!'");
    }
    return String.fromCodePoint(...handle);
  }

  /**
   * Scan the URI of a tag.
   * @param {boolean} uriChar - Whether URI characters are allowed.
   * @param {boolean} directive - Whether the URI is in a directive.
   * @param {string | null} head - The handle the URI continues, if any.
   * @param {Mark} startMark - The mark of the tag.
   * @returns {string} The URI.
   * @throws {ScannerError} When the URI is invalid.
   */
  scanTagUri(uriChar, directive, head, startMark) {
    const uri = [];
    if (head !== null) {
      uri.push(...codePoints(head.slice(1)));
    }
    for (;;) {
      const c = this.at(0);
      if (
        !(
          Scanner.isAlpha(c) ||
          c === 0x3b ||
          c === 0x2f ||
          c === 0x3f ||
          c === 0x3a ||
          c === 0x40 ||
          c === 0x26 ||
          c === 0x3d ||
          c === 0x2b ||
          c === 0x24 ||
          c === 0x2e ||
          c === 0x25 ||
          c === 0x21 ||
          c === 0x7e ||
          c === 0x2a ||
          c === 0x27 ||
          c === 0x28 ||
          c === 0x29 ||
          (uriChar && (c === 0x2c || c === 0x5b || c === 0x5d))
        )
      ) {
        break;
      }
      if (c === 0x25) {
        this.scanUriEscapes(directive, startMark, uri);
      } else {
        this.read(uri);
      }
    }
    if (uri.length === 0) {
      this.error(
        directive ? 'while parsing a %TAG directive' : 'while parsing a tag',
        startMark,
        'did not find expected tag URI',
      );
    }
    return String.fromCodePoint(...uri);
  }

  /**
   * Scan the `%`-escaped octets of a tag URI.
   * @param {boolean} directive - Whether the URI is in a directive.
   * @param {Mark} startMark - The mark of the tag.
   * @param {number[]} uri - The URI being built.
   * @returns {void}
   * @throws {ScannerError} When an escape is invalid.
   */
  scanUriEscapes(directive, startMark, uri) {
    let width = 0;
    for (;;) {
      if (
        !(
          this.at(0) === 0x25 &&
          isHex(this.at(1)) &&
          isHex(this.at(2))
        )
      ) {
        this.error(
          directive ? 'while parsing a %TAG directive' : 'while parsing a tag',
          startMark,
          'did not find URI escaped octet',
        );
      }
      const octet = (hexValue(this.at(1)) << 4) + hexValue(this.at(2));
      if (width === 0) {
        if ((octet & 0x80) === 0x00) {
          width = 1;
        } else if ((octet & 0xe0) === 0xc0) {
          width = 2;
        } else if ((octet & 0xf0) === 0xe0) {
          width = 3;
        } else if ((octet & 0xf8) === 0xf0) {
          width = 4;
        } else {
          this.error(
            directive ? 'while parsing a %TAG directive' : 'while parsing a tag',
            startMark,
            'found an incorrect leading UTF-8 octet',
          );
        }
      } else if ((octet & 0xc0) !== 0x80) {
        this.error(
          directive ? 'while parsing a %TAG directive' : 'while parsing a tag',
          startMark,
          'found an incorrect trailing UTF-8 octet',
        );
      }
      uri.push(octet);
      this.skip();
      this.skip();
      this.skip();
      width -= 1;
      if (width === 0) {
        break;
      }
    }
  }

  /**
   * Scan a block scalar.
   * @param {boolean} literal - Whether the scalar is literal.
   * @returns {{type: string, startMark: Mark, endMark: Mark, value: string,
   *           style: string}} The token.
   * @throws {ScannerError} When the scalar is invalid.
   */
  scanBlockScalar(literal) {
    const string = [];
    const leadingBreak = [];
    const trailingBreaks = [];
    let chomping = 0;
    let increment = 0;
    let indent = 0;
    let leadingBlank = false;
    const startMark = this.snapshot();
    this.skip();
    if (this.at(0) === 0x2b || this.at(0) === 0x2d) {
      chomping = this.at(0) === 0x2b ? 1 : -1;
      this.skip();
      if (this.at(0) >= 0x30 && this.at(0) <= 0x39) {
        if (this.at(0) === 0x30) {
          this.error(
            'while scanning a block scalar',
            startMark,
            'found an indentation indicator equal to 0',
          );
        }
        increment = this.at(0) - 0x30;
        this.skip();
      }
    } else if (this.at(0) >= 0x30 && this.at(0) <= 0x39) {
      if (this.at(0) === 0x30) {
        this.error(
          'while scanning a block scalar',
          startMark,
          'found an indentation indicator equal to 0',
        );
      }
      increment = this.at(0) - 0x30;
      this.skip();
      if (this.at(0) === 0x2b || this.at(0) === 0x2d) {
        chomping = this.at(0) === 0x2b ? 1 : -1;
        this.skip();
      }
    }
    while (Scanner.isBlank(this.at(0))) {
      this.skip();
    }
    if (this.at(0) === 0x23) {
      while (this.at(0) !== 0 && !Scanner.isBreak(this.at(0))) {
        this.skip();
      }
    }
    if (this.at(0) !== 0 && !Scanner.isBreak(this.at(0))) {
      this.error(
        'while scanning a block scalar',
        startMark,
        'did not find expected comment or line break',
      );
    }
    if (Scanner.isBreak(this.at(0))) {
      this.skipLine();
    }
    let endMark = this.snapshot();
    if (increment !== 0) {
      indent = this.indent >= 0 ? this.indent + increment : increment;
    }
    indent = this.scanBlockScalarBreaks(indent, trailingBreaks, startMark, endMark);
    endMark = this.snapshot();
    while (this.mark.column === indent && this.at(0) !== 0) {
      const trailingBlank = Scanner.isBlank(this.at(0));
      if (!literal && leadingBreak[0] === 0x0a && !leadingBlank && !trailingBlank) {
        if (trailingBreaks.length === 0) {
          string.push(0x20);
        }
        leadingBreak.length = 0;
      } else {
        string.push(...leadingBreak);
        leadingBreak.length = 0;
      }
      string.push(...trailingBreaks);
      trailingBreaks.length = 0;
      leadingBlank = Scanner.isBlank(this.at(0));
      while (this.at(0) !== 0 && !Scanner.isBreak(this.at(0))) {
        this.read(string);
      }
      this.readLine(leadingBreak);
      indent = this.scanBlockScalarBreaks(indent, trailingBreaks, startMark, endMark);
      endMark = this.snapshot();
    }
    if (chomping !== -1) {
      string.push(...leadingBreak);
    }
    if (chomping === 1) {
      string.push(...trailingBreaks);
    }
    return {
      type: TOKEN.SCALAR,
      startMark,
      endMark,
      value: String.fromCodePoint(...string),
      style: literal ? STYLE.LITERAL : STYLE.FOLDED,
    };
  }

  /**
   * Scan the indentation of a block scalar.
   * @param {number} indent - The indentation to use, 0 to detect it.
   * @param {number[]} breaks - The line breaks being collected.
   * @param {Mark} startMark - The mark of the scalar.
   * @param {Mark} _endMark - The mark to update.
   * @returns {number} The indentation.
   * @throws {ScannerError} When a tab appears in the indentation.
   */
  scanBlockScalarBreaks(indent, breaks, startMark, _endMark) {
    let maxIndent = 0;
    for (;;) {
      while ((indent === 0 || this.mark.column < indent) && this.at(0) === 0x20) {
        this.skip();
      }
      if (this.mark.column > maxIndent) {
        maxIndent = this.mark.column;   // read live
      }
      if ((indent === 0 || this.mark.column < indent) && this.at(0) === 0x09) {
        this.error(
          'while scanning a block scalar',
          startMark,
          'found a tab character where an indentation space is expected',
        );
      }
      if (!Scanner.isBreak(this.at(0))) {
        break;
      }
      this.readLine(breaks);
    }
    if (indent === 0) {
      indent = maxIndent;
      if (indent < this.indent + 1) {
        indent = this.indent + 1;
      }
      if (indent < 1) {
        indent = 1;
      }
    }
    return indent;
  }

  /**
   * Scan a quoted scalar.
   * @param {boolean} single - Whether the scalar is single quoted.
   * @returns {{type: string, startMark: Mark, endMark: Mark, value: string,
   *           style: string}} The token.
   * @throws {ScannerError} When the scalar is invalid.
   */
  scanFlowScalar(single) {
    const string = [];
    const leadingBreak = [];
    const trailingBreaks = [];
    const whitespaces = [];
    let leadingBlanks = false;
    const startMark = this.snapshot();
    this.skip();
    for (;;) {
      if (
        this.mark.column === 0 &&
        ((this.at(0) === 0x2d && this.at(1) === 0x2d && this.at(2) === 0x2d) ||
          (this.at(0) === 0x2e && this.at(1) === 0x2e && this.at(2) === 0x2e)) &&
        this.atBlankz(3)
      ) {
        this.error('while scanning a quoted scalar', startMark, 'found unexpected document indicator');
      }
      if (this.at(0) === 0) {
        this.error('while scanning a quoted scalar', startMark, 'found unexpected end of stream');
      }
      leadingBlanks = false;
      while (!this.atBlankz(0)) {
        if (single && this.at(0) === 0x27 && this.at(1) === 0x27) {
          string.push(0x27);
          this.skip();
          this.skip();
        } else {
          if (this.at(0) === (single ? 0x27 : 0x22)) {
            break;
          }
          if (!single && this.at(0) === 0x5c && Scanner.isBreak(this.at(1))) {
            this.skip();
            this.skipLine();
            leadingBlanks = true;
            break;
          }
          if (!single && this.at(0) === 0x5c) {
            this.scanEscape(string, startMark);
          } else {
            this.read(string);
          }
        }
      }
      if (this.at(0) === (single ? 0x27 : 0x22)) {
        break;
      }
      while (Scanner.isBlank(this.at(0)) || Scanner.isBreak(this.at(0))) {
        if (Scanner.isBlank(this.at(0))) {
          if (!leadingBlanks) {
            this.read(whitespaces);
          } else {
            this.skip();
          }
        } else if (!leadingBlanks) {
          whitespaces.length = 0;
          this.readLine(leadingBreak);
          leadingBlanks = true;
        } else {
          this.readLine(trailingBreaks);
        }
      }
      if (leadingBlanks) {
        if (leadingBreak[0] === 0x0a) {
          if (trailingBreaks.length === 0) {
            string.push(0x20);
          } else {
            string.push(...trailingBreaks);
            trailingBreaks.length = 0;
          }
          leadingBreak.length = 0;
        } else {
          string.push(...leadingBreak);
          string.push(...trailingBreaks);
          leadingBreak.length = 0;
          trailingBreaks.length = 0;
        }
      } else {
        string.push(...whitespaces);
        whitespaces.length = 0;
      }
    }
    this.skip();
    return {
      type: TOKEN.SCALAR,
      startMark,
      endMark: this.mark,
      value: String.fromCodePoint(...string),
      style: single ? STYLE.SINGLE_QUOTED : STYLE.DOUBLE_QUOTED,
    };
  }

  /**
   * Scan one escape of a double quoted scalar.
   * @param {number[]} string - The string being built.
   * @param {Mark} startMark - The mark of the scalar.
   * @returns {void}
   * @throws {ScannerError} When the escape is invalid.
   */
  scanEscape(string, startMark) {
    let codeLength = 0;
    const escaped = this.at(1);
    switch (escaped) {
      case 0x30:
        string.push(0);
        break;
      case 0x61:
        string.push(0x07);
        break;
      case 0x62:
        string.push(0x08);
        break;
      case 0x74:
      case 0x09:
        string.push(0x09);
        break;
      case 0x6e:
        string.push(0x0a);
        break;
      case 0x76:
        string.push(0x0b);
        break;
      case 0x66:
        string.push(0x0c);
        break;
      case 0x72:
        string.push(0x0d);
        break;
      case 0x65:
        string.push(0x1b);
        break;
      case 0x20:
        string.push(0x20);
        break;
      case 0x22:
        string.push(0x22);
        break;
      case 0x2f:
        string.push(0x2f);
        break;
      case 0x5c:
        string.push(0x5c);
        break;
      case 0x4e:
        string.push(0x85);
        break;
      case 0x5f:
        string.push(0xa0);
        break;
      case 0x4c:
        string.push(0x2028);
        break;
      case 0x50:
        string.push(0x2029);
        break;
      case 0x78:
        codeLength = 2;
        break;
      case 0x75:
        codeLength = 4;
        break;
      case 0x55:
        codeLength = 8;
        break;
      default:
        this.error('while parsing a quoted scalar', startMark, 'found unknown escape character');
    }
    this.skip();
    this.skip();
    if (codeLength !== 0) {
      let value = 0;
      for (let k = 0; k < codeLength; k++) {
        if (!isHex(this.at(k))) {
          this.error('while parsing a quoted scalar', startMark, 'did not find expected hexadecimal number');
        }
        value = value * 16 + hexValue(this.at(k));
      }
      if ((value >= 0xd800 && value <= 0xdfff) || value > 0x10ffff) {
        this.error('while parsing a quoted scalar', startMark, 'found invalid Unicode character escape code');
      }
      string.push(value);
      for (let k = 0; k < codeLength; k++) {
        this.skip();
      }
    }
  }

  /**
   * Scan a plain scalar.
   * @returns {{type: string, startMark: Mark, endMark: Mark, value: string,
   *           style: string}} The token.
   * @throws {ScannerError} When the scalar is invalid.
   */
  scanPlainScalar() {
    const string = [];
    const leadingBreak = [];
    const trailingBreaks = [];
    const whitespaces = [];
    let leadingBlanks = false;
    const indent = this.indent + 1;
    const startMark = this.snapshot();
    let endMark = this.snapshot();
    for (;;) {
      if (
        this.mark.column === 0 &&
        ((this.at(0) === 0x2d && this.at(1) === 0x2d && this.at(2) === 0x2d) ||
          (this.at(0) === 0x2e && this.at(1) === 0x2e && this.at(2) === 0x2e)) &&
        this.atBlankz(3)
      ) {
        break;
      }
      if (this.at(0) === 0x23) {
        break;
      }
      while (!this.atBlankz(0)) {
        if (
          this.flowLevel !== 0 &&
          this.at(0) === 0x3a &&
          (this.at(1) === 0x2c ||
            this.at(1) === 0x3f ||
            this.at(1) === 0x5b ||
            this.at(1) === 0x5d ||
            this.at(1) === 0x7b ||
            this.at(1) === 0x7d)
        ) {
          this.error('while scanning a plain scalar', startMark, "found unexpected ':'");
        }
        if (
          (this.at(0) === 0x3a && this.atBlankz(1)) ||
          (this.flowLevel !== 0 &&
            (this.at(0) === 0x2c ||
              this.at(0) === 0x5b ||
              this.at(0) === 0x5d ||
              this.at(0) === 0x7b ||
              this.at(0) === 0x7d))
        ) {
          break;
        }
        if (leadingBlanks || whitespaces.length !== 0) {
          if (leadingBlanks) {
            if (leadingBreak[0] === 0x0a) {
              if (trailingBreaks.length === 0) {
                string.push(0x20);
              } else {
                string.push(...trailingBreaks);
                trailingBreaks.length = 0;
              }
              leadingBreak.length = 0;
            } else {
              string.push(...leadingBreak);
              string.push(...trailingBreaks);
              leadingBreak.length = 0;
              trailingBreaks.length = 0;
            }
            leadingBlanks = false;
          } else {
            string.push(...whitespaces);
            whitespaces.length = 0;
          }
        }
        this.read(string);
        endMark = this.snapshot();
      }
      if (!(Scanner.isBlank(this.at(0)) || Scanner.isBreak(this.at(0)))) {
        break;
      }
      while (Scanner.isBlank(this.at(0)) || Scanner.isBreak(this.at(0))) {
        if (Scanner.isBlank(this.at(0))) {
          if (leadingBlanks && this.mark.column < indent && this.at(0) === 0x09) {
            this.error(
              'while scanning a plain scalar',
              startMark,
              'found a tab character that violates indentation',
            );
          }
          if (!leadingBlanks) {
            this.read(whitespaces);
          } else {
            this.skip();
          }
        } else if (!leadingBlanks) {
          whitespaces.length = 0;
          this.readLine(leadingBreak);
          leadingBlanks = true;
        } else {
          this.readLine(trailingBreaks);
        }
      }
      if (this.flowLevel === 0 && this.mark.column < indent) {
        break;
      }
    }
    if (leadingBlanks) {
      this.simpleKeyAllowed = true;
    }
    return {
      type: TOKEN.SCALAR,
      startMark,
      endMark,
      value: String.fromCodePoint(...string),
      style: STYLE.PLAIN,
    };
  }
}

/**
 * Whether a character is a hexadecimal digit.
 * @param {number} c - The character.
 * @returns {boolean} True for a hexadecimal digit.
 */
function isHex(c) {
  return (
    (c >= 0x30 && c <= 0x39) || (c >= 0x41 && c <= 0x46) || (c >= 0x61 && c <= 0x66)
  );
}

/**
 * The value of a hexadecimal digit.
 * @param {number} c - The character.
 * @returns {number} The value.
 */
function hexValue(c) {
  if (c >= 0x30 && c <= 0x39) {
    return c - 0x30;
  }
  if (c >= 0x41 && c <= 0x46) {
    return c - 0x41 + 10;
  }
  return c - 0x61 + 10;
}

/**
 * Turn a string into code points.
 * @param {string} text - The text.
 * @returns {number[]} The code points.
 */
function codePoints(text) {
  const points = [];
  for (const ch of text) {
    points.push(/** @type {number} */ (ch.codePointAt(0)));
  }
  return points;
}
