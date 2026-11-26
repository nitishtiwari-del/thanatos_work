/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"regexp"
	"strings"
)

// arraySignatureMapping maps the signature symbols of an array's type
// parameter to the plural of the type name, for error messages.
var arraySignatureMapping = map[string]string{
	"a": "arrays",
	"b": "booleans",
	"f": "functions",
	"n": "numbers",
	"o": "objects",
	"s": "strings",
}

// signatureParam is one parameter of a function signature.
type signatureParam struct {
	// regex is the pattern that the type symbols of the arguments must match.
	regex string
	// typ is the parameter's type, e.g. "n" or "(sf)".
	typ string
	// context is true when the context value is supplied for a missing
	// argument.
	context bool
	// contextRegex is the pattern the context value's type must match.
	contextRegex string
	// array is true for parameters that accept any value as a singleton array.
	array bool
	// subtype constrains the type of the items of an array parameter.
	subtype string
}

// parseSignature parses a function signature definition, between the angle
// brackets, and returns the signature it defines.
func parseSignature(signature string) (*Signature, error) {
	position := 1
	var params []signatureParam
	param := signatureParam{}
	var prevParam *signatureParam
	for position < len(signature) {
		symbol := string(signature[position])
		if symbol == ":" {
			// the return type is ignored
			break
		}
		next := func() {
			params = append(params, param)
			prevParam = &params[len(params)-1]
			param = signatureParam{}
		}
		switch symbol {
		case "s", "n", "b", "l", "o":
			param.regex = "[" + symbol + "m]"
			param.typ = symbol
			next()
		case "a":
			param.regex = "[asnblfom]"
			param.typ = symbol
			param.array = true
			next()
		case "f":
			param.regex = "f"
			param.typ = symbol
			next()
		case "j":
			param.regex = "[asnblom]"
			param.typ = symbol
			next()
		case "x":
			param.regex = "[asnblfom]"
			param.typ = symbol
			next()
		case "-":
			if prevParam != nil {
				prevParam.context = true
				prevParam.contextRegex = prevParam.regex
				prevParam.regex += "?"
			}
		case "?", "+":
			if prevParam != nil {
				prevParam.regex += symbol
			}
		case "(":
			endParen := findClosingBracket(signature, position, "(", ")")
			choice := signature[position+1 : endParen]
			if strings.Contains(choice, "<") {
				return nil, newError("S0402", "value", choice, "offset", position)
			}
			param.regex = "[" + choice + "m]"
			param.typ = "(" + choice + ")"
			position = endParen
			next()
		case "<":
			if prevParam != nil && (prevParam.typ == "a" || prevParam.typ == "f") {
				endPos := findClosingBracket(signature, position, "<", ">")
				prevParam.subtype = signature[position+1 : endPos]
				position = endPos
			} else {
				var typ string
				if prevParam != nil {
					typ = prevParam.typ
				}
				return nil, newError("S0401", "value", typ, "offset", position)
			}
		}
		position++
	}
	var sb strings.Builder
	sb.WriteString("^")
	for _, p := range params {
		sb.WriteString("(" + p.regex + ")")
	}
	sb.WriteString("$")
	regex, err := regexp.Compile(sb.String())
	if err != nil {
		return nil, newHostError(err)
	}
	return &Signature{Definition: signature, params: params, regex: regex}, nil
}

// findClosingBracket returns the position of the symbol that balances the
// opening symbol at the given position.
func findClosingBracket(str string, start int, openSymbol, closeSymbol string) int {
	depth := 1
	position := start
	for position < len(str) {
		position++
		symbol := ""
		if position < len(str) {
			symbol = string(str[position])
		}
		if symbol == closeSymbol {
			depth--
			if depth == 0 {
				break
			}
		} else if symbol == openSymbol {
			depth++
		}
	}
	return position
}

// symbolForValue returns the type symbol of a value: f for functions, s for
// strings, n for numbers, b for booleans, l for null, a for arrays, o for
// objects, and m for a missing (undefined) value.
func symbolForValue(value Value) string {
	switch value.(type) {
	case Undefined:
		return "m"
	case nil:
		return "l"
	case bool:
		return "b"
	case float64:
		return "n"
	case string:
		return "s"
	case *Array:
		return "a"
	case *Function:
		return "f"
	}
	// any other value is an object, as far as the host runtime is concerned
	return "o"
}

// validate checks the arguments of a function call against the signature, and
// returns the arguments with which the function is invoked: a missing argument
// whose parameter accepts the context value is replaced by the context value,
// and values that a parameter of type a accepts are wrapped in a singleton
// array.
func (s *Signature) validate(args []Value, context Value) ([]Value, error) {
	var supplied strings.Builder
	for _, arg := range args {
		supplied.WriteString(symbolForValue(arg))
	}
	match := s.regex.FindStringSubmatch(supplied.String())
	if match == nil {
		return nil, s.validationError(args, supplied.String())
	}
	var validatedArgs []Value
	argIndex := 0
	for index, param := range s.params {
		group := match[index+1]
		if group == "" {
			if param.context && param.contextRegex != "" {
				// substitute the context value for a missing argument
				contextType := symbolForValue(context)
				re, err := regexp.Compile("^" + param.contextRegex + "$")
				if err != nil {
					return nil, newHostError(err)
				}
				if re.MatchString(contextType) {
					validatedArgs = append(validatedArgs, context)
				} else {
					// the context value is not compatible
					err := newError("T0411", "value", context)
					err.setIndex(argIndex + 1)
					return nil, err
				}
			} else {
				validatedArgs = append(validatedArgs, argAt(args, argIndex))
				argIndex++
			}
			continue
		}
		// the parameter may have matched several arguments
		for _, single := range group {
			arg := argAt(args, argIndex)
			if param.typ == "a" {
				if single == 'm' {
					arg = Undefined{}
				} else {
					arrayOK := true
					if param.subtype != "" {
						if single != 'a' && group != param.subtype {
							arrayOK = false
						} else if single == 'a' {
							if arr, ok := arg.(*Array); ok && arr.Len() > 0 {
								itemType := symbolForValue(arr.Items[0])
								if itemType != param.subtype[:1] {
									arrayOK = false
								} else {
									for _, val := range arr.Items {
										if symbolForValue(val) != itemType {
											arrayOK = false
											break
										}
									}
								}
							}
						}
					}
					if !arrayOK {
						err := newError("T0412", "value", arg)
						err.setIndex(argIndex + 1)
						err.set("type", arraySignatureMapping[param.subtype])
						return nil, err
					}
					// the function expects an array
					if single != 'a' {
						arg = &Array{Items: []Value{arg}}
					}
				}
				validatedArgs = append(validatedArgs, arg)
				argIndex++
				continue
			}
			validatedArgs = append(validatedArgs, arg)
			argIndex++
		}
	}
	return validatedArgs, nil
}

// argAt returns the argument at the given position, or the undefined value.
func argAt(args []Value, index int) Value {
	if index < 0 || index >= len(args) {
		return Undefined{}
	}
	return args[index]
}

// validationError reports the argument that failed to match the signature.
func (s *Signature) validationError(args []Value, suppliedSig string) error {
	partialPattern := "^"
	goodTo := 0
	for _, param := range s.params {
		partialPattern += param.regex
		re, err := regexp.Compile(partialPattern)
		if err != nil {
			return newHostError(err)
		}
		// an empty match is still a match, so the position of the end of the
		// match carries how far the arguments got, not whether they matched
		loc := re.FindStringIndex(suppliedSig)
		if loc == nil {
			err := newError("T0410")
			if goodTo < len(args) {
				err.set("value", args[goodTo])
			}
			err.setIndex(goodTo + 1)
			return err
		}
		goodTo = loc[1]
	}
	// the signature matched up to this point: there are extra arguments
	err := newError("T0410")
	if goodTo < len(args) {
		err.set("value", args[goodTo])
	}
	err.setIndex(goodTo + 1)
	return err
}
