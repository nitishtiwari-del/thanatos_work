package jinja

// registerDefaultGlobals installs DEFAULT_NAMESPACE.
func registerDefaultGlobals(e *Environment) {
	e.globals["range"] = &classT{name: "range", kind: "range"}
	e.globals["dict"] = &classT{name: "dict", kind: "dict"}
	e.globals["cycler"] = &classT{name: "Cycler", kind: "cycler", module: "jinja2.utils"}
	e.globals["joiner"] = &classT{name: "Joiner", kind: "joiner", module: "jinja2.utils"}
	e.globals["namespace"] = &classT{name: "Namespace", kind: "namespace", module: "jinja2.runtime"}
}
