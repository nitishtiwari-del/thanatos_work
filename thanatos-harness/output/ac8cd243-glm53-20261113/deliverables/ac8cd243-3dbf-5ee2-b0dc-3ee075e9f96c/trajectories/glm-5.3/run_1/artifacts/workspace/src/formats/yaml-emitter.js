/**
 * A port of libyaml's emitter, as the `unsafe-libyaml` crate transliterates
 * it for `serde_yaml`.
 *
 * The emitter turns a stream of YAML events into text, tracking indentation,
 * whitespace and scalar styles exactly like libyaml does.
 * @module yaml-emitter
 */

/**
 * The styles a scalar can be written in.
 * @enum {string}
 */
export const ScalarStyle = {
  ANY: 'ANY',
  PLAIN: 'PLAIN',
  SINGLE_QUOTED: 'SINGLE_QUOTED',
  DOUBLE_QUOTED: 'DOUBLE_QUOTED',
  LITERAL: 'LITERAL',
  FOLDED: 'FOLDED',
};

/**
 * The kinds of event.
 * @enum {string}
 */
export const EventType = {
  STREAM_START: 'STREAM_START',
  STREAM_END: 'STREAM_END',
  DOCUMENT_START: 'DOCUMENT_START',
  DOCUMENT_END: 'DOCUMENT_END',
  SCALAR: 'SCALAR',
  SEQUENCE_START: 'SEQUENCE_START',
  SEQUENCE_END: 'SEQUENCE_END',
  MAPPING_START: 'MAPPING_START',
  MAPPING_END: 'MAPPING_END',
};

/**
 * An event of the stream.
 * @typedef {{type: string}} Event
 * @property {ScalarData} [scalar] The data of a scalar event.
 * @property {boolean} [implicit] Whether a collection is implicit.
 * @property {string} [style] The style of a collection.
 * @property {string} [tag] The tag of a scalar or collection.
 * @property {boolean} [plainImplicit] Whether a scalar's tag may be omitted
 * for a plain style.
 * @property {boolean} [quotedImplicit] Whether a scalar's tag may be omitted
 * for a quoted style.
 */

/**
 * The data of a scalar event.
 * @typedef {Object} ScalarData
 * @property {string} value The scalar text.
 * @property {string} style The style to write it in.
 */

/** The emitter states, named as libyaml names them. */
const STATE = {
  STREAM_START: 'STREAM_START',
  FIRST_DOCUMENT_START: 'FIRST_DOCUMENT_START',
  DOCUMENT_START: 'DOCUMENT_START',
  DOCUMENT_CONTENT: 'DOCUMENT_CONTENT',
  DOCUMENT_END: 'DOCUMENT_END',
  FLOW_SEQUENCE_FIRST_ITEM: 'FLOW_SEQUENCE_FIRST_ITEM',
  FLOW_SEQUENCE_ITEM: 'FLOW_SEQUENCE_ITEM',
  FLOW_MAPPING_FIRST_KEY: 'FLOW_MAPPING_FIRST_KEY',
  FLOW_MAPPING_KEY: 'FLOW_MAPPING_KEY',
  FLOW_MAPPING_SIMPLE_VALUE: 'FLOW_MAPPING_SIMPLE_VALUE',
  FLOW_MAPPING_VALUE: 'FLOW_MAPPING_VALUE',
  BLOCK_SEQUENCE_FIRST_ITEM: 'BLOCK_SEQUENCE_FIRST_ITEM',
  BLOCK_SEQUENCE_ITEM: 'BLOCK_SEQUENCE_ITEM',
  BLOCK_MAPPING_FIRST_KEY: 'BLOCK_MAPPING_FIRST_KEY',
  BLOCK_MAPPING_KEY: 'BLOCK_MAPPING_KEY',
  BLOCK_MAPPING_SIMPLE_VALUE: 'BLOCK_MAPPING_SIMPLE_VALUE',
  BLOCK_MAPPING_VALUE: 'BLOCK_MAPPING_VALUE',
  END: 'END',
};

/**
 * The error the emitter reports, mirroring libyaml's emitter problem.
 */
export class EmitterError extends Error {}

/**
 * Whether a character is printable the way libyaml's `IS_PRINTABLE` says.
 * @param {number} c - The character.
 * @returns {boolean} True for a printable character.
 */
function isPrintable(c) {
  return (
    c === 0x0a ||
    (c >= 0x20 && c <= 0x7e) ||
    (c >= 0xa0 && c <= 0xd7ff) ||
    (c >= 0xe000 && c <= 0xfffd && c !== 0xfeff) ||
    (c >= 0x10000 && c <= 0x10ffff)
  );
}

/**
 * Whether a character is a line break the way libyaml's `IS_BREAK` says.
 * @param {number} c - The character.
 * @returns {boolean} True for a break.
 */
function isBreak(c) {
  return c === 0x0d || c === 0x0a || c === 0x85 || c === 0x2028 || c === 0x2029;
}

/**
 * Whether a character is a space or a tab.
 * @param {number} c - The character.
 * @returns {boolean} True for a blank.
 */
function isBlank(c) {
  return c === 0x20 || c === 0x09;
}

/**
 * Whether a character is a blank, a break or the end of the stream.
 * @param {number} c - The character.
 * @returns {boolean} True for a blank or break.
 */
function isBlankz(c) {
  return isBlank(c) || isBreak(c) || c === 0;
}

/**
 * Whether a character is alphanumerical the way libyaml's `IS_ALPHA` says.
 * @param {number} c - The character.
 * @returns {boolean} True for an alphanumerical character.
 */
function isAlpha(c) {
  return (
    (c >= 0x30 && c <= 0x39) ||
    (c >= 0x41 && c <= 0x5a) ||
    (c >= 0x61 && c <= 0x7a) ||
    c === 0x5f ||
    c === 0x2d
  );
}

/**
 * The emitter, a port of libyaml's `yaml_emitter_t`.
 */
export class Emitter {
  /**
   * Create an emitter.
   */
  constructor() {
    /** @type {number[]} The characters written but not flushed. */
    this.buffer = [];
    /** @type {Event[]} The events waiting to be emitted. */
    this.events = [];
    /** @type {Event | null} The event being analysed. */
    this.event = null;
    this.state = STATE.STREAM_START;
    /** @type {string[]} The states to return to. */
    this.states = [];
    /** @type {number[]} The indentation stack. */
    this.indents = [];
    /** @type {{handle: string | null, prefix: string}[]} The tag directives. */
    this.tagDirectives = [];
    this.indent = -1;
    this.flowLevel = 0;
    this.rootContext = false;
    this.sequenceContext = false;
    this.mappingContext = false;
    this.simpleKeyContext = false;
    this.line = 0;
    this.column = 0;
    this.whitespace = true;
    this.indention = true;
    this.openEnded = 0;
    /** @type {number} The width at which lines are wrapped; `serde_yaml` disables it. */
    this.bestWidth = 0x7fffffff;
    this.bestIndent = 2;
    this.canonical = false;
    this.unicode = true;
    /** @type {{anchor: string | null, length: number, alias: boolean}} */
    this.anchorData = { anchor: null, length: 0, alias: false };
    /** @type {{handle: string | null, handleLength: number, suffix: string | null, suffixLength: number}} */
    this.tagData = { handle: null, handleLength: 0, suffix: null, suffixLength: 0 };
    /** @type {{value: number[] | null, length: number, multiline: boolean, flowPlainAllowed: boolean,
     *          blockPlainAllowed: boolean, singleQuotedAllowed: boolean, blockAllowed: boolean, style: string}} */
    this.scalarData = {
      value: null,
      length: 0,
      multiline: false,
      flowPlainAllowed: true,
      blockPlainAllowed: true,
      singleQuotedAllowed: true,
      blockAllowed: true,
      style: ScalarStyle.ANY,
    };
    /** @type {string} The problem of the last failure. */
    this.problem = '';
    /** @type {number[]} The finished output. */
    this.output = [];
  }

  /**
   * Emit an event, writing whatever is ready to be written.
   * @param {Event} event - The event to emit.
   * @returns {void}
   * @throws {EmitterError} When the stream of events is invalid.
   */
  emit(event) {
    this.events.push(event);
    while (!this.needMoreEvents()) {
      this.event = this.events[0];
      this.analyzeEvent(this.event);
      this.stateMachine(this.event);
      this.events.shift();
    }
  }

  /**
   * The text written so far, flushing what is left in the buffer.
   * @returns {string} The output.
   * @throws {EmitterError} When flushing fails.
   */
  flushToString() {
    this.flush();
    return String.fromCodePoint(...this.output);
  }

  /**
   * Write the buffered characters to the output.
   * @returns {void}
   */
  flush() {
    if (this.buffer.length > 0) {
      for (const c of this.buffer) {
        this.output.push(c);
      }
      this.buffer = [];
    }
  }

  /**
   * Whether the emitter needs another event before it can write.
   * @returns {boolean} True when another event is needed.
   */
  needMoreEvents() {
    if (this.events.length === 0) {
      return true;
    }
    let accumulate = 0;
    switch (this.events[0].type) {
      case EventType.DOCUMENT_START:
        accumulate = 1;
        break;
      case EventType.SEQUENCE_START:
        accumulate = 2;
        break;
      case EventType.MAPPING_START:
        accumulate = 3;
        break;
      default:
        return false;
    }
    if (this.events.length - 0 > accumulate) {
      return false;
    }
    let level = 0;
    for (const event of this.events) {
      switch (event.type) {
        case EventType.STREAM_START:
        case EventType.DOCUMENT_START:
        case EventType.SEQUENCE_START:
        case EventType.MAPPING_START:
          level += 1;
          break;
        case EventType.STREAM_END:
        case EventType.DOCUMENT_END:
        case EventType.SEQUENCE_END:
        case EventType.MAPPING_END:
          level -= 1;
          break;
        default:
      }
      if (level === 0) {
        return false;
      }
    }
    return true;
  }

  /**
   * Fail with an emitter problem.
   * @param {string} problem - The problem to report.
   * @returns {void}
   */
  fail(problem) {
    this.problem = problem;
    throw new EmitterError(problem);
  }

  /**
   * Write one character.
   * @param {number} c - The character.
   * @returns {void}
   */
  put(c) {
    this.buffer.push(c);
    this.column += 1;
  }

  /**
   * Write a line break.
   * @returns {void}
   */
  putBreak() {
    this.buffer.push(0x0a);
    this.column = 0;
    this.line += 1;
  }

  /**
   * Write a character without changing the column tracking.
   * @param {number} c - The character.
   * @returns {void}
   */
  write(c) {
    this.buffer.push(c);
    this.column += 1;
  }

  /**
   * Write a line break from the scalar text.
   * @param {number} c - The character.
   * @returns {void}
   */
  writeBreak(c) {
    if (c === 0x0a) {
      this.putBreak();
    } else {
      this.buffer.push(c);
      this.column = 0;
      this.line += 1;
    }
  }

  /**
   * Append a tag directive.
   * @param {{handle: string, prefix: string}} value - The directive.
   * @param {boolean} allowDuplicates - Whether duplicates are allowed.
   * @returns {void}
   */
  appendTagDirective(value, allowDuplicates) {
    for (const directive of this.tagDirectives) {
      if (directive.handle === value.handle) {
        if (allowDuplicates) {
          return;
        }
        this.fail('duplicate %TAG directive');
      }
    }
    this.tagDirectives.push({ handle: value.handle, prefix: value.prefix });
  }

  /**
   * Increase the indentation, saving the previous one.
   * @param {boolean} flow - Whether the indentation is inside a flow collection.
   * @param {boolean} indentless - Whether the indentation should not increase.
   * @returns {void}
   */
  increaseIndent(flow, indentless) {
    this.indents.push(this.indent);
    if (this.indent < 0) {
      this.indent = flow ? this.bestIndent : 0;
    } else if (!indentless) {
      this.indent += this.bestIndent;
    }
  }

  /**
   * Run the state machine for an event.
   * @param {Event} event - The event.
   * @returns {void}
   */
  stateMachine(event) {
    switch (this.state) {
      case STATE.STREAM_START:
        return this.emitStreamStart(event);
      case STATE.FIRST_DOCUMENT_START:
        return this.emitDocumentStart(event, true);
      case STATE.DOCUMENT_START:
        return this.emitDocumentStart(event, false);
      case STATE.DOCUMENT_CONTENT:
        return this.emitDocumentContent(event);
      case STATE.DOCUMENT_END:
        return this.emitDocumentEnd(event);
      case STATE.FLOW_SEQUENCE_FIRST_ITEM:
        return this.emitFlowSequenceItem(event, true);
      case STATE.FLOW_SEQUENCE_ITEM:
        return this.emitFlowSequenceItem(event, false);
      case STATE.FLOW_MAPPING_FIRST_KEY:
        return this.emitFlowMappingKey(event, true);
      case STATE.FLOW_MAPPING_KEY:
        return this.emitFlowMappingKey(event, false);
      case STATE.FLOW_MAPPING_SIMPLE_VALUE:
        return this.emitFlowMappingValue(event, true);
      case STATE.FLOW_MAPPING_VALUE:
        return this.emitFlowMappingValue(event, false);
      case STATE.BLOCK_SEQUENCE_FIRST_ITEM:
        return this.emitBlockSequenceItem(event, true);
      case STATE.BLOCK_SEQUENCE_ITEM:
        return this.emitBlockSequenceItem(event, false);
      case STATE.BLOCK_MAPPING_FIRST_KEY:
        return this.emitBlockMappingKey(event, true);
      case STATE.BLOCK_MAPPING_KEY:
        return this.emitBlockMappingKey(event, false);
      case STATE.BLOCK_MAPPING_SIMPLE_VALUE:
        return this.emitBlockMappingValue(event, true);
      case STATE.BLOCK_MAPPING_VALUE:
        return this.emitBlockMappingValue(event, false);
      default:
        this.fail('expected nothing after STREAM-END');
    }
  }

  /**
   * Emit the stream start.
   * @param {Event} event - The event.
   * @returns {void}
   */
  emitStreamStart(event) {
    this.openEnded = 0;
    if (event.type !== EventType.STREAM_START) {
      this.fail('expected STREAM-START');
    }
    this.indent = -1;
    this.line = 0;
    this.column = 0;
    this.whitespace = true;
    this.indention = true;
    this.state = STATE.FIRST_DOCUMENT_START;
  }

  /**
   * Emit a document start.
   * @param {Event} event - The event.
   * @param {boolean} first - Whether this is the first document.
   * @returns {void}
   */
  emitDocumentStart(event, first) {
    if (event.type === EventType.DOCUMENT_START) {
      for (const directive of DEFAULT_TAG_DIRECTIVES) {
        this.appendTagDirective(directive, true);
      }
      let implicit = event.implicit;
      if (!first || this.canonical) {
        implicit = false;
      }
      this.openEnded = 0;
      if (this.checkEmptyDocument()) {
        implicit = false;
      }
      if (!implicit) {
        this.writeIndent();
        this.writeIndicator('---', true, false, false);
        if (this.canonical) {
          this.writeIndent();
        }
      }
      this.state = STATE.DOCUMENT_CONTENT;
      return;
    }
    if (event.type === EventType.STREAM_END) {
      if (this.openEnded === 2) {
        this.writeIndicator('...', true, false, false);
        this.openEnded = 0;
        this.writeIndent();
      }
      this.flush();
      this.state = STATE.END;
      return;
    }
    this.fail('expected DOCUMENT-START or STREAM-END');
  }

  /**
   * Emit the content of a document.
   * @param {Event} event - The event.
   * @returns {void}
   */
  emitDocumentContent(event) {
    this.states.push(STATE.DOCUMENT_END);
    this.emitNode(event, true, false, false, false);
  }

  /**
   * Emit the end of a document.
   * @param {Event} event - The event.
   * @returns {void}
   */
  emitDocumentEnd(event) {
    if (event.type !== EventType.DOCUMENT_END) {
      this.fail('expected DOCUMENT-END');
    }
    this.writeIndent();
    if (event.implicit) {
      this.openEnded = this.openEnded === 0 ? 1 : this.openEnded;
    } else {
      this.writeIndicator('...', true, false, false);
      this.openEnded = 0;
      this.writeIndent();
    }
    this.flush();
    this.state = STATE.DOCUMENT_START;
    this.tagDirectives = [];
  }

  /**
   * Emit an item of a flow sequence.
   * @param {Event} event - The event.
   * @param {boolean} first - Whether this is the first item.
   * @returns {void}
   */
  emitFlowSequenceItem(event, first) {
    if (first) {
      this.writeIndicator('[', true, true, false);
      this.increaseIndent(true, false);
      this.flowLevel += 1;
    }
    if (event.type === EventType.SEQUENCE_END) {
      this.flowLevel -= 1;
      this.indent = this.indents.pop();
      if (this.canonical && !first) {
        this.writeIndicator(',', false, false, false);
        this.writeIndent();
      }
      this.writeIndicator(']', false, false, false);
      this.state = this.states.pop();
      return;
    }
    if (!first) {
      this.writeIndicator(',', false, false, false);
    }
    if (this.canonical || this.column > this.bestWidth) {
      this.writeIndent();
    }
    this.states.push(STATE.FLOW_SEQUENCE_ITEM);
    this.emitNode(event, false, true, false, false);
  }

  /**
   * Emit a key of a flow mapping.
   * @param {Event} event - The event.
   * @param {boolean} first - Whether this is the first key.
   * @returns {void}
   */
  emitFlowMappingKey(event, first) {
    if (first) {
      this.writeIndicator('{', true, true, false);
      this.increaseIndent(true, false);
      this.flowLevel += 1;
    }
    if (event.type === EventType.MAPPING_END) {
      this.flowLevel -= 1;
      this.indent = this.indents.pop();
      if (this.canonical && !first) {
        this.writeIndicator(',', false, false, false);
        this.writeIndent();
      }
      this.writeIndicator('}', false, false, false);
      this.state = this.states.pop();
      return;
    }
    if (!first) {
      this.writeIndicator(',', false, false, false);
    }
    if (this.canonical || this.column > this.bestWidth) {
      this.writeIndent();
    }
    if (!this.canonical && this.checkSimpleKey()) {
      this.states.push(STATE.FLOW_MAPPING_SIMPLE_VALUE);
      this.emitNode(event, false, false, true, true);
    } else {
      this.writeIndicator('?', true, false, false);
      this.states.push(STATE.FLOW_MAPPING_VALUE);
      this.emitNode(event, false, false, true, false);
    }
  }

  /**
   * Emit a value of a flow mapping.
   * @param {Event} event - The event.
   * @param {boolean} simple - Whether the key was simple.
   * @returns {void}
   */
  emitFlowMappingValue(event, simple) {
    if (simple) {
      this.writeIndicator(':', false, false, false);
    } else {
      if (this.canonical || this.column > this.bestWidth) {
        this.writeIndent();
      }
      this.writeIndicator(':', true, false, false);
    }
    this.states.push(STATE.FLOW_MAPPING_KEY);
    this.emitNode(event, false, false, true, false);
  }

  /**
   * Emit an item of a block sequence.
   * @param {Event} event - The event.
   * @param {boolean} first - Whether this is the first item.
   * @returns {void}
   */
  emitBlockSequenceItem(event, first) {
    if (first) {
      this.increaseIndent(false, this.mappingContext && !this.indention);
    }
    if (event.type === EventType.SEQUENCE_END) {
      this.indent = this.indents.pop();
      this.state = this.states.pop();
      return;
    }
    this.writeIndent();
    this.writeIndicator('-', true, false, true);
    this.states.push(STATE.BLOCK_SEQUENCE_ITEM);
    this.emitNode(event, false, true, false, false);
  }

  /**
   * Emit a key of a block mapping.
   * @param {Event} event - The event.
   * @param {boolean} first - Whether this is the first key.
   * @returns {void}
   */
  emitBlockMappingKey(event, first) {
    if (first) {
      this.increaseIndent(false, false);
    }
    if (event.type === EventType.MAPPING_END) {
      this.indent = this.indents.pop();
      this.state = this.states.pop();
      return;
    }
    this.writeIndent();
    if (this.checkSimpleKey()) {
      this.states.push(STATE.BLOCK_MAPPING_SIMPLE_VALUE);
      this.emitNode(event, false, false, true, true);
    } else {
      this.writeIndicator('?', true, false, true);
      this.states.push(STATE.BLOCK_MAPPING_VALUE);
      this.emitNode(event, false, false, true, false);
    }
  }

  /**
   * Emit a value of a block mapping.
   * @param {Event} event - The event.
   * @param {boolean} simple - Whether the key was simple.
   * @returns {void}
   */
  emitBlockMappingValue(event, simple) {
    if (simple) {
      this.writeIndicator(':', false, false, false);
    } else {
      this.writeIndent();
      this.writeIndicator(':', true, false, true);
    }
    this.states.push(STATE.BLOCK_MAPPING_KEY);
    this.emitNode(event, false, false, true, false);
  }

  /**
   * Emit a node, remembering the context it appears in.
   * @param {Event} event - The event.
   * @param {boolean} root - Whether the node is the document root.
   * @param {boolean} sequence - Whether the node is in a sequence.
   * @param {boolean} mapping - Whether the node is in a mapping.
   * @param {boolean} simpleKey - Whether the node is a simple key.
   * @returns {void}
   */
  emitNode(event, root, sequence, mapping, simpleKey) {
    this.rootContext = root;
    this.sequenceContext = sequence;
    this.mappingContext = mapping;
    this.simpleKeyContext = simpleKey;
    switch (event.type) {
      case EventType.SCALAR:
        return this.emitScalar(event);
      case EventType.SEQUENCE_START:
        return this.emitSequenceStart(event);
      case EventType.MAPPING_START:
        return this.emitMappingStart(event);
      default:
        this.fail('expected SCALAR, SEQUENCE-START, MAPPING-START, or ALIAS');
    }
  }

  /**
   * Emit a scalar.
   * @param {Event} event - The event.
   * @returns {void}
   */
  emitScalar(event) {
    this.selectScalarStyle(event);
    this.increaseIndent(true, false);
    this.processScalar();
    this.indent = this.indents.pop();
    this.state = this.states.pop();
  }

  /**
   * Emit the start of a sequence.
   * @param {Event} event - The event.
   * @returns {void}
   */
  emitSequenceStart(event) {
    if (
      this.flowLevel !== 0 ||
      this.canonical ||
      event.style === 'FLOW_SEQUENCE_STYLE' ||
      this.checkEmptySequence()
    ) {
      this.state = STATE.FLOW_SEQUENCE_FIRST_ITEM;
    } else {
      this.state = STATE.BLOCK_SEQUENCE_FIRST_ITEM;
    }
  }

  /**
   * Emit the start of a mapping.
   * @param {Event} event - The event.
   * @returns {void}
   */
  emitMappingStart(event) {
    if (
      this.flowLevel !== 0 ||
      this.canonical ||
      event.style === 'FLOW_MAPPING_STYLE' ||
      this.checkEmptyMapping()
    ) {
      this.state = STATE.FLOW_MAPPING_FIRST_KEY;
    } else {
      this.state = STATE.BLOCK_MAPPING_FIRST_KEY;
    }
  }

  /**
   * Whether the document is empty; libyaml always answers no.
   * @returns {boolean} Always false.
   */
  checkEmptyDocument() {
    return false;
  }

  /**
   * Whether the next events are an empty sequence.
   * @returns {boolean} True for an empty sequence.
   */
  checkEmptySequence() {
    return (
      this.events.length >= 2 &&
      this.events[0].type === EventType.SEQUENCE_START &&
      this.events[1].type === EventType.SEQUENCE_END
    );
  }

  /**
   * Whether the next events are an empty mapping.
   * @returns {boolean} True for an empty mapping.
   */
  checkEmptyMapping() {
    return (
      this.events.length >= 2 &&
      this.events[0].type === EventType.MAPPING_START &&
      this.events[1].type === EventType.MAPPING_END
    );
  }

  /**
   * Whether the current event can be a simple key.
   * @returns {boolean} True for a simple key.
   */
  checkSimpleKey() {
    const event = this.event;
    let length = 0;
    switch (event.type) {
      case EventType.SCALAR:
        if (this.scalarData.multiline) {
          return false;
        }
        length +=
          this.anchorData.length +
          this.tagData.handleLength +
          this.tagData.suffixLength +
          this.scalarData.length;
        break;
      case EventType.SEQUENCE_START:
        if (!this.checkEmptySequence()) {
          return false;
        }
        length += this.anchorData.length + this.tagData.handleLength + this.tagData.suffixLength;
        break;
      case EventType.MAPPING_START:
        if (!this.checkEmptyMapping()) {
          return false;
        }
        length += this.anchorData.length + this.tagData.handleLength + this.tagData.suffixLength;
        break;
      default:
        return false;
    }
    return length <= 128;
  }

  /**
   * Choose the style a scalar is written in.
   * @param {Event} event - The scalar event.
   * @returns {void}
   */
  selectScalarStyle(event) {
    const scalar = /** @type {ScalarData} */ (event.scalar);
    let style = scalar.style;
    const noTag = this.tagData.handle === null && this.tagData.suffix === null;
    if (noTag && !event.plainImplicit && !event.quotedImplicit) {
      this.fail('neither tag nor implicit flags are specified');
    }
    if (style === ScalarStyle.ANY) {
      style = ScalarStyle.PLAIN;
    }
    if (this.canonical) {
      style = ScalarStyle.DOUBLE_QUOTED;
    }
    if (this.simpleKeyContext && this.scalarData.multiline) {
      style = ScalarStyle.DOUBLE_QUOTED;
    }
    if (style === ScalarStyle.PLAIN) {
      if ((this.flowLevel !== 0 && !this.scalarData.flowPlainAllowed) ||
        (this.flowLevel === 0 && !this.scalarData.blockPlainAllowed)) {
        style = ScalarStyle.SINGLE_QUOTED;
      }
      if (this.scalarData.length === 0 && (this.flowLevel !== 0 || this.simpleKeyContext)) {
        style = ScalarStyle.SINGLE_QUOTED;
      }
      if (noTag && !event.plainImplicit) {
        style = ScalarStyle.SINGLE_QUOTED;
      }
    }
    if (style === ScalarStyle.SINGLE_QUOTED) {
      if (!this.scalarData.singleQuotedAllowed) {
        style = ScalarStyle.DOUBLE_QUOTED;
      }
    }
    if (style === ScalarStyle.LITERAL || style === ScalarStyle.FOLDED) {
      if (
        !this.scalarData.blockAllowed ||
        this.flowLevel !== 0 ||
        this.simpleKeyContext
      ) {
        style = ScalarStyle.DOUBLE_QUOTED;
      }
    }
    if (noTag && !event.quotedImplicit && style !== ScalarStyle.PLAIN) {
      this.tagData.handle = '!';
      this.tagData.handleLength = 1;
    }
    this.scalarData.style = style;
  }

  /**
   * Write the current scalar.
   * @returns {void}
   */
  processScalar() {
    const value = /** @type {number[]} */ (this.scalarData.value);
    switch (this.scalarData.style) {
      case ScalarStyle.PLAIN:
        return this.writePlainScalar(value, !this.simpleKeyContext);
      case ScalarStyle.SINGLE_QUOTED:
        return this.writeSingleQuotedScalar(value, !this.simpleKeyContext);
      case ScalarStyle.DOUBLE_QUOTED:
        return this.writeDoubleQuotedScalar(value, !this.simpleKeyContext);
      case ScalarStyle.LITERAL:
        return this.writeLiteralScalar(value);
      case ScalarStyle.FOLDED:
        return this.writeFoldedScalar(value);
      default:
        this.fail('unknown scalar style');
    }
  }

  /**
   * Analyse an event before writing it.
   * @param {Event} event - The event.
   * @returns {void}
   */
  analyzeEvent(event) {
    this.anchorData.anchor = null;
    this.anchorData.length = 0;
    this.tagData.handle = null;
    this.tagData.handleLength = 0;
    this.tagData.suffix = null;
    this.tagData.suffixLength = 0;
    this.scalarData.value = null;
    this.scalarData.length = 0;
    if (event.type === EventType.SCALAR) {
      if (event.tag !== undefined && (this.canonical || (!event.plainImplicit && !event.quotedImplicit))) {
        this.analyzeTag(event.tag);
      }
      this.analyzeScalar(codePoints(/** @type {ScalarData} */ (event.scalar).value));
    } else if (
      (event.type === EventType.SEQUENCE_START || event.type === EventType.MAPPING_START) &&
      event.tag !== undefined &&
      (this.canonical || !event.implicit)
    ) {
      this.analyzeTag(event.tag);
    }
  }

  /**
   * Analyse a tag.
   * @param {string} tag - The tag.
   * @returns {void}
   */
  analyzeTag(tag) {
    if (tag === '') {
      this.fail('tag value must not be empty');
    }
    for (const directive of this.tagDirectives) {
      if (directive.prefix.length < tag.length && tag.startsWith(directive.prefix)) {
        this.tagData.handle = directive.handle;
        this.tagData.handleLength = directive.handle.length;
        this.tagData.suffix = tag.slice(directive.prefix.length);
        this.tagData.suffixLength = this.tagData.suffix.length;
        return;
      }
    }
    this.tagData.suffix = tag;
    this.tagData.suffixLength = tag.length;
  }

  /**
   * Analyse a scalar, recording what styles can write it.
   * @param {number[]} value - The scalar text as code points.
   * @returns {void}
   */
  analyzeScalar(value) {
    let blockIndicators = false;
    let flowIndicators = false;
    let lineBreaks = false;
    let specialCharacters = false;
    let leadingSpace = false;
    let leadingBreak = false;
    let trailingSpace = false;
    let trailingBreak = false;
    let breakSpace = false;
    let spaceBreak = false;
    let previousSpace = false;
    let previousBreak = false;
    this.scalarData.value = value;
    this.scalarData.length = value.length;
    if (value.length === 0) {
      this.scalarData.multiline = false;
      this.scalarData.flowPlainAllowed = false;
      this.scalarData.blockPlainAllowed = true;
      this.scalarData.singleQuotedAllowed = true;
      this.scalarData.blockAllowed = false;
      return;
    }
    if (
      (value[0] === 0x2d && value[1] === 0x2d && value[2] === 0x2d) ||
      (value[0] === 0x2e && value[1] === 0x2e && value[2] === 0x2e)
    ) {
      blockIndicators = true;
      flowIndicators = true;
    }
    let precededByWhitespace = true;
    let followedByWhitespace = isBlankz(value.length > 1 ? value[1] : 0);
    for (let i = 0; i < value.length; i++) {
      const c = value[i];
      if (i === 0) {
        switch (c) {
          case 0x23:
          case 0x2c:
          case 0x5b:
          case 0x5d:
          case 0x7b:
          case 0x7d:
          case 0x26:
          case 0x2a:
          case 0x21:
          case 0x7c:
          case 0x3e:
          case 0x27:
          case 0x22:
          case 0x25:
          case 0x40:
          case 0x60:
            flowIndicators = true;
            blockIndicators = true;
            break;
          default:
        }
        if (c === 0x3f || c === 0x3a) {
          flowIndicators = true;
          if (followedByWhitespace) {
            blockIndicators = true;
          }
        }
        if (c === 0x2d && followedByWhitespace) {
          flowIndicators = true;
          blockIndicators = true;
        }
      } else {
        switch (c) {
          case 0x2c:
          case 0x3f:
          case 0x5b:
          case 0x5d:
          case 0x7b:
          case 0x7d:
            flowIndicators = true;
            break;
          default:
        }
        if (c === 0x3a) {
          flowIndicators = true;
          if (followedByWhitespace) {
            blockIndicators = true;
          }
        }
        if (c === 0x23 && precededByWhitespace) {
          flowIndicators = true;
          blockIndicators = true;
        }
      }
      if (!isPrintable(c) || (!isAscii(c) && !this.unicode)) {
        specialCharacters = true;
      }
      if (isBreak(c)) {
        lineBreaks = true;
      }
      if (c === 0x20) {
        if (i === 0) {
          leadingSpace = true;
        }
        if (i + 1 === value.length) {
          trailingSpace = true;
        }
        if (previousBreak) {
          breakSpace = true;
        }
        previousSpace = true;
        previousBreak = false;
      } else if (isBreak(c)) {
        if (i === 0) {
          leadingBreak = true;
        }
        if (i + 1 === value.length) {
          trailingBreak = true;
        }
        if (previousSpace) {
          spaceBreak = true;
        }
        previousSpace = false;
        previousBreak = true;
      } else {
        previousSpace = false;
        previousBreak = false;
      }
      precededByWhitespace = isBlankz(c);
      if (i + 1 < value.length) {
        followedByWhitespace = isBlankz(value[i + 1]);
      }
    }
    this.scalarData.multiline = lineBreaks;
    this.scalarData.flowPlainAllowed = true;
    this.scalarData.blockPlainAllowed = true;
    this.scalarData.singleQuotedAllowed = true;
    this.scalarData.blockAllowed = true;
    if (leadingSpace || leadingBreak || trailingSpace || trailingBreak) {
      this.scalarData.flowPlainAllowed = false;
      this.scalarData.blockPlainAllowed = false;
    }
    if (trailingSpace) {
      this.scalarData.blockAllowed = false;
    }
    if (breakSpace) {
      this.scalarData.flowPlainAllowed = false;
      this.scalarData.blockPlainAllowed = false;
      this.scalarData.singleQuotedAllowed = false;
    }
    if (spaceBreak || specialCharacters) {
      this.scalarData.flowPlainAllowed = false;
      this.scalarData.blockPlainAllowed = false;
      this.scalarData.singleQuotedAllowed = false;
      this.scalarData.blockAllowed = false;
    }
    if (lineBreaks) {
      this.scalarData.flowPlainAllowed = false;
      this.scalarData.blockPlainAllowed = false;
    }
    if (flowIndicators) {
      this.scalarData.flowPlainAllowed = false;
    }
    if (blockIndicators) {
      this.scalarData.blockPlainAllowed = false;
    }
  }

  /**
   * Write the current indentation, starting a new line when needed.
   * @returns {void}
   */
  writeIndent() {
    const indent = this.indent >= 0 ? this.indent : 0;
    if (
      !this.indention ||
      this.column > indent ||
      (this.column === indent && !this.whitespace)
    ) {
      this.putBreak();
    }
    while (this.column < indent) {
      this.put(0x20);
    }
    this.whitespace = true;
    this.indention = true;
  }

  /**
   * Write an indicator such as `-`, `:` or `[`.
   * @param {string} indicator - The indicator.
   * @param {boolean} needWhitespace - Whether a space goes before it.
   * @param {boolean} isWhitespace - Whether it counts as whitespace.
   * @param {boolean} isIndention - Whether it counts as indentation.
   * @returns {void}
   */
  writeIndicator(indicator, needWhitespace, isWhitespace, isIndention) {
    if (needWhitespace && !this.whitespace) {
      this.put(0x20);
    }
    for (const c of indicator) {
      this.write(c.codePointAt(0));
    }
    this.whitespace = isWhitespace;
    this.indention = this.indention && isIndention;
  }

  /**
   * Write the content of a tag, escaping what a tag may not contain.
   * @param {string} content - The tag content.
   * @param {boolean} needWhitespace - Whether a space goes before it.
   * @returns {void}
   */
  writeTagContent(content, needWhitespace) {
    if (needWhitespace && !this.whitespace) {
      this.put(0x20);
    }
    for (const c of content) {
      const code = c.codePointAt(0);
      if (
        isAlpha(code) ||
        code === 0x3b ||
        code === 0x2f ||
        code === 0x3f ||
        code === 0x3a ||
        code === 0x40 ||
        code === 0x26 ||
        code === 0x3d ||
        code === 0x2b ||
        code === 0x24 ||
        code === 0x2c ||
        code === 0x5f ||
        code === 0x2e ||
        code === 0x7e ||
        code === 0x2a ||
        code === 0x27 ||
        code === 0x28 ||
        code === 0x29 ||
        code === 0x5b ||
        code === 0x5d
      ) {
        this.write(code);
      } else {
        const bytes = Buffer.from(c, 'utf8');
        for (const byte of bytes) {
          this.put(0x25);
          this.put(byte >> 4 < 10 ? 0x30 + (byte >> 4) : 0x37 + (byte >> 4));
          this.put((byte & 0x0f) < 10 ? 0x30 + (byte & 0x0f) : 0x37 + (byte & 0x0f));
        }
      }
    }
    this.whitespace = false;
    this.indention = false;
  }

  /**
   * Write a tag handle.
   * @param {string} handle - The handle.
   * @returns {void}
   */
  writeTagHandle(handle) {
    if (!this.whitespace) {
      this.put(0x20);
    }
    for (const c of handle) {
      this.write(c.codePointAt(0));
    }
    this.whitespace = false;
    this.indention = false;
  }

  /**
   * Write the current tag.
   * @returns {void}
   */
  processTag() {
    if (this.tagData.handle === null && this.tagData.suffix === null) {
      return;
    }
    if (this.tagData.handle !== null) {
      this.writeTagHandle(this.tagData.handle);
      if (this.tagData.suffix !== null) {
        this.writeTagContent(this.tagData.suffix, false);
      }
      return;
    }
    this.writeIndicator('!<', true, false, false);
    this.writeTagContent(/** @type {string} */ (this.tagData.suffix), false);
    this.writeIndicator('>', false, false, false);
  }

  /**
   * Write a plain scalar.
   * @param {number[]} value - The scalar text as code points.
   * @param {boolean} allowBreaks - Whether lines may be folded.
   * @returns {void}
   */
  writePlainScalar(value, allowBreaks) {
    let spaces = false;
    let breaks = false;
    if (!this.whitespace && (value.length !== 0 || this.flowLevel !== 0)) {
      this.put(0x20);
    }
    for (let i = 0; i < value.length; i++) {
      const c = value[i];
      if (c === 0x20) {
        if (
          allowBreaks &&
          !spaces &&
          this.column > this.bestWidth &&
          value[i + 1] !== 0x20
        ) {
          this.writeIndent();
        } else {
          this.write(c);
        }
        spaces = true;
      } else if (isBreak(c)) {
        if (!breaks && c === 0x0a) {
          this.putBreak();
        }
        this.writeBreak(c);
        this.indention = true;
        breaks = true;
      } else {
        if (breaks) {
          this.writeIndent();
        }
        this.write(c);
        this.indention = false;
        spaces = false;
        breaks = false;
      }
    }
    this.whitespace = false;
    this.indention = false;
  }

  /**
   * Write a single-quoted scalar.
   * @param {number[]} value - The scalar text as code points.
   * @param {boolean} allowBreaks - Whether lines may be folded.
   * @returns {void}
   */
  writeSingleQuotedScalar(value, allowBreaks) {
    let spaces = false;
    let breaks = false;
    this.writeIndicator("'", true, false, false);
    for (let i = 0; i < value.length; i++) {
      const c = value[i];
      if (c === 0x20) {
        if (
          allowBreaks &&
          !spaces &&
          this.column > this.bestWidth &&
          i !== 0 &&
          i !== value.length - 1 &&
          value[i + 1] !== 0x20
        ) {
          this.writeIndent();
        } else {
          this.write(c);
        }
        spaces = true;
      } else if (isBreak(c)) {
        if (!breaks && c === 0x0a) {
          this.putBreak();
        }
        this.writeBreak(c);
        this.indention = true;
        breaks = true;
      } else {
        if (breaks) {
          this.writeIndent();
        }
        if (c === 0x27) {
          this.put(0x27);
        }
        this.write(c);
        this.indention = false;
        spaces = false;
        breaks = false;
      }
    }
    if (breaks) {
      this.writeIndent();
    }
    this.writeIndicator("'", false, false, false);
    this.whitespace = false;
    this.indention = false;
  }

  /**
   * Write a double-quoted scalar.
   * @param {number[]} value - The scalar text as code points.
   * @param {boolean} allowBreaks - Whether lines may be folded.
   * @returns {void}
   */
  writeDoubleQuotedScalar(value, allowBreaks) {
    let spaces = false;
    this.writeIndicator('"', true, false, false);
    for (let i = 0; i < value.length; i++) {
      const c = value[i];
      if (
        !isPrintable(c) ||
        (!this.unicode && !isAscii(c)) ||
        c === 0xfeff ||
        isBreak(c) ||
        c === 0x22 ||
        c === 0x5c
      ) {
        this.put(0x5c);
        switch (c) {
          case 0x00:
            this.put(0x30);
            break;
          case 0x07:
            this.put(0x61);
            break;
          case 0x08:
            this.put(0x62);
            break;
          case 0x09:
            this.put(0x74);
            break;
          case 0x0a:
            this.put(0x6e);
            break;
          case 0x0b:
            this.put(0x76);
            break;
          case 0x0c:
            this.put(0x66);
            break;
          case 0x0d:
            this.put(0x72);
            break;
          case 0x1b:
            this.put(0x65);
            break;
          case 0x22:
            this.put(0x22);
            break;
          case 0x5c:
            this.put(0x5c);
            break;
          case 0x85:
            this.put(0x4e);
            break;
          case 0xa0:
            this.put(0x5f);
            break;
          case 0x2028:
            this.put(0x4c);
            break;
          case 0x2029:
            this.put(0x50);
            break;
          default: {
            let width;
            if (c <= 0xff) {
              this.put(0x78);
              width = 2;
            } else if (c <= 0xffff) {
              this.put(0x75);
              width = 4;
            } else {
              this.put(0x55);
              width = 8;
            }
            for (let k = (width - 1) * 4; k >= 0; k -= 4) {
              const digit = (c >> k) & 0x0f;
              this.put(digit < 10 ? 0x30 + digit : 0x37 + digit);
            }
          }
        }
        spaces = false;
      } else if (c === 0x20) {
        if (
          allowBreaks &&
          !spaces &&
          this.column > this.bestWidth &&
          i !== 0 &&
          i !== value.length - 1
        ) {
          this.writeIndent();
          if (value[i + 1] === 0x20) {
            this.put(0x5c);
          }
          i += 1;
        } else {
          this.write(c);
        }
        spaces = true;
      } else {
        this.write(c);
        spaces = false;
      }
    }
    this.writeIndicator('"', false, false, false);
    this.whitespace = false;
    this.indention = false;
  }

  /**
   * Write the indentation and chomping hints of a block scalar.
   * @param {number[]} value - The scalar text as code points.
   * @returns {void}
   */
  writeBlockScalarHints(value) {
    if (isBlankz(value.length > 0 ? value[0] : 0) && value.length > 0) {
      this.writeIndicator(String(0x30 + this.bestIndent), false, false, false);
    }
    this.openEnded = 0;
    if (value.length === 0) {
      this.writeIndicator('-', false, false, false);
      return;
    }
    if (!isBreak(value[value.length - 1])) {
      this.writeIndicator('-', false, false, false);
      return;
    }
    if (value.length === 1) {
      this.openEnded = 2;
      this.writeIndicator('+', false, false, false);
      return;
    }
    if (isBreak(value[value.length - 2])) {
      this.openEnded = 2;
      this.writeIndicator('+', false, false, false);
    }
  }

  /**
   * Write a literal block scalar.
   * @param {number[]} value - The scalar text as code points.
   * @returns {void}
   */
  writeLiteralScalar(value) {
    let breaks = true;
    this.writeIndicator('|', true, false, false);
    this.writeBlockScalarHints(value);
    this.putBreak();
    this.indention = true;
    this.whitespace = true;
    for (const c of value) {
      if (isBreak(c)) {
        this.writeBreak(c);
        this.indention = true;
        breaks = true;
      } else {
        if (breaks) {
          this.writeIndent();
        }
        this.write(c);
        this.indention = false;
        breaks = false;
      }
    }
  }

  /**
   * Write a folded block scalar.
   * @param {number[]} value - The scalar text as code points.
   * @returns {void}
   */
  writeFoldedScalar(value) {
    let breaks = true;
    let leadingSpaces = true;
    this.writeIndicator('>', true, false, false);
    this.writeBlockScalarHints(value);
    this.putBreak();
    this.indention = true;
    this.whitespace = true;
    for (let i = 0; i < value.length; i++) {
      const c = value[i];
      if (isBreak(c)) {
        if (!breaks && !leadingSpaces && c === 0x0a) {
          let k = 0;
          while (i + k < value.length && isBreak(value[i + k])) {
            k += 1;
          }
          if (i + k < value.length && !isBlankz(value[i + k])) {
            this.putBreak();
          }
        }
        this.writeBreak(c);
        this.indention = true;
        breaks = true;
      } else {
        if (breaks) {
          this.writeIndent();
          leadingSpaces = isBlank(c);
        }
        if (!breaks && c === 0x20 && value[i + 1] !== 0x20 && this.column > this.bestWidth) {
          this.writeIndent();
          i += 1;
        } else {
          this.write(c);
        }
        this.indention = false;
        breaks = false;
      }
    }
  }
}

/** The default tag directives libyaml adds to every stream. */
const DEFAULT_TAG_DIRECTIVES = [
  { handle: '!', prefix: '!' },
  { handle: '!!', prefix: 'tag:yaml.org,2002:' },
];

/**
 * Whether a character is ASCII.
 * @param {number} c - The character.
 * @returns {boolean} True for an ASCII character.
 */
function isAscii(c) {
  return c <= 0x7f;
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
