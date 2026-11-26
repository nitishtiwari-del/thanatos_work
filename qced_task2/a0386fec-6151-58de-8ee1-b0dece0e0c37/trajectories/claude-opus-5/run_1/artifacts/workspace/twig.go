// Package twig renders Twig templates. It is a port of twig.js, the
// JavaScript implementation of the Twig template language, and reproduces its
// behaviour, including the behaviour it inherits from its runtime.
package twig

// Options are the template parameters.
type Options struct {
	StrictVariables     bool
	Autoescape          any
	AllowInlineIncludes bool
	Namespaces          map[string]string
}

// buildOptions mirrors how the original derives the template options from the
// parameters it is given.
func buildOptions(opts Options) *options {
	var autoescape jsValue = false
	switch v := opts.Autoescape.(type) {
	case nil:
		autoescape = false
	case bool:
		autoescape = v
	case string:
		if v == "" {
			autoescape = false
		} else {
			autoescape = v
		}
	default:
		autoescape = truthy(toValue(opts.Autoescape))
	}

	return &options{
		strictVariables:     opts.StrictVariables,
		autoescape:          autoescape,
		allowInlineIncludes: opts.AllowInlineIncludes,
		namespaces:          opts.Namespaces,
	}
}

// toValue converts a Go value from the public API into an internal value.
func toValue(v any) jsValue {
	switch t := v.(type) {
	case nil:
		return nil
	case bool:
		return t
	case string:
		return t
	case int:
		return float64(t)
	case float64:
		return t
	}
	return nil
}

// FromString compiles data as a template, registered under id unless id is
// empty.
func (e *Environment) FromString(id, data string, opts Options) (t *Template, err error) {
	defer recoverToError(&err)

	o := buildOptions(opts)

	if id != "" {
		e.validateID(id)
	}

	t = newTemplate(e, templateParams{
		data:    data,
		hasData: true,
		id:      id,
		hasID:   id != "",
		options: o,
	})

	return t, nil
}

// FromFile loads and compiles the template file at path.
func (e *Environment) FromFile(path string, opts Options) (t *Template, err error) {
	defer recoverToError(&err)

	o := buildOptions(opts)

	loaded := loadRemote(e, path, &templateParams{
		method:  "fs",
		parser:  "twig",
		options: o,
	})
	t, _ = loaded.(*Template)

	return t, nil
}

// Render renders the template with context, the text of a JSON object.
func (t *Template) Render(context string) (out string, err error) {
	defer recoverToError(&err)

	parsed, parseErr := jsonParse(context)
	if parseErr != nil {
		return "", parseErr
	}

	ctx, _ := parsed.(*jsObj)
	if ctx == nil {
		ctx = newObj()
	}

	result := t.render(ctx, nil, false)

	return toWellFormed(toStringValue(result)), nil
}

// recoverToError turns a thrown value into the returned error.
func recoverToError(err *error) {
	if r := recover(); r != nil {
		if t, ok := r.(*thrown); ok {
			*err = t.toError()
			return
		}
		panic(r)
	}
}
