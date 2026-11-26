package yaml

import (
	"math/big"
	"strconv"
	"strings"
)

func emitterError(msg string) *YAMLError {
	return &YAMLError{Class: "EmitterError", Msg: msg}
}

// scalarAnalysis is the emitter's ScalarAnalysis.
type scalarAnalysis struct {
	scalar            string
	empty             bool
	multiline         bool
	allowFlowPlain    bool
	allowBlockPlain   bool
	allowSingleQuoted bool
	allowDoubleQuoted bool
	allowBlock        bool
}

// outStream is the stream an emitter writes to.
type outStream struct {
	asBytes bool
	sb      []rune
	bb      []byte
}

func (o *outStream) writeStr(data string) {
	if o.asBytes {
		throw(&PyError{Class: "TypeError",
			Msg: "a bytes-like object is required, not 'str'"})
	}
	o.sb = append(o.sb, decodePyString(data)...)
}

func (o *outStream) writeBytes(data []byte) {
	if !o.asBytes {
		throw(&PyError{Class: "TypeError",
			Msg: "write() argument must be bytes, not str"})
	}
	o.bb = append(o.bb, data...)
}

func (o *outStream) value() any {
	if o.asBytes {
		return o.bb
	}
	return encodePyRunes(o.sb)
}

// emitterState is the part of a dumper that writes events as text.
type emitterState struct {
	stream            *outStream
	encoding          string
	states            []emitterStateFunc
	state             emitterStateFunc
	events            []*Event
	event             *Event
	indents           []int
	indent            int
	flowLevel         int
	rootContext       bool
	sequenceContext   bool
	mappingContext    bool
	simpleKeyContext  bool
	line              int
	column            int
	whitespace        bool
	indention         bool
	openEnded         bool
	canonical         bool
	allowUnicode      bool
	bestIndent        int
	bestWidth         int
	bestLineBreak     string
	tagPrefixes       map[string]string
	preparedAnchor    string
	hasPreparedAnchor bool
	preparedTag       string
	hasPreparedTag    bool
	analysis          *scalarAnalysis
	style             string
	hasStyle          bool
}

type emitterStateFunc func(*dumper)

func (e *emitterState) init(indent, width int, allowUnicode bool, lineBreak string) {
	e.encoding = ""
	e.states = nil
	e.state = (*dumper).expectStreamStart
	e.events = nil
	e.event = nil
	e.indents = nil
	e.indent = -1
	e.flowLevel = 0
	e.line = 0
	e.column = 0
	e.whitespace = true
	e.indention = true
	e.openEnded = false
	e.allowUnicode = allowUnicode
	e.bestIndent = 2
	if indent != 0 && indent > 1 && indent < 10 {
		e.bestIndent = indent
	}
	e.bestWidth = 80
	if width != 0 && width > e.bestIndent*2 {
		e.bestWidth = width
	}
	e.bestLineBreak = "\n"
	if lineBreak == "\r" || lineBreak == "\n" || lineBreak == "\r\n" {
		e.bestLineBreak = lineBreak
	}
	e.tagPrefixes = nil
	e.preparedAnchor = ""
	e.hasPreparedAnchor = false
	e.preparedTag = ""
	e.hasPreparedTag = false
	e.analysis = nil
	e.style = ""
	e.hasStyle = false
}

func (d *dumper) emit(event *Event) {
	d.events = append(d.events, event)
	for !d.needMoreEvents() {
		d.event = d.events[0]
		d.events = d.events[1:]
		d.state(d)
		d.event = nil
	}
}

func (d *dumper) needMoreEvents() bool {
	if len(d.events) == 0 {
		return true
	}
	switch d.events[0].Kind {
	case DocumentStartEvent:
		return d.needEvents(1)
	case SequenceStartEvent:
		return d.needEvents(2)
	case MappingStartEvent:
		return d.needEvents(3)
	}
	return false
}

func (d *dumper) needEvents(count int) bool {
	level := 0
	for _, event := range d.events[1:] {
		switch event.Kind {
		case DocumentStartEvent, SequenceStartEvent, MappingStartEvent:
			level++
		case DocumentEndEvent, SequenceEndEvent, MappingEndEvent:
			level--
		case StreamEndEvent:
			level = -1
		}
		if level < 0 {
			return false
		}
	}
	return len(d.events) < count+1
}

func (d *dumper) increaseIndent(flow, indentless bool) {
	d.indents = append(d.indents, d.indent)
	if d.indent == -1 {
		if flow {
			d.indent = d.bestIndent
		} else {
			d.indent = 0
		}
	} else if !indentless {
		d.indent += d.bestIndent
	}
}

// Stream handlers.

func (d *dumper) expectStreamStart() {
	if d.event.Kind == StreamStartEvent {
		// The original takes the event's encoding only when the stream it
		// writes has none of its own, that is only for a bytes stream.
		if d.event.Encoding != nil && *d.event.Encoding != "" && d.stream.asBytes {
			d.encoding = *d.event.Encoding
		}
		d.writeStreamStart()
		d.state = (*dumper).expectFirstDocumentStart
		return
	}
	throw(emitterError("expected StreamStartEvent, but got " + eventRepr(d.event)))
}

func (d *dumper) expectNothing() {
	throw(emitterError("expected nothing, but got " + eventRepr(d.event)))
}

func (d *dumper) expectFirstDocumentStart() {
	d.doExpectDocumentStart(true)
}

func (d *dumper) expectDocumentStart() {
	d.doExpectDocumentStart(false)
}

func (d *dumper) doExpectDocumentStart(first bool) {
	switch d.event.Kind {
	case DocumentStartEvent:
		if (d.event.Version != nil || len(d.event.Tags) > 0) && d.openEnded {
			d.writeIndicator("...", true, false, false)
			d.writeIndent()
		}
		if d.event.Version != nil {
			versionText := d.prepareVersion(d.event.Version)
			d.writeVersionDirective(versionText)
		}
		d.tagPrefixes = defaultTagPrefixes()
		if len(d.event.Tags) > 0 {
			for _, handle := range sortedKeys(d.event.Tags) {
				prefix := d.event.Tags[handle]
				d.tagPrefixes[prefix] = handle
				handleText := d.prepareTagHandle(handle)
				prefixText := d.prepareTagPrefix(prefix)
				d.writeTagDirective(handleText, prefixText)
			}
		}
		implicit := first && !d.event.Explicit && !d.canonical &&
			d.event.Version == nil && len(d.event.Tags) == 0 && !d.checkEmptyDocument()
		if !implicit {
			d.writeIndent()
			d.writeIndicator("---", true, false, false)
			if d.canonical {
				d.writeIndent()
			}
		}
		d.state = (*dumper).expectDocumentRoot
	case StreamEndEvent:
		if d.openEnded {
			d.writeIndicator("...", true, false, false)
			d.writeIndent()
		}
		d.writeStreamEnd()
		d.state = (*dumper).expectNothing
	default:
		throw(emitterError("expected DocumentStartEvent, but got " + eventRepr(d.event)))
	}
}

func (d *dumper) expectDocumentEnd() {
	if d.event.Kind == DocumentEndEvent {
		d.writeIndent()
		if d.event.Explicit {
			d.writeIndicator("...", true, false, false)
			d.writeIndent()
		}
		d.state = (*dumper).expectDocumentStart
		return
	}
	throw(emitterError("expected DocumentEndEvent, but got " + eventRepr(d.event)))
}

func (d *dumper) expectDocumentRoot() {
	d.states = append(d.states, (*dumper).expectDocumentEnd)
	d.expectNode(true, false, false, false)
}

// Node handlers.

func (d *dumper) expectNode(root, sequence, mapping, simpleKey bool) {
	d.rootContext = root
	d.sequenceContext = sequence
	d.mappingContext = mapping
	d.simpleKeyContext = simpleKey
	switch d.event.Kind {
	case AliasEvent:
		d.expectAlias()
	case ScalarEvent, SequenceStartEvent, MappingStartEvent:
		d.processAnchor("&")
		d.processTag()
		switch d.event.Kind {
		case ScalarEvent:
			d.expectScalar()
		case SequenceStartEvent:
			if d.flowLevel != 0 || d.canonical || flowStyle(d.event) || d.checkEmptySequence() {
				d.expectFlowSequence()
			} else {
				d.expectBlockSequence()
			}
		case MappingStartEvent:
			if d.flowLevel != 0 || d.canonical || flowStyle(d.event) || d.checkEmptyMapping() {
				d.expectFlowMapping()
			} else {
				d.expectBlockMapping()
			}
		}
	default:
		throw(emitterError("expected NodeEvent, but got " + eventRepr(d.event)))
	}
}

// flowStyle is the event's flow style, false for None.
func flowStyle(event *Event) bool {
	return event.FlowStyle != nil && *event.FlowStyle
}

// eventRepr is "%s" % event. Event has no __str__, so Python prints the default
// object representation, whose address is arbitrary: a stable stand-in stands
// for it.
func eventRepr(e *Event) string {
	return "<yaml.events." + e.Kind + " object at 0x7f1c2a9b0d90>"
}

// defaultTagPrefixes is Emitter.DEFAULT_TAG_PREFIXES.
func defaultTagPrefixes() map[string]string {
	return map[string]string{"!": "!", "tag:yaml.org,2002:": "!!"}
}

func (d *dumper) expectAlias() {
	if d.event.Anchor == nil {
		throw(emitterError("anchor is not specified for alias"))
	}
	d.processAnchor("*")
	d.state = d.popState()
}

func (d *dumper) expectScalar() {
	d.increaseIndent(true, false)
	d.processScalar()
	d.indent = d.popIndent()
	d.state = d.popState()
}

// Flow sequence handlers.

func (d *dumper) expectFlowSequence() {
	d.writeIndicator("[", true, true, false)
	d.flowLevel++
	d.increaseIndent(true, false)
	d.state = (*dumper).expectFirstFlowSequenceItem
}

func (d *dumper) expectFirstFlowSequenceItem() {
	if d.event.Kind == SequenceEndEvent {
		d.indent = d.popIndent()
		d.flowLevel--
		d.writeIndicator("]", false, false, false)
		d.state = d.popState()
		return
	}
	if d.canonical || d.column > d.bestWidth {
		d.writeIndent()
	}
	d.states = append(d.states, (*dumper).expectFlowSequenceItem)
	d.expectNode(false, true, false, false)
}

func (d *dumper) expectFlowSequenceItem() {
	if d.event.Kind == SequenceEndEvent {
		d.indent = d.popIndent()
		d.flowLevel--
		if d.canonical {
			d.writeIndicator(",", false, false, false)
			d.writeIndent()
		}
		d.writeIndicator("]", false, false, false)
		d.state = d.popState()
		return
	}
	d.writeIndicator(",", false, false, false)
	if d.canonical || d.column > d.bestWidth {
		d.writeIndent()
	}
	d.states = append(d.states, (*dumper).expectFlowSequenceItem)
	d.expectNode(false, true, false, false)
}

// Flow mapping handlers.

func (d *dumper) expectFlowMapping() {
	d.writeIndicator("{", true, true, false)
	d.flowLevel++
	d.increaseIndent(true, false)
	d.state = (*dumper).expectFirstFlowMappingKey
}

func (d *dumper) expectFirstFlowMappingKey() {
	if d.event.Kind == MappingEndEvent {
		d.indent = d.popIndent()
		d.flowLevel--
		d.writeIndicator("}", false, false, false)
		d.state = d.popState()
		return
	}
	if d.canonical || d.column > d.bestWidth {
		d.writeIndent()
	}
	if !d.canonical && d.checkSimpleKey() {
		d.states = append(d.states, (*dumper).expectFlowMappingSimpleValue)
		d.expectNode(false, false, true, true)
	} else {
		d.writeIndicator("?", true, false, false)
		d.states = append(d.states, (*dumper).expectFlowMappingValue)
		d.expectNode(false, false, true, false)
	}
}

func (d *dumper) expectFlowMappingKey() {
	if d.event.Kind == MappingEndEvent {
		d.indent = d.popIndent()
		d.flowLevel--
		if d.canonical {
			d.writeIndicator(",", false, false, false)
			d.writeIndent()
		}
		d.writeIndicator("}", false, false, false)
		d.state = d.popState()
		return
	}
	d.writeIndicator(",", false, false, false)
	if d.canonical || d.column > d.bestWidth {
		d.writeIndent()
	}
	if !d.canonical && d.checkSimpleKey() {
		d.states = append(d.states, (*dumper).expectFlowMappingSimpleValue)
		d.expectNode(false, false, true, true)
	} else {
		d.writeIndicator("?", true, false, false)
		d.states = append(d.states, (*dumper).expectFlowMappingValue)
		d.expectNode(false, false, true, false)
	}
}

func (d *dumper) expectFlowMappingSimpleValue() {
	d.writeIndicator(":", false, false, false)
	d.states = append(d.states, (*dumper).expectFlowMappingKey)
	d.expectNode(false, false, true, false)
}

func (d *dumper) expectFlowMappingValue() {
	if d.canonical || d.column > d.bestWidth {
		d.writeIndent()
	}
	d.writeIndicator(":", true, false, false)
	d.states = append(d.states, (*dumper).expectFlowMappingKey)
	d.expectNode(false, false, true, false)
}

// Block sequence handlers.

func (d *dumper) expectBlockSequence() {
	indentless := d.mappingContext && !d.indention
	d.increaseIndent(false, indentless)
	d.state = (*dumper).expectFirstBlockSequenceItem
}

func (d *dumper) expectFirstBlockSequenceItem() {
	d.expectBlockSequenceItem(true)
}

func (d *dumper) expectBlockSequenceItem(first bool) {
	if !first && d.event.Kind == SequenceEndEvent {
		d.indent = d.popIndent()
		d.state = d.popState()
		return
	}
	d.writeIndent()
	d.writeIndicator("-", true, false, true)
	d.states = append(d.states, (*dumper).expectBlockSequenceItemState)
	d.expectNode(false, true, false, false)
}

func (d *dumper) expectBlockSequenceItemState() { d.expectBlockSequenceItem(false) }

// Block mapping handlers.

func (d *dumper) expectBlockMapping() {
	d.increaseIndent(false, false)
	d.state = (*dumper).expectFirstBlockMappingKey
}

func (d *dumper) expectFirstBlockMappingKey() {
	d.expectBlockMappingKey(true)
}

func (d *dumper) expectBlockMappingKey(first bool) {
	if !first && d.event.Kind == MappingEndEvent {
		d.indent = d.popIndent()
		d.state = d.popState()
		return
	}
	d.writeIndent()
	if d.checkSimpleKey() {
		d.states = append(d.states, (*dumper).expectBlockMappingSimpleValue)
		d.expectNode(false, false, true, true)
	} else {
		d.writeIndicator("?", true, false, true)
		d.states = append(d.states, (*dumper).expectBlockMappingValue)
		d.expectNode(false, false, true, false)
	}
}

func (d *dumper) expectBlockMappingKeyState() { d.expectBlockMappingKey(false) }

func (d *dumper) expectBlockMappingSimpleValue() {
	d.writeIndicator(":", false, false, false)
	d.states = append(d.states, (*dumper).expectBlockMappingKeyState)
	d.expectNode(false, false, true, false)
}

func (d *dumper) expectBlockMappingValue() {
	d.writeIndent()
	d.writeIndicator(":", true, false, true)
	d.states = append(d.states, (*dumper).expectBlockMappingKeyState)
	d.expectNode(false, false, true, false)
}

// Checkers.

func (d *dumper) checkEmptySequence() bool {
	return d.event.Kind == SequenceStartEvent && len(d.events) > 0 &&
		d.events[0].Kind == SequenceEndEvent
}

func (d *dumper) checkEmptyMapping() bool {
	return d.event.Kind == MappingStartEvent && len(d.events) > 0 &&
		d.events[0].Kind == MappingEndEvent
}

func (d *dumper) checkEmptyDocument() bool {
	if d.event.Kind != DocumentStartEvent || len(d.events) == 0 {
		return false
	}
	event := d.events[0]
	return event.Kind == ScalarEvent && event.Anchor == nil && event.Tag == nil &&
		event.Implicit[0] && event.Implicit[1] && event.Value == ""
}

func (d *dumper) checkSimpleKey() bool {
	length := 0
	isNodeEvent := d.event.Kind == AliasEvent || d.event.Kind == ScalarEvent ||
		d.event.Kind == SequenceStartEvent || d.event.Kind == MappingStartEvent
	if isNodeEvent && d.event.Anchor != nil {
		if !d.hasPreparedAnchor {
			d.preparedAnchor = d.prepareAnchor(*d.event.Anchor)
			d.hasPreparedAnchor = true
		}
		length += pyLen(d.preparedAnchor)
	}
	hasTag := d.event.Kind == ScalarEvent || d.event.Kind == SequenceStartEvent ||
		d.event.Kind == MappingStartEvent
	if hasTag && d.event.Tag != nil {
		if !d.hasPreparedTag {
			d.preparedTag = d.prepareTag(*d.event.Tag)
			d.hasPreparedTag = true
		}
		length += pyLen(d.preparedTag)
	}
	if d.event.Kind == ScalarEvent {
		if d.analysis == nil {
			d.analysis = d.analyzeScalar(d.event.Value)
		}
		length += pyLen(d.analysis.scalar)
	}
	if length >= 128 {
		return false
	}
	switch {
	case d.event.Kind == AliasEvent:
		return true
	case d.event.Kind == ScalarEvent:
		return !d.analysis.empty && !d.analysis.multiline
	default:
		return d.checkEmptySequence() || d.checkEmptyMapping()
	}
}

// Anchor, tag and scalar processors.

func (d *dumper) processAnchor(indicator string) {
	if d.event.Anchor == nil {
		d.preparedAnchor = ""
		d.hasPreparedAnchor = false
		return
	}
	if !d.hasPreparedAnchor {
		d.preparedAnchor = d.prepareAnchor(*d.event.Anchor)
		d.hasPreparedAnchor = true
	}
	if d.preparedAnchor != "" {
		d.writeIndicator(indicator+d.preparedAnchor, true, false, false)
	}
	d.preparedAnchor = ""
	d.hasPreparedAnchor = false
}

func (d *dumper) processTag() {
	tag := d.event.Tag
	if d.event.Kind == ScalarEvent {
		if !d.hasStyle {
			d.style = d.chooseScalarStyle()
			d.hasStyle = true
		}
		implicit := (d.style == "" && d.event.Implicit[0]) ||
			(d.style != "" && d.event.Implicit[1])
		if (!d.canonical || tag == nil) && implicit {
			d.preparedTag = ""
			d.hasPreparedTag = false
			return
		}
		if d.event.Implicit[0] && tag == nil {
			t := "!"
			tag = &t
			d.preparedTag = ""
			d.hasPreparedTag = false
		}
	} else {
		if (!d.canonical || tag == nil) && d.event.Implicit[0] {
			d.preparedTag = ""
			d.hasPreparedTag = false
			return
		}
	}
	if tag == nil {
		throw(emitterError("tag is not specified"))
	}
	if !d.hasPreparedTag {
		d.preparedTag = d.prepareTag(*tag)
		d.hasPreparedTag = true
	}
	if d.preparedTag != "" {
		d.writeIndicator(d.preparedTag, true, false, false)
	}
	d.preparedTag = ""
	d.hasPreparedTag = false
}

func (d *dumper) chooseScalarStyle() string {
	if d.analysis == nil {
		d.analysis = d.analyzeScalar(d.event.Value)
	}
	if d.event.Style == "\"" || d.canonical {
		return "\""
	}
	if d.event.Style == "" && d.event.Implicit[0] {
		if !(d.simpleKeyContext && (d.analysis.empty || d.analysis.multiline)) &&
			((d.flowLevel != 0 && d.analysis.allowFlowPlain) ||
				(d.flowLevel == 0 && d.analysis.allowBlockPlain)) {
			return ""
		}
	}
	if d.event.Style != "" && (d.event.Style == "|" || d.event.Style == ">") {
		if d.flowLevel == 0 && !d.simpleKeyContext && d.analysis.allowBlock {
			return d.event.Style
		}
	}
	if d.event.Style == "" || d.event.Style == "'" {
		if d.analysis.allowSingleQuoted &&
			!(d.simpleKeyContext && d.analysis.multiline) {
			return "'"
		}
	}
	return "\""
}

func (d *dumper) processScalar() {
	if d.analysis == nil {
		d.analysis = d.analyzeScalar(d.event.Value)
	}
	if !d.hasStyle {
		d.style = d.chooseScalarStyle()
		d.hasStyle = true
	}
	split := !d.simpleKeyContext
	switch d.style {
	case "\"":
		d.writeDoubleQuoted(d.analysis.scalar, split)
	case "'":
		d.writeSingleQuoted(d.analysis.scalar, split)
	case ">":
		d.writeFolded(d.analysis.scalar)
	case "|":
		d.writeLiteral(d.analysis.scalar)
	default:
		d.writePlain(d.analysis.scalar, split)
	}
	d.analysis = nil
	d.style = ""
	d.hasStyle = false
}

// Analyzers.

func (d *dumper) prepareVersion(version *Tuple) string {
	major := version.Items[0].(*big.Int)
	minor := version.Items[1].(*big.Int)
	if major.Cmp(big.NewInt(1)) != 0 {
		throw(emitterError("unsupported YAML version: " + major.String() + "." + minor.String()))
	}
	return major.String() + "." + minor.String()
}

func (d *dumper) prepareTagHandle(handle string) string {
	if handle == "" {
		throw(emitterError("tag handle must not be empty"))
	}
	rs := decodePyString(handle)
	if rs[0] != '!' || rs[len(rs)-1] != '!' {
		throw(emitterError("tag handle must start and end with '!': " + pyReprStringOf(handle)))
	}
	for _, ch := range pyRunes(rs, 1, len(rs)-1) {
		if !(isAlphaNumeric(ch) || ch == '-' || ch == '_') {
			throw(emitterError("invalid character " + pyReprString([]rune{ch}) +
				" in the tag handle: " + pyReprStringOf(handle)))
		}
	}
	return handle
}

// percentByte is '%%%02X' % ord(ch), the escape a tag prefix and suffix write.
func percentByte(b byte) string {
	const hexDigits = "0123456789ABCDEF"
	return "%" + string(hexDigits[b>>4]) + string(hexDigits[b&0xF])
}

func (d *dumper) prepareTagPrefix(prefix string) string {
	if prefix == "" {
		throw(emitterError("tag prefix must not be empty"))
	}
	var chunks []string
	rs := decodePyString(prefix)
	start, end := 0, 0
	if rs[0] == '!' {
		end = 1
	}
	for end < len(rs) {
		ch := rs[end]
		if isAlphaNumeric(ch) || strings.ContainsRune("-;/?!:@&=+$,_.~*'()[]", ch) {
			end++
			continue
		}
		if start < end {
			chunks = append(chunks, encodePyRunes(rs[start:end]))
		}
		start = end + 1
		end++
		for _, b := range []byte(encodePyRunes([]rune{ch})) {
			chunks = append(chunks, percentByte(b))
		}
	}
	if start < end {
		chunks = append(chunks, encodePyRunes(rs[start:end]))
	}
	return strings.Join(chunks, "")
}

func (d *dumper) prepareTag(tag string) string {
	if tag == "" {
		throw(emitterError("tag must not be empty"))
	}
	if tag == "!" {
		return tag
	}
	handle := ""
	suffix := tag
	for _, prefix := range sortedKeys(d.tagPrefixes) {
		if strings.HasPrefix(tag, prefix) && (prefix == "!" || len(prefix) < len(tag)) {
			handle = d.tagPrefixes[prefix]
			suffix = tag[len(prefix):]
		}
	}
	var chunks []string
	rs := decodePyString(suffix)
	start, end := 0, 0
	for end < len(rs) {
		ch := rs[end]
		if isAlphaNumeric(ch) || strings.ContainsRune("-;/?:@&=+$,_.~*'()[]", ch) ||
			(ch == '!' && handle != "!") {
			end++
			continue
		}
		if start < end {
			chunks = append(chunks, encodePyRunes(rs[start:end]))
		}
		start = end + 1
		end++
		for _, b := range []byte(encodePyRunes([]rune{ch})) {
			chunks = append(chunks, percentByte(b))
		}
	}
	if start < end {
		chunks = append(chunks, encodePyRunes(rs[start:end]))
	}
	suffixText := strings.Join(chunks, "")
	if handle != "" {
		return handle + suffixText
	}
	return "!<" + suffixText + ">"
}

func (d *dumper) prepareAnchor(anchor string) string {
	if anchor == "" {
		throw(emitterError("anchor must not be empty"))
	}
	for _, ch := range decodePyString(anchor) {
		if !(isAlphaNumeric(ch) || ch == '-' || ch == '_') {
			throw(emitterError("invalid character " + pyReprString([]rune{ch}) +
				" in the anchor: " + pyReprStringOf(anchor)))
		}
	}
	return anchor
}

func (d *dumper) analyzeScalar(scalar string) *scalarAnalysis {
	if scalar == "" {
		return &scalarAnalysis{scalar: scalar, empty: true,
			allowFlowPlain: false, allowBlockPlain: true,
			allowSingleQuoted: true, allowDoubleQuoted: true, allowBlock: false}
	}
	blockIndicators := false
	flowIndicators := false
	lineBreaks := false
	specialCharacters := false

	leadingSpace := false
	leadingBreak := false
	trailingSpace := false
	trailingBreak := false
	breakSpace := false
	spaceBreak := false

	rs := decodePyString(scalar)
	if strings.HasPrefix(scalar, "---") || strings.HasPrefix(scalar, "...") {
		blockIndicators = true
		flowIndicators = true
	}
	precededByWhitespace := true
	followedByWhitespace := len(rs) == 1 || isBlankZ(rs[1])
	previousSpace := false
	previousBreak := false

	for index := 0; index < len(rs); index++ {
		ch := rs[index]
		if index == 0 {
			if strings.ContainsRune("#,[]{}&*!|>'\"%@`", ch) {
				flowIndicators = true
				blockIndicators = true
			}
			if ch == '?' || ch == ':' {
				flowIndicators = true
				if followedByWhitespace {
					blockIndicators = true
				}
			}
			if ch == '-' && followedByWhitespace {
				flowIndicators = true
				blockIndicators = true
			}
		} else {
			if strings.ContainsRune(",?[]{}", ch) {
				flowIndicators = true
			}
			if ch == ':' {
				flowIndicators = true
				if followedByWhitespace {
					blockIndicators = true
				}
			}
			if ch == '#' && precededByWhitespace {
				flowIndicators = true
				blockIndicators = true
			}
		}
		if isScalarBreak(ch) {
			lineBreaks = true
		}
		if !(ch == '\n' || (ch >= 0x20 && ch <= 0x7E)) {
			if (ch == 0x85 || (ch >= 0xA0 && ch <= 0xD7FF) ||
				(ch >= 0xE000 && ch <= 0xFFFD) ||
				(ch >= 0x10000 && ch < 0x10FFFF)) && ch != 0xFEFF {
				if !d.allowUnicode {
					specialCharacters = true
				}
			} else {
				specialCharacters = true
			}
		}
		switch {
		case ch == ' ':
			if index == 0 {
				leadingSpace = true
			}
			if index == len(rs)-1 {
				trailingSpace = true
			}
			if previousBreak {
				breakSpace = true
			}
			previousSpace = true
			previousBreak = false
		case isScalarBreak(ch):
			if index == 0 {
				leadingBreak = true
			}
			if index == len(rs)-1 {
				trailingBreak = true
			}
			if previousSpace {
				spaceBreak = true
			}
			previousSpace = false
			previousBreak = true
		default:
			previousSpace = false
			previousBreak = false
		}
		precededByWhitespace = isBlankZ(ch)
		followedByWhitespace = index+1 >= len(rs) || isBlankZ(rs[index+1])
	}

	allowFlowPlain := true
	allowBlockPlain := true
	allowSingleQuoted := true
	allowDoubleQuoted := true
	allowBlock := true

	if leadingSpace || leadingBreak || trailingSpace || trailingBreak {
		allowFlowPlain = false
		allowBlockPlain = false
	}
	if trailingSpace {
		allowBlock = false
	}
	if breakSpace {
		allowFlowPlain = false
		allowBlockPlain = false
		allowSingleQuoted = false
	}
	if spaceBreak || specialCharacters {
		allowFlowPlain = false
		allowBlockPlain = false
		allowSingleQuoted = false
		allowBlock = false
	}
	if lineBreaks {
		allowFlowPlain = false
		allowBlockPlain = false
	}
	if flowIndicators {
		allowFlowPlain = false
	}
	if blockIndicators {
		allowBlockPlain = false
	}
	return &scalarAnalysis{scalar: scalar, multiline: lineBreaks,
		allowFlowPlain: allowFlowPlain, allowBlockPlain: allowBlockPlain,
		allowSingleQuoted: allowSingleQuoted, allowDoubleQuoted: allowDoubleQuoted,
		allowBlock: allowBlock}
}

// Writers.

func (d *dumper) writeStreamStart() {
	if strings.HasPrefix(d.encoding, "utf-16") {
		data, perr := encodePyStr("\uFEFF", d.encoding)
		if perr != nil {
			throw(perr)
		}
		d.stream.writeBytes(data)
	}
}

func (d *dumper) writeStreamEnd() {}

func (d *dumper) writeIndicator(indicator string, needWhitespace, whitespace, indention bool) {
	data := indicator
	if !(d.whitespace || !needWhitespace) {
		data = " " + indicator
	}
	d.whitespace = whitespace
	d.indention = d.indention && indention
	d.column += pyLen(data)
	d.openEnded = false
	d.writeData(data)
}

func (d *dumper) writeIndent() {
	indent := d.indent
	if indent == -1 {
		indent = 0
	}
	if !d.indention || d.column > indent ||
		(d.column == indent && !d.whitespace) {
		d.writeLineBreak("")
	}
	if d.column < indent {
		d.whitespace = true
		data := pyRepeat(" ", indent-d.column)
		d.column = indent
		d.writeData(data)
	}
}

func (d *dumper) writeLineBreak(data string) {
	if data == "" {
		data = d.bestLineBreak
	}
	d.whitespace = true
	d.indention = true
	d.line++
	d.column = 0
	d.writeData(data)
}

func (d *dumper) writeVersionDirective(versionText string) {
	d.writeData("%YAML " + versionText)
	d.writeLineBreak("")
}

func (d *dumper) writeTagDirective(handleText, prefixText string) {
	d.writeData("%TAG " + handleText + " " + prefixText)
	d.writeLineBreak("")
}

func (d *dumper) writeData(data string) {
	if d.encoding != "" {
		b, perr := encodePyStr(data, d.encoding)
		if perr != nil {
			throw(perr)
		}
		d.stream.writeBytes(b)
		return
	}
	d.stream.writeStr(data)
}

// writeRunes writes text[start:end] and counts its length in the column, the
// way the original's writers do.
func (d *dumper) writeRunes(rs []rune, start, end int) {
	data := encodePyRunes(pyRunes(rs, start, end))
	d.column += pyLen(data)
	d.writeData(data)
}

// Scalar writers.

func (d *dumper) writeSingleQuoted(text string, split bool) {
	d.writeIndicator("'", true, false, false)
	spaces := false
	breaks := false
	rs := decodePyString(text)
	start, end := 0, 0
	for end <= len(rs) {
		var ch rune
		haveCh := false
		if end < len(rs) {
			ch = rs[end]
			haveCh = true
		}
		if spaces {
			if !haveCh || ch != ' ' {
				if start+1 == end && d.column > d.bestWidth && split &&
					start != 0 && end != len(rs) {
					d.writeIndent()
				} else {
					d.writeRunes(rs, start, end)
				}
				start = end
			}
		} else if breaks {
			if !haveCh || !isScalarBreak(ch) {
				if len(rs) > 0 && rs[start] == '\n' {
					d.writeLineBreak("")
				}
				for _, br := range rs[start:end] {
					if br == '\n' {
						d.writeLineBreak("")
					} else {
						d.writeLineBreak(encodePyRunes([]rune{br}))
					}
				}
				d.writeIndent()
				start = end
			}
		} else if !haveCh || ch == ' ' || isScalarBreak(ch) || ch == '\'' {
			if start < end {
				d.writeRunes(rs, start, end)
				start = end
			}
		}
		if haveCh && ch == '\'' {
			d.column += 2
			d.writeData("''")
			start = end + 1
		}
		if haveCh {
			spaces = ch == ' '
			breaks = isScalarBreak(ch)
		}
		end++
	}
	d.writeIndicator("'", false, false, false)
}

func isScalarBreak(r rune) bool {
	switch r {
	case '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

var emitterEscapeReplacements = map[rune]string{
	0:      "0",
	0x07:   "a",
	0x08:   "b",
	0x09:   "t",
	0x0A:   "n",
	0x0B:   "v",
	0x0C:   "f",
	0x0D:   "r",
	0x1B:   "e",
	'"':    "\"",
	'\\':   "\\",
	0x85:   "N",
	0xA0:   "_",
	0x2028: "L",
	0x2029: "P",
}

func (d *dumper) writeDoubleQuoted(text string, split bool) {
	d.writeIndicator("\"", true, false, false)
	rs := decodePyString(text)
	start, end := 0, 0
	for end <= len(rs) {
		var ch rune
		haveCh := false
		if end < len(rs) {
			ch = rs[end]
			haveCh = true
		}
		needEscape := !haveCh
		if haveCh {
			switch {
			case ch == '"' || ch == '\\' || ch == 0x85 || ch == 0x2028 ||
				ch == 0x2029 || ch == 0xFEFF:
				needEscape = true
			case !(ch >= 0x20 && ch <= 0x7E ||
				(d.allowUnicode && ((ch >= 0xA0 && ch <= 0xD7FF) ||
					(ch >= 0xE000 && ch <= 0xFFFD)))):
				needEscape = true
			}
		}
		if needEscape {
			if start < end {
				d.writeRunes(rs, start, end)
				start = end
			}
			if haveCh {
				var data string
				if repl, ok := emitterEscapeReplacements[ch]; ok {
					data = "\\" + repl
				} else if ch <= 0xFF {
					data = "\\x" + hex2(ch)
				} else if ch <= 0xFFFF {
					data = "\\u" + hex4(ch)
				} else {
					data = "\\U" + hex8(ch)
				}
				d.column += pyLen(data)
				d.writeData(data)
				start = end + 1
			}
		}
		if 0 < end && end < len(rs)-1 && (ch == ' ' || start >= end) &&
			d.column+(end-start) > d.bestWidth && split {
			data := encodePyRunes(pyRunes(rs, start, end)) + "\\"
			if start < end {
				start = end
			}
			d.column += pyLen(data)
			d.writeData(data)
			d.writeIndent()
			d.whitespace = false
			d.indention = false
			if start < len(rs) && rs[start] == ' ' {
				d.column++
				d.writeData("\\")
			}
		}
		end++
	}
	d.writeIndicator("\"", false, false, false)
}

func hex2(r rune) string { return strings.ToUpper(fmtHex(r, 2)) }
func hex4(r rune) string { return strings.ToUpper(fmtHex(r, 4)) }
func hex8(r rune) string { return strings.ToUpper(fmtHex(r, 8)) }

func fmtHex(r rune, width int) string {
	s := strconv.FormatUint(uint64(r), 16)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

func (d *dumper) determineBlockHints(text string) string {
	hints := ""
	rs := decodePyString(text)
	if len(rs) > 0 {
		if rs[0] == ' ' || isScalarBreak(rs[0]) {
			hints += strconv.Itoa(d.bestIndent)
		}
		if !isScalarBreak(rs[len(rs)-1]) {
			hints += "-"
		} else if len(rs) == 1 || isScalarBreak(rs[len(rs)-2]) {
			hints += "+"
		}
	}
	return hints
}

func (d *dumper) writeFolded(text string) {
	hints := d.determineBlockHints(text)
	d.writeIndicator(">"+hints, true, false, false)
	if strings.HasSuffix(hints, "+") {
		d.openEnded = true
	}
	d.writeLineBreak("")
	leadingSpace := true
	spaces := false
	breaks := true
	rs := decodePyString(text)
	start, end := 0, 0
	for end <= len(rs) {
		var ch rune
		haveCh := false
		if end < len(rs) {
			ch = rs[end]
			haveCh = true
		}
		if breaks {
			if !haveCh || !isScalarBreak(ch) {
				if !leadingSpace && haveCh && ch != ' ' && len(rs) > 0 && rs[start] == '\n' {
					d.writeLineBreak("")
				}
				leadingSpace = haveCh && ch == ' '
				for _, br := range rs[start:end] {
					if br == '\n' {
						d.writeLineBreak("")
					} else {
						d.writeLineBreak(encodePyRunes([]rune{br}))
					}
				}
				if haveCh {
					d.writeIndent()
				}
				start = end
			}
		} else if spaces {
			if !haveCh || ch != ' ' {
				if start+1 == end && d.column > d.bestWidth {
					d.writeIndent()
				} else {
					d.writeRunes(rs, start, end)
				}
				start = end
			}
		} else if !haveCh || ch == ' ' || isScalarBreak(ch) {
			d.writeRunes(rs, start, end)
			if !haveCh {
				d.writeLineBreak("")
			}
			start = end
		}
		if haveCh {
			breaks = isScalarBreak(ch)
			spaces = ch == ' '
		}
		end++
	}
}

func (d *dumper) writeLiteral(text string) {
	hints := d.determineBlockHints(text)
	d.writeIndicator("|"+hints, true, false, false)
	if strings.HasSuffix(hints, "+") {
		d.openEnded = true
	}
	d.writeLineBreak("")
	breaks := true
	rs := decodePyString(text)
	start, end := 0, 0
	for end <= len(rs) {
		var ch rune
		haveCh := false
		if end < len(rs) {
			ch = rs[end]
			haveCh = true
		}
		if breaks {
			if !haveCh || !isScalarBreak(ch) {
				for _, br := range rs[start:end] {
					if br == '\n' {
						d.writeLineBreak("")
					} else {
						d.writeLineBreak(encodePyRunes([]rune{br}))
					}
				}
				if haveCh {
					d.writeIndent()
				}
				start = end
			}
		} else if !haveCh || isScalarBreak(ch) {
			d.writeRunes(rs, start, end)
			if !haveCh {
				d.writeLineBreak("")
			}
			start = end
		}
		if haveCh {
			breaks = isScalarBreak(ch)
		}
		end++
	}
}

func (d *dumper) writePlain(text string, split bool) {
	if d.rootContext {
		d.openEnded = true
	}
	if text == "" {
		return
	}
	if !d.whitespace {
		d.column++
		d.writeData(" ")
	}
	d.whitespace = false
	d.indention = false
	spaces := false
	breaks := false
	rs := decodePyString(text)
	start, end := 0, 0
	for end <= len(rs) {
		var ch rune
		haveCh := false
		if end < len(rs) {
			ch = rs[end]
			haveCh = true
		}
		if spaces {
			if !haveCh || ch != ' ' {
				if start+1 == end && d.column > d.bestWidth && split {
					d.writeIndent()
					d.whitespace = false
					d.indention = false
				} else {
					d.writeRunes(rs, start, end)
				}
				start = end
			}
		} else if breaks {
			if !haveCh || !isScalarBreak(ch) {
				if len(rs) > 0 && rs[start] == '\n' {
					d.writeLineBreak("")
				}
				for _, br := range rs[start:end] {
					if br == '\n' {
						d.writeLineBreak("")
					} else {
						d.writeLineBreak(encodePyRunes([]rune{br}))
					}
				}
				d.writeIndent()
				d.whitespace = false
				d.indention = false
				start = end
			}
		} else if !haveCh || ch == ' ' || isScalarBreak(ch) {
			d.writeRunes(rs, start, end)
			start = end
		}
		if haveCh {
			spaces = ch == ' '
			breaks = isScalarBreak(ch)
		}
		end++
	}
}

func (d *dumper) popState() emitterStateFunc {
	if len(d.states) == 0 {
		return nil
	}
	s := d.states[len(d.states)-1]
	d.states = d.states[:len(d.states)-1]
	return s
}

func (d *dumper) popIndent() int {
	v := d.indents[len(d.indents)-1]
	d.indents = d.indents[:len(d.indents)-1]
	return v
}
