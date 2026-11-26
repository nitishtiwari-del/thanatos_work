// The page template program, ported from chameleon/zpt/program.py,
// chameleon/program.py and chameleon/nodes.py.
// Modified for the Go implementation: 2026-11-01.

package chameleon

import (
	"regexp"
	"strings"

	"github.com/malthe/chameleon/internal/py"
)

// Markers bound to the "default" name and used by tal:switch.
var (
	defaultMarker = &py.Marker{Name: "DEFAULT"}
	cancelMarker  = &py.Marker{Name: "CANCEL"}
)

// ---------------------------------------------------------------------------
// program nodes

type node interface{}

type nText struct{ value *Token }

type nSequence struct{ items []node }

type nElement struct {
	start   node
	end     node
	content node
}

type nStart struct {
	name       *Token
	prefix     *Token
	suffix     *Token
	attributes node
}

type nEnd struct {
	name   *Token
	space  *Token
	prefix *Token
	suffix *Token
}

type nAttribute struct {
	name       *Token
	expression node
	quote      string
	eq         string
	space      *Token
	def        *Token
	hasDef     bool
	filters    *[]node
}

type nDictAttributes struct {
	expression node
	charEscape []string
	quote      string
	exclude    map[string]bool
	boolNames  map[string]bool
}

type nContent struct {
	expression node
	charEscape []string
	translate  bool
}

// nValue is an expression evaluated for its value.
type nValue struct {
	value  *Token
	def    *Token
	hasDef bool
	marker py.Value
}

// nSubstitution is an expression evaluated for text output.
type nSubstitution struct {
	value        *Token
	charEscape   []string
	def          *Token
	hasDef       bool
	marker       py.Value
	literalFalse bool
}

type nBoolean struct {
	value  *Token
	s      string
	def    *Token
	hasDef bool
	marker py.Value
}

type nNegate struct{ value node }

type nCondition struct {
	expression node
	body       node
	orelse     node
	hasOrelse  bool
}

type nBinOp struct {
	left  node
	op    string
	right node
}

type nAnd struct{ expressions []node }

type nOr struct{ expressions []node }

type nCache struct {
	expressions []node
	body        node
}

type nCancel struct {
	expressions []node
	body        node
	value       node
}

type nAssignment struct {
	names      []string
	nameTokens []*Token
	expression node
	local      bool
}

type nAlias struct {
	name       string
	expression node
}

type nDefine struct {
	assignments []node
	body        node
}

type nRepeat struct {
	names      []string
	nameTokens []*Token
	expression node
	local      bool
	whitespace string
	body       node
}

type nMacro struct {
	name    string
	hasName bool
	body    node
}

type nInterpolation struct {
	value          node
	bracesRequired bool
	translation    bool
}

type nReplace struct {
	value node
	s     string
}

type nTranslate struct {
	msgid    *Token
	hasMsgid bool
	body     node
}

type nName struct {
	name *Token
	body node
}

type nDomain struct {
	name *Token
	body node
}

type nTarget struct {
	expression node
	body       node
}

type nTxContext struct {
	name *Token
	body node
}

type nOnError struct {
	fallback node
	name     string
	body     node
}

type nUseInternalMacro struct{ name string }

type nUseExternalMacro struct {
	expression node
	slots      []*nFillSlot
	extend     bool
}

type nFillSlot struct {
	name *Token
	body node
}

type nDefineSlot struct {
	name *Token
	body node
}

type nCodeBlock struct{ source *Token }

// nStatic is a constant value computed at compile time.
type nStatic struct{ value py.Value }

// nConst is a constant string, the equivalent of ast.Constant(text).
type nConst struct{ s string }

// nMarker is the default marker expression.
type nMarker struct{ value py.Value }

// nTargetAlias aliases "default" to the target_language variable.
type nNameRef struct{ name string }

// ---------------------------------------------------------------------------
// program

var reTrim = regexp.MustCompile(`(?m)($\s+|\s+^)`)

type macroEntry struct {
	name string
	body node
}

// macroProgram is chameleon.zpt.program.MacroProgram.
type macroProgram struct {
	body []node

	switches      []node
	useMacro      [][]*nFillSlot
	interpolation []bool
	macroList     []macroEntry
	macroIndex    map[string]int

	whitespace string
	last       *Token
	lastNil    bool

	escape                     bool
	booleanAttributes          map[string]bool
	implicitI18NAttributes     map[string]bool
	implicitI18NTranslate      bool
	trimAttributeSpace         bool
	enableDataAttributes       bool
	enableCommentInterpolation bool
	restrictedNamespace        bool
	mode                       string
	filename                   string
}

var dropNS = map[string]bool{nsTAL: true, nsMETAL: true, nsI18N: true, nsMETA: true}

var defaultNamespaces = map[string]string{
	"xmlns": nsXMLNS,
	"xml":   nsXML,
	"tal":   nsTAL,
	"metal": nsMETAL,
	"i18n":  nsI18N,
	"meta":  nsMETA,
}

func newMacroProgram(source, mode, filename string, opts *programOptions) (*macroProgram, error) {
	p := &macroProgram{
		switches:                   nil,
		interpolation:              []bool{true},
		macroIndex:                 map[string]int{},
		whitespace:                 "\n",
		last:                       NewToken(""),
		escape:                     opts.escape,
		booleanAttributes:          opts.booleanAttributes,
		implicitI18NAttributes:     opts.implicitI18NAttributes,
		implicitI18NTranslate:      opts.implicitI18NTranslate,
		trimAttributeSpace:         opts.trimAttributeSpace,
		enableDataAttributes:       opts.enableDataAttributes,
		enableCommentInterpolation: opts.enableCommentInterpolation,
		restrictedNamespace:        opts.restrictedNamespace,
		mode:                       mode,
		filename:                   filename,
	}
	var tokens []*Token
	if mode == "text" {
		tokens = iterText(source, filename)
	} else {
		tokens = iterXML(source, filename)
	}
	parser := newElementParser(tokens, defaultNamespaces, p.restrictedNamespace)
	events, err := parser.parseAll()
	if err != nil {
		return nil, err
	}
	for _, ev := range events {
		n, err := p.visit(ev)
		if err != nil {
			return nil, err
		}
		if n != nil {
			p.body = append(p.body, n)
		}
	}
	return p, nil
}

type programOptions struct {
	escape                     bool
	booleanAttributes          map[string]bool
	implicitI18NAttributes     map[string]bool
	implicitI18NTranslate      bool
	trimAttributeSpace         bool
	enableDataAttributes       bool
	enableCommentInterpolation bool
	restrictedNamespace        bool
}

// macros returns the macro definitions, with the main program last.
func (p *macroProgram) macros() []nMacro {
	out := make([]nMacro, 0, len(p.macroList)+1)
	for _, m := range p.macroList {
		out = append(out, nMacro{name: m.name, hasName: true, body: m.body})
	}
	out = append(out, nMacro{body: &nSequence{items: p.body}})
	return out
}

func (p *macroProgram) visit(ev *pevent) (node, error) {
	switch ev.kind {
	case "element":
		return p.visitElement(ev.start, ev.end, ev.children)
	case "start_tag":
		return p.visitElement(ev.start, nil, nil)
	case "text":
		return p.visitText(ev.token)
	case "comment":
		return p.visitComment(ev.token)
	case "cdata":
		return p.visitCData(ev.token)
	case "processing_instruction":
		return p.visitProcessingInstruction(ev.pi)
	default:
		return &nText{value: ev.token}, nil
	}
}

func (p *macroProgram) charEscape() []string {
	if p.escape {
		return []string{"&", "<", ">"}
	}
	return nil
}

func (p *macroProgram) visitText(tok *Token) (node, error) {
	p.last = tok
	p.lastNil = false
	translation := p.implicitI18NTranslate
	if p.interpolation[len(p.interpolation)-1] && strings.Contains(tok.text, "${") {
		expr := &nSubstitution{value: tok, charEscape: p.charEscape(), literalFalse: true}
		return &nInterpolation{value: expr, bracesRequired: true, translation: translation}, nil
	}
	tok = tok.Replace("$$", "$")
	if !translation {
		return &nText{value: tok}, nil
	}
	prefix, text, suffix, ok := splitSurroundingSpace(tok.text)
	if !ok {
		return &nText{value: tok}, nil
	}
	normalized := regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	ntok := NewToken(normalized)
	return &nSequence{items: []node{
		&nText{value: NewToken(prefix)},
		&nTranslate{msgid: ntok, hasMsgid: true, body: &nText{value: ntok}},
		&nText{value: NewToken(suffix)},
	}}, nil
}

// splitSurroundingSpace implements re.search(r'(\s*)(.*\S)(\s*)', s, DOTALL).
func splitSurroundingSpace(s string) (string, string, string, bool) {
	rs := []rune(s)
	// Find the first match: the regex is unanchored, (\s*) is greedy, then
	// (.*\S) requires at least one non-space character.
	for start := 0; start < len(rs); start++ {
		i := start
		for i < len(rs) && isPySpace(rs[i]) {
			i++
		}
		// (.*\S): greedy up to the last non-space character.
		last := -1
		for j := len(rs) - 1; j >= i; j-- {
			if !isPySpace(rs[j]) {
				last = j
				break
			}
		}
		if last < 0 {
			// No non-space character at or after i; the match fails for this
			// starting position, and for every later one too.
			return "", "", "", false
		}
		return string(rs[start:i]), string(rs[i : last+1]), string(rs[last+1:]), true
	}
	return "", "", "", false
}

func (p *macroProgram) visitComment(tok *Token) (node, error) {
	if strings.HasPrefix(tok.text, "<!--!") {
		return nil, nil
	}
	if !p.enableCommentInterpolation {
		return &nText{value: tok}, nil
	}
	if strings.HasPrefix(tok.text, "<!--?") {
		return &nText{value: NewToken("<!--" + strings.TrimLeft(tok.text, "<!-?"))}, nil
	}
	if !p.interpolation[len(p.interpolation)-1] || !strings.Contains(tok.text, "${") {
		return &nText{value: tok}, nil
	}
	rs := []rune(tok.text)
	expr := &nSubstitution{
		value:        runeSlice(tok, 4, len(rs)-3),
		charEscape:   p.charEscape(),
		literalFalse: true,
	}
	return &nSequence{items: []node{
		&nText{value: runeSlice(tok, 0, 4)},
		&nInterpolation{value: expr, bracesRequired: true},
		&nText{value: runeSlice(tok, len(rs)-3, len(rs))},
	}}, nil
}

func (p *macroProgram) visitCData(tok *Token) (node, error) {
	if !p.interpolation[len(p.interpolation)-1] || !strings.Contains(tok.text, "${") {
		return &nText{value: tok}, nil
	}
	expr := &nSubstitution{value: tok, literalFalse: true}
	return &nInterpolation{value: expr, bracesRequired: true}, nil
}

func (p *macroProgram) visitProcessingInstruction(pi map[string]*Token) (node, error) {
	if pi["name"].text != "python" {
		text := "<?" + pi["name"].text + pi["text"].text + "?>"
		return p.visitText(pi["name"].WithText(text))
	}
	return &nCodeBlock{source: pi["text"]}, nil
}

func (p *macroProgram) maybeTrim(tok *Token) *Token {
	if tok == nil {
		return nil
	}
	if p.trimAttributeSpace {
		return tok.WithText(reTrim.ReplaceAllString(tok.text, " "))
	}
	return tok
}

func validateAttributes(ns *nsAttrs, namespace string, whitelist map[string]bool) error {
	for _, k := range ns.Keys() {
		if k.ns == namespace && !whitelist[k.name] {
			return newCompilationError("Bad attribute for namespace '"+k.ns+"'",
				NewToken(k.name))
		}
	}
	return nil
}

func convertDataAttributes(ns *nsAttrs, attrs []*attrNode, namespaces map[string]string) []*attrNode {
	out := make([]*attrNode, 0, len(attrs))
	for _, a := range attrs {
		name := a.name.text
		if strings.HasPrefix(name, "data-") {
			rest := name[5:]
			if strings.Contains(rest, "-") {
				parts := strings.SplitN(rest, "-", 2)
				prefix, local := parts[0], parts[1]
				if uri, ok := namespaces[prefix]; ok {
					ns.Set(uri, local, a.value)
					continue
				}
				ns.Set(namespaces[prefix], local, a.value)
				continue
			}
		}
		out = append(out, a)
	}
	return out
}

func (p *macroProgram) visitElement(start *tagNode, end *tagNode, children []*pevent) (node, error) {
	ns := start.ns
	attrs := start.attrs

	if p.enableDataAttributes {
		attrs = convertDataAttributes(ns, attrs, start.nsMap)
	}

	for _, k := range ns.Keys() {
		if k.ns == nsTAL || k.ns == nsMETAL {
			v, _ := ns.Get(k.ns, k.name)
			ns.Set(k.ns, k.name, decodeHTMLEntitiesToken(v))
		}
	}

	if err := validateAttributes(ns, nsTAL, talWhitelist); err != nil {
		return nil, err
	}
	if err := validateAttributes(ns, nsMETAL, metalWhitelist); err != nil {
		return nil, err
	}
	if err := validateAttributes(ns, nsI18N, i18nWhitelist); err != nil {
		return nil, err
	}
	if err := p.checkAttributes(start.namespace, ns); err != nil {
		return nil, err
	}

	if !p.lastNil {
		tail := p.last.text
		if i := strings.LastIndex(tail, "\n"); i >= 0 {
			tail = tail[i+1:]
		}
		p.whitespace = "\n" + strings.Repeat(" ", utf8Len(tail))
	}
	whitespace := p.whitespace

	var switchNode node
	if clause, ok := ns.Get(nsTAL, "switch"); ok {
		switchNode = &nValue{value: clause}
	}
	p.switches = append(p.switches, switchNode)

	var body []node
	bodySeq := &nSequence{}

	var inner node
	var staticAttributes py.Value
	var attributes []node
	var endTag node
	var startTag node
	omitTrue := false
	var omitExpr node
	useMacro, hasUseMacro := ns.Get(nsMETAL, "use-macro")
	extendMacro, hasExtendMacro := ns.Get(nsMETAL, "extend-macro")
	useMacroTruthy := hasUseMacro && useMacro.text != ""
	extendMacroTruthy := hasExtendMacro && extendMacro.text != ""
	useMacroActive := useMacroTruthy || extendMacroTruthy
	myMacroIndex := -1

	if useMacroActive {
		omitTrue = true
		p.useMacro = append(p.useMacro, []*nFillSlot{})
		myMacroIndex = len(p.useMacro) - 1
		var macroName *Token
		var um node
		if useMacroTruthy {
			um = &nUseExternalMacro{
				expression: &nValue{value: useMacro},
				extend:     false,
			}
			macroName = useMacro
		} else {
			um = &nUseExternalMacro{
				expression: &nValue{value: extendMacro},
				extend:     true,
			}
			macroName = extendMacro
		}
		parts := strings.Split(macroName.text, "/")
		short := parts[len(parts)-1]
		inner = &nDefine{
			assignments: []node{&nAssignment{
				names:      []string{"macroname"},
				nameTokens: []*Token{NewToken("macroname")},
				expression: &nStatic{value: py.NewStr(short)},
				local:      true,
			}},
			body: um,
		}
	} else {
		var content node = bodySeq

		if clause, ok := ns.Get(nsTAL, "content"); ok {
			key, value, err := parseSubstitution(clause)
			if err != nil {
				return nil, err
			}
			translate := false
			if t, ok := ns.Get(nsI18N, "translate"); ok && t.text == "" {
				translate = true
			}
			content = p.makeContentNode(value, content, key, translate)
			if end == nil {
				start.suffix = NewToken(">")
				start.hasSuffix = true
				end = &tagNode{
					prefix: NewToken("</"),
					name:   start.name,
					space:  NewToken(""),
					suffix: NewToken(">"),
				}
			}
		}

		if clause, ok := ns.Get(nsI18N, "translate"); ok {
			dynamic := false
			if v, ok := ns.Get(nsTAL, "content"); ok && v.text != "" {
				dynamic = true
			}
			if v, ok := ns.Get(nsTAL, "replace"); ok && v.text != "" {
				dynamic = true
			}
			if !dynamic {
				content = &nTranslate{msgid: clause, hasMsgid: clause.text != "", body: content}
			}
		}

		var talAttributes []talAttr
		if clause, ok := ns.Get(nsTAL, "attributes"); ok {
			var err error
			talAttributes, err = parseAttributes(clause)
			if err != nil {
				return nil, err
			}
		}

		i18nAttributes := newOrderedStrMap()
		if clause, ok := ns.Get(nsI18N, "attributes"); ok {
			var err error
			i18nAttributes, err = parseI18NAttributes(clause, true)
			if err != nil {
				return nil, err
			}
		}

		prepared := prepareAttributes(attrs, talAttributes, i18nAttributes, ns, dropNS)
		staticAttributes = p.createStaticAttributes(prepared)
		var filtering []node
		var err error
		attributes, filtering, err = p.createAttributesNodes(prepared, i18nAttributes)
		if err != nil {
			return nil, err
		}

		var attrNodes node = &nSequence{items: attributes}
		if len(filtering) > 0 {
			attrNodes = &nCache{expressions: filtering, body: attrNodes}
		}

		startTag = &nStart{
			name:       start.name,
			prefix:     p.maybeTrim(start.prefix),
			suffix:     p.maybeTrim(start.suffix),
			attributes: attrNodes,
		}
		if end != nil {
			endTag = &nEnd{
				name:   end.name,
				space:  end.space,
				prefix: p.maybeTrim(end.prefix),
				suffix: p.maybeTrim(end.suffix),
			}
		}

		if clause, ok := ns.Get(nsTAL, "omit-tag"); ok {
			c := clause.Strip()
			if c.text == "" {
				omitTrue = true
			} else {
				expr := &nNegate{value: &nValue{value: c}}
				omitExpr = expr
				startTag = &nCondition{expression: expr, body: startTag}
				if endTag != nil {
					endTag = &nCondition{expression: expr, body: endTag}
				}
			}
		}

		if omitTrue || dropNS[start.namespace] {
			inner = content
		} else {
			inner = &nElement{start: startTag, end: endTag, content: content}
			if omitExpr != nil {
				inner = &nCache{expressions: []node{omitExpr}, body: inner}
			}
		}

		if clause, ok := ns.Get(nsTAL, "replace"); ok {
			key, value, err := parseSubstitution(clause)
			if err != nil {
				return nil, err
			}
			translate := false
			if t, ok := ns.Get(nsI18N, "translate"); ok && t.text == "" {
				translate = true
			}
			inner = p.makeContentNode(value, inner, key, translate)
		}
	}

	// metal:define-slot
	defineSlot := func(n node) node { return n }
	if clause, ok := ns.Get(nsMETAL, "define-slot"); ok {
		c := clause
		defineSlot = func(n node) node { return &nDefineSlot{name: c, body: n} }
	}

	// tal:define
	var assignments []node
	if clause, ok := ns.Get(nsTAL, "define"); ok {
		defines, err := parseDefines(clause)
		if err != nil {
			return nil, err
		}
		for _, d := range defines {
			toks := make([]*Token, len(d.names))
			for i := range d.names {
				toks[i] = clause.WithText(d.names[i])
			}
			assignments = append(assignments, &nAssignment{
				names:      d.names,
				nameTokens: toks,
				expression: &nValue{value: d.expr},
				local:      d.context == "local",
			})
		}
	}
	attrsValue := staticAttributes
	if attrsValue == nil {
		attrsValue = py.NewEmptyDict()
	}
	assignments = append([]node{&nAlias{
		name:       "attrs",
		expression: &nStatic{value: attrsValue},
	}}, assignments...)
	define := func(n node) node {
		return &nDefine{assignments: assignments, body: n}
	}

	// tal:case
	caseWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsTAL, "case"); ok {
		value := &nValue{value: clause}
		var sw node
		for i := len(p.switches) - 1; i >= 0; i-- {
			if p.switches[i] != nil {
				sw = p.switches[i]
				break
			}
		}
		if sw == nil {
			return nil, newLanguageError(
				"Must define switch on a parent element.", clause)
		}
		caseWrap = func(n node) node {
			return &nDefine{
				assignments: []node{&nAlias{
					name:       "default",
					expression: &nMarker{value: defaultMarker},
				}},
				body: &nCondition{
					expression: &nAnd{expressions: []node{
						&nBinOp{left: sw, op: "is not", right: &nMarker{value: cancelMarker}},
						&nOr{expressions: []node{
							&nBinOp{left: value, op: "==", right: sw},
							&nBinOp{left: value, op: "==", right: &nMarker{value: defaultMarker}},
						}},
					}},
					body: &nCancel{
						expressions: []node{sw},
						body:        n,
						value:       &nMarker{value: cancelMarker},
					},
				},
			}
		}
	}

	// tal:repeat
	repeatWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsTAL, "repeat"); ok {
		defines, err := parseDefines(clause)
		if err != nil {
			return nil, err
		}
		if len(defines) != 1 {
			return nil, newLanguageError("Invalid repeat syntax.", clause)
		}
		d := defines[0]
		expression := &nValue{value: d.expr}
		if start.namespace == nsTAL {
			p.lastNil = true
			p.whitespace = strings.TrimLeft(whitespace, "\n")
			whitespace = ""
		}
		names := d.names
		toks := make([]*Token, len(names))
		for i := range names {
			toks[i] = clause.WithText(names[i])
		}
		local := d.context == "local"
		ws := whitespace
		repeatWrap = func(n node) node {
			return &nRepeat{
				names:      names,
				nameTokens: toks,
				expression: expression,
				local:      local,
				whitespace: ws,
				body:       n,
			}
		}
	}

	// tal:condition
	conditionWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsTAL, "condition"); ok {
		expr := &nValue{value: clause}
		conditionWrap = func(n node) node {
			return &nCondition{expression: expr, body: n}
		}
	}

	// tal:switch
	switchWrap := func(n node) node { return n }
	if switchNode != nil {
		switchWrap = func(n node) node {
			return &nCache{expressions: []node{switchNode}, body: n}
		}
	}

	// i18n:domain
	domainWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsI18N, "domain"); ok {
		c := clause
		domainWrap = func(n node) node { return &nDomain{name: c, body: n} }
	}

	// i18n:context
	contextWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsI18N, "context"); ok {
		c := clause
		contextWrap = func(n node) node { return &nTxContext{name: c, body: n} }
	}

	// i18n:target
	targetWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsI18N, "target"); ok {
		c := clause
		targetWrap = func(n node) node {
			return &nDefine{
				assignments: []node{&nAlias{
					name:       "default",
					expression: &nNameRef{name: "target_language"},
				}},
				body: &nTarget{expression: &nValue{value: c}, body: n},
			}
		}
	}

	// i18n:name
	nameWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsI18N, "name"); ok {
		if strings.TrimSpace(clause.text) != "" {
			c := clause
			nameWrap = func(n node) node { return &nName{name: c, body: n} }
		}
	}

	slot := wrapNode(inner, defineSlot, define, caseWrap, conditionWrap,
		repeatWrap, switchWrap, domainWrap, contextWrap, targetWrap)

	// metal:fill-slot
	if clause, ok := ns.Get(nsMETAL, "fill-slot"); ok {
		if strings.TrimSpace(clause.text) == "" {
			return nil, newLanguageError(
				"Must provide a non-trivial string for metal:fill-slot.", clause)
		}
		offset := 1
		if useMacroActive {
			offset = 2
		}
		index := len(p.useMacro) - offset
		if index < 0 {
			return nil, newLanguageError(
				"Cannot use metal:fill-slot without metal:use-macro.", clause)
		}
		p.useMacro[index] = append(p.useMacro[index], &nFillSlot{name: clause, body: slot})
	}

	// metal:define-macro
	if clause, ok := ns.Get(nsMETAL, "define-macro"); ok {
		if v, ok := ns.Get(nsMETAL, "fill-slot"); ok && v != nil {
			return nil, newLanguageError(
				"Can't have 'fill-slot' and 'define-macro' on the same element.",
				clause)
		}
		name := clause.text
		if i, ok := p.macroIndex[name]; ok {
			p.macroList[i].body = slot
		} else {
			p.macroIndex[name] = len(p.macroList)
			p.macroList = append(p.macroList, macroEntry{name: name, body: slot})
		}
		slot = &nUseInternalMacro{name: name}
	}

	slot = wrapNode(slot, nameWrap)

	// tal:on-error
	onErrorWrap := func(n node) node { return n }
	if clause, ok := ns.Get(nsTAL, "on-error"); ok {
		key, value, err := parseSubstitution(clause)
		if err != nil {
			return nil, err
		}
		translate := false
		if t, ok := ns.Get(nsI18N, "translate"); ok && t.text == "" {
			translate = true
		}
		fallback := p.makeContentNode(value, nil, key, translate)
		if !omitTrue && omitExpr == nil && !dropNS[start.namespace] {
			var staticAttrs []node
			for _, a := range attributes {
				if at, ok := a.(*nAttribute); ok {
					if _, isConst := at.expression.(*nConst); isConst {
						staticAttrs = append(staticAttrs, at)
					}
				}
			}
			st := &nStart{
				name:       start.name,
				prefix:     p.maybeTrim(start.prefix),
				suffix:     p.maybeTrim(start.suffix),
				attributes: &nSequence{items: staticAttrs},
			}
			et := endTag
			if et == nil {
				st.suffix = NewToken(">")
				et = &nEnd{
					name:   st.name,
					space:  NewToken(""),
					prefix: NewToken("</"),
					suffix: NewToken(">"),
				}
			}
			fallback = &nElement{start: st, end: et, content: fallback}
		}
		fb := fallback
		onErrorWrap = func(n node) node {
			return &nOnError{fallback: fb, name: "error", body: n}
		}
	}

	interpolation := p.interpolation[len(p.interpolation)-1]
	if clause, ok := ns.Get(nsMETA, "interpolation"); ok {
		switch clause.text {
		case "false", "off":
			interpolation = false
		case "true", "on":
			interpolation = true
		default:
			return nil, newLanguageError("Bad interpolation setting.", clause)
		}
	}
	p.interpolation = append(p.interpolation, interpolation)

	for _, child := range children {
		n, err := p.visit(child)
		if err != nil {
			return nil, err
		}
		if n != nil {
			body = append(body, n)
		}
	}
	bodySeq.items = body

	p.switches = p.switches[:len(p.switches)-1]
	p.interpolation = p.interpolation[:len(p.interpolation)-1]

	if useMacroActive {
		// Collect the slots gathered by nested fill-slot elements. The
		// original only pops the stack for "use-macro", not "extend-macro".
		assignSlots(inner, p.useMacro[myMacroIndex])
		if useMacroTruthy {
			p.useMacro = p.useMacro[:len(p.useMacro)-1]
		}
	}

	return wrapNode(slot, onErrorWrap), nil
}

// assignSlots attaches the collected fill-slot nodes to the macro use node.
func assignSlots(n node, slots []*nFillSlot) {
	switch t := n.(type) {
	case *nDefine:
		assignSlots(t.body, slots)
	case *nUseExternalMacro:
		t.slots = slots
	}
}

func wrapNode(n node, wrappers ...func(node) node) node {
	for i := len(wrappers) - 1; i >= 0; i-- {
		n = wrappers[i](n)
	}
	return n
}

func (p *macroProgram) checkAttributes(namespace string, ns *nsAttrs) error {
	if dropNS[namespace] {
		if v, ok := ns.Get(nsTAL, "attributes"); ok && v.text != "" {
			return newLanguageError(
				"Dynamic attributes not allowed on elements of the namespace: "+
					namespace+".", v)
		}
	}
	if v, ok := ns.Get(nsTAL, "script"); ok {
		return newLanguageError("The script attribute is unsupported.", v)
	}
	talContent, hasContent := ns.Get(nsTAL, "content")
	if hasContent && talContent.text != "" {
		if v, ok := ns.Get(nsTAL, "replace"); ok && v.text != "" {
			return newLanguageError(
				"You cannot use tal:content and tal:replace at the same time.",
				talContent)
		}
		if v, ok := ns.Get(nsI18N, "translate"); ok && v.text != "" {
			return newLanguageError(
				"You cannot use tal:content with non-trivial i18n:translate.",
				talContent)
		}
	}
	return nil
}

func (p *macroProgram) makeContentNode(expression *Token, def node, key string,
	translate bool) node {

	value := &nValue{value: expression}
	var charEscape []string
	if key == "text" {
		charEscape = []string{"&", "<", ">"}
	}
	var content node = &nContent{
		expression: value,
		charEscape: charEscape,
		translate:  translate,
	}
	if def != nil {
		content = &nCondition{
			expression: &nBinOp{left: value, op: "is", right: &nMarker{value: defaultMarker}},
			body:       def,
			orelse:     content,
			hasOrelse:  true,
		}
		content = &nCache{expressions: []node{value}, body: content}
		content = &nDefine{
			assignments: []node{&nAlias{
				name:       "default",
				expression: &nMarker{value: defaultMarker},
			}},
			body: content,
		}
	}
	return content
}

func (p *macroProgram) createAttributesNodes(prepared []preparedAttr,
	i18nAttributes *orderedStrMap) ([]node, []node, error) {

	var attributes []node
	names := make([]string, len(prepared))
	for i, a := range prepared {
		if a.hasName {
			names[i] = a.name.text
		}
	}
	filtering := []*[]node{{}}

	for i, a := range prepared {
		implicitI18N := a.hasName && p.implicitI18NAttributes[strings.ToLower(a.name.text)]
		charEscape := []string{"&", "<", ">", a.quote}
		var msgid *Token
		hasMsgid := false
		if a.hasName {
			if v, ok := i18nAttributes.Get(a.name.text); ok {
				msgid = v
				hasMsgid = true
			}
		}
		boolean := a.hasName && p.booleanAttributes[a.name.text]

		var value node
		var def *Token
		hasDef := false

		if !a.hasExpr && a.hasText && strings.Contains(a.text.text, "${") {
			expr := &nSubstitution{
				value:        a.text,
				charEscape:   charEscape,
				marker:       defaultMarker,
				literalFalse: !boolean,
			}
			translation := implicitI18N && !hasMsgid && !boolean
			var v node = &nInterpolation{value: expr, bracesRequired: true,
				translation: translation}
			if boolean {
				v = &nReplace{value: v, s: a.name.text}
			}
			value = v
		} else {
			if a.hasText {
				def = a.text
				hasDef = true
			}
			if a.hasExpr {
				if !a.hasName {
					expression := &nValue{
						value:  decodeHTMLEntitiesToken(a.expr),
						def:    def,
						hasDef: hasDef,
						marker: defaultMarker,
					}
					exclude := map[string]bool{}
					for _, n := range names[i:] {
						if n != "" {
							exclude[n] = true
						}
					}
					value = &nDictAttributes{
						expression: expression,
						charEscape: []string{"&", "<", ">", "\""},
						quote:      "\"",
						exclude:    exclude,
						boolNames:  p.booleanAttributes,
					}
					for j := range filtering {
						*filtering[j] = append(*filtering[j], expression)
					}
					filtering = append(filtering, &[]node{})
				} else if boolean {
					value = &nBoolean{
						value:  a.expr,
						s:      a.name.text,
						def:    def,
						hasDef: hasDef,
						marker: defaultMarker,
					}
				} else {
					value = &nSubstitution{
						value:        decodeHTMLEntitiesToken(a.expr),
						charEscape:   charEscape,
						def:          def,
						hasDef:       hasDef,
						marker:       defaultMarker,
						literalFalse: !boolean,
					}
				}
			} else {
				text := ""
				if a.hasText {
					text = a.text.text
				}
				value = &nConst{s: text}
				if !hasMsgid && implicitI18N {
					msgid = a.text
					hasMsgid = true
				}
			}
		}

		if a.hasName {
			if hasMsgid {
				value = &nTranslate{msgid: msgid, hasMsgid: msgid != nil, body: value}
			}
			space := p.maybeTrim(a.space)
			attribute := &nAttribute{
				name:       a.name,
				expression: value,
				quote:      a.quote,
				eq:         a.eq,
				space:      space,
				def:        def,
				hasDef:     hasDef,
				filters:    filtering[len(filtering)-1],
			}
			var attrNode node = attribute
			if _, isConst := value.(*nConst); !isConst {
				attrNode = &nDefine{
					assignments: []node{&nAlias{
						name:       "default",
						expression: &nMarker{value: defaultMarker},
					}},
					body: attribute,
				}
			}
			value = attrNode
		}
		attributes = append(attributes, value)
	}
	return attributes, *filtering[0], nil
}

func (p *macroProgram) createStaticAttributes(prepared []preparedAttr) py.Value {
	d := py.NewEmptyDict()
	n := 0
	for _, a := range prepared {
		if !a.hasName {
			continue
		}
		var text string
		if a.hasText {
			text = a.text.text
		} else if a.hasExpr {
			text = a.expr.text
		}
		_ = d.SetItem(py.NewStr(a.name.text), py.NewStr(text))
		n++
	}
	if n == 0 {
		return nil
	}
	return d
}
