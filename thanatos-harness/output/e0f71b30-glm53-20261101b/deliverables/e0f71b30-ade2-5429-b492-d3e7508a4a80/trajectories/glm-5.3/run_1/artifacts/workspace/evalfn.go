package jsonata

// This file implements the $eval and $clone functions.

// fnEval implements $eval, which parses and evaluates the expression that its
// first argument holds, against the focus value or, when there is none, the
// input document.
func fnEval(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	input := focus.Input
	if len(args) > 1 && args[1] != nil {
		input = args[1]
		// if the input is a JSON array, then wrap it in a singleton sequence
		// so it gets treated as a single input
		if seq, ok := input.(*Sequence); ok && !seq.Sequence {
			wrapped := focus.Env.createSequence(input)
			wrapped.OuterWrapper = true
			input = wrapped
		}
	}
	source, _ := args[0].(string)
	tree, _, err := parse(source, false)
	if err != nil {
		populateMessage(err)
		return nil, newError("D3120").withValue(err.Message)
	}
	result, err := evaluate(tree, input, focus.Env)
	if err != nil {
		populateMessage(err)
		return nil, newError("D3121").withValue(err.Message)
	}
	return result, nil
}

// fnClone implements $clone, which deep copies a value by way of its JSON
// representation.
func fnClone(focus *Focus, args []Value) (Value, *Error) {
	if args[0] == nil {
		return nil, nil
	}
	text, err := fnString(focus, []Value{args[0]})
	if err != nil {
		return nil, err
	}
	value, perr := ParseJSON(text.(string))
	if perr != nil {
		return nil, newError("D1001").withValue(args[0])
	}
	return value, nil
}
