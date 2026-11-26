// Package binder binds HTTP request data (path parameters, query parameters and
// the request body) into Go structs.
//
// Binding is done in the following order: 1) path params; 2) query params;
// 3) request body. Each step COULD override values bound by the previous step.
// Query parameters are only bound for GET, DELETE and HEAD requests to avoid
// precedence issues with the request body.
//
// Only fields with an explicit `param`, `query` or `form` tag are bound from the
// respective source, while the request body is decoded by the decoder matching
// the request Content-Type.
package binder

import (
	"encoding"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/httperror"
	"github.com/gin-gonic/gin"
)

// MIME types understood by the body binder.
const (
	MIMEApplicationJSON = "application/json"
	MIMEApplicationXML  = "application/xml"
	MIMETextXML         = "text/xml"
	MIMEApplicationForm = "application/x-www-form-urlencoded"
	MIMEMultipartForm   = "multipart/form-data"
)

// defaultMemory is the maximum amount of memory used when parsing a
// multipart/form-data request body.
const defaultMemory = 32 << 20 // 32 MB

// Unmarshaler is the interface used to wrap the UnmarshalParam method.
// Types that don't implement this, but do implement encoding.TextUnmarshaler
// will use that interface instead.
type Unmarshaler interface {
	// UnmarshalParam decodes and assigns a value from a form or query param.
	UnmarshalParam(param string) error
}

// multipleUnmarshaler is used by the binder to unmarshal multiple values from a
// request at once. For example a request could have multiple query fields
// `?a=1&a=2&b=test`, in that case the slice `["1", "2"]` is passed for `a`.
type multipleUnmarshaler interface {
	UnmarshalParams(params []string) error
}

// Bind binds path params, query params and the request body into the provided
// destination.
func Bind(c *gin.Context, i any) error {
	if err := bindPathParams(c, i); err != nil {
		return err
	}

	// Only bind query parameters for GET/DELETE/HEAD to avoid unexpected behavior with destination
	// struct binding from body. For example a request URL `&id=1&lang=en` with body
	// `{"id":100,"lang":"de"}` would lead to precedence issues.
	switch c.Request.Method {
	case http.MethodGet, http.MethodDelete, http.MethodHead:
		if err := bindQueryParams(c, i); err != nil {
			return err
		}
	}

	return bindBody(c, i)
}

// bindPathParams binds the path params of the matched route to the destination.
func bindPathParams(c *gin.Context, i any) error {
	params := make(map[string][]string, len(c.Params))
	for _, param := range c.Params {
		params[param.Key] = []string{param.Value}
	}

	if err := bindData(i, params, "param"); err != nil {
		return httperror.NewHTTPError(http.StatusBadRequest, err.Error()).SetInternal(err)
	}

	return nil
}

// bindQueryParams binds the query params of the request to the destination.
func bindQueryParams(c *gin.Context, i any) error {
	if err := bindData(i, c.Request.URL.Query(), "query"); err != nil {
		return httperror.NewHTTPError(http.StatusBadRequest, err.Error()).SetInternal(err)
	}

	return nil
}

// bindBody binds the request body to the destination using the decoder selected
// by the request Content-Type.
func bindBody(c *gin.Context, i any) error {
	req := c.Request
	if req.ContentLength == 0 {
		return nil
	}

	ctype := req.Header.Get("Content-Type")
	switch {
	case strings.HasPrefix(ctype, MIMEApplicationJSON):
		if err := decodeJSON(req, i); err != nil {
			var he *httperror.HTTPError
			if errors.As(err, &he) {
				return err
			}

			return httperror.NewHTTPError(http.StatusBadRequest, err.Error()).SetInternal(err)
		}
	case strings.HasPrefix(ctype, MIMEApplicationXML), strings.HasPrefix(ctype, MIMETextXML):
		if err := xml.NewDecoder(req.Body).Decode(i); err != nil {
			var ute *xml.UnsupportedTypeError
			var se *xml.SyntaxError

			switch {
			case errors.As(err, &ute):
				return httperror.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Unsupported type error: type=%v, error=%v", ute.Type, ute.Error())).SetInternal(err)
			case errors.As(err, &se):
				return httperror.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Syntax error: line=%v, error=%v", se.Line, se.Error())).SetInternal(err)
			}

			return httperror.NewHTTPError(http.StatusBadRequest, err.Error()).SetInternal(err)
		}
	case strings.HasPrefix(ctype, MIMEApplicationForm), strings.HasPrefix(ctype, MIMEMultipartForm):
		params, err := formParams(req)
		if err != nil {
			return httperror.NewHTTPError(http.StatusBadRequest, err.Error()).SetInternal(err)
		}

		if err := bindData(i, params, "form"); err != nil {
			return httperror.NewHTTPError(http.StatusBadRequest, err.Error()).SetInternal(err)
		}
	default:
		return httperror.ErrUnsupportedMediaType
	}

	return nil
}

// decodeJSON decodes the request body as JSON, translating decoding failures
// into bad request errors.
func decodeJSON(req *http.Request, i any) error {
	err := json.NewDecoder(req.Body).Decode(i)

	var ute *json.UnmarshalTypeError
	var se *json.SyntaxError

	switch {
	case errors.As(err, &ute):
		return httperror.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Unmarshal type error: expected=%v, got=%v, field=%v, offset=%v", ute.Type, ute.Value, ute.Field, ute.Offset)).SetInternal(err)
	case errors.As(err, &se):
		return httperror.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Syntax error: offset=%v, error=%v", se.Offset, se.Error())).SetInternal(err)
	}

	return err
}

// formParams parses and returns the form values of the request. Note that for
// non multipart/form-data requests the standard library parses form data from
// BOTH the URL and the body.
func formParams(req *http.Request) (url.Values, error) {
	if strings.HasPrefix(req.Header.Get("Content-Type"), MIMEMultipartForm) {
		if err := req.ParseMultipartForm(defaultMemory); err != nil {
			return nil, err
		}
	} else if err := req.ParseForm(); err != nil {
		return nil, err
	}

	return req.Form, nil
}

// bindData binds ONLY the fields of the destination struct that have an EXPLICIT tag.
func bindData(destination any, data map[string][]string, tag string) error {
	if destination == nil || len(data) == 0 {
		return nil
	}

	typ := reflect.TypeOf(destination).Elem()
	val := reflect.ValueOf(destination).Elem()

	// Support binding to limited Map destinations:
	// - map[string][]string,
	// - map[string]string <-- (binds first value from data slice)
	// - map[string]interface{}
	if typ.Kind() == reflect.Map && typ.Key().Kind() == reflect.String {
		k := typ.Elem().Kind()
		isElemInterface := k == reflect.Interface
		isElemString := k == reflect.String
		isElemSliceOfStrings := k == reflect.Slice && typ.Elem().Elem().Kind() == reflect.String
		if !isElemSliceOfStrings && !isElemString && !isElemInterface {
			return nil
		}

		if val.IsNil() {
			val.Set(reflect.MakeMap(typ))
		}

		for k, v := range data {
			if isElemString {
				val.SetMapIndex(reflect.ValueOf(k), reflect.ValueOf(v[0]))
			} else {
				val.SetMapIndex(reflect.ValueOf(k), reflect.ValueOf(v))
			}
		}

		return nil
	}

	// !struct
	if typ.Kind() != reflect.Struct {
		if tag == "param" || tag == "query" || tag == "header" {
			// incompatible type, data is probably to be found in the body
			return nil
		}

		return errors.New("binding element must be a struct")
	}

	for i := 0; i < typ.NumField(); i++ {
		typeField := typ.Field(i)
		structField := val.Field(i)

		if typeField.Anonymous && structField.Kind() == reflect.Ptr {
			structField = structField.Elem()
		}

		if !structField.CanSet() {
			continue
		}

		structFieldKind := structField.Kind()
		inputFieldName := typeField.Tag.Get(tag)

		if typeField.Anonymous && structFieldKind == reflect.Struct && inputFieldName != "" {
			// if anonymous struct with query/param/form tags, report an error
			return errors.New("query/param/form tags are not allowed with anonymous struct field")
		}

		if inputFieldName == "" {
			// If the tag is empty, we inspect if the field is not a Unmarshaler struct and try to bind
			// data into it (it might contain fields with tags). Structs that implement Unmarshaler are
			// bound only when they have an explicit tag.
			if _, ok := structField.Addr().Interface().(Unmarshaler); !ok && structFieldKind == reflect.Struct {
				if err := bindData(structField.Addr().Interface(), data, tag); err != nil {
					return err
				}
			}
			// does not have explicit tag and is not an ordinary struct - so move to next field
			continue
		}

		inputValue, exists := data[inputFieldName]
		if !exists {
			// Go json.Unmarshal supports case insensitive binding. However the url params are bound
			// case sensitive which is inconsistent. To fix this we must check all of the map values
			// in a case-insensitive search.
			for k, v := range data {
				if strings.EqualFold(k, inputFieldName) {
					inputValue = v
					exists = true

					break
				}
			}
		}

		if !exists {
			continue
		}

		// try unmarshalling first, in case we're dealing with an alias to an array type
		if ok, err := unmarshalInputsToField(typeField.Type.Kind(), inputValue, structField); ok {
			if err != nil {
				return err
			}

			continue
		}

		if ok, err := unmarshalInputToField(typeField.Type.Kind(), inputValue[0], structField); ok {
			if err != nil {
				return err
			}

			continue
		}

		// we could be dealing with a pointer to a slice `*[]string` so dereference it
		if structFieldKind == reflect.Pointer {
			structFieldKind = structField.Elem().Kind()
			structField = structField.Elem()
		}

		if structFieldKind == reflect.Slice {
			sliceOf := structField.Type().Elem().Kind()
			numElems := len(inputValue)
			slice := reflect.MakeSlice(structField.Type(), numElems, numElems)

			for j := 0; j < numElems; j++ {
				if err := setWithProperType(sliceOf, inputValue[j], slice.Index(j)); err != nil {
					return err
				}
			}

			structField.Set(slice)

			continue
		}

		if err := setWithProperType(structFieldKind, inputValue[0], structField); err != nil {
			return err
		}
	}

	return nil
}

func setWithProperType(valueKind reflect.Kind, val string, structField reflect.Value) error {
	// But also call it here, in case we're dealing with an array of Unmarshalers
	if ok, err := unmarshalInputToField(valueKind, val, structField); ok {
		return err
	}

	switch valueKind {
	case reflect.Ptr:
		return setWithProperType(structField.Elem().Kind(), val, structField.Elem())
	case reflect.Int:
		return setIntField(val, 0, structField)
	case reflect.Int8:
		return setIntField(val, 8, structField)
	case reflect.Int16:
		return setIntField(val, 16, structField)
	case reflect.Int32:
		return setIntField(val, 32, structField)
	case reflect.Int64:
		return setIntField(val, 64, structField)
	case reflect.Uint:
		return setUintField(val, 0, structField)
	case reflect.Uint8:
		return setUintField(val, 8, structField)
	case reflect.Uint16:
		return setUintField(val, 16, structField)
	case reflect.Uint32:
		return setUintField(val, 32, structField)
	case reflect.Uint64:
		return setUintField(val, 64, structField)
	case reflect.Bool:
		return setBoolField(val, structField)
	case reflect.Float32:
		return setFloatField(val, 32, structField)
	case reflect.Float64:
		return setFloatField(val, 64, structField)
	case reflect.String:
		structField.SetString(val)
	default:
		return errors.New("unknown type")
	}

	return nil
}

func unmarshalInputsToField(valueKind reflect.Kind, values []string, field reflect.Value) (bool, error) {
	if valueKind == reflect.Ptr {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}

		field = field.Elem()
	}

	unmarshaler, ok := field.Addr().Interface().(multipleUnmarshaler)
	if !ok {
		return false, nil
	}

	return true, unmarshaler.UnmarshalParams(values)
}

func unmarshalInputToField(valueKind reflect.Kind, val string, field reflect.Value) (bool, error) {
	if valueKind == reflect.Ptr {
		if field.IsNil() {
			field.Set(reflect.New(field.Type().Elem()))
		}

		field = field.Elem()
	}

	switch unmarshaler := field.Addr().Interface().(type) {
	case Unmarshaler:
		return true, unmarshaler.UnmarshalParam(val)
	case encoding.TextUnmarshaler:
		return true, unmarshaler.UnmarshalText([]byte(val))
	}

	return false, nil
}

func setIntField(value string, bitSize int, field reflect.Value) error {
	if value == "" {
		value = "0"
	}

	intVal, err := strconv.ParseInt(value, 10, bitSize)
	if err == nil {
		field.SetInt(intVal)
	}

	return err
}

func setUintField(value string, bitSize int, field reflect.Value) error {
	if value == "" {
		value = "0"
	}

	uintVal, err := strconv.ParseUint(value, 10, bitSize)
	if err == nil {
		field.SetUint(uintVal)
	}

	return err
}

func setBoolField(value string, field reflect.Value) error {
	if value == "" {
		value = "false"
	}

	boolVal, err := strconv.ParseBool(value)
	if err == nil {
		field.SetBool(boolVal)
	}

	return err
}

func setFloatField(value string, bitSize int, field reflect.Value) error {
	if value == "" {
		value = "0.0"
	}

	floatVal, err := strconv.ParseFloat(value, bitSize)
	if err == nil {
		field.SetFloat(floatVal)
	}

	return err
}
