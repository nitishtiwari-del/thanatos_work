package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/binding"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each decoder's own error text is echoed into the 400 body unchanged, so the
// wording belongs to the decoder library rather than to this application. A
// port that substitutes its own message changes the response for every
// malformed request.

type decoderTarget struct {
	Email    string `form:"email" json:"email" xml:"email" yaml:"email" toml:"email" binding:"required"`
	Password string `form:"password" json:"password" xml:"password" yaml:"password" toml:"password" binding:"required,min=8"`
}

func bindErr(t *testing.T, contentType, body string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	var out decoderTarget
	err := binding.ShouldBind(req, &out)
	require.Error(t, err)
	return err.Error()
}

func bindOK(t *testing.T, contentType, body string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	var out decoderTarget
	require.NoError(t, binding.ShouldBind(req, &out))
}

// --- the JSON decoder ---

func TestDecoderText_JSONEmptyDocumentIsEOF(t *testing.T) {
	assert.Equal(t, "EOF", bindErr(t, "application/json", ""))
}

func TestDecoderText_JSONTruncatedObjectIsUnexpectedEOF(t *testing.T) {
	assert.Equal(t, "unexpected EOF", bindErr(t, "application/json", "{"))
}

func TestDecoderText_JSONTruncatedAfterAKeyIsUnexpectedEOF(t *testing.T) {
	assert.Equal(t, "unexpected EOF", bindErr(t, "application/json", `{"email":`))
}

func TestDecoderText_JSONNumberForAStringFieldNamesTheField(t *testing.T) {
	assert.Equal(t,
		"json: cannot unmarshal number into Go struct field decoderTarget.email of type string",
		bindErr(t, "application/json", `{"email":1}`))
}

func TestDecoderText_JSONBoolForAStringFieldNamesTheField(t *testing.T) {
	assert.Equal(t,
		"json: cannot unmarshal bool into Go struct field decoderTarget.email of type string",
		bindErr(t, "application/json", `{"email":true}`))
}

func TestDecoderText_JSONArrayIntoAStructNamesTheType(t *testing.T) {
	assert.Equal(t,
		"json: cannot unmarshal array into Go value of type tests.decoderTarget",
		bindErr(t, "application/json", `[]`))
}

func TestDecoderText_JSONStringIntoAStructNamesTheType(t *testing.T) {
	assert.Equal(t,
		"json: cannot unmarshal string into Go value of type tests.decoderTarget",
		bindErr(t, "application/json", `"x"`))
}

func TestDecoderText_JSONNumberIntoAStructNamesTheType(t *testing.T) {
	assert.Equal(t,
		"json: cannot unmarshal number into Go value of type tests.decoderTarget",
		bindErr(t, "application/json", `5`))
}

func TestDecoderText_JSONTrailingGarbageIsAccepted(t *testing.T) {
	bindOK(t, "application/json", `{"email":"a@b.co","password":"secret12"}x`)
}

func TestDecoderText_JSONNullLeavesTheFieldsEmptyAndFailsValidation(t *testing.T) {
	got := bindErr(t, "application/json", `null`)
	assert.Contains(t, got, "Key: 'decoderTarget.Email' Error:Field validation for 'Email' failed on the 'required' tag")
	assert.Contains(t, got, "Key: 'decoderTarget.Password' Error:Field validation for 'Password' failed on the 'required' tag")
}

// --- the XML decoder ---

func TestDecoderText_XMLEmptyDocumentIsEOF(t *testing.T) {
	assert.Equal(t, "EOF", bindErr(t, "application/xml", ""))
}

func TestDecoderText_XMLUnclosedElementNamesTheLine(t *testing.T) {
	assert.Equal(t, "XML syntax error on line 1: unexpected EOF", bindErr(t, "application/xml", "<x>"))
}

func TestDecoderText_XMLMismatchedElementNamesBothTags(t *testing.T) {
	assert.Equal(t, "XML syntax error on line 1: element <a> closed by </b>", bindErr(t, "application/xml", "<a></b>"))
}

func TestDecoderText_XMLPlainTextIsEOF(t *testing.T) {
	assert.Equal(t, "EOF", bindErr(t, "application/xml", "not xml"))
}

func TestDecoderText_TextXMLUsesTheSameDecoder(t *testing.T) {
	assert.Equal(t, "XML syntax error on line 1: unexpected EOF", bindErr(t, "text/xml", "<x>"))
}

// --- the YAML decoder, which draws a caret diagram ---

func TestDecoderText_YAMLReservedCharacterIsReported(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/x-yaml", "\t@"), "'@' is a reserved character")
}

func TestDecoderText_YAMLErrorCarriesALineAndColumn(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/x-yaml", "\t@"), "[1:1]")
}

func TestDecoderText_YAMLErrorDrawsTheOffendingLine(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/x-yaml", "\t@"), ">  1 | ")
}

func TestDecoderText_YAMLErrorDrawsACaret(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/x-yaml", "\t@"), "^")
}

func TestDecoderText_YAMLScalarWhereAMappingIsExpected(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/x-yaml", "5"), "int was used where mapping is expected")
}

func TestDecoderText_TheOtherYAMLMediaTypeUsesTheSameDecoder(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/yaml", "\t@"), "'@' is a reserved character")
}

// --- the TOML decoder ---

func TestDecoderText_TOMLKeyWithoutAValue(t *testing.T) {
	assert.Equal(t, "toml: expected = after a key, but the document ends there", bindErr(t, "application/toml", "key"))
}

func TestDecoderText_TOMLUnterminatedString(t *testing.T) {
	assert.Equal(t, `toml: basic string not terminated by "`, bindErr(t, "application/toml", `email = "a`))
}

func TestDecoderText_TOMLInvalidKeyStart(t *testing.T) {
	assert.Equal(t, "toml: invalid character at start of key: =", bindErr(t, "application/toml", "= 1"))
}

// --- the protobuf decoder rejects any ordinary struct ---

func TestDecoderText_ProtobufRejectsAnOrdinaryStruct(t *testing.T) {
	assert.Equal(t, "obj is not ProtoMessage", bindErr(t, "application/x-protobuf", "x"))
}

func TestDecoderText_ProtobufRejectsAnOrdinaryStructEvenWhenEmpty(t *testing.T) {
	assert.Equal(t, "obj is not ProtoMessage", bindErr(t, "application/x-protobuf", ""))
}

// --- the msgpack decoder reports a byte position ---

func TestDecoderText_MsgpackGarbageNamesThePosition(t *testing.T) {
	assert.Equal(t, "msgpack decode error [pos 1]: only encoded map or array can decode into struct",
		bindErr(t, "application/x-msgpack", "x"))
}

func TestDecoderText_MsgpackEmptyIsEOFAtPositionZero(t *testing.T) {
	assert.Equal(t, "msgpack decode error [pos 0]: EOF", bindErr(t, "application/x-msgpack", ""))
}

func TestDecoderText_TheOtherMsgpackMediaTypeUsesTheSameDecoder(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/msgpack", "\xc1"), "msgpack decode error")
}

// --- the BSON decoder ---

func TestDecoderText_BSONGarbageIsEOF(t *testing.T) {
	assert.Equal(t, "EOF", bindErr(t, "application/bson", "x"))
}

func TestDecoderText_BSONEmptyIsEOF(t *testing.T) {
	assert.Equal(t, "EOF", bindErr(t, "application/bson", ""))
}

// --- the multipart decoder ---

func TestDecoderText_MultipartWithoutABoundaryIsReported(t *testing.T) {
	assert.Equal(t, "no multipart boundary param in Content-Type", bindErr(t, "multipart/form-data", "x"))
}

func TestDecoderText_MultipartWithABoundaryButNoPartsIsReported(t *testing.T) {
	assert.Equal(t, "multipart: NextPart: EOF", bindErr(t, "multipart/form-data; boundary=zz", "x"))
}

// --- the form decoder, which reports query-parsing failures ---

func TestDecoderText_FormSemicolonSeparatorIsRejected(t *testing.T) {
	assert.Equal(t, "invalid semicolon separator in query",
		bindErr(t, "application/x-www-form-urlencoded", "email=a@b.co;password=secret12"))
}

func TestDecoderText_FormBadPercentEscapeIsRejected(t *testing.T) {
	assert.Equal(t, `invalid URL escape "%zz"`, bindErr(t, "application/x-www-form-urlencoded", "email=%zz"))
}

func TestDecoderText_FormEmptyBodyFailsValidationRatherThanParsing(t *testing.T) {
	got := bindErr(t, "application/x-www-form-urlencoded", "")
	assert.Contains(t, got, "failed on the 'required' tag")
	assert.NotContains(t, got, "EOF")
}

func TestDecoderText_FormWellFormedBodyReachesValidation(t *testing.T) {
	assert.Equal(t,
		"Key: 'decoderTarget.Password' Error:Field validation for 'Password' failed on the 'min' tag",
		bindErr(t, "application/x-www-form-urlencoded", "email=a@b.co&password=short"))
}

// --- the arms that fall back to the form decoder read the body as a query ---

func TestDecoderText_PlainTextFallsThroughToValidation(t *testing.T) {
	assert.Contains(t, bindErr(t, "text/plain", "x"), "failed on the 'required' tag")
}

func TestDecoderText_AnUnknownMediaTypeFallsThroughToValidation(t *testing.T) {
	assert.Contains(t, bindErr(t, "application/vnd.nothing", "x"), "failed on the 'required' tag")
}

func TestDecoderText_AnAbsentMediaTypeFallsThroughToValidation(t *testing.T) {
	assert.Contains(t, bindErr(t, "", "x"), "failed on the 'required' tag")
}

func TestDecoderText_TheFallbackArmsAgreeWithEachOther(t *testing.T) {
	plain := bindErr(t, "text/plain", "x")
	unknown := bindErr(t, "application/vnd.nothing", "x")
	absent := bindErr(t, "", "x")
	assert.Equal(t, plain, unknown)
	assert.Equal(t, plain, absent)
}

// --- a well-formed body of each shape binds without error ---

func TestDecoderText_AWellFormedJSONBodyBinds(t *testing.T) {
	bindOK(t, "application/json", `{"email":"a@b.co","password":"secret12"}`)
}

func TestDecoderText_AWellFormedFormBodyBinds(t *testing.T) {
	bindOK(t, "application/x-www-form-urlencoded", "email=a@b.co&password=secret12")
}
