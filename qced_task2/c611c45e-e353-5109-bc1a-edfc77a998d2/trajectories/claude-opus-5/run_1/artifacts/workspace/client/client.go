// Package client provides the Fiber HTTP client.
//
// In Fiber v2 the client (Agent, Client, Request, Response) lived in the root
// package, which meant that every application importing the framework also
// pulled in the client. In v3 it is a package of its own, and the fluent
// request builder replaces the agent.
package client

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/valyala/fasthttp"
)

// RequestHook is invoked before a request is sent. It may inspect and modify
// the request.
type RequestHook func(c *Client, req *Request) error

// ResponseHook is invoked after a response was received. It may inspect the
// response, for example to log or to collect metrics.
type ResponseHook func(c *Client, resp *Response, req *Request) error

// Client is an HTTP client. It is safe for concurrent use; the per-request
// state lives in Request.
type Client struct {
	fasthttp *fasthttp.Client

	jsonMarshal   utils.JSONMarshal
	jsonUnmarshal utils.JSONUnmarshal
	xmlMarshal    utils.XMLMarshal
	xmlUnmarshal  utils.XMLUnmarshal

	baseURL   string
	userAgent string

	header map[string][]string
	param  map[string][]string
	cookie map[string]string

	requestHooks  []RequestHook
	responseHooks []ResponseHook

	timeout time.Duration

	mu sync.RWMutex
}

// New creates a client with the default configuration.
func New() *Client {
	return &Client{
		fasthttp:      &fasthttp.Client{},
		jsonMarshal:   json.Marshal,
		jsonUnmarshal: json.Unmarshal,
		xmlMarshal:    xml.Marshal,
		xmlUnmarshal:  xml.Unmarshal,
		header:        make(map[string][]string),
		param:         make(map[string][]string),
		cookie:        make(map[string]string),
	}
}

var (
	defaultClient     *Client
	defaultClientOnce sync.Once
)

// C returns the client shared by the package level request helpers.
func C() *Client {
	defaultClientOnce.Do(func() {
		defaultClient = New()
	})

	return defaultClient
}

// Client returns the underlying fasthttp client, for settings this package
// does not surface itself.
func (c *Client) Client() *fasthttp.Client {
	return c.fasthttp
}

// SetBaseURL sets the URL every relative request URL is resolved against.
func (c *Client) SetBaseURL(url string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.baseURL = url
	return c
}

// BaseURL returns the base URL of the client.
func (c *Client) BaseURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.baseURL
}

// SetUserAgent sets the User-Agent header of every request.
func (c *Client) SetUserAgent(ua string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.userAgent = ua
	return c
}

// SetTimeout sets the timeout of every request. A zero timeout disables it.
func (c *Client) SetTimeout(timeout time.Duration) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.timeout = timeout
	return c
}

// SetHeader sets a header on every request, replacing the values that were
// set for the key before.
func (c *Client) SetHeader(key, value string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.header[key] = []string{value}
	return c
}

// AddHeader adds a header value to every request.
func (c *Client) AddHeader(key, value string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.header[key] = append(c.header[key], value)
	return c
}

// SetParam sets a query parameter on every request, replacing the values that
// were set for the key before.
func (c *Client) SetParam(key, value string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.param[key] = []string{value}
	return c
}

// AddParam adds a query parameter value to every request.
func (c *Client) AddParam(key, value string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.param[key] = append(c.param[key], value)
	return c
}

// SetCookie sets a cookie on every request.
func (c *Client) SetCookie(key, value string) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cookie[key] = value
	return c
}

// SetJSONMarshal replaces the JSON encoder used by Request.SetJSON.
func (c *Client) SetJSONMarshal(f utils.JSONMarshal) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.jsonMarshal = f
	return c
}

// SetJSONUnmarshal replaces the JSON decoder used by Response.JSON.
func (c *Client) SetJSONUnmarshal(f utils.JSONUnmarshal) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.jsonUnmarshal = f
	return c
}

// SetXMLMarshal replaces the XML encoder used by Request.SetXML.
func (c *Client) SetXMLMarshal(f utils.XMLMarshal) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.xmlMarshal = f
	return c
}

// SetXMLUnmarshal replaces the XML decoder used by Response.XML.
func (c *Client) SetXMLUnmarshal(f utils.XMLUnmarshal) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.xmlUnmarshal = f
	return c
}

// AddRequestHook adds hooks that run before a request is sent.
func (c *Client) AddRequestHook(hooks ...RequestHook) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.requestHooks = append(c.requestHooks, hooks...)
	return c
}

// AddResponseHook adds hooks that run after a response was received.
func (c *Client) AddResponseHook(hooks ...ResponseHook) *Client {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.responseHooks = append(c.responseHooks, hooks...)
	return c
}

// R returns a new Request bound to the client.
func (c *Client) R() *Request {
	return newRequest(c)
}

// Get sends a GET request to url.
func (c *Client) Get(url string, cfg ...Config) (*Response, error) {
	return c.do(fiber.MethodGet, url, cfg...)
}

// Head sends a HEAD request to url.
func (c *Client) Head(url string, cfg ...Config) (*Response, error) {
	return c.do(fiber.MethodHead, url, cfg...)
}

// Post sends a POST request to url.
func (c *Client) Post(url string, cfg ...Config) (*Response, error) {
	return c.do(fiber.MethodPost, url, cfg...)
}

// Put sends a PUT request to url.
func (c *Client) Put(url string, cfg ...Config) (*Response, error) {
	return c.do(fiber.MethodPut, url, cfg...)
}

// Patch sends a PATCH request to url.
func (c *Client) Patch(url string, cfg ...Config) (*Response, error) {
	return c.do(fiber.MethodPatch, url, cfg...)
}

// Delete sends a DELETE request to url.
func (c *Client) Delete(url string, cfg ...Config) (*Response, error) {
	return c.do(fiber.MethodDelete, url, cfg...)
}

// Options sends an OPTIONS request to url.
func (c *Client) Options(url string, cfg ...Config) (*Response, error) {
	return c.do(fiber.MethodOptions, url, cfg...)
}

func (c *Client) do(method, url string, cfg ...Config) (*Response, error) {
	req := c.R().SetMethod(method).SetURL(url)
	if len(cfg) > 0 {
		if err := cfg[0].applyTo(req); err != nil {
			return nil, err
		}
	}

	return req.Send()
}

// Get sends a GET request with the default client.
func Get(url string, cfg ...Config) (*Response, error) { return C().Get(url, cfg...) }

// Head sends a HEAD request with the default client.
func Head(url string, cfg ...Config) (*Response, error) { return C().Head(url, cfg...) }

// Post sends a POST request with the default client.
func Post(url string, cfg ...Config) (*Response, error) { return C().Post(url, cfg...) }

// Put sends a PUT request with the default client.
func Put(url string, cfg ...Config) (*Response, error) { return C().Put(url, cfg...) }

// Patch sends a PATCH request with the default client.
func Patch(url string, cfg ...Config) (*Response, error) { return C().Patch(url, cfg...) }

// Delete sends a DELETE request with the default client.
func Delete(url string, cfg ...Config) (*Response, error) { return C().Delete(url, cfg...) }

// Options sends an OPTIONS request with the default client.
func Options(url string, cfg ...Config) (*Response, error) { return C().Options(url, cfg...) }

// ErrURLFormat is returned when a request has no usable URL.
var ErrURLFormat = errors.New("client: the url is empty or does not start with a scheme")

// resolveURL joins the base URL of the client with the URL of the request.
func (c *Client) resolveURL(url string) (string, error) {
	base := c.BaseURL()

	switch {
	case strings.HasPrefix(url, "http://"), strings.HasPrefix(url, "https://"):
	case base == "":
		return "", ErrURLFormat
	default:
		url = strings.TrimRight(base, "/") + "/" + strings.TrimLeft(url, "/")
	}

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("%w: %q", ErrURLFormat, url)
	}

	return url, nil
}

// Config lets the shortcut methods configure the request they build without
// going through the builder:
//
//	resp, err := client.Get("https://example.com", client.Config{
//	    Param: map[string]string{"q": "fiber"},
//	})
type Config struct {
	// Ctx is the context of the request; cancelling it aborts the request.
	Ctx context.Context //nolint:containedctx // The config is per request, so carrying the context is intended.

	// Body is sent as the request body. []byte and string are sent as is,
	// anything else is encoded as JSON.
	Body any

	// Header, Param and Cookie are set on the request.
	Header map[string]string
	Param  map[string]string
	Cookie map[string]string

	// FormData is sent as an application/x-www-form-urlencoded body.
	FormData map[string]string

	// UserAgent and Referer set the matching headers.
	UserAgent string
	Referer   string

	// Timeout is the deadline of the request; it overrides the timeout of
	// the client.
	Timeout time.Duration
}

func (cfg Config) applyTo(req *Request) error {
	if cfg.Ctx != nil {
		req.SetContext(cfg.Ctx)
	}
	for k, v := range cfg.Header {
		req.SetHeader(k, v)
	}
	for k, v := range cfg.Param {
		req.SetParam(k, v)
	}
	for k, v := range cfg.Cookie {
		req.SetCookie(k, v)
	}
	for k, v := range cfg.FormData {
		req.SetFormData(k, v)
	}
	if cfg.UserAgent != "" {
		req.SetHeader(fiber.HeaderUserAgent, cfg.UserAgent)
	}
	if cfg.Referer != "" {
		req.SetHeader(fiber.HeaderReferer, cfg.Referer)
	}
	if cfg.Timeout != 0 {
		req.SetTimeout(cfg.Timeout)
	}

	if cfg.Body == nil {
		return nil
	}

	switch body := cfg.Body.(type) {
	case []byte:
		req.SetRawBody(body)
	case string:
		req.SetRawBody([]byte(body))
	default:
		return req.SetJSON(body)
	}

	return nil
}
