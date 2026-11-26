package jsonata

import "strings"

// Signature describes a function's arguments and validates them.
//
// A signature is written between angle brackets, e.g. "<a<n>:n>" for a function
// that takes an array of numbers and returns a number.  The parameter symbols
// are:
//
//	s  string          n  number         b  boolean
//	l  null            o  object        a  array
//	f  function        j  any JSON value
//	x  any value       m  missing (internal)
//
// A parameter may be followed by "?" (optional), "+" (one or more), "-"
// (substitute the context value if the argument is missing) or "<...>" (a type
// parameter constraining an array's contents).  "(sno)" is a choice of types.
type Signature struct {
	Definition string
	params     []signatureParam
}

type signatureParam struct {
	// set is the set of type symbols the parameter accepts.
	set string
	// quant is 0 (exactly one), '?' (optional) or '+' (one or more).
	quant byte
	// typeSymbol is the parameter's type as written in the signature.
	typeSymbol string
	// array is true for 'a' parameters.
	array bool
	// context is true for '-' parameters, which take the context value when
	// the argument is missing.
	context bool
	// contextSet is the accepted symbol set for the context value.
	contextSet string
	// subtype holds a "<...>" type parameter.
	subtype    string
	hasSubtype bool
}

// arraySignatureMapping maps type symbols to the plural used in messages.
var arraySignatureMapping = map[string]string{
	"a": "arrays",
	"b": "booleans",
	"f": "functions",
	"n": "numbers",
	"o": "objects",
	"s": "strings",
}

// parseSignature parses a signature definition of the form "<...>".  The
// return type after ':' is ignored.
func parseSignature(signature string) (*Signature, *Error) {
	position := 1
	var params []signatureParam
	param := signatureParam{}
	prevIndex := -1

	next := func() {
		params = append(params, param)
		prevIndex = len(params) - 1
		param = signatureParam{}
	}

	findClosingBracket := func(str string, start int, openSymbol, closeSymbol byte) int {
		depth := 1
		pos := start
		for pos < len(str) {
			pos++
			var symbol byte
			if pos < len(str) {
				symbol = str[pos]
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
		return pos
	}

	for position < len(signature) {
		symbol := signature[position]
		if symbol == ':' {
			break
		}
		switch symbol {
		case 's', 'n', 'b', 'l', 'o':
			param.set = string(symbol) + "m"
			param.typeSymbol = string(symbol)
			next()
		case 'a':
			param.set = "asnblfom"
			param.typeSymbol = "a"
			param.array = true
			next()
		case 'f':
			param.set = "f"
			param.typeSymbol = "f"
			next()
		case 'j':
			param.set = "asnblom"
			param.typeSymbol = "j"
			next()
		case 'x':
			param.set = "asnblfom"
			param.typeSymbol = "x"
			next()
		case '-':
			if prevIndex >= 0 {
				params[prevIndex].context = true
				params[prevIndex].contextSet = params[prevIndex].set
				params[prevIndex].quant = '?'
			}
		case '?', '+':
			if prevIndex >= 0 {
				params[prevIndex].quant = symbol
			}
		case '(':
			endParen := findClosingBracket(signature, position, '(', ')')
			choice := signature[position+1 : minInt(endParen, len(signature))]
			if strings.Contains(choice, "<") {
				return nil, &Error{Code: "S0402", Value: present(choice), offset: position}
			}
			param.set = choice + "m"
			param.typeSymbol = "(" + choice + ")"
			position = endParen
			next()
		case '<':
			if prevIndex >= 0 && (params[prevIndex].typeSymbol == "a" || params[prevIndex].typeSymbol == "f") {
				endPos := findClosingBracket(signature, position, '<', '>')
				params[prevIndex].subtype = signature[position+1 : minInt(endPos, len(signature))]
				params[prevIndex].hasSubtype = true
				position = endPos
			} else {
				var prevType string
				if prevIndex >= 0 {
					prevType = params[prevIndex].typeSymbol
				}
				return nil, &Error{Code: "S0401", Value: present(prevType), offset: position}
			}
		}
		position++
	}
	return &Signature{Definition: signature, params: params}, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// validate checks args against the signature and returns the arguments to pass
// to the function, applying the signature's fixups: values that the function
// expects in an array are wrapped in one, and missing context arguments are
// replaced by the context value.
func (s *Signature) validate(args []Value, context Value) ([]Value, *Error) {
	if s == nil {
		return args, nil
	}
	var supplied strings.Builder
	for _, arg := range args {
		supplied.WriteByte(getSymbol(arg))
	}
	suppliedSig := supplied.String()

	m := matchSignature(s, suppliedSig)
	if m == nil {
		return nil, s.throwValidationError(args, suppliedSig)
	}

	validated := []Value{}
	argIndex := 0
	for index, param := range s.params {
		match := m[index]
		if match == "" {
			if param.context {
				// substitute the context value for the missing argument
				contextType := string(getSymbol(context))
				if strings.Contains(param.contextSet, contextType) {
					validated = append(validated, context)
				} else {
					idx := argIndex + 1
					return nil, &Error{Code: "T0411", Value: present(context), Index: &idx}
				}
			} else {
				validated = append(validated, nil)
				argIndex++
			}
			continue
		}
		for _, single := range []byte(match) {
			arg := args[argIndex]
			if param.typeSymbol == "a" {
				if single == 'm' {
					arg = nil
				} else {
					if !param.arrayOK(arg, match) {
						idx := argIndex + 1
						return nil, &Error{Code: "T0412", Value: present(arg), Index: &idx,
							Type: arraySignatureMapping[param.subtype]}
					}
					// the function expects an array; wrap a singleton value
					if single != 'a' {
						arg = Seq(arg)
					}
				}
				validated = append(validated, arg)
				argIndex++
				continue
			}
			validated = append(validated, arg)
			argIndex++
		}
	}
	return validated, nil
}

// arrayOK checks an 'a' parameter's argument against the parameter's type
// parameter.
func (p signatureParam) arrayOK(arg Value, match string) bool {
	if !p.hasSubtype {
		return true
	}
	single := getSymbol(arg)
	if single != 'a' && match != p.subtype {
		return false
	}
	if single != 'a' {
		return true
	}
	arr, _ := arg.(*Sequence)
	if arr == nil || arr.Len() == 0 {
		return true
	}
	itemType := getSymbol(arr.At(0))
	if itemType != p.subtype[0] {
		return false
	}
	for _, val := range arr.Items {
		if getSymbol(val) != itemType {
			return false
		}
	}
	return true
}

// matchSignature matches the supplied type string against the signature's
// parameters, returning the text matched by each parameter, or nil if the
// arguments do not match.  Matching is greedy with backtracking, exactly as the
// equivalent regular expression would match.
func matchSignature(s *Signature, sig string) []string {
	groups := make([]string, len(s.params))
	var rec func(i, pos int) bool
	rec = func(i, pos int) bool {
		if i == len(s.params) {
			return pos == len(sig)
		}
		p := &s.params[i]
		switch p.quant {
		case '?':
			if pos < len(sig) && strings.ContainsRune(p.set, rune(sig[pos])) {
				groups[i] = string(sig[pos])
				if rec(i+1, pos+1) {
					return true
				}
			}
			groups[i] = ""
			return rec(i+1, pos)
		case '+':
			count := 0
			for pos+count < len(sig) && strings.ContainsRune(p.set, rune(sig[pos+count])) {
				count++
			}
			for n := count; n >= 1; n-- {
				groups[i] = sig[pos : pos+n]
				if rec(i+1, pos+n) {
					return true
				}
			}
			return false
		default:
			if pos < len(sig) && strings.ContainsRune(p.set, rune(sig[pos])) {
				groups[i] = string(sig[pos])
				return rec(i+1, pos+1)
			}
			return false
		}
	}
	if rec(0, 0) {
		return groups
	}
	return nil
}

// prefixMatch returns the length of the longest prefix of sig matched by the
// first n parameters, or -1 if they cannot match a prefix.
func (s *Signature) prefixMatch(sig string, n int) int {
	length := 0
	for i := 0; i < n; i++ {
		p := &s.params[i]
		switch p.quant {
		case '?':
			if length < len(sig) && strings.ContainsRune(p.set, rune(sig[length])) {
				length++
			}
		case '+':
			for length < len(sig) && strings.ContainsRune(p.set, rune(sig[length])) {
				length++
			}
		default:
			if length < len(sig) && strings.ContainsRune(p.set, rune(sig[length])) {
				length++
			} else {
				return -1
			}
		}
	}
	return length
}

// throwValidationError reports where an argument list stopped matching the
// signature.
func (s *Signature) throwValidationError(badArgs []Value, badSig string) *Error {
	goodTo := 0
	for index := range s.params {
		length := s.prefixMatch(badSig, index+1)
		if length < 0 {
			idx := goodTo + 1
			return &Error{Code: "T0410", Value: present(argAt(badArgs, goodTo)), Index: &idx}
		}
		goodTo = length
	}
	idx := goodTo + 1
	return &Error{Code: "T0410", Value: present(argAt(badArgs, goodTo)), Index: &idx}
}

func argAt(args []Value, i int) Value {
	if i < 0 || i >= len(args) {
		return nil
	}
	return args[i]
}
