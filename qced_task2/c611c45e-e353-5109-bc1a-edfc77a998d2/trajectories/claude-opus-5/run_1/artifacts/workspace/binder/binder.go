// Package binder provides the binders used by Fiber to decode the parts of an
// HTTP request (and response) into Go values.
//
// In Fiber v2 every source had its own method on the context
// (BodyParser, QueryParser, ReqHeaderParser, ...). In v3 each source is an
// independent binder that is reachable through Ctx.Bind(), which makes the set
// of supported sources extensible from the outside.
package binder

import (
	"reflect"
	"sync"

	"github.com/gofiber/schema"
)

// The bindings in this package carry their configuration in their fields
// instead of being package level singletons, so that a request can configure a
// binding (for example to enable comma splitting) without affecting any other
// request:
//
//	err := (&binder.QueryBinding{EnableSplitting: true}).Bind(c.Request(), &out)

// ParserType requires two elements, a type and a converter, to register a
// custom type with the form decoder.
type ParserType struct {
	Customtype any
	Converter  func(string) reflect.Value
}

// ParserConfig holds the form decoder configuration used by SetParserDecoder.
type ParserConfig struct {
	SetAliasTag       string
	ParserType        []ParserType
	IgnoreUnknownKeys bool
	ZeroEmpty         bool
}

// Tags used to classify the decoder pools. They double as the struct tag that
// each binder looks for.
const (
	headerTag     = "header"
	respHeaderTag = "respHeader"
	cookieTag     = "cookie"
	queryTag      = "query"
	formTag       = "form"
	uriTag        = "uri"
)

var (
	// decoderPoolMap keeps one decoder pool per struct tag, which keeps the
	// hot path free of decoder allocations.
	decoderPoolMap = map[string]*sync.Pool{}
	// tags is the list of struct tags a decoder pool exists for.
	tags = []string{headerTag, respHeaderTag, cookieTag, queryTag, formTag, uriTag}
)

func init() {
	for _, tag := range tags {
		decoderPoolMap[tag] = &sync.Pool{New: func() any {
			return decoderBuilder(ParserConfig{
				IgnoreUnknownKeys: true,
				ZeroEmpty:         true,
			})
		}}
	}
}

// SetParserDecoder changes the options of the form decoder globally and
// rebuilds every decoder pool.
func SetParserDecoder(parserConfig ParserConfig) {
	for _, tag := range tags {
		decoderPoolMap[tag] = &sync.Pool{New: func() any {
			return decoderBuilder(parserConfig)
		}}
	}
}

func decoderBuilder(parserConfig ParserConfig) any {
	decoder := schema.NewDecoder()
	decoder.IgnoreUnknownKeys(parserConfig.IgnoreUnknownKeys)
	if parserConfig.SetAliasTag != "" {
		decoder.SetAliasTag(parserConfig.SetAliasTag)
	}
	for _, v := range parserConfig.ParserType {
		decoder.RegisterConverter(reflect.ValueOf(v.Customtype).Interface(), v.Converter)
	}
	decoder.ZeroEmpty(parserConfig.ZeroEmpty)
	return decoder
}
