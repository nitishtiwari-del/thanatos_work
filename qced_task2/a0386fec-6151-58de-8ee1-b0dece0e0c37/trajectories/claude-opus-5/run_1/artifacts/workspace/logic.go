package twig

import (
	"regexp"
	"strings"
)

// Logic token types. The values are the strings the original uses, as they
// appear in error messages.
const (
	ltIf           = "Twig.logic.type.if"
	ltEndif        = "Twig.logic.type.endif"
	ltFor          = "Twig.logic.type.for"
	ltEndfor       = "Twig.logic.type.endfor"
	ltElse         = "Twig.logic.type.else"
	ltElseif       = "Twig.logic.type.elseif"
	ltSet          = "Twig.logic.type.set"
	ltSetcapture   = "Twig.logic.type.setcapture"
	ltEndset       = "Twig.logic.type.endset"
	ltFilter       = "Twig.logic.type.filter"
	ltEndfilter    = "Twig.logic.type.endfilter"
	ltApply        = "Twig.logic.type.apply"
	ltEndapply     = "Twig.logic.type.endapply"
	ltDo           = "Twig.logic.type.do"
	ltShortblock   = "Twig.logic.type.shortblock"
	ltBlock        = "Twig.logic.type.block"
	ltEndblock     = "Twig.logic.type.endblock"
	ltExtends      = "Twig.logic.type.extends"
	ltUse          = "Twig.logic.type.use"
	ltInclude      = "Twig.logic.type.include"
	ltSpaceless    = "Twig.logic.type.spaceless"
	ltEndspaceless = "Twig.logic.type.endspaceless"
	ltMacro        = "Twig.logic.type.macro"
	ltEndmacro     = "Twig.logic.type.endmacro"
	ltImport       = "Twig.logic.type.import"
	ltFrom         = "Twig.logic.type.from"
	ltEmbed        = "Twig.logic.type.embed"
	ltEndembed     = "Twig.logic.type.endembed"
	ltWith         = "Twig.logic.type.with"
	ltEndwith      = "Twig.logic.type.endwith"
	ltDeprecated   = "Twig.logic.type.deprecated"
)

// Character classes matching the JavaScript regular expression classes.
const (
	spBody = `\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{feff}\x{3000}`
	sp     = "[" + spBody + "]"
	nsp    = "[^" + spBody + "]"
	jsDot  = `[^\n\r\x{2028}\x{2029}]`
	jsAny  = `(?s:.)`
)

// logicToken is a compiled logic token.
type logicToken struct {
	typ    string
	match  []group
	output []*node

	stack          []*exprToken
	expression     []*exprToken
	hasExpression  bool
	conditional    []*exprToken
	hasConditional bool
	withStack      []*exprToken
	hasWithStack   bool

	key           string
	keyVar        string
	valueVar      string
	blockName     string
	only          bool
	ignoreMissing bool

	macroName  string
	parameters []string
	defaults   map[string][]*exprToken

	contextName   string
	macroNames    [][2]string
	expressionStr string

	outputExpr  []*exprToken
	isExprBlock bool
}

// logicResult is what a logic token's parse returns.
type logicResult struct {
	chain      bool
	hasChain   bool
	context    *jsObj
	hasContext bool
	output     jsValue
	hasOutput  bool
}

type logicHandler struct {
	typ     string
	regexes []*regexp.Regexp
	next    []string
	open    bool
	compile func(tpl *Template, tok *logicToken)
	parse   func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult
}

var logicDefinitions []*logicHandler
var logicHandlers map[string]*logicHandler

func re(pattern string) []*regexp.Regexp {
	return []*regexp.Regexp{regexp.MustCompile(pattern)}
}

func init() {
	logicDefinitions = []*logicHandler{
		{
			typ:     ltIf,
			regexes: re(`^if` + sp + `?(` + jsAny + `+)$`),
			next:    []string{ltElse, ltElseif, ltEndif},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				tok.stack = compileExpression(tok.match[1].s)
				tok.match = nil
			},
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				result := exprParse(st, tok.stack, context, false)
				chain = true
				var output jsValue = ""
				if boolval(result) {
					chain = false
					output = st.parse(tok.output, context)
				}
				return logicResult{chain: chain, hasChain: true, output: output, hasOutput: true}
			},
		},
		{
			typ:     ltElseif,
			regexes: re(`^elseif` + sp + `*(` + nsp + jsDot + `*)$`),
			next:    []string{ltElse, ltElseif, ltEndif},
			open:    false,
			compile: func(tpl *Template, tok *logicToken) {
				tok.stack = compileExpression(tok.match[1].s)
				tok.match = nil
			},
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				result := exprParse(st, tok.stack, context, false)
				var output jsValue = ""
				if chain && boolval(result) {
					chain = false
					output = st.parse(tok.output, context)
				}
				return logicResult{chain: chain, hasChain: true, output: output, hasOutput: true}
			},
		},
		{
			typ:     ltElse,
			regexes: re(`^else$`),
			next:    []string{ltEndif, ltEndfor},
			open:    false,
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				var output jsValue = ""
				if chain {
					output = st.parse(tok.output, context)
				}
				return logicResult{chain: chain, hasChain: true, output: output, hasOutput: true}
			},
		},
		{
			typ:     ltEndif,
			regexes: re(`^endif$`),
			next:    []string{},
			open:    false,
		},
		{
			typ: ltFor,
			regexes: re(`^for` + sp + `+([a-zA-Z0-9_,` + spBody + `]+)` + sp + `+in` + sp +
				`+(` + jsAny + `+?)(?:` + sp + `+if` + sp + `+(` + nsp + jsDot + `*))?$`),
			next:    []string{ltElse, ltEndfor},
			open:    true,
			compile: compileFor,
			parse:   parseFor,
		},
		{
			typ:     ltEndfor,
			regexes: re(`^endfor$`),
			next:    []string{},
			open:    false,
		},
		{
			typ: ltSet,
			regexes: re(`^set` + sp + `+([a-zA-Z0-9_,` + spBody + `]+)` + sp + `*=` + sp +
				`*(` + jsAny + `+)$`),
			next: []string{},
			open: true,
			compile: func(tpl *Template, tok *logicToken) {
				tok.key = trimJSWhitespace(tok.match[1].s)
				tok.expression = compileExpression(tok.match[2].s)
				tok.hasExpression = true
				tok.match = nil
			},
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				value := exprParse(st, tok.expression, context, false)
				if o, ok := value.(*jsObj); ok && o == context {
					value = o.clone()
				}
				context.Set(tok.key, value)
				return logicResult{chain: chain, hasChain: true, context: context, hasContext: true}
			},
		},
		{
			typ:     ltSetcapture,
			regexes: re(`^set` + sp + `+([a-zA-Z0-9_,` + spBody + `]+)$`),
			next:    []string{ltEndset},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				tok.key = trimJSWhitespace(tok.match[1].s)
				tok.match = nil
			},
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				output := st.parse(tok.output, context)
				st.context.Set(tok.key, output)
				context.Set(tok.key, output)
				return logicResult{chain: chain, hasChain: true, context: context, hasContext: true}
			},
		},
		{
			typ:     ltEndset,
			regexes: re(`^endset$`),
			next:    []string{},
			open:    false,
		},
		{
			typ:     ltFilter,
			regexes: re(`^filter` + sp + `+(` + jsDot + `+)$`),
			next:    []string{ltEndfilter},
			open:    true,
			compile: compileFilterTag,
			parse:   parseFilterTag,
		},
		{
			typ:     ltEndfilter,
			regexes: re(`^endfilter$`),
			next:    []string{},
			open:    false,
		},
		{
			typ:     ltApply,
			regexes: re(`^apply` + sp + `+(` + jsDot + `+)$`),
			next:    []string{ltEndapply},
			open:    true,
			compile: compileFilterTag,
			parse:   parseFilterTag,
		},
		{
			typ:     ltEndapply,
			regexes: re(`^endapply$`),
			next:    []string{},
			open:    false,
		},
		{
			typ:     ltDo,
			regexes: re(`^do` + sp + `+(` + jsAny + `+)$`),
			next:    []string{},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				tok.expression = compileExpression(tok.match[1].s)
				tok.hasExpression = true
				tok.match = nil
			},
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				exprParse(st, tok.expression, context, false)
				return logicResult{chain: chain, hasChain: true, context: context, hasContext: true}
			},
		},
		{
			typ:     ltBlock,
			regexes: re(`^block` + sp + `+(\w+)$`),
			next:    []string{ltEndblock},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				tok.blockName = trimJSWhitespace(tok.match[1].s)
				tok.match = nil
			},
			parse: parseBlock,
		},
		{
			typ:     ltShortblock,
			regexes: re(`^block` + sp + `+(\w+)` + sp + `+(` + jsDot + `+)$`),
			next:    []string{},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				tok.expressionStr = trimJSWhitespace(tok.match[2].s)
				tok.outputExpr = compileExpression(tok.expressionStr)
				tok.isExprBlock = true
				tok.blockName = trimJSWhitespace(tok.match[1].s)
				tok.match = nil
			},
			parse: parseBlock,
		},
		{
			typ:     ltEndblock,
			regexes: re(`^endblock(?:` + sp + `+(\w+))?$`),
			next:    []string{},
			open:    false,
		},
		{
			typ:     ltExtends,
			regexes: re(`^extends` + sp + `+(` + jsDot + `+)$`),
			next:    []string{},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				expression := trimJSWhitespace(tok.match[1].s)
				tok.match = nil
				tok.stack = compileExpression(expression)
			},
			parse: parseExtends,
		},
		{
			typ:     ltUse,
			regexes: re(`^use` + sp + `+(` + jsDot + `+)$`),
			next:    []string{},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				expression := trimJSWhitespace(tok.match[1].s)
				tok.match = nil
				tok.stack = compileExpression(expression)
			},
			parse: parseUse,
		},
		{
			typ: ltInclude,
			regexes: re(`^include` + sp + `+(` + jsDot + `+?)(?:` + sp + `|$)(ignore missing(?:` +
				sp + `|$))?(?:with` + sp + `+(` + jsAny + `+?))?(?:` + sp + `|$)(only)?$`),
			next:    []string{},
			open:    true,
			compile: compileInclude,
			parse:   parseInclude,
		},
		{
			typ:     ltSpaceless,
			regexes: re(`^spaceless$`),
			next:    []string{ltEndspaceless},
			open:    true,
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				tokenOutput := st.parse(tok.output, context)
				s := requireReplace(tokenOutput, "tokenOutput")
				output := markup(trimJSWhitespace(removeSpaceBetweenTags(s)), nil)
				return logicResult{chain: chain, hasChain: true, output: output, hasOutput: true}
			},
		},
		{
			typ:     ltEndspaceless,
			regexes: re(`^endspaceless$`),
			next:    []string{},
			open:    false,
		},
		{
			typ: ltMacro,
			regexes: re(`^macro` + sp + `+(\w+)` + sp + `*\(` + sp + `*((?:\w+(?:` + sp + `*=` +
				sp + `*(` + jsAny + `+))?(?:,` + sp + `*)?)*)` + sp + `*\)$`),
			next:    []string{ltEndmacro},
			open:    true,
			compile: compileMacro,
			parse:   parseMacro,
		},
		{
			typ:     ltEndmacro,
			regexes: re(`^endmacro$`),
			next:    []string{},
			open:    false,
		},
		{
			typ:     ltImport,
			regexes: re(`^import` + sp + `+(` + jsDot + `+)` + sp + `+as` + sp + `+(\w+)$`),
			next:    []string{},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				expression := trimJSWhitespace(tok.match[1].s)
				tok.contextName = trimJSWhitespace(tok.match[2].s)
				tok.match = nil
				tok.expressionStr = expression
				tok.stack = compileExpression(expression)
			},
			parse: parseImport,
		},
		{
			typ: ltFrom,
			regexes: re(`^from` + sp + `+(` + jsDot + `+)` + sp + `+import` + sp +
				`+([a-zA-Z0-9_, ]+)$`),
			next:    []string{},
			open:    true,
			compile: compileFrom,
			parse:   parseFrom,
		},
		{
			typ: ltEmbed,
			regexes: re(`^embed` + sp + `+(` + jsDot + `+?)(?:` + sp + `+(ignore missing))?(?:` +
				sp + `+with` + sp + `+(` + jsAny + `+?))?(?:` + sp + `+(only))?$`),
			next:    []string{ltEndembed},
			open:    true,
			compile: compileEmbed,
			parse:   parseEmbed,
		},
		{
			typ:     ltEndembed,
			regexes: re(`^endembed$`),
			next:    []string{},
			open:    false,
		},
		{
			typ:     ltWith,
			regexes: re(`^(?:with(?:` + sp + `+(` + jsAny + `+?))?)(?:` + sp + `|$)(only)?$`),
			next:    []string{ltEndwith},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				withContext := tok.match[1]
				tok.only = tok.match[2].ok && tok.match[2].s != ""
				tok.match = nil
				if withContext.ok {
					tok.withStack = compileExpression(trimJSWhitespace(withContext.s))
					tok.hasWithStack = true
				}
			},
			parse: parseWith,
		},
		{
			typ:     ltEndwith,
			regexes: re(`^endwith$`),
			next:    []string{},
			open:    false,
		},
		{
			typ:     ltDeprecated,
			regexes: re(`^deprecated` + sp + `+(` + jsDot + `+)$`),
			next:    []string{},
			open:    true,
			compile: func(tpl *Template, tok *logicToken) {
				// The original writes a deprecation notice to the console.
			},
			parse: func(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
				return logicResult{}
			},
		},
	}

	logicHandlers = map[string]*logicHandler{}
	for _, h := range logicDefinitions {
		logicHandlers[h.typ] = h
	}
}

func compileFor(tpl *Template, tok *logicToken) {
	keyValue := tok.match[1].s
	expression := tok.match[2].s
	conditional := tok.match[3]

	tok.keyVar = ""
	tok.valueVar = ""

	if strings.Contains(keyValue, ",") {
		kvSplit := strings.Split(keyValue, ",")
		if len(kvSplit) == 2 {
			tok.keyVar = trimJSWhitespace(kvSplit[0])
			tok.valueVar = trimJSWhitespace(kvSplit[1])
		} else {
			throwTwig("Invalid expression in for loop: " + keyValue)
		}
	} else {
		tok.valueVar = trimJSWhitespace(keyValue)
	}

	tok.expression = compileExpression(expression)
	tok.hasExpression = true

	if conditional.ok && conditional.s != "" {
		tok.conditional = compileExpression(conditional.s)
		tok.hasConditional = true
	}

	tok.match = nil
}

func parseFor(st *parseState, tok *logicToken, context *jsObj, continueChain bool) logicResult {
	output := []jsValue{}
	index := 0
	length := 0
	isConditional := tok.hasConditional

	buildLoop := func(index, length int) *jsObj {
		loop := newObj()
		loop.Set("index", float64(index+1))
		loop.Set("index0", float64(index))
		if isConditional {
			loop.Set("revindex", undefined)
			loop.Set("revindex0", undefined)
		} else {
			loop.Set("revindex", float64(length-index))
			loop.Set("revindex0", float64(length-index-1))
		}
		loop.Set("first", index == 0)
		if isConditional {
			loop.Set("last", undefined)
			loop.Set("length", undefined)
		} else {
			loop.Set("last", index == length-1)
			loop.Set("length", float64(length))
		}
		loop.Set("parent", context)
		return loop
	}

	loop := func(key jsValue, value jsValue) {
		innerContext := context.clone()
		innerContext.Set(tok.valueVar, value)
		if tok.keyVar != "" {
			innerContext.Set(tok.keyVar, key)
		}
		innerContext.Set("loop", buildLoop(index, length))

		condition := jsValue(true)
		if isConditional {
			condition = exprParse(st, tok.conditional, innerContext, false)
		}

		if truthy(condition) {
			tokenOutput := st.parse(tok.output, innerContext)
			output = append(output, tokenOutput)
			index++
		}

		innerContext.Delete("loop")
		innerContext.Delete(tok.valueVar)
		innerContext.Delete(tok.keyVar)

		mergeChanged(context, innerContext)
	}

	result := exprParse(st, tok.expression, context, false)

	if arr, ok := result.(*jsArr); ok {
		length = arr.Len()
		for _, value := range append([]jsValue{}, arr.items...) {
			loop(float64(index), value)
		}
	} else if obj, ok := result.(*jsObj); ok {
		keyset := keysetIndexed(obj)
		length = len(keyset)
		for _, key := range append([]jsValue{}, keyset...) {
			if s, isStr := key.(string); isStr && s == "_keys" {
				continue
			}
			v, _ := getMember(obj, propertyKey(key))
			loop(key, v)
		}
	}

	continueChain = len(output) == 0

	return logicResult{
		chain:      continueChain,
		hasChain:   true,
		context:    context,
		hasContext: true,
		output:     outputJoin(st.template, output),
		hasOutput:  true,
	}
}

// mergeChanged mirrors Twig.merge with onlyChanged set.
func mergeChanged(target, source *jsObj) {
	for _, key := range source.Keys() {
		if !target.Has(key) {
			continue
		}
		target.Set(key, source.Get(key))
	}
}

func compileFilterTag(tpl *Template, tok *logicToken) {
	expression := "|" + trimJSWhitespace(tok.match[1].s)
	tok.stack = compileExpression(expression)
	tok.match = nil
}

func parseFilterTag(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	output := st.parse(tok.output, context)
	stack := append([]*exprToken{{typ: etString, value: output}}, tok.stack...)
	result := exprParse(st, stack, context, false)
	return logicResult{chain: chain, hasChain: true, output: result, hasOutput: !isUndef(result)}
}

func parseBlock(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	st.template.blocksDefined[tok.blockName] = &tplBlock{template: st.template, token: tok}

	var output jsValue = undefined
	if st.template.parentValue == nil || isTemplateValue(st.template.parentValue) {
		block := st.getBlock(tok.blockName, false)
		if block == nil {
			panic(typeError("Cannot read properties of undefined (reading 'render')"))
		}
		output = block.render(st, context)
	}

	return logicResult{chain: chain, hasChain: true, output: output, hasOutput: !isUndef(output)}
}

func isTemplateValue(v jsValue) bool {
	_, ok := v.(*Template)
	return ok
}

func parseExtends(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	fileName := exprParse(st, tok.stack, context, false)

	if arr, ok := fileName.(*jsArr); ok {
		reverseArr(arr)
		var foundName jsValue = nil
		for _, file := range arr.items {
			if err := catchThrown(func() {
				st.template.importFile(file)
			}); err == nil {
				foundName = file
			}
		}
		if foundName != nil {
			st.template.parentValue = foundName
		}
	} else {
		st.template.parentValue = fileName
	}

	return logicResult{chain: chain, hasChain: true, output: "", hasOutput: true}
}

func reverseArr(arr *jsArr) {
	for i, j := 0, arr.Len()-1; i < j; i, j = i+1, j-1 {
		arr.items[i], arr.items[j] = arr.items[j], arr.items[i]
	}
}

func parseUse(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	filePath := exprParse(st, tok.stack, context, false)
	useTemplate := st.template.importFile(filePath)
	useState := newParseState(useTemplate, nil, nil)
	useState.parse(useTemplate.tokens, nil)

	for name, block := range useState.getBlocks(true) {
		st.template.blocksImported[name] = block
	}

	return logicResult{chain: chain, hasChain: true, output: "", hasOutput: true}
}

func compileInclude(tpl *Template, tok *logicToken) {
	match := tok.match
	expression := trimJSWhitespace(match[1].s)
	tok.ignoreMissing = match[2].ok
	withContext := match[3]
	tok.only = match[4].ok && match[4].s != ""
	tok.match = nil

	tok.stack = compileExpression(expression)

	if withContext.ok {
		tok.withStack = compileExpression(trimJSWhitespace(withContext.s))
		tok.hasWithStack = true
	}
}

func parseInclude(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	innerContext := newObj()
	if !tok.only {
		innerContext = context.clone()
	}

	if tok.hasWithStack {
		withContext := exprParse(st, tok.withStack, context, false)
		innerContext = spreadInto(innerContext.clone(), withContext)
	}

	file := exprParse(st, tok.stack, context, false)

	var files []jsValue
	if arr, ok := file.(*jsArr); ok {
		files = arr.items
	} else {
		files = []jsValue{file}
	}

	var render jsValue = nil
	var lastError *thrown
	for _, f := range files {
		if render != nil {
			break
		}
		if tplValue, ok := f.(*Template); ok {
			render = tplValue.render(innerContext, nil, true)
			lastError = nil
			continue
		}
		// Only loading the template is guarded: rendering it happens outside
		// the try of the original, so its errors are not caught.
		var imported *Template
		if err := catchThrown(func() {
			imported = st.template.importFile(f)
		}); err != nil {
			render = nil
			lastError = err
			continue
		}
		render = imported.render(innerContext, nil, true)
		lastError = nil
	}

	result := logicResult{chain: chain, hasChain: true, output: "", hasOutput: true}

	var output jsValue
	switch {
	case render != nil:
		output = render
	case tok.ignoreMissing:
		output = ""
	default:
		if lastError != nil {
			panic(lastError)
		}
		panic(twigErrorNoNew())
	}

	if !strictEquals(output, "") {
		result.output = output
	}

	return result
}

// spreadInto copies the own properties of value into target, like the object
// spread operator.
func spreadInto(target *jsObj, value jsValue) *jsObj {
	if isNullish(value) {
		return target
	}
	for _, key := range jsObjectKeys(value) {
		v, _ := getMember(value, key)
		target.Set(key, v)
	}
	return target
}

func compileMacro(tpl *Template, tok *logicToken) {
	macroName := tok.match[1].s
	rawParameters := splitOnCommas(tok.match[2].s)

	parameters := make([]string, len(rawParameters))
	for i, rawParameter := range rawParameters {
		parameters[i] = splitOnEquals(rawParameter)[0]
	}

	if len(parameters) > 1 {
		uniq := map[string]bool{}
		for _, parameter := range parameters {
			if uniq[parameter] {
				throwTwig("Duplicate arguments for parameter: " + parameter)
			}
			uniq[parameter] = true
		}
	}

	tok.macroName = macroName
	tok.parameters = parameters
	tok.defaults = map[string][]*exprToken{}
	for _, rawParameter := range rawParameters {
		pair := splitOnEquals(rawParameter)
		key := pair[0]
		if len(pair) > 1 && pair[1] != "" {
			tok.defaults[key] = compileExpression(pair[1])
		}
	}

	tok.match = nil
}

var reCommaSplit = regexp.MustCompile(sp + `*,` + sp + `*`)
var reEqualsSplit = regexp.MustCompile(sp + `*=` + sp + `*`)

func splitOnCommas(s string) []string {
	return reCommaSplit.Split(s, -1)
}

func splitOnEquals(s string) []string {
	return reEqualsSplit.Split(s, -1)
}

func parseMacro(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	st.macros.Set(tok.macroName, &jsFunc{
		name: tok.macroName,
		call: func(args []jsValue) jsValue {
			macroContext := st.context.clone()
			macroContext.Set("_self", st.macros)

			for i, prop := range tok.parameters {
				if i < len(args) && !isUndef(args[i]) {
					macroContext.Set(prop, args[i])
					continue
				}
				if defaults, ok := tok.defaults[prop]; ok {
					// The original evaluates default values without a parse
					// state, so reading the state fails.
					macroContext.Set(prop, exprParse(nil, defaults, context, false))
					continue
				}
				macroContext.Set(prop, undefined)
			}

			return st.parse(tok.output, macroContext)
		},
	})

	return logicResult{chain: chain, hasChain: true, output: "", hasOutput: true}
}

func parseImport(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	result := logicResult{chain: chain, hasChain: true, output: "", hasOutput: true}

	if tok.expressionStr == "_self" {
		context.Set(tok.contextName, st.macros)
		return result
	}

	filePath := exprParse(st, tok.stack, context, false)
	if !truthy(filePath) {
		filePath = tok.expressionStr
	}
	importTemplate := st.template.importFile(filePath)
	importState := newParseState(importTemplate, nil, nil)
	importState.parse(importTemplate.tokens, nil)
	context.Set(tok.contextName, importState.macros)

	return result
}

func compileFrom(tpl *Template, tok *logicToken) {
	expression := trimJSWhitespace(tok.match[1].s)
	macroExpressions := splitOnCommas(trimJSWhitespace(tok.match[2].s))

	var macroNames [][2]string
	seen := map[string]int{}
	for _, res := range macroExpressions {
		var from, to string
		if m := reMacroAs.FindStringSubmatch(res); m != nil {
			from, to = trimJSWhitespace(m[1]), trimJSWhitespace(m[2])
		} else if reMacroName.MatchString(res) {
			from, to = res, res
		} else {
			continue
		}
		if idx, ok := seen[from]; ok {
			macroNames[idx][1] = to
			continue
		}
		seen[from] = len(macroNames)
		macroNames = append(macroNames, [2]string{from, to})
	}

	tok.match = nil
	tok.expressionStr = expression
	tok.macroNames = macroNames
	tok.stack = compileExpression(expression)
}

var reMacroAs = regexp.MustCompile(`^(\w+)` + sp + `+as` + sp + `+(\w+)$`)
var reMacroName = regexp.MustCompile(`^(\w+)$`)

func parseFrom(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	var macros *jsObj

	if tok.expressionStr == "_self" {
		macros = st.macros
	} else {
		filePath := exprParse(st, tok.stack, context, false)
		if !truthy(filePath) {
			filePath = tok.expressionStr
		}
		importTemplate := st.template.importFile(filePath)
		importState := newParseState(importTemplate, nil, nil)
		importState.parse(importTemplate.tokens, nil)
		macros = importState.macros
	}

	for _, pair := range tok.macroNames {
		if v, ok := macros.GetOk(pair[0]); ok && !isUndef(v) {
			context.Set(pair[1], v)
		}
	}

	return logicResult{chain: chain, hasChain: true, output: "", hasOutput: true}
}

func compileEmbed(tpl *Template, tok *logicToken) {
	match := tok.match
	expression := trimJSWhitespace(match[1].s)
	tok.ignoreMissing = match[2].ok
	withContext := match[3]
	tok.only = match[4].ok && match[4].s != ""
	tok.match = nil

	tok.stack = compileExpression(expression)

	if withContext.ok {
		tok.withStack = compileExpression(trimJSWhitespace(withContext.s))
		tok.hasWithStack = true
	}
}

func parseEmbed(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	embedContext := newObj()
	if !tok.only {
		embedContext = context.clone()
	}

	if tok.hasWithStack {
		withContext := exprParse(st, tok.withStack, context, false)
		embedContext = spreadInto(embedContext.clone(), withContext)
	}

	fileName := exprParse(st, tok.stack, embedContext, false)

	embedOverrideTemplate := newTemplate(st.template.env, templateParams{
		tokens:    tok.output,
		hasTokens: true,
		base:      st.template.base,
		hasBase:   st.template.hasBase,
		path:      st.template.path,
		hasPath:   st.template.hasPath,
		url:       st.template.url,
		hasURL:    st.template.hasURL,
		name:      st.template.name,
		hasName:   st.template.hasName,
		method:    st.template.method,
		options:   st.template.options,
	})

	if err := catchThrown(func() {
		embedOverrideTemplate.importFile(fileName)
	}); err != nil {
		if tok.ignoreMissing {
			return logicResult{chain: chain, hasChain: true, output: "", hasOutput: true}
		}
		panic(err)
	}

	embedOverrideTemplate.parentValue = fileName

	output := embedOverrideTemplate.render(embedContext, nil, true)

	return logicResult{chain: chain, hasChain: true, output: output, hasOutput: !isUndef(output)}
}

func parseWith(st *parseState, tok *logicToken, context *jsObj, chain bool) logicResult {
	innerContext := newObj()
	if !tok.only {
		innerContext = context.clone()
	}

	if tok.hasWithStack {
		withContext := exprParse(st, tok.withStack, context, false)
		for _, key := range jsObjectKeys(withContext) {
			v, _ := getMember(withContext, key)
			innerContext.Set(key, v)
		}
	}

	isolatedState := newParseState(st.template, nil, innerContext)
	output := isolatedState.parse(tok.output, nil)

	return logicResult{chain: chain, hasChain: true, output: output, hasOutput: !isUndef(output)}
}

// logicCompile compiles a logic token.
func logicCompile(tpl *Template, value string) *logicToken {
	expression := trimJSWhitespace(value)
	token := logicTokenize(expression)
	handler := logicHandlers[token.typ]
	if handler.compile != nil {
		handler.compile(tpl, token)
	}
	return token
}

// logicTokenize matches a logic expression against the token definitions.
func logicTokenize(expression string) *logicToken {
	expression = trimJSWhitespace(expression)

	for _, handler := range logicDefinitions {
		for _, rx := range handler.regexes {
			idx := rx.FindStringSubmatchIndex(expression)
			if idx != nil {
				return &logicToken{typ: handler.typ, match: indexToGroups(expression, idx)}
			}
		}
	}

	throwTwig("Unable to parse '" + trimJSWhitespace(expression) + "'")
	return nil
}

// logicParse parses a logic token within a context.
func logicParse(st *parseState, token *logicToken, context *jsObj, chain bool) logicResult {
	handler := logicHandlers[token.typ]

	if handler.parse == nil {
		return logicResult{}
	}

	st.nestingStack = append([]*logicToken{token}, st.nestingStack...)
	result := handler.parse(st, token, context, chain)
	st.nestingStack = st.nestingStack[1:]

	return result
}
