package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
)

// Request is a single HTTP request built with the fluent setters of this type
// and sent with Send.
//
// It replaces the Agent of Fiber v2.
type Request struct {
	client *Client
	raw    *fasthttp.Request

	ctx context.Context //nolint:containedctx // A request carries its own context on purpose.

	url     string
	timeout time.Duration

	formData  map[string][]string
	files     []*File
	pathParam map[string]string
}

// File is a file part of a multipart request body.
type File struct {
	// Reader is the content of the file. When it is nil the content is read
	// from Path.
	Reader io.ReadCloser

	// Name is the form field name of the part.
	Name string

	// FileName is the file name reported to the server. It defaults to the
	// base name of Path.
	FileName string

	// Path is the path of the file to send.
	Path string
}

func newRequest(c *Client) *Request {
	return &Request{
		client: c,
		raw:    fasthttp.AcquireRequest(),
	}
}

// AcquireRequest returns a request bound to the default client.
func AcquireRequest() *Request {
	return C().R()
}

// RawRequest returns the underlying fasthttp request.
func (r *Request) RawRequest() *fasthttp.Request {
	return r.raw
}

// SetMethod sets the HTTP method of the request.
func (r *Request) SetMethod(method string) *Request {
	r.raw.Header.SetMethod(method)
	return r
}

// Method returns the HTTP method of the request.
func (r *Request) Method() string {
	return string(r.raw.Header.Method())
}

// SetURL sets the URL of the request. A URL without a scheme is resolved
// against the base URL of the client.
func (r *Request) SetURL(url string) *Request {
	r.url = url
	return r
}

// URL returns the URL of the request as it was set.
func (r *Request) URL() string {
	return r.url
}

// SetContext sets the context of the request; cancelling it aborts the
// request.
func (r *Request) SetContext(ctx context.Context) *Request {
	r.ctx = ctx
	return r
}

// Context returns the context of the request, or context.Background when none
// was set.
func (r *Request) Context() context.Context {
	if r.ctx == nil {
		return context.Background()
	}

	return r.ctx
}

// SetTimeout sets the timeout of the request; it overrides the timeout of the
// client.
func (r *Request) SetTimeout(timeout time.Duration) *Request {
	r.timeout = timeout
	return r
}

// SetHeader sets a request header, replacing the values set for the key
// before.
func (r *Request) SetHeader(key, value string) *Request {
	r.raw.Header.Set(key, value)
	return r
}

// AddHeader adds a request header value.
func (r *Request) AddHeader(key, value string) *Request {
	r.raw.Header.Add(key, value)
	return r
}

// SetParam sets a query parameter, replacing the values set for the key
// before.
func (r *Request) SetParam(key, value string) *Request {
	r.raw.URI().QueryArgs().Set(key, value)
	return r
}

// AddParam adds a query parameter value.
func (r *Request) AddParam(key, value string) *Request {
	r.raw.URI().QueryArgs().Add(key, value)
	return r
}

// SetPathParam sets a path parameter; every ":key" in the URL is replaced with
// its value before the request is sent.
func (r *Request) SetPathParam(key, value string) *Request {
	if r.pathParam == nil {
		r.pathParam = make(map[string]string)
	}
	r.pathParam[key] = value
	return r
}

// SetCookie sets a request cookie.
func (r *Request) SetCookie(key, value string) *Request {
	r.raw.Header.SetCookie(key, value)
	return r
}

// SetRawBody sets the request body without encoding it.
func (r *Request) SetRawBody(body []byte) *Request {
	r.raw.SetBody(body)
	return r
}

// SetJSON encodes v with the JSON encoder of the client and sends it as the
// request body.
func (r *Request) SetJSON(v any) error {
	body, err := r.client.jsonMarshal(v)
	if err != nil {
		return fmt.Errorf("client: failed to marshal json: %w", err)
	}

	r.raw.SetBody(body)
	r.raw.Header.SetContentType(fiber.MIMEApplicationJSON)

	return nil
}

// SetXML encodes v with the XML encoder of the client and sends it as the
// request body.
func (r *Request) SetXML(v any) error {
	body, err := r.client.xmlMarshal(v)
	if err != nil {
		return fmt.Errorf("client: failed to marshal xml: %w", err)
	}

	r.raw.SetBody(body)
	r.raw.Header.SetContentType(fiber.MIMEApplicationXML)

	return nil
}

// SetFormData adds a form field to the request body.
func (r *Request) SetFormData(key, value string) *Request {
	if r.formData == nil {
		r.formData = make(map[string][]string)
	}
	r.formData[key] = append(r.formData[key], value)
	return r
}

// SetFile adds a file to the multipart request body.
func (r *Request) SetFile(name, path string) *Request {
	r.files = append(r.files, &File{Name: name, Path: path})
	return r
}

// AddFile adds a prepared file to the multipart request body.
func (r *Request) AddFile(file *File) *Request {
	r.files = append(r.files, file)
	return r
}

// ErrNoBodyToWrite is returned when a multipart body was requested but no form
// field and no file was added.
var ErrNoBodyToWrite = errors.New("client: no form data or file to write")

// Send sends the request and returns the response. The caller owns the
// response and has to release it with Response.Close once it is done with it.
func (r *Request) Send() (*Response, error) {
	defer fasthttp.ReleaseRequest(r.raw)

	url, err := r.client.resolveURL(r.applyPathParams(r.url))
	if err != nil {
		return nil, err
	}

	// Query parameters that are already on the request have to survive
	// setting the URI, so they are re-applied afterwards.
	args := fasthttp.AcquireArgs()
	defer fasthttp.ReleaseArgs(args)
	r.raw.URI().QueryArgs().CopyTo(args)

	r.raw.SetRequestURI(url)
	args.VisitAll(func(key, value []byte) {
		r.raw.URI().QueryArgs().AddBytesKV(key, value)
	})

	if err := r.writeBody(); err != nil {
		return nil, err
	}

	r.client.applyDefaults(r)

	for _, hook := range r.client.requestHooks {
		if err := hook(r.client, r); err != nil {
			return nil, err
		}
	}

	resp := newResponse(r.client, r)

	if err := r.roundTrip(resp); err != nil {
		resp.Close()
		return nil, err
	}

	for _, hook := range r.client.responseHooks {
		if err := hook(r.client, resp, r); err != nil {
			resp.Close()
			return nil, err
		}
	}

	return resp, nil
}

// roundTrip performs the exchange, honouring the timeout and the context of
// the request.
func (r *Request) roundTrip(resp *Response) error {
	timeout := r.timeout
	if timeout == 0 {
		r.client.mu.RLock()
		timeout = r.client.timeout
		r.client.mu.RUnlock()
	}

	if deadline, ok := r.Context().Deadline(); ok {
		if remaining := time.Until(deadline); timeout == 0 || remaining < timeout {
			timeout = remaining
		}
	}

	done := make(chan error, 1)
	go func() {
		if timeout > 0 {
			done <- r.client.fasthttp.DoTimeout(r.raw, resp.raw, timeout)
			return
		}
		done <- r.client.fasthttp.Do(r.raw, resp.raw)
	}()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("client: request failed: %w", err)
		}
		return nil
	case <-r.Context().Done():
		return r.Context().Err() //nolint:wrapcheck // the context error is what the caller wants to see
	}
}

// applyPathParams substitutes the ":key" placeholders of the URL.
func (r *Request) applyPathParams(url string) string {
	for key, value := range r.pathParam {
		url = strings.ReplaceAll(url, ":"+key, value)
	}

	return url
}

// writeBody encodes the form fields and the files of the request, if any.
func (r *Request) writeBody() error {
	if len(r.files) == 0 {
		if len(r.formData) == 0 {
			return nil
		}

		args := fasthttp.AcquireArgs()
		defer fasthttp.ReleaseArgs(args)

		for key, values := range r.formData {
			for _, value := range values {
				args.Add(key, value)
			}
		}

		r.raw.SetBody(args.QueryString())
		r.raw.Header.SetContentType(fiber.MIMEApplicationForm)

		return nil
	}

	buf := r.raw.BodyWriter()
	writer := multipart.NewWriter(buf)

	for key, values := range r.formData {
		for _, value := range values {
			if err := writer.WriteField(key, value); err != nil {
				return fmt.Errorf("client: failed to write form field %q: %w", key, err)
			}
		}
	}

	for _, file := range r.files {
		if err := writeFile(writer, file); err != nil {
			return err
		}
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("client: failed to close multipart writer: %w", err)
	}

	r.raw.Header.SetContentType(writer.FormDataContentType())

	return nil
}

func writeFile(writer *multipart.Writer, file *File) error {
	name := file.Name
	if name == "" {
		name = "file"
	}

	fileName := file.FileName
	if fileName == "" {
		fileName = filepath.Base(file.Path)
	}

	content := file.Reader
	if content == nil {
		if file.Path == "" {
			return ErrNoBodyToWrite
		}

		opened, err := os.Open(filepath.Clean(file.Path))
		if err != nil {
			return fmt.Errorf("client: failed to open %q: %w", file.Path, err)
		}
		content = opened
	}
	defer content.Close() //nolint:errcheck // the file is only read

	part, err := writer.CreateFormFile(name, fileName)
	if err != nil {
		return fmt.Errorf("client: failed to create form file %q: %w", name, err)
	}

	if _, err := io.Copy(part, content); err != nil {
		return fmt.Errorf("client: failed to write form file %q: %w", name, err)
	}

	return nil
}

// applyDefaults copies the client wide headers, query parameters and cookies
// onto the request, without overwriting what the request set itself.
func (c *Client) applyDefaults(r *Request) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for key, values := range c.header {
		if len(r.raw.Header.Peek(key)) > 0 {
			continue
		}
		for _, value := range values {
			r.raw.Header.Add(key, value)
		}
	}

	for key, values := range c.param {
		if r.raw.URI().QueryArgs().Has(key) {
			continue
		}
		for _, value := range values {
			r.raw.URI().QueryArgs().Add(key, value)
		}
	}

	for key, value := range c.cookie {
		if len(r.raw.Header.Cookie(key)) > 0 {
			continue
		}
		r.raw.Header.SetCookie(key, value)
	}

	if c.userAgent != "" && len(r.raw.Header.UserAgent()) == 0 {
		r.raw.Header.SetUserAgent(c.userAgent)
	}
}
