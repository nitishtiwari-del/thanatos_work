package twig

import "strings"

type nodeKind int

const (
	ndRaw nodeKind = iota
	ndOutput
	ndLogic
)

// node is a compiled template token.
type node struct {
	kind  nodeKind
	value string
	stack []*exprToken
	logic *logicToken
}

// compileTokens turns high level tokens into the compiled token list.
func compileTokens(tpl *Template, tokens []rawToken) (out []*node) {
	err := catchThrown(func() {
		out = compileTokensInner(tpl, tokens)
	})
	if err != nil {
		if readErrorType(err) == "TwigException" && !err.hasFile {
			err.file = tpl.id
			err.hasFile = tpl.id != ""
		}
		panic(err)
	}
	return out
}

func compileTokensInner(tpl *Template, tokens []rawToken) []*node {
	output := []*node{}
	stack := []*logicToken{}
	intermediateOutput := []*node{}

	push := func(n *node) {
		if len(stack) > 0 {
			intermediateOutput = append(intermediateOutput, n)
		} else {
			output = append(output, n)
		}
	}

	compileOutput := func(token rawToken) {
		push(&node{kind: ndOutput, stack: compileExpression(token.value)})
	}

	compileLogic := func(token rawToken) {
		logicToken := logicCompile(tpl, token.value)

		handler := logicHandlers[logicToken.typ]
		open := handler.open
		next := handler.next

		if !open {
			if len(stack) == 0 {
				panic(typeError("Cannot read properties of undefined (reading 'type')"))
			}
			prevToken := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			prevHandler := logicHandlers[prevToken.typ]

			if !containsString(prevHandler.next, logicToken.typ) {
				panic(jsError(logicToken.typ + " not expected after a " + prevToken.typ))
			}

			prevToken.output = append(prevToken.output, intermediateOutput...)
			intermediateOutput = []*node{}

			push(&node{kind: ndLogic, logic: prevToken})
		}

		if len(next) > 0 {
			if len(stack) > 0 {
				prevToken := stack[len(stack)-1]
				prevToken.output = append(prevToken.output, intermediateOutput...)
				intermediateOutput = []*node{}
			}
			stack = append(stack, logicToken)
		} else if open {
			push(&node{kind: ndLogic, logic: logicToken})
		}
	}

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]

		var prevOutput, prevIntermediateOutput *node
		if len(output) > 0 {
			prevOutput = output[len(output)-1]
		}
		if len(intermediateOutput) > 0 {
			prevIntermediateOutput = intermediateOutput[len(intermediateOutput)-1]
		}

		switch token.kind {
		case tkRaw:
			push(&node{kind: ndRaw, value: token.value})

		case tkLogic:
			compileLogic(token)

		case tkComment:
			// Comments are ignored.

		case tkOutput:
			compileOutput(token)

		case tkLogicWSPre, tkLogicWSPost, tkLogicWSBoth,
			tkOutputWSPre, tkOutputWSPost, tkOutputWSBoth:
			if token.kind != tkOutputWSPost && token.kind != tkLogicWSPost {
				if prevOutput != nil && prevOutput.kind == ndRaw {
					prevOutput.value = trimJSWhitespaceRight(prevOutput.value)
				}
				if prevIntermediateOutput != nil && prevIntermediateOutput.kind == ndRaw {
					prevIntermediateOutput.value = trimJSWhitespaceRight(prevIntermediateOutput.value)
				}
			}

			switch token.kind {
			case tkOutputWSPre, tkOutputWSPost, tkOutputWSBoth:
				compileOutput(token)
			case tkLogicWSPre, tkLogicWSPost, tkLogicWSBoth:
				compileLogic(token)
			}

			if token.kind != tkOutputWSPre && token.kind != tkLogicWSPre {
				if i+1 < len(tokens) && tokens[i+1].kind == tkRaw {
					tokens[i+1].value = trimJSWhitespaceLeft(tokens[i+1].value)
				}
			}
		}
	}

	if len(stack) > 0 {
		unclosedToken := stack[len(stack)-1]
		panic(jsError("Unable to find an end tag for " + unclosedToken.typ +
			", expecting one of undefined"))
	}

	return output
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// prepare tokenizes and compiles a string template.
func prepare(tpl *Template, data string) []*node {
	return compileTokens(tpl, tokenize(data))
}

// outputJoin mirrors Twig.output: it joins the parsed output and escapes it
// when autoescaping is enabled.
func outputJoin(tpl *Template, output []jsValue) jsValue {
	autoescape := tpl.options.autoescape
	if !truthyOption(autoescape) {
		return joinValues(output)
	}

	strategy := "html"
	if s, ok := autoescape.(string); ok {
		strategy = s
	}

	escaped := make([]jsValue, len(output))
	for i, str := range output {
		if truthy(str) && !markupMatches(str, strategy) {
			str = filterEscape(nil, str, []jsValue{strategy})
		}
		escaped[i] = str
	}

	if len(escaped) == 0 {
		return ""
	}

	joined := joinValues(escaped)
	if joined == "" {
		return ""
	}

	return markup(joined, true)
}

// markupMatches reports whether the value is already escaped for the strategy.
func markupMatches(v jsValue, strategy string) bool {
	m, ok := v.(*jsMarkup)
	if !ok {
		return false
	}
	if b, isBool := m.strategy.(bool); isBool && b {
		return true
	}
	if s, isStr := m.strategy.(string); isStr {
		if s == strategy {
			return true
		}
		if strategy == "html" && s == "html_attr" {
			return true
		}
	}
	return false
}

func truthyOption(v jsValue) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t != ""
	case nil:
		return false
	}
	return true
}

// joinValues joins values the way Array.prototype.join(”) does.
func joinValues(values []jsValue) string {
	var b strings.Builder
	for _, v := range values {
		if isNullish(v) {
			continue
		}
		b.WriteString(toStringValue(v))
	}
	return b.String()
}
