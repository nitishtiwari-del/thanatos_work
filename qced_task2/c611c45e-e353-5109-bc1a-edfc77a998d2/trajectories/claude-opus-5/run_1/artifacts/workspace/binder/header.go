package binder

import "github.com/valyala/fasthttp"

// HeaderBinding binds the request headers to a struct using the "header"
// struct tag.
type HeaderBinding struct {
	EnableSplitting bool
}

// Name returns the binding name.
func (*HeaderBinding) Name() string {
	return headerTag
}

// Bind parses the request headers and returns the result.
func (b *HeaderBinding) Bind(req *fasthttp.Request, out any) error {
	data := make(map[string][]string)
	var err error

	req.Header.VisitAll(func(key, val []byte) {
		if err != nil {
			return
		}

		err = formatBindData(headerTag, out, data, string(key), string(val), b.EnableSplitting, false)
	})

	if err != nil {
		return err
	}

	return parse(headerTag, out, data)
}
