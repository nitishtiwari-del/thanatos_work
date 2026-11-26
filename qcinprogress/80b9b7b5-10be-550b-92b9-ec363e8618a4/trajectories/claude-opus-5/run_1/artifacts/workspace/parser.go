package yaml

import "math/big"

// defaultTags is Parser.DEFAULT_TAGS.
var defaultTags = map[string]string{"!": "!", "!!": "tag:yaml.org,2002:"}

// parser turns tokens into events with a recursive descent over the grammar,
// driven by a stack of states.
type parser struct {
	*scanner
	currentEvent *Event
	yamlVersion  *Tuple
	tagHandles   map[string]string
	states       []parserState
	marks        []*Mark
	state        parserState
}

// parserState is one of the parser's state methods.
type parserState func() *Event

func newParser(stream any) *parser {
	p := &parser{scanner: newScanner(stream)}
	p.tagHandles = map[string]string{}
	p.state = p.parseStreamStart
	return p
}

func (p *parser) parserError(context *string, contextMark *Mark, problem string, problemMark *Mark) {
	raise(markedError(classParserError, context, contextMark, str(problem), problemMark, nil))
}

// checkEvent is check_event(*choices).
func (p *parser) checkEvent(choices ...string) bool {
	if p.currentEvent == nil && p.state != nil {
		p.currentEvent = p.state()
	}
	if p.currentEvent != nil {
		if len(choices) == 0 {
			return true
		}
		for _, choice := range choices {
			if p.currentEvent.Kind == choice {
				return true
			}
		}
	}
	return false
}

// peekEvent is peek_event().
func (p *parser) peekEvent() *Event {
	if p.currentEvent == nil && p.state != nil {
		p.currentEvent = p.state()
	}
	return p.currentEvent
}

// getEvent is get_event().
func (p *parser) getEvent() *Event {
	if p.currentEvent == nil && p.state != nil {
		p.currentEvent = p.state()
	}
	event := p.currentEvent
	p.currentEvent = nil
	return event
}

func (p *parser) parseStreamStart() *Event {
	token := p.getToken()
	event := &Event{Kind: StreamStartEvent, StartMark: token.StartMark, EndMark: token.EndMark,
		Encoding: token.Encoding}
	p.state = p.parseImplicitDocumentStart
	return event
}

func (p *parser) parseImplicitDocumentStart() *Event {
	if !p.checkToken(DirectiveToken, DocumentStartToken, StreamEndToken) {
		p.tagHandles = defaultTags
		token := p.peekToken()
		event := &Event{Kind: DocumentStartEvent, StartMark: token.StartMark,
			EndMark: token.StartMark, Explicit: false}
		p.states = append(p.states, p.parseDocumentEnd)
		p.state = p.parseBlockNode
		return event
	}
	return p.parseDocumentStart()
}

func (p *parser) parseDocumentStart() *Event {
	for p.checkToken(DocumentEndToken) {
		p.getToken()
	}
	var event *Event
	if !p.checkToken(StreamEndToken) {
		token := p.peekToken()
		startMark := token.StartMark
		version, tags := p.processDirectives()
		if !p.checkToken(DocumentStartToken) {
			p.parserError(nil, nil,
				"expected '<document start>', but found "+reprStr(p.peekToken().ID),
				p.peekToken().StartMark)
		}
		token = p.getToken()
		event = &Event{Kind: DocumentStartEvent, StartMark: startMark, EndMark: token.EndMark,
			Explicit: true, Version: version, Tags: tags}
		p.states = append(p.states, p.parseDocumentEnd)
		p.state = p.parseDocumentContent
	} else {
		token := p.getToken()
		event = &Event{Kind: StreamEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
		p.state = nil
	}
	return event
}

func (p *parser) parseDocumentEnd() *Event {
	token := p.peekToken()
	startMark := token.StartMark
	endMark := token.StartMark
	explicit := false
	if p.checkToken(DocumentEndToken) {
		token = p.getToken()
		endMark = token.EndMark
		explicit = true
	}
	event := &Event{Kind: DocumentEndEvent, StartMark: startMark, EndMark: endMark,
		Explicit: explicit}
	p.state = p.parseDocumentStart
	return event
}

func (p *parser) parseDocumentContent() *Event {
	if p.checkToken(DirectiveToken, DocumentStartToken, DocumentEndToken, StreamEndToken) {
		event := processEmptyScalar(p.peekToken().StartMark)
		p.state = p.popState()
		return event
	}
	return p.parseBlockNode()
}

func (p *parser) popState() parserState {
	state := p.states[len(p.states)-1]
	p.states = p.states[:len(p.states)-1]
	return state
}

func (p *parser) processDirectives() (*Tuple, map[string]string) {
	p.yamlVersion = nil
	p.tagHandles = map[string]string{}
	for p.checkToken(DirectiveToken) {
		token := p.getToken()
		switch token.Name {
		case "YAML":
			if p.yamlVersion != nil {
				p.parserError(nil, nil, "found duplicate YAML directive", token.StartMark)
			}
			value := token.Value.(*Tuple)
			major := value.Items[0].(*big.Int)
			if major.Cmp(big.NewInt(1)) != 0 {
				p.parserError(nil, nil,
					"found incompatible YAML document (version 1.* is required)", token.StartMark)
			}
			p.yamlVersion = value
		case "TAG":
			value := token.Value.(*Tuple)
			handle := value.Items[0].(string)
			prefix := value.Items[1].(string)
			if _, ok := p.tagHandles[handle]; ok {
				p.parserError(nil, nil, "duplicate tag handle "+reprStr(handle), token.StartMark)
			}
			p.tagHandles[handle] = prefix
		}
	}
	var tags map[string]string
	if len(p.tagHandles) > 0 {
		tags = map[string]string{}
		for handle, prefix := range p.tagHandles {
			tags[handle] = prefix
		}
	}
	for key, value := range defaultTags {
		if _, ok := p.tagHandles[key]; !ok {
			p.tagHandles[key] = value
		}
	}
	return p.yamlVersion, tags
}

func (p *parser) parseBlockNode() *Event { return p.parseNode(true, false) }

func (p *parser) parseFlowNode() *Event { return p.parseNode(false, false) }

func (p *parser) parseBlockNodeOrIndentlessSequence() *Event { return p.parseNode(true, true) }

func (p *parser) parseNode(block, indentlessSequence bool) *Event {
	if p.checkToken(AliasToken) {
		token := p.getToken()
		anchor := token.Value.(string)
		event := &Event{Kind: AliasEvent, Anchor: &anchor,
			StartMark: token.StartMark, EndMark: token.EndMark}
		p.state = p.popState()
		return event
	}
	var anchor *string
	var tagValue *Tuple
	var startMark, endMark, tagMark *Mark
	if p.checkToken(AnchorToken) {
		token := p.getToken()
		startMark = token.StartMark
		endMark = token.EndMark
		value := token.Value.(string)
		anchor = &value
		if p.checkToken(TagToken) {
			token = p.getToken()
			tagMark = token.StartMark
			endMark = token.EndMark
			tagValue = token.Value.(*Tuple)
		}
	} else if p.checkToken(TagToken) {
		token := p.getToken()
		startMark = token.StartMark
		tagMark = token.StartMark
		endMark = token.EndMark
		tagValue = token.Value.(*Tuple)
		if p.checkToken(AnchorToken) {
			token = p.getToken()
			endMark = token.EndMark
			value := token.Value.(string)
			anchor = &value
		}
	}
	var tag *string
	if tagValue != nil {
		suffix := tagValue.Items[1].(string)
		if handle, ok := tagValue.Items[0].(string); ok {
			prefix, known := p.tagHandles[handle]
			if !known {
				p.parserError(str("while parsing a node"), startMark,
					"found undefined tag handle "+reprStr(handle), tagMark)
			}
			tag = str(prefix + suffix)
		} else {
			tag = str(suffix)
		}
	}
	if startMark == nil {
		startMark = p.peekToken().StartMark
		endMark = startMark
	}
	implicit := tag == nil || *tag == "!"
	if indentlessSequence && p.checkToken(BlockEntryToken) {
		endMark = p.peekToken().EndMark
		event := &Event{Kind: SequenceStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit}, StartMark: startMark, EndMark: endMark}
		p.state = p.parseIndentlessSequenceEntry
		return event
	}
	switch {
	case p.checkToken(ScalarToken):
		token := p.getToken()
		endMark = token.EndMark
		var pair [2]bool
		switch {
		case (token.Plain && tag == nil) || (tag != nil && *tag == "!"):
			pair = [2]bool{true, false}
		case tag == nil:
			pair = [2]bool{false, true}
		default:
			pair = [2]bool{false, false}
		}
		event := &Event{Kind: ScalarEvent, Anchor: anchor, Tag: tag, Implicit: pair,
			Value: token.Value.(string), StartMark: startMark, EndMark: endMark,
			Style: token.Style}
		p.state = p.popState()
		return event
	case p.checkToken(FlowSequenceStartToken):
		endMark = p.peekToken().EndMark
		flow := true
		event := &Event{Kind: SequenceStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit}, StartMark: startMark, EndMark: endMark,
			FlowStyle: &flow}
		p.state = p.parseFlowSequenceFirstEntry
		return event
	case p.checkToken(FlowMappingStartToken):
		endMark = p.peekToken().EndMark
		flow := true
		event := &Event{Kind: MappingStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit}, StartMark: startMark, EndMark: endMark,
			FlowStyle: &flow}
		p.state = p.parseFlowMappingFirstKey
		return event
	case block && p.checkToken(BlockSequenceStartToken):
		endMark = p.peekToken().StartMark
		flow := false
		event := &Event{Kind: SequenceStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit}, StartMark: startMark, EndMark: endMark,
			FlowStyle: &flow}
		p.state = p.parseBlockSequenceFirstEntry
		return event
	case block && p.checkToken(BlockMappingStartToken):
		endMark = p.peekToken().StartMark
		flow := false
		event := &Event{Kind: MappingStartEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit}, StartMark: startMark, EndMark: endMark,
			FlowStyle: &flow}
		p.state = p.parseBlockMappingFirstKey
		return event
	case anchor != nil || tag != nil:
		event := &Event{Kind: ScalarEvent, Anchor: anchor, Tag: tag,
			Implicit: [2]bool{implicit, false}, Value: "",
			StartMark: startMark, EndMark: endMark}
		p.state = p.popState()
		return event
	}
	node := "flow"
	if block {
		node = "block"
	}
	token := p.peekToken()
	p.parserError(str("while parsing a "+node+" node"), startMark,
		"expected the node content, but found "+reprStr(token.ID), token.StartMark)
	return nil
}

func (p *parser) parseBlockSequenceFirstEntry() *Event {
	token := p.getToken()
	p.marks = append(p.marks, token.StartMark)
	return p.parseBlockSequenceEntry()
}

func (p *parser) parseBlockSequenceEntry() *Event {
	if p.checkToken(BlockEntryToken) {
		token := p.getToken()
		if !p.checkToken(BlockEntryToken, BlockEndToken) {
			p.states = append(p.states, p.parseBlockSequenceEntry)
			return p.parseBlockNode()
		}
		p.state = p.parseBlockSequenceEntry
		return processEmptyScalar(token.EndMark)
	}
	if !p.checkToken(BlockEndToken) {
		token := p.peekToken()
		p.parserError(str("while parsing a block collection"), p.marks[len(p.marks)-1],
			"expected <block end>, but found "+reprStr(token.ID), token.StartMark)
	}
	token := p.getToken()
	event := &Event{Kind: SequenceEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	p.state = p.popState()
	p.marks = p.marks[:len(p.marks)-1]
	return event
}

func (p *parser) parseIndentlessSequenceEntry() *Event {
	if p.checkToken(BlockEntryToken) {
		token := p.getToken()
		if !p.checkToken(BlockEntryToken, KeyToken, ValueToken, BlockEndToken) {
			p.states = append(p.states, p.parseIndentlessSequenceEntry)
			return p.parseBlockNode()
		}
		p.state = p.parseIndentlessSequenceEntry
		return processEmptyScalar(token.EndMark)
	}
	token := p.peekToken()
	event := &Event{Kind: SequenceEndEvent, StartMark: token.StartMark, EndMark: token.StartMark}
	p.state = p.popState()
	return event
}

func (p *parser) parseBlockMappingFirstKey() *Event {
	token := p.getToken()
	p.marks = append(p.marks, token.StartMark)
	return p.parseBlockMappingKey()
}

func (p *parser) parseBlockMappingKey() *Event {
	if p.checkToken(KeyToken) {
		token := p.getToken()
		if !p.checkToken(KeyToken, ValueToken, BlockEndToken) {
			p.states = append(p.states, p.parseBlockMappingValue)
			return p.parseBlockNodeOrIndentlessSequence()
		}
		p.state = p.parseBlockMappingValue
		return processEmptyScalar(token.EndMark)
	}
	if !p.checkToken(BlockEndToken) {
		token := p.peekToken()
		p.parserError(str("while parsing a block mapping"), p.marks[len(p.marks)-1],
			"expected <block end>, but found "+reprStr(token.ID), token.StartMark)
	}
	token := p.getToken()
	event := &Event{Kind: MappingEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	p.state = p.popState()
	p.marks = p.marks[:len(p.marks)-1]
	return event
}

func (p *parser) parseBlockMappingValue() *Event {
	if p.checkToken(ValueToken) {
		token := p.getToken()
		if !p.checkToken(KeyToken, ValueToken, BlockEndToken) {
			p.states = append(p.states, p.parseBlockMappingKey)
			return p.parseBlockNodeOrIndentlessSequence()
		}
		p.state = p.parseBlockMappingKey
		return processEmptyScalar(token.EndMark)
	}
	p.state = p.parseBlockMappingKey
	token := p.peekToken()
	return processEmptyScalar(token.StartMark)
}

func (p *parser) parseFlowSequenceFirstEntry() *Event {
	token := p.getToken()
	p.marks = append(p.marks, token.StartMark)
	return p.parseFlowSequenceEntry(true)
}

func (p *parser) parseFlowSequenceNextEntry() *Event { return p.parseFlowSequenceEntry(false) }

func (p *parser) parseFlowSequenceEntry(first bool) *Event {
	if !p.checkToken(FlowSequenceEndToken) {
		if !first {
			if p.checkToken(FlowEntryToken) {
				p.getToken()
			} else {
				token := p.peekToken()
				p.parserError(str("while parsing a flow sequence"), p.marks[len(p.marks)-1],
					"expected ',' or ']', but got "+reprStr(token.ID), token.StartMark)
			}
		}
		if p.checkToken(KeyToken) {
			token := p.peekToken()
			flow := true
			event := &Event{Kind: MappingStartEvent, Implicit: [2]bool{true},
				StartMark: token.StartMark, EndMark: token.EndMark, FlowStyle: &flow}
			p.state = p.parseFlowSequenceEntryMappingKey
			return event
		} else if !p.checkToken(FlowSequenceEndToken) {
			p.states = append(p.states, p.parseFlowSequenceNextEntry)
			return p.parseFlowNode()
		}
	}
	token := p.getToken()
	event := &Event{Kind: SequenceEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	p.state = p.popState()
	p.marks = p.marks[:len(p.marks)-1]
	return event
}

func (p *parser) parseFlowSequenceEntryMappingKey() *Event {
	token := p.getToken()
	if !p.checkToken(ValueToken, FlowEntryToken, FlowSequenceEndToken) {
		p.states = append(p.states, p.parseFlowSequenceEntryMappingValue)
		return p.parseFlowNode()
	}
	p.state = p.parseFlowSequenceEntryMappingValue
	return processEmptyScalar(token.EndMark)
}

func (p *parser) parseFlowSequenceEntryMappingValue() *Event {
	if p.checkToken(ValueToken) {
		token := p.getToken()
		if !p.checkToken(FlowEntryToken, FlowSequenceEndToken) {
			p.states = append(p.states, p.parseFlowSequenceEntryMappingEnd)
			return p.parseFlowNode()
		}
		p.state = p.parseFlowSequenceEntryMappingEnd
		return processEmptyScalar(token.EndMark)
	}
	p.state = p.parseFlowSequenceEntryMappingEnd
	token := p.peekToken()
	return processEmptyScalar(token.StartMark)
}

func (p *parser) parseFlowSequenceEntryMappingEnd() *Event {
	p.state = p.parseFlowSequenceNextEntry
	token := p.peekToken()
	return &Event{Kind: MappingEndEvent, StartMark: token.StartMark, EndMark: token.StartMark}
}

func (p *parser) parseFlowMappingFirstKey() *Event {
	token := p.getToken()
	p.marks = append(p.marks, token.StartMark)
	return p.parseFlowMappingKey(true)
}

func (p *parser) parseFlowMappingNextKey() *Event { return p.parseFlowMappingKey(false) }

func (p *parser) parseFlowMappingKey(first bool) *Event {
	if !p.checkToken(FlowMappingEndToken) {
		if !first {
			if p.checkToken(FlowEntryToken) {
				p.getToken()
			} else {
				token := p.peekToken()
				p.parserError(str("while parsing a flow mapping"), p.marks[len(p.marks)-1],
					"expected ',' or '}', but got "+reprStr(token.ID), token.StartMark)
			}
		}
		if p.checkToken(KeyToken) {
			token := p.getToken()
			if !p.checkToken(ValueToken, FlowEntryToken, FlowMappingEndToken) {
				p.states = append(p.states, p.parseFlowMappingValue)
				return p.parseFlowNode()
			}
			p.state = p.parseFlowMappingValue
			return processEmptyScalar(token.EndMark)
		} else if !p.checkToken(FlowMappingEndToken) {
			p.states = append(p.states, p.parseFlowMappingEmptyValue)
			return p.parseFlowNode()
		}
	}
	token := p.getToken()
	event := &Event{Kind: MappingEndEvent, StartMark: token.StartMark, EndMark: token.EndMark}
	p.state = p.popState()
	p.marks = p.marks[:len(p.marks)-1]
	return event
}

func (p *parser) parseFlowMappingValue() *Event {
	if p.checkToken(ValueToken) {
		token := p.getToken()
		if !p.checkToken(FlowEntryToken, FlowMappingEndToken) {
			p.states = append(p.states, p.parseFlowMappingNextKey)
			return p.parseFlowNode()
		}
		p.state = p.parseFlowMappingNextKey
		return processEmptyScalar(token.EndMark)
	}
	p.state = p.parseFlowMappingNextKey
	token := p.peekToken()
	return processEmptyScalar(token.StartMark)
}

func (p *parser) parseFlowMappingEmptyValue() *Event {
	p.state = p.parseFlowMappingNextKey
	return processEmptyScalar(p.peekToken().StartMark)
}

func processEmptyScalar(mark *Mark) *Event {
	return &Event{Kind: ScalarEvent, Implicit: [2]bool{true, false}, Value: "",
		StartMark: mark, EndMark: mark}
}
