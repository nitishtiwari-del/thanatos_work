package ginhttp

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

// MIME types and headers used by the HTTP layer.
const (
	MIMEApplicationJSON            = "application/json"
	MIMEApplicationJSONCharsetUTF8 = "application/json; charset=UTF-8"
	MIMEApplicationXML             = "application/xml"
	MIMETextXML                    = "text/xml"
	MIMEApplicationForm            = "application/x-www-form-urlencoded"
	MIMEMultipartForm              = "multipart/form-data"
	MIMETextPlain                  = "text/plain"
	MIMETextPlainCharsetUTF8       = "text/plain; charset=UTF-8"
	MIMETextHTML                   = "text/html"
	MIMETextHTMLCharsetUTF8        = "text/html; charset=utf-8"

	HeaderAllow       = "Allow"
	HeaderContentType = "Content-Type"
	HeaderLocation    = "Location"
	HeaderOrigin      = "Origin"
	HeaderVary        = "Vary"

	defaultIndent = "  "
)

// pretty returns the indentation used for JSON responses: two spaces when the
// engine runs in debug mode or the query string carries a `pretty` parameter.
func pretty(c *gin.Context) string {
	if Debug(c) {
		return defaultIndent
	}
	if _, ok := c.Request.URL.Query()["pretty"]; ok {
		return defaultIndent
	}
	return ""
}

// writeContentType sets the Content-Type header when the response does not
// already carry one, so an explicitly set Content-Type is kept.
func writeContentType(c *gin.Context, value string) {
	header := c.Writer.Header()
	if header.Get(HeaderContentType) == "" {
		header.Set(HeaderContentType, value)
	}
}

// JSON serializes i as a JSON response with the given status code. The body is
// written with encoding/json's Encoder, so HTML characters are escaped and
// the payload ends with a newline.
func JSON(c *gin.Context, code int, i any) error {
	writeContentType(c, MIMEApplicationJSON)
	c.Writer.WriteHeader(code)

	enc := json.NewEncoder(c.Writer)
	if indent := pretty(c); indent != "" {
		enc.SetIndent("", indent)
	}

	return enc.Encode(i)
}

// String writes the given string as a text/plain response with the status code.
func String(c *gin.Context, code int, s string) error {
	return Blob(c, code, MIMETextPlainCharsetUTF8, []byte(s))
}

// Blob writes the given bytes with the provided content type and status code.
func Blob(c *gin.Context, code int, contentType string, b []byte) error {
	writeContentType(c, contentType)
	c.Writer.WriteHeader(code)

	_, err := c.Writer.Write(b)
	return err
}

// NoContent responds with the given status code and no body.
func NoContent(c *gin.Context, code int) error {
	c.Writer.WriteHeader(code)
	return nil
}

// Redirect responds with a redirection to the given url.
func Redirect(c *gin.Context, code int, url string) error {
	c.Writer.Header().Set(HeaderLocation, url)
	return NoContent(c, code)
}
