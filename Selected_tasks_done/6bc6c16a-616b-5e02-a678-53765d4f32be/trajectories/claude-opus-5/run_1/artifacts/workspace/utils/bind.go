package utils

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// Bind decodes the body of the request into i, using the format the client
// announced. A request without a body leaves i untouched, and a body the API
// cannot decode is reported as an HTTPError spelling out what is wrong with it.
func Bind(c *gin.Context, i interface{}) error {
	if c.Request.ContentLength == 0 {
		return nil
	}

	b, err := binderFor(c.Request.Header.Get("Content-Type"))
	if err != nil {
		return err
	}

	if err := c.ShouldBindWith(i, b); err != nil {
		return bindError(err)
	}

	return nil
}

func binderFor(contentType string) (binding.Binding, error) {
	switch {
	case strings.HasPrefix(contentType, gin.MIMEJSON):
		return binding.JSON, nil
	case strings.HasPrefix(contentType, gin.MIMEXML), strings.HasPrefix(contentType, gin.MIMEXML2):
		return binding.XML, nil
	case strings.HasPrefix(contentType, gin.MIMEPOSTForm),
		strings.HasPrefix(contentType, gin.MIMEMultipartPOSTForm):
		return binding.Form, nil
	default:
		return nil, ErrUnsupportedMediaType
	}
}

func bindError(err error) error {
	var message string

	switch e := err.(type) {
	case *json.UnmarshalTypeError:
		message = fmt.Sprintf(
			"Unmarshal type error: expected=%v, got=%v, field=%v, offset=%v",
			e.Type, e.Value, e.Field, e.Offset,
		)
	case *json.SyntaxError:
		message = fmt.Sprintf("Syntax error: offset=%v, error=%v", e.Offset, e.Error())
	case *xml.UnsupportedTypeError:
		message = fmt.Sprintf("Unsupported type error: type=%v, error=%v", e.Type, e.Error())
	case *xml.SyntaxError:
		message = fmt.Sprintf("Syntax error: line=%v, error=%v", e.Line, e.Error())
	default:
		message = err.Error()
	}

	return NewHTTPError(http.StatusBadRequest, message)
}
