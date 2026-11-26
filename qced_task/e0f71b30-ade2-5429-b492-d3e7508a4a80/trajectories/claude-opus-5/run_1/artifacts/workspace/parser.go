package jsonata

import (
	"math"
	"strconv"
)

// The parser implements the 'Top down operator precedence' algorithm
// developed by Vaughan R Pratt; http://dl.acm.org/citation.cfm?id=512931
//
// The syntax tree is built out of ordered maps rather than Go structs. The
// tree is part of the public surface of the library - ast() hands it out and
// it is printed as JSON - so the names, the values and above all the order of
// the members of each node have to be exactly those of the reference
// implementation.

var operators = map[string]int{
	".":   75,
	"[":   80,
	"]":   0,
	"{":   70,
	"}":   0,
	"(":   80,
	")":   0,
	",":   0,
	"@":   80,
	"#":   80,
	";":   80,
	":":   80,
	"?":   20,
	"+":   50,
	"-":   50,
	"*":   60,
	"/":   60,
	"%":   60,
	"|":   20,
	"=":   40,
	"<":   40,
	">":   40,
	"^":   40,
	"**":  60,
	"..":  20,
	":=":  10,
	"!=":  40,
	"<=":  40,
	">=":  40,
	"~>":  40,
	"?:":  40,
	"??":  40,
	"and": 30,
	"or":  25,
	"in":  40,
	"&":   50,
	"!":   0, // not an operator, but needed as a stop character for name tokens
	"~":   0, // not an operator, but needed as a stop character for name tokens
}

// escapes holds the JSON string escape sequences - see json.org
var escapes = map[uint16]string{
	'"':  "\"",
	'\\': "\\",
	'/':  "/",
	'b':  "\b",
	'f':  "\f",
	'n':  "\n",
	'r':  "\r",
	't':  "\t",
}

// regexLiteral is the value of a regular expression token. It prints as an
// empty object, which is how JavaScript prints a regular expression as JSON.
type regexLiteral struct {
	source string
	flags  string
	regexp Regexp
}

type token struct {
	typ      string
	value    any
	position int
}

// object returns the token in the form it takes in the list of tokens left
// over when the parser recovers from an error.
func (t *token) object() *Object {
	obj := NewObject()
	obj.Set("type", t.typ)
	obj.Set("value", t.value)
	obj.Set("position", float64(t.position))
	return obj
}

// tokenizer returns the tokens of an expression one at a time.
type tokenizer struct {
	path     []uint16
	position int
	engine   RegexEngine
}

func newTokenizer(path string, engine RegexEngine) *tokenizer {
	return &tokenizer{path: toUTF16(path), engine: engine}
}

// at returns the code unit at the given offset, or zero if it is out of
// range, which is how JavaScript's charAt behaves for the comparisons the
// tokenizer makes.
func (t *tokenizer) at(index int) uint16 {
	if index < 0 || index >= len(t.path) {
		return 0
	}
	return t.path[index]
}

// charAt returns the character at the given offset as a string, which is
// empty when the offset is out of range.
func (t *tokenizer) charAt(index int) string {
	if index < 0 || index >= len(t.path) {
		return ""
	}
	return fromUTF16(t.path[index : index+1])
}

func (t *tokenizer) substring(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(t.path) {
		end = len(t.path)
	}
	if start >= end {
		return ""
	}
	return fromUTF16(t.path[start:end])
}

func (t *tokenizer) create(typ string, value any) *token {
	return &token{typ: typ, value: value, position: t.position}
}

func isWhitespace(c uint16) bool {
	switch c {
	case ' ', '\t', '\n', '\r', 0x0b:
		return true
	}
	return false
}

// scanRegex scans a regular expression literal; the prefix '/' has already
// been scanned.
func (t *tokenizer) scanRegex() (*regexLiteral, error) {
	// Find the end of the regex: search for the closing '/', ignoring any
	// that are escaped or within brackets.
	start := t.position
	depth := 0

	isClosingSlash := func(position int) bool {
		if t.at(position) == '/' && depth == 0 {
			backslashCount := 0
			for t.at(position-(backslashCount+1)) == '\\' {
				backslashCount++
			}
			return backslashCount%2 == 0
		}
		return false
	}

	for t.position < len(t.path) {
		currentChar := t.at(t.position)
		if isClosingSlash(t.position) {
			pattern := t.substring(start, t.position)
			if pattern == "" {
				return nil, newError("S0301").at(t.position)
			}
			t.position++
			currentChar = t.at(t.position)
			start = t.position
			for currentChar == 'i' || currentChar == 'm' {
				t.position++
				currentChar = t.at(t.position)
			}
			flags := t.substring(start, t.position) + "g"
			compiled, err := t.engine(pattern, flags)
			if err != nil {
				return nil, err
			}
			return &regexLiteral{source: pattern, flags: flags, regexp: compiled}, nil
		}
		if (currentChar == '(' || currentChar == '[' || currentChar == '{') && t.at(t.position-1) != '\\' {
			depth++
		}
		if (currentChar == ')' || currentChar == ']' || currentChar == '}') && t.at(t.position-1) != '\\' {
			depth--
		}
		t.position++
	}
	return nil, newError("S0302").at(t.position)
}

// next returns the next token, or nil at the end of the expression. The
// prefix flag tells the tokenizer that a '/' cannot start a regular
// expression in this position.
func (t *tokenizer) next(prefix bool) (*token, error) {
	if t.position >= len(t.path) {
		return nil, nil
	}
	currentChar := t.at(t.position)
	// skip whitespace
	for t.position < len(t.path) && isWhitespace(currentChar) {
		t.position++
		currentChar = t.at(t.position)
	}
	// skip comments
	if currentChar == '/' && t.at(t.position+1) == '*' {
		commentStart := t.position
		t.position += 2
		currentChar = t.at(t.position)
		for !(currentChar == '*' && t.at(t.position+1) == '/') {
			t.position++
			currentChar = t.at(t.position)
			if t.position >= len(t.path) {
				// no closing tag
				return nil, newError("S0106").at(commentStart)
			}
		}
		t.position += 2
		return t.next(prefix) // swallow any following whitespace
	}
	// test for regex
	if !prefix && currentChar == '/' {
		t.position++
		regex, err := t.scanRegex()
		if err != nil {
			return nil, err
		}
		return t.create("regex", regex), nil
	}
	// handle double-char operators
	switch {
	case currentChar == '.' && t.at(t.position+1) == '.':
		t.position += 2
		return t.create("operator", ".."), nil
	case currentChar == ':' && t.at(t.position+1) == '=':
		t.position += 2
		return t.create("operator", ":="), nil
	case currentChar == '!' && t.at(t.position+1) == '=':
		t.position += 2
		return t.create("operator", "!="), nil
	case currentChar == '>' && t.at(t.position+1) == '=':
		t.position += 2
		return t.create("operator", ">="), nil
	case currentChar == '<' && t.at(t.position+1) == '=':
		t.position += 2
		return t.create("operator", "<="), nil
	case currentChar == '*' && t.at(t.position+1) == '*':
		t.position += 2
		return t.create("operator", "**"), nil
	case currentChar == '~' && t.at(t.position+1) == '>':
		t.position += 2
		return t.create("operator", "~>"), nil
	case currentChar == '?' && t.at(t.position+1) == ':':
		t.position += 2
		return t.create("operator", "?:"), nil
	case currentChar == '?' && t.at(t.position+1) == '?':
		t.position += 2
		return t.create("operator", "??"), nil
	}
	// test for single char operators
	if _, ok := operators[fromUTF16([]uint16{currentChar})]; ok && currentChar != 0 {
		t.position++
		return t.create("operator", fromUTF16([]uint16{currentChar})), nil
	}
	// test for string literals
	if currentChar == '"' || currentChar == '\'' {
		quoteType := currentChar
		t.position++
		var qstr []uint16
		for t.position < len(t.path) {
			currentChar = t.at(t.position)
			switch {
			case currentChar == '\\':
				t.position++
				currentChar = t.at(t.position)
				if escaped, ok := escapes[currentChar]; ok {
					qstr = append(qstr, toUTF16(escaped)...)
				} else if currentChar == 'u' {
					// \u should be followed by 4 hex digits
					octets := t.substring(t.position+1, t.position+5)
					if isHexDigits(octets) {
						codepoint, err := strconv.ParseUint(octets, 16, 32)
						if err != nil {
							return nil, newError("S0104").at(t.position)
						}
						qstr = append(qstr, uint16(codepoint))
						t.position += 4
					} else {
						return nil, newError("S0104").at(t.position)
					}
				} else {
					// illegal escape sequence
					return nil, newError("S0103").at(t.position).withToken(t.charAt(t.position))
				}
			case currentChar == quoteType:
				t.position++
				return t.create("string", fromUTF16(qstr)), nil
			default:
				qstr = append(qstr, currentChar)
			}
			t.position++
		}
		return nil, newError("S0101").at(t.position)
	}
	// test for numbers
	if match, ok := scanNumber(t.path, t.position); ok {
		num, err := strconv.ParseFloat(match, 64)
		if err == nil && !math.IsNaN(num) && !math.IsInf(num, 0) {
			t.position += len(match)
			return t.create("number", num), nil
		}
		return nil, newError("S0102").at(t.position).withToken(match)
	}
	// test for quoted names (backticks)
	if currentChar == '`' {
		t.position++
		end := indexOfUnit(t.path, '`', t.position)
		if end != -1 {
			name := t.substring(t.position, end)
			t.position = end + 1
			return t.create("name", name), nil
		}
		t.position = len(t.path)
		return nil, newError("S0105").at(t.position)
	}
	// test for names
	i := t.position
	for {
		ch := t.at(i)
		if i == len(t.path) || isWhitespace(ch) || isOperatorChar(ch) {
			if t.at(t.position) == '$' {
				// variable reference
				name := t.substring(t.position+1, i)
				t.position = i
				return t.create("variable", name), nil
			}
			name := t.substring(t.position, i)
			t.position = i
			switch name {
			case "or", "in", "and":
				return t.create("operator", name), nil
			case "true":
				return t.create("value", true), nil
			case "false":
				return t.create("value", false), nil
			case "null":
				return t.create("value", Null), nil
			default:
				if t.position == len(t.path) && name == "" {
					// whitespace at end of input
					return nil, nil
				}
				return t.create("name", name), nil
			}
		}
		i++
	}
}

func isOperatorChar(c uint16) bool {
	if c == 0 || c > 0x7f {
		return false
	}
	_, ok := operators[string(rune(c))]
	return ok
}

func isHexDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// scanNumber matches the number grammar
// -?(0|([1-9][0-9]*))(\.[0-9]+)?([Ee][-+]?[0-9]+)? at the given position.
func scanNumber(src []uint16, start int) (string, bool) {
	pos := start
	at := func(i int) uint16 {
		if i < 0 || i >= len(src) {
			return 0
		}
		return src[i]
	}
	digit := func(i int) bool { return at(i) >= '0' && at(i) <= '9' }
	if at(pos) == '-' {
		pos++
	}
	switch {
	case at(pos) == '0':
		pos++
	case at(pos) >= '1' && at(pos) <= '9':
		pos++
		for digit(pos) {
			pos++
		}
	default:
		return "", false
	}
	if at(pos) == '.' && digit(pos+1) {
		pos++
		for digit(pos) {
			pos++
		}
	}
	if at(pos) == 'e' || at(pos) == 'E' {
		next := pos + 1
		if at(next) == '-' || at(next) == '+' {
			next++
		}
		if at(next) >= '0' && at(next) <= '9' {
			pos = next
			for digit(pos) {
				pos++
			}
		}
	}
	return fromUTF16(src[start:pos]), true
}

func indexOfUnit(src []uint16, unit uint16, start int) int {
	for i := start; i < len(src); i++ {
		if src[i] == unit {
			return i
		}
	}
	return -1
}

type nudFunc func(p *parser, self *Object) (*Object, error)
type ledFunc func(p *parser, self *Object, left *Object) (*Object, error)

// symbolNudValue stands for the parsing function of a symbol where the
// syntax tree holds a symbol itself, so that the tree is printed the way the
// reference implementation prints it: as a function value, which is an empty
// string.
var symbolNudValue = &nativeFn{name: "nud", plain: true}

type symbol struct {
	id  string
	lbp int
	nud nudFunc
	led ledFunc
}

type parser struct {
	source        string
	sourceLength  int
	lexer         *tokenizer
	node          *Object
	table         map[string]*symbol
	symbols       map[*Object]*symbol
	errors        []*Error
	recoverMode   bool
	ancestorLabel int
	ancestorIndex int
	ancestry      []*Object
	engine        RegexEngine
}

// parse compiles an expression into a syntax tree. In recovery mode the
// errors found along the way are recorded in the tree's "errors" member
// rather than reported.
func parse(source string, recoverMode bool, engine RegexEngine) (*Object, error) {
	p := &parser{
		source:       source,
		sourceLength: utf16Length(source),
		table:        map[string]*symbol{},
		symbols:      map[*Object]*symbol{},
		recoverMode:  recoverMode,
		engine:       engine,
	}
	p.buildSymbolTable()
	p.lexer = newTokenizer(source, engine)
	if _, err := p.advance("", false); err != nil {
		return nil, err
	}
	expr, err := p.expression(0)
	if err != nil {
		return nil, err
	}
	if p.id(p.node) != "(end)" {
		err := p.atNode(newError("S0201"), p.node).withToken(p.nodeValue(p.node))
		if _, err := p.handleError(err); err != nil {
			return nil, err
		}
	}
	expr, err = p.processAST(expr)
	if err != nil {
		return nil, err
	}
	if nodeType(expr) == "parent" || expr.Has("seekingParent") {
		// error - trying to derive ancestor at top level
		return nil, newError("S0217").withToken(nodeType(expr)).at(intValue(expr.Lookup("position")))
	}
	if len(p.errors) > 0 {
		recorded := NewArray()
		for _, e := range p.errors {
			recorded.Items = append(recorded.Items, e)
		}
		expr.Set("errors", recorded)
	}
	return expr, nil
}

func nodeType(n *Object) string {
	if n == nil {
		return ""
	}
	typ, _ := n.Lookup("type").(string)
	return typ
}

func intValue(v any) int {
	if f, ok := v.(float64); ok {
		return int(f)
	}
	return -1
}

func (p *parser) id(n *Object) string {
	if sym, ok := p.symbols[n]; ok {
		return sym.id
	}
	return ""
}

func (p *parser) lbp(n *Object) int {
	if sym, ok := p.symbols[n]; ok {
		return sym.lbp
	}
	return 0
}

// atNode records the position of a node on an error, if the node has one.
func (p *parser) atNode(err *Error, n *Object) *Error {
	if position, ok := n.Lookup("position").(float64); ok {
		return err.at(int(position))
	}
	return err
}

// nodeValue returns the value of a node, which for a node that carries no
// value of its own is the name of its symbol.
func (p *parser) nodeValue(n *Object) any {
	if value, ok := n.Get("value"); ok {
		return value
	}
	if sym, ok := p.symbols[n]; ok {
		return sym.id
	}
	return nil
}

func (p *parser) position(n *Object) int {
	return intValue(n.Lookup("position"))
}

// newNode creates a node that carries the given symbol.
func (p *parser) newNode(sym *symbol) *Object {
	n := NewObject()
	p.symbols[n] = sym
	return n
}

// symbol returns the symbol with the given id, creating it if needed, and
// raises its binding power to bp.
func (p *parser) symbol(id string, bp int) *symbol {
	if s, ok := p.table[id]; ok {
		if bp >= s.lbp {
			s.lbp = bp
		}
		return s
	}
	s := &symbol{id: id, lbp: bp, nud: baseNud}
	p.table[id] = s
	return s
}

// baseNud reports a symbol that has been used as a unary operator.
func baseNud(p *parser, self *Object) (*Object, error) {
	err := p.atNode(newError("S0211").withToken(p.nodeValue(self)), self)
	if p.recoverMode {
		remaining, scanErr := p.remainingTokens()
		if scanErr != nil {
			return nil, scanErr
		}
		err.withRemaining(remaining)
		err.withType("error")
		// the error itself stands in for the node that could not be parsed,
		// so that whatever the parser goes on to add to the node is seen in
		// the recorded error as well
		err.node = err.object()
		p.errors = append(p.errors, err)
		return err.node, nil
	}
	return nil, err
}

func (p *parser) terminal(id string) {
	s := p.symbol(id, 0)
	s.nud = func(p *parser, self *Object) (*Object, error) { return self, nil }
}

// infix declares a left associative infix operator.
func (p *parser) infix(id string, bp int, led ledFunc) *symbol {
	bindingPower := bp
	if bindingPower == 0 {
		bindingPower = operators[id]
	}
	s := p.symbol(id, bindingPower)
	if led == nil {
		led = func(p *parser, self *Object, left *Object) (*Object, error) {
			self.Set("lhs", left)
			rhs, err := p.expression(bindingPower)
			if err != nil {
				return nil, err
			}
			self.Set("rhs", rhs)
			self.Set("type", "binary")
			return self, nil
		}
	}
	s.led = led
	return s
}

// infixr declares a right associative infix operator.
func (p *parser) infixr(id string, bp int, led ledFunc) *symbol {
	s := p.symbol(id, bp)
	s.led = led
	return s
}

// prefix declares a prefix operator.
func (p *parser) prefix(id string, nud nudFunc) *symbol {
	s := p.symbol(id, 0)
	if nud == nil {
		nud = func(p *parser, self *Object) (*Object, error) {
			expression, err := p.expression(70)
			if err != nil {
				return nil, err
			}
			self.Set("expression", expression)
			self.Set("type", "unary")
			return self, nil
		}
	}
	s.nud = nud
	return s
}

// remainingTokens returns the tokens that are left over when the parser
// recovers from an error. A token that cannot be scanned at all is reported,
// as it is by the reference implementation.
func (p *parser) remainingTokens() ([]any, error) {
	var remaining []any
	if p.id(p.node) != "(end)" {
		obj := NewObject()
		obj.Set("type", p.node.Lookup("type"))
		obj.Set("value", p.nodeValue(p.node))
		obj.Set("position", p.node.Lookup("position"))
		remaining = append(remaining, obj)
	}
	for {
		next, err := p.lexer.next(false)
		if err != nil {
			return nil, err
		}
		if next == nil {
			return remaining, nil
		}
		remaining = append(remaining, next.object())
	}
}

// handleError records an error in recovery mode, or reports it.
func (p *parser) handleError(err *Error) (*Object, error) {
	if p.recoverMode {
		remaining, scanErr := p.remainingTokens()
		if scanErr != nil {
			return nil, scanErr
		}
		err.withRemaining(remaining)
		p.errors = append(p.errors, err)
		node := p.newNode(p.table["(error)"])
		node.Set("error", err)
		node.Set("type", "(error)")
		p.node = node
		return node, nil
	}
	return nil, err
}

// advance moves to the next token. When id is given, the current token must
// have that id. The infix flag tells the tokenizer that a '/' in this
// position is a division operator rather than a regular expression.
func (p *parser) advance(id string, infix bool) (*Object, error) {
	if id != "" && p.id(p.node) != id {
		code := "S0202"
		if p.id(p.node) == "(end)" {
			// unexpected end of buffer
			code = "S0203"
		}
		err := p.atNode(newError(code), p.node).withToken(p.nodeValue(p.node)).withValue(id)
		return p.handleError(err)
	}
	nextToken, err := p.lexer.next(infix)
	if err != nil {
		return nil, err
	}
	if nextToken == nil {
		// The end of the expression is marked by the symbol itself rather
		// than by a node that carries it, so the node has the members of a
		// symbol as well as its position.
		node := p.newNode(p.table["(end)"])
		node.Set("value", "(end)")
		node.Set("id", "(end)")
		node.Set("lbp", float64(p.table["(end)"].lbp))
		node.Set("nud", symbolNudValue)
		node.Set("position", float64(p.sourceLength))
		p.node = node
		return node, nil
	}
	value := nextToken.value
	typ := nextToken.typ
	var sym *symbol
	switch typ {
	case "name", "variable":
		sym = p.table["(name)"]
	case "operator":
		text, _ := value.(string)
		sym = p.table[text]
		if sym == nil {
			return p.handleError(newError("S0204").at(nextToken.position).withToken(value))
		}
	case "string", "number", "value":
		sym = p.table["(literal)"]
	case "regex":
		typ = "regex"
		sym = p.table["(regex)"]
	default:
		return p.handleError(newError("S0205").at(nextToken.position).withToken(value))
	}
	node := p.newNode(sym)
	node.Set("value", value)
	node.Set("type", typ)
	node.Set("position", float64(nextToken.position))
	p.node = node
	return node, nil
}

// expression parses an expression with the given right binding power.
func (p *parser) expression(rbp int) (*Object, error) {
	t := p.node
	if _, err := p.advance("", true); err != nil {
		return nil, err
	}
	sym, ok := p.symbols[t]
	if !ok {
		return nil, p.atNode(newError("S0206"), t).withToken(p.nodeValue(t))
	}
	left, err := sym.nud(p, t)
	if err != nil {
		return nil, err
	}
	for rbp < p.lbp(p.node) {
		t = p.node
		if _, err := p.advance("", false); err != nil {
			return nil, err
		}
		sym := p.symbols[t]
		if sym == nil || sym.led == nil {
			return nil, p.atNode(newError("S0206"), t).withToken(p.nodeValue(t))
		}
		left, err = sym.led(p, t, left)
		if err != nil {
			return nil, err
		}
	}
	return left, nil
}

func (p *parser) buildSymbolTable() {
	p.terminal("(end)")
	p.terminal("(name)")
	p.terminal("(literal)")
	p.terminal("(regex)")
	p.symbol(":", 0)
	p.symbol(";", 0)
	p.symbol(",", 0)
	p.symbol(")", 0)
	p.symbol("]", 0)
	p.symbol("}", 0)
	p.symbol("..", 0) // range operator
	p.infix(".", 0, nil)
	p.infix("+", 0, nil)
	p.infix("-", 0, nil)
	p.infix("*", 0, nil)
	p.infix("/", 0, nil)
	p.infix("%", 0, nil)
	p.infix("=", 0, nil)
	p.infix("<", 0, nil)
	p.infix(">", 0, nil)
	p.infix("!=", 0, nil)
	p.infix("<=", 0, nil)
	p.infix(">=", 0, nil)
	p.infix("&", 0, nil)
	p.infix("and", 0, nil)
	p.infix("or", 0, nil)
	p.infix("in", 0, nil)
	p.terminal("and") // the 'keywords' can also be used as terminals (field names)
	p.terminal("or")
	p.terminal("in")
	p.prefix("-", nil)    // unary numeric negation
	p.infix("~>", 0, nil) // function application

	// coalescing operator
	p.infix("??", operators["??"], func(p *parser, self *Object, left *Object) (*Object, error) {
		self.Set("type", "condition")
		condition := NewObject()
		condition.Set("type", "function")
		condition.Set("value", "(")
		procedure := NewObject()
		procedure.Set("type", "variable")
		procedure.Set("value", "exists")
		condition.Set("procedure", procedure)
		condition.Set("arguments", NewArray(cloneNode(left)))
		self.Set("condition", condition)
		self.Set("then", left)
		elseBranch, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		self.Set("else", elseBranch)
		return self, nil
	})

	p.infixr("(error)", 10, func(p *parser, self *Object, left *Object) (*Object, error) {
		self.Set("lhs", left)
		self.Set("error", p.node.Lookup("error"))
		remaining, err := p.remainingTokens()
		if err != nil {
			return nil, err
		}
		self.Set("remaining", NewArray(remaining...))
		self.Set("type", "error")
		return self, nil
	})

	// field wildcard (single level)
	p.prefix("*", func(p *parser, self *Object) (*Object, error) {
		self.Set("type", "wildcard")
		return self, nil
	})

	// descendant wildcard (multi-level)
	p.prefix("**", func(p *parser, self *Object) (*Object, error) {
		self.Set("type", "descendant")
		return self, nil
	})

	// parent operator
	p.prefix("%", func(p *parser, self *Object) (*Object, error) {
		self.Set("type", "parent")
		return self, nil
	})

	// function invocation
	p.infix("(", operators["("], func(p *parser, self *Object, left *Object) (*Object, error) {
		// left is what we are trying to invoke
		self.Set("procedure", left)
		self.Set("type", "function")
		args := NewArray()
		self.Set("arguments", args)
		if p.id(p.node) != ")" {
			for {
				if nodeType(p.node) == "operator" && p.id(p.node) == "?" {
					// partial function application
					self.Set("type", "partial")
					args.Items = append(args.Items, p.node)
					if _, err := p.advance("?", false); err != nil {
						return nil, err
					}
				} else {
					arg, err := p.expression(0)
					if err != nil {
						return nil, err
					}
					args.Items = append(args.Items, arg)
				}
				if p.id(p.node) != "," {
					break
				}
				if _, err := p.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		if _, err := p.advance(")", true); err != nil {
			return nil, err
		}
		// if the name of the function is 'function' or λ, then this is a
		// function definition (lambda function)
		leftValue, _ := left.Lookup("value").(string)
		if nodeType(left) == "name" && (leftValue == "function" || leftValue == "\u03bb") {
			// all of the args must be VARIABLE tokens
			for index, item := range args.Items {
				arg := item.(*Object)
				if nodeType(arg) != "variable" {
					// In recovery mode the error is recorded and the
					// remaining arguments are checked as well.
					if _, err := p.handleError(p.atNode(newError("S0208"), arg).
						withToken(p.nodeValue(arg)).withValue(float64(index + 1))); err != nil {
						return nil, err
					}
				}
			}
			self.Set("type", "lambda")
			// is the next token a '<' - if so, parse the function signature
			if p.id(p.node) == "<" {
				sigPos := p.position(p.node)
				depth := 1
				sig := "<"
				for depth > 0 && p.id(p.node) != "{" && p.id(p.node) != "(end)" {
					tok, err := p.advance("", false)
					if err != nil {
						return nil, err
					}
					switch p.id(tok) {
					case ">":
						depth--
					case "<":
						depth++
					}
					sig += jsToString(tok.Lookup("value"))
				}
				if _, err := p.advance(">", false); err != nil {
					return nil, err
				}
				parsed, err := parseSignature(sig)
				if err != nil {
					sigErr := asError(err)
					if sigErr == nil {
						return nil, err
					}
					// insert the position into this error
					sigErr.at(sigPos + sigErr.Offset)
					return p.handleError(sigErr)
				}
				self.Set("signature", parsed)
			}
			// parse the function body
			if _, err := p.advance("{", false); err != nil {
				return nil, err
			}
			body, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			self.Set("body", body)
			if _, err := p.advance("}", false); err != nil {
				return nil, err
			}
		}
		return self, nil
	})

	// parenthesis - block expression
	p.prefix("(", func(p *parser, self *Object) (*Object, error) {
		expressions := NewArray()
		for p.id(p.node) != ")" {
			expr, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			expressions.Items = append(expressions.Items, expr)
			if p.id(p.node) != ";" {
				break
			}
			if _, err := p.advance(";", false); err != nil {
				return nil, err
			}
		}
		if _, err := p.advance(")", true); err != nil {
			return nil, err
		}
		self.Set("type", "block")
		self.Set("expressions", expressions)
		return self, nil
	})

	// array constructor
	p.prefix("[", func(p *parser, self *Object) (*Object, error) {
		a := NewArray()
		if p.id(p.node) != "]" {
			for {
				item, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				if p.id(p.node) == ".." {
					// range operator
					rangeNode := NewObject()
					rangeNode.Set("type", "binary")
					rangeNode.Set("value", "..")
					rangeNode.Set("position", float64(p.position(p.node)))
					rangeNode.Set("lhs", item)
					if _, err := p.advance("..", false); err != nil {
						return nil, err
					}
					rhs, err := p.expression(0)
					if err != nil {
						return nil, err
					}
					rangeNode.Set("rhs", rhs)
					item = rangeNode
				}
				a.Items = append(a.Items, item)
				if p.id(p.node) != "," {
					break
				}
				if _, err := p.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		if _, err := p.advance("]", true); err != nil {
			return nil, err
		}
		self.Set("expressions", a)
		self.Set("type", "unary")
		return self, nil
	})

	// filter - predicate or array index
	p.infix("[", operators["["], func(p *parser, self *Object, left *Object) (*Object, error) {
		if p.id(p.node) == "]" {
			// empty predicate means maintain singleton arrays in the output
			step := left
			for step != nil && nodeType(step) == "binary" && step.Lookup("value") == "[" {
				step, _ = step.Lookup("lhs").(*Object)
			}
			if step != nil {
				step.Set("keepArray", true)
			}
			if _, err := p.advance("]", false); err != nil {
				return nil, err
			}
			return left, nil
		}
		self.Set("lhs", left)
		rhs, err := p.expression(operators["]"])
		if err != nil {
			return nil, err
		}
		self.Set("rhs", rhs)
		self.Set("type", "binary")
		if _, err := p.advance("]", true); err != nil {
			return nil, err
		}
		return self, nil
	})

	// order-by
	p.infix("^", operators["^"], func(p *parser, self *Object, left *Object) (*Object, error) {
		if _, err := p.advance("(", false); err != nil {
			return nil, err
		}
		terms := NewArray()
		for {
			term := NewObject()
			term.Set("descending", false)
			switch p.id(p.node) {
			case "<":
				// ascending sort
				if _, err := p.advance("<", false); err != nil {
					return nil, err
				}
			case ">":
				// descending sort
				term.Set("descending", true)
				if _, err := p.advance(">", false); err != nil {
					return nil, err
				}
			}
			expr, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			term.Set("expression", expr)
			terms.Items = append(terms.Items, term)
			if p.id(p.node) != "," {
				break
			}
			if _, err := p.advance(",", false); err != nil {
				return nil, err
			}
		}
		if _, err := p.advance(")", false); err != nil {
			return nil, err
		}
		self.Set("lhs", left)
		self.Set("rhs", terms)
		self.Set("type", "binary")
		return self, nil
	})

	objectParser := func(p *parser, self *Object, left *Object, isInfix bool) (*Object, error) {
		a := NewArray()
		if p.id(p.node) != "}" {
			for {
				n, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				if _, err := p.advance(":", false); err != nil {
					return nil, err
				}
				v, err := p.expression(0)
				if err != nil {
					return nil, err
				}
				// holds an array of name/value expression pairs
				a.Items = append(a.Items, NewArray(n, v))
				if p.id(p.node) != "," {
					break
				}
				if _, err := p.advance(",", false); err != nil {
					return nil, err
				}
			}
		}
		if _, err := p.advance("}", true); err != nil {
			return nil, err
		}
		if !isInfix {
			// NUD - unary prefix form
			self.Set("lhs", a)
			self.Set("type", "unary")
		} else {
			// LED - binary infix form
			self.Set("lhs", left)
			self.Set("rhs", a)
			self.Set("type", "binary")
		}
		return self, nil
	}

	// object constructor
	p.prefix("{", func(p *parser, self *Object) (*Object, error) {
		return objectParser(p, self, nil, false)
	})

	// object grouping
	p.infix("{", operators["{"], func(p *parser, self *Object, left *Object) (*Object, error) {
		return objectParser(p, self, left, true)
	})

	// bind variable
	p.infixr(":=", operators[":="], func(p *parser, self *Object, left *Object) (*Object, error) {
		if nodeType(left) != "variable" {
			return p.handleError(p.atNode(newError("S0212"), left).withToken(p.nodeValue(left)))
		}
		self.Set("lhs", left)
		// subtract 1 from the binding power for right associative operators
		rhs, err := p.expression(operators[":="] - 1)
		if err != nil {
			return nil, err
		}
		self.Set("rhs", rhs)
		self.Set("type", "binary")
		return self, nil
	})

	// focus variable bind
	p.infix("@", operators["@"], func(p *parser, self *Object, left *Object) (*Object, error) {
		self.Set("lhs", left)
		rhs, err := p.expression(operators["@"])
		if err != nil {
			return nil, err
		}
		self.Set("rhs", rhs)
		if nodeType(rhs) != "variable" {
			return p.handleError(p.atNode(newError("S0214"), rhs).withToken("@"))
		}
		self.Set("type", "binary")
		return self, nil
	})

	// index (position) variable bind
	p.infix("#", operators["#"], func(p *parser, self *Object, left *Object) (*Object, error) {
		self.Set("lhs", left)
		rhs, err := p.expression(operators["#"])
		if err != nil {
			return nil, err
		}
		self.Set("rhs", rhs)
		if nodeType(rhs) != "variable" {
			return p.handleError(p.atNode(newError("S0214"), rhs).withToken("#"))
		}
		self.Set("type", "binary")
		return self, nil
	})

	// if/then/else ternary operator ?:
	p.infix("?", operators["?"], func(p *parser, self *Object, left *Object) (*Object, error) {
		self.Set("type", "condition")
		self.Set("condition", left)
		then, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		self.Set("then", then)
		if p.id(p.node) == ":" {
			// else condition
			if _, err := p.advance(":", false); err != nil {
				return nil, err
			}
			elseBranch, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			self.Set("else", elseBranch)
		}
		return self, nil
	})

	// elvis/default operator
	p.infix("?:", operators["?:"], func(p *parser, self *Object, left *Object) (*Object, error) {
		self.Set("type", "condition")
		// Deep-clone `left` so the condition and then branches have
		// independent AST nodes. Sharing the same reference causes
		// post-parse processing (e.g. predicate stages, unary minus
		// folding on number literals) to mutate the same node twice,
		// producing wrong results.
		self.Set("condition", cloneNode(left))
		self.Set("then", left)
		elseBranch, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		self.Set("else", elseBranch)
		return self, nil
	})

	// object transformer
	p.prefix("|", func(p *parser, self *Object) (*Object, error) {
		self.Set("type", "transform")
		pattern, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		self.Set("pattern", pattern)
		if _, err := p.advance("|", false); err != nil {
			return nil, err
		}
		update, err := p.expression(0)
		if err != nil {
			return nil, err
		}
		self.Set("update", update)
		if p.id(p.node) == "," {
			if _, err := p.advance(",", false); err != nil {
				return nil, err
			}
			deletion, err := p.expression(0)
			if err != nil {
				return nil, err
			}
			self.Set("delete", deletion)
		}
		if _, err := p.advance("|", false); err != nil {
			return nil, err
		}
		return self, nil
	})
}

// cloneNode returns a deep copy of a node, as a round trip through JSON
// does in the reference implementation.
func cloneNode(n any) any {
	switch v := n.(type) {
	case *Object:
		clone := NewObject()
		for _, key := range v.Keys() {
			item, _ := v.Get(key)
			cloned := cloneNode(item)
			if cloned == nil {
				continue
			}
			clone.Set(key, cloned)
		}
		return clone
	case *Array:
		clone := NewArray()
		for _, item := range v.Items {
			cloned := cloneNode(item)
			if cloned == nil {
				cloned = Null
			}
			clone.Items = append(clone.Items, cloned)
		}
		return clone
	case *signature:
		// A signature survives the round trip as its serialized form.
		clone := NewObject()
		clone.Set("definition", v.definition)
		return clone
	case *regexLiteral:
		return NewObject()
	case *Error:
		return v.object()
	default:
		return v
	}
}

// tailCallOptimize analyses a lambda function to see if it makes a tail
// call. If so, it is replaced by a thunk which is invoked by the trampoline
// loop during function application, so that tail-recursive functions can be
// written without growing the stack.
func tailCallOptimize(expr *Object) *Object {
	switch nodeType(expr) {
	case "function":
		if !expr.Has("predicate") {
			thunk := NewObject()
			thunk.Set("type", "lambda")
			thunk.Set("thunk", true)
			thunk.Set("arguments", NewArray())
			thunk.Set("position", expr.Lookup("position"))
			thunk.Set("body", expr)
			return thunk
		}
	case "condition":
		// analyse both branches
		if then, ok := expr.Lookup("then").(*Object); ok {
			expr.Set("then", tailCallOptimize(then))
		}
		if expr.Has("else") {
			if elseBranch, ok := expr.Lookup("else").(*Object); ok {
				expr.Set("else", tailCallOptimize(elseBranch))
			}
		}
	case "block":
		// only the last expression in the block
		if expressions, ok := expr.Lookup("expressions").(*Array); ok && len(expressions.Items) > 0 {
			last := len(expressions.Items) - 1
			if node, ok := expressions.Items[last].(*Object); ok {
				expressions.Items[last] = tailCallOptimize(node)
			}
		}
	}
	return expr
}

// seekParent walks back through the steps of a path looking for the step
// that the parent operator refers to.
func (p *parser) seekParent(n *Object, slot *Object) (*Object, error) {
	switch nodeType(n) {
	case "name", "wildcard":
		slot.Set("level", float64(intValue(slot.Lookup("level"))-1))
		if intValue(slot.Lookup("level")) == 0 {
			if !n.Has("ancestor") {
				n.Set("ancestor", slot)
			} else {
				// reuse the existing label
				ancestor := n.Lookup("ancestor").(*Object)
				index := intValue(slot.Lookup("index"))
				if index >= 0 && index < len(p.ancestry) {
					p.ancestry[index].Lookup("slot").(*Object).Set("label", ancestor.Lookup("label"))
				}
				n.Set("ancestor", slot)
			}
			n.Set("tuple", true)
		}
	case "parent":
		slot.Set("level", float64(intValue(slot.Lookup("level"))+1))
	case "block":
		// look in last expression in the block
		expressions, _ := n.Lookup("expressions").(*Array)
		if expressions != nil && len(expressions.Items) > 0 {
			n.Set("tuple", true)
			last := expressions.Items[len(expressions.Items)-1].(*Object)
			var err error
			slot, err = p.seekParent(last, slot)
			if err != nil {
				return nil, err
			}
		}
	case "path":
		// last step in path
		n.Set("tuple", true)
		steps := n.Lookup("steps").(*Array)
		index := len(steps.Items) - 1
		var err error
		slot, err = p.seekParent(steps.Items[index].(*Object), slot)
		if err != nil {
			return nil, err
		}
		index--
		for intValue(slot.Lookup("level")) > 0 && index >= 0 {
			// check previous steps
			slot, err = p.seekParent(steps.Items[index].(*Object), slot)
			if err != nil {
				return nil, err
			}
			index--
		}
	default:
		// error - can't derive ancestor
		return nil, p.atNode(newError("S0217").withToken(nodeType(n)), n)
	}
	return slot, nil
}

func pushAncestry(result *Object, value *Object) {
	if value.Has("seekingParent") || nodeType(value) == "parent" {
		slots, _ := value.Lookup("seekingParent").(*Array)
		if slots == nil {
			slots = NewArray()
		}
		if nodeType(value) == "parent" {
			slots.Items = append(slots.Items, value.Lookup("slot"))
		}
		if !result.Has("seekingParent") {
			result.Set("seekingParent", slots)
		} else {
			existing := result.Lookup("seekingParent").(*Array)
			existing.Items = append(existing.Items, slots.Items...)
		}
	}
}

func (p *parser) resolveAncestry(path *Object) error {
	steps := path.Lookup("steps").(*Array)
	index := len(steps.Items) - 1
	laststep := steps.Items[index].(*Object)
	slots, _ := laststep.Lookup("seekingParent").(*Array)
	if slots == nil {
		slots = NewArray()
	}
	if nodeType(laststep) == "parent" {
		slots.Items = append(slots.Items, laststep.Lookup("slot"))
	}
	for _, item := range slots.Items {
		slot := item.(*Object)
		index = len(steps.Items) - 2
		for intValue(slot.Lookup("level")) > 0 {
			if index < 0 {
				if !path.Has("seekingParent") {
					path.Set("seekingParent", NewArray(slot))
				} else {
					existing := path.Lookup("seekingParent").(*Array)
					existing.Items = append(existing.Items, slot)
				}
				break
			}
			// try previous step
			step := steps.Items[index].(*Object)
			index--
			// multiple contiguous steps that bind the focus should be skipped
			for index >= 0 && step.Has("focus") && steps.Items[index].(*Object).Has("focus") {
				step = steps.Items[index].(*Object)
				index--
			}
			var err error
			slot, err = p.seekParent(step, slot)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// processAST is the post-parse stage. Its purpose is to add as much semantic
// value to the parse tree as possible in order to simplify the work of the
// evaluator. This includes flattening the parts of the tree representing
// location paths, converting them to arrays of steps which in turn may
// contain arrays of predicates. Following this, nodes containing '.' and '['
// are eliminated from the tree.
func (p *parser) processAST(expr *Object) (*Object, error) {
	var result *Object
	switch nodeType(expr) {
	case "binary":
		value, _ := expr.Lookup("value").(string)
		switch value {
		case ".":
			lstep, err := p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			if nodeType(lstep) == "path" {
				result = lstep
			} else {
				result = NewObject()
				result.Set("type", "path")
				result.Set("steps", NewArray(lstep))
			}
			if nodeType(lstep) == "parent" {
				result.Set("seekingParent", NewArray(lstep.Lookup("slot")))
			}
			rest, err := p.processAST(expr.Lookup("rhs").(*Object))
			if err != nil {
				return nil, err
			}
			steps := result.Lookup("steps").(*Array)
			if nodeType(rest) == "path" {
				steps.Items = append(steps.Items, rest.Lookup("steps").(*Array).Items...)
			} else {
				if rest.Has("predicate") {
					rest.Set("stages", rest.Lookup("predicate"))
					rest.Delete("predicate")
				}
				steps.Items = append(steps.Items, rest)
			}
			// any steps within a path that are string literals should be
			// changed to 'name'
			for _, item := range steps.Items {
				step := item.(*Object)
				switch nodeType(step) {
				case "number", "value":
					// don't allow steps to be numbers or the values true/false/null
					return nil, p.atNode(newError("S0213"), step).withValue(step.Lookup("value"))
				case "string":
					step.Set("type", "name")
				}
			}
			// any step that signals keeping a singleton array should be
			// flagged on the path
			for _, item := range steps.Items {
				if item.(*Object).Lookup("keepArray") == true {
					result.Set("keepSingletonArray", true)
					break
				}
			}
			// if first step is a path constructor, flag it for special handling
			firststep := steps.Items[0].(*Object)
			if nodeType(firststep) == "unary" && firststep.Lookup("value") == "[" {
				firststep.Set("consarray", true)
			}
			// if the last step is an array constructor, flag it so it doesn't flatten
			laststep := steps.Items[len(steps.Items)-1].(*Object)
			if nodeType(laststep) == "unary" && laststep.Lookup("value") == "[" {
				laststep.Set("consarray", true)
			}
			if err := p.resolveAncestry(result); err != nil {
				return nil, err
			}
		case "[":
			// predicated step
			// LHS is a step or a predicated step
			// RHS is the predicate expr
			var err error
			result, err = p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			step := result
			stageType := "predicate"
			if nodeType(result) == "path" {
				steps := result.Lookup("steps").(*Array)
				step = steps.Items[len(steps.Items)-1].(*Object)
				stageType = "stages"
			}
			if step.Has("group") {
				return nil, p.atNode(newError("S0209"), expr)
			}
			if !step.Has(stageType) {
				step.Set(stageType, NewArray())
			}
			predicate, err := p.processAST(expr.Lookup("rhs").(*Object))
			if err != nil {
				return nil, err
			}
			if predicate.Has("seekingParent") {
				for _, item := range predicate.Lookup("seekingParent").(*Array).Items {
					slot := item.(*Object)
					if intValue(slot.Lookup("level")) == 1 {
						if _, err := p.seekParent(step, slot); err != nil {
							return nil, err
						}
					} else {
						slot.Set("level", float64(intValue(slot.Lookup("level"))-1))
					}
				}
				pushAncestry(step, predicate)
			}
			filter := NewObject()
			filter.Set("type", "filter")
			filter.Set("expr", predicate)
			filter.Set("position", expr.Lookup("position"))
			stages := step.Lookup(stageType).(*Array)
			stages.Items = append(stages.Items, filter)
		case "{":
			// group-by
			// LHS is a step or a predicated step
			// RHS is the object constructor expr
			var err error
			result, err = p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			if result.Has("group") {
				return nil, p.atNode(newError("S0210"), expr)
			}
			// object constructor - process each pair
			pairs := NewArray()
			for _, item := range expr.Lookup("rhs").(*Array).Items {
				pair := item.(*Array)
				key, err := p.processAST(pair.Items[0].(*Object))
				if err != nil {
					return nil, err
				}
				value, err := p.processAST(pair.Items[1].(*Object))
				if err != nil {
					return nil, err
				}
				pairs.Items = append(pairs.Items, NewArray(key, value))
			}
			group := NewObject()
			group.Set("lhs", pairs)
			group.Set("position", expr.Lookup("position"))
			result.Set("group", group)
		case "^":
			// order-by
			// LHS is the array to be ordered
			// RHS defines the terms
			var err error
			result, err = p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			if nodeType(result) != "path" {
				path := NewObject()
				path.Set("type", "path")
				path.Set("steps", NewArray(result))
				result = path
			}
			sortStep := NewObject()
			sortStep.Set("type", "sort")
			sortStep.Set("position", expr.Lookup("position"))
			terms := NewArray()
			for _, item := range expr.Lookup("rhs").(*Array).Items {
				term := item.(*Object)
				expression, err := p.processAST(term.Lookup("expression").(*Object))
				if err != nil {
					return nil, err
				}
				pushAncestry(sortStep, expression)
				processed := NewObject()
				processed.Set("descending", term.Lookup("descending"))
				processed.Set("expression", expression)
				terms.Items = append(terms.Items, processed)
			}
			sortStep.Set("terms", terms)
			steps := result.Lookup("steps").(*Array)
			steps.Items = append(steps.Items, sortStep)
			if err := p.resolveAncestry(result); err != nil {
				return nil, err
			}
		case ":=":
			result = NewObject()
			result.Set("type", "bind")
			result.Set("value", expr.Lookup("value"))
			result.Set("position", expr.Lookup("position"))
			lhs, err := p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("lhs", lhs)
			rhs, err := p.processAST(expr.Lookup("rhs").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("rhs", rhs)
			pushAncestry(result, rhs)
		case "@":
			var err error
			result, err = p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			step := result
			if nodeType(result) == "path" {
				steps := result.Lookup("steps").(*Array)
				step = steps.Items[len(steps.Items)-1].(*Object)
			}
			// throw error if there are any predicates defined at this point
			// at this point the only type of stages can be predicates
			if step.Has("stages") || step.Has("predicate") {
				return nil, p.atNode(newError("S0215"), expr)
			}
			// also throw if this is applied after an 'order-by' clause
			if nodeType(step) == "sort" {
				return nil, p.atNode(newError("S0216"), expr)
			}
			if expr.Lookup("keepArray") == true {
				step.Set("keepArray", true)
			}
			step.Set("focus", expr.Lookup("rhs").(*Object).Lookup("value"))
			step.Set("tuple", true)
		case "#":
			var err error
			result, err = p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			step := result
			if nodeType(result) == "path" {
				steps := result.Lookup("steps").(*Array)
				step = steps.Items[len(steps.Items)-1].(*Object)
			} else {
				path := NewObject()
				path.Set("type", "path")
				path.Set("steps", NewArray(result))
				result = path
				if step.Has("predicate") {
					step.Set("stages", step.Lookup("predicate"))
					step.Delete("predicate")
				}
			}
			if !step.Has("stages") {
				step.Set("index", expr.Lookup("rhs").(*Object).Lookup("value"))
			} else {
				index := NewObject()
				index.Set("type", "index")
				index.Set("value", expr.Lookup("rhs").(*Object).Lookup("value"))
				index.Set("position", expr.Lookup("position"))
				stages := step.Lookup("stages").(*Array)
				stages.Items = append(stages.Items, index)
			}
			step.Set("tuple", true)
		case "~>":
			result = NewObject()
			result.Set("type", "apply")
			result.Set("value", expr.Lookup("value"))
			result.Set("position", expr.Lookup("position"))
			lhs, err := p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("lhs", lhs)
			rhs, err := p.processAST(expr.Lookup("rhs").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("rhs", rhs)
			keepArray := lhs.Lookup("keepArray")
			if !jsTruthy(keepArray) {
				keepArray = rhs.Lookup("keepArray")
			}
			result.Set("keepArray", keepArray)
		default:
			result = NewObject()
			result.Set("type", expr.Lookup("type"))
			result.Set("value", expr.Lookup("value"))
			result.Set("position", expr.Lookup("position"))
			lhs, err := p.processAST(expr.Lookup("lhs").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("lhs", lhs)
			rhs, err := p.processAST(expr.Lookup("rhs").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("rhs", rhs)
			pushAncestry(result, lhs)
			pushAncestry(result, rhs)
		}
	case "unary":
		result = NewObject()
		result.Set("type", expr.Lookup("type"))
		result.Set("value", expr.Lookup("value"))
		result.Set("position", expr.Lookup("position"))
		switch expr.Lookup("value") {
		case "[":
			// array constructor - process each item
			expressions := NewArray()
			for _, item := range expr.Lookup("expressions").(*Array).Items {
				value, err := p.processAST(item.(*Object))
				if err != nil {
					return nil, err
				}
				pushAncestry(result, value)
				expressions.Items = append(expressions.Items, value)
			}
			result.Set("expressions", expressions)
		case "{":
			// object constructor - process each pair
			pairs := NewArray()
			for _, item := range expr.Lookup("lhs").(*Array).Items {
				pair := item.(*Array)
				key, err := p.processAST(pair.Items[0].(*Object))
				if err != nil {
					return nil, err
				}
				pushAncestry(result, key)
				value, err := p.processAST(pair.Items[1].(*Object))
				if err != nil {
					return nil, err
				}
				pushAncestry(result, value)
				pairs.Items = append(pairs.Items, NewArray(key, value))
			}
			result.Set("lhs", pairs)
		default:
			// all other unary expressions - just process the expression
			expression, err := p.processAST(expr.Lookup("expression").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("expression", expression)
			// if unary minus on a number, then pre-process
			if expr.Lookup("value") == "-" && nodeType(expression) == "number" {
				result = expression
				result.Set("value", -expression.Lookup("value").(float64))
			} else {
				pushAncestry(result, expression)
			}
		}
	case "function", "partial":
		result = NewObject()
		result.Set("type", expr.Lookup("type"))
		result.Set("name", expr.Lookup("name"))
		result.Set("value", expr.Lookup("value"))
		result.Set("position", expr.Lookup("position"))
		args := NewArray()
		for _, item := range expr.Lookup("arguments").(*Array).Items {
			argAST, err := p.processAST(item.(*Object))
			if err != nil {
				return nil, err
			}
			pushAncestry(result, argAST)
			args.Items = append(args.Items, argAST)
		}
		result.Set("arguments", args)
		procedure, err := p.processAST(expr.Lookup("procedure").(*Object))
		if err != nil {
			return nil, err
		}
		result.Set("procedure", procedure)
	case "lambda":
		result = NewObject()
		result.Set("type", expr.Lookup("type"))
		result.Set("arguments", expr.Lookup("arguments"))
		result.Set("signature", expr.Lookup("signature"))
		result.Set("position", expr.Lookup("position"))
		body, err := p.processAST(expr.Lookup("body").(*Object))
		if err != nil {
			return nil, err
		}
		result.Set("body", tailCallOptimize(body))
	case "condition":
		result = NewObject()
		result.Set("type", expr.Lookup("type"))
		result.Set("position", expr.Lookup("position"))
		condition, err := p.processAST(expr.Lookup("condition").(*Object))
		if err != nil {
			return nil, err
		}
		result.Set("condition", condition)
		pushAncestry(result, condition)
		then, err := p.processAST(expr.Lookup("then").(*Object))
		if err != nil {
			return nil, err
		}
		result.Set("then", then)
		pushAncestry(result, then)
		if expr.Has("else") {
			elseBranch, err := p.processAST(expr.Lookup("else").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("else", elseBranch)
			pushAncestry(result, elseBranch)
		}
	case "transform":
		result = NewObject()
		result.Set("type", expr.Lookup("type"))
		result.Set("position", expr.Lookup("position"))
		pattern, err := p.processAST(expr.Lookup("pattern").(*Object))
		if err != nil {
			return nil, err
		}
		result.Set("pattern", pattern)
		update, err := p.processAST(expr.Lookup("update").(*Object))
		if err != nil {
			return nil, err
		}
		result.Set("update", update)
		if expr.Has("delete") {
			deletion, err := p.processAST(expr.Lookup("delete").(*Object))
			if err != nil {
				return nil, err
			}
			result.Set("delete", deletion)
		}
	case "block":
		result = NewObject()
		result.Set("type", expr.Lookup("type"))
		result.Set("position", expr.Lookup("position"))
		// array of expressions - process each one
		expressions := NewArray()
		for _, item := range expr.Lookup("expressions").(*Array).Items {
			part, err := p.processAST(item.(*Object))
			if err != nil {
				return nil, err
			}
			pushAncestry(result, part)
			if part.Lookup("consarray") == true {
				result.Set("consarray", true)
			} else if nodeType(part) == "path" {
				steps := part.Lookup("steps").(*Array)
				if len(steps.Items) > 0 && steps.Items[0].(*Object).Lookup("consarray") == true {
					result.Set("consarray", true)
				}
			}
			expressions.Items = append(expressions.Items, part)
		}
		result.Set("expressions", expressions)
	case "name":
		result = NewObject()
		result.Set("type", "path")
		result.Set("steps", NewArray(expr))
		if expr.Lookup("keepArray") == true {
			result.Set("keepSingletonArray", true)
		}
	case "parent":
		result = NewObject()
		result.Set("type", "parent")
		slot := NewObject()
		slot.Set("label", "!"+strconv.Itoa(p.ancestorLabel))
		p.ancestorLabel++
		slot.Set("level", float64(1))
		slot.Set("index", float64(p.ancestorIndex))
		p.ancestorIndex++
		result.Set("slot", slot)
		p.ancestry = append(p.ancestry, result)
	case "string", "number", "value", "wildcard", "descendant", "variable", "regex":
		result = expr
	case "operator":
		// the tokens 'and' and 'or' might have been used as a name rather
		// than an operator
		value, _ := expr.Lookup("value").(string)
		switch {
		case value == "and" || value == "or" || value == "in":
			expr.Set("type", "name")
			var err error
			result, err = p.processAST(expr)
			if err != nil {
				return nil, err
			}
		case value == "?":
			// partial application
			result = expr
		default:
			return nil, p.atNode(newError("S0201"), expr).withToken(p.nodeValue(expr))
		}
	case "error":
		result = expr
		if lhs, ok := expr.Lookup("lhs").(*Object); ok {
			var err error
			result, err = p.processAST(lhs)
			if err != nil {
				return nil, err
			}
		}
	default:
		code := "S0206"
		if p.id(expr) == "(end)" {
			code = "S0207"
		}
		err := p.atNode(newError(code), expr).withToken(p.nodeValue(expr))
		if p.recoverMode {
			p.errors = append(p.errors, err)
			result = NewObject()
			result.Set("type", "error")
			result.Set("error", err)
			return result, nil
		}
		return nil, err
	}
	if expr.Lookup("keepArray") == true {
		result.Set("keepArray", true)
	}
	return result, nil
}
