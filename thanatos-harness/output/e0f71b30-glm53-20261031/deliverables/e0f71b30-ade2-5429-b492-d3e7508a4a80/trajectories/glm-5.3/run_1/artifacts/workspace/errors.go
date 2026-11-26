/**
 * © Copyright IBM Corp. 2016, 2018 All Rights Reserved
 *   Project name: JSONata
 *   This project is licensed under the MIT License, see LICENSE
 */

package jsonata

import (
	"strings"
)

// Error is a JSONata error: an error identified by its code, with further
// members that record where it occurred and what caused it. Value is the
// JSONata value that caused the error; Token is the token at which it was
// detected; Index is a function argument number.
//
// The original implementation reports errors as plain objects whose members
// appear in the order in which they were assigned, so an Error records that
// order and reports its members in it.
type Error struct {
	Code         string
	Message      Value
	Position     *int
	Token        Value
	Value        Value
	Value2       Value
	Index        *int
	Exp          *float64
	Type         string
	FunctionName string
	Offset       *int
	// Remaining holds the tokens that follow a syntax error, which the parser
	// records when it recovers from one.
	Remaining []Token
	// Nested is the error that caused this one, as reported by $eval.
	Nested *Error

	order []string

	// owner is the node that stands in for this error in a recovered syntax
	// tree. The original implementation returns the error object itself as the
	// node, so members that the tree adds to the node appear on the error too.
	owner *Node
}

// field returns the value of one of the error's members, and whether it has
// been set.
func (e *Error) field(name string) (Value, bool) {
	switch name {
	case "code":
		return e.Code, true
	case "message":
		if e.has("message") {
			return e.Message, true
		}
	case "position":
		if e.Position != nil {
			return float64(*e.Position), true
		}
	case "token":
		if e.has("token") {
			return e.Token, true
		}
	case "value":
		if e.has("value") {
			return e.Value, true
		}
	case "value2":
		if e.has("value2") {
			return e.Value2, true
		}
	case "index":
		if e.Index != nil {
			return float64(*e.Index), true
		}
	case "exp":
		if e.Exp != nil {
			return *e.Exp, true
		}
	case "type":
		if e.has("type") {
			return e.Type, true
		}
	case "offset":
		if e.Offset != nil {
			return float64(*e.Offset), true
		}
	case "remaining":
		if e.has("remaining") {
			return remainingValue(e.Remaining), true
		}
	case "error":
		if e.Nested != nil {
			return e.Nested, true
		}
	case "functionName":
		if e.has("functionName") {
			return e.FunctionName, true
		}
	}
	return nil, false
}

// has reports whether the error has the given member.
func (e *Error) has(name string) bool {
	for _, n := range e.order {
		if n == name {
			return true
		}
	}
	return false
}

// set records a member in the error, appending it to the recorded order if it
// was not already present.
func (e *Error) set(name string, v Value) {
	switch name {
	case "code":
		e.Code, _ = v.(string)
	case "message":
		e.Message = v
	case "token":
		e.Token = v
	case "value":
		e.Value = v
	case "value2":
		e.Value2 = v
	case "type":
		e.Type, _ = v.(string)
	case "functionName":
		e.FunctionName, _ = v.(string)
	case "position", "index", "offset", "exp":
		switch n := v.(type) {
		case int:
			switch name {
			case "position":
				p := n
				e.Position = &p
			case "index":
				i := n
				e.Index = &i
			case "offset":
				o := n
				e.Offset = &o
			case "exp":
				e.Exp = new(float64)
				*e.Exp = float64(n)
			}
		case float64:
			switch name {
			case "position":
				p := int(n)
				e.Position = &p
			case "index":
				i := int(n)
				e.Index = &i
			case "offset":
				o := int(n)
				e.Offset = &o
			case "exp":
				e.Exp = &n
			}
		}
	default:
		panic("unknown error member " + name)
	}
	if !e.has(name) {
		e.order = append(e.order, name)
	}
}

// setPosition records the error's position if it does not already have one.
func (e *Error) setPosition(position int) *Error {
	if e.Position == nil {
		n := position
		e.Position = &n
	}
	return e
}

// setIndex records the error's argument index.
func (e *Error) setIndex(index int) *Error {
	n := index
	e.Index = &n
	return e
}

// setExp records the error's exponent.
func (e *Error) setExp(exp float64) *Error {
	n := exp
	e.Exp = &n
	return e
}

// setOffset records the error's offset within a signature.
func (e *Error) setOffset(offset int) *Error {
	n := offset
	e.Offset = &n
	return e
}

// setRemaining records the tokens that follow a syntax error.
func (e *Error) setRemaining(tokens []Token) *Error {
	e.Remaining = tokens
	if !e.has("remaining") {
		e.order = append(e.order, "remaining")
	}
	return e
}

// newError creates an error with the given code and members. The members are
// given as name/value pairs, and are recorded in the order given, as the
// original implementation does when it builds an error object.
func newError(code string, members ...any) *Error {
	e := &Error{Code: code, order: []string{"code"}}
	for i := 0; i+1 < len(members); i += 2 {
		name, _ := members[i].(string)
		e.set(name, members[i+1])
	}
	return e
}

// messageString returns the error's message as a string, the way the host
// runtime converts a value to a string.
func (e *Error) messageString() string {
	switch t := e.Message.(type) {
	case nil:
		return ""
	case string:
		return t
	}
	return jsToString(e.Message)
}

// Error implements the error interface with the error's message.
func (e *Error) Error() string {
	if !e.has("message") {
		populateMessage(e)
	}
	return e.messageString()
}

// hostError marks an error that is not a JSONata error, mirroring an exception
// of the host runtime, which the command line reports as an internal error.
type hostError struct{ err error }

func (h hostError) Error() string { return h.err.Error() }
func (h hostError) Unwrap() error { return h.err }

func newHostError(err error) error { return hostError{err} }

// isJSONataError reports whether err is a JSONata error, as opposed to a
// failure of the host runtime.
func isJSONataError(err error) bool {
	var e *Error
	return asError(err, &e)
}

// asError extracts a JSONata error from err.
func asError(err error, target **Error) bool {
	if e, ok := err.(*Error); ok {
		*target = e
		return true
	}
	return false
}

// remainingValue converts the recorded tokens into a value for serialization.
func remainingValue(tokens []Token) Value {
	arr := &Array{}
	for _, t := range tokens {
		obj := NewObject()
		obj.Set("type", t.Type)
		obj.Set("value", t.Value)
		if t.HasPosition {
			obj.Set("position", float64(t.Position))
		}
		arr.Items = append(arr.Items, obj)
	}
	return arr
}

// errorCodes is the catalog of error codes and their message templates.
//
//	Sxxxx - static errors (compile time)
//	Txxxx - type errors
//	Dxxxx - dynamic errors (evaluation time)
//	  01xx - tokenizer
//	  02xx - parser
//	  03xx - regex parser
//	  04xx - function signature parser/evaluator
//	  10xx - evaluator
//	  20xx - operators
//	  3xxx - functions (blocks of 10 for each function)
var errorCodes = map[string]string{
	"S0101": "String literal must be terminated by a matching quote",
	"S0102": "Number out of range: {{token}}",
	"S0103": "Unsupported escape sequence: \\{{token}}",
	"S0104": "The escape sequence \\u must be followed by 4 hex digits",
	"S0105": "Quoted property name must be terminated with a backquote (`)",
	"S0106": "Comment has no closing tag",
	"S0201": "Syntax error: {{token}}",
	"S0202": "Expected {{value}}, got {{token}}",
	"S0203": "Expected {{value}} before end of expression",
	"S0204": "Unknown operator: {{token}}",
	"S0205": "Unexpected token: {{token}}",
	"S0206": "Unknown expression type: {{token}}",
	"S0207": "Unexpected end of expression",
	"S0208": "Parameter {{value}} of function definition must be a variable name (start with $)",
	"S0209": "A predicate cannot follow a grouping expression in a step",
	"S0210": "Each step can only have one grouping expression",
	"S0211": "The symbol {{token}} cannot be used as a unary operator",
	"S0212": "The left side of := must be a variable name (start with $)",
	"S0213": "The literal value {{value}} cannot be used as a step within a path expression",
	"S0214": "The right side of {{token}} must be a variable name (start with $)",
	"S0215": "A context variable binding must precede any predicates on a step",
	"S0216": "A context variable binding must precede the 'order-by' clause on a step",
	"S0217": "The object representing the 'parent' cannot be derived from this expression",
	"S0301": "Empty regular expressions are not allowed",
	"S0302": "No terminating / in regular expression",
	"S0402": "Choice groups containing parameterized types are not supported",
	"S0401": "Type parameters can only be applied to functions and arrays",
	"S0500": "Attempted to evaluate an expression containing syntax error(s)",
	"T0410": "Argument {{index}} of function {{token}} does not match function signature",
	"T0411": "Context value is not a compatible type with argument {{index}} of function {{token}}",
	"T0412": "Argument {{index}} of function {{token}} must be an array of {{type}}",
	"D1001": "Number out of range: {{value}}",
	"D1002": "Cannot negate a non-numeric value: {{value}}",
	"T1003": "Key in object structure must evaluate to a string; got: {{value}}",
	"D1004": "Regular expression matches zero length string",
	"T1005": "Attempted to invoke a non-function. Did you mean ${{{token}}}?",
	"T1006": "Attempted to invoke a non-function",
	"T1007": "Attempted to partially apply a non-function. Did you mean ${{{token}}}?",
	"T1008": "Attempted to partially apply a non-function",
	"D1009": "Multiple key definitions evaluate to same key: {{value}}",
	"T1010": "The matcher function argument passed to function {{token}} does not return the correct object structure",
	"D1011": "Stack overflow. Check for non-terminating recursive function.  Consider rewriting as tail-recursive",
	"D1012": "Evaluation timeout after {{value}} milliseconds. Check for infinite loop",
	"D1013": "Object property names starting with _jsonata_ are reserved for internal use: {{value}}",
	"T2001": "The left side of the {{token}} operator must evaluate to a number",
	"T2002": "The right side of the {{token}} operator must evaluate to a number",
	"T2003": "The left side of the range operator (..) must evaluate to an integer",
	"T2004": "The right side of the range operator (..) must evaluate to an integer",
	"D2005": "The left side of := must be a variable name (start with $)", // defunct - replaced by S0212 parser error
	"T2006": "The right side of the function application operator ~> must be a function",
	"T2007": "Type mismatch when comparing values {{value}} and {{value2}} in order-by clause",
	"T2008": "The expressions within an order-by clause must evaluate to numeric or string values",
	"T2009": "The values {{value}} and {{value2}} either side of operator {{token}} must be of the same data type",
	"T2010": "The expressions either side of operator {{token}} must evaluate to numeric or string values",
	"T2011": "The insert/update clause of the transform expression must evaluate to an object: {{value}}",
	"T2012": "The delete clause of the transform expression must evaluate to a string or array of strings: {{value}}",
	"T2013": "The transform expression clones the input object using the $clone() function.  This has been overridden in the current scope by a non-function.",
	"D2014": "The size of the sequence allocated by the range operator (..) must not exceed 1e7.  Attempted to allocate {{value}}.",
	"D2015": "The maximum sequence length of {{value}} was exceeded.",
	"D2016": "The size of the string requested by the $pad function must not exceed 1e7.  Attempted to allocate {{value}}.",
	"D3001": "Attempting to invoke string function on Infinity or NaN",
	"D3010": "Second argument of replace function cannot be an empty string",
	"D3011": "Fourth argument of replace function must evaluate to a positive number",
	"D3012": "Attempted to replace a matched string with a non-string value",
	"D3020": "Third argument of split function must evaluate to a positive number",
	"D3030": "Unable to cast value to a number: {{value}}",
	"D3040": "Third argument of match function must evaluate to a positive number",
	"D3050": "The second argument of reduce function must be a function with at least two arguments",
	"D3060": "The sqrt function cannot be applied to a negative number: {{value}}",
	"D3061": "The power function has resulted in a value that cannot be represented as a JSON number: base={{value}}, exponent={{exp}}",
	"D3070": "The single argument form of the sort function can only be applied to an array of strings or an array of numbers.  Use the second argument to specify a comparison function",
	"D3080": "The picture string must only contain a maximum of two sub-pictures",
	"D3081": "The sub-picture must not contain more than one instance of the 'decimal-separator' character",
	"D3082": "The sub-picture must not contain more than one instance of the 'percent' character",
	"D3083": "The sub-picture must not contain more than one instance of the 'per-mille' character",
	"D3084": "The sub-picture must not contain both a 'percent' and a 'per-mille' character",
	"D3085": "The mantissa part of a sub-picture must contain at least one character that is either an 'optional digit character' or a member of the 'decimal digit family'",
	"D3086": "The sub-picture must not contain a passive character that is preceded by an active character and that is followed by another active character",
	"D3087": "The sub-picture must not contain a 'grouping-separator' character that appears adjacent to a 'decimal-separator' character",
	"D3088": "The sub-picture must not contain a 'grouping-separator' at the end of the integer part",
	"D3089": "The sub-picture must not contain two adjacent instances of the 'grouping-separator' character",
	"D3090": "The integer part of the sub-picture must not contain a member of the 'decimal digit family' that is followed by an instance of the 'optional digit character'",
	"D3091": "The fractional part of the sub-picture must not contain an instance of the 'optional digit character' that is followed by a member of the 'decimal digit family'",
	"D3092": "A sub-picture that contains a 'percent' or 'per-mille' character must not contain a character treated as an 'exponent-separator'",
	"D3093": "The exponent part of the sub-picture must comprise only of one or more characters that are members of the 'decimal digit family'",
	"D3100": "The radix of the formatBase function must be between 2 and 36.  It was given {{value}}",
	"D3110": "The argument of the toMillis function must be an ISO 8601 formatted timestamp. Given {{value}}",
	"D3120": "Syntax error in expression passed to function eval: {{value}}",
	"D3121": "Dynamic error evaluating the expression passed to function eval: {{value}}",
	"D3130": "Formatting or parsing an integer as a sequence starting with {{value}} is not supported by this implementation",
	"D3131": "In a decimal digit pattern, all digits must be from the same decimal group",
	"D3132": "Unknown component specifier {{value}} in date/time picture string",
	"D3133": "The 'name' modifier can only be applied to months and days in the date/time picture string, not {{value}}",
	"D3134": "The timezone integer format specifier cannot have more than four digits",
	"D3135": "No matching closing bracket ']' in date/time picture string",
	"D3136": "The date/time picture string is missing specifiers required to parse the timestamp",
	"D3137": "{{{message}}}",
	"D3138": "The $single() function expected exactly 1 matching result.  Instead it matched more.",
	"D3139": "The $single() function expected exactly 1 matching result.  Instead it matched 0.",
	"D3140": "Malformed URL passed to ${{{functionName}}}(): {{value}}",
	"D3141": "{{{message}}}",
}

// populateMessage looks up the error's code in the catalog and substitutes the
// error's members into the template. Triple braces are replaced with the
// member's value; double braces with its JSON representation. The error's
// message is left alone if its code has no template.
func populateMessage(err *Error) {
	template, ok := errorCodes[err.Code]
	if !ok {
		return
	}
	message := substitute(template, err)
	err.Message = message
	if !err.has("message") {
		err.order = append(err.order, "message")
	}
}

// substitute replaces the templates in a message with the error's members.
func substitute(template string, err *Error) string {
	var sb strings.Builder
	for {
		i := strings.Index(template, "{{{")
		if i < 0 {
			break
		}
		j := strings.Index(template[i:], "}}}")
		if j < 0 {
			break
		}
		name := template[i+3 : i+j]
		sb.WriteString(template[:i])
		if v, ok := err.field(name); ok && !isUndefined(v) {
			sb.WriteString(jsToString(v))
		} else {
			// the member is undefined, which prints as undefined
			sb.WriteString("undefined")
		}
		template = template[i+j+3:]
	}
	sb.WriteString(template)
	template = sb.String()

	sb.Reset()
	for {
		i := strings.Index(template, "{{")
		if i < 0 {
			break
		}
		j := strings.Index(template[i:], "}}")
		if j < 0 {
			break
		}
		name := template[i+2 : i+j]
		sb.WriteString(template[:i])
		if v, ok := err.field(name); ok && !isUndefined(v) {
			sb.WriteString(stringify(v, nil, ""))
		} else {
			// the member is undefined, which prints as undefined
			sb.WriteString("undefined")
		}
		template = template[i+j+2:]
	}
	sb.WriteString(template)
	return sb.String()
}

// jsToString converts a value to a string the way the host runtime's ToString
// does, as used when values are inserted into error messages.
func jsToString(v Value) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case Undefined:
		return "undefined"
	case bool:
		if t {
			return "true"
		}
		return "false"
	case float64:
		return jsNumberToString(t)
	case string:
		return t
	case *Array:
		parts := make([]string, len(t.Items))
		for i, item := range t.Items {
			parts[i] = jsToString(item)
		}
		return strings.Join(parts, ",")
	case *Object:
		return "[object Object]"
	case *Function:
		return ""
	case *Regex:
		return "/" + t.Source + "/" + t.Flags
	}
	return "[object Object]"
}

// encodeError encodes the error the way the command line reports it: the
// code, position, token, value and message members that are defined.
func encodeError(err *Error) string {
	obj := NewObject()
	obj.Set("code", err.Code)
	if err.Position != nil {
		obj.Set("position", float64(*err.Position))
	}
	// the members that are undefined are left out
	for _, name := range []string{"token", "value", "message"} {
		if v, ok := err.field(name); ok && !isUndefined(v) {
			obj.Set(name, v)
		}
	}
	return stringify(obj, cliReplacer, "")
}

// errorObject returns the error's members as an object, in the order in which
// they were recorded, followed by the members of the node that stands in for
// the error. This is the form used for the errors the parser records when it
// recovers from a syntax error.
func errorObject(err *Error) *Object {
	obj := NewObject()
	if err == nil {
		return obj
	}
	for _, name := range err.order {
		if v, ok := err.field(name); ok {
			obj.Set(name, v)
		}
	}
	if err.owner != nil {
		// the node stands in for the error, and the tree may have added members
		// to it
		for _, name := range err.owner.order {
			if !obj.Has(name) {
				obj.Set(name, err.owner.memberValue(name))
			}
		}
	}
	return obj
}

// cliReplacer is the replacer used to print results and errors on the command
// line: host stack traces are left out, and function values print as empty
// strings.
func cliReplacer(key string, value Value) Value {
	if key == "stack" {
		return Undefined{}
	}
	if isFunction(value) {
		return ""
	}
	return value
}
