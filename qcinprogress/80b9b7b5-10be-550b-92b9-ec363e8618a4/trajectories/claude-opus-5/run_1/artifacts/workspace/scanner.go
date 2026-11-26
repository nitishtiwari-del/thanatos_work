package yaml

import (
	"fmt"
	"math/big"
)

// Character classes the scanner tests, spelled as the original spells them.

// isBreakZ is `ch in '\0\r\n\x85\u2028\u2029'`.
func isBreakZ(ch rune) bool {
	switch ch {
	case 0, '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// isBreak is `ch in '\r\n\x85\u2028\u2029'`.
func isBreak(ch rune) bool {
	switch ch {
	case '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// isLineBreak is `ch in '\n\x85\u2028\u2029'`.
func isLineBreak(ch rune) bool {
	switch ch {
	case '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// isSpaceTabBreakZ is `ch in '\0 \t\r\n\x85\u2028\u2029'`.
func isSpaceTabBreakZ(ch rune) bool {
	switch ch {
	case 0, ' ', '\t', '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// isSpaceBreakZ is `ch in '\0 \r\n\x85\u2028\u2029'`.
func isSpaceBreakZ(ch rune) bool {
	switch ch {
	case 0, ' ', '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// isSpaceBreak is `ch in ' \r\n\x85\u2028\u2029'`.
func isSpaceBreak(ch rune) bool {
	switch ch {
	case ' ', '\r', '\n', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// isAlphaNumeric is the character set anchors, directive names and tag handles
// are made of.
func isAlphaNumeric(ch rune) bool {
	return ch >= '0' && ch <= '9' || ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z' ||
		ch == '-' || ch == '_'
}

func isDigit(ch rune) bool { return ch >= '0' && ch <= '9' }

func isHexDigit(ch rune) bool {
	return isDigit(ch) || ch >= 'A' && ch <= 'F' || ch >= 'a' && ch <= 'f'
}

// simpleKey is a possible simple key: where it starts and whether a ':' is
// required to follow it.
type simpleKey struct {
	tokenNumber int
	required    bool
	index       int
	line        int
	column      int
	mark        *Mark
}

// simpleKeys is the dictionary of possible simple keys, which keeps the
// insertion order a Python dict keeps.
type simpleKeys struct {
	order  []int
	byFlow map[int]*simpleKey
}

func newSimpleKeys() *simpleKeys {
	return &simpleKeys{byFlow: map[int]*simpleKey{}}
}

func (s *simpleKeys) get(level int) (*simpleKey, bool) {
	key, ok := s.byFlow[level]
	return key, ok
}

func (s *simpleKeys) set(level int, key *simpleKey) {
	if _, ok := s.byFlow[level]; !ok {
		s.order = append(s.order, level)
	}
	s.byFlow[level] = key
}

func (s *simpleKeys) del(level int) {
	if _, ok := s.byFlow[level]; !ok {
		return
	}
	delete(s.byFlow, level)
	for i, l := range s.order {
		if l == level {
			s.order = append(s.order[:i:i], s.order[i+1:]...)
			break
		}
	}
}

func (s *simpleKeys) levels() []int {
	out := make([]int, len(s.order))
	copy(out, s.order)
	return out
}

// scanner turns a stream into tokens.
type scanner struct {
	*reader
	done               bool
	flowLevel          int
	tokens             []*Token
	tokensTaken        int
	indent             int
	indents            []int
	allowSimpleKey     bool
	possibleSimpleKeys *simpleKeys
}

func newScanner(stream any) *scanner {
	s := &scanner{reader: newReader(stream)}
	s.indent = -1
	s.allowSimpleKey = true
	s.possibleSimpleKeys = newSimpleKeys()
	s.fetchStreamStart()
	return s
}

func (s *scanner) scannerError(context *string, contextMark *Mark, problem string, problemMark *Mark) {
	raise(markedError(classScannerError, context, contextMark, str(problem), problemMark, nil))
}

// checkToken is check_token(*choices).
func (s *scanner) checkToken(choices ...string) bool {
	for s.needMoreTokens() {
		s.fetchMoreTokens()
	}
	if len(s.tokens) > 0 {
		if len(choices) == 0 {
			return true
		}
		for _, choice := range choices {
			if s.tokens[0].Kind == choice {
				return true
			}
		}
	}
	return false
}

// peekToken is peek_token().
func (s *scanner) peekToken() *Token {
	for s.needMoreTokens() {
		s.fetchMoreTokens()
	}
	if len(s.tokens) > 0 {
		return s.tokens[0]
	}
	return nil
}

// getToken is get_token().
func (s *scanner) getToken() *Token {
	for s.needMoreTokens() {
		s.fetchMoreTokens()
	}
	if len(s.tokens) > 0 {
		s.tokensTaken++
		token := s.tokens[0]
		s.tokens = s.tokens[1:]
		return token
	}
	return nil
}

func (s *scanner) needMoreTokens() bool {
	if s.done {
		return false
	}
	if len(s.tokens) == 0 {
		return true
	}
	s.stalePossibleSimpleKeys()
	number, ok := s.nextPossibleSimpleKey()
	return ok && number == s.tokensTaken
}

func (s *scanner) fetchMoreTokens() {
	s.scanToNextToken()
	s.stalePossibleSimpleKeys()
	s.unwindIndent(s.column)
	ch := s.peek(0)
	switch {
	case ch == 0:
		s.fetchStreamEnd()
		return
	case ch == '%' && s.checkDirective():
		s.fetchDirective()
		return
	case ch == '-' && s.checkDocumentStart():
		s.fetchDocumentStart()
		return
	case ch == '.' && s.checkDocumentEnd():
		s.fetchDocumentEnd()
		return
	case ch == '[':
		s.fetchFlowCollectionStart(FlowSequenceStartToken)
		return
	case ch == '{':
		s.fetchFlowCollectionStart(FlowMappingStartToken)
		return
	case ch == ']':
		s.fetchFlowCollectionEnd(FlowSequenceEndToken)
		return
	case ch == '}':
		s.fetchFlowCollectionEnd(FlowMappingEndToken)
		return
	case ch == ',':
		s.fetchFlowEntry()
		return
	case ch == '-' && s.checkBlockEntry():
		s.fetchBlockEntry()
		return
	case ch == '?' && s.checkKey():
		s.fetchKey()
		return
	case ch == ':' && s.checkValue():
		s.fetchValue()
		return
	case ch == '*':
		s.fetchAlias()
		return
	case ch == '&':
		s.fetchAnchor()
		return
	case ch == '!':
		s.fetchTag()
		return
	case ch == '|' && s.flowLevel == 0:
		s.fetchBlockScalar('|')
		return
	case ch == '>' && s.flowLevel == 0:
		s.fetchBlockScalar('>')
		return
	case ch == '\'':
		s.fetchFlowScalar('\'')
		return
	case ch == '"':
		s.fetchFlowScalar('"')
		return
	case s.checkPlain():
		s.fetchPlain()
		return
	}
	s.scannerError(str("while scanning for the next token"), nil,
		fmt.Sprintf("found character %s that cannot start any token", reprStr(pyString([]rune{ch}))),
		s.getMark())
}

// Simple keys treatment.

func (s *scanner) nextPossibleSimpleKey() (int, bool) {
	minTokenNumber := 0
	found := false
	for _, level := range s.possibleSimpleKeys.order {
		key := s.possibleSimpleKeys.byFlow[level]
		if !found || key.tokenNumber < minTokenNumber {
			minTokenNumber = key.tokenNumber
			found = true
		}
	}
	return minTokenNumber, found
}

func (s *scanner) stalePossibleSimpleKeys() {
	for _, level := range s.possibleSimpleKeys.levels() {
		key, _ := s.possibleSimpleKeys.get(level)
		if key.line != s.line || s.index-key.index > 1024 {
			if key.required {
				s.scannerError(str("while scanning a simple key"), key.mark,
					"could not find expected ':'", s.getMark())
			}
			s.possibleSimpleKeys.del(level)
		}
	}
}

func (s *scanner) savePossibleSimpleKey() {
	required := s.flowLevel == 0 && s.indent == s.column
	if s.allowSimpleKey {
		s.removePossibleSimpleKey()
		tokenNumber := s.tokensTaken + len(s.tokens)
		s.possibleSimpleKeys.set(s.flowLevel, &simpleKey{
			tokenNumber: tokenNumber, required: required,
			index: s.index, line: s.line, column: s.column, mark: s.getMark(),
		})
	}
}

func (s *scanner) removePossibleSimpleKey() {
	if key, ok := s.possibleSimpleKeys.get(s.flowLevel); ok {
		if key.required {
			s.scannerError(str("while scanning a simple key"), key.mark,
				"could not find expected ':'", s.getMark())
		}
		s.possibleSimpleKeys.del(s.flowLevel)
	}
}

// Indentation functions.

func (s *scanner) unwindIndent(column int) {
	if s.flowLevel != 0 {
		return
	}
	for s.indent > column {
		mark := s.getMark()
		s.indent = s.indents[len(s.indents)-1]
		s.indents = s.indents[:len(s.indents)-1]
		s.tokens = append(s.tokens, newToken(BlockEndToken, mark, mark))
	}
}

func (s *scanner) addIndent(column int) bool {
	if s.indent < column {
		s.indents = append(s.indents, s.indent)
		s.indent = column
		return true
	}
	return false
}

// Fetchers.

func (s *scanner) fetchStreamStart() {
	mark := s.getMark()
	token := newToken(StreamStartToken, mark, mark)
	token.Encoding = s.encoding
	s.tokens = append(s.tokens, token)
}

func (s *scanner) fetchStreamEnd() {
	s.unwindIndent(-1)
	s.removePossibleSimpleKey()
	s.allowSimpleKey = false
	s.possibleSimpleKeys = newSimpleKeys()
	mark := s.getMark()
	s.tokens = append(s.tokens, newToken(StreamEndToken, mark, mark))
	s.done = true
}

func (s *scanner) fetchDirective() {
	s.unwindIndent(-1)
	s.removePossibleSimpleKey()
	s.allowSimpleKey = false
	s.tokens = append(s.tokens, s.scanDirective())
}

func (s *scanner) fetchDocumentStart() { s.fetchDocumentIndicator(DocumentStartToken) }

func (s *scanner) fetchDocumentEnd() { s.fetchDocumentIndicator(DocumentEndToken) }

func (s *scanner) fetchDocumentIndicator(kind string) {
	s.unwindIndent(-1)
	s.removePossibleSimpleKey()
	s.allowSimpleKey = false
	startMark := s.getMark()
	s.forward(3)
	endMark := s.getMark()
	s.tokens = append(s.tokens, newToken(kind, startMark, endMark))
}

func (s *scanner) fetchFlowCollectionStart(kind string) {
	s.savePossibleSimpleKey()
	s.flowLevel++
	s.allowSimpleKey = true
	startMark := s.getMark()
	s.forward(1)
	endMark := s.getMark()
	s.tokens = append(s.tokens, newToken(kind, startMark, endMark))
}

func (s *scanner) fetchFlowCollectionEnd(kind string) {
	s.removePossibleSimpleKey()
	s.flowLevel--
	s.allowSimpleKey = false
	startMark := s.getMark()
	s.forward(1)
	endMark := s.getMark()
	s.tokens = append(s.tokens, newToken(kind, startMark, endMark))
}

func (s *scanner) fetchFlowEntry() {
	s.allowSimpleKey = true
	s.removePossibleSimpleKey()
	startMark := s.getMark()
	s.forward(1)
	endMark := s.getMark()
	s.tokens = append(s.tokens, newToken(FlowEntryToken, startMark, endMark))
}

func (s *scanner) fetchBlockEntry() {
	if s.flowLevel == 0 {
		if !s.allowSimpleKey {
			s.scannerError(nil, nil, "sequence entries are not allowed here", s.getMark())
		}
		if s.addIndent(s.column) {
			mark := s.getMark()
			s.tokens = append(s.tokens, newToken(BlockSequenceStartToken, mark, mark))
		}
	}
	s.allowSimpleKey = true
	s.removePossibleSimpleKey()
	startMark := s.getMark()
	s.forward(1)
	endMark := s.getMark()
	s.tokens = append(s.tokens, newToken(BlockEntryToken, startMark, endMark))
}

func (s *scanner) fetchKey() {
	if s.flowLevel == 0 {
		if !s.allowSimpleKey {
			s.scannerError(nil, nil, "mapping keys are not allowed here", s.getMark())
		}
		if s.addIndent(s.column) {
			mark := s.getMark()
			s.tokens = append(s.tokens, newToken(BlockMappingStartToken, mark, mark))
		}
	}
	s.allowSimpleKey = s.flowLevel == 0
	s.removePossibleSimpleKey()
	startMark := s.getMark()
	s.forward(1)
	endMark := s.getMark()
	s.tokens = append(s.tokens, newToken(KeyToken, startMark, endMark))
}

func (s *scanner) fetchValue() {
	if key, ok := s.possibleSimpleKeys.get(s.flowLevel); ok {
		s.possibleSimpleKeys.del(s.flowLevel)
		s.insertToken(key.tokenNumber-s.tokensTaken, newToken(KeyToken, key.mark, key.mark))
		if s.flowLevel == 0 {
			if s.addIndent(key.column) {
				s.insertToken(key.tokenNumber-s.tokensTaken,
					newToken(BlockMappingStartToken, key.mark, key.mark))
			}
		}
		s.allowSimpleKey = false
	} else {
		if s.flowLevel == 0 {
			if !s.allowSimpleKey {
				s.scannerError(nil, nil, "mapping values are not allowed here", s.getMark())
			}
			if s.addIndent(s.column) {
				mark := s.getMark()
				s.tokens = append(s.tokens, newToken(BlockMappingStartToken, mark, mark))
			}
		}
		s.allowSimpleKey = s.flowLevel == 0
		s.removePossibleSimpleKey()
	}
	startMark := s.getMark()
	s.forward(1)
	endMark := s.getMark()
	s.tokens = append(s.tokens, newToken(ValueToken, startMark, endMark))
}

// insertToken is tokens.insert(at, token), which clamps the index as a Python
// list does.
func (s *scanner) insertToken(at int, token *Token) {
	if at < 0 {
		at = 0
	}
	if at > len(s.tokens) {
		at = len(s.tokens)
	}
	s.tokens = append(s.tokens, nil)
	copy(s.tokens[at+1:], s.tokens[at:])
	s.tokens[at] = token
}

func (s *scanner) fetchAlias() {
	s.savePossibleSimpleKey()
	s.allowSimpleKey = false
	s.tokens = append(s.tokens, s.scanAnchor(AliasToken))
}

func (s *scanner) fetchAnchor() {
	s.savePossibleSimpleKey()
	s.allowSimpleKey = false
	s.tokens = append(s.tokens, s.scanAnchor(AnchorToken))
}

func (s *scanner) fetchTag() {
	s.savePossibleSimpleKey()
	s.allowSimpleKey = false
	s.tokens = append(s.tokens, s.scanTag())
}

func (s *scanner) fetchBlockScalar(style rune) {
	s.allowSimpleKey = true
	s.removePossibleSimpleKey()
	s.tokens = append(s.tokens, s.scanBlockScalar(style))
}

func (s *scanner) fetchFlowScalar(style rune) {
	s.savePossibleSimpleKey()
	s.allowSimpleKey = false
	s.tokens = append(s.tokens, s.scanFlowScalar(style))
}

func (s *scanner) fetchPlain() {
	s.savePossibleSimpleKey()
	s.allowSimpleKey = false
	s.tokens = append(s.tokens, s.scanPlain())
}

// Checkers.

func (s *scanner) checkDirective() bool { return s.column == 0 }

func (s *scanner) checkDocumentStart() bool {
	return s.column == 0 && pyString(s.prefix(3)) == "---" && isSpaceTabBreakZ(s.peek(3))
}

func (s *scanner) checkDocumentEnd() bool {
	return s.column == 0 && pyString(s.prefix(3)) == "..." && isSpaceTabBreakZ(s.peek(3))
}

func (s *scanner) checkBlockEntry() bool { return isSpaceTabBreakZ(s.peek(1)) }

func (s *scanner) checkKey() bool {
	if s.flowLevel != 0 {
		return true
	}
	return isSpaceTabBreakZ(s.peek(1))
}

func (s *scanner) checkValue() bool {
	if s.flowLevel != 0 {
		return true
	}
	return isSpaceTabBreakZ(s.peek(1))
}

func (s *scanner) checkPlain() bool {
	ch := s.peek(0)
	if !isSpaceTabBreakZ(ch) && !containsRune("-?:,[]{}#&*!|>'\"%@`", ch) {
		return true
	}
	return !isSpaceTabBreakZ(s.peek(1)) &&
		(ch == '-' || (s.flowLevel == 0 && (ch == '?' || ch == ':')))
}

func containsRune(set string, ch rune) bool {
	for _, r := range set {
		if r == ch {
			return true
		}
	}
	return false
}

// Scanners.

func (s *scanner) scanToNextToken() {
	if s.index == 0 && s.peek(0) == 0xFEFF {
		s.forward(1)
	}
	found := false
	for !found {
		for s.peek(0) == ' ' {
			s.forward(1)
		}
		if s.peek(0) == '#' {
			for !isBreakZ(s.peek(0)) {
				s.forward(1)
			}
		}
		if len(s.scanLineBreak()) > 0 {
			if s.flowLevel == 0 {
				s.allowSimpleKey = true
			}
		} else {
			found = true
		}
	}
}

func (s *scanner) scanDirective() *Token {
	startMark := s.getMark()
	s.forward(1)
	name := s.scanDirectiveName(startMark)
	var value any
	var endMark *Mark
	switch name {
	case "YAML":
		value = s.scanYAMLDirectiveValue(startMark)
		endMark = s.getMark()
	case "TAG":
		value = s.scanTagDirectiveValue(startMark)
		endMark = s.getMark()
	default:
		endMark = s.getMark()
		for !isBreakZ(s.peek(0)) {
			s.forward(1)
		}
	}
	s.scanDirectiveIgnoredLine(startMark)
	return &Token{Kind: DirectiveToken, ID: tokenIDs[DirectiveToken],
		Name: name, Value: value, StartMark: startMark, EndMark: endMark}
}

func (s *scanner) scanDirectiveName(startMark *Mark) string {
	length := 0
	ch := s.peek(length)
	for isAlphaNumeric(ch) {
		length++
		ch = s.peek(length)
	}
	if length == 0 {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected alphabetic or numeric character, but found "+reprChar(ch), s.getMark())
	}
	value := pyString(s.prefix(length))
	s.forward(length)
	ch = s.peek(0)
	if !isSpaceBreakZ(ch) {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected alphabetic or numeric character, but found "+reprChar(ch), s.getMark())
	}
	return value
}

func (s *scanner) scanYAMLDirectiveValue(startMark *Mark) *Tuple {
	for s.peek(0) == ' ' {
		s.forward(1)
	}
	major := s.scanYAMLDirectiveNumber(startMark)
	if s.peek(0) != '.' {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected a digit or '.', but found "+reprChar(s.peek(0)), s.getMark())
	}
	s.forward(1)
	minor := s.scanYAMLDirectiveNumber(startMark)
	if !isSpaceBreakZ(s.peek(0)) {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected a digit or ' ', but found "+reprChar(s.peek(0)), s.getMark())
	}
	return &Tuple{Items: []any{major, minor}}
}

func (s *scanner) scanYAMLDirectiveNumber(startMark *Mark) *big.Int {
	ch := s.peek(0)
	if !isDigit(ch) {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected a digit, but found "+reprChar(ch), s.getMark())
	}
	length := 0
	for isDigit(s.peek(length)) {
		length++
	}
	value := pyInt(pyString(s.prefix(length)), 10)
	s.forward(length)
	return value
}

func (s *scanner) scanTagDirectiveValue(startMark *Mark) *Tuple {
	for s.peek(0) == ' ' {
		s.forward(1)
	}
	handle := s.scanTagDirectiveHandle(startMark)
	for s.peek(0) == ' ' {
		s.forward(1)
	}
	prefix := s.scanTagDirectivePrefix(startMark)
	return &Tuple{Items: []any{handle, prefix}}
}

func (s *scanner) scanTagDirectiveHandle(startMark *Mark) string {
	value := s.scanTagHandle("directive", startMark)
	if ch := s.peek(0); ch != ' ' {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected ' ', but found "+reprChar(ch), s.getMark())
	}
	return value
}

func (s *scanner) scanTagDirectivePrefix(startMark *Mark) string {
	value := s.scanTagURI("directive", startMark)
	if ch := s.peek(0); !isSpaceBreakZ(ch) {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected ' ', but found "+reprChar(ch), s.getMark())
	}
	return value
}

func (s *scanner) scanDirectiveIgnoredLine(startMark *Mark) {
	for s.peek(0) == ' ' {
		s.forward(1)
	}
	if s.peek(0) == '#' {
		for !isBreakZ(s.peek(0)) {
			s.forward(1)
		}
	}
	if ch := s.peek(0); !isBreakZ(ch) {
		s.scannerError(str("while scanning a directive"), startMark,
			"expected a comment or a line break, but found "+reprChar(ch), s.getMark())
	}
	s.scanLineBreak()
}

func (s *scanner) scanAnchor(kind string) *Token {
	startMark := s.getMark()
	indicator := s.peek(0)
	name := "anchor"
	if indicator == '*' {
		name = "alias"
	}
	s.forward(1)
	length := 0
	ch := s.peek(length)
	for isAlphaNumeric(ch) {
		length++
		ch = s.peek(length)
	}
	if length == 0 {
		s.scannerError(str("while scanning an "+name), startMark,
			"expected alphabetic or numeric character, but found "+reprChar(ch), s.getMark())
	}
	value := pyString(s.prefix(length))
	s.forward(length)
	ch = s.peek(0)
	if !isSpaceTabBreakZ(ch) && !containsRune("?:,]}%@`", ch) {
		s.scannerError(str("while scanning an "+name), startMark,
			"expected alphabetic or numeric character, but found "+reprChar(ch), s.getMark())
	}
	endMark := s.getMark()
	token := newToken(kind, startMark, endMark)
	token.Value = value
	return token
}

func (s *scanner) scanTag() *Token {
	startMark := s.getMark()
	ch := s.peek(1)
	var handle any
	var suffix string
	switch {
	case ch == '<':
		s.forward(2)
		suffix = s.scanTagURI("tag", startMark)
		if s.peek(0) != '>' {
			s.scannerError(str("while parsing a tag"), startMark,
				"expected '>', but found "+reprChar(s.peek(0)), s.getMark())
		}
		s.forward(1)
	case isSpaceTabBreakZ(ch):
		suffix = "!"
		s.forward(1)
	default:
		length := 1
		useHandle := false
		for !isSpaceBreakZ(ch) {
			if ch == '!' {
				useHandle = true
				break
			}
			length++
			ch = s.peek(length)
		}
		if useHandle {
			handle = s.scanTagHandle("tag", startMark)
		} else {
			handle = "!"
			s.forward(1)
		}
		suffix = s.scanTagURI("tag", startMark)
	}
	if ch := s.peek(0); !isSpaceBreakZ(ch) {
		s.scannerError(str("while scanning a tag"), startMark,
			"expected ' ', but found "+reprChar(ch), s.getMark())
	}
	endMark := s.getMark()
	token := newToken(TagToken, startMark, endMark)
	token.Value = &Tuple{Items: []any{handle, suffix}}
	return token
}

func (s *scanner) scanBlockScalar(style rune) *Token {
	folded := style == '>'
	var chunks []rune
	startMark := s.getMark()
	s.forward(1)
	chomping, increment, hasIncrement := s.scanBlockScalarIndicators(startMark)
	s.scanBlockScalarIgnoredLine(startMark)

	minIndent := s.indent + 1
	if minIndent < 1 {
		minIndent = 1
	}
	var breaks []rune
	var indent int
	var endMark *Mark
	if !hasIncrement {
		var maxIndent int
		breaks, maxIndent, endMark = s.scanBlockScalarIndentation()
		indent = minIndent
		if maxIndent > indent {
			indent = maxIndent
		}
	} else {
		indent = minIndent + increment - 1
		breaks, endMark = s.scanBlockScalarBreaks(indent)
	}
	var lineBreak []rune
	for s.column == indent && s.peek(0) != 0 {
		chunks = append(chunks, breaks...)
		leadingNonSpace := s.peek(0) != ' ' && s.peek(0) != '\t'
		length := 0
		for !isBreakZ(s.peek(length)) {
			length++
		}
		chunks = append(chunks, s.prefix(length)...)
		s.forward(length)
		lineBreak = s.scanLineBreak()
		breaks, endMark = s.scanBlockScalarBreaks(indent)
		if s.column == indent && s.peek(0) != 0 {
			if folded && len(lineBreak) == 1 && lineBreak[0] == '\n' &&
				leadingNonSpace && s.peek(0) != ' ' && s.peek(0) != '\t' {
				if len(breaks) == 0 {
					chunks = append(chunks, ' ')
				}
			} else {
				chunks = append(chunks, lineBreak...)
			}
		} else {
			break
		}
	}
	if chomping != chompingStrip {
		chunks = append(chunks, lineBreak...)
	}
	if chomping == chompingKeep {
		chunks = append(chunks, breaks...)
	}
	token := newToken(ScalarToken, startMark, endMark)
	token.Value = pyString(chunks)
	token.Plain = false
	token.Style = string(style)
	return token
}

// The chomping indicator: None, '-' and '+' in the original's True/False/None.
type chomping int

const (
	chompingClip chomping = iota
	chompingStrip
	chompingKeep
)

func (s *scanner) scanBlockScalarIndicators(startMark *Mark) (chomping, int, bool) {
	chomp := chompingClip
	increment := 0
	hasIncrement := false
	ch := s.peek(0)
	if ch == '+' || ch == '-' {
		if ch == '+' {
			chomp = chompingKeep
		} else {
			chomp = chompingStrip
		}
		s.forward(1)
		ch = s.peek(0)
		if isDigit(ch) {
			increment = int(ch - '0')
			hasIncrement = true
			if increment == 0 {
				s.scannerError(str("while scanning a block scalar"), startMark,
					"expected indentation indicator in the range 1-9, but found 0", s.getMark())
			}
			s.forward(1)
		}
	} else if isDigit(ch) {
		increment = int(ch - '0')
		hasIncrement = true
		if increment == 0 {
			s.scannerError(str("while scanning a block scalar"), startMark,
				"expected indentation indicator in the range 1-9, but found 0", s.getMark())
		}
		s.forward(1)
		ch = s.peek(0)
		if ch == '+' || ch == '-' {
			if ch == '+' {
				chomp = chompingKeep
			} else {
				chomp = chompingStrip
			}
			s.forward(1)
		}
	}
	if ch := s.peek(0); !isSpaceBreakZ(ch) {
		s.scannerError(str("while scanning a block scalar"), startMark,
			"expected chomping or indentation indicators, but found "+reprChar(ch), s.getMark())
	}
	return chomp, increment, hasIncrement
}

func (s *scanner) scanBlockScalarIgnoredLine(startMark *Mark) {
	for s.peek(0) == ' ' {
		s.forward(1)
	}
	if s.peek(0) == '#' {
		for !isBreakZ(s.peek(0)) {
			s.forward(1)
		}
	}
	if ch := s.peek(0); !isBreakZ(ch) {
		s.scannerError(str("while scanning a block scalar"), startMark,
			"expected a comment or a line break, but found "+reprChar(ch), s.getMark())
	}
	s.scanLineBreak()
}

func (s *scanner) scanBlockScalarIndentation() ([]rune, int, *Mark) {
	var chunks []rune
	maxIndent := 0
	endMark := s.getMark()
	for isSpaceBreak(s.peek(0)) {
		if s.peek(0) != ' ' {
			chunks = append(chunks, s.scanLineBreak()...)
			endMark = s.getMark()
		} else {
			s.forward(1)
			if s.column > maxIndent {
				maxIndent = s.column
			}
		}
	}
	return chunks, maxIndent, endMark
}

func (s *scanner) scanBlockScalarBreaks(indent int) ([]rune, *Mark) {
	var chunks []rune
	endMark := s.getMark()
	for s.column < indent && s.peek(0) == ' ' {
		s.forward(1)
	}
	for isBreak(s.peek(0)) {
		chunks = append(chunks, s.scanLineBreak()...)
		endMark = s.getMark()
		for s.column < indent && s.peek(0) == ' ' {
			s.forward(1)
		}
	}
	return chunks, endMark
}

func (s *scanner) scanFlowScalar(style rune) *Token {
	double := style == '"'
	var chunks []rune
	startMark := s.getMark()
	quote := s.peek(0)
	s.forward(1)
	chunks = append(chunks, s.scanFlowScalarNonSpaces(double, startMark)...)
	for s.peek(0) != quote {
		chunks = append(chunks, s.scanFlowScalarSpaces(double, startMark)...)
		chunks = append(chunks, s.scanFlowScalarNonSpaces(double, startMark)...)
	}
	s.forward(1)
	endMark := s.getMark()
	token := newToken(ScalarToken, startMark, endMark)
	token.Value = pyString(chunks)
	token.Plain = false
	token.Style = string(style)
	return token
}

// escapeReplacements is ESCAPE_REPLACEMENTS.
var escapeReplacements = map[rune]rune{
	'0': 0, 'a': 0x07, 'b': 0x08, 't': 0x09, '\t': 0x09, 'n': 0x0A, 'v': 0x0B,
	'f': 0x0C, 'r': 0x0D, 'e': 0x1B, ' ': 0x20, '"': '"', '\\': '\\', '/': '/',
	'N': 0x85, '_': 0xA0, 'L': 0x2028, 'P': 0x2029,
}

// escapeCodes is ESCAPE_CODES.
var escapeCodes = map[rune]int{'x': 2, 'u': 4, 'U': 8}

func (s *scanner) scanFlowScalarNonSpaces(double bool, startMark *Mark) []rune {
	var chunks []rune
	for {
		length := 0
		for !containsRune("'\"\\\x00 \t\r\n\x85\u2028\u2029", s.peek(length)) {
			length++
		}
		if length != 0 {
			chunks = append(chunks, s.prefix(length)...)
			s.forward(length)
		}
		ch := s.peek(0)
		switch {
		case !double && ch == '\'' && s.peek(1) == '\'':
			chunks = append(chunks, '\'')
			s.forward(2)
		case (double && ch == '\'') || (!double && (ch == '"' || ch == '\\')):
			chunks = append(chunks, ch)
			s.forward(1)
		case double && ch == '\\':
			s.forward(1)
			ch = s.peek(0)
			if replacement, ok := escapeReplacements[ch]; ok {
				chunks = append(chunks, replacement)
				s.forward(1)
			} else if length, ok := escapeCodes[ch]; ok {
				s.forward(1)
				for k := 0; k < length; k++ {
					if !isHexDigit(s.peek(k)) {
						s.scannerError(str("while scanning a double-quoted scalar"), startMark,
							fmt.Sprintf("expected escape sequence of %d hexadecimal numbers, but found %s",
								length, reprChar(s.peek(k))), s.getMark())
					}
				}
				code := 0
				for _, digit := range s.prefix(length) {
					code = code*16 + hexValue(digit)
				}
				chunks = append(chunks, chrValue(code))
				s.forward(length)
			} else if isBreak(ch) {
				s.scanLineBreak()
				chunks = append(chunks, s.scanFlowScalarBreaks(double, startMark)...)
			} else {
				s.scannerError(str("while scanning a double-quoted scalar"), startMark,
					"found unknown escape character "+reprChar(ch), s.getMark())
			}
		default:
			return chunks
		}
	}
}

func hexValue(ch rune) int {
	switch {
	case ch >= '0' && ch <= '9':
		return int(ch - '0')
	case ch >= 'a' && ch <= 'f':
		return int(ch-'a') + 10
	default:
		return int(ch-'A') + 10
	}
}

// chrValue is chr(code), which raises for a code point out of range.
func chrValue(code int) rune {
	if code < 0 || code > 0x10FFFF {
		raise(valueError("chr() arg not in range(0x110000)"))
	}
	return rune(code)
}

func (s *scanner) scanFlowScalarSpaces(double bool, startMark *Mark) []rune {
	var chunks []rune
	length := 0
	for s.peek(length) == ' ' || s.peek(length) == '\t' {
		length++
	}
	whitespaces := s.prefix(length)
	s.forward(length)
	ch := s.peek(0)
	switch {
	case ch == 0:
		s.scannerError(str("while scanning a quoted scalar"), startMark,
			"found unexpected end of stream", s.getMark())
	case isBreak(ch):
		lineBreak := s.scanLineBreak()
		breaks := s.scanFlowScalarBreaks(double, startMark)
		if len(lineBreak) != 1 || lineBreak[0] != '\n' {
			chunks = append(chunks, lineBreak...)
		} else if len(breaks) == 0 {
			chunks = append(chunks, ' ')
		}
		chunks = append(chunks, breaks...)
	default:
		chunks = append(chunks, whitespaces...)
	}
	return chunks
}

func (s *scanner) scanFlowScalarBreaks(double bool, startMark *Mark) []rune {
	var chunks []rune
	for {
		prefix := pyString(s.prefix(3))
		if (prefix == "---" || prefix == "...") && isSpaceTabBreakZ(s.peek(3)) {
			s.scannerError(str("while scanning a quoted scalar"), startMark,
				"found unexpected document separator", s.getMark())
		}
		for s.peek(0) == ' ' || s.peek(0) == '\t' {
			s.forward(1)
		}
		if isBreak(s.peek(0)) {
			chunks = append(chunks, s.scanLineBreak()...)
		} else {
			return chunks
		}
	}
}

func (s *scanner) scanPlain() *Token {
	var chunks []rune
	startMark := s.getMark()
	endMark := startMark
	indent := s.indent + 1
	var spaces []rune
	for {
		length := 0
		if s.peek(0) == '#' {
			break
		}
		for {
			ch := s.peek(length)
			if isSpaceTabBreakZ(ch) ||
				(ch == ':' && (isSpaceTabBreakZ(s.peek(length+1)) ||
					(s.flowLevel != 0 && containsRune(",[]{}", s.peek(length+1))))) ||
				(s.flowLevel != 0 && containsRune(",?[]{}", ch)) {
				break
			}
			length++
		}
		if length == 0 {
			break
		}
		s.allowSimpleKey = false
		chunks = append(chunks, spaces...)
		chunks = append(chunks, s.prefix(length)...)
		s.forward(length)
		endMark = s.getMark()
		spaces = s.scanPlainSpaces(indent, startMark)
		if len(spaces) == 0 || s.peek(0) == '#' ||
			(s.flowLevel == 0 && s.column < indent) {
			break
		}
	}
	token := newToken(ScalarToken, startMark, endMark)
	token.Value = pyString(chunks)
	token.Plain = true
	return token
}

// scanPlainSpaces is scan_plain_spaces. Where the original returns None, it
// returns no chunks, which the only caller treats the same way.
func (s *scanner) scanPlainSpaces(indent int, startMark *Mark) []rune {
	var chunks []rune
	length := 0
	for s.peek(length) == ' ' {
		length++
	}
	whitespaces := s.prefix(length)
	s.forward(length)
	ch := s.peek(0)
	if isBreak(ch) {
		lineBreak := s.scanLineBreak()
		s.allowSimpleKey = true
		prefix := pyString(s.prefix(3))
		if (prefix == "---" || prefix == "...") && isSpaceTabBreakZ(s.peek(3)) {
			return nil
		}
		var breaks []rune
		for isSpaceBreak(s.peek(0)) {
			if s.peek(0) == ' ' {
				s.forward(1)
			} else {
				breaks = append(breaks, s.scanLineBreak()...)
				prefix := pyString(s.prefix(3))
				if (prefix == "---" || prefix == "...") && isSpaceTabBreakZ(s.peek(3)) {
					return nil
				}
			}
		}
		if len(lineBreak) != 1 || lineBreak[0] != '\n' {
			chunks = append(chunks, lineBreak...)
		} else if len(breaks) == 0 {
			chunks = append(chunks, ' ')
		}
		chunks = append(chunks, breaks...)
	} else if len(whitespaces) > 0 {
		chunks = append(chunks, whitespaces...)
	}
	return chunks
}

func (s *scanner) scanTagHandle(name string, startMark *Mark) string {
	ch := s.peek(0)
	if ch != '!' {
		s.scannerError(str("while scanning a "+name), startMark,
			"expected '!', but found "+reprChar(ch), s.getMark())
	}
	length := 1
	ch = s.peek(length)
	if ch != ' ' {
		for isAlphaNumeric(ch) {
			length++
			ch = s.peek(length)
		}
		if ch != '!' {
			s.forward(length)
			s.scannerError(str("while scanning a "+name), startMark,
				"expected '!', but found "+reprChar(ch), s.getMark())
		}
		length++
	}
	value := pyString(s.prefix(length))
	s.forward(length)
	return value
}

func (s *scanner) scanTagURI(name string, startMark *Mark) string {
	var chunks []rune
	length := 0
	ch := s.peek(length)
	for isAlphaNumeric(ch) || containsRune("-;/?:@&=+$,_.!~*'()[]%", ch) {
		if ch == '%' {
			chunks = append(chunks, s.prefix(length)...)
			s.forward(length)
			length = 0
			chunks = append(chunks, s.scanURIEscapes(name, startMark)...)
		} else {
			length++
		}
		ch = s.peek(length)
	}
	if length != 0 {
		chunks = append(chunks, s.prefix(length)...)
		s.forward(length)
	}
	if len(chunks) == 0 {
		s.scannerError(str("while parsing a "+name), startMark,
			"expected URI, but found "+reprChar(ch), s.getMark())
	}
	return pyString(chunks)
}

func (s *scanner) scanURIEscapes(name string, startMark *Mark) []rune {
	var codes []byte
	mark := s.getMark()
	for s.peek(0) == '%' {
		s.forward(1)
		for k := 0; k < 2; k++ {
			if !isHexDigit(s.peek(k)) {
				s.scannerError(str("while scanning a "+name), startMark,
					"expected URI escape sequence of 2 hexadecimal numbers, but found "+
						reprChar(s.peek(k)), s.getMark())
			}
		}
		digits := s.prefix(2)
		codes = append(codes, byte(hexValue(digits[0])*16+hexValue(digits[1])))
		s.forward(2)
	}
	text, fail := decodeUTF8(codes)
	if fail != nil {
		raise(markedError(classScannerError, str("while scanning a "+name), startMark,
			str(decodeErrorMessage(fail, codes)), mark, nil))
	}
	return text
}

// decodeErrorMessage is str(exc) of the UnicodeDecodeError bytes.decode raises.
func decodeErrorMessage(fail *decodeFailure, data []byte) string {
	if fail.end == fail.start+1 {
		return fmt.Sprintf("'%s' codec can't decode byte 0x%02x in position %d: %s",
			fail.encoding, data[fail.start], fail.start, fail.reason)
	}
	return fmt.Sprintf("'%s' codec can't decode bytes in position %d-%d: %s",
		fail.encoding, fail.start, fail.end-1, fail.reason)
}

func (s *scanner) scanLineBreak() []rune {
	ch := s.peek(0)
	switch {
	case ch == '\r' || ch == '\n' || ch == 0x85:
		if pyString(s.prefix(2)) == "\r\n" {
			s.forward(2)
		} else {
			s.forward(1)
		}
		return []rune{'\n'}
	case ch == 0x2028 || ch == 0x2029:
		s.forward(1)
		return []rune{ch}
	}
	return nil
}

// reprChar is repr(ch) for the one character an error message quotes.
func reprChar(ch rune) string {
	return reprStr(pyString([]rune{ch}))
}
