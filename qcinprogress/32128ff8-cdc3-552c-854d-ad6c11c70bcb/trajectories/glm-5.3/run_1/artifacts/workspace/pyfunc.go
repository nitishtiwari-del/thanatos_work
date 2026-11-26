package jinja

// paramSpec is one parameter of a Python signature.
type paramSpec struct {
	name     string
	def      Value
	hasDef   bool
	isKwOnly bool
}

// pySignature describes a Python function signature so that calling it
// with the wrong arguments reports CPython's TypeError messages.  The
// implicit field counts the leading parameters the template machinery
// binds (the context, eval context or environment of pass_* functions).
// The cStyle field names the error style of C functions: "exact" for
// fixed-arity functions like operator.eq and "onearg" for METH_O
// functions like len.
type pySignature struct {
	name       string
	params     []paramSpec
	implicit   int
	cStyle     string
	hasVarargs bool
	hasVarkw   bool
}

// required is a required positional parameter.
func required(name string) paramSpec { return paramSpec{name: name} }

// opt is a positional parameter with a default.
func opt(name string, def Value) paramSpec {
	return paramSpec{name: name, def: def, hasDef: true}
}

// kw is a required keyword-only parameter.
func kw(name string) paramSpec { return paramSpec{name: name, isKwOnly: true} }

// kwOpt is a keyword-only parameter with a default.
func kwOpt(name string, def Value) paramSpec {
	return paramSpec{name: name, def: def, hasDef: true, isKwOnly: true}
}

// posParams returns the positional parameter specs of a signature.
func (s *pySignature) positional() []paramSpec {
	out := make([]paramSpec, 0, len(s.params))
	for _, p := range s.params {
		if !p.isKwOnly {
			out = append(out, p)
		}
	}
	return out
}

func (s *pySignature) kwOnly() []paramSpec {
	out := []paramSpec{}
	for _, p := range s.params {
		if p.isKwOnly {
			out = append(out, p)
		}
	}
	return out
}

// checkCallArgs reproduces CPython's argument binding errors.
func checkCallArgs(sig *pySignature, args []Value, kwargs *Dict) *Error {
	if sig.cStyle != "" {
		if kwargs != nil && kwargs.Len() > 0 {
			return typeError("%s() takes no keyword arguments", sig.name)
		}
		given := len(args)
		switch sig.cStyle {
		case "exact":
			if given != len(sig.params) {
				return typeError("%s expected %d arguments, got %d",
					sig.name, len(sig.params), given)
			}
		case "onearg":
			if given != 1 {
				return typeError("%s() takes exactly one argument (%d given)",
					sig.name, given)
			}
		}
		return nil
	}
	params := sig.positional()
	kwOnly := sig.kwOnly()
	// keyword arguments the signature accepts
	accepted := map[string]bool{}
	for _, p := range params {
		accepted[p.name] = true
	}
	for _, p := range kwOnly {
		accepted[p.name] = true
	}
	// the leading implicit parameters are bound by the template
	// machinery, so they count as given but never as missing
	given := sig.implicit + len(args)
	// too many positional arguments, like CPython's argument unpacking
	if given > len(params) && !sig.hasVarargs {
		minRequired := sig.implicit
		for _, p := range params[minRequired:] {
			if !p.hasDef {
				minRequired++
			}
		}
		if len(params) == 0 {
			return typeError("%s() takes 0 positional arguments but %d were given",
				sig.name, given)
		}
		if minRequired == len(params) {
			return typeError("%s() takes %d positional argument%s but %d were given",
				sig.name, len(params), pluralArg(len(params)), given)
		}
		return typeError("%s() takes from %d to %d positional arguments but %d were given",
			sig.name, minRequired, len(params), given)
	}
	// unexpected keyword arguments
	if kwargs != nil && !sig.hasVarkw {
		for _, e := range kwargs.entries {
			name := strOf(e.key)
			if !accepted[name] {
				return typeError("%s() got an unexpected keyword argument '%s'", sig.name, name)
			}
		}
	}
	bound := map[string]bool{}
	for i := 0; i < sig.implicit; i++ {
		bound[params[i].name] = true
	}
	for i := range params {
		if i >= sig.implicit && i-sig.implicit < len(args) {
			bound[params[i].name] = true
		}
	}
	if kwargs != nil {
		for _, e := range kwargs.entries {
			name := strOf(e.key)
			if bound[name] {
				return typeError("%s() got multiple values for argument '%s'", sig.name, name)
			}
			if accepted[name] {
				bound[name] = true
			}
		}
	}
	// missing required positional arguments
	missingPos := []string{}
	for i, p := range params {
		if i >= sig.implicit && i-sig.implicit < len(args) {
			continue
		}
		if bound[p.name] {
			continue
		}
		if !p.hasDef {
			missingPos = append(missingPos, "'"+p.name+"'")
		}
	}
	if len(missingPos) == 1 {
		return typeError("%s() missing 1 required positional argument: %s", sig.name, missingPos[0])
	}
	if len(missingPos) > 1 {
		return typeError("%s() missing %d required positional arguments: %s and %s",
			sig.name, len(missingPos), missingPos[0], missingPos[1])
	}
	// missing required keyword-only arguments
	if len(kwOnly) > 0 {
		missingKw := []string{}
		for _, p := range kwOnly {
			if bound[p.name] {
				continue
			}
			if !p.hasDef {
				missingKw = append(missingKw, "'"+p.name+"'")
			}
		}
		if len(missingKw) == 1 {
			return typeError("%s() missing 1 required keyword-only argument: %s", sig.name, missingKw[0])
		}
		if len(missingKw) > 1 {
			return typeError("%s() missing %d required keyword-only arguments: %s and %s",
				sig.name, len(missingKw), missingKw[0], missingKw[1])
		}
	}
	return nil
}

func pluralArg(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
