package utils

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	jsonContentType = "application/json; charset=UTF-8"
	jsonIndent      = "  "
)

// jsonRender streams a value as the JSON body of a response. Streaming is what
// keeps the encoder's trailing newline in the payload clients receive.
type jsonRender struct {
	data   interface{}
	indent string
}

func (r jsonRender) Render(w http.ResponseWriter) error {
	r.WriteContentType(w)

	enc := json.NewEncoder(w)
	if r.indent != "" {
		enc.SetIndent("", r.indent)
	}

	return enc.Encode(r.data)
}

func (r jsonRender) WriteContentType(w http.ResponseWriter) {
	header := w.Header()
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", jsonContentType)
	}
}

// JSON answers the request with i encoded as JSON, indenting the payload when
// the client asks for a pretty one.
func JSON(c *gin.Context, code int, i interface{}) {
	indent := ""
	if _, pretty := c.Request.URL.Query()["pretty"]; pretty {
		indent = jsonIndent
	}

	c.Render(code, jsonRender{data: i, indent: indent})
}

// AbortJSON answers the request with i and skips the handlers that would have
// run next.
func AbortJSON(c *gin.Context, code int, i interface{}) {
	JSON(c, code, i)
	c.Abort()
}

// Status answers the request with the bare status message the router reports
// for a request it cannot dispatch. A HEAD request gets the status only.
func Status(c *gin.Context, code int) {
	if c.Request.Method == http.MethodHead {
		c.Status(code)
		c.Writer.WriteHeaderNow()
		return
	}

	JSON(c, code, map[string]interface{}{"message": http.StatusText(code)})
}
