package tests

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/httpx"
	"github.com/stretchr/testify/require"
)

// The static mount is the one place where the unmigrated project answers with a
// status it has already written before it knows the answer. The handler records
// a 404 up front because listings are disabled, then opens the requested file;
// the repository ships no assets directory, so in this build the open always
// fails and that pre-recorded bare status is what reaches the client. It has no
// body and no media type, which is unlike every other 404 the application
// produces.
//
// The tests below pin that shape, and also pin the path that is never taken in
// this repository but is part of the handler's contract: when a file does exist
// the buffered writer lets the file server's own 200 replace the recorded 404.

// staticRouter mounts the real Static helper on a directory of the caller's
// choosing, so both branches of the handler can be exercised.
func staticRouter(t *testing.T, root string) *httpx.Router {
	t.Helper()
	server := httpx.NewServer()
	httpx.Static(server, "/assets", root)
	return server
}

// assetDir writes one file into a fresh directory and returns the directory.
func assetDir(t *testing.T, name, body string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
	return dir
}

func asset(t *testing.T, target string) response {
	t.Helper()
	return do_(t, newTestRouter(t), http.MethodGet, target, "", nil)
}

// --- the shipped build, whose assets directory does not exist ---

func TestStatic_AMissingFileIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, asset(t, "/assets/logo.png").status)
}

func TestStatic_AMissingFileCarriesNoBody(t *testing.T) {
	require.Empty(t, asset(t, "/assets/logo.png").body)
}

func TestStatic_AMissingFileDeclaresNoMediaType(t *testing.T) {
	require.Empty(t, asset(t, "/assets/logo.png").header.Get("Content-Type"))
}

func TestStatic_TheBareStatusDiffersFromTheRoutersOwnMiss(t *testing.T) {
	missing := asset(t, "/assets/logo.png")
	unrouted := do_(t, newTestRouter(t), http.MethodGet, "/nope", "", nil)

	require.Equal(t, unrouted.status, missing.status)
	require.NotEqual(t, unrouted.body, missing.body,
		"the unrouted miss carries gin's plain-text body; the static miss carries nothing")
}

func TestStatic_AMissingFileStillCarriesTheCrossOriginHeaders(t *testing.T) {
	requireCORS(t, asset(t, "/assets/logo.png").header)
}

func TestStatic_AMissingFileWritesNoSessionCookie(t *testing.T) {
	require.Empty(t, asset(t, "/assets/logo.png").header.Values("Set-Cookie"))
}

func TestStatic_AMissingFileOffersNoAllowHeader(t *testing.T) {
	require.Empty(t, asset(t, "/assets/logo.png").header.Get("Allow"))
}

func TestStatic_ANestedMissingPathIsAlsoBare(t *testing.T) {
	got := asset(t, "/assets/img/deep/logo.png")
	require.Equal(t, http.StatusNotFound, got.status)
	require.Empty(t, got.body)
}

func TestStatic_AMissingFileWithAQueryStringIsAlsoBare(t *testing.T) {
	got := asset(t, "/assets/logo.png?v=2")
	require.Equal(t, http.StatusNotFound, got.status)
	require.Empty(t, got.body)
}

func TestStatic_EveryMissingAssetGivesTheIdenticalAnswer(t *testing.T) {
	server := newTestRouter(t)
	first := do_(t, server, http.MethodGet, "/assets/a.css", "", nil)
	for _, target := range []string{"/assets/b.js", "/assets/c/d.png", "/assets/e"} {
		got := do_(t, server, http.MethodGet, target, "", nil)
		require.Equal(t, first.status, got.status, target)
		require.Equal(t, first.body, got.body, target)
		require.Equal(t, first.header.Get("Content-Type"), got.header.Get("Content-Type"), target)
	}
}

func TestStatic_HeadOnAMissingFileIsAlsoBare(t *testing.T) {
	got := do_(t, newTestRouter(t), http.MethodHead, "/assets/logo.png", "", nil)
	require.Equal(t, http.StatusNotFound, got.status)
	require.Empty(t, got.body)
}

func TestStatic_HeadAndGetAgreeOnAMissingFile(t *testing.T) {
	server := newTestRouter(t)
	get := do_(t, server, http.MethodGet, "/assets/logo.png", "", nil)
	head := do_(t, server, http.MethodHead, "/assets/logo.png", "", nil)
	require.Equal(t, get.status, head.status)
	require.Equal(t, get.header.Get("Content-Type"), head.header.Get("Content-Type"))
}

// --- the method set of the mount ---

func TestStatic_PostIsNotRegisteredOnTheMount(t *testing.T) {
	got := do_(t, newTestRouter(t), http.MethodPost, "/assets/logo.png", "", nil)
	require.Equal(t, http.StatusNotFound, got.status)
	require.Equal(t, "404 page not found", got.body,
		"an unregistered method reaches the router's own miss handler, not the static one")
}

func TestStatic_PutIsNotRegisteredOnTheMount(t *testing.T) {
	require.Equal(t, "404 page not found",
		do_(t, newTestRouter(t), http.MethodPut, "/assets/logo.png", "", nil).body)
}

func TestStatic_DeleteIsNotRegisteredOnTheMount(t *testing.T) {
	require.Equal(t, "404 page not found",
		do_(t, newTestRouter(t), http.MethodDelete, "/assets/logo.png", "", nil).body)
}

func TestStatic_PatchIsNotRegisteredOnTheMount(t *testing.T) {
	require.Equal(t, "404 page not found",
		do_(t, newTestRouter(t), http.MethodPatch, "/assets/logo.png", "", nil).body)
}

func TestStatic_AnUnregisteredMethodOffersNoAllowHeader(t *testing.T) {
	require.Empty(t, do_(t, newTestRouter(t), http.MethodPost, "/assets/logo.png", "", nil).header.Get("Allow"))
}

func TestStatic_AnUnregisteredMethodDeclaresPlainText(t *testing.T) {
	require.Equal(t, "text/plain",
		do_(t, newTestRouter(t), http.MethodPost, "/assets/logo.png", "", nil).header.Get("Content-Type"))
}

// --- the branch where the file exists ---

func TestStatic_AnExistingFileIsServed(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/note.txt", "", nil)
	require.Equal(t, http.StatusOK, got.status)
	require.Equal(t, "hello", got.body)
}

func TestStatic_AnExistingFileReplacesTheRecorded404(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	require.Equal(t, http.StatusOK,
		do_(t, staticRouter(t, dir), http.MethodGet, "/assets/note.txt", "", nil).status,
		"the buffered writer lets the file server's status win over the pre-recorded one")
}

func TestStatic_AnExistingFileGetsAMediaTypeFromItsSuffix(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/note.txt", "", nil)
	require.Contains(t, got.header.Get("Content-Type"), "text/plain")
}

func TestStatic_AnExistingFileCarriesItsLength(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/note.txt", "", nil)
	require.Equal(t, "5", got.header.Get("Content-Length"))
}

func TestStatic_AnExistingFileCarriesALastModified(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	require.NotEmpty(t, do_(t, staticRouter(t, dir), http.MethodGet, "/assets/note.txt", "", nil).
		header.Get("Last-Modified"))
}

func TestStatic_AnEmptyFileIsStillA200(t *testing.T) {
	dir := assetDir(t, "empty.txt", "")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/empty.txt", "", nil)
	require.Equal(t, http.StatusOK, got.status)
	require.Empty(t, got.body)
}

func TestStatic_ASiblingThatDoesNotExistIsStillBare(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/other.txt", "", nil)
	require.Equal(t, http.StatusNotFound, got.status)
	require.Empty(t, got.body)
}

func TestStatic_HeadOnAnExistingFileCarriesNoBody(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodHead, "/assets/note.txt", "", nil)
	require.Equal(t, http.StatusOK, got.status)
	require.Empty(t, got.body)
}

func TestStatic_HeadOnAnExistingFileStillDeclaresItsLength(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	require.Equal(t, "5", do_(t, staticRouter(t, dir), http.MethodHead, "/assets/note.txt", "", nil).
		header.Get("Content-Length"))
}

func TestStatic_AnExistingFileCarriesTheCrossOriginHeadersWhenMountedOnTheApp(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	server := httpx.NewServer()
	server.Use(middlewares.CORSMiddleware())
	httpx.Static(server, "/assets", dir)
	requireCORS(t, do_(t, server, http.MethodGet, "/assets/note.txt", "", nil).header)
}

// --- directory handling ---

func TestStatic_ADirectoryIsNotEnumerated(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/", "", nil)
	require.NotContains(t, got.body, "note.txt")
}

func TestStatic_TheWrapperReturnsNoEntriesForADirectory(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	file, err := httpx.Dir(dir, false).Open("/")
	require.NoError(t, err)
	defer file.Close()

	entries, err := file.Readdir(-1)
	require.NoError(t, err, "listing is disabled by neutralising Readdir, not by refusing the open")
	require.Empty(t, entries)
}

func TestStatic_TheWrapperStillOpensTheDirectory(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	file, err := httpx.Dir(dir, false).Open("/")
	require.NoError(t, err)
	require.NoError(t, file.Close())
}

func TestStatic_TheWrapperStillOpensAFile(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	file, err := httpx.Dir(dir, false).Open("/note.txt")
	require.NoError(t, err)
	defer file.Close()

	info, err := file.Stat()
	require.NoError(t, err)
	require.EqualValues(t, 5, info.Size())
}

func TestStatic_TheWrapperPropagatesAMissingFileError(t *testing.T) {
	_, err := httpx.Dir(t.TempDir(), false).Open("/absent.txt")
	require.Error(t, err)
}

func TestStatic_ListingEnabledReturnsThePlainFileSystem(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	file, err := httpx.Dir(dir, true).Open("/")
	require.NoError(t, err)
	defer file.Close()

	entries, err := file.Readdir(-1)
	require.NoError(t, err)
	require.Len(t, entries, 1, "with listing enabled the directory enumerates normally")
}

func TestStatic_TheWrapperIsTheDefaultForTheMount(t *testing.T) {
	_, wrapped := httpx.Dir(t.TempDir(), false).(*httpx.OnlyFilesFS)
	require.True(t, wrapped)
}

func TestStatic_EnablingListingSkipsTheWrapper(t *testing.T) {
	_, wrapped := httpx.Dir(t.TempDir(), true).(*httpx.OnlyFilesFS)
	require.False(t, wrapped)
}

// --- paths that try to leave the root ---

func TestStatic_AParentSegmentIsResolvedAgainstTheRoot(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/../note.txt", "", nil)
	require.Equal(t, http.StatusOK, got.status,
		"the segment is not refused: the file system cleans the name against its root, "+
			"so the lookup lands back on the same directory")
	require.Equal(t, "hello", got.body)
}

func TestStatic_AnEncodedParentSegmentBehavesLikeTheDecodedOne(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	plain := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/../note.txt", "", nil)
	encoded := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/%2e%2e/note.txt", "", nil)
	require.Equal(t, plain.status, encoded.status,
		"the raw path is discarded before routing, so the two spellings are one request")
	require.Equal(t, plain.body, encoded.body)
}

func TestStatic_RepeatedParentSegmentsStillCannotLeaveTheRoot(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	outside := filepath.Join(filepath.Dir(dir), "outside.txt")
	require.NoError(t, os.WriteFile(outside, []byte("secret"), 0o644))
	t.Cleanup(func() { _ = os.Remove(outside) })

	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/../../../../outside.txt", "", nil)
	require.Equal(t, http.StatusNotFound, got.status)
	require.NotContains(t, got.body, "secret")
}

func TestStatic_AnAbsoluteLookingPathIsTreatedAsRelative(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets//note.txt", "", nil)
	require.NotEqual(t, http.StatusNotFound, got.status,
		"a doubled slash is cleaned by the router before the handler sees it")
}

func TestStatic_ADotSegmentResolvesToTheSameFile(t *testing.T) {
	dir := assetDir(t, "note.txt", "hello")
	require.Equal(t, http.StatusOK,
		do_(t, staticRouter(t, dir), http.MethodGet, "/assets/./note.txt", "", nil).status)
}

func TestStatic_APercentEncodedNameIsDecodedBeforeLookup(t *testing.T) {
	dir := assetDir(t, "a b.txt", "hello")
	got := do_(t, staticRouter(t, dir), http.MethodGet, "/assets/a%20b.txt", "", nil)
	require.Equal(t, http.StatusOK, got.status)
	require.Equal(t, "hello", got.body)
}

func TestStatic_APlusIsALiteralInAPath(t *testing.T) {
	dir := assetDir(t, "a b.txt", "hello")
	require.Equal(t, http.StatusNotFound,
		do_(t, staticRouter(t, dir), http.MethodGet, "/assets/a+b.txt", "", nil).status,
		"a plus means a space only in a query string, so it does not name this file")
}
