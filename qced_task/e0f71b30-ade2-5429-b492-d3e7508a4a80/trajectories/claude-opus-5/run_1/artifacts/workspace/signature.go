package jsonata

import (
	"regexp"
	"strings"
)

// A mapping between the function signature symbols and the full plural of the
// type, used in error messages.
var arraySignatureMapping = map[string]string{
	"a": "arrays",
	"b": "booleans",
	"f": "functions",
	"n": "numbers",
	"o": "objects",
	"s": "strings",
}

type signatureParam struct {
	regex        string
	paramType    string
	array        bool
	subtype      string
	hasSubtype   bool
	context      bool
	contextRegex *regexp.Regexp
}

// signature is a parsed function signature. It validates the arguments of a
// call, filling in the context value and wrapping singletons in arrays where
// the signature asks for it.
type signature struct {
	definition string
	params     []signatureParam
	regex      *regexp.Regexp
}

// parseSignature parses a function signature, the text between the angle
// brackets included.
func parseSignature(definition string) (*signature, error) {
	// Step through the signature, one symbol at a time, building a regular
	// expression that describes the types the function accepts.
	var params []signatureParam
	var param signatureParam
	prev := -1 // index into params of the parameter last completed

	next := func() {
		params = append(params, param)
		prev = len(params) - 1
		param = signatureParam{}
	}
	findClosingBracket := func(str string, start int, open, close byte) int {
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

	for position := 1; position < len(definition); position++ {
		symbol := definition[position]
		if symbol == ':' {
			// The return type is not checked.
			break
		}
		switch symbol {
		case 's', 'n', 'b', 'l', 'o':
			param.regex = "[" + string(symbol) + "m]"
			param.paramType = string(symbol)
			next()
		case 'a':
			// Any value is normally treated as a singleton array.
			param.regex = "[asnblfom]"
			param.paramType = "a"
			param.array = true
			next()
		case 'f':
			param.regex = "f"
			param.paramType = "f"
			next()
		case 'j':
			param.regex = "[asnblom]"
			param.paramType = "j"
			next()
		case 'x':
			param.regex = "[asnblfom]"
			param.paramType = "x"
			next()
		case '-':
			if prev < 0 {
				break
			}
			params[prev].context = true
			contextRegex, err := regexp.Compile(params[prev].regex)
			if err != nil {
				return nil, err
			}
			params[prev].contextRegex = contextRegex
			params[prev].regex += "?"
		case '?', '+':
			if prev < 0 {
				break
			}
			params[prev].regex += string(symbol)
		case '(':
			endParen := findClosingBracket(definition, position, '(', ')')
			choice := definition[position+1 : endParen]
			if strings.Contains(choice, "<") {
				return nil, newError("S0402").withValue(choice).withOffset(position)
			}
			param.regex = "[" + choice + "m]"
			param.paramType = "(" + choice + ")"
			position = endParen
			next()
		case '<':
			if prev < 0 || (params[prev].paramType != "a" && params[prev].paramType != "f") {
				value := ""
				if prev >= 0 {
					value = params[prev].paramType
				}
				return nil, newError("S0401").withValue(value).withOffset(position)
			}
			endPos := findClosingBracket(definition, position, '<', '>')
			params[prev].subtype = definition[position+1 : endPos]
			params[prev].hasSubtype = true
			position = endPos
		}
	}

	pattern := "^"
	for _, p := range params {
		pattern += "(" + p.regex + ")"
	}
	pattern += "$"
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &signature{definition: definition, params: params, regex: compiled}, nil
}

// signatureSymbol returns the one letter code of a value's type, as used in
// the signature matching.
func signatureSymbol(value any) string {
	if isFunction(value) {
		return "f"
	}
	switch value.(type) {
	case string:
		return "s"
	case float64:
		return "n"
	case bool:
		return "b"
	case nullValue:
		return "l"
	case *Array:
		return "a"
	case *Object:
		return "o"
	default:
		// Any value may be undefined, and should be allowed to match.
		return "m"
	}
}

// validate checks the arguments of a call against the signature, returning
// the arguments to pass to the function.
func (s *signature) validate(args []any, context any) ([]any, error) {
	supplied := ""
	for _, arg := range args {
		supplied += signatureSymbol(arg)
	}
	match := s.regex.FindStringSubmatch(supplied)
	if match == nil {
		return nil, s.validationError(args, supplied)
	}
	var validated []any
	argIndex := 0
	for index, param := range s.params {
		var arg any
		if argIndex < len(args) {
			arg = args[argIndex]
		}
		group := match[index+1]
		if group == "" {
			if param.context && param.contextRegex != nil {
				// Substitute the context value for the missing argument,
				// provided it has a compatible type.
				if param.contextRegex.MatchString(signatureSymbol(context)) {
					validated = append(validated, context)
				} else {
					return nil, newError("T0411").withValue(context).withIndex(argIndex + 1)
				}
			} else {
				validated = append(validated, arg)
				argIndex++
			}
			continue
		}
		// The group may have matched several arguments, when the regular
		// expression ends with a '+'.
		for _, single := range strings.Split(group, "") {
			arg = nil
			if argIndex < len(args) {
				arg = args[argIndex]
			}
			if param.paramType == "a" {
				if single == "m" {
					arg = nil
				} else {
					arrayOK := true
					// Is there type information about the contents of the array?
					if param.hasSubtype {
						if single != "a" && group != param.subtype {
							arrayOK = false
						} else if single == "a" {
							items := arg.(*Array).Items
							if len(items) > 0 {
								itemType := signatureSymbol(items[0])
								if itemType != param.subtype[:1] {
									arrayOK = false
								} else {
									for _, item := range items {
										if signatureSymbol(item) != itemType {
											arrayOK = false
											break
										}
									}
								}
							}
						}
					}
					if !arrayOK {
						err := newError("T0412").withValue(arg).withIndex(argIndex + 1)
						if name, ok := arraySignatureMapping[param.subtype]; ok {
							err.withType(name)
						}
						return nil, err
					}
					// The function expects an array: if it is not one, make it so.
					if single != "a" {
						arg = NewArray(arg)
					}
				}
			}
			validated = append(validated, arg)
			argIndex++
		}
	}
	return validated, nil
}

// validationError works out which argument caused the mismatch by applying
// the signature one parameter at a time.
func (s *signature) validationError(badArgs []any, badSig string) error {
	partial := "^"
	goodTo := 0
	for _, param := range s.params {
		partial += param.regex
		re, err := regexp.Compile(partial)
		if err != nil {
			return err
		}
		loc := re.FindStringIndex(badSig)
		if loc == nil {
			break
		}
		goodTo = loc[1]
	}
	var value any
	if goodTo < len(badArgs) {
		value = badArgs[goodTo]
	}
	return newError("T0410").withValue(value).withIndex(goodTo + 1)
}
