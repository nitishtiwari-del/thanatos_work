package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/pagination"
	"github.com/stretchr/testify/require"
)

// Two behaviours here are defects the migration must carry rather than repair:
// a search term filters the rows but not the count, so an empty page is
// reported beside a non-zero total; and the page size is clamped and then
// overwritten by a second bind whose result is discarded, so a size above the
// ceiling is echoed back to the caller.

func listing(t *testing.T, query string) response {
	t.Helper()
	return do_(t, newTestRouter(t), http.MethodGet, "/api/user"+query, "", nil)
}

func bound(target string) pagination.PaginationRequest {
	return pagination.BindPagination(httptest.NewRequest(http.MethodGet, target, nil))
}

// --- the defaults ---

func TestPaging_DefaultPageIsOne(t *testing.T) {
	require.Equal(t, 1, bound("/api/user").Page)
}

func TestPaging_DefaultSizeIsTen(t *testing.T) {
	require.Equal(t, 10, bound("/api/user").PerPage)
}

func TestPaging_DefaultOrderIsAscending(t *testing.T) {
	require.Equal(t, "asc", bound("/api/user").Order)
}

func TestPaging_DefaultSearchIsEmpty(t *testing.T) {
	require.Empty(t, bound("/api/user").Search)
}

func TestPaging_DefaultSortIsEmpty(t *testing.T) {
	require.Empty(t, bound("/api/user").Sort)
}

// --- the query string is read field by field ---

func TestPaging_PageIsRead(t *testing.T) {
	require.Equal(t, 3, bound("/api/user?page=3").Page)
}

func TestPaging_SizeIsRead(t *testing.T) {
	require.Equal(t, 25, bound("/api/user?per_page=25").PerPage)
}

func TestPaging_SearchIsRead(t *testing.T) {
	require.Equal(t, "ana", bound("/api/user?search=ana").Search)
}

func TestPaging_SortIsRead(t *testing.T) {
	require.Equal(t, "name", bound("/api/user?sort=name").Sort)
}

func TestPaging_DescendingOrderIsRead(t *testing.T) {
	require.Equal(t, "desc", bound("/api/user?order=desc").Order)
}

// --- values the binder refuses fall back to the default ---

func TestPaging_ANonNumericPageFallsBack(t *testing.T) {
	require.Equal(t, 1, bound("/api/user?page=abc").Page)
}

func TestPaging_APageBelowOneFallsBack(t *testing.T) {
	require.Equal(t, 1, bound("/api/user?page=-1").Page)
}

func TestPaging_APageOfZeroFallsBack(t *testing.T) {
	require.Equal(t, 1, bound("/api/user?page=0").Page)
}

func TestPaging_AnEmptyPageValueFallsBack(t *testing.T) {
	require.Equal(t, 1, bound("/api/user?page=").Page)
}

func TestPaging_ASizeAboveTheCeilingFallsBack(t *testing.T) {
	require.Equal(t, 10, bound("/api/user?per_page=1000").PerPage)
}

func TestPaging_ASizeBelowOneFallsBack(t *testing.T) {
	require.Equal(t, 10, bound("/api/user?per_page=-5").PerPage)
}

func TestPaging_ANonNumericSizeFallsBack(t *testing.T) {
	require.Equal(t, 10, bound("/api/user?per_page=lots").PerPage)
}

func TestPaging_AnOrderOutsideTheAllowedPairFallsBack(t *testing.T) {
	require.Equal(t, "asc", bound("/api/user?order=sideways").Order)
}

func TestPaging_AnUppercaseOrderFallsBack(t *testing.T) {
	require.Equal(t, "asc", bound("/api/user?order=DESC").Order)
}

func TestPaging_ARepeatedPageTakesTheFirstValue(t *testing.T) {
	require.Equal(t, 1, bound("/api/user?page=1&page=2").Page)
}

func TestPaging_AnUnknownQueryKeyIsIgnored(t *testing.T) {
	got := bound("/api/user?nonsense=1")
	require.Equal(t, 1, got.Page)
	require.Equal(t, 10, got.PerPage)
}

// --- the derived offset and limit ---

func TestPaging_OffsetOfAnEmptyRequestIsZero(t *testing.T) {
	req := pagination.PaginationRequest{}
	require.Equal(t, 0, req.GetOffset())
}

func TestPaging_LimitOfAnEmptyRequestIsTheDefault(t *testing.T) {
	req := pagination.PaginationRequest{}
	require.Equal(t, 10, req.GetLimit())
}

func TestPaging_OffsetIsTheProductOfThePreviousPages(t *testing.T) {
	req := pagination.PaginationRequest{Page: 3, PerPage: 5}
	require.Equal(t, 10, req.GetOffset())
}

func TestPaging_LimitIsTheRequestedSize(t *testing.T) {
	req := pagination.PaginationRequest{Page: 3, PerPage: 5}
	require.Equal(t, 5, req.GetLimit())
}

func TestPaging_OffsetOfTheFirstPageIsZero(t *testing.T) {
	req := pagination.PaginationRequest{Page: 1, PerPage: 20}
	require.Equal(t, 0, req.GetOffset())
}

func TestPaging_PageCountRoundsUp(t *testing.T) {
	require.Equal(t, int64(3), pagination.CalculatePagination(pagination.PaginationRequest{Page: 2, PerPage: 10}, 25).MaxPage)
}

func TestPaging_PageCountOfAnExactMultiple(t *testing.T) {
	require.Equal(t, int64(2), pagination.CalculatePagination(pagination.PaginationRequest{Page: 1, PerPage: 10}, 20).MaxPage)
}

func TestPaging_TotalIsCarriedThrough(t *testing.T) {
	require.Equal(t, int64(25), pagination.CalculatePagination(pagination.PaginationRequest{Page: 2, PerPage: 10}, 25).Total)
}

// --- the defect: the search term filters the rows but not the count ---

func TestPaging_ASearchThatMatchesNothingReturnsAnEmptyPage(t *testing.T) {
	require.Contains(t, listing(t, "?search=zzz").body, `"data":[]`)
}

func TestPaging_ASearchThatMatchesNothingStillReportsTheFullTotal(t *testing.T) {
	require.Contains(t, listing(t, "?search=zzz").body, `"total":2`)
}

func TestPaging_ASearchThatMatchesNothingStillReportsAPage(t *testing.T) {
	require.Contains(t, listing(t, "?search=zzz").body, `"max_page":1`)
}

func TestPaging_TheEmptyPageIsStillASuccess(t *testing.T) {
	require.Equal(t, http.StatusOK, listing(t, "?search=zzz").status)
}

func TestPaging_TheEmptyPageKeepsTheSuccessMessage(t *testing.T) {
	require.Contains(t, listing(t, "?search=zzz").body, `"status":"success"`)
}

func TestPaging_ASearchThatMatchesReturnsTheRow(t *testing.T) {
	require.Contains(t, listing(t, "?search=admin").body, `"name":"admin"`)
}

// --- the defect: the clamped size is overwritten and echoed back ---

func TestPaging_ASizeAboveTheCeilingIsEchoedBackByTheEndpoint(t *testing.T) {
	require.Contains(t, listing(t, "?per_page=1000").body, `"per_page":1000`)
}

func TestPaging_TheEchoedSizeContradictsTheBinder(t *testing.T) {
	require.Equal(t, 10, bound("/api/user?per_page=1000").PerPage)
	require.Contains(t, listing(t, "?per_page=1000").body, `"per_page":1000`)
}

func TestPaging_ANegativeSizeIsEchoedBackToo(t *testing.T) {
	require.Contains(t, listing(t, "?per_page=-5").body, `"per_page":-5`)
}

func TestPaging_ARequestedPageIsEchoedBack(t *testing.T) {
	require.Contains(t, listing(t, "?page=1&per_page=1").body, `"page":1`)
}

func TestPaging_TheDefaultSizeIsEchoedWhenNoneIsAsked(t *testing.T) {
	require.Contains(t, listing(t, "").body, `"per_page":10`)
}

// --- the envelope ---

func TestPaging_TheResponseWrapsTheCode(t *testing.T) {
	require.Equal(t, http.StatusOK, pagination.NewPaginatedResponse(http.StatusOK, "ok", []string{"a"}, pagination.PaginationResponse{Page: 1}).Code)
}

func TestPaging_TheResponseWrapsTheMessage(t *testing.T) {
	require.Equal(t, "ok", pagination.NewPaginatedResponse(http.StatusOK, "ok", []string{"a"}, pagination.PaginationResponse{Page: 1}).Message)
}

func TestPaging_TheResponseWrapsThePayload(t *testing.T) {
	require.Equal(t, []string{"a"}, pagination.NewPaginatedResponse(http.StatusOK, "ok", []string{"a"}, pagination.PaginationResponse{Page: 1}).Data)
}

func TestPaging_TheResponseWrapsThePaginationBlock(t *testing.T) {
	require.Equal(t, 1, pagination.NewPaginatedResponse(http.StatusOK, "ok", []string{"a"}, pagination.PaginationResponse{Page: 1}).Pagination.Page)
}

func TestPaging_TheListingOrdersByIdentifierAscending(t *testing.T) {
	body := listing(t, "").body
	require.Less(t, strings.Index(body, seededUserID), strings.Index(body, seededAdminID))
}
