package yaml

import (
	"math/big"
	"strconv"
	"strings"
)

// scannerState is the part of a loader that turns a stream into tokens.
type scannerState struct {
	done               bool
	flowLevel          int
	tokens             []*Token
	tokensTaken        int
	indent             int
	indents            []int
	allowSimpleKey     bool
	possibleSimpleKeys map[int]*simpleKey
}

type simpleKey struct {
	tokenNumber int
	required    bool
	index       int
	line        int
	column      int
	mark        *Mark
}

// scannerError is a ScannerError.
func scannerError(context *string, contextMark *Mark, problem string, problemMark *Mark) *MarkedError {
	return markedError("ScannerError", context, contextMark, problem, problemMark)
}

func (l *loader) initScanner() {
	l.done = false
	l.flowLevel = 0
	l.tokens = nil
	l.fetchStreamStart()
	l.tokensTaken = 0
	l.indent = -1
	l.indents = nil
	l.allowSimpleKey = true
	l.possibleSimpleKeys = make(map[int]*simpleKey)
}

// checkToken reports whether the next token is one of the given kinds.
func (l *loader) checkToken(choices ...string) bool {
	for l.needMoreTokens() {
		l.fetchMoreTokens()
	}
	if len(l.tokens) > 0 {
		if len(choices) == 0 {
			return true
		}
		for _, c := range choices {
			if l.tokens[0].Kind == c {
				return true
			}
		}
	}
	return false
}

func (l *loader) peekToken() *Token {
	for l.needMoreTokens() {
		l.fetchMoreTokens()
	}
	if len(l.tokens) > 0 {
		return l.tokens[0]
	}
	return nil
}

func (l *loader) getToken() *Token {
	for l.needMoreTokens() {
		l.fetchMoreTokens()
	}
	if len(l.tokens) > 0 {
		l.tokensTaken++
		t := l.tokens[0]
		l.tokens = l.tokens[1:]
		return t
	}
	return nil
}

func (l *loader) needMoreTokens() bool {
	if l.done {
		return false
	}
	if len(l.tokens) == 0 {
		return true
	}
	l.stalePossibleSimpleKeys()
	if l.nextPossibleSimpleKey() == l.tokensTaken {
		return true
	}
	return false
}

func (l *loader) fetchMoreTokens() {
	l.scanToNextToken()
	l.stalePossibleSimpleKeys()
	l.unwindIndent(l.column)
	ch := l.peek(0)
	switch {
	case ch == 0:
		l.fetchStreamEnd()
	case ch == '%' && l.checkDirective():
		l.fetchDirective()
	case ch == '-' && l.checkDocumentStart():
		l.fetchDocumentStart()
	case ch == '.' && l.checkDocumentEnd():
		l.fetchDocumentEnd()
	case ch == '[':
		l.fetchFlowSequenceStart()
	case ch == '{':
		l.fetchFlowMappingStart()
	case ch == ']':
		l.fetchFlowSequenceEnd()
	case ch == '}':
		l.fetchFlowMappingEnd()
	case ch == ',':
		l.fetchFlowEntry()
	case ch == '-' && l.checkBlockEntry():
		l.fetchBlockEntry()
	case ch == '?' && l.checkKey():
		l.fetchKey()
	case ch == ':' && l.checkValue():
		l.fetchValue()
	case ch == '*':
		l.fetchAlias()
	case ch == '&':
		l.fetchAnchor()
	case ch == '!':
		l.fetchTag()
	case ch == '|' && l.flowLevel == 0:
		l.fetchBlockScalar('|')
	case ch == '>' && l.flowLevel == 0:
		l.fetchBlockScalar('>')
	case ch == '\'':
		l.fetchFlowScalar('\'')
	case ch == '"':
		l.fetchFlowScalar('"')
	case l.checkPlain():
		l.fetchPlain()
	default:
		throw(scannerError(strPtr("while scanning for the next token"), nil,
			"found character "+pyReprString([]rune{ch})+" that cannot start any token", l.getMark()))
	}
}

func (l *loader) nextPossibleSimpleKey() int {
	minTokenNumber := -1
	for _, key := range l.possibleSimpleKeys {
		if minTokenNumber == -1 || key.tokenNumber < minTokenNumber {
			minTokenNumber = key.tokenNumber
		}
	}
	return minTokenNumber
}

func (l *loader) stalePossibleSimpleKeys() {
	for level, key := range l.possibleSimpleKeys {
		if key.line != l.line || l.index-key.index > 1024 {
			if key.required {
				throw(scannerError(strPtr("while scanning a simple key"), key.mark,
					"could not find expected ':'", l.getMark()))
			}
			delete(l.possibleSimpleKeys, level)
		}
	}
}

func (l *loader) savePossibleSimpleKey() {
	required := l.flowLevel == 0 && l.indent == l.column
	if l.allowSimpleKey {
		l.removePossibleSimpleKey()
		tokenNumber := l.tokensTaken + len(l.tokens)
		l.possibleSimpleKeys[l.flowLevel] = &simpleKey{
			tokenNumber: tokenNumber, required: required,
			index: l.index, line: l.line, column: l.column, mark: l.getMark(),
		}
	}
}

func (l *loader) removePossibleSimpleKey() {
	if key, ok := l.possibleSimpleKeys[l.flowLevel]; ok {
		if key.required {
			throw(scannerError(strPtr("while scanning a simple key"), key.mark,
				"could not find expected ':'", l.getMark()))
		}
		delete(l.possibleSimpleKeys, l.flowLevel)
	}
}

func (l *loader) unwindIndent(column int) {
	if l.flowLevel != 0 {
		return
	}
	for l.indent > column {
		mark := l.getMark()
		l.indent = l.indents[len(l.indents)-1]
		l.indents = l.indents[:len(l.indents)-1]
		l.tokens = append(l.tokens, newToken(BlockEndToken, mark, mark))
	}
}

func (l *loader) addIndent(column int) bool {
	if l.indent < column {
		l.indents = append(l.indents, l.indent)
		l.indent = column
		return true
	}
	return false
}

func (l *loader) fetchStreamStart() {
	mark := l.getMark()
	t := newToken(StreamStartToken, mark, mark)
	if l.encoding != "" {
		enc := l.encoding
		t.Encoding = &enc
	}
	l.tokens = append(l.tokens, t)
}

func (l *loader) fetchStreamEnd() {
	l.unwindIndent(-1)
	l.removePossibleSimpleKey()
	l.allowSimpleKey = false
	l.possibleSimpleKeys = make(map[int]*simpleKey)
	mark := l.getMark()
	l.tokens = append(l.tokens, newToken(StreamEndToken, mark, mark))
	l.done = true
}

func (l *loader) fetchDirective() {
	l.unwindIndent(-1)
	l.removePossibleSimpleKey()
	l.allowSimpleKey = false
	l.tokens = append(l.tokens, l.scanDirective())
}

func (l *loader) fetchDocumentStart() {
	l.fetchDocumentIndicator(DocumentStartToken)
}

func (l *loader) fetchDocumentEnd() {
	l.fetchDocumentIndicator(DocumentEndToken)
}

func (l *loader) fetchDocumentIndicator(kind string) {
	l.unwindIndent(-1)
	l.removePossibleSimpleKey()
	l.allowSimpleKey = false
	startMark := l.getMark()
	l.forward(3)
	endMark := l.getMark()
	l.tokens = append(l.tokens, newToken(kind, startMark, endMark))
}

func (l *loader) fetchFlowSequenceStart() {
	l.fetchFlowCollectionStart(FlowSequenceStartToken)
}

func (l *loader) fetchFlowMappingStart() {
	l.fetchFlowCollectionStart(FlowMappingStartToken)
}

func (l *loader) fetchFlowCollectionStart(kind string) {
	l.savePossibleSimpleKey()
	l.flowLevel++
	l.allowSimpleKey = true
	startMark := l.getMark()
	l.forward(1)
	endMark := l.getMark()
	l.tokens = append(l.tokens, newToken(kind, startMark, endMark))
}

func (l *loader) fetchFlowSequenceEnd() {
	l.fetchFlowCollectionEnd(FlowSequenceEndToken)
}

func (l *loader) fetchFlowMappingEnd() {
	l.fetchFlowCollectionEnd(FlowMappingEndToken)
}

func (l *loader) fetchFlowCollectionEnd(kind string) {
	l.removePossibleSimpleKey()
	l.flowLevel--
	l.allowSimpleKey = false
	startMark := l.getMark()
	l.forward(1)
	endMark := l.getMark()
	l.tokens = append(l.tokens, newToken(kind, startMark, endMark))
}

func (l *loader) fetchFlowEntry() {
	l.allowSimpleKey = true
	l.removePossibleSimpleKey()
	startMark := l.getMark()
	l.forward(1)
	endMark := l.getMark()
	l.tokens = append(l.tokens, newToken(FlowEntryToken, startMark, endMark))
}

func (l *loader) fetchBlockEntry() {
	if l.flowLevel == 0 {
		if !l.allowSimpleKey {
			throw(scannerError(nil, nil, "sequence entries are not allowed here", l.getMark()))
		}
		if l.addIndent(l.column) {
			mark := l.getMark()
			l.tokens = append(l.tokens, newToken(BlockSequenceStartToken, mark, mark))
		}
	}
	l.allowSimpleKey = true
	l.removePossibleSimpleKey()
	startMark := l.getMark()
	l.forward(1)
	endMark := l.getMark()
	l.tokens = append(l.tokens, newToken(BlockEntryToken, startMark, endMark))
}

func (l *loader) fetchKey() {
	if l.flowLevel == 0 {
		if !l.allowSimpleKey {
			throw(scannerError(nil, nil, "mapping keys are not allowed here", l.getMark()))
		}
		if l.addIndent(l.column) {
			mark := l.getMark()
			l.tokens = append(l.tokens, newToken(BlockMappingStartToken, mark, mark))
		}
	}
	l.allowSimpleKey = l.flowLevel == 0
	l.removePossibleSimpleKey()
	startMark := l.getMark()
	l.forward(1)
	endMark := l.getMark()
	l.tokens = append(l.tokens, newToken(KeyToken, startMark, endMark))
}

func (l *loader) fetchValue() {
	if key, ok := l.possibleSimpleKeys[l.flowLevel]; ok {
		delete(l.possibleSimpleKeys, l.flowLevel)
		l.insertToken(key.tokenNumber-l.tokensTaken, newToken(KeyToken, key.mark, key.mark))
		if l.flowLevel == 0 {
			if l.addIndent(key.column) {
				l.insertToken(key.tokenNumber-l.tokensTaken,
					newToken(BlockMappingStartToken, key.mark, key.mark))
			}
		}
		l.allowSimpleKey = false
	} else {
		if l.flowLevel == 0 {
			if !l.allowSimpleKey {
				throw(scannerError(nil, nil, "mapping values are not allowed here", l.getMark()))
			}
			if l.addIndent(l.column) {
				mark := l.getMark()
				l.tokens = append(l.tokens, newToken(BlockMappingStartToken, mark, mark))
			}
		}
		l.allowSimpleKey = l.flowLevel == 0
		l.removePossibleSimpleKey()
	}
	startMark := l.getMark()
	l.forward(1)
	endMark := l.getMark()
	l.tokens = append(l.tokens, newToken(ValueToken, startMark, endMark))
}

func (l *loader) insertToken(index int, t *Token) {
	l.tokens = append(l.tokens, nil)
	copy(l.tokens[index+1:], l.tokens[index:])
	l.tokens[index] = t
}

func (l *loader) fetchAlias() {
	l.savePossibleSimpleKey()
	l.allowSimpleKey = false
	l.tokens = append(l.tokens, l.scanAnchor(AliasToken))
}

func (l *loader) fetchAnchor() {
	l.savePossibleSimpleKey()
	l.allowSimpleKey = false
	l.tokens = append(l.tokens, l.scanAnchor(AnchorToken))
}

func (l *loader) fetchTag() {
	l.savePossibleSimpleKey()
	l.allowSimpleKey = false
	l.tokens = append(l.tokens, l.scanTag())
}

func (l *loader) fetchBlockScalar(style rune) {
	l.allowSimpleKey = true
	l.removePossibleSimpleKey()
	l.tokens = append(l.tokens, l.scanBlockScalar(style))
}

func (l *loader) fetchFlowScalar(style rune) {
	l.savePossibleSimpleKey()
	l.allowSimpleKey = false
	l.tokens = append(l.tokens, l.scanFlowScalar(style))
}

func (l *loader) fetchPlain() {
	l.savePossibleSimpleKey()
	l.allowSimpleKey = false
	l.tokens = append(l.tokens, l.scanPlain())
}

// Checkers.

func (l *loader) checkDirective() bool { return l.column == 0 }

func (l *loader) checkDocumentStart() bool {
	if l.column == 0 {
		if l.prefixString(3) == "---" && isBlankZ(l.peek(3)) {
			return true
		}
	}
	return false
}

func (l *loader) checkDocumentEnd() bool {
	if l.column == 0 {
		if l.prefixString(3) == "..." && isBlankZ(l.peek(3)) {
			return true
		}
	}
	return false
}

func (l *loader) checkBlockEntry() bool { return isBlankZ(l.peek(1)) }

func (l *loader) checkKey() bool {
	if l.flowLevel != 0 {
		return true
	}
	return isBlankZ(l.peek(1))
}

func (l *loader) checkValue() bool {
	if l.flowLevel != 0 {
		return true
	}
	return isBlankZ(l.peek(1))
}

func (l *loader) checkPlain() bool {
	ch := l.peek(0)
	switch ch {
	case 0, ' ', '\t', '\r', '\n', 0x85, 0x2028, 0x2029,
		'-', '?', ':', ',', '[', ']', '{', '}', '#', '&', '*', '!', '|', '>', '\'', '"', '%', '@', '`':
		// It may still start with '-', '?' or ':' when a non-space follows.
		return !isBlankZ(l.peek(1)) &&
			(ch == '-' || (l.flowLevel == 0 && (ch == '?' || ch == ':')))
	}
	return true
}

// isBlankZ reports whether a code point is a space, a tab, a line break or the
// end of the stream.
func isBlankZ(r rune) bool {
	switch r {
	case 0, ' ', '\t', '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

func (l *loader) isLineBreak(r rune) bool {
	switch r {
	case '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// Scanners.

func (l *loader) scanToNextToken() {
	if l.index == 0 && l.peek(0) == 0xFEFF {
		l.forward(1)
	}
	found := false
	for !found {
		for l.peek(0) == ' ' {
			l.forward(1)
		}
		if l.peek(0) == '#' {
			for !l.isLineBreak(l.peek(0)) && l.peek(0) != 0 {
				l.forward(1)
			}
		}
		if l.scanLineBreak() != "" {
			if l.flowLevel == 0 {
				l.allowSimpleKey = true
			}
		} else {
			found = true
		}
	}
}

func (l *loader) scanDirective() *Token {
	startMark := l.getMark()
	l.forward(1)
	name := l.scanDirectiveName(startMark)
	var value any
	var endMark *Mark
	if name == "YAML" {
		value = l.scanYAMLDirectiveValue(startMark)
		endMark = l.getMark()
	} else if name == "TAG" {
		value = l.scanTagDirectiveValue(startMark)
		endMark = l.getMark()
	} else {
		endMark = l.getMark()
		for !l.isLineBreak(l.peek(0)) && l.peek(0) != 0 {
			l.forward(1)
		}
	}
	l.scanDirectiveIgnoredLine(startMark)
	return &Token{Kind: DirectiveToken, ID: tokenIDs[DirectiveToken], Name: name,
		Value: value, StartMark: startMark, EndMark: endMark}
}

func (l *loader) scanDirectiveName(startMark *Mark) string {
	length := 0
	ch := l.peek(length)
	for isAlphaNumeric(ch) || ch == '-' || ch == '_' {
		length++
		ch = l.peek(length)
	}
	if length == 0 {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected alphabetic or numeric character, but found "+pyReprString([]rune{ch}),
			l.getMark()))
	}
	value := l.prefixString(length)
	l.forward(length)
	ch = l.peek(0)
	if ch != 0 && ch != ' ' && ch != '\r' && !l.isLineBreak(ch) {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected alphabetic or numeric character, but found "+pyReprString([]rune{ch}),
			l.getMark()))
	}
	return value
}

func isAlphaNumeric(ch rune) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

func (l *loader) scanYAMLDirectiveValue(startMark *Mark) *Tuple {
	for l.peek(0) == ' ' {
		l.forward(1)
	}
	major := l.scanYAMLDirectiveNumber(startMark)
	if l.peek(0) != '.' {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected a digit or '.', but found "+pyReprString([]rune{l.peek(0)}), l.getMark()))
	}
	l.forward(1)
	minor := l.scanYAMLDirectiveNumber(startMark)
	ch := l.peek(0)
	if ch != 0 && ch != ' ' && ch != '\r' && !l.isLineBreak(ch) {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected a digit or ' ', but found "+pyReprString([]rune{ch}), l.getMark()))
	}
	return &Tuple{Items: []any{major, minor}}
}

func (l *loader) scanYAMLDirectiveNumber(startMark *Mark) *big.Int {
	ch := l.peek(0)
	if ch < '0' || ch > '9' {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected a digit, but found "+pyReprString([]rune{ch}), l.getMark()))
	}
	length := 0
	for l.peek(length) >= '0' && l.peek(length) <= '9' {
		length++
	}
	value := new(big.Int)
	value.SetString(l.prefixString(length), 10)
	l.forward(length)
	return value
}

func (l *loader) scanTagDirectiveValue(startMark *Mark) *Tuple {
	for l.peek(0) == ' ' {
		l.forward(1)
	}
	handle := l.scanTagDirectiveHandle(startMark)
	for l.peek(0) == ' ' {
		l.forward(1)
	}
	prefix := l.scanTagDirectivePrefix(startMark)
	return &Tuple{Items: []any{handle, prefix}}
}

func (l *loader) scanTagDirectiveHandle(startMark *Mark) string {
	value := l.scanTagHandle("directive", startMark)
	ch := l.peek(0)
	if ch != ' ' {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected ' ', but found "+pyReprString([]rune{ch}), l.getMark()))
	}
	return value
}

func (l *loader) scanTagDirectivePrefix(startMark *Mark) string {
	value := l.scanTagURI("directive", startMark)
	ch := l.peek(0)
	if ch != 0 && ch != ' ' && ch != '\r' && !l.isLineBreak(ch) {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected ' ', but found "+pyReprString([]rune{ch}), l.getMark()))
	}
	return value
}

func (l *loader) scanDirectiveIgnoredLine(startMark *Mark) {
	for l.peek(0) == ' ' {
		l.forward(1)
	}
	if l.peek(0) == '#' {
		for !l.isLineBreak(l.peek(0)) && l.peek(0) != 0 {
			l.forward(1)
		}
	}
	ch := l.peek(0)
	if ch != 0 && ch != '\r' && !l.isLineBreak(ch) {
		throw(scannerError(strPtr("while scanning a directive"), startMark,
			"expected a comment or a line break, but found "+pyReprString([]rune{ch}),
			l.getMark()))
	}
	l.scanLineBreak()
}

func (l *loader) scanAnchor(kind string) *Token {
	startMark := l.getMark()
	indicator := l.peek(0)
	name := "anchor"
	if indicator == '*' {
		name = "alias"
	}
	l.forward(1)
	length := 0
	ch := l.peek(length)
	for isAlphaNumeric(ch) || ch == '-' || ch == '_' {
		length++
		ch = l.peek(length)
	}
	if length == 0 {
		throw(scannerError(strPtr("while scanning an "+name), startMark,
			"expected alphabetic or numeric character, but found "+pyReprString([]rune{ch}),
			l.getMark()))
	}
	value := l.prefixString(length)
	l.forward(length)
	ch = l.peek(0)
	switch ch {
	case 0, ' ', '\t', '\r', 0x85, 0x2028, 0x2029, '?', ':', ',', ']', '}', '%', '@', '`':
	default:
		if ch != '\n' {
			throw(scannerError(strPtr("while scanning an "+name), startMark,
				"expected alphabetic or numeric character, but found "+pyReprString([]rune{ch}),
				l.getMark()))
		}
	}
	endMark := l.getMark()
	return &Token{Kind: kind, ID: tokenIDs[kind], Value: value,
		StartMark: startMark, EndMark: endMark}
}

func (l *loader) scanTag() *Token {
	startMark := l.getMark()
	ch := l.peek(1)
	var handle string
	var suffix string
	if ch == '<' {
		l.forward(2)
		suffix = l.scanTagURI("tag", startMark)
		if l.peek(0) != '>' {
			throw(scannerError(strPtr("while parsing a tag"), startMark,
				"expected '>', but found "+pyReprString([]rune{l.peek(0)}), l.getMark()))
		}
		l.forward(1)
	} else if isBlankZ(ch) || ch == '\n' {
		// A lone '!' with nothing following it.
		suffix = "!"
		l.forward(1)
	} else {
		length := 1
		useHandle := false
		for !isBlankZ(ch) && ch != '\n' {
			if ch == '!' {
				useHandle = true
				break
			}
			length++
			ch = l.peek(length)
		}
		if useHandle {
			handle = l.scanTagHandle("tag", startMark)
		} else {
			handle = "!"
			l.forward(1)
		}
		suffix = l.scanTagURI("tag", startMark)
	}
	ch = l.peek(0)
	if ch != 0 && ch != ' ' && ch != '\r' && !l.isLineBreak(ch) {
		throw(scannerError(strPtr("while scanning a tag"), startMark,
			"expected ' ', but found "+pyReprString([]rune{ch}), l.getMark()))
	}
	endMark := l.getMark()
	return &Token{Kind: TagToken, ID: tokenIDs[TagToken],
		Value:     &Tuple{Items: []any{nilToNone(handle), suffix}},
		StartMark: startMark, EndMark: endMark}
}

// nilToNone keeps a nil handle as nil, which a *Tuple shows as None.
func nilToNone(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (l *loader) scanBlockScalar(style rune) *Token {
	folded := style == '>'
	var chunks []string
	startMark := l.getMark()
	l.forward(1)
	chomping, increment := l.scanBlockScalarIndicators(startMark)
	l.scanBlockScalarIgnoredLine(startMark)
	minIndent := l.indent + 1
	if minIndent < 1 {
		minIndent = 1
	}
	var breaks []string
	var maxIndent int
	var endMark *Mark
	var indent int
	if increment == 0 {
		breaks, maxIndent, endMark = l.scanBlockScalarIndentation()
		indent = maxInt(minIndent, maxIndent)
	} else {
		indent = minIndent + increment - 1
		breaks, endMark = l.scanBlockScalarBreaks(indent)
	}
	lineBreak := ""
	for l.column == indent && l.peek(0) != 0 {
		chunks = append(chunks, breaks...)
		leadingNonSpace := l.peek(0) != ' ' && l.peek(0) != '\t'
		length := 0
		for !l.isLineBreak(l.peek(length)) && l.peek(length) != 0 {
			length++
		}
		chunks = append(chunks, l.prefixString(length))
		l.forward(length)
		lineBreak = l.scanLineBreak()
		breaks, endMark = l.scanBlockScalarBreaks(indent)
		if l.column == indent && l.peek(0) != 0 {
			if folded && lineBreak == "\n" && leadingNonSpace && l.peek(0) != ' ' && l.peek(0) != '\t' {
				if len(breaks) == 0 {
					chunks = append(chunks, " ")
				}
			} else {
				chunks = append(chunks, lineBreak)
			}
		} else {
			break
		}
	}
	// Chomp the tail: chomping is -1 for strip, 0 for clip and 1 for keep.
	if chomping != -1 {
		chunks = append(chunks, lineBreak)
	}
	if chomping == 1 {
		chunks = append(chunks, breaks...)
	}
	return &Token{Kind: ScalarToken, ID: tokenIDs[ScalarToken],
		Value: stringsJoin(chunks), Plain: false, Style: string(style),
		StartMark: startMark, EndMark: endMark}
}

func stringsJoin(parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

// scanBlockScalarIndicators returns the chomping (-1, 0 or 1) and the
// indentation increment of a block scalar.
func (l *loader) scanBlockScalarIndicators(startMark *Mark) (chomping int, increment int) {
	ch := l.peek(0)
	if ch == '+' || ch == '-' {
		if ch == '+' {
			chomping = 1
		} else {
			chomping = -1
		}
		l.forward(1)
		ch = l.peek(0)
		if ch >= '0' && ch <= '9' {
			increment = int(ch - '0')
			if increment == 0 {
				throw(scannerError(strPtr("while scanning a block scalar"), startMark,
					"expected indentation indicator in the range 1-9, but found 0", l.getMark()))
			}
			l.forward(1)
		}
	} else if ch >= '0' && ch <= '9' {
		increment = int(ch - '0')
		if increment == 0 {
			throw(scannerError(strPtr("while scanning a block scalar"), startMark,
				"expected indentation indicator in the range 1-9, but found 0", l.getMark()))
		}
		l.forward(1)
		ch = l.peek(0)
		if ch == '+' || ch == '-' {
			if ch == '+' {
				chomping = 1
			} else {
				chomping = -1
			}
			l.forward(1)
		}
	}
	ch = l.peek(0)
	if ch != 0 && ch != ' ' && ch != '\r' && !l.isLineBreak(ch) {
		throw(scannerError(strPtr("while scanning a block scalar"), startMark,
			"expected chomping or indentation indicators, but found "+pyReprString([]rune{ch}),
			l.getMark()))
	}
	return chomping, increment
}

func (l *loader) scanBlockScalarIgnoredLine(startMark *Mark) {
	for l.peek(0) == ' ' {
		l.forward(1)
	}
	if l.peek(0) == '#' {
		for !l.isLineBreak(l.peek(0)) && l.peek(0) != 0 {
			l.forward(1)
		}
	}
	ch := l.peek(0)
	if ch != 0 && ch != '\r' && !l.isLineBreak(ch) {
		throw(scannerError(strPtr("while scanning a block scalar"), startMark,
			"expected a comment or a line break, but found "+pyReprString([]rune{ch}),
			l.getMark()))
	}
	l.scanLineBreak()
}

func (l *loader) scanBlockScalarIndentation() ([]string, int, *Mark) {
	var chunks []string
	maxIndent := 0
	endMark := l.getMark()
	for {
		for l.peek(0) == ' ' {
			l.forward(1)
			if l.column > maxIndent {
				maxIndent = l.column
			}
		}
		ch := l.peek(0)
		if ch == '\r' || (l.isLineBreak(ch) && ch != 0) {
			chunks = append(chunks, l.scanLineBreak())
			endMark = l.getMark()
			continue
		}
		break
	}
	return chunks, maxIndent, endMark
}

func (l *loader) scanBlockScalarBreaks(indent int) ([]string, *Mark) {
	var chunks []string
	endMark := l.getMark()
	for l.column < indent && l.peek(0) == ' ' {
		l.forward(1)
	}
	for {
		ch := l.peek(0)
		if ch == '\r' || (l.isLineBreak(ch) && ch != 0) {
			chunks = append(chunks, l.scanLineBreak())
			endMark = l.getMark()
			for l.column < indent && l.peek(0) == ' ' {
				l.forward(1)
			}
			continue
		}
		break
	}
	return chunks, endMark
}

func (l *loader) scanFlowScalar(style rune) *Token {
	double := style == '"'
	var chunks []string
	startMark := l.getMark()
	quote := l.peek(0)
	l.forward(1)
	chunks = append(chunks, l.scanFlowScalarNonSpaces(double, startMark)...)
	for l.peek(0) != quote {
		chunks = append(chunks, l.scanFlowScalarSpaces(double, startMark)...)
		chunks = append(chunks, l.scanFlowScalarNonSpaces(double, startMark)...)
	}
	l.forward(1)
	endMark := l.getMark()
	return &Token{Kind: ScalarToken, ID: tokenIDs[ScalarToken],
		Value: stringsJoin(chunks), Plain: false, Style: string(style),
		StartMark: startMark, EndMark: endMark}
}

var escapeReplacements = map[rune]rune{
	'0':  0,
	'a':  0x07,
	'b':  0x08,
	't':  0x09,
	'\t': 0x09,
	'n':  0x0A,
	'v':  0x0B,
	'f':  0x0C,
	'r':  0x0D,
	'e':  0x1B,
	' ':  0x20,
	'"':  '"',
	'\\': '\\',
	'/':  '/',
	'N':  0x85,
	'_':  0xA0,
	'L':  0x2028,
	'P':  0x2029,
}

var escapeCodes = map[rune]int{
	'x': 2,
	'u': 4,
	'U': 8,
}

func isHexDigit(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'A' && r <= 'F') || (r >= 'a' && r <= 'f')
}

func (l *loader) scanFlowScalarNonSpaces(double bool, startMark *Mark) []string {
	var chunks []string
	for {
		length := 0
		for {
			ch := l.peek(length)
			if ch == '\'' || ch == '"' || ch == '\\' || ch == 0 ||
				ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' ||
				ch == 0x85 || ch == 0x2028 || ch == 0x2029 {
				break
			}
			length++
		}
		if length > 0 {
			chunks = append(chunks, l.prefixString(length))
			l.forward(length)
		}
		ch := l.peek(0)
		if !double && ch == '\'' && l.peek(1) == '\'' {
			chunks = append(chunks, "'")
			l.forward(2)
		} else if (double && ch == '\'') || (!double && (ch == '"' || ch == '\\')) {
			chunks = append(chunks, encodePyRunes([]rune{ch}))
			l.forward(1)
		} else if double && ch == '\\' {
			l.forward(1)
			ch = l.peek(0)
			if repl, ok := escapeReplacements[ch]; ok {
				chunks = append(chunks, encodePyRunes([]rune{repl}))
				l.forward(1)
			} else if length, ok := escapeCodes[ch]; ok {
				l.forward(1)
				for k := 0; k < length; k++ {
					if !isHexDigit(l.peek(k)) {
						throw(scannerError(strPtr("while scanning a double-quoted scalar"), startMark,
							"expected escape sequence of "+strconv.Itoa(length)+
								" hexadecimal numbers, but found "+pyReprString([]rune{l.peek(k)}),
							l.getMark()))
					}
				}
				code, _ := strconv.ParseInt(l.prefixString(length), 16, 32)
				chunks = append(chunks, encodePyRunes([]rune{rune(code)}))
				l.forward(length)
			} else if ch == '\r' || ch == '\n' || ch == 0x85 || ch == 0x2028 || ch == 0x2029 {
				l.scanLineBreak()
				chunks = append(chunks, l.scanFlowScalarBreaks(double, startMark)...)
			} else {
				throw(scannerError(strPtr("while scanning a double-quoted scalar"), startMark,
					"found unknown escape character "+pyReprString([]rune{ch}), l.getMark()))
			}
		} else {
			return chunks
		}
	}
}

func (l *loader) scanFlowScalarSpaces(double bool, startMark *Mark) []string {
	var chunks []string
	length := 0
	for {
		ch := l.peek(length)
		if ch != ' ' && ch != '\t' {
			break
		}
		length++
	}
	whitespaces := l.prefixString(length)
	l.forward(length)
	ch := l.peek(0)
	if ch == 0 {
		throw(scannerError(strPtr("while scanning a quoted scalar"), startMark,
			"found unexpected end of stream", l.getMark()))
	}
	if ch == '\r' || ch == '\n' || ch == 0x85 || ch == 0x2028 || ch == 0x2029 {
		lineBreak := l.scanLineBreak()
		breaks := l.scanFlowScalarBreaks(double, startMark)
		if lineBreak != "\n" {
			chunks = append(chunks, lineBreak)
		} else if len(breaks) == 0 {
			chunks = append(chunks, " ")
		}
		chunks = append(chunks, breaks...)
	} else {
		chunks = append(chunks, whitespaces)
	}
	return chunks
}

func (l *loader) scanFlowScalarBreaks(double bool, startMark *Mark) []string {
	var chunks []string
	for {
		prefix := l.prefixString(3)
		if (prefix == "---" || prefix == "...") && isBlankZ(l.peek(3)) {
			throw(scannerError(strPtr("while scanning a quoted scalar"), startMark,
				"found unexpected document separator", l.getMark()))
		}
		for l.peek(0) == ' ' || l.peek(0) == '\t' {
			l.forward(1)
		}
		ch := l.peek(0)
		if ch == '\r' || ch == '\n' || ch == 0x85 || ch == 0x2028 || ch == 0x2029 {
			chunks = append(chunks, l.scanLineBreak())
		} else {
			return chunks
		}
	}
}

func (l *loader) scanPlain() *Token {
	var chunks []string
	startMark := l.getMark()
	endMark := startMark
	indent := l.indent + 1
	var spaces []string
	for {
		length := 0
		if l.peek(0) == '#' {
			break
		}
		for {
			ch := l.peek(length)
			if ch == 0 || ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' ||
				ch == 0x85 || ch == 0x2028 || ch == 0x2029 {
				break
			}
			if ch == ':' {
				next := l.peek(length + 1)
				stop := false
				if l.flowLevel != 0 {
					stop = next == 0 || next == ' ' || next == '\t' || next == '\r' || next == '\n' ||
						next == 0x85 || next == 0x2028 || next == 0x2029 ||
						next == ',' || next == '[' || next == ']' || next == '{' || next == '}'
				} else {
					stop = next == 0 || next == ' ' || next == '\t' || next == '\r' || next == '\n' ||
						next == 0x85 || next == 0x2028 || next == 0x2029
				}
				if stop {
					break
				}
			}
			if l.flowLevel != 0 && (ch == ',' || ch == '?' || ch == '[' || ch == ']' || ch == '{' || ch == '}') {
				break
			}
			length++
		}
		if length == 0 {
			break
		}
		l.allowSimpleKey = false
		chunks = append(chunks, spaces...)
		chunks = append(chunks, l.prefixString(length))
		l.forward(length)
		endMark = l.getMark()
		spaces = l.scanPlainSpaces(indent, startMark)
		if len(spaces) == 0 || l.peek(0) == '#' || (l.flowLevel == 0 && l.column < indent) {
			break
		}
	}
	return &Token{Kind: ScalarToken, ID: tokenIDs[ScalarToken],
		Value: stringsJoin(chunks), Plain: true, StartMark: startMark, EndMark: endMark}
}

// scanPlainSpaces returns the whitespace chunks between the lines of a plain
// scalar, empty when the scalar cannot continue after them.
func (l *loader) scanPlainSpaces(indent int, startMark *Mark) []string {
	var chunks []string
	length := 0
	for l.peek(length) == ' ' {
		length++
	}
	whitespaces := l.prefixString(length)
	l.forward(length)
	ch := l.peek(0)
	if ch == '\r' || ch == '\n' || ch == 0x85 || ch == 0x2028 || ch == 0x2029 {
		lineBreak := l.scanLineBreak()
		l.allowSimpleKey = true
		prefix := l.prefixString(3)
		if (prefix == "---" || prefix == "...") && isBlankZ(l.peek(3)) {
			return nil
		}
		var breaks []string
		for {
			ch := l.peek(0)
			if ch == ' ' {
				l.forward(1)
				continue
			}
			if ch == '\r' || ch == '\n' || ch == 0x85 || ch == 0x2028 || ch == 0x2029 {
				breaks = append(breaks, l.scanLineBreak())
				prefix := l.prefixString(3)
				if (prefix == "---" || prefix == "...") && isBlankZ(l.peek(3)) {
					return nil
				}
				continue
			}
			break
		}
		if lineBreak != "\n" {
			chunks = append(chunks, lineBreak)
		} else if len(breaks) == 0 {
			chunks = append(chunks, " ")
		}
		chunks = append(chunks, breaks...)
	} else if whitespaces != "" {
		chunks = append(chunks, whitespaces)
	}
	return chunks
}

func (l *loader) scanTagHandle(name string, startMark *Mark) string {
	ch := l.peek(0)
	if ch != '!' {
		throw(scannerError(strPtr("while scanning a "+name), startMark,
			"expected '!', but found "+pyReprString([]rune{ch}), l.getMark()))
	}
	length := 1
	ch = l.peek(length)
	if ch != ' ' {
		for isAlphaNumeric(ch) || ch == '-' || ch == '_' {
			length++
			ch = l.peek(length)
		}
		if ch != '!' {
			l.forward(length)
			throw(scannerError(strPtr("while scanning a "+name), startMark,
				"expected '!', but found "+pyReprString([]rune{ch}), l.getMark()))
		}
		length++
	}
	value := l.prefixString(length)
	l.forward(length)
	return value
}

func isTagURIChar(ch rune) bool {
	if isAlphaNumeric(ch) {
		return true
	}
	switch ch {
	case '-', ';', '/', '?', ':', '@', '&', '=', '+', '$', ',', '_', '.', '!', '~', '*', '\'', '(', ')', '[', ']', '%':
		return true
	}
	return false
}

func (l *loader) scanTagURI(name string, startMark *Mark) string {
	var chunks []string
	length := 0
	ch := l.peek(length)
	for isTagURIChar(ch) {
		if ch == '%' {
			if length > 0 {
				chunks = append(chunks, l.prefixString(length))
				l.forward(length)
			}
			length = 0
			chunks = append(chunks, l.scanURIEscapes(name, startMark))
		} else {
			length++
		}
		ch = l.peek(length)
	}
	if length > 0 {
		chunks = append(chunks, l.prefixString(length))
		l.forward(length)
	}
	if len(chunks) == 0 {
		throw(scannerError(strPtr("while parsing a "+name), startMark,
			"expected URI, but found "+pyReprString([]rune{ch}), l.getMark()))
	}
	return stringsJoin(chunks)
}

func (l *loader) scanURIEscapes(name string, startMark *Mark) string {
	var codes []byte
	mark := l.getMark()
	for l.peek(0) == '%' {
		l.forward(1)
		for k := 0; k < 2; k++ {
			if !isHexDigit(l.peek(k)) {
				throw(scannerError(strPtr("while scanning a "+name), startMark,
					"expected URI escape sequence of 2 hexadecimal numbers, but found "+
						pyReprString([]rune{l.peek(k)}), l.getMark()))
			}
		}
		v, _ := strconv.ParseInt(l.prefixString(2), 16, 32)
		codes = append(codes, byte(v))
		l.forward(2)
	}
	text, _, derr := decodeUTF8(codes, true)
	if derr != nil {
		throw(scannerError(strPtr("while scanning a "+name), startMark, derr.message(), mark))
	}
	return text
}

// scanLineBreak reads one line break and normalises it to '\n', keeping
// U+2028 and U+2029 as themselves.
func (l *loader) scanLineBreak() string {
	ch := l.peek(0)
	switch ch {
	case '\r', '\n', 0x85:
		if l.prefixString(2) == "\r\n" {
			l.forward(2)
		} else {
			l.forward(1)
		}
		return "\n"
	case 0x2028, 0x2029:
		l.forward(1)
		return encodePyRunes([]rune{ch})
	}
	return ""
}
