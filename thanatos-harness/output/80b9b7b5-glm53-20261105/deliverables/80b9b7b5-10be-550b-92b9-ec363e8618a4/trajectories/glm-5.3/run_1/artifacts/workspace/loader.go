package yaml

import (
	"regexp"
	"sort"
)

// loader is one Reader, Scanner, Parser, Composer, Resolver and Constructor.
type loader struct {
	readerState
	scannerState
	parserState
	composerState
	resolverState

	constructor *constructor
}

// Loader selects a loader class.
type Loader int

// The loaders.
const (
	BaseLoader Loader = iota
	SafeLoader
	FullLoader
)

type composerState struct {
	anchors map[string]*Node
}

func composerError(context *string, contextMark *Mark, problem string, problemMark *Mark) *MarkedError {
	return markedError("ComposerError", context, contextMark, problem, problemMark)
}

func (l *loader) initComposer() {
	l.anchors = make(map[string]*Node)
}

func (l *loader) checkNode() bool {
	if l.checkEvent(StreamStartEvent) {
		l.getEvent()
	}
	return !l.checkEvent(StreamEndEvent)
}

func (l *loader) getNode() *Node {
	if !l.checkEvent(StreamEndEvent) {
		return l.composeDocument()
	}
	return nil
}

func (l *loader) getSingleNode() *Node {
	l.getEvent()
	var document *Node
	if !l.checkEvent(StreamEndEvent) {
		document = l.composeDocument()
	}
	if !l.checkEvent(StreamEndEvent) {
		event := l.getEvent()
		throw(composerError(strPtr("expected a single document in the stream"),
			document.StartMark, "but found another document", event.StartMark))
	}
	l.getEvent()
	return document
}

func (l *loader) composeDocument() *Node {
	l.getEvent()
	node := l.composeNode(nil, nil)
	l.getEvent()
	l.anchors = make(map[string]*Node)
	return node
}

func (l *loader) composeNode(parent *Node, index any) *Node {
	if l.checkEvent(AliasEvent) {
		event := l.getEvent()
		anchor := event.Anchor
		if anchor == nil {
			return nil
		}
		if _, ok := l.anchors[*anchor]; !ok {
			throw(composerError(nil, nil,
				"found undefined alias "+pyReprStringOf(*anchor), event.StartMark))
		}
		return l.anchors[*anchor]
	}
	event := l.peekEvent()
	var anchor *string
	if event.Anchor != nil {
		anchor = event.Anchor
		if _, ok := l.anchors[*anchor]; ok {
			throw(composerError(strPtr("found duplicate anchor "+pyReprStringOf(*anchor)+
				"; first occurrence"), l.anchors[*anchor].StartMark,
				"second occurrence", event.StartMark))
		}
	}
	l.descendResolver()
	var node *Node
	switch {
	case l.checkEvent(ScalarEvent):
		node = l.composeScalarNode(anchor)
	case l.checkEvent(SequenceStartEvent):
		node = l.composeSequenceNode(anchor)
	case l.checkEvent(MappingStartEvent):
		node = l.composeMappingNode(anchor)
	}
	l.ascendResolver()
	return node
}

func (l *loader) composeScalarNode(anchor *string) *Node {
	event := l.getEvent()
	tag := event.Tag
	var tagStr string
	if tag != nil {
		tagStr = *tag
	}
	if tag == nil || tagStr == "!" {
		tagStr = l.resolve(ScalarNode, event.Value, event.Implicit)
	}
	node := &Node{Kind: ScalarNode, ID: nodeIDs[ScalarNode], Tag: tagStr,
		Value: event.Value, Style: event.Style,
		StartMark: event.StartMark, EndMark: event.EndMark}
	if anchor != nil {
		l.anchors[*anchor] = node
	}
	return node
}

func (l *loader) composeSequenceNode(anchor *string) *Node {
	startEvent := l.getEvent()
	tag := startEvent.Tag
	var tagStr string
	if tag != nil {
		tagStr = *tag
	}
	if tag == nil || tagStr == "!" {
		tagStr = l.resolve(SequenceNode, "", startEvent.Implicit)
	}
	node := &Node{Kind: SequenceNode, ID: nodeIDs[SequenceNode], Tag: tagStr,
		FlowStyle: startEvent.FlowStyle, StartMark: startEvent.StartMark}
	if anchor != nil {
		l.anchors[*anchor] = node
	}
	index := 0
	for !l.checkEvent(SequenceEndEvent) {
		node.Items = append(node.Items, l.composeNode(node, index))
		index++
	}
	endEvent := l.getEvent()
	node.EndMark = endEvent.EndMark
	return node
}

func (l *loader) composeMappingNode(anchor *string) *Node {
	startEvent := l.getEvent()
	tag := startEvent.Tag
	var tagStr string
	if tag != nil {
		tagStr = *tag
	}
	if tag == nil || tagStr == "!" {
		tagStr = l.resolve(MappingNode, "", startEvent.Implicit)
	}
	node := &Node{Kind: MappingNode, ID: nodeIDs[MappingNode], Tag: tagStr,
		FlowStyle: startEvent.FlowStyle, StartMark: startEvent.StartMark}
	if anchor != nil {
		l.anchors[*anchor] = node
	}
	for !l.checkEvent(MappingEndEvent) {
		itemKey := l.composeNode(node, nil)
		itemValue := l.composeNode(node, itemKey)
		node.Pairs = append(node.Pairs, [2]*Node{itemKey, itemValue})
	}
	endEvent := l.getEvent()
	node.EndMark = endEvent.EndMark
	return node
}

// The resolver.

type resolverState struct {
	implicitResolvers map[rune][]implicitResolver
	wildcardResolvers []implicitResolver
}

type implicitResolver struct {
	tag string
	re  *regexp.Regexp
}

func (l *loader) initResolver(kind Loader) {
	l.implicitResolvers = make(map[rune][]implicitResolver)
	l.wildcardResolvers = nil
	if kind != BaseLoader {
		for r, list := range yamlImplicitResolvers {
			l.implicitResolvers[r] = append([]implicitResolver(nil), list...)
		}
	}
}

// descendResolver and ascendResolver keep the path resolvers, which are out of
// scope and always empty.
func (l *loader) descendResolver() {}

func (l *loader) ascendResolver() {}

// resolve is BaseResolver.resolve.
func (l *loader) resolve(kind, value string, implicit [2]bool) string {
	if kind == ScalarNode && implicit[0] {
		var resolvers []implicitResolver
		if value == "" {
			resolvers = l.implicitResolvers[0]
		} else {
			resolvers = l.implicitResolvers[firstRune(value)]
		}
		resolvers = append(resolvers, l.wildcardResolvers...)
		for _, ir := range resolvers {
			if ir.re.MatchString(value) {
				return ir.tag
			}
		}
	}
	switch kind {
	case ScalarNode:
		return "tag:yaml.org,2002:str"
	case SequenceNode:
		return "tag:yaml.org,2002:seq"
	case MappingNode:
		return "tag:yaml.org,2002:map"
	}
	return ""
}

// yamlImplicitResolvers holds the implicit resolvers of Resolver, keyed by the
// first code point of a scalar. Python's '$' also matches before a final
// newline, so each pattern ends with the same allowance.
var yamlImplicitResolvers = buildImplicitResolvers()

func buildImplicitResolvers() map[rune][]implicitResolver {
	// first lists the first code points a value may start with; the empty
	// entry is the key for an empty value.
	add := func(m map[rune][]implicitResolver, tag, pattern string, first []string) {
		re, err := regexp.Compile(pattern)
		if err != nil {
			panic(err)
		}
		for _, ch := range first {
			key := rune(0)
			if ch != "" {
				key = []rune(ch)[0]
			}
			m[key] = append(m[key], implicitResolver{tag: tag, re: re})
		}
	}
	m := make(map[rune][]implicitResolver)
	add(m, "tag:yaml.org,2002:bool",
		`^(?:yes|Yes|YES|no|No|NO|true|True|TRUE|false|False|FALSE|on|On|ON|off|Off|OFF)(?:\n?$)`,
		[]string{"y", "Y", "n", "N", "t", "T", "f", "F", "o", "O"})
	add(m, "tag:yaml.org,2002:float",
		`^(?:[-+]?(?:[0-9][0-9_]*)\.[0-9_]*(?:[eE][-+][0-9]+)?`+
			`|\.[0-9][0-9_]*(?:[eE][-+][0-9]+)?`+
			`|[-+]?[0-9][0-9_]*(?::[0-5]?[0-9])+\.[0-9_]*`+
			`|[-+]?\.(?:inf|Inf|INF)`+
			`|\.(?:nan|NaN|NAN))(?:\n?$)`,
		[]string{"-", "+", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "."})
	add(m, "tag:yaml.org,2002:int",
		`^(?:[-+]?0b[0-1_]+`+
			`|[-+]?0[0-7_]+`+
			`|[-+]?(?:0|[1-9][0-9_]*)`+
			`|[-+]?0x[0-9a-fA-F_]+`+
			`|[-+]?[1-9][0-9_]*(?::[0-5]?[0-9])+)(?:\n?$)`,
		[]string{"-", "+", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9"})
	add(m, "tag:yaml.org,2002:merge", `^(?:<<)(?:\n?$)`, []string{"<"})
	add(m, "tag:yaml.org,2002:null", `^(?:~|null|Null|NULL|)(?:\n?$)`,
		[]string{"~", "n", "N", ""})
	add(m, "tag:yaml.org,2002:timestamp",
		`^(?:[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]`+
			`|[0-9][0-9][0-9][0-9]-[0-9][0-9]?-[0-9][0-9]?`+
			`(?:[Tt]|[ \t]+)[0-9][0-9]?`+
			`:[0-9][0-9]:[0-9][0-9](?:\.[0-9]*)?`+
			`(?:[ \t]*(?:Z|[-+][0-9][0-9]?(?::[0-9][0-9])?))?)(?:\n?$)`,
		[]string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"})
	add(m, "tag:yaml.org,2002:value", `^(?:=)(?:\n?$)`, []string{"="})
	add(m, "tag:yaml.org,2002:yaml", `^(?:!|&|\*)(?:\n?$)`, []string{"!", "&", "*"})
	return m
}

// newLoader builds a loader of the given class for a stream.
func newLoader(stream any, kind Loader) *loader {
	l := &loader{}
	l.readerState = *newReaderState(stream)
	l.initScanner()
	l.initParser()
	l.initComposer()
	l.initResolver(kind)
	l.constructor = newConstructor(l, kind)
	return l
}

// The module-level entry points that pull the results out of a loader.

func scanAll(stream any, kind Loader) (tokens []*Token, err error) {
	defer recoverYAML(&err)
	l := newLoader(stream, kind)
	for l.checkToken() {
		tokens = append(tokens, l.getToken())
	}
	return tokens, nil
}

func parseAll(stream any, kind Loader) (events []*Event, err error) {
	defer recoverYAML(&err)
	l := newLoader(stream, kind)
	for l.checkEvent() {
		events = append(events, l.getEvent())
	}
	return events, nil
}

func composeSingleNode(stream any, kind Loader) (node *Node, err error) {
	defer recoverYAML(&err)
	l := newLoader(stream, kind)
	return l.getSingleNode(), nil
}

func composeAllNodes(stream any, kind Loader) (nodes []*Node, err error) {
	defer recoverYAML(&err)
	l := newLoader(stream, kind)
	for l.checkNode() {
		nodes = append(nodes, l.getNode())
	}
	return nodes, nil
}

func loadSingleData(stream any, kind Loader) (data any, err error) {
	defer recoverYAML(&err)
	l := newLoader(stream, kind)
	node := l.getSingleNode()
	if node == nil {
		return nil, nil
	}
	return l.constructor.constructDocument(node)
}

func loadAllData(stream any, kind Loader) (docs []any, err error) {
	defer recoverYAML(&err)
	l := newLoader(stream, kind)
	for l.constructor.checkData() {
		doc, err := l.constructor.getData()
		if err != nil {
			return docs, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

// recoverYAML turns the exception a loader threw into an error value.
func recoverYAML(err *error) {
	if r := recover(); r != nil {
		if e, ok := r.(error); ok {
			*err = e
			return
		}
		panic(r)
	}
}

// throw raises the exception, the way Python's raise does.
func throw(err error) { panic(err) }

// sortedKeys gives the keys of a map in order, for Python's sorted().
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
