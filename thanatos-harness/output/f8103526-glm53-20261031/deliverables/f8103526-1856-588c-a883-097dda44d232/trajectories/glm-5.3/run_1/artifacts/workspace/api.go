package nunjucks

// ParseJSON parses a JSON document into template values, following the
// behaviour of JSON.parse for numbers, strings and object key order.
func ParseJSON(text string) (Value, error) {
	return parseJSON(text)
}

// InstallJinjaCompat installs the jinja compatibility layer, which patches
// context and member lookup, and adds Python style slices. Like the original
// it affects the whole process; the returned function undoes it, as the
// uninstall function of the original does.
func InstallJinjaCompat() (uninstall func()) {
	return installJinjaCompat()
}

// GetTemplate loads a template by name, as the getTemplate method of the
// original does. The template compiles on its first render.
func (e *Environment) GetTemplate(name string) (*Template, *jsError) {
	return e.getTemplate(name, false, "", false)
}

// RenderWith renders a template with a context and an optional parent frame,
// which is what an include does.
func (t *Template) RenderWith(vars *Obj, parentFrame *Frame) (string, *jsError) {
	return t.render(vars, parentFrame)
}

// nonStringTag is the sentinel value for a custom delimiter that is not a
// string. The original keeps whatever value the tags option held and fails
// with a TypeError the first time the template uses it.
const nonStringTag = "\x00non-string"

// NonStringTag returns the sentinel used for a custom delimiter that the tags
// option set to a non string value.
func NonStringTag() string { return nonStringTag }

// RenderString renders template source with a context, for use outside the
// command line renderer.
func (e *Environment) RenderString(src string, vars *Obj) (string, *jsError) {
	tmpl, err := compile(src, e, "")
	if err != nil {
		return "", prettifyError("", e.opts.Dev, err)
	}
	return tmpl.render(vars, nil)
}
