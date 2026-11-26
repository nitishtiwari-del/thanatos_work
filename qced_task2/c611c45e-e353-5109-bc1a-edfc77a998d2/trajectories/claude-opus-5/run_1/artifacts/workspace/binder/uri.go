package binder

// URIBinding binds the route parameters to a struct using the "uri" struct
// tag. It replaces Ctx.ParamsParser from Fiber v2.
type URIBinding struct{}

// Name returns the binding name.
func (*URIBinding) Name() string {
	return uriTag
}

// Bind parses the route parameters and returns the result. params holds the
// parameter names of the matched route and paramFunc resolves a name to its
// value.
func (*URIBinding) Bind(params []string, paramFunc func(key string, defaultValue ...string) string, out any) error {
	data := make(map[string][]string, len(params))
	for _, param := range params {
		data[param] = append(data[param], paramFunc(param))
	}

	return parse(uriTag, out, data)
}
