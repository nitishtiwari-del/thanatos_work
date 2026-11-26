package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/httpx"
	"github.com/stretchr/testify/require"
)

// The renderer marshals in one shot rather than streaming through an encoder,
// so no newline is appended; it sets the media type only when the handler has
// not already chosen one; and a status that may not carry an entity gets the
// header alone.

func rendered(t *testing.T, status int, payload any) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	httpx.JSON(rec, status, payload)
	return rec
}

func TestJSONRender_ObjectHasNoTrailingNewline(t *testing.T) {
	require.Equal(t, `{"ok":"yes"}`, rendered(t, http.StatusOK, map[string]string{"ok": "yes"}).Body.String())
}

func TestJSONRender_ArrayHasNoTrailingNewline(t *testing.T) {
	require.Equal(t, `["a","b"]`, rendered(t, http.StatusOK, []string{"a", "b"}).Body.String())
}

func TestJSONRender_EmptyObjectHasNoTrailingNewline(t *testing.T) {
	require.Equal(t, `{}`, rendered(t, http.StatusOK, map[string]string{}).Body.String())
}

func TestJSONRender_EmptySliceRendersAsAnEmptyArray(t *testing.T) {
	require.Equal(t, `[]`, rendered(t, http.StatusOK, []string{}).Body.String())
}

func TestJSONRender_ANilSliceRendersAsNull(t *testing.T) {
	var nothing []string
	require.Equal(t, `null`, rendered(t, http.StatusOK, nothing).Body.String())
}

func TestJSONRender_AStringRendersQuoted(t *testing.T) {
	require.Equal(t, `"x"`, rendered(t, http.StatusOK, "x").Body.String())
}

func TestJSONRender_ANumberRendersBare(t *testing.T) {
	require.Equal(t, `5`, rendered(t, http.StatusOK, 5).Body.String())
}

func TestJSONRender_TheBodyNeverEndsWithANewline(t *testing.T) {
	body := rendered(t, http.StatusOK, map[string]string{"ok": "yes"}).Body.String()
	require.NotEqual(t, byte('\n'), body[len(body)-1])
}

func TestJSONRender_TheStatusIsTheOneGiven(t *testing.T) {
	require.Equal(t, http.StatusCreated, rendered(t, http.StatusCreated, map[string]string{}).Code)
}

func TestJSONRender_TheMediaTypeIsSetWhenUnset(t *testing.T) {
	require.Equal(t, "application/json; charset=utf-8",
		rendered(t, http.StatusOK, map[string]string{}).Header().Get("Content-Type"))
}

func TestJSONRender_AnAlreadyChosenMediaTypeIsLeftAlone(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/problem+json")
	httpx.JSON(rec, http.StatusOK, map[string]string{"ok": "yes"})
	require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
}

func TestJSONRender_AnAlreadyChosenMediaTypeStillGetsTheBody(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/problem+json")
	httpx.JSON(rec, http.StatusOK, map[string]string{"ok": "yes"})
	require.Equal(t, `{"ok":"yes"}`, rec.Body.String())
}

func TestJSONRender_HTMLCharactersAreEscapedTheWayMarshalDoes(t *testing.T) {
	require.Equal(t, `{"a":"\u003cb\u003e"}`, rendered(t, http.StatusOK, map[string]string{"a": "<b>"}).Body.String())
}

func TestJSONRender_AnAmpersandIsEscaped(t *testing.T) {
	require.Equal(t, `{"a":"x\u0026y"}`, rendered(t, http.StatusOK, map[string]string{"a": "x&y"}).Body.String())
}

func TestJSONRender_UnicodeIsNotEscaped(t *testing.T) {
	require.Equal(t, `{"a":"é"}`, rendered(t, http.StatusOK, map[string]string{"a": "é"}).Body.String())
}

// --- statuses that may not carry an entity ---

func TestJSONRender_NoContentCarriesNoBody(t *testing.T) {
	require.Empty(t, rendered(t, http.StatusNoContent, map[string]string{"ok": "yes"}).Body.String())
}

func TestJSONRender_NoContentKeepsItsStatus(t *testing.T) {
	require.Equal(t, http.StatusNoContent, rendered(t, http.StatusNoContent, map[string]string{"ok": "yes"}).Code)
}

func TestJSONRender_NotModifiedCarriesNoBody(t *testing.T) {
	require.Empty(t, rendered(t, http.StatusNotModified, map[string]string{"ok": "yes"}).Body.String())
}

func TestJSONRender_AnInformationalStatusCarriesNoBody(t *testing.T) {
	require.Empty(t, rendered(t, http.StatusContinue, map[string]string{"ok": "yes"}).Body.String())
}

func TestJSONRender_OKStillCarriesItsBody(t *testing.T) {
	require.NotEmpty(t, rendered(t, http.StatusOK, map[string]string{"ok": "yes"}).Body.String())
}

func TestJSONRender_AnErrorStatusStillCarriesItsBody(t *testing.T) {
	require.NotEmpty(t, rendered(t, http.StatusBadRequest, map[string]string{"ok": "no"}).Body.String())
}

// --- the same contract, observed through a real route ---

func TestJSONRender_TheListingDeclaresJSON(t *testing.T) {
	require.Equal(t, "application/json; charset=utf-8",
		req(t, http.MethodGet, "/api/user", nil).header.Get("Content-Type"))
}

func TestJSONRender_TheListingBodyHasNoTrailingNewline(t *testing.T) {
	body := req(t, http.MethodGet, "/api/user", nil).body
	require.NotEqual(t, byte('\n'), body[len(body)-1])
}

func TestJSONRender_TheListingBodyStartsWithTheCodeField(t *testing.T) {
	require.Equal(t, `{"code":200,`, req(t, http.MethodGet, "/api/user", nil).body[:12])
}

func TestJSONRender_TheListingReportsSuccess(t *testing.T) {
	require.Contains(t, req(t, http.MethodGet, "/api/user", nil).body, `"status":"success"`)
}

func TestJSONRender_TheListingCarriesItsOwnMessage(t *testing.T) {
	require.Contains(t, req(t, http.MethodGet, "/api/user", nil).body, `"message":"success get list user"`)
}

func TestJSONRender_AnErrorBodyHasNoTrailingNewline(t *testing.T) {
	body := req(t, http.MethodGet, "/api/user/me", nil).body
	require.NotEqual(t, byte('\n'), body[len(body)-1])
}

func TestJSONRender_ABadRequestBodyHasNoTrailingNewline(t *testing.T) {
	r := do_(t, newTestRouter(t), http.MethodPost, "/api/auth/login", `{`,
		map[string]string{"Content-Type": "application/json"})
	require.NotEqual(t, byte('\n'), r.body[len(r.body)-1])
}

func TestJSONRender_ABadRequestEchoesTheDecoderText(t *testing.T) {
	r := do_(t, newTestRouter(t), http.MethodPost, "/api/auth/login", `{`,
		map[string]string{"Content-Type": "application/json"})
	require.Equal(t, `{"status":false,"message":"failed get data from body","error":"unexpected EOF"}`, r.body)
}

func TestJSONRender_ABadRequestUsesItsOwnMessage(t *testing.T) {
	r := do_(t, newTestRouter(t), http.MethodPost, "/api/auth/login", `{`,
		map[string]string{"Content-Type": "application/json"})
	require.Contains(t, r.body, `"message":"failed get data from body"`)
}

func TestJSONRender_TheBodilessServerErrorDeclaresNoMediaType(t *testing.T) {
	require.Empty(t, req(t, http.MethodPost, "/api/auth/logout", nil).header.Get("Content-Type"))
}

func TestJSONRender_ThePreflightDeclaresNoMediaType(t *testing.T) {
	require.Empty(t, req(t, http.MethodOptions, "/api/user", nil).header.Get("Content-Type"))
}

func TestJSONRender_TheMissHandlerDoesNotDeclareJSON(t *testing.T) {
	require.NotEqual(t, "application/json; charset=utf-8",
		req(t, http.MethodGet, "/nope", nil).header.Get("Content-Type"))
}
