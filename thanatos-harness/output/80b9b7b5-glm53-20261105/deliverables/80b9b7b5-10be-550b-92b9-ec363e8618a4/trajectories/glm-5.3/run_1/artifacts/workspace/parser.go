package yaml

import "math/big"

// parserState is the part of a loader that turns tokens into events.
type parserState struct {
	currentEvent *Event
	yamlVersion  *Tuple
	tagHandles   map[string]string
	states       []parseStateFunc
	marks        []*Mark
	state        parseStateFunc
}

type parseStateFunc func(*loader) *Event

func parserError(context *string, contextMark *Mark, problem string, problemMark *Mark) *MarkedError {
	return markedError("ParserError", context, contextMark, problem, problemMark)
}

// defaultTagHandles is the Parser's DEFAULT_TAGS.
func defaultTagHandles() map[string]string {
	return map[string]string{"!": "!", "!!": "tag:yaml.org,2002:"}
}

func (l *loader) initParser() {
	l.currentEvent = nil
	l.yamlVersion = nil
	l.tagHandles = nil
	l.states = nil
	l.marks = nil
	l.state = (*loader).parseStreamStart
}

func (l *loader) checkEvent(choices ...string) bool {
	if l.currentEvent == nil {
		if l.state != nil {
			l.currentEvent = l.state(l)
		}
	}
	if l.currentEvent != nil {
		if len(choices) == 0 {
			return true
		}
		for _, c := range choices {
			if l.currentEvent.Kind == c {
				return true
			}
		}
	}
	return false
}

func (l *loader) peekEvent() *Event {
	if l.currentEvent == nil {
		if l.state != nil {
			l.currentEvent = l.state(l)
		}
	}
	return l.currentEvent
}

func (l *loader) getEvent() *Event {
	if l.currentEvent == nil {
		if l.state != nil {
			l.currentEvent = l.state(l)
		}
	}
	value := l.currentEvent
	l.currentEvent = nil
	return value
}

func (l *loader) parseStreamStart() *Event {
	token := l.getToken()
	encoding := (*string)(nil)
	if token.Encoding != nil {
		encoding = token.Encoding
	}
	event := &Event{Kind: StreamStartEvent, Encoding: encoding,
		StartMark: token.StartMark, EndMark: token.EndMark}
	l.state = (*loader).parseImplicitDocumentStart
	return event
}

func (l *loader) parseImplicitDocumentStart() *Event {
	if !l.checkToken(DirectiveToken, DocumentStartToken, StreamEndToken) {
		l.tagHandles = defaultTagHandles()
		token := l.peekToken()
		startMark := token.StartMark
		event := &Event{Kind: DocumentStartEvent, Explicit: false,
			StartMark: startMark, EndMark: startMark}
		l.states = append(l.states, (*loader).parseDocumentEnd)
		l.state = (*loader).parseBlockNode
		return event
	}
	return l.parseDocumentStart()
}

func (l *loader) parseDocumentStart() *Event {
	for l.checkToken(DocumentEndToken) {
		l.getToken()
	}
	if !l.checkToken(StreamEndToken) {
		token := l.peekToken()
		startMark := token.StartMark
		version, tags := l.processDirectives()
		if !l.checkToken(DocumentStartToken) {
			next := l.peekToken()
			throw(parserError(nil, nil,
				"expected '<document start>', but found "+pyReprStringOf(next.ID),
				next.StartMark))
		}
		token = l.getToken()
		event := &Event{Kind: DocumentStartEvent, Explicit: true,
			Version: version, Tags: tags, StartMark: startMark, EndMark: token.EndMark}
		l.states = append(l.states, (*loader).parseDocumentEnd)
		l.state = (*loader).parseDocumentContent
		return event
	}
	token := l.getToken()
	event := &Event{Kind: StreamEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	l.state = nil
	return event
}

func (l *loader) parseDocumentEnd() *Event {
	token := l.peekToken()
	startMark := token.StartMark
	endMark := startMark
	explicit := false
	if l.checkToken(DocumentEndToken) {
		token = l.getToken()
		endMark = token.EndMark
		explicit = true
	}
	event := &Event{Kind: DocumentEndEvent, Explicit: explicit,
		StartMark: startMark, EndMark: endMark}
	l.state = (*loader).parseDocumentStart
	return event
}

func (l *loader) parseDocumentContent() *Event {
	if l.checkToken(DirectiveToken, DocumentStartToken, DocumentEndToken, StreamEndToken) {
		event := l.processEmptyScalar(l.peekToken().StartMark)
		l.state = l.states[len(l.states)-1]
		l.states = l.states[:len(l.states)-1]
		return event
	}
	return l.parseBlockNode()
}

func (l *loader) processDirectives() (*Tuple, map[string]string) {
	l.yamlVersion = nil
	l.tagHandles = make(map[string]string)
	for l.checkToken(DirectiveToken) {
		token := l.getToken()
		if token.Name == "YAML" {
			if l.yamlVersion != nil {
				throw(parserError(nil, nil, "found duplicate YAML directive", token.StartMark))
			}
			major := token.Value.(*Tuple).Items[0].(*big.Int)
			if major.Cmp(big.NewInt(1)) != 0 {
				throw(parserError(nil, nil,
					"found incompatible YAML document (version 1.* is required)", token.StartMark))
			}
			l.yamlVersion = token.Value.(*Tuple)
		} else if token.Name == "TAG" {
			items := token.Value.(*Tuple).Items
			handle, _ := items[0].(string)
			prefix := items[1].(string)
			if _, ok := l.tagHandles[handle]; ok {
				throw(parserError(nil, nil,
					"duplicate tag handle "+pyReprStringOf(handle), token.StartMark))
			}
			l.tagHandles[handle] = prefix
		}
	}
	var value map[string]string
	if len(l.tagHandles) > 0 {
		value = make(map[string]string, len(l.tagHandles))
		for k, v := range l.tagHandles {
			value[k] = v
		}
	}
	for _, key := range []string{"!", "!!"} {
		if _, ok := l.tagHandles[key]; !ok {
			l.tagHandles[key] = defaultTagHandles()[key]
		}
	}
	return l.yamlVersion, value
}

func (l *loader) parseBlockNode() *Event { return l.parseNode(true, false) }

func (l *loader) parseFlowNode() *Event { return l.parseNode(false, false) }

func (l *loader) parseBlockNodeOrIndentlessSequence() *Event { return l.parseNode(true, true) }

func (l *loader) parseNode(block, indentlessSequence bool) *Event {
	if l.checkToken(AliasToken) {
		token := l.getToken()
		anchor := token.Value.(string)
		event := &Event{Kind: AliasEvent, Anchor: &anchor,
			StartMark: token.StartMark, EndMark: token.EndMark}
		l.state = l.popState()
		return event
	}
	var anchor *string
	var tag *string
	var tagTuple *Tuple
	var startMark *Mark
	var endMark *Mark
	var tagMark *Mark
	if l.checkToken(AnchorToken) {
		token := l.getToken()
		startMark = token.StartMark
		endMark = token.EndMark
		a := token.Value.(string)
		anchor = &a
		if l.checkToken(TagToken) {
			token = l.getToken()
			tagMark = token.StartMark
			endMark = token.EndMark
			tagTuple = token.Value.(*Tuple)
		}
	} else if l.checkToken(TagToken) {
		token := l.getToken()
		startMark = token.StartMark
		tagMark = token.StartMark
		endMark = token.EndMark
		tagTuple = token.Value.(*Tuple)
		if l.checkToken(AnchorToken) {
			token = l.getToken()
			endMark = token.EndMark
			a := token.Value.(string)
			anchor = &a
		}
	}
	if tagTuple != nil {
		handle, _ := tagTuple.Items[0].(string)
		suffix, _ := tagTuple.Items[1].(string)
		if tagTuple.Items[0] != nil {
			prefix, ok := l.tagHandles[handle]
			if !ok {
				throw(parserError(strPtr("while parsing a node"), startMark,
					"found undefined tag handle "+pyReprStringOf(handle), tagMark))
			}
			joined := prefix + suffix
			tag = &joined
		} else {
			tag = &suffix
		}
	}
	if startMark == nil {
		startMark = l.peekToken().StartMark
		endMark = startMark
	}
	var event *Event
	implicit := tag == nil || *tag == "!"
	if indentlessSequence && l.checkToken(BlockEntryToken) {
		endMark = l.peekToken().EndMark
		event = &Event{Kind: SequenceStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit, false}, StartMark: startMark, EndMark: endMark}
		l.state = (*loader).parseIndentlessSequenceEntry
		return event
	}
	if l.checkToken(ScalarToken) {
		token := l.getToken()
		endMark = token.EndMark
		var implicitPair [2]bool
		plain := token.Plain
		switch {
		case (plain && tag == nil) || (tag != nil && *tag == "!"):
			implicitPair = [2]bool{true, false}
		case tag == nil:
			implicitPair = [2]bool{false, true}
		default:
			implicitPair = [2]bool{false, false}
		}
		event = &Event{Kind: ScalarEvent, Anchor: anchor, Tag: tag, Implicit: implicitPair,
			Value: token.Value.(string), Style: token.Style,
			StartMark: startMark, EndMark: endMark}
		l.state = l.popState()
		return event
	}
	flowTrue := true
	flowFalse := false
	switch {
	case l.checkToken(FlowSequenceStartToken):
		endMark = l.peekToken().EndMark
		event = &Event{Kind: SequenceStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit, false}, FlowStyle: &flowTrue,
			StartMark: startMark, EndMark: endMark}
		l.state = (*loader).parseFlowSequenceFirstEntry
		return event
	case l.checkToken(FlowMappingStartToken):
		endMark = l.peekToken().EndMark
		event = &Event{Kind: MappingStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit, false}, FlowStyle: &flowTrue,
			StartMark: startMark, EndMark: endMark}
		l.state = (*loader).parseFlowMappingFirstKey
		return event
	case block && l.checkToken(BlockSequenceStartToken):
		endMark = l.peekToken().StartMark
		event = &Event{Kind: SequenceStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit, false}, FlowStyle: &flowFalse,
			StartMark: startMark, EndMark: endMark}
		l.state = (*loader).parseBlockSequenceFirstEntry
		return event
	case block && l.checkToken(BlockMappingStartToken):
		endMark = l.peekToken().StartMark
		event = &Event{Kind: MappingStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit, false}, FlowStyle: &flowFalse,
			StartMark: startMark, EndMark: endMark}
		l.state = (*loader).parseBlockMappingFirstKey
		return event
	case anchor != nil || tag != nil:
		event = &Event{Kind: ScalarEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit, false}, Value: "",
			StartMark: startMark, EndMark: endMark}
		l.state = l.popState()
		return event
	default:
		node := "flow"
		if block {
			node = "block"
		}
		token := l.peekToken()
		throw(parserError(strPtr("while parsing a "+node+" node"), startMark,
			"expected the node content, but found "+pyReprStringOf(token.ID), token.StartMark))
	}
	return event
}

func (l *loader) popState() parseStateFunc {
	if len(l.states) == 0 {
		return nil
	}
	s := l.states[len(l.states)-1]
	l.states = l.states[:len(l.states)-1]
	return s
}

func (l *loader) parseBlockSequenceFirstEntry() *Event {
	token := l.getToken()
	l.marks = append(l.marks, token.StartMark)
	return l.parseBlockSequenceEntry()
}

func (l *loader) parseBlockSequenceEntry() *Event {
	if l.checkToken(BlockEntryToken) {
		token := l.getToken()
		if !l.checkToken(BlockEntryToken, BlockEndToken) {
			l.states = append(l.states, (*loader).parseBlockSequenceEntry)
			return l.parseBlockNode()
		}
		l.state = (*loader).parseBlockSequenceEntry
		return l.processEmptyScalar(token.EndMark)
	}
	if !l.checkToken(BlockEndToken) {
		token := l.peekToken()
		throw(parserError(strPtr("while parsing a block collection"), l.marks[len(l.marks)-1],
			"expected <block end>, but found "+pyReprStringOf(token.ID), token.StartMark))
	}
	token := l.getToken()
	event := &Event{Kind: SequenceEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	l.state = l.popState()
	l.marks = l.marks[:len(l.marks)-1]
	return event
}

func (l *loader) parseIndentlessSequenceEntry() *Event {
	if l.checkToken(BlockEntryToken) {
		token := l.getToken()
		if !l.checkToken(BlockEntryToken, KeyToken, ValueToken, BlockEndToken) {
			l.states = append(l.states, (*loader).parseIndentlessSequenceEntry)
			return l.parseBlockNode()
		}
		l.state = (*loader).parseIndentlessSequenceEntry
		return l.processEmptyScalar(token.EndMark)
	}
	token := l.peekToken()
	event := &Event{Kind: SequenceEndEvent, StartMark: token.StartMark, EndMark: token.StartMark}
	l.state = l.popState()
	return event
}

func (l *loader) parseBlockMappingFirstKey() *Event {
	token := l.getToken()
	l.marks = append(l.marks, token.StartMark)
	return l.parseBlockMappingKey()
}

func (l *loader) parseBlockMappingKey() *Event {
	if l.checkToken(KeyToken) {
		token := l.getToken()
		if !l.checkToken(KeyToken, ValueToken, BlockEndToken) {
			l.states = append(l.states, (*loader).parseBlockMappingValue)
			return l.parseBlockNodeOrIndentlessSequence()
		}
		l.state = (*loader).parseBlockMappingValue
		return l.processEmptyScalar(token.EndMark)
	}
	if !l.checkToken(BlockEndToken) {
		token := l.peekToken()
		throw(parserError(strPtr("while parsing a block mapping"), l.marks[len(l.marks)-1],
			"expected <block end>, but found "+pyReprStringOf(token.ID), token.StartMark))
	}
	token := l.getToken()
	event := &Event{Kind: MappingEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	l.state = l.popState()
	l.marks = l.marks[:len(l.marks)-1]
	return event
}

func (l *loader) parseBlockMappingValue() *Event {
	if l.checkToken(ValueToken) {
		token := l.getToken()
		if !l.checkToken(KeyToken, ValueToken, BlockEndToken) {
			l.states = append(l.states, (*loader).parseBlockMappingKey)
			return l.parseBlockNodeOrIndentlessSequence()
		}
		l.state = (*loader).parseBlockMappingKey
		return l.processEmptyScalar(token.EndMark)
	}
	l.state = (*loader).parseBlockMappingKey
	token := l.peekToken()
	return l.processEmptyScalar(token.StartMark)
}

func (l *loader) parseFlowSequenceFirstEntry() *Event {
	token := l.getToken()
	l.marks = append(l.marks, token.StartMark)
	return l.parseFlowSequenceEntry(true)
}

func (l *loader) parseFlowSequenceEntry(first bool) *Event {
	if !l.checkToken(FlowSequenceEndToken) {
		if !first {
			if l.checkToken(FlowEntryToken) {
				l.getToken()
			} else {
				token := l.peekToken()
				throw(parserError(strPtr("while parsing a flow sequence"), l.marks[len(l.marks)-1],
					"expected ',' or ']', but got "+pyReprStringOf(token.ID), token.StartMark))
			}
		}
		if l.checkToken(KeyToken) {
			token := l.peekToken()
			event := &Event{Kind: MappingStartEvent, Implicit: [2]bool{true, true},
				FlowStyle: boolPtr(true), StartMark: token.StartMark, EndMark: token.EndMark}
			l.state = (*loader).parseFlowSequenceEntryMappingKey
			return event
		} else if !l.checkToken(FlowSequenceEndToken) {
			l.states = append(l.states, (*loader).parseFlowSequenceEntryState)
			return l.parseFlowNode()
		}
	}
	token := l.getToken()
	event := &Event{Kind: SequenceEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	l.state = l.popState()
	l.marks = l.marks[:len(l.marks)-1]
	return event
}

func (l *loader) parseFlowSequenceEntryState() *Event { return l.parseFlowSequenceEntry(false) }

func (l *loader) parseFlowSequenceEntryMappingKey() *Event {
	token := l.getToken()
	if !l.checkToken(ValueToken, FlowEntryToken, FlowSequenceEndToken) {
		l.states = append(l.states, (*loader).parseFlowSequenceEntryMappingValue)
		return l.parseFlowNode()
	}
	l.state = (*loader).parseFlowSequenceEntryMappingValue
	return l.processEmptyScalar(token.EndMark)
}

func (l *loader) parseFlowSequenceEntryMappingValue() *Event {
	if l.checkToken(ValueToken) {
		token := l.getToken()
		if !l.checkToken(FlowEntryToken, FlowSequenceEndToken) {
			l.states = append(l.states, (*loader).parseFlowSequenceEntryMappingEnd)
			return l.parseFlowNode()
		}
		l.state = (*loader).parseFlowSequenceEntryMappingEnd
		return l.processEmptyScalar(token.EndMark)
	}
	l.state = (*loader).parseFlowSequenceEntryMappingEnd
	token := l.peekToken()
	return l.processEmptyScalar(token.StartMark)
}

func (l *loader) parseFlowSequenceEntryMappingEnd() *Event {
	l.state = (*loader).parseFlowSequenceEntryState
	token := l.peekToken()
	return &Event{Kind: MappingEndEvent, StartMark: token.StartMark, EndMark: token.StartMark}
}

func (l *loader) parseFlowMappingFirstKey() *Event {
	token := l.getToken()
	l.marks = append(l.marks, token.StartMark)
	return l.parseFlowMappingKey(true)
}

func (l *loader) parseFlowMappingKey(first bool) *Event {
	if !l.checkToken(FlowMappingEndToken) {
		if !first {
			if l.checkToken(FlowEntryToken) {
				l.getToken()
			} else {
				token := l.peekToken()
				throw(parserError(strPtr("while parsing a flow mapping"), l.marks[len(l.marks)-1],
					"expected ',' or '}', but got "+pyReprStringOf(token.ID), token.StartMark))
			}
		}
		if l.checkToken(KeyToken) {
			token := l.getToken()
			if !l.checkToken(ValueToken, FlowEntryToken, FlowMappingEndToken) {
				l.states = append(l.states, (*loader).parseFlowMappingValue)
				return l.parseFlowNode()
			}
			l.state = (*loader).parseFlowMappingValue
			return l.processEmptyScalar(token.EndMark)
		} else if !l.checkToken(FlowMappingEndToken) {
			l.states = append(l.states, (*loader).parseFlowMappingEmptyValue)
			return l.parseFlowNode()
		}
	}
	token := l.getToken()
	event := &Event{Kind: MappingEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	l.state = l.popState()
	l.marks = l.marks[:len(l.marks)-1]
	return event
}

func (l *loader) parseFlowMappingValue() *Event {
	if l.checkToken(ValueToken) {
		token := l.getToken()
		if !l.checkToken(FlowEntryToken, FlowMappingEndToken) {
			l.states = append(l.states, (*loader).parseFlowMappingKeyState)
			return l.parseFlowNode()
		}
		l.state = (*loader).parseFlowMappingKeyState
		return l.processEmptyScalar(token.EndMark)
	}
	l.state = (*loader).parseFlowMappingKeyState
	token := l.peekToken()
	return l.processEmptyScalar(token.StartMark)
}

func (l *loader) parseFlowMappingKeyState() *Event { return l.parseFlowMappingKey(false) }

func (l *loader) parseFlowMappingEmptyValue() *Event {
	l.state = (*loader).parseFlowMappingKeyState
	return l.processEmptyScalar(l.peekToken().StartMark)
}

func (l *loader) processEmptyScalar(mark *Mark) *Event {
	return &Event{Kind: ScalarEvent, Implicit: [2]bool{true, false}, Value: "",
		StartMark: mark, EndMark: mark}
}

func boolPtr(b bool) *bool { return &b }
