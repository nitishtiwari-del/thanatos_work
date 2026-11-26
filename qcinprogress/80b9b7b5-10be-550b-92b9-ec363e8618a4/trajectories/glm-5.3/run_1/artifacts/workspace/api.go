package yaml

// Scan is yaml.scan(stream): the tokens produced, and the exception that
// stopped the scan.
func Scan(stream any) (tokens []*Token, err error) {
	return scanAll(stream, SafeLoader)
}

// Parse is yaml.parse(stream): the events produced, and the exception that
// stopped the parse.
func Parse(stream any) (events []*Event, err error) {
	return parseAll(stream, SafeLoader)
}

// Compose is yaml.compose(stream, loader).
func Compose(stream any, loader Loader) (node *Node, err error) {
	return composeSingleNode(stream, loader)
}

// ComposeAll is yaml.compose_all(stream, loader).
func ComposeAll(stream any, loader Loader) (nodes []*Node, err error) {
	return composeAllNodes(stream, loader)
}

// Load is yaml.load(stream, loader).
func Load(stream any, loader Loader) (data any, err error) {
	return loadSingleData(stream, loader)
}

// LoadAll is yaml.load_all(stream, loader).
func LoadAll(stream any, loader Loader) (docs []any, err error) {
	return loadAllData(stream, loader)
}

// SafeLoad is yaml.safe_load(stream).
func SafeLoad(stream any) (any, error) { return loadSingleData(stream, SafeLoader) }

// SafeLoadAll is yaml.safe_load_all(stream).
func SafeLoadAll(stream any) ([]any, error) { return loadAllData(stream, SafeLoader) }

// FullLoad is yaml.full_load(stream).
func FullLoad(stream any) (any, error) { return loadSingleData(stream, FullLoader) }

// FullLoadAll is yaml.full_load_all(stream).
func FullLoadAll(stream any) ([]any, error) { return loadAllData(stream, FullLoader) }

// newDumpStream builds a dumper on its own in-memory stream.
func newDumpStream(opts DumpOptions) (*dumper, *outStream) {
	stream := &outStream{asBytes: opts.Encoding != ""}
	return newDumper(opts, stream), stream
}

// DumpStream is an open Dumper object writing to a buffer of its own.
type DumpStream struct {
	d      *dumper
	stream *outStream
}

// NewDumpStream is Dumper(stream, **options) for a new in-memory stream,
// bytes when Encoding is set.
func NewDumpStream(opts DumpOptions) *DumpStream {
	d, stream := newDumpStream(opts)
	return &DumpStream{d: d, stream: stream}
}

// Open is dumper.open().
func (s *DumpStream) Open() (err error) {
	defer recoverYAML(&err)
	s.d.open()
	return nil
}

// Close is dumper.close().
func (s *DumpStream) Close() (err error) {
	defer recoverYAML(&err)
	s.d.close()
	return nil
}

// Serialize is dumper.serialize(node).
func (s *DumpStream) Serialize(node *Node) (err error) {
	defer recoverYAML(&err)
	s.d.serialize(node)
	return nil
}

// Represent is dumper.represent(data).
func (s *DumpStream) Represent(data any) (err error) {
	defer recoverYAML(&err)
	s.d.represent(data)
	return nil
}

// EmitEvent is dumper.emit(event).
func (s *DumpStream) EmitEvent(event *Event) (err error) {
	defer recoverYAML(&err)
	s.d.emit(event)
	return nil
}

// Output is stream.getvalue().
func (s *DumpStream) Output() any { return s.stream.value() }

// Emit is yaml.emit(events, **options) with no stream. emit takes no encoding
// keyword, so the option is left out here.
func Emit(events []*Event, opts DumpOptions) (text string, err error) {
	defer recoverYAML(&err)
	opts.Encoding = ""
	d, stream := newDumpStream(opts)
	for _, event := range events {
		d.emit(event)
	}
	result, _ := stream.value().(string)
	return result, nil
}

// SerializeAll is yaml.serialize_all(nodes, **options).
func SerializeAll(nodes []*Node, opts DumpOptions) (any, error) {
	return serializeAll(nodes, opts)
}

func serializeAll(nodes []*Node, opts DumpOptions) (out any, err error) {
	defer recoverYAML(&err)
	d, stream := newDumpStream(opts)
	d.open()
	for _, node := range nodes {
		d.serialize(node)
	}
	d.close()
	return stream.value(), nil
}

// Serialize is yaml.serialize(node, **options).
func Serialize(node *Node, opts DumpOptions) (any, error) {
	return SerializeAll([]*Node{node}, opts)
}

// DumpAll is yaml.dump_all(documents, **options).
func DumpAll(documents []any, opts DumpOptions) (any, error) {
	return dumpAll(documents, opts)
}

func dumpAll(documents []any, opts DumpOptions) (out any, err error) {
	defer recoverYAML(&err)
	d, stream := newDumpStream(opts)
	d.open()
	for _, data := range documents {
		d.represent(data)
	}
	d.close()
	return stream.value(), nil
}

// Dump is yaml.dump(data, **options).
func Dump(data any, opts DumpOptions) (any, error) {
	return DumpAll([]any{data}, opts)
}

// SafeDumpAll is yaml.safe_dump_all(documents, **options).
func SafeDumpAll(documents []any, opts DumpOptions) (any, error) {
	opts.Dumper = SafeDumper
	return DumpAll(documents, opts)
}

// SafeDump is yaml.safe_dump(data, **options).
func SafeDump(data any, opts DumpOptions) (any, error) {
	opts.Dumper = SafeDumper
	return Dump(data, opts)
}
