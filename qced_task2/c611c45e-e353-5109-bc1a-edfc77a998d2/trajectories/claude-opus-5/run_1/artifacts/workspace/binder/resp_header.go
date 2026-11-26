package binder

import "github.com/valyala/fasthttp"

// RespHeaderBinding binds the response headers to a struct using the
// "respHeader" struct tag.
type RespHeaderBinding struct {
	EnableSplitting bool
}

// Name returns the binding name.
func (*RespHeaderBinding) Name() string {
	return respHeaderTag
}

// Bind parses the response headers and returns the result.
func (b *RespHeaderBinding) Bind(resp *fasthttp.Response, out any) error {
	data := make(map[string][]string)
	var err error

	resp.Header.VisitAll(func(key, val []byte) {
		if err != nil {
			return
		}

		err = formatBindData(respHeaderTag, out, data, string(key), string(val), b.EnableSplitting, false)
	})

	if err != nil {
		return err
	}

	return parse(respHeaderTag, out, data)
}
