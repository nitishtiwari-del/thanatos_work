// ⚡️ Fiber is an Express inspired web framework written in Go with ☕️
// 🤖 Github Repository: https://github.com/gofiber/fiber
// 📌 API Documentation: https://docs.gofiber.io

package fiber

import (
	"bufio"
	"context"
	"crypto/tls"
	"io"
	"mime/multipart"

	"github.com/valyala/fasthttp"
)

// Ctx is the interface handlers receive. It mirrors the method set of
// *DefaultCtx, which is the implementation Fiber ships with.
//
// Fiber v2 handlers took the concrete *fiber.Ctx. Working against an interface
// lets an application swap in its own implementation through App.NewCtxFunc
// without the framework having to know about it.
//
// Ctx also declares the unexported accessors the router needs to track the
// state of a request. They keep the interface closed: the only way to
// implement Ctx is to embed *DefaultCtx.
type Ctx interface {
	// Accepts checks if the specified extensions or content types are acceptable.
	Accepts(offers ...string) string

	// AcceptsCharsets checks if the specified charset is acceptable.
	AcceptsCharsets(offers ...string) string

	// AcceptsEncodings checks if the specified encoding is acceptable.
	AcceptsEncodings(offers ...string) string

	// AcceptsLanguages checks if the specified language is acceptable.
	AcceptsLanguages(offers ...string) string

	// App returns the *App reference to the instance of the Fiber application.
	App() *App

	// Append the specified value to the HTTP response header field.
	// If the header is not already set, it creates the header with the specified value.
	Append(field string, values ...string)

	// Attachment sets the HTTP response Content-Disposition header field to attachment.
	Attachment(filename ...string)

	// AutoFormat performs content-negotiation on the Accept HTTP header.
	// It was called Format in Fiber v2.
	AutoFormat(body any) error

	// BaseURL returns (scheme + host + base path).
	BaseURL() string

	// Bind returns the request binder of the context.
	Bind() *Bind

	// Body contains the raw body submitted in a POST request, decompressed
	// when the request carries a supported Content-Encoding.
	Body() []byte

	// BodyRaw contains the raw body submitted in a POST request.
	BodyRaw() []byte

	// CBOR converts any interface or string to CBOR encoded bytes.
	CBOR(data any, ctype ...string) error

	// ClearCookie expires a specific cookie by key on the client side.
	// If no key is provided it expires all cookies that came with the request.
	ClearCookie(key ...string)

	// ClientHelloInfo returns the ClientHelloInfo of the TLS handshake, if any.
	ClientHelloInfo() *tls.ClientHelloInfo

	// Context returns the context.Context that was set by the user earlier, or
	// a non-nil empty context. It was called UserContext in Fiber v2.
	Context() context.Context

	// Cookie sets a cookie by passing a cookie struct.
	Cookie(cookie *Cookie)

	// Cookies is used for getting a cookie value by key.
	Cookies(key string, defaultValue ...string) string

	// Download transfers the file from path as an attachment.
	Download(file string, filename ...string) error

	// Drop closes the underlying connection without sending any response.
	Drop() error

	// End immediately flushes the current response and closes the connection.
	End() error

	// Format performs content-negotiation and calls the handler of the first
	// acceptable media type.
	Format(handlers ...ResFmt) error

	// FormFile returns the first file by key from a MultipartForm.
	FormFile(key string) (*multipart.FileHeader, error)

	// FormValue returns the first value by key from a MultipartForm.
	FormValue(key string, defaultValue ...string) string

	// Fresh returns true when the response is still "fresh" in the client's cache.
	Fresh() bool

	// Get returns the HTTP request header specified by field.
	Get(key string, defaultValue ...string) string

	// GetReqHeaders returns the HTTP request headers.
	GetReqHeaders() map[string][]string

	// GetRespHeader returns the HTTP response header specified by field.
	GetRespHeader(key string, defaultValue ...string) string

	// GetRespHeaders returns the HTTP response headers.
	GetRespHeaders() map[string][]string

	// GetRouteURL generates URLs to named routes, with parameters.
	GetRouteURL(routeName string, params Map) (string, error)

	// Host contains the host derived from the X-Forwarded-Host or Host HTTP
	// header, including the port.
	Host() string

	// Hostname contains the host without its port.
	Hostname() string

	// IP returns the remote IP address of the request.
	IP() string

	// IPs returns the IP addresses specified in the X-Forwarded-For header.
	IPs() []string

	// Is returns true when the Content-Type of the request matches the MIME
	// type of the given extension.
	Is(extension string) bool

	// IsFromLocal returns true if the request came from localhost.
	IsFromLocal() bool

	// IsProxyTrusted reports whether the remote address may be trusted to have
	// set the X-Forwarded-* headers.
	IsProxyTrusted() bool

	// JSON converts any interface or string to JSON.
	JSON(data any, ctype ...string) error

	// JSONP sends a JSON response with JSONP support.
	JSONP(data any, callback ...string) error

	// Links joins the links followed by the property to populate the response's
	// Link HTTP header field.
	Links(link ...string)

	// Locals makes it possible to pass any values under keys scoped to the request.
	Locals(key any, value ...any) any

	// Location sets the response Location HTTP header to the specified path parameter.
	Location(path string)

	// Method returns the HTTP request method, optionally overriding it.
	Method(override ...string) string

	// MsgPack converts any interface or string to MessagePack encoded bytes.
	MsgPack(data any, ctype ...string) error

	// MultipartForm parses the form entries from a multipart request.
	MultipartForm() (*multipart.Form, error)

	// Next executes the next method in the stack that matches the current route.
	Next() error

	// OriginalURL contains the original request URL.
	OriginalURL() string

	// Params is used to get the route parameters.
	Params(key string, defaultValue ...string) string

	// Path returns the path part of the request URL, optionally overriding it.
	Path(override ...string) string

	// Port returns the remote port of the request.
	Port() string

	// Protocol returns the HTTP protocol of the request, e.g. HTTP/1.1.
	Protocol() string

	// Queries returns a map of query parameters and their values.
	Queries() map[string]string

	// Query returns the query string parameter in the url.
	Query(key string, defaultValue ...string) string

	// Range returns a struct containing the type and a slice of ranges.
	Range(size int) (Range, error)

	// Redirect returns the Redirect reference of the context.
	Redirect() *Redirect

	// Release clears the references the context holds so it can be pooled.
	Release()

	// Render renders a template with data and sends a text/html response.
	Render(name string, bind any, layouts ...string) error

	// Request returns the *fasthttp.Request object.
	Request() *fasthttp.Request

	// RequestCtx returns the *fasthttp.RequestCtx of the request.
	// It was called Context in Fiber v2.
	RequestCtx() *fasthttp.RequestCtx

	// Response returns the *fasthttp.Response object.
	Response() *fasthttp.Response

	// RestartRouting restarts the router instead of going to the next handler.
	RestartRouting() error

	// Route returns the matched Route struct.
	Route() *Route

	// SaveFile saves any multipart file to disk.
	SaveFile(fileheader *multipart.FileHeader, path string) error

	// SaveFileToStorage saves any multipart file to an external storage system.
	SaveFileToStorage(fileheader *multipart.FileHeader, path string, storage Storage) error

	// Scheme contains the request scheme: http or https for TLS requests.
	// It was called Protocol in Fiber v2.
	Scheme() string

	// Secure returns whether a secure connection was established.
	Secure() bool

	// Send sets the HTTP response body without copying it.
	Send(body []byte) error

	// SendFile transfers the file from the specified path.
	SendFile(file string, config ...SendFile) error

	// SendStatus sets the HTTP status code and, when the body is empty, the
	// matching status message as the body.
	SendStatus(status int) error

	// SendStream sets the response body stream and optional body size.
	SendStream(stream io.Reader, size ...int) error

	// SendStreamWriter sets the response body stream writer.
	SendStreamWriter(streamWriter func(*bufio.Writer)) error

	// SendString sets the HTTP response body for string types.
	SendString(body string) error

	// Set sets the response's HTTP header field to the specified key, value.
	Set(key, val string)

	// SetContext sets a context implementation by user.
	// It was called SetUserContext in Fiber v2.
	SetContext(ctx context.Context)

	// Stale is the inverse of Fresh.
	Stale() bool

	// Status sets the HTTP status for the response. This method is chainable.
	Status(status int) Ctx

	// String returns a unique string representation of the ctx.
	String() string

	// Subdomains returns a string slice of subdomains in the domain name of the request.
	Subdomains(offset ...int) []string

	// Type sets the Content-Type HTTP header to the MIME type specified by the
	// file extension.
	Type(extension string, charset ...string) Ctx

	// Vary adds the given header field to the Vary response header.
	Vary(fields ...string)

	// ViewBind adds vars to the default view var map.
	// It was called Bind in Fiber v2.
	ViewBind(vars Map) error

	// Write appends p into the response body.
	Write(p []byte) (int, error)

	// WriteString appends s to the response body.
	WriteString(s string) (int, error)

	// Writef appends a formatted string to the response body.
	Writef(f string, a ...any) (int, error)

	// XHR returns true when the request was issued by a client library.
	XHR() bool

	// XML converts any interface or string to XML.
	XML(data any) error

	// Routing state used by the router. Unexported so that Ctx stays closed.
	getBody() []byte
	getMethodINT() int
	getIndexRoute() int
	getTreePath() string
	getDetectionPath() string
	getPathOriginal() string
	getValues() *[maxParams]string
	getMatched() bool
	setIndexHandler(handler int)
	setIndexRoute(route int)
	setMatched(matched bool)
	setRoute(route *Route)
}

// CustomCtx is the interface a user supplied context has to satisfy to be
// usable with App.NewCtxFunc.
//
// Because Ctx declares unexported methods, a custom context must embed
// *DefaultCtx; it can then override any method it wants to change.
type CustomCtx interface {
	Ctx

	// Reset prepares the context for a new request. Implementations that
	// override it must call the embedded *DefaultCtx implementation.
	Reset(fctx *fasthttp.RequestCtx)
}

// Compile time guarantee that the shipped implementation keeps satisfying both
// interfaces.
var _ CustomCtx = (*DefaultCtx)(nil)
