package yaml

// composer builds the representation graph of a document from its events.
type composer struct {
	*parser
	resolver *resolver
	anchors  map[string]*Node
}

func newComposer(stream any, hasImplicit bool) *composer {
	return &composer{
		parser:   newParser(stream),
		resolver: &resolver{hasImplicit: hasImplicit},
		anchors:  map[string]*Node{},
	}
}

func (c *composer) composerError(context *string, contextMark *Mark, problem string, problemMark *Mark) {
	raise(markedError(classComposerError, context, contextMark, str(problem), problemMark, nil))
}

// checkNode is check_node().
func (c *composer) checkNode() bool {
	if c.checkEvent(StreamStartEvent) {
		c.getEvent()
	}
	return !c.checkEvent(StreamEndEvent)
}

// getNode is get_node().
func (c *composer) getNode() *Node {
	if !c.checkEvent(StreamEndEvent) {
		return c.composeDocument()
	}
	return nil
}

// getSingleNode is get_single_node().
func (c *composer) getSingleNode() *Node {
	c.getEvent()
	var document *Node
	if !c.checkEvent(StreamEndEvent) {
		document = c.composeDocument()
	}
	if !c.checkEvent(StreamEndEvent) {
		event := c.getEvent()
		c.composerError(str("expected a single document in the stream"), document.StartMark,
			"but found another document", event.StartMark)
	}
	c.getEvent()
	return document
}

func (c *composer) composeDocument() *Node {
	c.getEvent()
	node := c.composeNode()
	c.getEvent()
	c.anchors = map[string]*Node{}
	return node
}

func (c *composer) composeNode() *Node {
	if c.checkEvent(AliasEvent) {
		event := c.getEvent()
		anchor := *event.Anchor
		node, ok := c.anchors[anchor]
		if !ok {
			c.composerError(nil, nil, "found undefined alias "+reprStr(anchor), event.StartMark)
		}
		return node
	}
	event := c.peekEvent()
	var anchor *string
	if event.Anchor != nil {
		anchor = event.Anchor
		if first, ok := c.anchors[*anchor]; ok {
			c.composerError(str("found duplicate anchor "+reprStr(*anchor)+"; first occurrence"),
				first.StartMark, "second occurrence", event.StartMark)
		}
	}
	switch {
	case c.checkEvent(ScalarEvent):
		return c.composeScalarNode(anchor)
	case c.checkEvent(SequenceStartEvent):
		return c.composeSequenceNode(anchor)
	default:
		return c.composeMappingNode(anchor)
	}
}

func (c *composer) composeScalarNode(anchor *string) *Node {
	event := c.getEvent()
	tag := ""
	if event.Tag != nil {
		tag = *event.Tag
	}
	if event.Tag == nil || tag == "!" {
		tag = c.resolver.resolve(ScalarNode, event.Value, event.Implicit[0])
	}
	node := &Node{Kind: ScalarNode, ID: nodeIDs[ScalarNode], Tag: tag, Value: event.Value,
		StartMark: event.StartMark, EndMark: event.EndMark, Style: event.Style}
	if anchor != nil {
		c.anchors[*anchor] = node
	}
	return node
}

func (c *composer) composeSequenceNode(anchor *string) *Node {
	startEvent := c.getEvent()
	tag := ""
	if startEvent.Tag != nil {
		tag = *startEvent.Tag
	}
	if startEvent.Tag == nil || tag == "!" {
		tag = c.resolver.resolve(SequenceNode, "", startEvent.Implicit[0])
	}
	node := &Node{Kind: SequenceNode, ID: nodeIDs[SequenceNode], Tag: tag,
		StartMark: startEvent.StartMark, FlowStyle: startEvent.FlowStyle}
	if anchor != nil {
		c.anchors[*anchor] = node
	}
	for !c.checkEvent(SequenceEndEvent) {
		node.Items = append(node.Items, c.composeNode())
	}
	endEvent := c.getEvent()
	node.EndMark = endEvent.EndMark
	return node
}

func (c *composer) composeMappingNode(anchor *string) *Node {
	startEvent := c.getEvent()
	tag := ""
	if startEvent.Tag != nil {
		tag = *startEvent.Tag
	}
	if startEvent.Tag == nil || tag == "!" {
		tag = c.resolver.resolve(MappingNode, "", startEvent.Implicit[0])
	}
	node := &Node{Kind: MappingNode, ID: nodeIDs[MappingNode], Tag: tag,
		StartMark: startEvent.StartMark, FlowStyle: startEvent.FlowStyle}
	if anchor != nil {
		c.anchors[*anchor] = node
	}
	for !c.checkEvent(MappingEndEvent) {
		itemKey := c.composeNode()
		itemValue := c.composeNode()
		node.Pairs = append(node.Pairs, [2]*Node{itemKey, itemValue})
	}
	endEvent := c.getEvent()
	node.EndMark = endEvent.EndMark
	return node
}
