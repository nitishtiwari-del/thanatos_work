package logging

import (
	"bufio"
	"net"

	"github.com/gin-gonic/gin"
)

// ginResponseWriter adapts a CustomResponseWriter to gin's ResponseWriter, so
// everything the rest of the chain writes through the gin writer passes
// through it: the logged status, size and body are what the client received.
type ginResponseWriter struct {
	*CustomResponseWriter
	gin.ResponseWriter
}

var _ gin.ResponseWriter = (*ginResponseWriter)(nil)

// Write writes the data into the response body.
func (w *ginResponseWriter) Write(data []byte) (int, error) {
	return w.CustomResponseWriter.Write(data)
}

// WriteHeader sends an HTTP response header with the provided status code.
func (w *ginResponseWriter) WriteHeader(statusCode int) {
	if w.ResponseWriter.Written() {
		return
	}

	w.CustomResponseWriter.WriteHeader(statusCode)
}

// WriteString writes the string into the response body.
func (w *ginResponseWriter) WriteString(s string) (int, error) {
	return w.CustomResponseWriter.Write([]byte(s))
}

// Status returns the HTTP status code written to the response.
func (w *ginResponseWriter) Status() int {
	return w.CustomResponseWriter.Status()
}

// Size returns the number of bytes written to the response.
func (w *ginResponseWriter) Size() int {
	return w.CustomResponseWriter.Size()
}

// Written returns true if the response was already written.
func (w *ginResponseWriter) Written() bool {
	return w.ResponseWriter.Written()
}

// WriteHeaderNow forces to write the HTTP header (status code + headers).
func (w *ginResponseWriter) WriteHeaderNow() {
	w.ResponseWriter.WriteHeaderNow()
}

// Hijack implements the http.Hijacker interface to allow an HTTP handler to
// take over the connection.
func (w *ginResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return w.ResponseWriter.Hijack()
}
