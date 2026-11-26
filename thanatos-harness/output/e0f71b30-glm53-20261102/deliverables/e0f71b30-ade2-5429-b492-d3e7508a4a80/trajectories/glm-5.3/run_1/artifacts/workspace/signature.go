package jsonata

import (
	"strings"
)

// This file implements the function signature language: the definition
// between the angle brackets of a lambda, and of every built-in function. A
// signature describes how many arguments a function takes, their types, and
// how the supplied arguments are fixed up before the function is applied.

// arraySignatureMapping gives the plural of a type name, for error messages.
var arraySignatureMapping = map[string]string{
	"a": "arrays", "b": "booleans", "f": "functions", "n": "numbers",
	"o": "objects", "s": "strings", "j": "objects", "x": "values", "l": "nulls",
}

// Signature is a parsed function signature.
type Signature struct {
	Definition string
	params     []sigParam
}

// sigParam describes one parameter position of a signature.
type sigParam struct {
	// class is the set of type symbols that the parameter accepts.
	class string
	// quant is '\x00' for exactly one, '?' for optional and '+' for one or
	// more.
	quant byte
	// typ is the signature type of the parameter, used for array fix-ups.
	typ string
	// context marks a parameter that is filled from the context value.
	context bool
	// contextClass is the class of the context parameter, before the '?'
	// was appended.
	contextClass string
	// subtype constrains the contents of an array parameter.
	subtype string
}

// parseSignature parses a signature definition, such as "<sn:s>".
func parseSignature(signature string) (*Signature, error) {
	var params []sigParam
	param := sigParam{}
	prev := -1
	position := 1
	for position < len(signature) {
		symbol := signature[position]
		if symbol == ':' {
			// the return type is ignored
			break
		}
		next := func() {
			params = append(params, param)
			prev = len(params) - 1
			param = sigParam{}
		}
		switch symbol {
		case 's', 'n', 'b', 'l', 'o':
			param.class = string(symbol) + "m"
			param.typ = string(symbol)
			next()
		case 'a':
			// normally treat any value as singleton array
			param.class = "asnblfom"
			param.typ = "a"
			next()
		case 'f':
			param.class = "f"
			param.typ = "f"
			next()
		case 'j':
			param.class = "asnblom"
			param.typ = "j"
			next()
		case 'x':
			param.class = "asnblfom"
			param.typ = "x"
			next()
		case '-':
			// use context if param not supplied
			if prev >= 0 {
				p := &params[prev]
				p.context = true
				p.contextClass = p.class
				p.class += "?"
			}
		case '?', '+':
			if prev >= 0 {
				params[prev].class += string(symbol)
			}
		case '(':
			// choice of types - search forward for matching ')'
			endParen := findClosingBracket(signature, position, '(', ')')
			choice := signature[position+1 : endParen]
			if strings.ContainsRune(choice, '<') {
				return nil, &Error{Code: "S0402", Value: Str(choice), Position: intPtr(position)}
			}
			param.class = choice + "m"
			param.typ = "(" + choice + ")"
			position = endParen
			next()
		case '<':
			// type parameter - can only be applied to 'a' and 'f'
			if prev >= 0 && (params[prev].typ == "a" || params[prev].typ == "f") {
				endPos := findClosingBracket(signature, position, '<', '>')
				params[prev].subtype = signature[position+1 : endPos]
				position = endPos
			} else {
				typ := ""
				if prev >= 0 {
					typ = params[prev].typ
				}
				return nil, &Error{Code: "S0401", Value: Str(typ), Position: intPtr(position)}
			}
		}
		position++
	}
	// The position recorded for an error is the offset of the offending
	// symbol, which the parser adds to the position of the '<'.
	for i := range params {
		params[i].class = strings.Map(func(r rune) rune { return r }, params[i].class)
	}
	return &Signature{Definition: signature, params: params}, nil
}

// findClosingBracket returns the position of the symbol that balances the
// open symbol at start.
func findClosingBracket(str string, start int, open, close byte) int {
	depth := 1
	position := start
	for position < len(str) {
		position++
		if position >= len(str) {
			break
		}
		switch str[position] {
		case close:
			depth--
			if depth == 0 {
				return position
			}
		case open:
			depth++
		}
	}
	return position
}

// intPtr returns a pointer to an int.
func intPtr(i int) *int { return &i }

// getSymbol returns the signature type symbol of a value.
func getSymbol(v Value) string {
	if isFunction(v) {
		return "f"
	}
	switch v.Kind {
	case KindString:
		return "s"
	case KindNumber:
		return "n"
	case KindBool:
		return "b"
	case KindNull:
		return "l"
	case KindArray:
		return "a"
	case KindObject:
		return "o"
	}
	// any value can be undefined, but should be allowed to match
	return "m"
}

// validateArgs checks the arguments against the signature and returns the
// fixed-up arguments, or the error that the reference implementation raises.
func (s *Signature) validateArgs(args []Value, context Value) ([]Value, error) {
	var supplied strings.Builder
	for _, arg := range args {
		supplied.WriteString(getSymbol(arg))
	}
	sig := supplied.String()
	matches, ok := matchSigParams(s.params, sig)
	if !ok {
		return nil, s.throwValidationError(args, sig)
	}
	var validated []Value
	argIndex := 0
	for index, param := range s.params {
		arg := Undefined()
		if argIndex < len(args) {
			arg = args[argIndex]
		}
		match := matches[index]
		if match == "" {
			if param.context {
				// substitute the context value for the missing argument, after
				// checking that it is the right type
				contextType := getSymbol(context)
				if strings.ContainsRune(param.contextClass, rune(contextType[0])) {
					validated = append(validated, context)
				} else {
					idx := float64(argIndex + 1)
					return nil, &Error{Code: "T0411", Value: context, Index: &idx}
				}
			} else {
				validated = append(validated, arg)
				argIndex++
			}
			continue
		}
		// the match may cover several arguments (when the regex ends with a
		// '+'); split it into single symbols
		for _, single := range match {
			if argIndex < len(args) {
				arg = args[argIndex]
			} else {
				arg = Undefined()
			}
			if param.typ == "a" {
				if single == 'm' {
					// missing (undefined)
					arg = Undefined()
				} else {
					arrayOK := true
					if param.subtype != "" {
						if single != 'a' && match != param.subtype {
							arrayOK = false
						} else if single == 'a' {
							items := []Value(nil)
							if arg.Kind == KindArray {
								items = arg.A.Items
							}
							if len(items) > 0 {
								itemType := getSymbol(items[0])
								if itemType != param.subtype[:1] {
									arrayOK = false
								} else {
									for _, val := range items {
										if getSymbol(val) != itemType {
											arrayOK = false
											break
										}
									}
								}
							}
						}
					}
					if !arrayOK {
						idx := float64(argIndex + 1)
						typ := arraySignatureMapping[param.subtype]
						return nil, &Error{Code: "T0412", Value: arg, Index: &idx, Type: typ}
					}
					// the function expects an array; if it is not one, make it
					// so
					if single != 'a' {
						arg = Arr(NewArray(arg))
					}
				}
				validated = append(validated, arg)
				argIndex++
			} else {
				validated = append(validated, arg)
				argIndex++
			}
		}
	}
	return validated, nil
}

// throwValidationError locates the argument that fails to match and returns
// the error for it.
func (s *Signature) throwValidationError(badArgs []Value, badSig string) error {
	goodTo := 0
	for index := 0; index < len(s.params); index++ {
		length, ok := matchSigPrefix(s.params[:index+1], badSig)
		if !ok {
			var value Value
			if goodTo < len(badArgs) {
				value = badArgs[goodTo]
			}
			idx := float64(goodTo + 1)
			return &Error{Code: "T0410", Value: value, Index: &idx}
		}
		goodTo = length
	}
	// it got this far because of extraneous arguments
	var value Value
	if goodTo < len(badArgs) {
		value = badArgs[goodTo]
	}
	idx := float64(goodTo + 1)
	return &Error{Code: "T0410", Value: value, Index: &idx}
}

// matchSigParams matches a signature string against the whole pattern,
// returning the substring matched by each parameter, exactly as the regular
// expression that the reference implementation builds would.
func matchSigParams(params []sigParam, s string) ([]string, bool) {
	groups := make([]string, len(params))
	var rec func(i, pos int) bool
	rec = func(i, pos int) bool {
		if i == len(params) {
			return pos == len(s)
		}
		p := params[i]
		switch p.quantOf() {
		case '?':
			// greedy: try one symbol first, then none
			if pos < len(s) && classHas(p, s[pos]) {
				if rec(i+1, pos+1) {
					groups[i] = s[pos : pos+1]
					return true
				}
			}
			if rec(i+1, pos) {
				groups[i] = ""
				return true
			}
			return false
		case '+':
			// greedy: consume as many as possible, then give back one at a time
			k := pos
			for k < len(s) && classHas(p, s[k]) {
				k++
			}
			for n := k; n > pos; n-- {
				if rec(i+1, n) {
					groups[i] = s[pos:n]
					return true
				}
			}
			return false
		default:
			if pos < len(s) && classHas(p, s[pos]) {
				if rec(i+1, pos+1) {
					groups[i] = s[pos : pos+1]
					return true
				}
			}
			return false
		}
	}
	if !rec(0, 0) {
		return nil, false
	}
	return groups, true
}

// matchSigPrefix matches a pattern against a prefix of the signature string,
// returning the number of symbols that it matched.
func matchSigPrefix(params []sigParam, s string) (int, bool) {
	var best = -1
	var rec func(i, pos int) bool
	rec = func(i, pos int) bool {
		if i == len(params) {
			best = pos
			return true
		}
		p := params[i]
		switch p.quantOf() {
		case '?':
			if pos < len(s) && classHas(p, s[pos]) {
				if rec(i+1, pos+1) {
					return true
				}
			}
			return rec(i+1, pos)
		case '+':
			k := pos
			for k < len(s) && classHas(p, s[k]) {
				k++
			}
			for n := k; n > pos; n-- {
				if rec(i+1, n) {
					return true
				}
			}
			return false
		default:
			if pos < len(s) && classHas(p, s[pos]) {
				return rec(i+1, pos+1)
			}
			return false
		}
	}
	if rec(0, 0) {
		return best, true
	}
	return 0, false
}

// quantOf returns the quantifier of a parameter's class.
func (p sigParam) quantOf() byte {
	if p.class == "" {
		return 0
	}
	switch p.class[len(p.class)-1] {
	case '?':
		return '?'
	case '+':
		return '+'
	}
	return 0
}

// classHas reports whether the parameter accepts the symbol, ignoring the
// quantifier.
func classHas(p sigParam, symbol byte) bool {
	class := p.class
	for i := len(class) - 1; i >= 0; i-- {
		if class[i] == '?' || class[i] == '+' {
			continue
		}
		if class[i] == symbol {
			return true
		}
	}
	return false
}
