package twig

import "strconv"

// Expression token types. The values are the strings the original uses, as
// they appear in error messages.
const (
	etComma       = "Twig.expression.type.comma"
	etUnary       = "Twig.expression.type.operator.unary"
	etBinary      = "Twig.expression.type.operator.binary"
	etString      = "Twig.expression.type.string"
	etBool        = "Twig.expression.type.bool"
	etSlice       = "Twig.expression.type.slice"
	etArrayStart  = "Twig.expression.type.array.start"
	etArrayEnd    = "Twig.expression.type.array.end"
	etObjectStart = "Twig.expression.type.object.start"
	etObjectEnd   = "Twig.expression.type.object.end"
	etParamStart  = "Twig.expression.type.parameter.start"
	etParamEnd    = "Twig.expression.type.parameter.end"
	etSubStart    = "Twig.expression.type.subexpression.start"
	etSubEnd      = "Twig.expression.type.subexpression.end"
	etKeyPeriod   = "Twig.expression.type.key.period"
	etKeyBrackets = "Twig.expression.type.key.brackets"
	etFilter      = "Twig.expression.type.filter"
	etFunction    = "Twig.expression.type._function"
	etVariable    = "Twig.expression.type.variable"
	etNumber      = "Twig.expression.type.number"
	etNull        = "Twig.expression.type.null"
	etContext     = "Twig.expression.type.context"
	etTest        = "Twig.expression.type.test"
)

// reservedWords cannot be used as variable or function names.
var reservedWords = []string{
	"true", "false", "null", "TRUE", "FALSE", "NULL", "_context", "and",
	"b-and", "or", "b-or", "b-xor", "in", "not in", "if", "matches", "starts",
	"ends", "with",
}

const (
	assocNone = iota
	assocLeftToRight
	assocRightToLeft
)

// exprToken is a tokenized and compiled expression token.
type exprToken struct {
	typ   string
	value jsValue
	match []group

	key       jsValue
	hasKey    bool
	params    []*exprToken
	hasParams bool
	// sliceParams holds the parameters of the slice shorthand, which the
	// original stores in the same property but as plain values.
	sliceParams []jsValue
	stack       []*exprToken

	fn       string
	filter   string
	modifier string

	// expressionSet and expression mirror the `expression` property of
	// parameter and subexpression end tokens.
	expressionSet bool
	expression    bool

	precedence int
	assoc      int
	operator   string

	cleanup bool
}

type exprHandler struct {
	typ       string
	next      []string
	match     func(string) []group
	validate  func(m []group, tokens []*exprToken) bool
	transform func(m []group, tokens []*exprToken) string
	compile   func(tok *exprToken, stack *[]*exprToken, output *[]*exprToken)
	parse     func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, nextToken *exprToken)
}

var (
	setOperations = []string{
		etFilter, etUnary, etBinary, etArrayEnd, etObjectEnd, etParamEnd,
		etSubEnd, etComma, etTest,
	}
	setExpressions = []string{
		etFunction, etBool, etString, etVariable, etNumber, etNull, etContext,
		etParamStart, etArrayStart, etObjectStart, etSubStart, etUnary,
	}
	setOperationsExtended = append(append([]string{}, setOperations...),
		etKeyPeriod, etKeyBrackets, etSlice)
)

func concatTypes(base []string, extra ...string) []string {
	out := append([]string{}, base...)
	return append(out, extra...)
}

var exprHandlers []*exprHandler
var exprHandlerByType map[string]*exprHandler

func init() {
	exprHandlers = []*exprHandler{
		{
			typ:   etTest,
			next:  concatTypes(setOperations, etParamStart),
			match: matchTest,
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.filter = tok.match[2].s
				if tok.match[1].ok {
					tok.modifier = tok.match[1].s
				}
				tok.match = nil
				tok.value = undefined
				*output = append(*output, tok)
			},
			parse: func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
				value := popValue(stack)
				params := parseParams(st, tok, context)
				result := runTest(tok.filter, value, params)
				if tok.modifier == "not" {
					*stack = append(*stack, !truthy(result))
				} else {
					*stack = append(*stack, result)
				}
			},
		},
		{
			typ:   etComma,
			next:  concatTypes(setExpressions, etArrayEnd, etObjectEnd),
			match: matchLiteral(","),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.match = nil
				tok.value = undefined
				for i := len(*stack) - 1; i >= 0; i-- {
					stackToken := (*stack)[len(*stack)-1]
					*stack = (*stack)[:len(*stack)-1]
					if stackToken.typ == etObjectStart || stackToken.typ == etParamStart ||
						stackToken.typ == etArrayStart {
						*stack = append(*stack, stackToken)
						break
					}
					*output = append(*output, stackToken)
				}
				*output = append(*output, tok)
			},
		},
		{
			typ:   etNumber,
			next:  setOperations,
			match: matchNumber,
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.value = toNumber(tok.value)
				*output = append(*output, tok)
			},
			parse: parsePushValue,
		},
		{
			typ:   etBinary,
			next:  setExpressions,
			match: matchBinary,
			transform: func(m []group, tokens []*exprToken) string {
				switch m[0].s {
				case "and(", "or(", "in(", "not in(":
					// The original assigns the second capture group, which is
					// not set for these alternations, leaving the token value
					// undefined.
					if m[2].ok {
						tokens[len(tokens)-1].value = m[2].s
					} else {
						tokens[len(tokens)-1].value = undefined
					}
					return m[0].s
				default:
					return ""
				}
			},
			compile: compileBinary,
			parse:   parseBinary,
		},
		{
			typ:     etUnary,
			next:    setExpressions,
			match:   matchUnary,
			compile: compileUnary,
			parse: func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
				operatorParse(st, toStringValue(tok.value), stack)
			},
		},
		{
			typ:   etString,
			next:  setOperationsExtended,
			match: matchString,
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				value := toStringValue(tok.value)
				tok.match = nil
				if len(value) > 0 && value[0] == '"' {
					value = replaceFirst(value, "\\\"", "\"")
				} else {
					value = replaceFirst(value, "\\'", "'")
				}
				value = utf16Slice(value, 1, utf16Len(value)-1)
				value = replaceAllLiteral(value, "\\n", "\n")
				value = replaceAllLiteral(value, "\\r", "\r")
				tok.value = value
				*output = append(*output, tok)
			},
			parse: parsePushValue,
		},
		{
			typ:   etSubStart,
			next:  concatTypes(setExpressions, etSubEnd),
			match: matchLiteral("("),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.value = "("
				*output = append(*output, tok)
				*stack = append(*stack, tok)
			},
			parse: parsePushToken,
		},
		{
			typ:      etSubEnd,
			next:     setOperationsExtended,
			match:    matchLiteral(")"),
			validate: validateSubEnd,
			compile:  compileSubEnd,
			parse: func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
				if tok.expression {
					*stack = append(*stack, exprParse(st, tok.params, context, false))
					return
				}
				throwTwig("Unexpected subexpression end when token is not marked as an expression")
			},
		},
		{
			typ:   etParamStart,
			next:  concatTypes(setExpressions, etParamEnd),
			match: matchLiteral("("),
			validate: func(m []group, tokens []*exprToken) bool {
				if len(tokens) == 0 {
					return false
				}
				last := tokens[len(tokens)-1]
				s, ok := last.value.(string)
				if !ok {
					switch last.value.(type) {
					case nil:
						panic(typeError("Cannot read properties of null (reading 'trim')"))
					case undefinedT:
						panic(typeError("Cannot read properties of undefined (reading 'trim')"))
					}
					panic(typeError("lastToken.value.trim is not a function"))
				}
				return !containsString(reservedWords, trimJSWhitespace(s))
			},
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				*output = append(*output, tok)
				*stack = append(*stack, tok)
			},
			parse: parsePushToken,
		},
		{
			typ:     etParamEnd,
			next:    setOperationsExtended,
			match:   matchLiteral(")"),
			compile: compileParamEnd,
			parse:   parseParamEnd,
		},
		{
			typ:   etSlice,
			next:  setOperationsExtended,
			match: matchSlice,
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				sliceRange := jsSplit(tok.match[1].s, ":")
				sliceStart := sliceRange[0]
				sliceEnd := ""
				if len(sliceRange) > 1 {
					sliceEnd = sliceRange[1]
				}
				tok.value = "slice"
				if sliceEnd == "" {
					tok.sliceParams = []jsValue{sliceStart}
				} else {
					tok.sliceParams = []jsValue{sliceStart, sliceEnd}
				}
				tok.hasParams = true
				*output = append(*output, tok)
			},
			parse: parseSlice,
		},
		{
			typ:   etArrayStart,
			next:  concatTypes(setExpressions, etArrayEnd),
			match: matchLiteral("["),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				*output = append(*output, tok)
				*stack = append(*stack, tok)
			},
			parse: parsePushToken,
		},
		{
			typ:   etArrayEnd,
			next:  setOperationsExtended,
			match: matchLiteral("]"),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				for i := len(*stack) - 1; i >= 0; i-- {
					stackToken := (*stack)[len(*stack)-1]
					*stack = (*stack)[:len(*stack)-1]
					if stackToken.typ == etArrayStart {
						break
					}
					*output = append(*output, stackToken)
				}
				*output = append(*output, tok)
			},
			parse: func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
				newArray := []jsValue{}
				arrayEnded := false
				for len(*stack) > 0 {
					value := popValue(stack)
					if t := asToken(value); t != nil && t.typ == etArrayStart {
						arrayEnded = true
						break
					}
					newArray = append([]jsValue{value}, newArray...)
				}
				if !arrayEnded {
					throwTwig("Expected end of array.")
				}
				*stack = append(*stack, newArr(newArray...))
			},
		},
		{
			typ:   etObjectStart,
			next:  concatTypes(setExpressions, etObjectEnd),
			match: matchLiteral("{"),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				*output = append(*output, tok)
				*stack = append(*stack, tok)
			},
			parse: parsePushToken,
		},
		{
			typ:   etObjectEnd,
			next:  setOperationsExtended,
			match: matchLiteral("}"),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				for i := len(*stack) - 1; i >= 0; i-- {
					stackToken := (*stack)[len(*stack)-1]
					*stack = (*stack)[:len(*stack)-1]
					if stackToken != nil && stackToken.typ == etObjectStart {
						break
					}
					*output = append(*output, stackToken)
				}
				*output = append(*output, tok)
			},
			parse: parseObjectEnd,
		},
		{
			typ:   etFilter,
			next:  concatTypes(setOperationsExtended, etParamStart),
			match: matchFilter,
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.value = tok.match[1].s
				*output = append(*output, tok)
			},
			parse: func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
				input := popValue(stack)
				params := parseParams(st, tok, context)
				*stack = append(*stack, applyFilter(st, toStringValue(tok.value), input, params))
			},
		},
		{
			typ:   etFunction,
			next:  []string{etParamStart},
			match: matchFunction,
			validate: func(m []group, tokens []*exprToken) bool {
				return m[1].s != "" && !containsString(reservedWords, m[1].s)
			},
			transform: func(m []group, tokens []*exprToken) string {
				return "("
			},
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.fn = tok.match[1].s
				tok.match = nil
				tok.value = undefined
				*output = append(*output, tok)
			},
			parse: parseFunction,
		},
		{
			typ:   etVariable,
			next:  concatTypes(setOperationsExtended, etParamStart),
			match: matchVariable,
			validate: func(m []group, tokens []*exprToken) bool {
				return !containsString(reservedWords, m[0].s)
			},
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				*output = append(*output, tok)
			},
			parse: func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
				name := toStringValue(tok.value)
				value := resolveValue(st, context.Get(name), context, nil, nil, nil)
				if st.options().strictVariables && isUndef(value) {
					throwTwig("Variable \"" + name + "\" does not exist.")
				}
				*stack = append(*stack, value)
			},
		},
		{
			typ:   etKeyPeriod,
			next:  concatTypes(setOperationsExtended, etParamStart),
			match: matchKeyPeriod,
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.key = tok.match[1].s
				tok.hasKey = true
				tok.match = nil
				tok.value = undefined
				*output = append(*output, tok)
			},
			parse: parseKeyPeriod,
		},
		{
			typ:   etKeyBrackets,
			next:  concatTypes(setOperationsExtended, etParamStart),
			match: matchKeyBrackets,
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				match := tok.match[1].s
				tok.value = undefined
				tok.match = nil
				tok.stack = compileExpression(match)
				*output = append(*output, tok)
			},
			parse: parseKeyBrackets,
		},
		{
			typ:   etNull,
			next:  setOperations,
			match: matchAlternatives("null", "NULL", "none", "NONE"),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.match = nil
				tok.value = nil
				*output = append(*output, tok)
			},
			parse: parsePushValue,
		},
		{
			typ:   etContext,
			next:  concatTypes(setOperationsExtended, etParamStart),
			match: matchLiteral("_context"),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				*output = append(*output, tok)
			},
			parse: func(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
				*stack = append(*stack, context)
			},
		},
		{
			typ:   etBool,
			next:  setOperations,
			match: matchAlternatives("true", "TRUE", "false", "FALSE"),
			compile: func(tok *exprToken, stack, output *[]*exprToken) {
				tok.value = jsToLowerCase(tok.match[0].s) == "true"
				tok.match = nil
				*output = append(*output, tok)
			},
			parse: parsePushValue,
		},
	}

	exprHandlerByType = map[string]*exprHandler{}
	for _, h := range exprHandlers {
		exprHandlerByType[h.typ] = h
	}
}

func parsePushValue(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
	*stack = append(*stack, tok.value)
}

func parsePushToken(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
	*stack = append(*stack, tok)
}

func popValue(stack *[]jsValue) jsValue {
	if len(*stack) == 0 {
		return undefined
	}
	v := (*stack)[len(*stack)-1]
	*stack = (*stack)[:len(*stack)-1]
	return v
}

func asToken(v jsValue) *exprToken {
	t, ok := v.(*exprToken)
	if !ok {
		return nil
	}
	return t
}

// parseParams mirrors the parseParams helper: it returns false when the token
// carries no parameters.
func parseParams(st *parseState, tok *exprToken, context *jsObj) jsValue {
	if tok.hasParams && tok.sliceParams != nil {
		return newArr(tok.sliceParams...)
	}
	if tok.params != nil {
		return exprParse(st, tok.params, context, false)
	}
	return false
}

func compileBinary(tok *exprToken, stack, output *[]*exprToken) {
	tok.match = nil

	value, isStr := tok.value.(string)
	if !isStr {
		panic(typeError("token.value.match is not a function"))
	}
	if matchQuestionColon(value) {
		value = "?:"
	}
	value = trimJSWhitespace(value)
	tok.value = value
	operator := operatorLookup(value, tok)

	popWhile(stack, output, operator)

	if value == ":" {
		if len(*stack) > 0 && toStringValue((*stack)[len(*stack)-1].value) == "?" {
			// A ternary: the original keeps neither the operator nor the token.
			return
		}
		if len(*output) == 0 {
			panic(typeError("Cannot read properties of undefined (reading 'type')"))
		}
		keyToken := (*output)[len(*output)-1]
		*output = (*output)[:len(*output)-1]

		switch {
		case keyToken.typ == etString || keyToken.typ == etVariable:
			tok.key = toStringValue(keyToken.value)
			tok.hasKey = true
		case keyToken.typ == etNumber:
			tok.key = toStringValue(keyToken.value)
			tok.hasKey = true
		case keyToken.expression && (keyToken.typ == etParamEnd || keyToken.typ == etSubEnd):
			tok.params = keyToken.params
		default:
			throwTwig("Unexpected value before ':' of " + keyToken.typ + " = " +
				toStringValue(keyToken.value))
		}

		*output = append(*output, tok)
		return
	}

	*stack = append(*stack, operator)
}

func compileUnary(tok *exprToken, stack, output *[]*exprToken) {
	tok.match = nil
	value := trimJSWhitespace(toStringValue(tok.value))
	tok.value = value
	operator := operatorLookup(value, tok)
	popWhile(stack, output, operator)
	*stack = append(*stack, operator)
}

func popWhile(stack, output *[]*exprToken, operator *exprToken) {
	for len(*stack) > 0 {
		top := (*stack)[len(*stack)-1]
		if top.typ != etUnary && top.typ != etBinary {
			break
		}
		if (operator.assoc == assocLeftToRight && operator.precedence >= top.precedence) ||
			(operator.assoc == assocRightToLeft && operator.precedence > top.precedence) {
			*stack = (*stack)[:len(*stack)-1]
			*output = append(*output, top)
			continue
		}
		break
	}
}

func parseBinary(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
	if tok.hasKey && truthy(tok.key) {
		*stack = append(*stack, tok)
		return
	}
	if tok.params != nil {
		key := exprParse(st, tok.params, context, false)
		tok.key = key
		tok.hasKey = true
		*stack = append(*stack, tok)
		if !truthy(context.Get("loop")) {
			tok.params = nil
		}
		return
	}
	operatorParse(st, toStringValue(tok.value), stack)
}

func validateSubEnd(m []group, tokens []*exprToken) bool {
	i := len(tokens) - 1
	foundSubexpressionStart := false
	nextSubexpressionStartInvalid := false
	unclosedParameterCount := 0

	for !foundSubexpressionStart && i >= 0 {
		token := tokens[i]
		foundSubexpressionStart = token.typ == etSubStart

		if foundSubexpressionStart && nextSubexpressionStartInvalid {
			nextSubexpressionStartInvalid = false
			foundSubexpressionStart = false
		}

		switch token.typ {
		case etParamStart:
			unclosedParameterCount++
		case etParamEnd:
			unclosedParameterCount--
		case etSubEnd:
			nextSubexpressionStartInvalid = true
		}

		i--
	}

	return foundSubexpressionStart && unclosedParameterCount == 0
}

func compileSubEnd(tok *exprToken, stack, output *[]*exprToken) {
	endToken := tok

	stackToken := popToken(stack)
	for len(*stack) > 0 && (stackToken == nil || stackToken.typ != etSubStart) {
		*output = append(*output, stackToken)
		stackToken = popToken(stack)
	}

	paramStack := []*exprToken{}
	cur := tok
	for cur == nil || cur.typ != etSubStart {
		paramStack = append([]*exprToken{cur}, paramStack...)
		cur = popToken(output)
		if cur == nil {
			panic(typeError("Cannot read properties of undefined (reading 'type')"))
		}
	}
	paramStack = append([]*exprToken{cur}, paramStack...)

	var top *exprToken
	if len(*stack) > 0 {
		top = (*stack)[len(*stack)-1]
	}

	if top == nil || (top.typ != etFunction && top.typ != etFilter &&
		top.typ != etTest && top.typ != etKeyBrackets) {
		endToken.expressionSet = true
		endToken.expression = true
		paramStack = paramStack[:len(paramStack)-1]
		paramStack = paramStack[1:]
		endToken.params = paramStack
		*output = append(*output, endToken)
	} else {
		endToken.expressionSet = true
		endToken.expression = false
		top.params = paramStack
	}
}

func compileParamEnd(tok *exprToken, stack, output *[]*exprToken) {
	endToken := tok

	stackToken := popToken(stack)
	for len(*stack) > 0 && (stackToken == nil || stackToken.typ != etParamStart) {
		*output = append(*output, stackToken)
		stackToken = popToken(stack)
	}

	paramStack := []*exprToken{}
	cur := tok
	for cur == nil || cur.typ != etParamStart {
		paramStack = append([]*exprToken{cur}, paramStack...)
		cur = popToken(output)
		if cur == nil {
			panic(typeError("Cannot read properties of undefined (reading 'type')"))
		}
	}
	paramStack = append([]*exprToken{cur}, paramStack...)

	var prev *exprToken
	if len(*output) > 0 {
		prev = (*output)[len(*output)-1]
	}

	if prev == nil || (prev.typ != etFunction && prev.typ != etFilter &&
		prev.typ != etTest && prev.typ != etKeyBrackets) {
		endToken.expressionSet = true
		endToken.expression = true
		paramStack = paramStack[:len(paramStack)-1]
		paramStack = paramStack[1:]
		endToken.params = paramStack
		*output = append(*output, endToken)
	} else {
		endToken.expressionSet = true
		endToken.expression = false
		prev.params = paramStack
	}
}

func popToken(list *[]*exprToken) *exprToken {
	if len(*list) == 0 {
		return nil
	}
	t := (*list)[len(*list)-1]
	*list = (*list)[:len(*list)-1]
	return t
}

func parseParamEnd(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
	if tok.expression {
		*stack = append(*stack, exprParse(st, tok.params, context, false))
		return
	}

	newArray := []jsValue{}
	arrayEnded := false
	for len(*stack) > 0 {
		value := popValue(stack)
		if t := asToken(value); t != nil && t.typ == etParamStart {
			arrayEnded = true
			break
		}
		newArray = append([]jsValue{value}, newArray...)
	}
	if !arrayEnded {
		throwTwig("Expected end of parameter set.")
	}
	*stack = append(*stack, newArr(newArray...))
}

func parseObjectEnd(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
	newObject := newObj()
	objectEnded := false
	hasValue := false
	var value jsValue = nil

	for len(*stack) > 0 {
		token := popValue(stack)
		if t := asToken(token); t != nil {
			if t.typ == etObjectStart {
				objectEnded = true
				break
			}
			if (t.typ == etBinary || t.typ == etUnary) && t.hasKey && truthy(t.key) {
				if !hasValue {
					throwTwig("Missing value for key '" + toStringValue(t.key) + "' in object definition.")
				}
				newObject.Set(propertyKey(t.key), value)
				if !newObject.Has("_keys") {
					newObject.Set("_keys", newArr())
				}
				keys := newObject.Get("_keys").(*jsArr)
				keys.items = append([]jsValue{t.key}, keys.items...)
				value = nil
				hasValue = false
				continue
			}
		}
		hasValue = true
		value = token
	}

	if !objectEnded {
		throwTwig("Unexpected end of object.")
	}

	*stack = append(*stack, newObject)
}

func parseSlice(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
	input := popValue(stack)
	params := tok.sliceParams

	if s, ok := params[0].(string); ok && numberToString(parseIntString(s)) == s {
		params[0] = parseIntString(s)
	} else {
		var value jsValue = undefined
		if s, isStr := params[0].(string); isStr {
			value = context.Get(s)
		} else {
			value = context.Get(propertyKey(params[0]))
		}
		if st.options().strictVariables && isUndef(value) {
			throwTwig("Variable \"" + toStringValue(params[0]) + "\" does not exist.")
		}
		params[0] = value
	}

	if len(params) > 1 && truthy(params[1]) {
		if s, ok := params[1].(string); ok && numberToString(parseIntString(s)) == s {
			params[1] = parseIntString(s)
		} else {
			var value jsValue = undefined
			if s, isStr := params[1].(string); isStr {
				value = context.Get(s)
			} else {
				value = context.Get(propertyKey(params[1]))
			}
			if st.options().strictVariables && isUndef(value) {
				throwTwig("Variable \"" + toStringValue(params[1]) + "\" does not exist.")
			}
			if isUndef(value) {
				params = []jsValue{params[0]}
			} else {
				params[1] = value
			}
		}
	}

	tok.sliceParams = params
	*stack = append(*stack, applyFilter(st, toStringValue(tok.value), input, newArr(params...)))
}

func parseFunction(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, _ *exprToken) {
	params := parseParams(st, tok, context)

	if fn, ok := builtinFunctions[tok.fn]; ok {
		*stack = append(*stack, fn(st, applyArgs(params)))
		return
	}
	if ctxFn, ok := context.Get(tok.fn).(*jsFunc); ok {
		if arr, isArr := params.(*jsArr); isArr {
			*stack = append(*stack, ctxFn.call(arr.items))
			return
		}
		panic(typeError(toStringValue(params) + " is not iterable"))
	}
	throwTwig(tok.fn + " function does not exist and is not defined in the context")
}

// applyArgs builds the argument list the way Function.prototype.apply does.
func applyArgs(params jsValue) []jsValue {
	switch t := params.(type) {
	case *jsArr:
		return t.items
	case nil, undefinedT:
		return nil
	}

	if !isObjectValue(params) {
		panic(typeError("CreateListFromArrayLike called on non-object"))
	}

	// Any other object is treated as array like.
	length, hasLength := lengthOf(params)
	if !hasLength {
		return nil
	}
	args := make([]jsValue, 0, length)
	for i := 0; i < length; i++ {
		v, _ := getMember(params, numberToString(float64(i)))
		args = append(args, v)
	}
	return args
}

func parseKeyPeriod(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, nextToken *exprToken) {
	key := toStringValue(tok.key)
	object := popValue(stack)

	if truthy(object) && !hasOwn(object, key) && st.options().strictVariables {
		keys := jsObjectKeys(object)
		if len(keys) > 0 {
			throwTwig("Key \"" + key + "\" for object with keys \"" + joinStrings(keys, ", ") +
				"\" does not exist.")
		}
		throwTwig("Key \"" + key + "\" does not exist as the object is empty.")
	}

	params := parseParams(st, tok, context)

	var value jsValue = undefined
	if !isNullish(object) {
		if typeofObject(object) {
			if v, exists := getMember(object, key); exists {
				value = v
			} else {
				value = accessorFallback(object, key)
			}
		} else {
			value = accessorFallback(object, key)
		}
	}

	*stack = append(*stack, resolveValue(st, value, context, params, nextToken, object))
}

// accessorFallback mirrors the getX/isX accessor lookup of the original.
func accessorFallback(object jsValue, key string) jsValue {
	capitalized := capitalizeKey(key)
	if v, _ := getMember(object, "get"+capitalized); truthy(v) {
		return v
	}
	if v, _ := getMember(object, "is"+capitalized); truthy(v) {
		return v
	}
	return undefined
}

func capitalizeKey(key string) string {
	if key == "" {
		return key
	}
	return jsToUpperCase(utf16Slice(key, 0, 1)) + utf16Slice(key, 1, utf16Len(key))
}

func parseKeyBrackets(st *parseState, tok *exprToken, stack *[]jsValue, context *jsObj, nextToken *exprToken) {
	params := parseParams(st, tok, context)
	keyValue := exprParse(st, tok.stack, context, false)
	key := propertyKey(keyValue)
	object := popValue(stack)

	if truthy(object) && !hasOwn(object, key) && st.options().strictVariables {
		keys := jsObjectKeys(object)
		if len(keys) > 0 {
			throwTwig("Key \"" + key + "\" for array with keys \"" + joinStrings(keys, ", ") +
				"\" does not exist.")
		}
		throwTwig("Key \"" + key + "\" does not exist as the array is empty.")
	} else if isNullish(object) {
		*stack = append(*stack, nil)
		return
	}

	var value jsValue = nil
	if typeofObject(object) {
		if v, exists := getMember(object, key); exists {
			value = v
		}
	}

	var objContext *jsObj
	if o, ok := object.(*jsObj); ok {
		objContext = o
	} else {
		objContext = context
	}

	*stack = append(*stack, resolveValue(st, value, objContext, params, nextToken, object))
}

// resolveValue mirrors Twig.expression.resolve: function values are called.
func resolveValue(st *parseState, value jsValue, context *jsObj, params jsValue, nextToken *exprToken, object jsValue) jsValue {
	fn, ok := value.(*jsFunc)
	if !ok {
		return value
	}

	if nextToken != nil && nextToken.typ == etParamEnd {
		if nextToken.params != nil {
			params = exprParse(st, nextToken.params, context, true)
		} else {
			params = undefined
		}
		nextToken.cleanup = true
	}

	var args []jsValue
	if a, isArr := params.(*jsArr); isArr {
		args = a.items
	}
	return fn.call(args)
}

// compileExpression tokenizes and compiles an expression into its RPN stack.
func compileExpression(value string) []*exprToken {
	tokens := exprTokenize(value)
	output := []*exprToken{}
	stack := []*exprToken{}

	for len(tokens) > 0 {
		token := tokens[0]
		tokens = tokens[1:]
		handler := exprHandlerByType[token.typ]
		handler.compile(token, &stack, &output)
	}

	for len(stack) > 0 {
		output = append(output, stack[len(stack)-1])
		stack = stack[:len(stack)-1]
	}

	return output
}

// exprTokenize breaks an expression into tokens.
func exprTokenize(expression string) []*exprToken {
	tokens := []*exprToken{}
	expOffset := 0
	var next []string
	var invalidMatches []string

	for len(expression) > 0 {
		expression = trimJSWhitespace(expression)
		matchFound := false

		for _, handler := range exprHandlers {
			m := handler.match(expression)
			if m == nil {
				continue
			}

			if next != nil && !containsString(next, handler.typ) {
				invalidMatches = append(invalidMatches,
					handler.typ+" cannot follow a "+tokens[len(tokens)-1].typ+
						" at template:"+strconv.Itoa(expOffset)+" near '"+
						utf16Slice(m[0].s, 0, 20)+"...'")
				continue
			}

			if handler.validate != nil && !handler.validate(m, tokens) {
				continue
			}

			invalidMatches = nil

			token := &exprToken{typ: handler.typ, value: m[0].s, match: m}
			tokens = append(tokens, token)

			matchFound = true
			next = handler.next
			expOffset += utf16Len(m[0].s)

			rest := expression[len(m[0].s):]
			if handler.transform != nil {
				expression = handler.transform(m, tokens) + rest
			} else {
				expression = rest
			}
			break
		}

		if !matchFound {
			if len(invalidMatches) > 0 {
				throwTwig(joinStrings(invalidMatches, " OR "))
			}
			throwTwig("Unable to parse '" + expression + "' at template position" +
				strconv.Itoa(expOffset))
		}
	}

	return tokens
}

// exprParse evaluates a compiled expression stack.
func exprParse(st *parseState, tokens []*exprToken, context *jsObj, tokensAreParameters bool) jsValue {
	stack := []jsValue{}
	var loopTokenFixups []*exprToken

	for index, token := range tokens {
		if token == nil {
			continue
		}
		if token.cleanup {
			continue
		}

		var nextToken *exprToken
		if len(tokens) > index+1 {
			nextToken = tokens[index+1]
		}

		handler := exprHandlerByType[token.typ]
		if handler != nil && handler.parse != nil {
			handler.parse(st, token, &stack, context, nextToken)
		}

		if token.typ == etBinary && truthy(context.Get("loop")) {
			loopTokenFixups = append(loopTokenFixups, token)
		}
	}

	for i := len(loopTokenFixups) - 1; i >= 0; i-- {
		fixup := loopTokenFixups[i]
		if fixup.params != nil && fixup.hasKey && truthy(fixup.key) {
			fixup.hasKey = false
			fixup.key = nil
		}
	}

	if tokensAreParameters {
		params := append([]jsValue{}, stack...)
		stack = stack[:0]
		stack = append(stack, newArr(params...))
	}

	return popValue(&stack)
}

// exprParseSingle evaluates a single synthetic token, as the original does
// when it wraps block output in a string token.
func exprParseSingle(st *parseState, token *exprToken, context *jsObj) jsValue {
	return exprParse(st, []*exprToken{token}, context, false)
}

func matchQuestionColon(value string) bool {
	if len(value) == 0 || value[0] != '?' {
		return false
	}
	i := skipSpaces(value, 1)
	return i < len(value) && value[i] == ':'
}

func joinStrings(list []string, sep string) string {
	out := ""
	for i, s := range list {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
