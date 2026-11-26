package client

import (
	"fmt"
	"strings"

	"github.com/gofiber/utils/v2"
	"github.com/valyala/fasthttp"
)

// Response is the response of a Request. Close releases it back to the pool.
type Response struct {
	client  *Client
	request *Request
	raw     *fasthttp.Response
}

func newResponse(c *Client, r *Request) *Response {
	return &Response{
		client:  c,
		request: r,
		raw:     fasthttp.AcquireResponse(),
	}
}

// RawResponse returns the underlying fasthttp response.
func (r *Response) RawResponse() *fasthttp.Response {
	return r.raw
}

// Request returns the request the response belongs to.
func (r *Response) Request() *Request {
	return r.request
}

// StatusCode returns the status code of the response.
func (r *Response) StatusCode() int {
	return r.raw.StatusCode()
}

// Status returns the status message that belongs to the status code.
func (r *Response) Status() string {
	return utils.StatusMessage(r.raw.StatusCode())
}

// Protocol returns the HTTP protocol of the response, e.g. HTTP/1.1.
func (r *Response) Protocol() string {
	return string(r.raw.Header.Protocol())
}

// Header returns the first value of the response header named key.
func (r *Response) Header(key string) string {
	return string(r.raw.Header.Peek(key))
}

// Headers returns all values of the response header named key.
func (r *Response) Headers(key string) []string {
	values := r.raw.Header.PeekAll(key)
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, string(value))
	}

	return out
}

// Cookies returns the cookies the response set.
func (r *Response) Cookies() []*fasthttp.Cookie {
	cookies := make([]*fasthttp.Cookie, 0)
	r.raw.Header.VisitAllCookie(func(key, value []byte) {
		cookie := fasthttp.AcquireCookie()
		_ = cookie.ParseBytes(value) //nolint:errcheck // the value comes from the parsed response
		cookie.SetKeyBytes(key)
		cookies = append(cookies, cookie)
	})

	return cookies
}

// Body returns the raw response body. It is only valid until Close is called.
func (r *Response) Body() []byte {
	return r.raw.Body()
}

// String returns the response body as a string, trimmed of surrounding
// whitespace.
func (r *Response) String() string {
	return strings.TrimSpace(string(r.raw.Body()))
}

// JSON decodes the response body into v with the JSON decoder of the client.
func (r *Response) JSON(v any) error {
	if err := r.client.jsonUnmarshal(r.raw.Body(), v); err != nil {
		return fmt.Errorf("client: failed to unmarshal json: %w", err)
	}

	return nil
}

// XML decodes the response body into v with the XML decoder of the client.
func (r *Response) XML(v any) error {
	if err := r.client.xmlUnmarshal(r.raw.Body(), v); err != nil {
		return fmt.Errorf("client: failed to unmarshal xml: %w", err)
	}

	return nil
}

// Save writes the response body to w.
func (r *Response) Save(w interface{ Write([]byte) (int, error) }) error {
	if _, err := w.Write(r.raw.Body()); err != nil {
		return fmt.Errorf("client: failed to save response body: %w", err)
	}

	return nil
}

// Close releases the response. Do not use the response or anything derived
// from its body afterwards.
func (r *Response) Close() {
	if r.raw == nil {
		return
	}

	fasthttp.ReleaseResponse(r.raw)
	r.raw = nil
}
