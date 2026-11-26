package yaml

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

// tokenIDs is the id attribute of each token class.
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

// Token is one token of Scan.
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

// Node kinds: the class names of nodes.py.
const (
	ScalarNode   = "ScalarNode"
	SequenceNode = "SequenceNode"
	MappingNode  = "MappingNode"
)

// Event is one event of Parse or Emit.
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

// Node is one node of a representation tree.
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

var nodeIDs = map[string]string{
	ScalarNode:   "scalar",
	SequenceNode: "sequence",
	MappingNode:  "mapping",
}

func newToken(kind string, start, end *Mark) *Token {
	return &Token{Kind: kind, ID: tokenIDs[kind], StartMark: start, EndMark: end}
}
