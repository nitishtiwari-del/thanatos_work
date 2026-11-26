package binder

import (
	"errors"
	"fmt"
	"mime/multipart"
	"reflect"
	"strings"

	"github.com/gofiber/schema"
	"github.com/gofiber/utils/v2"
	"github.com/valyala/bytebufferpool"
)

// ErrUnmatchedBrackets is returned when a key uses the bracket notation but
// the brackets are not balanced, e.g. "filters[name".
var ErrUnmatchedBrackets = errors.New("unmatched brackets")

// parse decodes data into out using the decoder pool registered for aliasTag.
func parse(aliasTag string, out any, data map[string][]string) error {
	pool, ok := decoderPoolMap[aliasTag]
	if !ok {
		return fmt.Errorf("binder: no decoder pool for tag %q", aliasTag)
	}

	decoder, ok := pool.Get().(*schema.Decoder)
	if !ok {
		return errors.New("binder: failed to type-assert to *schema.Decoder")
	}
	defer pool.Put(decoder)

	decoder.SetAliasTag(aliasTag)

	if err := decoder.Decode(out, data); err != nil {
		return fmt.Errorf("binder: failed to decode: %w", err)
	}

	return nil
}

// formatBindData normalises a single key/value pair coming from a request and
// stores it in data so that it can be handed over to the schema decoder.
//
// supportBracketNotation turns "filters[name]" into "filters.name", which the
// decoder understands. enableSplitting splits comma separated values when the
// destination field is a slice.
func formatBindData(aliasTag string, out any, data map[string][]string, key string, value any, enableSplitting, supportBracketNotation bool) error { //nolint:revive // bool params mirror the two independent decoder features
	var err error
	if supportBracketNotation && strings.Contains(key, "[") {
		key, err = parseParamSquareBrackets(key)
		if err != nil {
			return err
		}
	}

	switch v := value.(type) {
	case string:
		assignBindData(aliasTag, out, data, key, v, enableSplitting)
	case []string:
		for _, val := range v {
			assignBindData(aliasTag, out, data, key, val, enableSplitting)
		}
	default:
		return fmt.Errorf("binder: unsupported value type: %T", value)
	}

	return nil
}

func parseParamSquareBrackets(k string) (string, error) {
	bb := bytebufferpool.Get()
	defer bytebufferpool.Put(bb)

	kbytes := []byte(k)
	openBracketsCount := 0

	for i, b := range kbytes {
		switch b {
		case '[':
			openBracketsCount++
			if i+1 < len(kbytes) && kbytes[i+1] != ']' {
				if err := bb.WriteByte('.'); err != nil {
					return "", fmt.Errorf("binder: failed to write: %w", err)
				}
			}
		case ']':
			openBracketsCount--
			if openBracketsCount < 0 {
				return "", ErrUnmatchedBrackets
			}
		default:
			if err := bb.WriteByte(b); err != nil {
				return "", fmt.Errorf("binder: failed to write: %w", err)
			}
		}
	}

	if openBracketsCount > 0 {
		return "", ErrUnmatchedBrackets
	}

	return bb.String(), nil
}

func assignBindData(aliasTag string, out any, data map[string][]string, key, value string, enableSplitting bool) { //nolint:revive // enableSplitting is a feature flag, not a mode switch
	if enableSplitting && strings.Contains(value, ",") && equalFieldType(out, reflect.Slice, key, aliasTag) {
		data[key] = append(data[key], strings.Split(value, ",")...)
		return
	}
	data[key] = append(data[key], value)
}

var (
	fileHeaderType      = reflect.TypeOf((*multipart.FileHeader)(nil))
	fileHeaderSliceType = reflect.TypeOf([]*multipart.FileHeader(nil))
)

// bindFiles assigns the uploaded files of a multipart form to the
// *multipart.FileHeader and []*multipart.FileHeader fields of out. Keys that
// have no matching field are ignored, which mirrors the behaviour of the form
// decoder for unknown keys.
func bindFiles(out any, files map[string][]*multipart.FileHeader) error {
	if len(files) == 0 {
		return nil
	}

	val := reflect.ValueOf(out)
	if val.Kind() != reflect.Pointer || val.IsNil() {
		return errors.New("binder: out must be a non-nil pointer")
	}
	val = val.Elem()
	if val.Kind() != reflect.Struct {
		return nil
	}

	typ := val.Type()
	for i := range typ.NumField() {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		if field.Type != fileHeaderType && field.Type != fileHeaderSliceType {
			continue
		}

		name := field.Tag.Get(formTag)
		if idx := strings.IndexByte(name, ','); idx > -1 {
			name = name[:idx]
		}
		if name == "" {
			name = field.Name
		}

		headers, ok := lookupFiles(files, name)
		if !ok || len(headers) == 0 {
			continue
		}

		if field.Type == fileHeaderType {
			val.Field(i).Set(reflect.ValueOf(headers[0]))
			continue
		}
		val.Field(i).Set(reflect.ValueOf(headers))
	}

	return nil
}

func lookupFiles(files map[string][]*multipart.FileHeader, name string) ([]*multipart.FileHeader, bool) {
	if headers, ok := files[name]; ok {
		return headers, true
	}
	for key, headers := range files {
		if utils.EqualFold(key, name) {
			return headers, true
		}
	}
	return nil, false
}

// equalFieldType reports whether out has a field addressed by key (either by
// its aliasTag tag or by its name) whose kind matches kind.
func equalFieldType(out any, kind reflect.Kind, key, aliasTag string) bool {
	// Get type of interface
	outTyp := reflect.TypeOf(out)
	if outTyp == nil {
		return false
	}
	if outTyp.Kind() == reflect.Pointer {
		outTyp = outTyp.Elem()
	}
	if outTyp.Kind() != reflect.Struct {
		return false
	}

	return checkEqualFieldType(outTyp, kind, utils.ToLower(key), aliasTag)
}

func checkEqualFieldType(outTyp reflect.Type, kind reflect.Kind, key, aliasTag string) bool {
	for i := range outTyp.NumField() {
		typeField := outTyp.Field(i)

		if typeField.Anonymous && typeField.Type.Kind() == reflect.Struct &&
			checkEqualFieldType(typeField.Type, kind, key, aliasTag) {
			return true
		}

		if !typeField.IsExported() {
			continue
		}

		if typeField.Type.Kind() != kind {
			continue
		}

		inputFieldName := typeField.Tag.Get(aliasTag)
		if inputFieldName == "" {
			inputFieldName = typeField.Name
		} else if idx := strings.IndexByte(inputFieldName, ','); idx > -1 {
			inputFieldName = inputFieldName[:idx]
		}

		if utils.ToLower(inputFieldName) == key {
			return true
		}
	}

	return false
}
