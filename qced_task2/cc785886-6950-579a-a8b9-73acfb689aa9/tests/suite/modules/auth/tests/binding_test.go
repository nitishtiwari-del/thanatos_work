package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/binding"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bindTarget struct {
	Email    string `form:"email" json:"email" binding:"required"`
	Password string `form:"password" json:"password" binding:"required,min=8"`
}

func TestBinding_TheMediaTypeSelectsTheDecoder(t *testing.T) {
	tests := []struct {
		method      string
		contentType string
		decoder     string
	}{
		{http.MethodGet, "application/json", "form"},
		{http.MethodPost, "application/json", "json"},
		{http.MethodPost, "application/xml", "xml"},
		{http.MethodPost, "text/xml", "xml"},
		{http.MethodPost, "application/x-protobuf", "protobuf"},
		{http.MethodPost, "application/x-msgpack", "msgpack"},
		{http.MethodPost, "application/msgpack", "msgpack"},
		{http.MethodPost, "application/x-yaml", "yaml"},
		{http.MethodPost, "application/yaml", "yaml"},
		{http.MethodPost, "application/toml", "toml"},
		{http.MethodPost, "multipart/form-data", "multipart/form-data"},
		{http.MethodPost, "application/bson", "bson"},
		{http.MethodPost, "application/x-www-form-urlencoded", "form"},
		{http.MethodPost, "text/plain", "form"},
		{http.MethodPost, "", "form"},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.contentType, func(t *testing.T) {
			assert.Equal(t, tc.decoder, binding.Default(tc.method, tc.contentType).Name())
		})
	}
}

func TestBinding_TheContentTypeIsReadWithoutItsParameters(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	assert.Equal(t, "application/json", binding.ContentType(req))
	assert.Equal(t, "json", binding.Default(req.Method, binding.ContentType(req)).Name())
}

func TestBinding_ShouldBindDecodesAJSONBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"a@b.co","password":"secret12"}`))
	req.Header.Set("Content-Type", "application/json")

	var out bindTarget
	require.NoError(t, binding.ShouldBind(req, &out))
	assert.Equal(t, "a@b.co", out.Email)
	assert.Equal(t, "secret12", out.Password)
}

func TestBinding_ShouldBindReportsTheDecoderErrorUnwrapped(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"an empty document", "", "EOF"},
		{"a truncated document", "{", "unexpected EOF"},
		{"a value of the wrong type", `{"email":1}`, "json: cannot unmarshal number into Go struct field bindTarget.email of type string"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")

			var out bindTarget
			err := binding.ShouldBind(req, &out)

			require.Error(t, err)
			assert.Equal(t, tc.want, err.Error())
		})
	}
}

func TestBinding_ValidationRunsInsideTheDecoder(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"email":"a@b.co","password":"short"}`))
	req.Header.Set("Content-Type", "application/json")

	var out bindTarget
	err := binding.ShouldBind(req, &out)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Field validation for 'Password' failed on the 'min' tag")
}

func TestBinding_ShouldBindDecodesAFormBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("email=a@b.co&password=secret12"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var out bindTarget
	require.NoError(t, binding.ShouldBind(req, &out))
	assert.Equal(t, "a@b.co", out.Email)
}

func TestBinding_ShouldBindQueryReadsTheQueryStringOnly(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/?email=q@b.co&password=secret12", strings.NewReader(`{"email":"body@b.co"}`))
	req.Header.Set("Content-Type", "application/json")

	var out bindTarget
	require.NoError(t, binding.ShouldBindQuery(req, &out))
	assert.Equal(t, "q@b.co", out.Email)
}

func TestBinding_ShouldBindWithUsesTheDecoderItIsGiven(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/?email=q@b.co&password=secret12", strings.NewReader("x"))
	req.Header.Set("Content-Type", "application/json")

	var out bindTarget
	require.NoError(t, binding.ShouldBindWith(req, &out, binding.Query))
	assert.Equal(t, "q@b.co", out.Email)
}

func TestBinding_ProtobufRejectsAnyOrdinaryStruct(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("x"))
	req.Header.Set("Content-Type", "application/x-protobuf")

	var out bindTarget
	err := binding.ShouldBind(req, &out)

	require.Error(t, err)
	assert.Equal(t, "obj is not ProtoMessage", err.Error())
}

// The pagination helper is the other piece that travelled with the request in
// the previous framework and now reads the request directly.

func TestPagination_BindPaginationAppliesItsDefaults(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/user", nil)

	got := pagination.BindPagination(req)

	assert.Equal(t, 1, got.Page)
	assert.Equal(t, 10, got.PerPage)
	assert.Equal(t, "asc", got.Order)
	assert.Empty(t, got.Search)
	assert.Empty(t, got.Sort)
}

func TestPagination_BindPaginationReadsTheQueryString(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/user?page=3&per_page=25&search=ana&sort=name&order=desc", nil)

	got := pagination.BindPagination(req)

	assert.Equal(t, 3, got.Page)
	assert.Equal(t, 25, got.PerPage)
	assert.Equal(t, "ana", got.Search)
	assert.Equal(t, "name", got.Sort)
	assert.Equal(t, "desc", got.Order)
}

func TestPagination_BindPaginationIgnoresValuesItCannotUse(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		page    int
		perPage int
		order   string
	}{
		{"a page that is not a number", "?page=abc", 1, 10, "asc"},
		{"a page below one", "?page=-1", 1, 10, "asc"},
		{"a size above the ceiling", "?per_page=1000", 1, 10, "asc"},
		{"a size below one", "?per_page=-5", 1, 10, "asc"},
		{"an order outside the allowed pair", "?order=sideways", 1, 10, "asc"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/user"+tc.query, nil)

			got := pagination.BindPagination(req)

			assert.Equal(t, tc.page, got.Page)
			assert.Equal(t, tc.perPage, got.PerPage)
			assert.Equal(t, tc.order, got.Order)
		})
	}
}

func TestPagination_CalculatePaginationDerivesThePageCount(t *testing.T) {
	request := pagination.PaginationRequest{Page: 2, PerPage: 10}

	got := pagination.CalculatePagination(request, 25)

	assert.Equal(t, 2, got.Page)
	assert.Equal(t, 10, got.PerPage)
	assert.Equal(t, int64(3), got.MaxPage)
	assert.Equal(t, int64(25), got.Total)
}

func TestPagination_OffsetAndLimitFallBackToTheDefaults(t *testing.T) {
	empty := pagination.PaginationRequest{}

	assert.Equal(t, 0, empty.GetOffset())
	assert.Equal(t, 10, empty.GetLimit())

	second := pagination.PaginationRequest{Page: 3, PerPage: 5}
	assert.Equal(t, 10, second.GetOffset())
	assert.Equal(t, 5, second.GetLimit())
}

func TestPagination_NewPaginatedResponseWrapsThePayload(t *testing.T) {
	got := pagination.NewPaginatedResponse(http.StatusOK, "ok", []string{"a"}, pagination.PaginationResponse{Page: 1})

	assert.Equal(t, http.StatusOK, got.Code)
	assert.Equal(t, "ok", got.Message)
	assert.Equal(t, []string{"a"}, got.Data)
	assert.Equal(t, 1, got.Pagination.Page)
}
