// Port of the yaml-rust 0.4.5 parser (src/parser.rs).

import { Scanner, ScanError, TScalarStyle, TokenType } from './scanner.js';

const State = {
  StreamStart: 'StreamStart',
  ImplicitDocumentStart: 'ImplicitDocumentStart',
  DocumentStart: 'DocumentStart',
  DocumentContent: 'DocumentContent',
  DocumentEnd: 'DocumentEnd',
  BlockNode: 'BlockNode',
  BlockSequenceFirstEntry: 'BlockSequenceFirstEntry',
  BlockSequenceEntry: 'BlockSequenceEntry',
  IndentlessSequenceEntry: 'IndentlessSequenceEntry',
  BlockMappingFirstKey: 'BlockMappingFirstKey',
  BlockMappingKey: 'BlockMappingKey',
  BlockMappingValue: 'BlockMappingValue',
  FlowSequenceFirstEntry: 'FlowSequenceFirstEntry',
  FlowSequenceEntry: 'FlowSequenceEntry',
  FlowSequenceEntryMappingKey: 'FlowSequenceEntryMappingKey',
  FlowSequenceEntryMappingValue: 'FlowSequenceEntryMappingValue',
  FlowSequenceEntryMappingEnd: 'FlowSequenceEntryMappingEnd',
  FlowMappingFirstKey: 'FlowMappingFirstKey',
  FlowMappingKey: 'FlowMappingKey',
  FlowMappingValue: 'FlowMappingValue',
  FlowMappingEmptyValue: 'FlowMappingEmptyValue',
  End: 'End',
};

export const EventType = {
  StreamStart: 'StreamStart',
  StreamEnd: 'StreamEnd',
  DocumentStart: 'DocumentStart',
  DocumentEnd: 'DocumentEnd',
  Alias: 'Alias',
  Scalar: 'Scalar',
  SequenceStart: 'SequenceStart',
  SequenceEnd: 'SequenceEnd',
  MappingStart: 'MappingStart',
  MappingEnd: 'MappingEnd',
};

const event = (type, value) => ({ type, ...value });

const emptyScalar = () =>
  event(EventType.Scalar, { value: '~', style: TScalarStyle.Plain, anchorId: 0, tag: null });

const emptyScalarWithAnchor = (anchor, tag) =>
  event(EventType.Scalar, { value: '', style: TScalarStyle.Plain, anchorId: anchor, tag });

export class Parser {
  constructor(source) {
    this.scanner = new Scanner(source);
    this.states = [];
    this.state = State.StreamStart;
    this.token = null;
    this.current = null;
    this.anchors = new Map();
    this.anchorId = 1;
  }

  next() {
    if (this.current !== null) {
      const current = this.current;
      this.current = null;
      return current;
    }
    return this.parse();
  }

  peekToken() {
    if (this.token === null) this.token = this.scanNextToken();
    return this.token;
  }

  scanNextToken() {
    const tok = this.scanner.next();
    if (tok === null) {
      const err = this.scanner.getError();
      if (err === null) throw new ScanError(this.scanner.mark, 'unexpected eof');
      throw err;
    }
    return tok;
  }

  fetchToken() {
    const tok = this.token;
    this.token = null;
    return tok;
  }

  skip() {
    this.token = null;
  }

  popState() {
    this.state = this.states.pop();
  }

  pushState(state) {
    this.states.push(state);
  }

  parse() {
    if (this.state === State.End) {
      return { ev: event(EventType.StreamEnd), mark: { ...this.scanner.mark } };
    }
    return this.stateMachine();
  }

  /** Feed all events of the stream to `receiver`. */
  load(receiver) {
    if (!this.scanner.streamStarted()) {
      const { ev, mark } = this.next();
      receiver(ev, mark);
    }

    if (this.scanner.streamEnded()) {
      receiver(event(EventType.StreamEnd), { ...this.scanner.mark });
      return;
    }
    for (;;) {
      const { ev, mark } = this.next();
      if (ev.type === EventType.StreamEnd) {
        receiver(ev, mark);
        return;
      }
      this.anchors.clear();
      this.loadDocument(ev, mark, receiver);
    }
  }

  loadDocument(firstEv, mark, receiver) {
    receiver(firstEv, mark);

    const node = this.next();
    this.loadNode(node.ev, node.mark, receiver);

    const end = this.next();
    receiver(end.ev, end.mark);
  }

  loadNode(firstEv, mark, receiver) {
    receiver(firstEv, mark);
    if (firstEv.type === EventType.SequenceStart) {
      this.loadSequence(receiver);
    } else if (firstEv.type === EventType.MappingStart) {
      this.loadMapping(receiver);
    }
  }

  loadMapping(receiver) {
    let { ev: keyEv, mark: keyMark } = this.next();
    while (keyEv.type !== EventType.MappingEnd) {
      this.loadNode(keyEv, keyMark, receiver);

      const value = this.next();
      this.loadNode(value.ev, value.mark, receiver);

      const nextEvent = this.next();
      keyEv = nextEvent.ev;
      keyMark = nextEvent.mark;
    }
    receiver(keyEv, keyMark);
  }

  loadSequence(receiver) {
    let { ev, mark } = this.next();
    while (ev.type !== EventType.SequenceEnd) {
      this.loadNode(ev, mark, receiver);

      const nextEvent = this.next();
      ev = nextEvent.ev;
      mark = nextEvent.mark;
    }
    receiver(ev, mark);
  }

  stateMachine() {
    switch (this.state) {
      case State.StreamStart:
        return this.streamStart();
      case State.ImplicitDocumentStart:
        return this.documentStart(true);
      case State.DocumentStart:
        return this.documentStart(false);
      case State.DocumentContent:
        return this.documentContent();
      case State.DocumentEnd:
        return this.documentEnd();
      case State.BlockNode:
        return this.parseNode(true, false);
      case State.BlockMappingFirstKey:
        return this.blockMappingKey(true);
      case State.BlockMappingKey:
        return this.blockMappingKey(false);
      case State.BlockMappingValue:
        return this.blockMappingValue();
      case State.BlockSequenceFirstEntry:
        return this.blockSequenceEntry(true);
      case State.BlockSequenceEntry:
        return this.blockSequenceEntry(false);
      case State.FlowSequenceFirstEntry:
        return this.flowSequenceEntry(true);
      case State.FlowSequenceEntry:
        return this.flowSequenceEntry(false);
      case State.FlowMappingFirstKey:
        return this.flowMappingKey(true);
      case State.FlowMappingKey:
        return this.flowMappingKey(false);
      case State.FlowMappingValue:
        return this.flowMappingValue(false);
      case State.IndentlessSequenceEntry:
        return this.indentlessSequenceEntry();
      case State.FlowSequenceEntryMappingKey:
        return this.flowSequenceEntryMappingKey();
      case State.FlowSequenceEntryMappingValue:
        return this.flowSequenceEntryMappingValue();
      case State.FlowSequenceEntryMappingEnd:
        return this.flowSequenceEntryMappingEnd();
      case State.FlowMappingEmptyValue:
        return this.flowMappingValue(true);
      default:
        throw new Error(`unreachable parser state: ${this.state}`);
    }
  }

  streamStart() {
    const tok = this.peekToken();
    if (tok.type === TokenType.StreamStart) {
      this.state = State.ImplicitDocumentStart;
      this.skip();
      return { ev: event(EventType.StreamStart), mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'did not find expected <stream-start>');
  }

  documentStart(implicit) {
    if (!implicit) {
      while (this.peekToken().type === TokenType.DocumentEnd) this.skip();
    }

    const tok = this.peekToken();
    if (tok.type === TokenType.StreamEnd) {
      this.state = State.End;
      this.skip();
      return { ev: event(EventType.StreamEnd), mark: tok.mark };
    }
    if (
      tok.type === TokenType.VersionDirective ||
      tok.type === TokenType.TagDirective ||
      tok.type === TokenType.DocumentStart
    ) {
      return this.explicitDocumentStart();
    }
    if (implicit) {
      this.parserProcessDirectives();
      this.pushState(State.DocumentEnd);
      this.state = State.BlockNode;
      return { ev: event(EventType.DocumentStart), mark: tok.mark };
    }
    return this.explicitDocumentStart();
  }

  parserProcessDirectives() {
    for (;;) {
      const type = this.peekToken().type;
      if (type !== TokenType.VersionDirective && type !== TokenType.TagDirective) break;
      this.skip();
    }
  }

  explicitDocumentStart() {
    this.parserProcessDirectives();
    const tok = this.peekToken();
    if (tok.type === TokenType.DocumentStart) {
      this.pushState(State.DocumentEnd);
      this.state = State.DocumentContent;
      this.skip();
      return { ev: event(EventType.DocumentStart), mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'did not find expected <document start>');
  }

  documentContent() {
    const tok = this.peekToken();
    if (
      tok.type === TokenType.VersionDirective ||
      tok.type === TokenType.TagDirective ||
      tok.type === TokenType.DocumentStart ||
      tok.type === TokenType.DocumentEnd ||
      tok.type === TokenType.StreamEnd
    ) {
      this.popState();
      return { ev: emptyScalar(), mark: tok.mark };
    }
    return this.parseNode(true, false);
  }

  documentEnd() {
    const tok = this.peekToken();
    const mark = tok.mark;
    if (tok.type === TokenType.DocumentEnd) this.skip();

    this.state = State.DocumentStart;
    return { ev: event(EventType.DocumentEnd), mark };
  }

  registerAnchor(name) {
    const newId = this.anchorId;
    this.anchorId += 1;
    this.anchors.set(name, newId);
    return newId;
  }

  parseNode(block, indentlessSequence) {
    let anchorId = 0;
    let tag = null;

    const first = this.peekToken();
    if (first.type === TokenType.Alias) {
      this.popState();
      const tok = this.fetchToken();
      const id = this.anchors.get(tok.value);
      if (id === undefined) {
        throw new ScanError(tok.mark, 'while parsing node, found unknown anchor');
      }
      return { ev: event(EventType.Alias, { anchorId: id }), mark: tok.mark };
    }
    if (first.type === TokenType.Anchor) {
      const tok = this.fetchToken();
      anchorId = this.registerAnchor(tok.value);
      if (this.peekToken().type === TokenType.Tag) {
        tag = this.fetchToken().value;
      }
    } else if (first.type === TokenType.Tag) {
      tag = this.fetchToken().value;
      if (this.peekToken().type === TokenType.Anchor) {
        const tok = this.fetchToken();
        anchorId = this.registerAnchor(tok.value);
      }
    }

    const tok = this.peekToken();
    if (tok.type === TokenType.BlockEntry && indentlessSequence) {
      this.state = State.IndentlessSequenceEntry;
      return { ev: event(EventType.SequenceStart, { anchorId }), mark: tok.mark };
    }
    if (tok.type === TokenType.Scalar) {
      this.popState();
      const scalar = this.fetchToken();
      return {
        ev: event(EventType.Scalar, {
          value: scalar.value.value,
          style: scalar.value.style,
          anchorId,
          tag,
        }),
        mark: scalar.mark,
      };
    }
    if (tok.type === TokenType.FlowSequenceStart) {
      this.state = State.FlowSequenceFirstEntry;
      return { ev: event(EventType.SequenceStart, { anchorId }), mark: tok.mark };
    }
    if (tok.type === TokenType.FlowMappingStart) {
      this.state = State.FlowMappingFirstKey;
      return { ev: event(EventType.MappingStart, { anchorId }), mark: tok.mark };
    }
    if (tok.type === TokenType.BlockSequenceStart && block) {
      this.state = State.BlockSequenceFirstEntry;
      return { ev: event(EventType.SequenceStart, { anchorId }), mark: tok.mark };
    }
    if (tok.type === TokenType.BlockMappingStart && block) {
      this.state = State.BlockMappingFirstKey;
      return { ev: event(EventType.MappingStart, { anchorId }), mark: tok.mark };
    }
    if (tag !== null || anchorId > 0) {
      this.popState();
      return { ev: emptyScalarWithAnchor(anchorId, tag), mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'while parsing a node, did not find expected node content');
  }

  blockMappingKey(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    const tok = this.peekToken();
    if (tok.type === TokenType.Key) {
      this.skip();
      const next = this.peekToken();
      if (
        next.type === TokenType.Key ||
        next.type === TokenType.Value ||
        next.type === TokenType.BlockEnd
      ) {
        this.state = State.BlockMappingValue;
        return { ev: emptyScalar(), mark: next.mark };
      }
      this.pushState(State.BlockMappingValue);
      return this.parseNode(true, true);
    }
    if (tok.type === TokenType.Value) {
      this.state = State.BlockMappingValue;
      return { ev: emptyScalar(), mark: tok.mark };
    }
    if (tok.type === TokenType.BlockEnd) {
      this.popState();
      this.skip();
      return { ev: event(EventType.MappingEnd), mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'while parsing a block mapping, did not find expected key');
  }

  blockMappingValue() {
    const tok = this.peekToken();
    if (tok.type === TokenType.Value) {
      this.skip();
      const next = this.peekToken();
      if (
        next.type === TokenType.Key ||
        next.type === TokenType.Value ||
        next.type === TokenType.BlockEnd
      ) {
        this.state = State.BlockMappingKey;
        return { ev: emptyScalar(), mark: next.mark };
      }
      this.pushState(State.BlockMappingKey);
      return this.parseNode(true, true);
    }
    this.state = State.BlockMappingKey;
    return { ev: emptyScalar(), mark: tok.mark };
  }

  flowMappingKey(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    let marker;
    const tok = this.peekToken();
    if (tok.type === TokenType.FlowMappingEnd) {
      marker = tok.mark;
    } else {
      if (!first) {
        const sep = this.peekToken();
        if (sep.type === TokenType.FlowEntry) {
          this.skip();
        } else {
          throw new ScanError(
            sep.mark,
            "while parsing a flow mapping, did not find expected ',' or '}'"
          );
        }
      }

      const inner = this.peekToken();
      if (inner.type === TokenType.Key) {
        this.skip();
        const next = this.peekToken();
        if (
          next.type === TokenType.Value ||
          next.type === TokenType.FlowEntry ||
          next.type === TokenType.FlowMappingEnd
        ) {
          this.state = State.FlowMappingValue;
          return { ev: emptyScalar(), mark: next.mark };
        }
        this.pushState(State.FlowMappingValue);
        return this.parseNode(false, false);
      }
      if (inner.type === TokenType.Value) {
        this.state = State.FlowMappingValue;
        return { ev: emptyScalar(), mark: inner.mark };
      }
      if (inner.type !== TokenType.FlowMappingEnd) {
        this.pushState(State.FlowMappingEmptyValue);
        return this.parseNode(false, false);
      }

      marker = tok.mark;
    }

    this.popState();
    this.skip();
    return { ev: event(EventType.MappingEnd), mark: marker };
  }

  flowMappingValue(empty) {
    let mark;
    if (empty) {
      mark = this.peekToken().mark;
      this.state = State.FlowMappingKey;
      return { ev: emptyScalar(), mark };
    }

    const tok = this.peekToken();
    if (tok.type === TokenType.Value) {
      this.skip();
      const next = this.peekToken().type;
      if (next !== TokenType.FlowEntry && next !== TokenType.FlowMappingEnd) {
        this.pushState(State.FlowMappingKey);
        return this.parseNode(false, false);
      }
      mark = tok.mark;
    } else {
      mark = tok.mark;
    }

    this.state = State.FlowMappingKey;
    return { ev: emptyScalar(), mark };
  }

  flowSequenceEntry(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    const tok = this.peekToken();
    if (tok.type === TokenType.FlowSequenceEnd) {
      this.popState();
      this.skip();
      return { ev: event(EventType.SequenceEnd), mark: tok.mark };
    }
    if (!first) {
      if (tok.type === TokenType.FlowEntry) {
        this.skip();
      } else {
        throw new ScanError(tok.mark, "while parsing a flow sequence, expected ',' or ']'");
      }
    }

    const next = this.peekToken();
    if (next.type === TokenType.FlowSequenceEnd) {
      this.popState();
      this.skip();
      return { ev: event(EventType.SequenceEnd), mark: next.mark };
    }
    if (next.type === TokenType.Key) {
      this.state = State.FlowSequenceEntryMappingKey;
      this.skip();
      return { ev: event(EventType.MappingStart, { anchorId: 0 }), mark: next.mark };
    }
    this.pushState(State.FlowSequenceEntry);
    return this.parseNode(false, false);
  }

  indentlessSequenceEntry() {
    const tok = this.peekToken();
    if (tok.type !== TokenType.BlockEntry) {
      this.popState();
      return { ev: event(EventType.SequenceEnd), mark: tok.mark };
    }
    this.skip();
    const next = this.peekToken();
    if (
      next.type === TokenType.BlockEntry ||
      next.type === TokenType.Key ||
      next.type === TokenType.Value ||
      next.type === TokenType.BlockEnd
    ) {
      this.state = State.IndentlessSequenceEntry;
      return { ev: emptyScalar(), mark: next.mark };
    }
    this.pushState(State.IndentlessSequenceEntry);
    return this.parseNode(true, false);
  }

  blockSequenceEntry(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    const tok = this.peekToken();
    if (tok.type === TokenType.BlockEnd) {
      this.popState();
      this.skip();
      return { ev: event(EventType.SequenceEnd), mark: tok.mark };
    }
    if (tok.type === TokenType.BlockEntry) {
      this.skip();
      const next = this.peekToken();
      if (next.type === TokenType.BlockEntry || next.type === TokenType.BlockEnd) {
        this.state = State.BlockSequenceEntry;
        return { ev: emptyScalar(), mark: next.mark };
      }
      this.pushState(State.BlockSequenceEntry);
      return this.parseNode(true, false);
    }
    throw new ScanError(
      tok.mark,
      "while parsing a block collection, did not find expected '-' indicator"
    );
  }

  flowSequenceEntryMappingKey() {
    const tok = this.peekToken();
    if (
      tok.type === TokenType.Value ||
      tok.type === TokenType.FlowEntry ||
      tok.type === TokenType.FlowSequenceEnd
    ) {
      this.skip();
      this.state = State.FlowSequenceEntryMappingValue;
      return { ev: emptyScalar(), mark: tok.mark };
    }
    this.pushState(State.FlowSequenceEntryMappingValue);
    return this.parseNode(false, false);
  }

  flowSequenceEntryMappingValue() {
    const tok = this.peekToken();
    if (tok.type === TokenType.Value) {
      this.skip();
      this.state = State.FlowSequenceEntryMappingValue;
      const next = this.peekToken();
      if (next.type === TokenType.FlowEntry || next.type === TokenType.FlowSequenceEnd) {
        this.state = State.FlowSequenceEntryMappingEnd;
        return { ev: emptyScalar(), mark: next.mark };
      }
      this.pushState(State.FlowSequenceEntryMappingEnd);
      return this.parseNode(false, false);
    }
    this.state = State.FlowSequenceEntryMappingEnd;
    return { ev: emptyScalar(), mark: tok.mark };
  }

  flowSequenceEntryMappingEnd() {
    this.state = State.FlowSequenceEntry;
    return { ev: event(EventType.MappingEnd), mark: { ...this.scanner.mark } };
  }
}
