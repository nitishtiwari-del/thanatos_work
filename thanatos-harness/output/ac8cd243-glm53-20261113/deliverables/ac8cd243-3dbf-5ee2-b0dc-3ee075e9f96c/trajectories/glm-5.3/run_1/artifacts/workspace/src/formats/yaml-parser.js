/**
 * A port of libyaml's parser, as the `unsafe-libyaml` crate transliterates it
 * for `serde_yaml`.
 *
 * The parser turns the scanner's tokens into the events libyaml reports.
 * @module yaml-parser
 */

import { Scanner, STYLE, TOKEN } from './yaml-scanner.js';

/**
 * The error the parser reports, with the marks libyaml reports.
 */
export class ParserError extends Error {
  /**
   * Create a parser error.
   * @param {string | null} context - The context, or null.
   * @param {import('./yaml-scanner.js').Mark} contextMark - The context mark.
   * @param {string} problem - The problem.
   * @param {import('./yaml-scanner.js').Mark} problemMark - The problem mark.
   */
  constructor(context, contextMark, problem, problemMark) {
    super(problem);
    this.context = context;
    this.contextMark = contextMark;
    this.problemMark = problemMark;
  }
}

/**
 * The kinds of event the parser reports.
 * @enum {string}
 */
export const EVENT = {
  STREAM_START: 'STREAM_START',
  STREAM_END: 'STREAM_END',
  DOCUMENT_START: 'DOCUMENT_START',
  DOCUMENT_END: 'DOCUMENT_END',
  SCALAR: 'SCALAR',
  SEQUENCE_START: 'SEQUENCE_START',
  SEQUENCE_END: 'SEQUENCE_END',
  MAPPING_START: 'MAPPING_START',
  MAPPING_END: 'MAPPING_END',
  ALIAS: 'ALIAS',
};

/**
 * The styles a collection can have.
 * @enum {string}
 */
export const FLOW_STYLE = {
  FLOW_SEQUENCE: 'FLOW_SEQUENCE',
  FLOW_MAPPING: 'FLOW_MAPPING',
  BLOCK_SEQUENCE: 'BLOCK_SEQUENCE',
  BLOCK_MAPPING: 'BLOCK_MAPPING',
};

/** The states of the parser, named as libyaml names them. */
const STATE = {
  STREAM_START: 'STREAM_START',
  IMPLICIT_DOCUMENT_START: 'IMPLICIT_DOCUMENT_START',
  DOCUMENT_START: 'DOCUMENT_START',
  DOCUMENT_CONTENT: 'DOCUMENT_CONTENT',
  DOCUMENT_END: 'DOCUMENT_END',
  BLOCK_NODE: 'BLOCK_NODE',
  BLOCK_NODE_OR_INDENTLESS_SEQUENCE: 'BLOCK_NODE_OR_INDENTLESS_SEQUENCE',
  FLOW_NODE: 'FLOW_NODE',
  BLOCK_SEQUENCE_FIRST_ENTRY: 'BLOCK_SEQUENCE_FIRST_ENTRY',
  BLOCK_SEQUENCE_ENTRY: 'BLOCK_SEQUENCE_ENTRY',
  INDENTLESS_SEQUENCE_ENTRY: 'INDENTLESS_SEQUENCE_ENTRY',
  BLOCK_MAPPING_FIRST_KEY: 'BLOCK_MAPPING_FIRST_KEY',
  BLOCK_MAPPING_KEY: 'BLOCK_MAPPING_KEY',
  BLOCK_MAPPING_VALUE: 'BLOCK_MAPPING_VALUE',
  FLOW_SEQUENCE_FIRST_ENTRY: 'FLOW_SEQUENCE_FIRST_ENTRY',
  FLOW_SEQUENCE_ENTRY: 'FLOW_SEQUENCE_ENTRY',
  FLOW_SEQUENCE_ENTRY_MAPPING_KEY: 'FLOW_SEQUENCE_ENTRY_MAPPING_KEY',
  FLOW_SEQUENCE_ENTRY_MAPPING_VALUE: 'FLOW_SEQUENCE_ENTRY_MAPPING_VALUE',
  FLOW_SEQUENCE_ENTRY_MAPPING_END: 'FLOW_SEQUENCE_ENTRY_MAPPING_END',
  FLOW_MAPPING_FIRST_KEY: 'FLOW_MAPPING_FIRST_KEY',
  FLOW_MAPPING_KEY: 'FLOW_MAPPING_KEY',
  FLOW_MAPPING_VALUE: 'FLOW_MAPPING_VALUE',
  FLOW_MAPPING_EMPTY_VALUE: 'FLOW_MAPPING_EMPTY_VALUE',
  END: 'END',
};

/** The tag directives libyaml adds to every document. */
const DEFAULT_TAG_DIRECTIVES = [
  { handle: '!', prefix: '!' },
  { handle: '!!', prefix: 'tag:yaml.org,2002:' },
];

/**
 * The parser, a port of libyaml's `yaml_parser_t` parsing half.
 */
export class Parser {
  /**
   * Create a parser for the input.
   * @param {string} input - The document text.
   */
  constructor(input) {
    this.scanner = new Scanner(input);
    this.state = STATE.STREAM_START;
    /** @type {string[]} */
    this.states = [];
    /** @type {Array.<{handle: string, prefix: string}>} */
    this.tagDirectives = [];
    /** @type {import('./yaml-scanner.js').Mark[]} */
    this.marks = [];
  }

  /**
   * The next token of the scanner.
   * @returns {{type: string, startMark: import('./yaml-scanner.js').Mark,
   *           endMark: import('./yaml-scanner.js').Mark, value?: string,
   *           style?: string, handle?: string, suffix?: string,
   *           major?: number, minor?: number, prefix?: string}} The token.
   */
  peekToken() {
    return this.scanner.peek();
  }

  /**
   * Take the next token of the scanner.
   * @returns {void}
   */
  skipToken() {
    this.scanner.scan();
  }

  /**
   * Fail with a parser problem.
   * @param {string} problem - The problem.
   * @param {import('./yaml-scanner.js').Mark} problemMark - The mark of the problem.
   * @returns {void}
   */
  error(problem, problemMark) {
    throw new ParserError(null, { index: 0, line: 0, column: 0 }, problem, problemMark);
  }

  /**
   * Fail with a parser problem in a context.
   * @param {string} context - The context.
   * @param {import('./yaml-scanner.js').Mark} contextMark - The mark of the context.
   * @param {string} problem - The problem.
   * @param {import('./yaml-scanner.js').Mark} problemMark - The mark of the problem.
   * @returns {void}
   */
  errorWithContext(context, contextMark, problem, problemMark) {
    throw new ParserError(context, contextMark, problem, problemMark);
  }

  /**
   * The next event of the stream.
   * @returns {{type: string, mark: import('./yaml-scanner.js').Mark,
   *           endMark?: import('./yaml-scanner.js').Mark, anchor?: string | null,
   *           tag?: string | null, value?: string, style?: string, plainImplicit?: boolean,
   *           quotedImplicit?: boolean, implicit?: boolean, collectionStyle?: string,
   *           major?: number, minor?: number, tagDirectives?: Array.<{handle: string, prefix: string}>}} The event.
   * @throws {ScannerError | ParserError} When the input is invalid.
   */
  next() {
    switch (this.state) {
      case STATE.STREAM_START:
        return this.parseStreamStart();
      case STATE.IMPLICIT_DOCUMENT_START:
        return this.parseDocumentStart(true);
      case STATE.DOCUMENT_START:
        return this.parseDocumentStart(false);
      case STATE.DOCUMENT_CONTENT:
        return this.parseDocumentContent();
      case STATE.DOCUMENT_END:
        return this.parseDocumentEnd();
      case STATE.BLOCK_NODE:
        return this.parseNode(true, false);
      case STATE.BLOCK_NODE_OR_INDENTLESS_SEQUENCE:
        return this.parseNode(true, true);
      case STATE.FLOW_NODE:
        return this.parseNode(false, false);
      case STATE.BLOCK_SEQUENCE_FIRST_ENTRY:
        return this.parseBlockSequenceEntry(true);
      case STATE.BLOCK_SEQUENCE_ENTRY:
        return this.parseBlockSequenceEntry(false);
      case STATE.INDENTLESS_SEQUENCE_ENTRY:
        return this.parseIndentlessSequenceEntry();
      case STATE.BLOCK_MAPPING_FIRST_KEY:
        return this.parseBlockMappingKey(true);
      case STATE.BLOCK_MAPPING_KEY:
        return this.parseBlockMappingKey(false);
      case STATE.BLOCK_MAPPING_VALUE:
        return this.parseBlockMappingValue();
      case STATE.FLOW_SEQUENCE_FIRST_ENTRY:
        return this.parseFlowSequenceEntry(true);
      case STATE.FLOW_SEQUENCE_ENTRY:
        return this.parseFlowSequenceEntry(false);
      case STATE.FLOW_SEQUENCE_ENTRY_MAPPING_KEY:
        return this.parseFlowSequenceEntryMappingKey();
      case STATE.FLOW_SEQUENCE_ENTRY_MAPPING_VALUE:
        return this.parseFlowSequenceEntryMappingValue();
      case STATE.FLOW_SEQUENCE_ENTRY_MAPPING_END:
        return this.parseFlowSequenceEntryMappingEnd();
      case STATE.FLOW_MAPPING_FIRST_KEY:
        return this.parseFlowMappingKey(true);
      case STATE.FLOW_MAPPING_KEY:
        return this.parseFlowMappingKey(false);
      case STATE.FLOW_MAPPING_VALUE:
        return this.parseFlowMappingValue(false);
      case STATE.FLOW_MAPPING_EMPTY_VALUE:
        return this.parseFlowMappingValue(true);
      default:
        throw new Error('the stream is over');
    }
  }

  /**
   * Parse the stream start.
   * @returns {{type: string, mark: import('./yaml-scanner.js').Mark}} The event.
   */
  parseStreamStart() {
    const token = this.peekToken();
    if (token.type !== TOKEN.STREAM_START) {
      this.error('did not find expected <stream-start>', token.startMark);
    }
    this.state = STATE.IMPLICIT_DOCUMENT_START;
    this.skipToken();
    return { type: EVENT.STREAM_START, mark: token.startMark };
  }

  /**
   * Parse the start of a document.
   * @param {boolean} implicit - Whether the document may start implicitly.
   * @returns {{type: string}} The event.
   */
  parseDocumentStart(implicit) {
    let token = this.peekToken();
    if (!implicit) {
      while (token.type === TOKEN.DOCUMENT_END) {
        this.skipToken();
        token = this.peekToken();
      }
    }
    if (
      implicit &&
      token.type !== TOKEN.VERSION_DIRECTIVE &&
      token.type !== TOKEN.TAG_DIRECTIVE &&
      token.type !== TOKEN.DOCUMENT_START &&
      token.type !== TOKEN.STREAM_END
    ) {
      this.processDirectives(null);
      this.states.push(STATE.DOCUMENT_END);
      this.state = STATE.BLOCK_NODE;
      return {
        type: EVENT.DOCUMENT_START,
        mark: token.startMark,
        implicit: true,
      };
    }
    if (token.type !== TOKEN.STREAM_END) {
      const startMark = token.startMark;
      const directives = this.processDirectives({ version: null, tagDirectives: [] });
      token = this.peekToken();
      if (token.type !== TOKEN.DOCUMENT_START) {
        this.error('did not find expected <document start>', token.startMark);
      }
      this.states.push(STATE.DOCUMENT_END);
      this.state = STATE.DOCUMENT_CONTENT;
      const event = {
        type: EVENT.DOCUMENT_START,
        mark: startMark,
        endMark: token.endMark,
        implicit: false,
        major: directives.version ? directives.version.major : undefined,
        minor: directives.version ? directives.version.minor : undefined,
        tagDirectives: directives.tagDirectives,
      };
      this.skipToken();
      return event;
    }
    this.state = STATE.END;
    this.skipToken();
    return { type: EVENT.STREAM_END, mark: token.startMark, endMark: token.endMark };
  }

  /**
   * Parse the content of a document.
   * @returns {{type: string}} The event.
   */
  parseDocumentContent() {
    const token = this.peekToken();
    if (
      token.type === TOKEN.VERSION_DIRECTIVE ||
      token.type === TOKEN.TAG_DIRECTIVE ||
      token.type === TOKEN.DOCUMENT_START ||
      token.type === TOKEN.DOCUMENT_END ||
      token.type === TOKEN.STREAM_END
    ) {
      this.state = /** @type {string} */ (this.states.pop());
      return this.processEmptyScalar(token.startMark);
    }
    return this.parseNode(true, false);
  }

  /**
   * Parse the end of a document.
   * @returns {{type: string}} The event.
   */
  parseDocumentEnd() {
    const token = this.peekToken();
    let implicit = true;
    let endMark = token.startMark;
    const startMark = endMark;
    if (token.type === TOKEN.DOCUMENT_END) {
      endMark = token.endMark;
      this.skipToken();
      implicit = false;
    }
    this.tagDirectives = [];
    this.state = STATE.DOCUMENT_START;
    return { type: EVENT.DOCUMENT_END, mark: startMark, endMark, implicit };
  }

  /**
   * Parse a node.
   * @param {boolean} block - Whether a block collection is allowed.
   * @param {boolean} indentlessSequence - Whether an indentless sequence is
   * allowed.
   * @returns {{type: string}} The event.
   */
  parseNode(block, indentlessSequence) {
    let token = this.peekToken();
    if (token.type === TOKEN.ALIAS) {
      this.state = /** @type {string} */ (this.states.pop());
      const value = /** @type {{value?: string}} */ (token).value;
      this.skipToken();
      return { type: EVENT.ALIAS, mark: token.startMark, endMark: token.endMark, anchor: value };
    }
    let anchor = null;
    let tagHandle = null;
    let tagSuffix = null;
    let tagMark = { index: 0, line: 0, column: 0 };
    let startMark = token.startMark;
    let endMark = token.startMark;
    if (token.type === TOKEN.ANCHOR) {
      anchor = /** @type {{value?: string}} */ (token).value;
      startMark = token.startMark;
      endMark = token.endMark;
      this.skipToken();
      token = this.peekToken();
      if (token.type === TOKEN.TAG) {
        tagHandle = /** @type {{handle?: string}} */ (token).handle;
        tagSuffix = /** @type {{suffix?: string}} */ (token).suffix;
        tagMark = token.startMark;
        endMark = token.endMark;
        this.skipToken();
        token = this.peekToken();
      }
    } else if (token.type === TOKEN.TAG) {
      tagHandle = /** @type {{handle?: string}} */ (token).handle;
      tagSuffix = /** @type {{suffix?: string}} */ (token).suffix;
      tagMark = token.startMark;
      startMark = tagMark;
      endMark = token.endMark;
      this.skipToken();
      token = this.peekToken();
      if (token.type === TOKEN.ANCHOR) {
        anchor = /** @type {{value?: string}} */ (token).value;
        endMark = token.endMark;
        this.skipToken();
        token = this.peekToken();
      }
    }
    let tag = null;
    if (tagHandle !== null) {
      if (tagHandle === '') {
        tag = tagSuffix;
      } else {
        let found = null;
        for (const directive of this.tagDirectives) {
          if (directive.handle === tagHandle) {
            found = directive;
            break;
          }
        }
        if (found === null) {
          this.errorWithContext(
            'while parsing a node',
            startMark,
            'found undefined tag handle',
            tagMark,
          );
        }
        tag = found.prefix + tagSuffix;
      }
    }
    const implicit = tag === null || tag === '';
    if (indentlessSequence && token.type === TOKEN.BLOCK_ENTRY) {
      this.state = STATE.INDENTLESS_SEQUENCE_ENTRY;
      return {
        type: EVENT.SEQUENCE_START,
        mark: startMark,
        endMark: token.endMark,
        anchor,
        tag,
        implicit,
        collectionStyle: FLOW_STYLE.BLOCK_SEQUENCE,
      };
    }
    if (token.type === TOKEN.SCALAR) {
      let plainImplicit = false;
      let quotedImplicit = false;
      if (
        (/** @type {{style?: string}} */ (token).style === STYLE.PLAIN && tag === null) ||
        tag === '!'
      ) {
        plainImplicit = true;
      } else if (tag === null) {
        quotedImplicit = true;
      }
      this.state = /** @type {string} */ (this.states.pop());
      const event = {
        type: EVENT.SCALAR,
        mark: startMark,
        endMark: token.endMark,
        anchor,
        tag,
        value: /** @type {{value?: string}} */ (token).value,
        plainImplicit,
        quotedImplicit,
        style: /** @type {{style?: string}} */ (token).style,
      };
      this.skipToken();
      return event;
    }
    if (token.type === TOKEN.FLOW_SEQUENCE_START) {
      this.state = STATE.FLOW_SEQUENCE_FIRST_ENTRY;
      return {
        type: EVENT.SEQUENCE_START,
        mark: startMark,
        endMark: token.endMark,
        anchor,
        tag,
        implicit,
        collectionStyle: FLOW_STYLE.FLOW_SEQUENCE,
      };
    }
    if (token.type === TOKEN.FLOW_MAPPING_START) {
      this.state = STATE.FLOW_MAPPING_FIRST_KEY;
      return {
        type: EVENT.MAPPING_START,
        mark: startMark,
        endMark: token.endMark,
        anchor,
        tag,
        implicit,
        collectionStyle: FLOW_STYLE.FLOW_MAPPING,
      };
    }
    if (block && token.type === TOKEN.BLOCK_SEQUENCE_START) {
      this.state = STATE.BLOCK_SEQUENCE_FIRST_ENTRY;
      return {
        type: EVENT.SEQUENCE_START,
        mark: startMark,
        endMark: token.endMark,
        anchor,
        tag,
        implicit,
        collectionStyle: FLOW_STYLE.BLOCK_SEQUENCE,
      };
    }
    if (block && token.type === TOKEN.BLOCK_MAPPING_START) {
      this.state = STATE.BLOCK_MAPPING_FIRST_KEY;
      return {
        type: EVENT.MAPPING_START,
        mark: startMark,
        endMark: token.endMark,
        anchor,
        tag,
        implicit,
        collectionStyle: FLOW_STYLE.BLOCK_MAPPING,
      };
    }
    if (anchor !== null || tag !== null) {
      this.state = /** @type {string} */ (this.states.pop());
      return {
        type: EVENT.SCALAR,
        mark: startMark,
        endMark,
        anchor,
        tag,
        value: '',
        plainImplicit: implicit,
        quotedImplicit: false,
        style: STYLE.PLAIN,
      };
    }
    this.errorWithContext(
      block ? 'while parsing a block node' : 'while parsing a flow node',
      startMark,
      'did not find expected node content',
      token.startMark,
    );
    throw new Error('unreachable');
  }

  /**
   * Parse an entry of a block sequence.
   * @param {boolean} first - Whether this is the first entry.
   * @returns {{type: string}} The event.
   */
  parseBlockSequenceEntry(first) {
    if (first) {
      const token = this.peekToken();
      this.marks.push(token.startMark);
      this.skipToken();
    }
    let token = this.peekToken();
    if (token.type === TOKEN.BLOCK_ENTRY) {
      const mark = token.endMark;
      this.skipToken();
      token = this.peekToken();
      if (token.type !== TOKEN.BLOCK_ENTRY && token.type !== TOKEN.BLOCK_END) {
        this.states.push(STATE.BLOCK_SEQUENCE_ENTRY);
        return this.parseNode(true, false);
      }
      this.state = STATE.BLOCK_SEQUENCE_ENTRY;
      return this.processEmptyScalar(mark);
    }
    if (token.type === TOKEN.BLOCK_END) {
      this.state = /** @type {string} */ (this.states.pop());
      this.marks.pop();
      this.skipToken();
      return { type: EVENT.SEQUENCE_END, mark: token.startMark, endMark: token.endMark };
    }
    this.errorWithContext(
      'while parsing a block collection',
      /** @type {import('./yaml-scanner.js').Mark} */ (this.marks.pop()),
      "did not find expected '-' indicator",
      token.startMark,
    );
    throw new Error('unreachable');
  }

  /**
   * Parse an entry of an indentless sequence.
   * @returns {{type: string}} The event.
   */
  parseIndentlessSequenceEntry() {
    let token = this.peekToken();
    if (token.type === TOKEN.BLOCK_ENTRY) {
      const mark = token.endMark;
      this.skipToken();
      token = this.peekToken();
      if (
        token.type !== TOKEN.BLOCK_ENTRY &&
        token.type !== TOKEN.KEY &&
        token.type !== TOKEN.VALUE &&
        token.type !== TOKEN.BLOCK_END
      ) {
        this.states.push(STATE.INDENTLESS_SEQUENCE_ENTRY);
        return this.parseNode(true, false);
      }
      this.state = STATE.INDENTLESS_SEQUENCE_ENTRY;
      return this.processEmptyScalar(mark);
    }
    this.state = /** @type {string} */ (this.states.pop());
    return { type: EVENT.SEQUENCE_END, mark: token.startMark, endMark: token.startMark };
  }

  /**
   * Parse a key of a block mapping.
   * @param {boolean} first - Whether this is the first key.
   * @returns {{type: string}} The event.
   */
  parseBlockMappingKey(first) {
    if (first) {
      const token = this.peekToken();
      this.marks.push(token.startMark);
      this.skipToken();
    }
    let token = this.peekToken();
    if (token.type === TOKEN.KEY) {
      const mark = token.endMark;
      this.skipToken();
      token = this.peekToken();
      if (token.type !== TOKEN.KEY && token.type !== TOKEN.VALUE && token.type !== TOKEN.BLOCK_END) {
        this.states.push(STATE.BLOCK_MAPPING_VALUE);
        return this.parseNode(true, true);
      }
      this.state = STATE.BLOCK_MAPPING_VALUE;
      return this.processEmptyScalar(mark);
    }
    if (token.type === TOKEN.BLOCK_END) {
      this.state = /** @type {string} */ (this.states.pop());
      this.marks.pop();
      this.skipToken();
      return { type: EVENT.MAPPING_END, mark: token.startMark, endMark: token.endMark };
    }
    this.errorWithContext(
      'while parsing a block mapping',
      /** @type {import('./yaml-scanner.js').Mark} */ (this.marks.pop()),
      'did not find expected key',
      token.startMark,
    );
    throw new Error('unreachable');
  }

  /**
   * Parse a value of a block mapping.
   * @returns {{type: string}} The event.
   */
  parseBlockMappingValue() {
    let token = this.peekToken();
    if (token.type === TOKEN.VALUE) {
      const mark = token.endMark;
      this.skipToken();
      token = this.peekToken();
      if (token.type !== TOKEN.KEY && token.type !== TOKEN.VALUE && token.type !== TOKEN.BLOCK_END) {
        this.states.push(STATE.BLOCK_MAPPING_KEY);
        return this.parseNode(true, true);
      }
      this.state = STATE.BLOCK_MAPPING_KEY;
      return this.processEmptyScalar(mark);
    }
    this.state = STATE.BLOCK_MAPPING_KEY;
    return this.processEmptyScalar(token.startMark);
  }

  /**
   * Parse an entry of a flow sequence.
   * @param {boolean} first - Whether this is the first entry.
   * @returns {{type: string}} The event.
   */
  parseFlowSequenceEntry(first) {
    if (first) {
      const token = this.peekToken();
      this.marks.push(token.startMark);
      this.skipToken();
    }
    let token = this.peekToken();
    if (token.type !== TOKEN.FLOW_SEQUENCE_END) {
      if (!first) {
        if (token.type === TOKEN.FLOW_ENTRY) {
          this.skipToken();
          token = this.peekToken();
        } else {
          this.errorWithContext(
            'while parsing a flow sequence',
            /** @type {import('./yaml-scanner.js').Mark} */ (this.marks.pop()),
            "did not find expected ',' or ']'",
            token.startMark,
          );
        }
      }
      if (token.type === TOKEN.KEY) {
        this.state = STATE.FLOW_SEQUENCE_ENTRY_MAPPING_KEY;
        const event = {
          type: EVENT.MAPPING_START,
          mark: token.startMark,
          endMark: token.endMark,
          anchor: null,
          tag: null,
          implicit: true,
          collectionStyle: FLOW_STYLE.FLOW_MAPPING,
        };
        this.skipToken();
        return event;
      }
      if (token.type !== TOKEN.FLOW_SEQUENCE_END) {
        this.states.push(STATE.FLOW_SEQUENCE_ENTRY);
        return this.parseNode(false, false);
      }
    }
    this.state = /** @type {string} */ (this.states.pop());
    this.marks.pop();
    this.skipToken();
    return { type: EVENT.SEQUENCE_END, mark: token.startMark, endMark: token.endMark };
  }

  /**
   * Parse the key of a single-pair mapping in a flow sequence.
   * @returns {{type: string}} The event.
   */
  parseFlowSequenceEntryMappingKey() {
    const token = this.peekToken();
    if (
      token.type !== TOKEN.VALUE &&
      token.type !== TOKEN.FLOW_ENTRY &&
      token.type !== TOKEN.FLOW_SEQUENCE_END
    ) {
      this.states.push(STATE.FLOW_SEQUENCE_ENTRY_MAPPING_VALUE);
      return this.parseNode(false, false);
    }
    const mark = token.endMark;
    this.skipToken();
    this.state = STATE.FLOW_SEQUENCE_ENTRY_MAPPING_VALUE;
    return this.processEmptyScalar(mark);
  }

  /**
   * Parse the value of a single-pair mapping in a flow sequence.
   * @returns {{type: string}} The event.
   */
  parseFlowSequenceEntryMappingValue() {
    let token = this.peekToken();
    if (token.type === TOKEN.VALUE) {
      this.skipToken();
      token = this.peekToken();
      if (token.type !== TOKEN.FLOW_ENTRY && token.type !== TOKEN.FLOW_SEQUENCE_END) {
        this.states.push(STATE.FLOW_SEQUENCE_ENTRY_MAPPING_END);
        return this.parseNode(false, false);
      }
    }
    this.state = STATE.FLOW_SEQUENCE_ENTRY_MAPPING_END;
    return this.processEmptyScalar(token.startMark);
  }

  /**
   * Parse the end of a single-pair mapping in a flow sequence.
   * @returns {{type: string}} The event.
   */
  parseFlowSequenceEntryMappingEnd() {
    const token = this.peekToken();
    this.state = STATE.FLOW_SEQUENCE_ENTRY;
    return { type: EVENT.MAPPING_END, mark: token.startMark, endMark: token.startMark };
  }

  /**
   * Parse a key of a flow mapping.
   * @param {boolean} first - Whether this is the first key.
   * @returns {{type: string}} The event.
   */
  parseFlowMappingKey(first) {
    if (first) {
      const token = this.peekToken();
      this.marks.push(token.startMark);
      this.skipToken();
    }
    let token = this.peekToken();
    if (token.type !== TOKEN.FLOW_MAPPING_END) {
      if (!first) {
        if (token.type === TOKEN.FLOW_ENTRY) {
          this.skipToken();
          token = this.peekToken();
        } else {
          this.errorWithContext(
            'while parsing a flow mapping',
            /** @type {import('./yaml-scanner.js').Mark} */ (this.marks.pop()),
            "did not find expected ',' or '}'",
            token.startMark,
          );
        }
      }
      if (token.type === TOKEN.KEY) {
        this.skipToken();
        token = this.peekToken();
        if (
          token.type !== TOKEN.VALUE &&
          token.type !== TOKEN.FLOW_ENTRY &&
          token.type !== TOKEN.FLOW_MAPPING_END
        ) {
          this.states.push(STATE.FLOW_MAPPING_VALUE);
          return this.parseNode(false, false);
        }
        this.state = STATE.FLOW_MAPPING_VALUE;
        return this.processEmptyScalar(token.startMark);
      }
      if (token.type !== TOKEN.FLOW_MAPPING_END) {
        this.states.push(STATE.FLOW_MAPPING_EMPTY_VALUE);
        return this.parseNode(false, false);
      }
    }
    this.state = /** @type {string} */ (this.states.pop());
    this.marks.pop();
    this.skipToken();
    return { type: EVENT.MAPPING_END, mark: token.startMark, endMark: token.endMark };
  }

  /**
   * Parse a value of a flow mapping.
   * @param {boolean} empty - Whether the key had no value.
   * @returns {{type: string}} The event.
   */
  parseFlowMappingValue(empty) {
    let token = this.peekToken();
    if (empty) {
      this.state = STATE.FLOW_MAPPING_KEY;
      return this.processEmptyScalar(token.startMark);
    }
    if (token.type === TOKEN.VALUE) {
      this.skipToken();
      token = this.peekToken();
      if (token.type !== TOKEN.FLOW_ENTRY && token.type !== TOKEN.FLOW_MAPPING_END) {
        this.states.push(STATE.FLOW_MAPPING_KEY);
        return this.parseNode(false, false);
      }
    }
    this.state = STATE.FLOW_MAPPING_KEY;
    return this.processEmptyScalar(token.startMark);
  }

  /**
   * Parse an empty scalar.
   * @param {import('./yaml-scanner.js').Mark} mark - The mark to report.
   * @returns {{type: string}} The event.
   */
  processEmptyScalar(mark) {
    return {
      type: EVENT.SCALAR,
      mark,
      endMark: mark,
      anchor: null,
      tag: null,
      value: '',
      plainImplicit: true,
      quotedImplicit: false,
      style: STYLE.PLAIN,
    };
  }

  /**
   * Process the directives before a document.
   * @param {{version: {major: number, minor: number} | null,
   *          tagDirectives: Array.<{handle: string, prefix: string}>} | null} out
   * - Where to store the directives, or null to check them only.
   * @returns {{version: {major: number, minor: number} | null,
   *           tagDirectives: Array.<{handle: string, prefix: string}>}} The
   * directives.
   */
  processDirectives(out) {
    let version = null;
    const tagDirectives = [];
    let token = this.peekToken();
    while (token.type === TOKEN.VERSION_DIRECTIVE || token.type === TOKEN.TAG_DIRECTIVE) {
      if (token.type === TOKEN.VERSION_DIRECTIVE) {
        if (version !== null) {
          this.error('found duplicate %YAML directive', token.startMark);
        }
        const major = /** @type {{major?: number}} */ (token).major;
        const minor = /** @type {{minor?: number}} */ (token).minor;
        if (major !== 1 || (minor !== 1 && minor !== 2)) {
          this.error('found incompatible YAML document', token.startMark);
        }
        version = { major, minor };
      } else {
        const handle = /** @type {{handle?: string}} */ (token).handle;
        const prefix = /** @type {{prefix?: string}} */ (token).prefix;
        this.appendTagDirective({ handle, prefix }, false, token.startMark);
        tagDirectives.push({ handle, prefix });
      }
      this.skipToken();
      token = this.peekToken();
    }
    for (const directive of DEFAULT_TAG_DIRECTIVES) {
      this.appendTagDirective(directive, true, token.startMark);
    }
    if (out === null) {
      return { version: null, tagDirectives: [] };
    }
    return { version, tagDirectives };
  }

  /**
   * Add a tag directive, checking for duplicates.
   * @param {{handle: string, prefix: string}} value - The directive.
   * @param {boolean} allowDuplicates - Whether duplicates are allowed.
   * @param {import('./yaml-scanner.js').Mark} mark - The mark to report.
   * @returns {void}
   */
  appendTagDirective(value, allowDuplicates, mark) {
    for (const directive of this.tagDirectives) {
      if (directive.handle === value.handle) {
        if (allowDuplicates) {
          return;
        }
        this.error('found duplicate %TAG directive', mark);
      }
    }
    this.tagDirectives.push({ handle: value.handle, prefix: value.prefix });
  }
}
