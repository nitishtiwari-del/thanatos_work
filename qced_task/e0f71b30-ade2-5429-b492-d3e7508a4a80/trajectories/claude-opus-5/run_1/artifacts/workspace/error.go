package jsonata

import (
	"regexp"
	"strings"
)

// Error is an error raised by JSONata: a static error detected while an
// expression is compiled, a type error or a dynamic error raised while it is
// evaluated.
//
// Code identifies the error; the other fields carry the details that the
// error message is built from. Fields that were never set are absent from the
// error's JSON form and read as their zero value.
type Error struct {
	Code         string
	Message      string
	Position     int
	Token        any
	Value        any
	Value2       any
	Index        int
	Type         string
	Exp          any
	FunctionName string
	Offset       int
	Remaining    []any

	// order records the fields in the order they were set, which is the
	// order in which they are written when an error is serialized.
	order []string

	// node is set when the error also stands in for a node of the syntax
	// tree, as the errors recorded in recovery mode do; the error is then
	// written out as that node, which the parser may have added to.
	node *Object
}

// newError returns an error with the given code.
func newError(code string) *Error {
	return &Error{Code: code, Position: -1, order: []string{"code"}}
}

// Error returns the error message, falling back to the error code.
func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

func (e *Error) set(field string) {
	for _, f := range e.order {
		if f == field {
			return
		}
	}
	e.order = append(e.order, field)
}

func (e *Error) at(position int) *Error {
	e.Position = position
	e.set("position")
	return e
}

// atIfUnset records the position unless the error already carries one.
func (e *Error) atIfUnset(position int) *Error {
	if e.Position < 0 {
		return e.at(position)
	}
	return e
}

func (e *Error) withToken(token any) *Error {
	e.Token = token
	e.set("token")
	return e
}

func (e *Error) withTokenIfUnset(token any) *Error {
	if e.Token == nil {
		return e.withToken(token)
	}
	return e
}

func (e *Error) withValue(value any) *Error {
	e.Value = value
	e.set("value")
	return e
}

func (e *Error) withValue2(value any) *Error {
	e.Value2 = value
	e.set("value2")
	return e
}

func (e *Error) withIndex(index int) *Error {
	e.Index = index
	e.set("index")
	return e
}

func (e *Error) withType(typ string) *Error {
	e.Type = typ
	e.set("type")
	return e
}

func (e *Error) withExp(exp any) *Error {
	e.Exp = exp
	e.set("exp")
	return e
}

func (e *Error) withFunctionName(name string) *Error {
	e.FunctionName = name
	e.set("functionName")
	return e
}

func (e *Error) withOffset(offset int) *Error {
	e.Offset = offset
	e.set("offset")
	return e
}

func (e *Error) withMessage(message string) *Error {
	e.Message = message
	e.set("message")
	return e
}

func (e *Error) withRemaining(remaining []any) *Error {
	e.Remaining = remaining
	e.set("remaining")
	return e
}

// has reports whether the field was set on this error.
func (e *Error) has(field string) bool {
	for _, f := range e.order {
		if f == field {
			return true
		}
	}
	return false
}

// field returns the value of a field by name, as it is written out.
func (e *Error) field(name string) any {
	switch name {
	case "code":
		return e.Code
	case "message":
		return e.Message
	case "position":
		return float64(e.Position)
	case "token":
		return e.Token
	case "value":
		return e.Value
	case "value2":
		return e.Value2
	case "index":
		return float64(e.Index)
	case "type":
		return e.Type
	case "exp":
		return e.Exp
	case "functionName":
		return e.FunctionName
	case "offset":
		return float64(e.Offset)
	case "remaining":
		return NewArray(e.Remaining...)
	}
	return nil
}

// object returns the error as an object with its fields in the order they
// were set. This is the form in which recovered errors are serialized.
func (e *Error) object() *Object {
	if e.node != nil {
		return e.node
	}
	obj := NewObject()
	for _, name := range e.order {
		obj.Set(name, e.field(name))
	}
	return obj
}

// asError converts an error to *Error, returning nil for any other error.
func asError(err error) *Error {
	if e, ok := err.(*Error); ok {
		return e
	}
	return nil
}

// Error codes
//
//	Sxxxx    - Static errors (compile time)
//	Txxxx    - Type errors
//	Dxxxx    - Dynamic errors (evaluate time)
//	 01xx    - tokenizer
//	 02xx    - parser
//	 03xx    - regex parser
//	 04xx    - function signature parser/evaluator
//	 10xx    - evaluator
//	 20xx    - operators
//	 3xxx    - functions (blocks of 10 for each function)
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

var (
	tripleBraces = regexp.MustCompile(`\{\{\{([^}]+)}}}`)
	doubleBraces = regexp.MustCompile(`\{\{([^}]+)}}`)
)

// populateMessage looks up the message template for the error's code and
// substitutes the inserts. Triple braces are replaced with the value itself,
// double braces with its JSON form. The message is left untouched if the code
// is not in the catalogue.
func populateMessage(err *Error) {
	if err == nil {
		return
	}
	template, ok := errorCodes[err.Code]
	if !ok {
		return
	}
	insert := func(name string, stringify bool) string {
		if !err.has(name) {
			return "undefined"
		}
		value := err.field(name)
		if stringify {
			text, ok := jsonStringify(value)
			if !ok {
				return "undefined"
			}
			return text
		}
		return jsToString(value)
	}
	message := tripleBraces.ReplaceAllStringFunc(template, func(match string) string {
		return insert(tripleBraces.FindStringSubmatch(match)[1], false)
	})
	message = doubleBraces.ReplaceAllStringFunc(message, func(match string) string {
		return insert(doubleBraces.FindStringSubmatch(match)[1], true)
	})
	err.withMessage(message)
}

// jsToString renders a value the way JavaScript's string conversion does,
// which is how the triple brace inserts of a message are substituted.
func jsToString(value any) string {
	switch v := value.(type) {
	case nil:
		return "undefined"
	case string:
		return v
	case float64:
		return formatNumberJS(v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case nullValue:
		return "null"
	case *Array:
		parts := make([]string, len(v.Items))
		for i, item := range v.Items {
			if item == nil {
				continue
			}
			parts[i] = jsToString(item)
		}
		return strings.Join(parts, ",")
	case *Object:
		return "[object Object]"
	default:
		return ""
	}
}
