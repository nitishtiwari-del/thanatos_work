package yaml

import (
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

func representerError(msg string) *YAMLError {
	return &YAMLError{Class: "RepresenterError", Msg: msg}
}

func serializerError(msg string) *YAMLError {
	return &YAMLError{Class: "SerializerError", Msg: msg}
}

// representerState is the part of a dumper that builds nodes from values.
type representerState struct {
	defaultStyle       string
	defaultFlowStyle   *bool
	sortKeys           bool
	representedObjects map[any]*Node
	aliasKey           any
	hasAliasKey        bool
}

// serializerState is the part of a dumper that turns nodes into events.
type serializerState struct {
	useEncoding      string
	useExplicitStart bool
	useExplicitEnd   bool
	useVersion       *Tuple
	useTags          map[string]string
	serializedNodes  map[*Node]bool
	anchors          map[*Node]*string
	lastAnchorID     int
	closed           int // 0 for None, 1 for open, 2 for closed
}

// dumper is one Emitter, Serializer, Representer and Resolver.
type dumper struct {
	emitterState
	serializerState
	representerState
	dumperKind    Dumper
	dumpResolvers map[rune][]implicitResolver
}

// Dumper selects a dumper class.
type Dumper int

// The dumpers.
const (
	DefaultDumper Dumper = iota
	SafeDumper
)

// DumpOptions holds the keywords of yaml.dump_all.
type DumpOptions struct {
	Dumper           Dumper
	DefaultStyle     string
	DefaultFlowStyle *bool
	Canonical        bool
	Indent           int
	Width            int
	AllowUnicode     bool
	LineBreak        string
	Encoding         string
	ExplicitStart    bool
	ExplicitEnd      bool
	Version          *Tuple
	Tags             map[string]string
	SortKeys         bool
}

// NewDumpOptions returns Python's defaults.
func NewDumpOptions() DumpOptions {
	return DumpOptions{
		Dumper:           DefaultDumper,
		DefaultFlowStyle: boolPtr(false),
		SortKeys:         true,
	}
}

func newDumper(opts DumpOptions, stream *outStream) *dumper {
	d := &dumper{}
	d.stream = stream
	d.dumperKind = opts.Dumper
	d.init(opts.Indent, opts.Width, opts.AllowUnicode, opts.LineBreak)
	d.useEncoding = opts.Encoding
	d.useExplicitStart = opts.ExplicitStart
	d.useExplicitEnd = opts.ExplicitEnd
	d.useVersion = opts.Version
	d.useTags = opts.Tags
	d.defaultStyle = opts.DefaultStyle
	d.defaultFlowStyle = opts.DefaultFlowStyle
	d.sortKeys = opts.SortKeys
	d.representedObjects = make(map[any]*Node)
	d.serializedNodes = make(map[*Node]bool)
	d.anchors = make(map[*Node]*string)
	d.lastAnchorID = 0
	d.closed = 0
	d.dumpResolvers = dumpResolverTable()
	return d
}

func dumpResolverTable() map[rune][]implicitResolver {
	m := make(map[rune][]implicitResolver, len(yamlImplicitResolvers))
	for r, list := range yamlImplicitResolvers {
		m[r] = append([]implicitResolver(nil), list...)
	}
	return m
}

// The Serializer.

func (d *dumper) open() {
	switch d.closed {
	case 0:
		enc := (*string)(nil)
		if d.useEncoding != "" {
			e := d.useEncoding
			enc = &e
		}
		d.emit(&Event{Kind: StreamStartEvent, Encoding: enc})
		d.closed = 1
	case 1:
		throw(serializerError("serializer is already opened"))
	default:
		throw(serializerError("serializer is closed"))
	}
}

func (d *dumper) close() {
	switch {
	case d.closed == 0:
		throw(serializerError("serializer is not opened"))
	case d.closed == 1:
		d.emit(&Event{Kind: StreamEndEvent})
		d.closed = 2
	}
}

func (d *dumper) serialize(node *Node) {
	switch {
	case d.closed == 0:
		throw(serializerError("serializer is not opened"))
	case d.closed == 2:
		throw(serializerError("serializer is closed"))
	}
	version := d.useVersion
	if version != nil {
		version = &Tuple{Items: []any{version.Items[0], version.Items[1]}}
	}
	d.emit(&Event{Kind: DocumentStartEvent, Explicit: d.useExplicitStart,
		Version: version, Tags: d.useTags})
	d.anchorNode(node)
	d.serializeNode(node, nil, nil)
	d.emit(&Event{Kind: DocumentEndEvent, Explicit: d.useExplicitEnd})
	d.serializedNodes = make(map[*Node]bool)
	d.anchors = make(map[*Node]*string)
	d.lastAnchorID = 0
}

func (d *dumper) anchorNode(node *Node) {
	if anchor, ok := d.anchors[node]; ok {
		if anchor == nil {
			d.lastAnchorID++
			a := "id" + pad3(d.lastAnchorID)
			d.anchors[node] = &a
		}
		return
	}
	d.anchors[node] = nil
	switch node.Kind {
	case SequenceNode:
		for _, item := range node.Items {
			d.anchorNode(item)
		}
	case MappingNode:
		for _, pair := range node.Pairs {
			d.anchorNode(pair[0])
			d.anchorNode(pair[1])
		}
	}
}

func pad3(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

func (d *dumper) serializeNode(node *Node, parent *Node, index any) {
	alias := d.anchors[node]
	if d.serializedNodes[node] {
		d.emit(&Event{Kind: AliasEvent, Anchor: alias})
		return
	}
	d.serializedNodes[node] = true
	switch node.Kind {
	case ScalarNode:
		detectedTag := d.dumpResolve(ScalarNode, node.Value, [2]bool{true, false})
		defaultTag := d.dumpResolve(ScalarNode, node.Value, [2]bool{false, true})
		implicit := [2]bool{node.Tag == detectedTag, node.Tag == defaultTag}
		d.emit(&Event{Kind: ScalarEvent, Anchor: alias, Tag: tagOf(node.Tag),
			Implicit: implicit, Value: node.Value, Style: node.Style})
	case SequenceNode:
		implicit := node.Tag == d.dumpResolve(SequenceNode, "", [2]bool{true, false})
		d.emit(&Event{Kind: SequenceStartEvent, Anchor: alias, Tag: tagOf(node.Tag),
			Implicit: [2]bool{implicit, false}, FlowStyle: node.FlowStyle})
		for i, item := range node.Items {
			d.serializeNode(item, node, i)
		}
		d.emit(&Event{Kind: SequenceEndEvent})
	case MappingNode:
		implicit := node.Tag == d.dumpResolve(MappingNode, "", [2]bool{true, false})
		d.emit(&Event{Kind: MappingStartEvent, Anchor: alias, Tag: tagOf(node.Tag),
			Implicit: [2]bool{implicit, false}, FlowStyle: node.FlowStyle})
		for _, pair := range node.Pairs {
			d.serializeNode(pair[0], node, nil)
			d.serializeNode(pair[1], node, pair[0])
		}
		d.emit(&Event{Kind: MappingEndEvent})
	}
}

// tagOf is the event's tag for a node's tag, which has no None of its own.
func tagOf(tag string) *string {
	if tag == "" {
		return nil
	}
	return &tag
}

// dumpResolve is the Resolver the dumper uses.
func (d *dumper) dumpResolve(kind, value string, implicit [2]bool) string {
	if kind == ScalarNode && implicit[0] {
		var resolvers []implicitResolver
		if value == "" {
			resolvers = d.dumpResolvers[0]
		} else {
			resolvers = d.dumpResolvers[firstRune(value)]
		}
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

// The Representer.

func (d *dumper) represent(data any) {
	node := d.representData(data)
	d.serialize(node)
	d.representedObjects = make(map[any]*Node)
	d.aliasKey = nil
	d.hasAliasKey = false
}

// ignoreAliases is SafeRepresenter.ignore_aliases.
func (d *dumper) ignoreAliases(data any) bool {
	switch x := data.(type) {
	case nil:
		return true
	case *Tuple:
		return len(x.Items) == 0
	case string, []byte, bool, *big.Int, float64:
		return true
	}
	return false
}

func (d *dumper) representData(data any) *Node {
	if d.ignoreAliases(data) {
		d.aliasKey = nil
		d.hasAliasKey = false
	} else {
		d.aliasKey = data
		d.hasAliasKey = true
	}
	if d.hasAliasKey {
		if node, ok := d.representedObjects[d.aliasKey]; ok {
			return node
		}
	}
	return d.dispatchRepresenter(data)
}

func (d *dumper) representScalar(tag, value string, style string) *Node {
	if style == "" {
		style = d.defaultStyle
	}
	node := &Node{Kind: ScalarNode, ID: nodeIDs[ScalarNode], Tag: tag, Value: value, Style: style}
	if d.hasAliasKey {
		d.representedObjects[d.aliasKey] = node
	}
	return node
}

func (d *dumper) representSequence(tag string, items []any, flowStyle *bool) *Node {
	node := &Node{Kind: SequenceNode, ID: nodeIDs[SequenceNode], Tag: tag, FlowStyle: flowStyle}
	if d.hasAliasKey {
		d.representedObjects[d.aliasKey] = node
	}
	value := make([]*Node, 0, len(items))
	bestStyle := true
	for _, item := range items {
		nodeItem := d.representData(item)
		if !(nodeItem.Kind == ScalarNode && nodeItem.Style == "") {
			bestStyle = false
		}
		value = append(value, nodeItem)
	}
	node.Items = value
	if flowStyle == nil {
		if d.defaultFlowStyle != nil {
			node.FlowStyle = boolPtr(*d.defaultFlowStyle)
		} else {
			node.FlowStyle = boolPtr(bestStyle)
		}
	}
	return node
}

func (d *dumper) representMapping(tag string, pairs [][2]any, flowStyle *bool) *Node {
	value := make([][2]*Node, 0, len(pairs))
	node := &Node{Kind: MappingNode, ID: nodeIDs[MappingNode], Tag: tag,
		FlowStyle: flowStyle}
	if d.hasAliasKey {
		d.representedObjects[d.aliasKey] = node
	}
	bestStyle := true
	for _, pair := range pairs {
		nodeKey := d.representData(pair[0])
		nodeValue := d.representData(pair[1])
		if !(nodeKey.Kind == ScalarNode && nodeKey.Style == "") {
			bestStyle = false
		}
		if !(nodeValue.Kind == ScalarNode && nodeValue.Style == "") {
			bestStyle = false
		}
		value = append(value, [2]*Node{nodeKey, nodeValue})
	}
	node.Pairs = value
	if flowStyle == nil {
		if d.defaultFlowStyle != nil {
			node.FlowStyle = boolPtr(*d.defaultFlowStyle)
		} else {
			node.FlowStyle = boolPtr(bestStyle)
		}
	}
	return node
}

// dispatchRepresenter picks the representer for a value's type, in the order
// of type(data).__mro__.
func (d *dumper) dispatchRepresenter(data any) *Node {
	switch x := data.(type) {
	case nil:
		return d.representScalar("tag:yaml.org,2002:null", "null", "")
	case bool:
		value := "false"
		if x {
			value = "true"
		}
		return d.representScalar("tag:yaml.org,2002:bool", value, "")
	case string:
		return d.representScalar("tag:yaml.org,2002:str", x, "")
	case []byte:
		return d.representScalar("tag:yaml.org,2002:binary", pyB64Encode(x), "|")
	case *big.Int:
		s, err := pyIntStr(x)
		if err != nil {
			throw(err)
		}
		return d.representScalar("tag:yaml.org,2002:int", s, "")
	case float64:
		return d.representScalar("tag:yaml.org,2002:float", representFloatText(x), "")
	case *List:
		return d.representSequence("tag:yaml.org,2002:seq", x.Items, nil)
	case *Dict:
		return d.representMapping("tag:yaml.org,2002:map", d.dictItems(x), nil)
	case *PySet:
		pairs := make([][2]any, 0, x.Len())
		for _, key := range x.Items() {
			pairs = append(pairs, [2]any{key, nil})
		}
		if d.sortKeys {
			pairs = sortPairs(pairs)
		}
		return d.representMapping("tag:yaml.org,2002:set", pairs, nil)
	case *Date:
		return d.representScalar("tag:yaml.org,2002:timestamp", pyDateISO(x), "")
	case *DateTime:
		return d.representScalar("tag:yaml.org,2002:timestamp", pyDateTimeISO(x), "")
	case *Tuple:
		if d.fullDumper() {
			return d.representSequence("tag:yaml.org,2002:python/tuple", x.Items, nil)
		}
		return d.representSequence("tag:yaml.org,2002:seq", x.Items, nil)
	case *Complex:
		if d.fullDumper() {
			return d.representScalar("tag:yaml.org,2002:python/complex", representComplexText(x), "")
		}
		throw(d.representUndefinedError(x))
	}
	throw(d.representUndefinedError(data))
	return nil
}

// fullDumper reports whether the dumper is the Representer class, which has
// the Python value representers.
func (d *dumper) fullDumper() bool { return d.dumperKind == DefaultDumper }

func (d *dumper) representUndefinedError(data any) *YAMLError {
	return &YAMLError{Class: "RepresenterError",
		Msg: "('cannot represent an object', " + pyRepr(data) + ")"}
}

// sortByLess is a stable sort with a custom less function, the order sorted()
// gives for the same comparison.
func sortByLess(items [][2]any, less func(a, b [2]any) int) {
	sort.SliceStable(items, func(i, j int) bool { return less(items[i], items[j]) < 0 })
}

// dictItems gives a dict's items, sorted when the dumper sorts keys.
func (d *dumper) dictItems(x *Dict) [][2]any {
	pairs := make([][2]any, 0, x.Len())
	for _, e := range x.entries {
		pairs = append(pairs, [2]any{e.key, e.value})
	}
	if !d.sortKeys {
		return pairs
	}
	return sortPairs(pairs)
}

// sortPairs is sorted(mapping) with the TypeError the original swallows: keys
// it cannot order keep the order the mapping gave them in.
func sortPairs(pairs [][2]any) [][2]any {
	sorted := make([][2]any, len(pairs))
	copy(sorted, pairs)
	failed := false
	sortByLess(sorted, func(a, b [2]any) int {
		if failed {
			return 0
		}
		c := pyLess(a[0], b[0])
		if c == pyLessErr {
			failed = true
			return 0
		}
		return c
	})
	if failed {
		return pairs
	}
	return sorted
}

// representFloatText is the value represent_float writes.
func representFloatText(f float64) string {
	if math.IsNaN(f) {
		return ".nan"
	}
	if math.IsInf(f, 1) {
		return ".inf"
	}
	if math.IsInf(f, -1) {
		return "-.inf"
	}
	value := strings.ToLower(pyFloatRepr(f))
	if !strings.Contains(value, ".") && strings.Contains(value, "e") {
		value = strings.Replace(value, "e", ".0e", 1)
	}
	return value
}

// representComplexText is the value represent_complex writes.
func representComplexText(c *Complex) string {
	switch {
	case c.Imag == 0:
		return pyFloatRepr(c.Real)
	case c.Real == 0:
		return pyFloatRepr(c.Imag) + "j"
	case c.Imag > 0:
		return pyFloatRepr(c.Real) + "+" + pyFloatRepr(c.Imag) + "j"
	default:
		return pyFloatRepr(c.Real) + pyFloatRepr(c.Imag) + "j"
	}
}
