package twig

import (
	"os"
	"time"
	"unicode/utf8"
)

// options holds the compiler and parser options of a template.
type options struct {
	strictVariables     bool
	autoescape          jsValue
	allowInlineIncludes bool
	namespaces          map[string]string
}

// templateParams are the parameters a template is created with.
type templateParams struct {
	data      string
	hasData   bool
	tokens    []*node
	hasTokens bool

	id      string
	hasID   bool
	base    string
	hasBase bool
	path    string
	hasPath bool
	url     string
	hasURL  bool
	name    string
	hasName bool

	method string
	parser string
	// sourceOnly marks a load that only returns the template source.
	sourceOnly bool

	options *options
}

// Template is a compiled template.
type Template struct {
	env *Environment

	id      string
	hasID   bool
	base    string
	hasBase bool
	path    string
	hasPath bool
	url     string
	hasURL  bool
	name    string
	hasName bool
	method  string

	options *options

	// parentValue holds the parent template: nil for none, the unresolved
	// name while rendering, or the resolved template.
	parentValue jsValue

	blocksDefined  map[string]*tplBlock
	blocksImported map[string]*tplBlock

	tokens []*node
}

// newTemplate creates a template, mirroring the Twig.Template constructor.
func newTemplate(env *Environment, params templateParams) *Template {
	t := &Template{
		env:            env,
		id:             params.id,
		hasID:          params.hasID,
		base:           params.base,
		hasBase:        params.hasBase,
		path:           params.path,
		hasPath:        params.hasPath,
		url:            params.url,
		hasURL:         params.hasURL,
		name:           params.name,
		hasName:        params.hasName,
		method:         params.method,
		options:        params.options,
		blocksDefined:  map[string]*tplBlock{},
		blocksImported: map[string]*tplBlock{},
	}

	if params.hasTokens {
		t.tokens = params.tokens
	} else {
		t.tokens = prepare(t, params.data)
	}

	if t.hasID {
		env.registry[t.id] = t
	}

	return t
}

// getBlock returns a block by name.
func (t *Template) getBlock(name string, checkOnlyInheritedBlocks bool, checkImports bool) *tplBlock {
	var block *tplBlock

	if !checkOnlyInheritedBlocks {
		block = t.blocksDefined[name]
	}

	if checkImports && block == nil {
		block = t.blocksImported[name]
	}

	if block == nil && t.parentValue != nil {
		parent, ok := t.parentValue.(*Template)
		if !ok {
			panic(typeError("this.parentTemplate.getBlock is not a function"))
		}
		block = parent.getBlock(name, checkOnlyInheritedBlocks, false)
	}

	return block
}

// getBlocks returns all blocks of the template.
func (t *Template) getBlocks() map[string]*tplBlock {
	blocks := map[string]*tplBlock{}
	for name, block := range t.blocksImported {
		blocks[name] = block
	}
	for name, block := range t.blocksDefined {
		blocks[name] = block
	}
	return blocks
}

// render renders the template with the given context.
func (t *Template) render(context *jsObj, blocks map[string]*tplBlock, isInclude bool) jsValue {
	defer t.env.leave()
	t.env.enter()

	state := newParseState(t, blocks, context)

	output := state.parse(t.tokens, nil)

	if t.parentValue != nil {
		var parentTemplate *Template

		if t.options.allowInlineIncludes {
			if cached, ok := t.env.registry[propertyKey(t.parentValue)]; ok {
				parentTemplate = cached
				parentTemplate.options = t.options
			}
		}

		if parentTemplate == nil {
			url := parsePath(t, t.parentValue)
			loaded := loadRemote(t.env, url, &templateParams{
				method:  t.getLoaderMethod(),
				base:    t.base,
				hasBase: t.hasBase,
				id:      url,
				hasID:   true,
				options: t.options,
			})
			parentTemplate, _ = loaded.(*Template)
		}

		t.parentValue = parentTemplate

		return parentTemplate.render(state.context, state.getBlocks(false), true)
	}

	if isInclude {
		return output
	}

	return valueOf(output)
}

// valueOf mirrors calling valueOf on the render output.
func valueOf(v jsValue) jsValue {
	if m, ok := v.(*jsMarkup); ok {
		return m.s
	}
	return v
}

// importFile loads a template referenced from this one.
func (t *Template) importFile(file jsValue) *Template {
	if !t.hasURL && t.options.allowInlineIncludes {
		resolved := file
		if t.hasPath {
			resolved = parsePath(t, file)
		}
		key := propertyKey(resolved)
		subTemplate, ok := t.env.registry[key]
		if !ok {
			loaded := loadRemote(t.env, "", &templateParams{
				id:      key,
				hasID:   true,
				method:  t.getLoaderMethod(),
				path:    key,
				hasPath: true,
				options: t.options,
			})
			subTemplate, _ = loaded.(*Template)
			if subTemplate == nil {
				throwTwig("Unable to find the template " + key)
			}
		}
		subTemplate.options = t.options
		return subTemplate
	}

	url := parsePath(t, file)
	loaded := loadRemote(t.env, url, &templateParams{
		method:  t.getLoaderMethod(),
		base:    t.base,
		hasBase: t.hasBase,
		options: t.options,
		id:      url,
		hasID:   true,
	})
	subTemplate, _ := loaded.(*Template)
	return subTemplate
}

func (t *Template) getLoaderMethod() string {
	if t.hasPath {
		return "fs"
	}
	if t.hasURL {
		return "ajax"
	}
	if t.method != "" {
		return t.method
	}
	return "fs"
}

// tplBlock is a wrapper for a template block.
type tplBlock struct {
	template *Template
	token    *logicToken
}

// render renders the block with a specific parse state and context.
func (b *tplBlock) render(st *parseState, context *jsObj) jsValue {
	originalTemplate := st.template
	st.template = b.template

	var output jsValue
	if b.token.isExprBlock {
		output = exprParse(st, b.token.outputExpr, context, false)
	} else {
		output = st.parse(b.token.output, context)
	}

	// The original pipes the value through a string expression token, which
	// returns it unchanged.
	output = exprParseSingle(st, &exprToken{typ: etString, value: output}, context)

	st.template = originalTemplate

	return output
}

// parseState holds the state needed to parse a template.
type parseState struct {
	renderedBlocks map[string]bool
	overrideBlocks map[string]*tplBlock
	context        *jsObj
	macros         *jsObj
	nestingStack   []*logicToken
	template       *Template
}

func newParseState(template *Template, blockOverrides map[string]*tplBlock, context *jsObj) *parseState {
	if blockOverrides == nil {
		blockOverrides = map[string]*tplBlock{}
	}
	if context == nil {
		context = newObj()
	}
	return &parseState{
		renderedBlocks: map[string]bool{},
		overrideBlocks: blockOverrides,
		context:        context,
		macros:         newObj(),
		template:       template,
	}
}

// options returns the options of the template being parsed. The original
// evaluates macro default values without a parse state, which fails as soon as
// the state is read.
func (st *parseState) options() *options {
	if st == nil {
		panic(typeError("Cannot read properties of undefined (reading 'template')"))
	}
	return st.template.options
}

// require fails the way the runtime does when a property of the missing parse
// state is read.
func (st *parseState) require(property string) *parseState {
	if st == nil {
		panic(typeError("Cannot read properties of undefined (reading '" + property + "')"))
	}
	return st
}

// getBlock returns a block by name, resolving overrides first.
func (st *parseState) getBlock(name string, checkOnlyInheritedBlocks bool) *tplBlock {
	var block *tplBlock

	if !checkOnlyInheritedBlocks {
		block = st.overrideBlocks[name]
	}

	if block == nil {
		block = st.template.getBlock(name, checkOnlyInheritedBlocks, true)
	}

	if block == nil && st.template.parentValue != nil {
		parent, ok := st.template.parentValue.(*Template)
		if !ok {
			panic(typeError("this.template.parentTemplate.getBlock is not a function"))
		}
		block = parent.getBlock(name, false, true)
	}

	return block
}

// getBlocks returns all available blocks.
func (st *parseState) getBlocks(includeParentBlocks bool) map[string]*tplBlock {
	blocks := map[string]*tplBlock{}

	if includeParentBlocks && st.template.parentValue != nil {
		parent, ok := st.template.parentValue.(*Template)
		if !ok {
			panic(typeError("this.template.parentTemplate.getBlocks is not a function"))
		}
		if parent != st.template {
			blocks = parent.getBlocks()
		}
	}

	for name, block := range st.template.getBlocks() {
		blocks[name] = block
	}
	for name, block := range st.overrideBlocks {
		blocks[name] = block
	}

	return blocks
}

// getNestingStackToken returns the closest token of a type.
func (st *parseState) getNestingStackToken(typ string) *logicToken {
	for _, token := range st.nestingStack {
		if token.typ == typ {
			return token
		}
	}
	return nil
}

// parse parses a set of tokens using the current state.
func (st *parseState) parse(tokens []*node, context *jsObj) jsValue {
	defer st.template.env.leave()
	st.template.env.enter()

	var output []jsValue
	chain := true

	if context != nil {
		st.context = context
	}

	err := catchThrown(func() {
		for _, token := range tokens {
			switch token.kind {
			case ndRaw:
				output = append(output, markup(token.value, nil))

			case ndLogic:
				result := logicParse(st, token.logic, st.context, chain)
				if result.hasChain {
					chain = result.chain
				}
				if result.hasContext {
					st.context = result.context
				}
				if result.hasOutput {
					output = append(output, result.output)
				}

			case ndOutput:
				output = append(output, exprParse(st, token.stack, st.context, false))
			}
		}
	})

	if err != nil {
		handleException(st, err)
	}

	return outputJoin(st.template, output)
}

// handleException mirrors the error handling of the original, which attributes
// the error to the template it happened in.
func handleException(st *parseState, ex *thrown) {
	if readErrorType(ex) == "TwigException" && !ex.hasFile {
		ex.file = st.template.id
		ex.hasFile = st.template.id != ""
	}
	panic(ex)
}

// Environment holds the templates registered by id or path.
type Environment struct {
	registry map[string]*Template
	depth    int
}

// New returns an empty Environment.
func New() *Environment {
	return &Environment{registry: map[string]*Template{}}
}

// maxRenderDepth bounds how deeply templates may nest. The runtime of the
// original raises a RangeError when its call stack runs out, which is what
// unbounded recursion between templates ends in.
const maxRenderDepth = 1500

func (e *Environment) enter() {
	e.depth++
	if e.depth > maxRenderDepth {
		panic(&thrown{name: "RangeError", message: "Maximum call stack size exceeded"})
	}
}

func (e *Environment) leave() {
	e.depth--
}

// validateId mirrors Twig.validateId.
func (e *Environment) validateID(id string) {
	if id == "prototype" {
		throwTwig(id + " is not a valid twig identifier")
	}
	if _, ok := e.registry[id]; ok {
		throwTwig("There is already a template with the ID " + id)
	}
}

// loadRemote loads a template, returning the cached one when available.
func loadRemote(env *Environment, location string, params *templateParams) jsValue {
	id := location
	if params.hasID {
		id = params.id
	} else {
		params.id = location
		params.hasID = true
	}

	if cached, ok := env.registry[id]; ok {
		return cached
	}

	if params.parser == "" {
		params.parser = "twig"
	}

	return fsLoader(env, location, params)
}

// fsLoader loads a template from the filesystem.
func fsLoader(env *Environment, location string, params *templateParams) jsValue {
	if !params.hasPath {
		params.path = location
		params.hasPath = true
	}

	info, statErr := os.Stat(params.path)
	if statErr != nil {
		throwTwig("Unable to find template file " + params.path + ". " + nodeErrorString(statErr, "stat", params.path))
	}
	if !info.Mode().IsRegular() {
		// The thrown exception is caught and wrapped by the original.
		throwTwig("Unable to find template file " + params.path + ". TwigException: " +
			"Unable to find template file " + params.path)
	}

	raw, readErr := os.ReadFile(params.path)
	if readErr != nil {
		throwTwig("Unable to find template file " + params.path + ". " + nodeErrorString(readErr, "open", params.path))
	}

	data := decodeUTF8(raw)

	if params.parser == "source" {
		return data
	}

	return newTemplate(env, templateParams{
		data:    data,
		hasData: true,
		id:      params.id,
		hasID:   params.hasID,
		base:    params.base,
		hasBase: params.hasBase,
		path:    params.path,
		hasPath: params.hasPath,
		url:     params.url,
		hasURL:  params.hasURL,
		name:    params.name,
		hasName: params.hasName,
		method:  params.method,
		options: params.options,
	})
}

// nodeErrorString formats a filesystem error the way Node.js does.
func nodeErrorString(err error, syscall, path string) string {
	code, message := nodeErrnoInfo(err)
	return "Error: " + code + ": " + message + ", " + syscall + " '" + path + "'"
}

// decodeUTF8 decodes a file as Node.js does when reading it as utf8,
// replacing invalid sequences with U+FFFD.
func decodeUTF8(raw []byte) string {
	if utf8.Valid(raw) {
		return string(raw)
	}
	out := make([]rune, 0, len(raw))
	for len(raw) > 0 {
		r, size := utf8.DecodeRune(raw)
		out = append(out, r)
		raw = raw[size:]
	}
	return string(out)
}

func nowMillis() int64 {
	return time.Now().UnixMilli()
}
