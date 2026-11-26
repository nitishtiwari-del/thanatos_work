package yaml

import "fmt"

// serializer walks a representation graph and emits its events.
type serializer struct {
	*emitter
	useEncoding      string
	useExplicitStart bool
	useExplicitEnd   bool
	useVersion       *Tuple
	useTags          map[string]string
	resolver         *resolver
	serializedNodes  map[*Node]bool
	anchors          map[*Node]*string
	anchored         map[*Node]bool
	lastAnchorID     int
	closed           *bool
}

func newSerializer(e *emitter, opts DumpOptions) *serializer {
	return &serializer{
		emitter:          e,
		useEncoding:      opts.Encoding,
		useExplicitStart: opts.ExplicitStart,
		useExplicitEnd:   opts.ExplicitEnd,
		useVersion:       opts.Version,
		useTags:          opts.Tags,
		resolver:         &resolver{hasImplicit: true},
		serializedNodes:  map[*Node]bool{},
		anchors:          map[*Node]*string{},
		anchored:         map[*Node]bool{},
	}
}

func serializerError(msg string) {
	raise(&YAMLError{Class: classSerializerError, Msg: msg})
}

// open is serializer.open().
func (s *serializer) open() {
	switch {
	case s.closed == nil:
		var encoding *string
		if s.useEncoding != "" {
			encoding = str(s.useEncoding)
		}
		s.emit(&Event{Kind: StreamStartEvent, Encoding: encoding})
		closed := false
		s.closed = &closed
	case *s.closed:
		serializerError("serializer is closed")
	default:
		serializerError("serializer is already opened")
	}
}

// close is serializer.close().
func (s *serializer) close() {
	switch {
	case s.closed == nil:
		serializerError("serializer is not opened")
	case !*s.closed:
		s.emit(&Event{Kind: StreamEndEvent})
		*s.closed = true
	}
}

// serialize is serializer.serialize(node).
func (s *serializer) serialize(node *Node) {
	switch {
	case s.closed == nil:
		serializerError("serializer is not opened")
	case *s.closed:
		serializerError("serializer is closed")
	}
	s.emit(&Event{Kind: DocumentStartEvent, Explicit: s.useExplicitStart,
		Version: s.useVersion, Tags: s.useTags})
	s.anchorNode(node)
	s.serializeNode(node)
	s.emit(&Event{Kind: DocumentEndEvent, Explicit: s.useExplicitEnd})
	s.serializedNodes = map[*Node]bool{}
	s.anchors = map[*Node]*string{}
	s.anchored = map[*Node]bool{}
	s.lastAnchorID = 0
}

func (s *serializer) anchorNode(node *Node) {
	if s.anchored[node] {
		if s.anchors[node] == nil {
			s.anchors[node] = str(s.generateAnchor())
		}
		return
	}
	s.anchored[node] = true
	s.anchors[node] = nil
	switch node.Kind {
	case SequenceNode:
		for _, item := range node.Items {
			s.anchorNode(item)
		}
	case MappingNode:
		for _, pair := range node.Pairs {
			s.anchorNode(pair[0])
			s.anchorNode(pair[1])
		}
	}
}

// generateAnchor is generate_anchor(node) with ANCHOR_TEMPLATE.
func (s *serializer) generateAnchor() string {
	s.lastAnchorID++
	return fmt.Sprintf("id%03d", s.lastAnchorID)
}

func (s *serializer) serializeNode(node *Node) {
	alias := s.anchors[node]
	if s.serializedNodes[node] {
		s.emit(&Event{Kind: AliasEvent, Anchor: alias})
		return
	}
	s.serializedNodes[node] = true
	switch node.Kind {
	case ScalarNode:
		detectedTag := s.resolver.resolve(ScalarNode, node.Value, true)
		defaultTag := s.resolver.resolve(ScalarNode, node.Value, false)
		implicit := [2]bool{node.Tag == detectedTag, node.Tag == defaultTag}
		s.emit(&Event{Kind: ScalarEvent, Anchor: alias, Tag: str(node.Tag),
			Implicit: implicit, Value: node.Value, Style: node.Style})
	case SequenceNode:
		implicit := node.Tag == s.resolver.resolve(SequenceNode, "", true)
		s.emit(&Event{Kind: SequenceStartEvent, Anchor: alias, Tag: str(node.Tag),
			Implicit: [2]bool{implicit}, FlowStyle: node.FlowStyle})
		for _, item := range node.Items {
			s.serializeNode(item)
		}
		s.emit(&Event{Kind: SequenceEndEvent})
	case MappingNode:
		implicit := node.Tag == s.resolver.resolve(MappingNode, "", true)
		s.emit(&Event{Kind: MappingStartEvent, Anchor: alias, Tag: str(node.Tag),
			Implicit: [2]bool{implicit}, FlowStyle: node.FlowStyle})
		for _, pair := range node.Pairs {
			s.serializeNode(pair[0])
			s.serializeNode(pair[1])
		}
		s.emit(&Event{Kind: MappingEndEvent})
	}
}
