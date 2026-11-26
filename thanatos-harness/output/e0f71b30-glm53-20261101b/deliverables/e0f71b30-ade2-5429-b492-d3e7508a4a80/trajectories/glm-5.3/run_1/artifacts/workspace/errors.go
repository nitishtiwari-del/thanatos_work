package jsonata

import (
	"fmt"
	"regexp"
)

// Field is an optional value.  It distinguishes a field that was never set
// from one that was set to the undefined value, which matters because the two
// print differently in error reports.
type Field struct {
	Value   Value
	Present bool
}

// present returns a field holding v.
func present(v Value) Field {
	return Field{Value: v, Present: true}
}

// truthy reports whether the field is present and holds a truthy value.  The
// reference implementation tests falsiness when deciding whether to overwrite
// a field, so a token of "" or 0 counts as absent for that purpose.
func (f Field) truthy() bool {
	return f.Present && isTruthy(f.Value)
}

// Error is a JSONata error.  The fields mirror the properties that the
// language attaches to errors: a machine readable code, the position
// (character offset) within the expression, the offending token and value.
// Fields that do not apply are absent.
type Error struct {
	// Code identifies the error, e.g. "S0201" or "T0410".
	Code string
	// Position is the character offset within the expression.
	Position *int
	// Token is the offending token.
	Token Field
	// Value is the offending value.
	Value Field
	// Value2 is the second value of a failed comparison.
	Value2 Field
	// Exp is the exponent reported by the $power function.
	Exp Field
	// Index identifies a function argument.
	Index *int
	// Type names a type expected by an error message.
	Type string
	// FunctionName names the URL function that failed.
	FunctionName string
	// Message is the human readable message.  populateMessage fills it in for
	// errors whose code is in the catalogue.
	Message string
	// Inner holds a wrapped error, when known.
	Inner error
	// Remaining holds the tokens left in the buffer after a parse error
	// (recovery mode only).
	Remaining []Token

	// offset is the offset within a signature string reported by the
	// signature parser.
	offset int

	// order records the error's fields in the order they were set, which
	// determines how the error prints in recovery mode.
	order []string
}

// set records that a field is present on the error object.
func (e *Error) set(field string) {
	for _, f := range e.order {
		if f == field {
			return
		}
	}
	e.order = append(e.order, field)
}

// withPosition sets the position field.
func (e *Error) withPosition(p int) *Error {
	e.Position = &p
	e.set("position")
	return e
}

// withToken sets the token field.
func (e *Error) withToken(v Value) *Error {
	e.Token = present(v)
	e.set("token")
	return e
}

// withValue sets the value field.
func (e *Error) withValue(v Value) *Error {
	e.Value = present(v)
	e.set("value")
	return e
}

// withValue2 sets the value2 field.
func (e *Error) withValue2(v Value) *Error {
	e.Value2 = present(v)
	e.set("value2")
	return e
}

// withIndex sets the index field.
func (e *Error) withIndex(i int) *Error {
	e.Index = &i
	e.set("index")
	return e
}

// withType sets the type field.
func (e *Error) withType(t string) *Error {
	e.Type = t
	e.set("type")
	return e
}

// withExp sets the exp field.
func (e *Error) withExp(v Value) *Error {
	e.Exp = present(v)
	e.set("exp")
	return e
}

// withFunctionName sets the functionName field.
func (e *Error) withFunctionName(name string) *Error {
	e.FunctionName = name
	e.set("functionName")
	return e
}

// withMessage sets the message field.
func (e *Error) withMessage(m string) *Error {
	e.Message = m
	e.set("message")
	return e
}

// withRemaining sets the remaining field.
func (e *Error) withRemaining(tokens []Token) *Error {
	e.Remaining = tokens
	e.set("remaining")
	return e
}

// withOffset sets the offset field.
func (e *Error) withOffset(offset int) *Error {
	e.offset = offset
	e.set("offset")
	return e
}

// withInner sets the error field.
func (e *Error) withInner(inner *Error) *Error {
	e.Inner = inner
	e.set("error")
	return e
}

// newError creates an error with a code.
func newError(code string) *Error {
	e := &Error{Code: code}
	e.set("code")
	return e
}

// Token is a lexical token.  It is the same shape the parser reports for the
// tokens remaining after a recoverable parse error.
type Token struct {
	Type     string `json:"type"`
	Value    Value  `json:"value"`
	Position int    `json:"position"`
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return e.Message
}

// ErrorCode returns the error's machine readable code.
func (e *Error) ErrorCode() string { return e.Code }

// ErrorPosition returns the character offset within the expression at which
// the error occurred, if known.
func (e *Error) ErrorPosition() (int, bool) {
	if e.Position == nil {
		return 0, false
	}
	return *e.Position, true
}

// ErrorToken returns the token associated with the error, if known.
func (e *Error) ErrorToken() (Value, bool) {
	return e.Token.Value, e.Token.Present
}

// ErrorValue returns the value associated with the error, if known.
func (e *Error) ErrorValue() (Value, bool) {
	return e.Value.Value, e.Value.Present
}

// ErrorMessage returns the error's human readable message.
func (e *Error) ErrorMessage() string { return e.Message }

// at returns a copy of the error with the position set to p.
func (e *Error) at(p int) *Error {
	ne := *e
	ne.Position = &p
	return &ne
}

// setToken sets the token field if it is not already present and truthy.
func (e *Error) setToken(v Value) {
	if !e.Token.truthy() {
		e.Token = present(v)
	}
}

// errorCodes is the catalogue of error messages.  {{field}} inserts the JSON
// encoding of a field and {{{field}}} inserts the field verbatim.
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

// populateMessage fills in the error's Message field from the catalogue.
func populateMessage(err *Error) {
	template, ok := errorCodes[err.Code]
	if !ok {
		return
	}
	message := tripleBraces.ReplaceAllStringFunc(template, func(m string) string {
		return rawField(err, m[3:len(m)-3])
	})
	message = doubleBraces.ReplaceAllStringFunc(message, func(m string) string {
		return encodeField(err, m[2:len(m)-2])
	})
	err.Message = message
}

// encodeField returns a field of the error rendered as JSON.
func encodeField(err *Error, field string) string {
	v := errField(err, field)
	if v == nil {
		return "undefined"
	}
	text, ok, _ := Stringify(v, 0, nil)
	if !ok {
		return "undefined"
	}
	return text
}

// rawField returns a field of the error rendered verbatim.
func rawField(err *Error, field string) string {
	switch field {
	case "message":
		return err.Message
	case "functionName":
		return err.FunctionName
	}
	v := errField(err, field)
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	case float64:
		return numToString(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// errField returns the value of one of the error's fields, or nil if it is
// absent or undefined.
func errField(err *Error, field string) Value {
	switch field {
	case "code":
		return err.Code
	case "position":
		if err.Position == nil {
			return nil
		}
		return float64(*err.Position)
	case "token":
		if !err.Token.Present {
			return nil
		}
		return err.Token.Value
	case "value":
		if !err.Value.Present {
			return nil
		}
		return err.Value.Value
	case "value2":
		if !err.Value2.Present {
			return nil
		}
		return err.Value2.Value
	case "index":
		if err.Index == nil {
			return nil
		}
		return float64(*err.Index)
	case "type":
		if err.Type == "" {
			return nil
		}
		return err.Type
	case "exp":
		if !err.Exp.Present {
			return nil
		}
		return err.Exp.Value
	}
	return nil
}

// isTruthy implements JavaScript's truthiness.
func isTruthy(v Value) bool {
	switch val := v.(type) {
	case nil:
		return false
	case bool:
		return val
	case float64:
		return val != 0 && !isNaNNaN(val)
	case string:
		return val != ""
	case Null:
		return false
	}
	return true
}

func isNaNNaN(f float64) bool {
	return f != f
}
