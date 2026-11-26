package yaml

import "strings"

// Token kinds: the class names of tokens.py.
const (
	DirectiveToken          = "DirectiveToken"
	DocumentStartToken      = "DocumentStartToken"
	DocumentEndToken        = "DocumentEndToken"
	StreamStartToken        = "StreamStartToken"
	StreamEndToken          = "StreamEndToken"
	BlockSequenceStartToken = "BlockSequenceStartToken"
	BlockMappingStartToken  = "BlockMappingStartToken"
	BlockEndToken           = "BlockEndToken"
	FlowSequenceStartToken  = "FlowSequenceStartToken"
	FlowMappingStartToken   = "FlowMappingStartToken"
	FlowSequenceEndToken    = "FlowSequenceEndToken"
	FlowMappingEndToken     = "FlowMappingEndToken"
	KeyToken                = "KeyToken"
	ValueToken              = "ValueToken"
	BlockEntryToken         = "BlockEntryToken"
	FlowEntryToken          = "FlowEntryToken"
	AliasToken              = "AliasToken"
	AnchorToken             = "AnchorToken"
	TagToken                = "TagToken"
	ScalarToken             = "ScalarToken"
)

// Token is one token of Scan. Kind is its class name and ID its id attribute. Name is the directive's
// name. Value is the str of an alias, anchor or scalar; for a tag a *Tuple (handle or nil, suffix);
// for a directive a *Tuple (major, minor as *big.Int) or (handle, prefix), or nil. Plain and Style
// belong to a scalar (Style "" is None). Encoding belongs to the stream start (nil is None).
type Token struct {
	Kind      string
	ID        string
	Name      string
	Value     any
	Plain     bool
	Style     string
	Encoding  *string
	StartMark *Mark
	EndMark   *Mark
}

// tokenIDs is the id attribute of every token class.
var tokenIDs = map[string]string{
	DirectiveToken:          "<directive>",
	DocumentStartToken:      "<document start>",
	DocumentEndToken:        "<document end>",
	StreamStartToken:        "<stream start>",
	StreamEndToken:          "<stream end>",
	BlockSequenceStartToken: "<block sequence start>",
	BlockMappingStartToken:  "<block mapping start>",
	BlockEndToken:           "<block end>",
	FlowSequenceStartToken:  "[",
	FlowMappingStartToken:   "{",
	FlowSequenceEndToken:    "]",
	FlowMappingEndToken:     "}",
	KeyToken:                "?",
	ValueToken:              ":",
	BlockEntryToken:         "-",
	FlowEntryToken:          ",",
	AliasToken:              "<alias>",
	AnchorToken:             "<anchor>",
	TagToken:                "<tag>",
	ScalarToken:             "<scalar>",
}

// newToken is TokenClass(start_mark, end_mark) for a token with no attributes.
func newToken(kind string, start, end *Mark) *Token {
	return &Token{Kind: kind, ID: tokenIDs[kind], StartMark: start, EndMark: end}
}

// repr is repr(token): the attributes that are not marks, sorted by name.
func (t *Token) repr() string {
	var args []string
	switch t.Kind {
	case DirectiveToken:
		args = []string{"name=" + reprStr(t.Name), "value=" + mustRepr(t.Value)}
	case StreamStartToken:
		args = []string{"encoding=" + reprOptStr(t.Encoding)}
	case AliasToken, AnchorToken, TagToken:
		args = []string{"value=" + mustRepr(t.Value)}
	case ScalarToken:
		args = []string{
			"plain=" + mustRepr(t.Plain),
			"style=" + reprStyle(t.Style),
			"value=" + mustRepr(t.Value),
		}
	}
	return t.Kind + "(" + strings.Join(args, ", ") + ")"
}

func reprOptStr(s *string) string {
	if s == nil {
		return "None"
	}
	return reprStr(*s)
}

// reprStyle is repr(style), where the empty string stands for None.
func reprStyle(style string) string {
	if style == "" {
		return "None"
	}
	return reprStr(style)
}

// Event kinds: the class names of events.py.
const (
	StreamStartEvent   = "StreamStartEvent"
	StreamEndEvent     = "StreamEndEvent"
	DocumentStartEvent = "DocumentStartEvent"
	DocumentEndEvent   = "DocumentEndEvent"
	AliasEvent         = "AliasEvent"
	ScalarEvent        = "ScalarEvent"
	SequenceStartEvent = "SequenceStartEvent"
	SequenceEndEvent   = "SequenceEndEvent"
	MappingStartEvent  = "MappingStartEvent"
	MappingEndEvent    = "MappingEndEvent"
)

// Event is one event of Parse or Emit. Kind is its class name. Anchor and Tag are nil for None.
// Implicit is the (plain, quoted) pair of a scalar; a collection start uses Implicit[0] alone. Style
// is "" for None. FlowStyle is nil for None. Version is nil for None, else a *Tuple of two *big.Int;
// Tags is nil for None; Encoding is nil for None. Fields a Python event class lacks stay at their zero
// value. Marks are nil for events not produced by Parse.
type Event struct {
	Kind      string
	Anchor    *string
	Tag       *string
	Implicit  [2]bool
	Value     string
	Style     string
	FlowStyle *bool
	Explicit  bool
	Version   *Tuple
	Tags      map[string]string
	Encoding  *string
	StartMark *Mark
	EndMark   *Mark
}

// repr is repr(event): the anchor, tag, implicit and value attributes the class has.
func (e *Event) repr() string {
	var args []string
	switch e.Kind {
	case AliasEvent:
		args = []string{"anchor=" + reprOptStr(e.Anchor)}
	case ScalarEvent:
		args = []string{
			"anchor=" + reprOptStr(e.Anchor),
			"tag=" + reprOptStr(e.Tag),
			"implicit=(" + mustRepr(e.Implicit[0]) + ", " + mustRepr(e.Implicit[1]) + ")",
			"value=" + reprStr(e.Value),
		}
	case SequenceStartEvent, MappingStartEvent:
		args = []string{
			"anchor=" + reprOptStr(e.Anchor),
			"tag=" + reprOptStr(e.Tag),
			"implicit=" + mustRepr(e.Implicit[0]),
		}
	}
	return e.Kind + "(" + strings.Join(args, ", ") + ")"
}

// isNodeEvent is isinstance(event, NodeEvent).
func (e *Event) isNodeEvent() bool {
	switch e.Kind {
	case AliasEvent, ScalarEvent, SequenceStartEvent, MappingStartEvent:
		return true
	}
	return false
}

// isCollectionStart is isinstance(event, CollectionStartEvent).
func (e *Event) isCollectionStart() bool {
	return e.Kind == SequenceStartEvent || e.Kind == MappingStartEvent
}

// isCollectionEnd is isinstance(event, CollectionEndEvent).
func (e *Event) isCollectionEnd() bool {
	return e.Kind == SequenceEndEvent || e.Kind == MappingEndEvent
}

// Node kinds: the class names of nodes.py.
const (
	ScalarNode   = "ScalarNode"
	SequenceNode = "SequenceNode"
	MappingNode  = "MappingNode"
)

// Node is one node of a representation tree. Kind is its class name and ID its id attribute ("scalar",
// "sequence" or "mapping"). A scalar holds Value and Style ("" is None), a sequence Items and a mapping
// Pairs (key, value); collections have FlowStyle (nil is None). A *Node has identity: an alias in the
// document is a second reference to the one node, so the graph can be cyclic.
type Node struct {
	Kind      string
	ID        string
	Tag       string
	Value     string
	Items     []*Node
	Pairs     [][2]*Node
	Style     string
	FlowStyle *bool
	StartMark *Mark
	EndMark   *Mark
}

// nodeIDs is the id attribute of every node class.
var nodeIDs = map[string]string{
	ScalarNode:   "scalar",
	SequenceNode: "sequence",
	MappingNode:  "mapping",
}

// idText is node.id, derived from the class when a caller built the node
// without it.
func (n *Node) idText() string {
	if n.ID != "" {
		return n.ID
	}
	return nodeIDs[n.Kind]
}

// writeNodeRepr appends repr(node). A node's value is a list, and it is that
// list that stops Python recursing through an alias that makes the graph
// cyclic.
func writeNodeRepr(b *strings.Builder, n *Node, seen map[any]bool) {
	b.WriteString(n.Kind + "(tag=" + reprStr(n.Tag) + ", value=")
	switch n.Kind {
	case ScalarNode:
		b.WriteString(reprStr(n.Value))
	case SequenceNode:
		if seen[n] {
			b.WriteString("[...]")
			break
		}
		seen[n] = true
		b.WriteByte('[')
		for i, item := range n.Items {
			if i > 0 {
				b.WriteString(", ")
			}
			writeNodeRepr(b, item, seen)
		}
		b.WriteByte(']')
		delete(seen, n)
	case MappingNode:
		if seen[n] {
			b.WriteString("[...]")
			break
		}
		seen[n] = true
		b.WriteByte('[')
		for i, pair := range n.Pairs {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteByte('(')
			writeNodeRepr(b, pair[0], seen)
			b.WriteString(", ")
			writeNodeRepr(b, pair[1], seen)
			b.WriteByte(')')
		}
		b.WriteByte(']')
		delete(seen, n)
	}
	b.WriteByte(')')
}
