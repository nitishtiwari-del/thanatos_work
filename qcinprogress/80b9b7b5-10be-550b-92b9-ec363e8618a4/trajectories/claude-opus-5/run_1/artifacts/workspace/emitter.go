package yaml

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// defaultTagPrefixes is Emitter.DEFAULT_TAG_PREFIXES.
var defaultTagPrefixes = map[string]string{"!": "!", "tag:yaml.org,2002:": "!!"}

// outStream is the in-memory stream a dumper writes to: a StringIO when no
// encoding is given, a BytesIO when one is.
type outStream struct {
	text    []rune
	bytes   []byte
	isBytes bool
}

func (s *outStream) writeText(data []rune) {
	if s.isBytes {
		raise(typeError("a bytes-like object is required, not 'str'"))
	}
	s.text = append(s.text, data...)
}

func (s *outStream) writeBytes(data []byte) {
	if !s.isBytes {
		raise(typeError("string argument expected, got 'bytes'"))
	}
	s.bytes = append(s.bytes, data...)
}

// value is stream.getvalue().
func (s *outStream) value() any {
	if s.isBytes {
		return s.bytes
	}
	return pyString(s.text)
}

// scalarAnalysis is ScalarAnalysis.
type scalarAnalysis struct {
	scalar            []rune
	empty             bool
	multiline         bool
	allowFlowPlain    bool
	allowBlockPlain   bool
	allowSingleQuoted bool
	allowDoubleQuoted bool
	allowBlock        bool
}

// emitterState is one of the emitter's state methods.
type emitterState func()

// emitter writes events as YAML text.
type emitter struct {
	stream   *outStream
	encoding string

	states []emitterState
	state  emitterState

	events []*Event
	event  *Event

	indents []*int
	indent  *int

	flowLevel int

	rootContext      bool
	sequenceContext  bool
	mappingContext   bool
	simpleKeyContext bool

	line       int
	column     int
	whitespace bool
	indention  bool

	openEnded bool

	canonical     bool
	allowUnicode  bool
	bestIndent    int
	bestWidth     int
	bestLineBreak []rune

	tagPrefixes map[string]string

	preparedAnchor *string
	preparedTag    *string

	analysis *scalarAnalysis
	style    *string
}

func newEmitter(stream *outStream, opts DumpOptions) *emitter {
	e := &emitter{
		stream:       stream,
		whitespace:   true,
		indention:    true,
		canonical:    opts.Canonical,
		allowUnicode: opts.AllowUnicode,
		bestIndent:   2,
		bestWidth:    80,
	}
	e.state = e.expectStreamStart
	if opts.Indent != 0 && 1 < opts.Indent && opts.Indent < 10 {
		e.bestIndent = opts.Indent
	}
	if opts.Width != 0 && opts.Width > e.bestIndent*2 {
		e.bestWidth = opts.Width
	}
	e.bestLineBreak = []rune{'\n'}
	switch opts.LineBreak {
	case "\r", "\n", "\r\n":
		e.bestLineBreak = pyRunes(opts.LineBreak)
	}
	return e
}

func emitterError(msg string) {
	raise(&YAMLError{Class: classEmitterError, Msg: msg})
}

// emit is emitter.emit(event).
func (e *emitter) emit(event *Event) {
	e.events = append(e.events, event)
	for !e.needMoreEvents() {
		e.event = e.events[0]
		e.events = e.events[1:]
		e.state()
		e.event = nil
	}
}

func (e *emitter) needMoreEvents() bool {
	if len(e.events) == 0 {
		return true
	}
	event := e.events[0]
	switch {
	case event.Kind == DocumentStartEvent:
		return e.needEvents(1)
	case event.Kind == SequenceStartEvent:
		return e.needEvents(2)
	case event.Kind == MappingStartEvent:
		return e.needEvents(3)
	}
	return false
}

func (e *emitter) needEvents(count int) bool {
	level := 0
	for _, event := range e.events[1:] {
		switch {
		case event.Kind == DocumentStartEvent || event.isCollectionStart():
			level++
		case event.Kind == DocumentEndEvent || event.isCollectionEnd():
			level--
		case event.Kind == StreamEndEvent:
			level = -1
		}
		if level < 0 {
			return false
		}
	}
	return len(e.events) < count+1
}

func (e *emitter) increaseIndent(flow, indentless bool) {
	e.indents = append(e.indents, e.indent)
	if e.indent == nil {
		value := 0
		if flow {
			value = e.bestIndent
		}
		e.indent = &value
	} else if !indentless {
		value := *e.indent + e.bestIndent
		e.indent = &value
	}
}

func (e *emitter) popIndent() {
	e.indent = e.indents[len(e.indents)-1]
	e.indents = e.indents[:len(e.indents)-1]
}

func (e *emitter) popState() emitterState {
	state := e.states[len(e.states)-1]
	e.states = e.states[:len(e.states)-1]
	return state
}

// States: stream handlers.

func (e *emitter) expectStreamStart() {
	if e.event.Kind == StreamStartEvent {
		if e.event.Encoding != nil && *e.event.Encoding != "" {
			e.encoding = *e.event.Encoding
		}
		e.writeStreamStart()
		e.state = e.expectFirstDocumentStart
		return
	}
	emitterError("expected StreamStartEvent, but got " + e.event.repr())
}

func (e *emitter) expectNothing() {
	emitterError("expected nothing, but got " + e.event.repr())
}

// States: document handlers.

func (e *emitter) expectFirstDocumentStart() { e.expectDocumentStart(true) }

func (e *emitter) expectNextDocumentStart() { e.expectDocumentStart(false) }

func (e *emitter) expectDocumentStart(first bool) {
	switch {
	case e.event.Kind == DocumentStartEvent:
		if (e.event.Version != nil || len(e.event.Tags) > 0) && e.openEnded {
			e.writeIndicator("...", true, false, false)
			e.writeIndent()
		}
		if e.event.Version != nil {
			e.writeVersionDirective(e.prepareVersion(e.event.Version))
		}
		e.tagPrefixes = map[string]string{}
		for prefix, handle := range defaultTagPrefixes {
			e.tagPrefixes[prefix] = handle
		}
		if len(e.event.Tags) > 0 {
			handles := make([]string, 0, len(e.event.Tags))
			for handle := range e.event.Tags {
				handles = append(handles, handle)
			}
			sort.Strings(handles)
			for _, handle := range handles {
				prefix := e.event.Tags[handle]
				e.tagPrefixes[prefix] = handle
				handleText := e.prepareTagHandle(handle)
				prefixText := e.prepareTagPrefix(prefix)
				e.writeTagDirective(handleText, prefixText)
			}
		}
		implicit := first && !e.event.Explicit && !e.canonical &&
			e.event.Version == nil && len(e.event.Tags) == 0 &&
			!e.checkEmptyDocument()
		if !implicit {
			e.writeIndent()
			e.writeIndicator("---", true, false, false)
			if e.canonical {
				e.writeIndent()
			}
		}
		e.state = e.expectDocumentRoot
	case e.event.Kind == StreamEndEvent:
		if e.openEnded {
			e.writeIndicator("...", true, false, false)
			e.writeIndent()
		}
		e.writeStreamEnd()
		e.state = e.expectNothing
	default:
		emitterError("expected DocumentStartEvent, but got " + e.event.repr())
	}
}

func (e *emitter) expectDocumentEnd() {
	if e.event.Kind != DocumentEndEvent {
		emitterError("expected DocumentEndEvent, but got " + e.event.repr())
	}
	e.writeIndent()
	if e.event.Explicit {
		e.writeIndicator("...", true, false, false)
		e.writeIndent()
	}
	e.state = e.expectNextDocumentStart
}

func (e *emitter) expectDocumentRoot() {
	e.states = append(e.states, e.expectDocumentEnd)
	e.expectNode(true, false, false, false)
}

// States: node handlers.

func (e *emitter) expectNode(root, sequence, mapping, simpleKey bool) {
	e.rootContext = root
	e.sequenceContext = sequence
	e.mappingContext = mapping
	e.simpleKeyContext = simpleKey
	switch {
	case e.event.Kind == AliasEvent:
		e.expectAlias()
	case e.event.Kind == ScalarEvent || e.event.isCollectionStart():
		e.processAnchor("&")
		e.processTag()
		switch e.event.Kind {
		case ScalarEvent:
			e.expectScalar()
		case SequenceStartEvent:
			if e.flowLevel != 0 || e.canonical || isTrue(e.event.FlowStyle) ||
				e.checkEmptySequence() {
				e.expectFlowSequence()
			} else {
				e.expectBlockSequence()
			}
		case MappingStartEvent:
			if e.flowLevel != 0 || e.canonical || isTrue(e.event.FlowStyle) ||
				e.checkEmptyMapping() {
				e.expectFlowMapping()
			} else {
				e.expectBlockMapping()
			}
		}
	default:
		emitterError("expected NodeEvent, but got " + e.event.repr())
	}
}

func isTrue(flag *bool) bool { return flag != nil && *flag }

func (e *emitter) expectAlias() {
	if e.event.Anchor == nil {
		emitterError("anchor is not specified for alias")
	}
	e.processAnchor("*")
	e.state = e.popState()
}

func (e *emitter) expectScalar() {
	e.increaseIndent(true, false)
	e.processScalar()
	e.popIndent()
	e.state = e.popState()
}

// States: flow sequence handlers.

func (e *emitter) expectFlowSequence() {
	e.writeIndicator("[", true, true, false)
	e.flowLevel++
	e.increaseIndent(true, false)
	e.state = e.expectFirstFlowSequenceItem
}

func (e *emitter) expectFirstFlowSequenceItem() {
	if e.event.Kind == SequenceEndEvent {
		e.popIndent()
		e.flowLevel--
		e.writeIndicator("]", false, false, false)
		e.state = e.popState()
		return
	}
	if e.canonical || e.column > e.bestWidth {
		e.writeIndent()
	}
	e.states = append(e.states, e.expectFlowSequenceItem)
	e.expectNode(false, true, false, false)
}

func (e *emitter) expectFlowSequenceItem() {
	if e.event.Kind == SequenceEndEvent {
		e.popIndent()
		e.flowLevel--
		if e.canonical {
			e.writeIndicator(",", false, false, false)
			e.writeIndent()
		}
		e.writeIndicator("]", false, false, false)
		e.state = e.popState()
		return
	}
	e.writeIndicator(",", false, false, false)
	if e.canonical || e.column > e.bestWidth {
		e.writeIndent()
	}
	e.states = append(e.states, e.expectFlowSequenceItem)
	e.expectNode(false, true, false, false)
}

// States: flow mapping handlers.

func (e *emitter) expectFlowMapping() {
	e.writeIndicator("{", true, true, false)
	e.flowLevel++
	e.increaseIndent(true, false)
	e.state = e.expectFirstFlowMappingKey
}

func (e *emitter) expectFirstFlowMappingKey() {
	if e.event.Kind == MappingEndEvent {
		e.popIndent()
		e.flowLevel--
		e.writeIndicator("}", false, false, false)
		e.state = e.popState()
		return
	}
	if e.canonical || e.column > e.bestWidth {
		e.writeIndent()
	}
	if !e.canonical && e.checkSimpleKey() {
		e.states = append(e.states, e.expectFlowMappingSimpleValue)
		e.expectNode(false, false, true, true)
		return
	}
	e.writeIndicator("?", true, false, false)
	e.states = append(e.states, e.expectFlowMappingValue)
	e.expectNode(false, false, true, false)
}

func (e *emitter) expectFlowMappingKey() {
	if e.event.Kind == MappingEndEvent {
		e.popIndent()
		e.flowLevel--
		if e.canonical {
			e.writeIndicator(",", false, false, false)
			e.writeIndent()
		}
		e.writeIndicator("}", false, false, false)
		e.state = e.popState()
		return
	}
	e.writeIndicator(",", false, false, false)
	if e.canonical || e.column > e.bestWidth {
		e.writeIndent()
	}
	if !e.canonical && e.checkSimpleKey() {
		e.states = append(e.states, e.expectFlowMappingSimpleValue)
		e.expectNode(false, false, true, true)
		return
	}
	e.writeIndicator("?", true, false, false)
	e.states = append(e.states, e.expectFlowMappingValue)
	e.expectNode(false, false, true, false)
}

func (e *emitter) expectFlowMappingSimpleValue() {
	e.writeIndicator(":", false, false, false)
	e.states = append(e.states, e.expectFlowMappingKey)
	e.expectNode(false, false, true, false)
}

func (e *emitter) expectFlowMappingValue() {
	if e.canonical || e.column > e.bestWidth {
		e.writeIndent()
	}
	e.writeIndicator(":", true, false, false)
	e.states = append(e.states, e.expectFlowMappingKey)
	e.expectNode(false, false, true, false)
}

// States: block sequence handlers.

func (e *emitter) expectBlockSequence() {
	indentless := e.mappingContext && !e.indention
	e.increaseIndent(false, indentless)
	e.state = e.expectFirstBlockSequenceItem
}

func (e *emitter) expectFirstBlockSequenceItem() { e.expectBlockSequenceItem(true) }

func (e *emitter) expectNextBlockSequenceItem() { e.expectBlockSequenceItem(false) }

func (e *emitter) expectBlockSequenceItem(first bool) {
	if !first && e.event.Kind == SequenceEndEvent {
		e.popIndent()
		e.state = e.popState()
		return
	}
	e.writeIndent()
	e.writeIndicator("-", true, false, true)
	e.states = append(e.states, e.expectNextBlockSequenceItem)
	e.expectNode(false, true, false, false)
}

// States: block mapping handlers.

func (e *emitter) expectBlockMapping() {
	e.increaseIndent(false, false)
	e.state = e.expectFirstBlockMappingKey
}

func (e *emitter) expectFirstBlockMappingKey() { e.expectBlockMappingKey(true) }

func (e *emitter) expectNextBlockMappingKey() { e.expectBlockMappingKey(false) }

func (e *emitter) expectBlockMappingKey(first bool) {
	if !first && e.event.Kind == MappingEndEvent {
		e.popIndent()
		e.state = e.popState()
		return
	}
	e.writeIndent()
	if e.checkSimpleKey() {
		e.states = append(e.states, e.expectBlockMappingSimpleValue)
		e.expectNode(false, false, true, true)
		return
	}
	e.writeIndicator("?", true, false, true)
	e.states = append(e.states, e.expectBlockMappingValue)
	e.expectNode(false, false, true, false)
}

func (e *emitter) expectBlockMappingSimpleValue() {
	e.writeIndicator(":", false, false, false)
	e.states = append(e.states, e.expectNextBlockMappingKey)
	e.expectNode(false, false, true, false)
}

func (e *emitter) expectBlockMappingValue() {
	e.writeIndent()
	e.writeIndicator(":", true, false, true)
	e.states = append(e.states, e.expectNextBlockMappingKey)
	e.expectNode(false, false, true, false)
}

// Checkers.

func (e *emitter) checkEmptySequence() bool {
	return e.event.Kind == SequenceStartEvent && len(e.events) > 0 &&
		e.events[0].Kind == SequenceEndEvent
}

func (e *emitter) checkEmptyMapping() bool {
	return e.event.Kind == MappingStartEvent && len(e.events) > 0 &&
		e.events[0].Kind == MappingEndEvent
}

func (e *emitter) checkEmptyDocument() bool {
	if e.event.Kind != DocumentStartEvent || len(e.events) == 0 {
		return false
	}
	event := e.events[0]
	return event.Kind == ScalarEvent && event.Anchor == nil && event.Tag == nil &&
		event.Implicit[0] && event.Value == ""
}

func (e *emitter) checkSimpleKey() bool {
	length := 0
	if e.event.isNodeEvent() && e.event.Anchor != nil {
		if e.preparedAnchor == nil {
			e.preparedAnchor = str(e.prepareAnchor(*e.event.Anchor))
		}
		length += pyLen(*e.preparedAnchor)
	}
	if (e.event.Kind == ScalarEvent || e.event.isCollectionStart()) && e.event.Tag != nil {
		if e.preparedTag == nil {
			e.preparedTag = str(e.prepareTag(*e.event.Tag))
		}
		length += pyLen(*e.preparedTag)
	}
	if e.event.Kind == ScalarEvent {
		if e.analysis == nil {
			e.analysis = e.analyzeScalar(pyRunes(e.event.Value))
		}
		length += len(e.analysis.scalar)
	}
	return length < 128 && (e.event.Kind == AliasEvent ||
		(e.event.Kind == ScalarEvent && !e.analysis.empty && !e.analysis.multiline) ||
		e.checkEmptySequence() || e.checkEmptyMapping())
}

// Anchor, tag and scalar processors.

func (e *emitter) processAnchor(indicator string) {
	if e.event.Anchor == nil {
		e.preparedAnchor = nil
		return
	}
	if e.preparedAnchor == nil {
		e.preparedAnchor = str(e.prepareAnchor(*e.event.Anchor))
	}
	if *e.preparedAnchor != "" {
		e.writeIndicator(indicator+*e.preparedAnchor, true, false, false)
	}
	e.preparedAnchor = nil
}

func (e *emitter) processTag() {
	tag := e.event.Tag
	if e.event.Kind == ScalarEvent {
		if e.style == nil {
			e.style = str(e.chooseScalarStyle())
		}
		if (!e.canonical || tag == nil) &&
			((*e.style == "" && e.event.Implicit[0]) || (*e.style != "" && e.event.Implicit[1])) {
			e.preparedTag = nil
			return
		}
		if e.event.Implicit[0] && tag == nil {
			tag = str("!")
			e.preparedTag = nil
		}
	} else {
		if (!e.canonical || tag == nil) && e.event.Implicit[0] {
			e.preparedTag = nil
			return
		}
	}
	if tag == nil {
		emitterError("tag is not specified")
	}
	if e.preparedTag == nil {
		e.preparedTag = str(e.prepareTag(*tag))
	}
	if *e.preparedTag != "" {
		e.writeIndicator(*e.preparedTag, true, false, false)
	}
	e.preparedTag = nil
}

func (e *emitter) chooseScalarStyle() string {
	if e.analysis == nil {
		e.analysis = e.analyzeScalar(pyRunes(e.event.Value))
	}
	if e.event.Style == "\"" || e.canonical {
		return "\""
	}
	if e.event.Style == "" && e.event.Implicit[0] {
		if !(e.simpleKeyContext && (e.analysis.empty || e.analysis.multiline)) &&
			((e.flowLevel != 0 && e.analysis.allowFlowPlain) ||
				(e.flowLevel == 0 && e.analysis.allowBlockPlain)) {
			return ""
		}
	}
	if e.event.Style != "" && (e.event.Style == "|" || e.event.Style == ">") {
		if e.flowLevel == 0 && !e.simpleKeyContext && e.analysis.allowBlock {
			return e.event.Style
		}
	}
	if e.event.Style == "" || e.event.Style == "'" {
		if e.analysis.allowSingleQuoted && !(e.simpleKeyContext && e.analysis.multiline) {
			return "'"
		}
	}
	return "\""
}

func (e *emitter) processScalar() {
	if e.analysis == nil {
		e.analysis = e.analyzeScalar(pyRunes(e.event.Value))
	}
	if e.style == nil {
		e.style = str(e.chooseScalarStyle())
	}
	split := !e.simpleKeyContext
	switch *e.style {
	case "\"":
		e.writeDoubleQuoted(e.analysis.scalar, split)
	case "'":
		e.writeSingleQuoted(e.analysis.scalar, split)
	case ">":
		e.writeFolded(e.analysis.scalar)
	case "|":
		e.writeLiteral(e.analysis.scalar)
	default:
		e.writePlain(e.analysis.scalar, split)
	}
	e.analysis = nil
	e.style = nil
}

// Analyzers.

func (e *emitter) prepareVersion(version *Tuple) string {
	major := mustRepr(version.Items[0])
	minor := mustRepr(version.Items[1])
	if major != "1" {
		emitterError("unsupported YAML version: " + major + "." + minor)
	}
	return major + "." + minor
}

func (e *emitter) prepareTagHandle(handle string) string {
	rs := pyRunes(handle)
	if len(rs) == 0 {
		emitterError("tag handle must not be empty")
	}
	if rs[0] != '!' || rs[len(rs)-1] != '!' {
		emitterError("tag handle must start and end with '!': " + reprStr(handle))
	}
	for _, ch := range pySlice(rs, 1, len(rs)-1) {
		if !isAlphaNumeric(ch) {
			emitterError("invalid character " + reprChar(ch) + " in the tag handle: " + reprStr(handle))
		}
	}
	return handle
}

func (e *emitter) prepareTagPrefix(prefix string) string {
	rs := pyRunes(prefix)
	if len(rs) == 0 {
		emitterError("tag prefix must not be empty")
	}
	var chunks []rune
	start, end := 0, 0
	if rs[0] == '!' {
		end = 1
	}
	for end < len(rs) {
		ch := rs[end]
		if isAlphaNumericURI(ch) || ch == '!' {
			end++
			continue
		}
		if start < end {
			chunks = append(chunks, rs[start:end]...)
		}
		end++
		start = end
		chunks = append(chunks, percentEscape(ch)...)
	}
	if start < end {
		chunks = append(chunks, rs[start:end]...)
	}
	return pyString(chunks)
}

// isAlphaNumericURI is the character set a tag prefix or suffix keeps as it is,
// apart from '!', which the two spell differently.
func isAlphaNumericURI(ch rune) bool {
	return ch >= '0' && ch <= '9' || ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z' ||
		containsRune("-;/?:@&=+$,_.~*'()[]", ch)
}

func percentEscape(ch rune) []rune {
	encoded, err := pyEncode([]rune{ch}, "utf-8")
	if err != nil {
		raise(err)
	}
	var out []rune
	for _, b := range encoded {
		out = append(out, pyRunes(fmt.Sprintf("%%%02X", b))...)
	}
	return out
}

func (e *emitter) prepareTag(tag string) string {
	if tag == "" {
		emitterError("tag must not be empty")
	}
	if tag == "!" {
		return tag
	}
	handle := ""
	suffix := tag
	prefixes := make([]string, 0, len(e.tagPrefixes))
	for prefix := range e.tagPrefixes {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)
	for _, prefix := range prefixes {
		if strings.HasPrefix(tag, prefix) && (prefix == "!" || len(prefix) < len(tag)) {
			handle = e.tagPrefixes[prefix]
			suffix = tag[len(prefix):]
		}
	}
	rs := pyRunes(suffix)
	var chunks []rune
	start, end := 0, 0
	for end < len(rs) {
		ch := rs[end]
		if isAlphaNumericURI(ch) || (ch == '!' && handle != "!") {
			end++
			continue
		}
		if start < end {
			chunks = append(chunks, rs[start:end]...)
		}
		end++
		start = end
		chunks = append(chunks, percentEscape(ch)...)
	}
	if start < end {
		chunks = append(chunks, rs[start:end]...)
	}
	suffixText := pyString(chunks)
	if handle != "" {
		return handle + suffixText
	}
	return "!<" + suffixText + ">"
}

func (e *emitter) prepareAnchor(anchor string) string {
	rs := pyRunes(anchor)
	if len(rs) == 0 {
		emitterError("anchor must not be empty")
	}
	for _, ch := range rs {
		if !isAlphaNumeric(ch) {
			emitterError("invalid character " + reprChar(ch) + " in the anchor: " + reprStr(anchor))
		}
	}
	return anchor
}

func (e *emitter) analyzeScalar(scalar []rune) *scalarAnalysis {
	if len(scalar) == 0 {
		return &scalarAnalysis{scalar: scalar, empty: true, allowBlockPlain: true,
			allowSingleQuoted: true, allowDoubleQuoted: true}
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

	text := pyString(scalar)
	if strings.HasPrefix(text, "---") || strings.HasPrefix(text, "...") {
		blockIndicators = true
		flowIndicators = true
	}

	precededByWhitespace := true
	followedByWhitespace := len(scalar) == 1 || isSpaceTabBreakZ(scalar[1])
	previousSpace := false
	previousBreak := false

	index := 0
	for index < len(scalar) {
		ch := scalar[index]

		if index == 0 {
			if containsRune("#,[]{}&*!|>'\"%@`", ch) {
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
			if containsRune(",?[]{}", ch) {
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

		if isLineBreak(ch) {
			lineBreaks = true
		}
		if !(ch == '\n' || (ch >= 0x20 && ch <= 0x7E)) {
			if (ch == 0x85 || (ch >= 0xA0 && ch <= 0xD7FF) ||
				(ch >= 0xE000 && ch <= 0xFFFD) ||
				(ch >= 0x10000 && ch < 0x10FFFF)) && ch != 0xFEFF {
				if !e.allowUnicode {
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
			if index == len(scalar)-1 {
				trailingSpace = true
			}
			if previousBreak {
				breakSpace = true
			}
			previousSpace = true
			previousBreak = false
		case isLineBreak(ch):
			if index == 0 {
				leadingBreak = true
			}
			if index == len(scalar)-1 {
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

		index++
		precededByWhitespace = isSpaceTabBreakZ(ch)
		followedByWhitespace = index+1 >= len(scalar) || isSpaceTabBreakZ(scalar[index+1])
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

	return &scalarAnalysis{
		scalar: scalar, empty: false, multiline: lineBreaks,
		allowFlowPlain: allowFlowPlain, allowBlockPlain: allowBlockPlain,
		allowSingleQuoted: allowSingleQuoted, allowDoubleQuoted: allowDoubleQuoted,
		allowBlock: allowBlock,
	}
}

// Writers.

// write is the stream.write(data) of every writer, with the encoding the
// stream start asked for.
func (e *emitter) write(data []rune) {
	if e.encoding != "" {
		encoded, err := pyEncode(data, e.encoding)
		if err != nil {
			raise(err)
		}
		e.stream.writeBytes(encoded)
		return
	}
	e.stream.writeText(data)
}

func (e *emitter) writeStreamStart() {
	if e.encoding != "" && strings.HasPrefix(e.encoding, "utf-16") {
		encoded, err := pyEncode([]rune{0xFEFF}, e.encoding)
		if err != nil {
			raise(err)
		}
		e.stream.writeBytes(encoded)
	}
}

// writeStreamEnd is write_stream_end, which flushes the stream; an in-memory
// stream has nothing to flush.
func (e *emitter) writeStreamEnd() {}

func (e *emitter) writeIndicator(indicator string, needWhitespace, whitespace, indention bool) {
	data := indicator
	if !e.whitespace && needWhitespace {
		data = " " + indicator
	}
	e.whitespace = whitespace
	e.indention = e.indention && indention
	e.column += pyLen(data)
	e.openEnded = false
	e.write(pyRunes(data))
}

func (e *emitter) writeIndent() {
	indent := 0
	if e.indent != nil {
		indent = *e.indent
	}
	if !e.indention || e.column > indent || (e.column == indent && !e.whitespace) {
		e.writeLineBreak(nil)
	}
	if e.column < indent {
		e.whitespace = true
		data := spaces(indent - e.column)
		e.column = indent
		e.write(pyRunes(data))
	}
}

func (e *emitter) writeLineBreak(data []rune) {
	if data == nil {
		data = e.bestLineBreak
	}
	e.whitespace = true
	e.indention = true
	e.line++
	e.column = 0
	e.write(data)
}

func (e *emitter) writeVersionDirective(versionText string) {
	e.write(pyRunes("%YAML " + versionText))
	e.writeLineBreak(nil)
}

func (e *emitter) writeTagDirective(handleText, prefixText string) {
	e.write(pyRunes("%TAG " + handleText + " " + prefixText))
	e.writeLineBreak(nil)
}

// Scalar streams.

func (e *emitter) writeSingleQuoted(text []rune, split bool) {
	e.writeIndicator("'", true, false, false)
	spaces := false
	breaks := false
	start, end := 0, 0
	for end <= len(text) {
		var ch rune
		hasCh := false
		if end < len(text) {
			ch = text[end]
			hasCh = true
		}
		switch {
		case spaces:
			if !hasCh || ch != ' ' {
				if start+1 == end && e.column > e.bestWidth && split &&
					start != 0 && end != len(text) {
					e.writeIndent()
				} else {
					data := pySlice(text, start, end)
					e.column += len(data)
					e.write(data)
				}
				start = end
			}
		case breaks:
			if !hasCh || !isLineBreak(ch) {
				if text[start] == '\n' {
					e.writeLineBreak(nil)
				}
				for _, br := range pySlice(text, start, end) {
					if br == '\n' {
						e.writeLineBreak(nil)
					} else {
						e.writeLineBreak([]rune{br})
					}
				}
				e.writeIndent()
				start = end
			}
		default:
			if !hasCh || ch == ' ' || isLineBreak(ch) || ch == '\'' {
				if start < end {
					data := pySlice(text, start, end)
					e.column += len(data)
					e.write(data)
					start = end
				}
			}
		}
		if hasCh && ch == '\'' {
			e.column += 2
			e.write([]rune{'\'', '\''})
			start = end + 1
		}
		if hasCh {
			spaces = ch == ' '
			breaks = isLineBreak(ch)
		}
		end++
	}
	e.writeIndicator("'", false, false, false)
}

// emitterEscapes is Emitter.ESCAPE_REPLACEMENTS.
var emitterEscapes = map[rune]rune{
	0: '0', 0x07: 'a', 0x08: 'b', 0x09: 't', 0x0A: 'n', 0x0B: 'v', 0x0C: 'f',
	0x0D: 'r', 0x1B: 'e', '"': '"', '\\': '\\', 0x85: 'N', 0xA0: '_',
	0x2028: 'L', 0x2029: 'P',
}

func (e *emitter) writeDoubleQuoted(text []rune, split bool) {
	e.writeIndicator("\"", true, false, false)
	start, end := 0, 0
	for end <= len(text) {
		var ch rune
		hasCh := false
		if end < len(text) {
			ch = text[end]
			hasCh = true
		}
		if !hasCh || containsRune("\"\\\x85\u2028\u2029\uFEFF", ch) ||
			!((ch >= 0x20 && ch <= 0x7E) ||
				(e.allowUnicode && ((ch >= 0xA0 && ch <= 0xD7FF) || (ch >= 0xE000 && ch <= 0xFFFD)))) {
			if start < end {
				data := pySlice(text, start, end)
				e.column += len(data)
				e.write(data)
				start = end
			}
			if hasCh {
				var data []rune
				if replacement, ok := emitterEscapes[ch]; ok {
					data = []rune{'\\', replacement}
				} else if ch <= 0xFF {
					data = pyRunes(fmt.Sprintf("\\x%02X", ch))
				} else if ch <= 0xFFFF {
					data = pyRunes(fmt.Sprintf("\\u%04X", ch))
				} else {
					data = pyRunes(fmt.Sprintf("\\U%08X", ch))
				}
				e.column += len(data)
				e.write(data)
				start = end + 1
			}
		}
		if 0 < end && end < len(text)-1 && (ch == ' ' || start >= end) &&
			e.column+(end-start) > e.bestWidth && split {
			data := append(append([]rune{}, pySlice(text, start, end)...), '\\')
			if start < end {
				start = end
			}
			e.column += len(data)
			e.write(data)
			e.writeIndent()
			e.whitespace = false
			e.indention = false
			if text[start] == ' ' {
				e.column += 1
				e.write([]rune{'\\'})
			}
		}
		end++
	}
	e.writeIndicator("\"", false, false, false)
}

func (e *emitter) determineBlockHints(text []rune) string {
	hints := ""
	if len(text) > 0 {
		if text[0] == ' ' || isLineBreak(text[0]) {
			hints += strconv.Itoa(e.bestIndent)
		}
		if !isLineBreak(text[len(text)-1]) {
			hints += "-"
		} else if len(text) == 1 || isLineBreak(text[len(text)-2]) {
			hints += "+"
		}
	}
	return hints
}

func (e *emitter) writeFolded(text []rune) {
	hints := e.determineBlockHints(text)
	e.writeIndicator(">"+hints, true, false, false)
	if strings.HasSuffix(hints, "+") {
		e.openEnded = true
	}
	e.writeLineBreak(nil)
	leadingSpace := true
	spaces := false
	breaks := true
	start, end := 0, 0
	for end <= len(text) {
		var ch rune
		hasCh := false
		if end < len(text) {
			ch = text[end]
			hasCh = true
		}
		switch {
		case breaks:
			if !hasCh || !isLineBreak(ch) {
				if !leadingSpace && hasCh && ch != ' ' && text[start] == '\n' {
					e.writeLineBreak(nil)
				}
				leadingSpace = hasCh && ch == ' '
				for _, br := range pySlice(text, start, end) {
					if br == '\n' {
						e.writeLineBreak(nil)
					} else {
						e.writeLineBreak([]rune{br})
					}
				}
				if hasCh {
					e.writeIndent()
				}
				start = end
			}
		case spaces:
			if ch != ' ' {
				if start+1 == end && e.column > e.bestWidth {
					e.writeIndent()
				} else {
					data := pySlice(text, start, end)
					e.column += len(data)
					e.write(data)
				}
				start = end
			}
		default:
			if !hasCh || ch == ' ' || isLineBreak(ch) {
				data := pySlice(text, start, end)
				e.column += len(data)
				e.write(data)
				if !hasCh {
					e.writeLineBreak(nil)
				}
				start = end
			}
		}
		if hasCh {
			breaks = isLineBreak(ch)
			spaces = ch == ' '
		}
		end++
	}
}

func (e *emitter) writeLiteral(text []rune) {
	hints := e.determineBlockHints(text)
	e.writeIndicator("|"+hints, true, false, false)
	if strings.HasSuffix(hints, "+") {
		e.openEnded = true
	}
	e.writeLineBreak(nil)
	breaks := true
	start, end := 0, 0
	for end <= len(text) {
		var ch rune
		hasCh := false
		if end < len(text) {
			ch = text[end]
			hasCh = true
		}
		if breaks {
			if !hasCh || !isLineBreak(ch) {
				for _, br := range pySlice(text, start, end) {
					if br == '\n' {
						e.writeLineBreak(nil)
					} else {
						e.writeLineBreak([]rune{br})
					}
				}
				if hasCh {
					e.writeIndent()
				}
				start = end
			}
		} else {
			if !hasCh || isLineBreak(ch) {
				// The original writes this chunk without counting its column.
				e.write(pySlice(text, start, end))
				if !hasCh {
					e.writeLineBreak(nil)
				}
				start = end
			}
		}
		if hasCh {
			breaks = isLineBreak(ch)
		}
		end++
	}
}

func (e *emitter) writePlain(text []rune, split bool) {
	if e.rootContext {
		e.openEnded = true
	}
	if len(text) == 0 {
		return
	}
	if !e.whitespace {
		e.column += 1
		e.write([]rune{' '})
	}
	e.whitespace = false
	e.indention = false
	spaces := false
	breaks := false
	start, end := 0, 0
	for end <= len(text) {
		var ch rune
		hasCh := false
		if end < len(text) {
			ch = text[end]
			hasCh = true
		}
		switch {
		case spaces:
			if ch != ' ' {
				if start+1 == end && e.column > e.bestWidth && split {
					e.writeIndent()
					e.whitespace = false
					e.indention = false
				} else {
					data := pySlice(text, start, end)
					e.column += len(data)
					e.write(data)
				}
				start = end
			}
		case breaks:
			if !isLineBreak(ch) {
				if text[start] == '\n' {
					e.writeLineBreak(nil)
				}
				for _, br := range pySlice(text, start, end) {
					if br == '\n' {
						e.writeLineBreak(nil)
					} else {
						e.writeLineBreak([]rune{br})
					}
				}
				e.writeIndent()
				e.whitespace = false
				e.indention = false
				start = end
			}
		default:
			if !hasCh || ch == ' ' || isLineBreak(ch) {
				data := pySlice(text, start, end)
				e.column += len(data)
				e.write(data)
				start = end
			}
		}
		if hasCh {
			spaces = ch == ' '
			breaks = isLineBreak(ch)
		}
		end++
	}
}

// pySlice is text[start:end], which in Python is empty rather than an error
// when the bounds cross.
func pySlice(text []rune, start, end int) []rune {
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	if start >= end {
		return nil
	}
	return text[start:end]
}
