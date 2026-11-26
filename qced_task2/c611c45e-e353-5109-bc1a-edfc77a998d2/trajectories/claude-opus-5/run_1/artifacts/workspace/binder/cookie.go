package binder

import "github.com/valyala/fasthttp"

// CookieBinding binds the request cookies to a struct using the "cookie"
// struct tag.
type CookieBinding struct {
	EnableSplitting bool
}

// Name returns the binding name.
func (*CookieBinding) Name() string {
	return cookieTag
}

// Bind parses the request cookies and returns the result.
func (b *CookieBinding) Bind(req *fasthttp.Request, out any) error {
	data := make(map[string][]string)
	var err error

	req.Header.VisitAllCookie(func(key, val []byte) {
		if err != nil {
			return
		}

		err = formatBindData(cookieTag, out, data, string(key), string(val), b.EnableSplitting, false)
	})

	if err != nil {
		return err
	}

	return parse(cookieTag, out, data)
}
