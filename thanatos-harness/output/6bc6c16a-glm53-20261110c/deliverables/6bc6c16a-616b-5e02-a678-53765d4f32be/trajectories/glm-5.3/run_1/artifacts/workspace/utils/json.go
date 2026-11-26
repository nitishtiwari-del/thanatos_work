package utils

import (
	"encoding/json"

	"github.com/gin-gonic/gin"
)

// MIMEApplicationJSONCharsetUTF8 is the content type every JSON response of
// the API is sent with.
const MIMEApplicationJSONCharsetUTF8 = "application/json; charset=UTF-8"

const defaultIndent = "  "

// WriteJSON sends code and i as the response of c, encoding the body the way
// the API has always done: an HTML escaped JSON document terminated by a
// newline, pretty printed when the client asks for it with a "pretty" query
// parameter. Encoding errors mean the reply could not be delivered to the
// client; they are recorded on the request context so that they show up in the
// request log.
func WriteJSON(c *gin.Context, code int, i interface{}) {
	indent := ""
	if _, ok := c.Request.URL.Query()["pretty"]; ok {
		indent = defaultIndent
	}
	header := c.Writer.Header()
	if header.Get("Content-Type") == "" {
		header.Set("Content-Type", MIMEApplicationJSONCharsetUTF8)
	}
	c.Status(code)
	enc := json.NewEncoder(c.Writer)
	if indent != "" {
		enc.SetIndent("", indent)
	}
	if err := enc.Encode(i); err != nil {
		_ = c.Error(err)
	}
}
