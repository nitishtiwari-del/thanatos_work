package binder

import "github.com/valyala/fasthttp"

// QueryBinding binds the query string to a struct using the "query" struct
// tag.
type QueryBinding struct {
	EnableSplitting bool
}

// Name returns the binding name.
func (*QueryBinding) Name() string {
	return queryTag
}

// Bind parses the query string and returns the result.
func (b *QueryBinding) Bind(req *fasthttp.Request, out any) error {
	data := make(map[string][]string)
	var err error

	req.URI().QueryArgs().VisitAll(func(key, val []byte) {
		if err != nil {
			return
		}

		err = formatBindData(queryTag, out, data, string(key), string(val), b.EnableSplitting, true)
	})

	if err != nil {
		return err
	}

	return parse(queryTag, out, data)
}
