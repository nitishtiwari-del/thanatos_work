// Package yaml is a port of PyYAML to Go: it scans, parses, composes, loads,
// represents, serializes and emits YAML exactly as the Python package does,
// down to the values it builds, the text it writes and the exceptions it
// raises.
package yaml // import "github.com/yaml/pyyaml-go"

// Loader selects a loader class. UnsafeLoader and Loader are not ported.
type Loader int

// The loaders.
const (
	BaseLoader Loader = iota
	SafeLoader
	FullLoader
)

// hasImplicitResolvers reports whether the loader resolves implicit tags, which
// BaseLoader's BaseResolver does not.
func (l Loader) hasImplicitResolvers() bool { return l != BaseLoader }

// Dumper selects a dumper class. BaseDumper is not ported.
type Dumper int

// The dumpers: DefaultDumper is yaml.Dumper.
const (
	DefaultDumper Dumper = iota
	SafeDumper
)

// DumpOptions holds the keywords of yaml.dump_all, each field standing for the keyword of the same name.
// Start from NewDumpOptions, which gives Python's defaults. Canonical, AllowUnicode, ExplicitStart and
// ExplicitEnd false, Indent and Width 0, and LineBreak, DefaultStyle and Encoding "" are None; Version nil
// and Tags nil are None; DefaultFlowStyle nil is None.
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

// NewDumpOptions returns Python's defaults: Dumper, default_flow_style=False, sort_keys=True, all else None.
func NewDumpOptions() DumpOptions {
	flow := false
	return DumpOptions{Dumper: DefaultDumper, DefaultFlowStyle: &flow, SortKeys: true}
}

// Scan is yaml.scan(stream): the tokens produced, and the exception that stopped the scan. stream is a
// string (str) or a []byte (bytes).
func Scan(stream any) (tokens []*Token, err error) {
	defer catch(&err)
	s := newScanner(stream)
	for s.checkToken() {
		tokens = append(tokens, s.getToken())
	}
	return tokens, nil
}

// Parse is yaml.parse(stream): the events produced, and the exception that stopped the parse.
func Parse(stream any) (events []*Event, err error) {
	defer catch(&err)
	p := newParser(stream)
	for p.checkEvent() {
		events = append(events, p.getEvent())
	}
	return events, nil
}

// Compose is yaml.compose(stream, loader): the root node of the only document, nil for an empty stream.
func Compose(stream any, loader Loader) (node *Node, err error) {
	defer catch(&err)
	c := newComposer(stream, loader.hasImplicitResolvers())
	return c.getSingleNode(), nil
}

// ComposeAll is yaml.compose_all(stream, loader): the root nodes produced, and the exception that
// stopped the composition.
func ComposeAll(stream any, loader Loader) (nodes []*Node, err error) {
	defer catch(&err)
	c := newComposer(stream, loader.hasImplicitResolvers())
	for c.checkNode() {
		nodes = append(nodes, c.getNode())
	}
	return nodes, nil
}

// Load is yaml.load(stream, loader).
func Load(stream any, loader Loader) (data any, err error) {
	defer catch(&err)
	c := newConstructor(stream, loader)
	return c.getSingleData(), nil
}

// LoadAll is yaml.load_all(stream, loader): the documents produced, and the exception that stopped the
// load.
func LoadAll(stream any, loader Loader) (docs []any, err error) {
	defer catch(&err)
	c := newConstructor(stream, loader)
	for {
		data, more := c.getData()
		if !more {
			break
		}
		docs = append(docs, data)
	}
	return docs, nil
}

// SafeLoad is yaml.safe_load(stream).
func SafeLoad(stream any) (any, error) { return Load(stream, SafeLoader) }

// SafeLoadAll is yaml.safe_load_all(stream).
func SafeLoadAll(stream any) ([]any, error) { return LoadAll(stream, SafeLoader) }

// FullLoad is yaml.full_load(stream).
func FullLoad(stream any) (any, error) { return Load(stream, FullLoader) }

// FullLoadAll is yaml.full_load_all(stream).
func FullLoadAll(stream any) ([]any, error) { return LoadAll(stream, FullLoader) }

// DumpStream is an open Dumper object writing to a buffer of its own: the object behind dump_all and
// serialize_all, for callers that drive it step by step.
type DumpStream struct {
	stream      *outStream
	emitter     *emitter
	serializer  *serializer
	representer *representer
}

// NewDumpStream is Dumper(stream, **options) for a new in-memory stream, bytes when Encoding is set.
func NewDumpStream(opts DumpOptions) *DumpStream {
	stream := &outStream{isBytes: opts.Encoding != ""}
	return newDumpStream(stream, opts)
}

func newDumpStream(stream *outStream, opts DumpOptions) *DumpStream {
	e := newEmitter(stream, opts)
	return &DumpStream{
		stream:     stream,
		emitter:    e,
		serializer: newSerializer(e, opts),
		representer: newRepresenter(opts.Dumper == DefaultDumper, opts.DefaultStyle,
			opts.DefaultFlowStyle, opts.SortKeys),
	}
}

// Open is dumper.open().
func (d *DumpStream) Open() (err error) {
	defer catch(&err)
	d.serializer.open()
	return nil
}

// Close is dumper.close().
func (d *DumpStream) Close() (err error) {
	defer catch(&err)
	d.serializer.close()
	return nil
}

// Serialize is dumper.serialize(node).
func (d *DumpStream) Serialize(node *Node) (err error) {
	defer catch(&err)
	d.serializer.serialize(node)
	return nil
}

// Represent is dumper.represent(data).
func (d *DumpStream) Represent(data any) (err error) {
	defer catch(&err)
	d.represent(data)
	return nil
}

func (d *DumpStream) represent(data any) {
	node := d.representer.representData(data)
	d.serializer.serialize(node)
	d.representer.reset()
}

// EmitEvent is dumper.emit(event).
func (d *DumpStream) EmitEvent(event *Event) (err error) {
	defer catch(&err)
	d.emitter.emit(event)
	return nil
}

// Output is stream.getvalue(): a string, or a []byte when Encoding is set.
func (d *DumpStream) Output() any { return d.stream.value() }

// Emit is yaml.emit(events, **options) with no stream: the text produced.
func Emit(events []*Event, opts DumpOptions) (text string, err error) {
	stream := &outStream{}
	defer func() { text, _ = stream.value().(string) }()
	defer catch(&err)
	dumper := newDumpStream(stream, opts)
	for _, event := range events {
		dumper.emitter.emit(event)
	}
	return pyString(stream.text), nil
}

// SerializeAll is yaml.serialize_all(nodes, **options): a string, or a []byte when Encoding is set.
func SerializeAll(nodes []*Node, opts DumpOptions) (out any, err error) {
	stream := &outStream{isBytes: opts.Encoding != ""}
	defer func() { out = stream.value() }()
	defer catch(&err)
	dumper := newDumpStream(stream, opts)
	dumper.serializer.open()
	for _, node := range nodes {
		dumper.serializer.serialize(node)
	}
	dumper.serializer.close()
	return stream.value(), nil
}

// Serialize is yaml.serialize(node, **options).
func Serialize(node *Node, opts DumpOptions) (any, error) {
	return SerializeAll([]*Node{node}, opts)
}

// DumpAll is yaml.dump_all(documents, **options): a string, or a []byte when Encoding is set.
func DumpAll(documents []any, opts DumpOptions) (out any, err error) {
	stream := &outStream{isBytes: opts.Encoding != ""}
	defer func() { out = stream.value() }()
	defer catch(&err)
	dumper := newDumpStream(stream, opts)
	dumper.serializer.open()
	for _, data := range documents {
		dumper.represent(data)
	}
	dumper.serializer.close()
	return stream.value(), nil
}

// Dump is yaml.dump(data, **options).
func Dump(data any, opts DumpOptions) (any, error) { return DumpAll([]any{data}, opts) }

// SafeDumpAll is yaml.safe_dump_all(documents, **options).
func SafeDumpAll(documents []any, opts DumpOptions) (any, error) {
	opts.Dumper = SafeDumper
	return DumpAll(documents, opts)
}

// SafeDump is yaml.safe_dump(data, **options).
func SafeDump(data any, opts DumpOptions) (any, error) {
	opts.Dumper = SafeDumper
	return DumpAll([]any{data}, opts)
}
