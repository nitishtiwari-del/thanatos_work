package jinja

// undefinedFor builds an undefined value for a named access that is
// missing, the way visit_Name's (undefined(name=...) if missing)
// reference does.
func undefinedFor(env *Environment, name string) *undefinedT {
	cls := env.undefinedClassName()
	return &undefinedT{cls: cls, name: name}
}

// undefinedHint builds an undefined with only a hint.
func undefinedHint(env *Environment, hint string) *undefinedT {
	cls := env.undefinedClassName()
	return &undefinedT{cls: cls, hint: hint}
}

// undefinedAttr builds the undefined an attribute or item access on
// obj produced, mirroring environment.getattr and environment.getitem.
func undefinedAttr(env *Environment, obj Value, name Value) *undefinedT {
	cls := env.undefinedClassName()
	u := &undefinedT{cls: cls, obj: obj}
	if s, ok := name.(strT); ok {
		u.name = s.s
	} else if name != nil {
		u.nameV = name
	}
	return u
}

// undefined2 is the single construction entry point used by the
// lowering and runtime code.
func (e *Environment) undefined2(hint string, obj Value, hasObj bool, name Value) *undefinedT {
	if hint != "" {
		return undefinedHint(e, hint)
	}
	if !hasObj {
		if s, ok := name.(strT); ok {
			return undefinedFor(e, s.s)
		}
		return undefinedHint(e, "")
	}
	return undefinedAttr(e, obj, name)
}
