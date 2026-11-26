package response

import (
	"encoding/json"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/gin-gonic/gin"
)

const (
	// jsonIndent is the indentation of pretty printed JSON responses.
	jsonIndent = "  "

	headerContentType   = "Content-Type"
	mimeApplicationJSON = "application/json"

	// prettyQueryParam makes a single response pretty printed.
	prettyQueryParam = "pretty"
)

// send writes the value as the JSON body of the response. A write failure is
// recorded on the context so that it is not lost when the caller ignores the
// returned error.
func send(c *gin.Context, code int, value any) error {
	if err := writeJSON(c, code, value); err != nil {
		c.Error(err) // the error is returned to the caller as well

		return err
	}

	return nil
}

// writeJSON writes the value as the JSON body of the response with the given
// status code. The body is indented when the request is served in debug mode or
// when it asks for a pretty printed response.
func writeJSON(c *gin.Context, code int, value any) error {
	if c.Writer.Header().Get(headerContentType) == "" {
		c.Writer.Header().Set(headerContentType, mimeApplicationJSON)
	}

	c.Status(code)

	encoder := json.NewEncoder(c.Writer)
	if indent := jsonIndentOf(c); indent != "" {
		encoder.SetIndent("", indent)
	}

	return encoder.Encode(value)
}

// jsonIndentOf returns the indentation to write the JSON body of the response with.
func jsonIndentOf(c *gin.Context) string {
	if c.GetBool(types.DebugModeContextKey.String()) {
		return jsonIndent
	}

	if _, pretty := c.Request.URL.Query()[prettyQueryParam]; pretty {
		return jsonIndent
	}

	return ""
}
