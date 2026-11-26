// Port of the YAML event parser from yaml-rust 0.4.5 (parser.rs).

import { ScanError, Scanner, TScalarStyle } from './scanner.js';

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

// A null scalar (empty scalar).
function emptyScalar() {
  return { type: 'Scalar', value: '~', style: TScalarStyle.Plain, anchor: 0, tag: null };
}

function emptyScalarWithAnchor(anchor, tag) {
  return { type: 'Scalar', value: '', style: TScalarStyle.Plain, anchor, tag };
}

export class Parser {
  constructor(src) {
    this.scanner = new Scanner(src);
    this.states = [];
    this.state = State.StreamStart;
    this.marks = [];
    this.token = null;
    this.current = null;
    this.anchors = new Map();
    this.anchorId = 1;
  }

  peek() {
    if (this.current === null) {
      this.current = this.next();
    }
    return this.current;
  }

  next() {
    if (this.current !== null) {
      const c = this.current;
      this.current = null;
      return c;
    }
    return this.parse();
  }

  peekToken() {
    if (this.token === null) {
      this.token = this.scanNextToken();
    }
    return this.token;
  }

  scanNextToken() {
    const token = this.scanner.next();
    if (token === null) {
      const err = this.scanner.getError();
      if (err === null) {
        throw new ScanError(this.scanner.markNow(), 'unexpected eof');
      }
      throw err;
    }
    return token;
  }

  fetchToken() {
    const t = this.token;
    this.token = null;
    return t;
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
      return { event: { type: 'StreamEnd' }, mark: this.scanner.markNow() };
    }
    return this.stateMachine();
  }

  load(recv, multi) {
    if (!this.scanner.streamStarted()) {
      const first = this.next();
      recv.onEvent(first.event, first.mark);
    }

    if (this.scanner.streamEnded()) {
      recv.onEvent({ type: 'StreamEnd' }, this.scanner.markNow());
      return;
    }

    for (;;) {
      const next = this.next();
      if (next.event.type === 'StreamEnd') {
        recv.onEvent(next.event, next.mark);
        return;
      }
      // clear anchors before a new document
      this.anchors.clear();
      this.loadDocument(next.event, next.mark, recv);
      if (!multi) {
        break;
      }
    }
  }

  loadDocument(firstEvent, mark, recv) {
    recv.onEvent(firstEvent, mark);

    const next = this.next();
    this.loadNode(next.event, next.mark, recv);

    // DOCUMENT-END is expected.
    const end = this.next();
    recv.onEvent(end.event, end.mark);
  }

  loadNode(firstEvent, mark, recv) {
    if (firstEvent.type === 'Alias' || firstEvent.type === 'Scalar') {
      recv.onEvent(firstEvent, mark);
    } else if (firstEvent.type === 'SequenceStart') {
      recv.onEvent(firstEvent, mark);
      this.loadSequence(recv);
    } else if (firstEvent.type === 'MappingStart') {
      recv.onEvent(firstEvent, mark);
      this.loadMapping(recv);
    } else {
      throw new Error(`unexpected event: ${firstEvent.type}`);
    }
  }

  loadMapping(recv) {
    let key = this.next();
    while (key.event.type !== 'MappingEnd') {
      // key
      this.loadNode(key.event, key.mark, recv);

      // value
      const value = this.next();
      this.loadNode(value.event, value.mark, recv);

      // next event
      key = this.next();
    }
    recv.onEvent(key.event, key.mark);
  }

  loadSequence(recv) {
    let item = this.next();
    while (item.event.type !== 'SequenceEnd') {
      this.loadNode(item.event, item.mark, recv);

      // next event
      item = this.next();
    }
    recv.onEvent(item.event, item.mark);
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
      case State.End:
        throw new Error('unreachable state');
      default:
        throw new Error(`unknown state: ${this.state}`);
    }
  }

  streamStart() {
    const tok = this.peekToken();
    if (tok.type === 'StreamStart') {
      this.state = State.ImplicitDocumentStart;
      this.skip();
      return { event: { type: 'StreamStart' }, mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'did not find expected <stream-start>');
  }

  documentStart(implicit) {
    if (!implicit) {
      while (this.peekToken().type === 'DocumentEnd') {
        this.skip();
      }
    }

    const tok = this.peekToken();
    if (tok.type === 'StreamEnd') {
      this.state = State.End;
      this.skip();
      return { event: { type: 'StreamEnd' }, mark: tok.mark };
    }
    if (tok.type === 'VersionDirective' || tok.type === 'TagDirective' ||
      tok.type === 'DocumentStart') {
      // explicit document
      return this.explicitDocumentStart();
    }
    if (implicit) {
      this.parserProcessDirectives();
      this.pushState(State.DocumentEnd);
      this.state = State.BlockNode;
      return { event: { type: 'DocumentStart' }, mark: tok.mark };
    }
    // explicit document
    return this.explicitDocumentStart();
  }

  parserProcessDirectives() {
    for (;;) {
      const t = this.peekToken().type;
      if (t === 'VersionDirective' || t === 'TagDirective') {
        this.skip();
      } else {
        break;
      }
    }
  }

  explicitDocumentStart() {
    this.parserProcessDirectives();
    const tok = this.peekToken();
    if (tok.type === 'DocumentStart') {
      this.pushState(State.DocumentEnd);
      this.state = State.DocumentContent;
      this.skip();
      return { event: { type: 'DocumentStart' }, mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'did not find expected <document start>');
  }

  documentContent() {
    const tok = this.peekToken();
    if (tok.type === 'VersionDirective' || tok.type === 'TagDirective' ||
      tok.type === 'DocumentStart' || tok.type === 'DocumentEnd' ||
      tok.type === 'StreamEnd') {
      this.popState();
      // empty scalar
      return { event: emptyScalar(), mark: tok.mark };
    }
    return this.parseNode(true, false);
  }

  documentEnd() {
    let marker;
    const tok = this.peekToken();
    if (tok.type === 'DocumentEnd') {
      this.skip();
      marker = tok.mark;
    } else {
      marker = tok.mark;
    }

    this.state = State.DocumentStart;
    return { event: { type: 'DocumentEnd' }, mark: marker };
  }

  registerAnchor(name) {
    // anchors can be overridden/reused
    const newId = this.anchorId;
    this.anchorId += 1;
    this.anchors.set(name, newId);
    return newId;
  }

  parseNode(block, indentlessSequence) {
    let anchorId = 0;
    let tag = null;
    const first = this.peekToken();
    if (first.type === 'Alias') {
      this.popState();
      const tok = this.fetchToken();
      const id = this.anchors.get(tok.name);
      if (id === undefined) {
        throw new ScanError(tok.mark, 'while parsing node, found unknown anchor');
      }
      return { event: { type: 'Alias', id }, mark: tok.mark };
    }
    if (first.type === 'Anchor') {
      const tok = this.fetchToken();
      anchorId = this.registerAnchor(tok.name);
      if (this.peekToken().type === 'Tag') {
        tag = this.fetchToken();
      }
    } else if (first.type === 'Tag') {
      tag = this.fetchToken();
      if (this.peekToken().type === 'Anchor') {
        const tok = this.fetchToken();
        anchorId = this.registerAnchor(tok.name);
      }
    }

    const tok = this.peekToken();
    if (tok.type === 'BlockEntry' && indentlessSequence) {
      this.state = State.IndentlessSequenceEntry;
      return { event: { type: 'SequenceStart', anchor: anchorId }, mark: tok.mark };
    }
    if (tok.type === 'Scalar') {
      this.popState();
      const scalar = this.fetchToken();
      return {
        event: {
          type: 'Scalar',
          value: scalar.value,
          style: scalar.style,
          anchor: anchorId,
          tag,
        },
        mark: scalar.mark,
      };
    }
    if (tok.type === 'FlowSequenceStart') {
      this.state = State.FlowSequenceFirstEntry;
      return { event: { type: 'SequenceStart', anchor: anchorId }, mark: tok.mark };
    }
    if (tok.type === 'FlowMappingStart') {
      this.state = State.FlowMappingFirstKey;
      return { event: { type: 'MappingStart', anchor: anchorId }, mark: tok.mark };
    }
    if (tok.type === 'BlockSequenceStart' && block) {
      this.state = State.BlockSequenceFirstEntry;
      return { event: { type: 'SequenceStart', anchor: anchorId }, mark: tok.mark };
    }
    if (tok.type === 'BlockMappingStart' && block) {
      this.state = State.BlockMappingFirstKey;
      return { event: { type: 'MappingStart', anchor: anchorId }, mark: tok.mark };
    }
    // ex 7.2, an empty scalar can follow a secondary tag
    if (tag !== null || anchorId > 0) {
      this.popState();
      return { event: emptyScalarWithAnchor(anchorId, tag), mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'while parsing a node, did not find expected node content');
  }

  blockMappingKey(first) {
    // skip BlockMappingStart
    if (first) {
      this.peekToken();
      this.skip();
    }
    const tok = this.peekToken();
    if (tok.type === 'Key') {
      this.skip();
      const inner = this.peekToken();
      if (inner.type === 'Key' || inner.type === 'Value' || inner.type === 'BlockEnd') {
        this.state = State.BlockMappingValue;
        // empty scalar
        return { event: emptyScalar(), mark: inner.mark };
      }
      this.pushState(State.BlockMappingValue);
      return this.parseNode(true, true);
    }
    // XXX(chenyh): libyaml failed to parse spec 1.2, ex8.18
    if (tok.type === 'Value') {
      this.state = State.BlockMappingValue;
      return { event: emptyScalar(), mark: tok.mark };
    }
    if (tok.type === 'BlockEnd') {
      this.popState();
      this.skip();
      return { event: { type: 'MappingEnd' }, mark: tok.mark };
    }
    throw new ScanError(tok.mark, 'while parsing a block mapping, did not find expected key');
  }

  blockMappingValue() {
    const tok = this.peekToken();
    if (tok.type === 'Value') {
      this.skip();
      const inner = this.peekToken();
      if (inner.type === 'Key' || inner.type === 'Value' || inner.type === 'BlockEnd') {
        this.state = State.BlockMappingKey;
        // empty scalar
        return { event: emptyScalar(), mark: inner.mark };
      }
      this.pushState(State.BlockMappingKey);
      return this.parseNode(true, true);
    }
    this.state = State.BlockMappingKey;
    // empty scalar
    return { event: emptyScalar(), mark: tok.mark };
  }

  flowMappingKey(first) {
    if (first) {
      this.peekToken();
      this.skip();
    }
    const tok = this.peekToken();
    if (tok.type === 'FlowMappingEnd') {
      this.popState();
      this.skip();
      return { event: { type: 'MappingEnd' }, mark: tok.mark };
    }
    const mark = tok.mark;
    if (!first) {
      const sep = this.peekToken();
      if (sep.type === 'FlowEntry') {
        this.skip();
      } else {
        throw new ScanError(
          sep.mark,
          "while parsing a flow mapping, did not find expected ',' or '}'",
        );
      }
    }
    const inner = this.peekToken();
    if (inner.type === 'Key') {
      this.skip();
      const after = this.peekToken();
      if (after.type === 'Value' || after.type === 'FlowEntry' ||
        after.type === 'FlowMappingEnd') {
        this.state = State.FlowMappingValue;
        return { event: emptyScalar(), mark: after.mark };
      }
      this.pushState(State.FlowMappingValue);
      return this.parseNode(false, false);
    }
    if (inner.type === 'Value') {
      this.state = State.FlowMappingValue;
      return { event: emptyScalar(), mark: inner.mark };
    }
    if (inner.type === 'FlowMappingEnd') {
      this.popState();
      this.skip();
      return { event: { type: 'MappingEnd' }, mark };
    }
    this.pushState(State.FlowMappingEmptyValue);
    return this.parseNode(false, false);
  }

  flowMappingValue(empty) {
    if (empty) {
      const tok = this.peekToken();
      this.state = State.FlowMappingKey;
      return { event: emptyScalar(), mark: tok.mark };
    }
    const tok = this.peekToken();
    let marker;
    if (tok.type === 'Value') {
      this.skip();
      const after = this.peekToken();
      if (after.type === 'FlowEntry' || after.type === 'FlowMappingEnd') {
        marker = tok.mark;
      } else {
        this.pushState(State.FlowMappingKey);
        return this.parseNode(false, false);
      }
    } else {
      marker = tok.mark;
    }

    this.state = State.FlowMappingKey;
    return { event: emptyScalar(), mark: marker };
  }

  flowSequenceEntry(first) {
    // skip FlowSequenceStart
    if (first) {
      this.peekToken();
      this.skip();
    }
    const tok = this.peekToken();
    if (tok.type === 'FlowSequenceEnd') {
      this.popState();
      this.skip();
      return { event: { type: 'SequenceEnd' }, mark: tok.mark };
    }
    if (tok.type === 'FlowEntry' && !first) {
      this.skip();
    } else if (tok.type !== 'FlowSequenceEnd' && !first) {
      throw new ScanError(tok.mark, "while parsing a flow sequence, expected ',' or ']'");
    }
    const inner = this.peekToken();
    if (inner.type === 'FlowSequenceEnd') {
      this.popState();
      this.skip();
      return { event: { type: 'SequenceEnd' }, mark: inner.mark };
    }
    if (inner.type === 'Key') {
      this.state = State.FlowSequenceEntryMappingKey;
      this.skip();
      return { event: { type: 'MappingStart', anchor: 0 }, mark: inner.mark };
    }
    this.pushState(State.FlowSequenceEntry);
    return this.parseNode(false, false);
  }

  indentlessSequenceEntry() {
    const tok = this.peekToken();
    if (tok.type !== 'BlockEntry') {
      this.popState();
      return { event: { type: 'SequenceEnd' }, mark: tok.mark };
    }
    this.skip();
    const inner = this.peekToken();
    if (inner.type === 'BlockEntry' || inner.type === 'Key' || inner.type === 'Value' ||
      inner.type === 'BlockEnd') {
      this.state = State.IndentlessSequenceEntry;
      return { event: emptyScalar(), mark: inner.mark };
    }
    this.pushState(State.IndentlessSequenceEntry);
    return this.parseNode(true, false);
  }

  blockSequenceEntry(first) {
    // BLOCK-SEQUENCE-START
    if (first) {
      this.peekToken();
      this.skip();
    }
    const tok = this.peekToken();
    if (tok.type === 'BlockEnd') {
      this.popState();
      this.skip();
      return { event: { type: 'SequenceEnd' }, mark: tok.mark };
    }
    if (tok.type === 'BlockEntry') {
      this.skip();
      const inner = this.peekToken();
      if (inner.type === 'BlockEntry' || inner.type === 'BlockEnd') {
        this.state = State.BlockSequenceEntry;
        return { event: emptyScalar(), mark: inner.mark };
      }
      this.pushState(State.BlockSequenceEntry);
      return this.parseNode(true, false);
    }
    throw new ScanError(
      tok.mark,
      "while parsing a block collection, did not find expected '-' indicator",
    );
  }

  flowSequenceEntryMappingKey() {
    const tok = this.peekToken();
    if (tok.type === 'Value' || tok.type === 'FlowEntry' || tok.type === 'FlowSequenceEnd') {
      this.skip();
      this.state = State.FlowSequenceEntryMappingValue;
      return { event: emptyScalar(), mark: tok.mark };
    }
    this.pushState(State.FlowSequenceEntryMappingValue);
    return this.parseNode(false, false);
  }

  flowSequenceEntryMappingValue() {
    const tok = this.peekToken();
    if (tok.type === 'Value') {
      this.skip();
      this.state = State.FlowSequenceEntryMappingValue;
      const inner = this.peekToken();
      if (inner.type === 'FlowEntry' || inner.type === 'FlowSequenceEnd') {
        this.state = State.FlowSequenceEntryMappingEnd;
        return { event: emptyScalar(), mark: inner.mark };
      }
      this.pushState(State.FlowSequenceEntryMappingEnd);
      return this.parseNode(false, false);
    }
    this.state = State.FlowSequenceEntryMappingEnd;
    return { event: emptyScalar(), mark: tok.mark };
  }

  flowSequenceEntryMappingEnd() {
    this.state = State.FlowSequenceEntry;
    return { event: { type: 'MappingEnd' }, mark: this.scanner.markNow() };
  }
}
