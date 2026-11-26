package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/binding"
	"github.com/stretchr/testify/assert"
)

// The previous framework chose a decoder from the method and the media type
// alone, with no negotiation and no 415. These pin every arm of that choice as
// a separate observation, because an arm that is quietly missing is a 400 the
// caller never saw before.

func decoderFor(method, contentType string) string {
	return binding.Default(method, contentType).Name()
}

// --- GET takes the form decoder whatever the body claims to be ---

func TestBinderDispatch_GetWithJSONTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, "application/json"))
}

func TestBinderDispatch_GetWithXMLTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, "application/xml"))
}

func TestBinderDispatch_GetWithYAMLTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, "application/x-yaml"))
}

func TestBinderDispatch_GetWithTOMLTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, "application/toml"))
}

func TestBinderDispatch_GetWithProtobufTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, "application/x-protobuf"))
}

func TestBinderDispatch_GetWithMsgpackTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, "application/x-msgpack"))
}

func TestBinderDispatch_GetWithMultipartTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, "multipart/form-data"))
}

func TestBinderDispatch_GetWithNoContentTypeTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodGet, ""))
}

// Only GET is special-cased. HEAD carries no body yet still resolves by media
// type, so a HEAD that declares JSON gets the JSON decoder.
func TestBinderDispatch_HeadIsNotSpecialCasedTheWayGetIs(t *testing.T) {
	assert.Equal(t, "json", decoderFor(http.MethodHead, "application/json"))
}

func TestBinderDispatch_HeadWithNoContentTypeStillFallsBackToForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodHead, ""))
}

// --- the nine media-type arms on a body-carrying method ---

func TestBinderDispatch_PostJSONTakesJSON(t *testing.T) {
	assert.Equal(t, "json", decoderFor(http.MethodPost, "application/json"))
}

func TestBinderDispatch_PostApplicationXMLTakesXML(t *testing.T) {
	assert.Equal(t, "xml", decoderFor(http.MethodPost, "application/xml"))
}

func TestBinderDispatch_PostTextXMLTakesXML(t *testing.T) {
	assert.Equal(t, "xml", decoderFor(http.MethodPost, "text/xml"))
}

func TestBinderDispatch_PostProtobufTakesProtobuf(t *testing.T) {
	assert.Equal(t, "protobuf", decoderFor(http.MethodPost, "application/x-protobuf"))
}

func TestBinderDispatch_PostXMsgpackTakesMsgpack(t *testing.T) {
	assert.Equal(t, "msgpack", decoderFor(http.MethodPost, "application/x-msgpack"))
}

func TestBinderDispatch_PostMsgpackTakesMsgpack(t *testing.T) {
	assert.Equal(t, "msgpack", decoderFor(http.MethodPost, "application/msgpack"))
}

func TestBinderDispatch_PostXYAMLTakesYAML(t *testing.T) {
	assert.Equal(t, "yaml", decoderFor(http.MethodPost, "application/x-yaml"))
}

func TestBinderDispatch_PostYAMLTakesYAML(t *testing.T) {
	assert.Equal(t, "yaml", decoderFor(http.MethodPost, "application/yaml"))
}

func TestBinderDispatch_PostTOMLTakesTOML(t *testing.T) {
	assert.Equal(t, "toml", decoderFor(http.MethodPost, "application/toml"))
}

func TestBinderDispatch_PostMultipartTakesMultipart(t *testing.T) {
	assert.Equal(t, "multipart/form-data", decoderFor(http.MethodPost, "multipart/form-data"))
}

func TestBinderDispatch_PostBSONTakesBSON(t *testing.T) {
	assert.Equal(t, "bson", decoderFor(http.MethodPost, "application/bson"))
}

func TestBinderDispatch_PostFormURLEncodedTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPost, "application/x-www-form-urlencoded"))
}

// --- the default arm: anything unrecognised is form, never a 415 ---

func TestBinderDispatch_PostTextPlainFallsBackToForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPost, "text/plain"))
}

func TestBinderDispatch_PostAbsentContentTypeFallsBackToForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPost, ""))
}

func TestBinderDispatch_PostUnknownMediaTypeFallsBackToForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPost, "application/vnd.nothing"))
}

func TestBinderDispatch_PostTextHTMLFallsBackToForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPost, "text/html"))
}

func TestBinderDispatch_PostOctetStreamFallsBackToForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPost, "application/octet-stream"))
}

func TestBinderDispatch_PostJSONWithASuffixIsNotTheJSONArm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPost, "application/ld+json"))
}

// --- the same table on the other body-carrying methods ---

func TestBinderDispatch_PutJSONTakesJSON(t *testing.T) {
	assert.Equal(t, "json", decoderFor(http.MethodPut, "application/json"))
}

func TestBinderDispatch_PatchJSONTakesJSON(t *testing.T) {
	assert.Equal(t, "json", decoderFor(http.MethodPatch, "application/json"))
}

func TestBinderDispatch_DeleteJSONTakesJSON(t *testing.T) {
	assert.Equal(t, "json", decoderFor(http.MethodDelete, "application/json"))
}

func TestBinderDispatch_PutFormTakesForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPut, "application/x-www-form-urlencoded"))
}

func TestBinderDispatch_PutUnknownFallsBackToForm(t *testing.T) {
	assert.Equal(t, "form", decoderFor(http.MethodPut, "application/vnd.nothing"))
}

// --- the media type is read without its parameters ---

func TestBinderDispatch_ContentTypeDropsTheCharsetParameter(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	assert.Equal(t, "application/json", binding.ContentType(req))
}

func TestBinderDispatch_ContentTypeDropsABoundaryParameter(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=xyz")

	assert.Equal(t, "multipart/form-data", binding.ContentType(req))
}

func TestBinderDispatch_ContentTypeKeepsTheMediaTypeWhenThereIsNoParameter(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")

	assert.Equal(t, "application/json", binding.ContentType(req))
}

func TestBinderDispatch_ContentTypeIsEmptyWhenTheHeaderIsAbsent(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))

	assert.Equal(t, "", binding.ContentType(req))
}

func TestBinderDispatch_AParameterisedJSONTypeStillSelectsJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	assert.Equal(t, "json", decoderFor(req.Method, binding.ContentType(req)))
}

func TestBinderDispatch_AParameterisedXMLTypeStillSelectsXML(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
	req.Header.Set("Content-Type", "text/xml; charset=iso-8859-1")

	assert.Equal(t, "xml", decoderFor(req.Method, binding.ContentType(req)))
}

// --- the decoder names themselves are part of the contract ---

func TestBinderDispatch_TheJSONDecoderIsNamedJSON(t *testing.T) {
	assert.Equal(t, "json", binding.JSON.Name())
}

func TestBinderDispatch_TheXMLDecoderIsNamedXML(t *testing.T) {
	assert.Equal(t, "xml", binding.XML.Name())
}

func TestBinderDispatch_TheFormDecoderIsNamedForm(t *testing.T) {
	assert.Equal(t, "form", binding.Form.Name())
}

func TestBinderDispatch_TheQueryDecoderIsNamedQuery(t *testing.T) {
	assert.Equal(t, "query", binding.Query.Name())
}

func TestBinderDispatch_TheYAMLDecoderIsNamedYAML(t *testing.T) {
	assert.Equal(t, "yaml", binding.YAML.Name())
}

func TestBinderDispatch_TheTOMLDecoderIsNamedTOML(t *testing.T) {
	assert.Equal(t, "toml", binding.TOML.Name())
}

func TestBinderDispatch_TheProtobufDecoderIsNamedProtobuf(t *testing.T) {
	assert.Equal(t, "protobuf", binding.ProtoBuf.Name())
}

func TestBinderDispatch_TheMsgpackDecoderIsNamedMsgpack(t *testing.T) {
	assert.Equal(t, "msgpack", binding.MsgPack.Name())
}

func TestBinderDispatch_TheMultipartDecoderCarriesTheMediaTypeAsItsName(t *testing.T) {
	assert.Equal(t, "multipart/form-data", binding.FormMultipart.Name())
}

func TestBinderDispatch_TheURIDecoderIsNamedURI(t *testing.T) {
	assert.Equal(t, "uri", binding.Uri.Name())
}

func TestBinderDispatch_TheHeaderDecoderIsNamedHeader(t *testing.T) {
	assert.Equal(t, "header", binding.Header.Name())
}

func TestBinderDispatch_ThePlainDecoderIsNamedPlain(t *testing.T) {
	assert.Equal(t, "plain", binding.Plain.Name())
}
