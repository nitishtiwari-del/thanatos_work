// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"chhoto-url/internal/config"
	"chhoto-url/internal/database"
	"chhoto-url/internal/hits"
	"chhoto-url/internal/httpx"
	"chhoto-url/internal/services"
	"chhoto-url/internal/session"
)

// testAPIKey is the API key of the tests, as long and as secure as the one the
// original's test suite uses.
const testAPIKey = "Z8FNjh2J2v3yfb0xPDIVA58Pj4D0e2jSERVdoqM5pJCbU2w5tmg3PNioD6GUhaQwHHaDLBNZj0EQE8MS4TLKcUyusa05"

// harness is the whole application running on its own port, with its own
// temporary directory and database, the way the original's tests build it.
type harness struct {
	t      *testing.T
	base   string
	client *http.Client
	dir    string
}

// startServer builds and starts a server for the given configuration. The
// frontend is disabled, as it is in the original's tests.
func startServer(t *testing.T, conf *config.Config) *harness {
	t.Helper()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.sqlite")
	conf.DBLocation = dbPath

	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("could not open the database: %v", err)
	}
	db.Init(conf.UseWALMode, conf.EnsureAcid)

	cleaner := hits.NewCleaner(db, conf.UseWALMode)
	queue := hits.New(db)

	store, err := session.New()
	if err != nil {
		t.Fatalf("could not create the session store: %v", err)
	}

	svc := services.New(conf, db, queue, store)
	server := httpx.New(pipeline(conf, store, svc.Routes()))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("could not bind a port: %v", err)
	}
	server.ListenOn(ln)
	go func() { _ = server.Serve() }()

	t.Cleanup(func() {
		_ = server.Close()
		queue.Close()
		cleaner.Close()
		_ = db.Close()
	})

	h := &harness{t: t, base: "http://" + ln.Addr().String(), client: &http.Client{}, dir: dir}
	// The client reports redirects to the caller instead of following them.
	h.client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	return h
}

// defaultConfig mirrors default_config of the original's test suite.
func defaultConfig() *config.Config {
	siteURL := "https://mydomain.com"
	password := "testpass"
	return &config.Config{
		ListenAddress:       "0.0.0.0",
		Port:                4567,
		DBLocation:          "",
		DisableFrontend:     true,
		SiteURL:             &siteURL,
		PublicMode:          false,
		UseTempRedirect:     false,
		AllowedProtocols:    []string{"http", "https", "ftp", "magnet"},
		Password:            &password,
		HashAlgorithm:       config.PlainHash,
		APIKey:              strPtr(testAPIKey),
		SlugStyle:           config.PairSlug,
		SlugLength:          8,
		TryLongerSlug:       false,
		AllowCapitalLetters: false,
		CustomLanding:       nil,
		UseWALMode:          true,
		EnsureAcid:          false,
		FrontendPageSize:    10,
	}
}

// strPtr returns a pointer to the value, for the optional configuration
// fields.
func strPtr(s string) *string { return &s }

// do performs one request against the harness; when key is not empty it is
// sent as the API key. The reply body is read whole and returned.
func (h *harness) do(method, target, body, key string) (*http.Response, string) {
	h.t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, h.base+target, reader)
	if err != nil {
		h.t.Fatalf("could not build the request: %v", err)
	}
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}
	resp, err := h.client.Do(req)
	if err != nil {
		h.t.Fatalf("could not perform the request: %v", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatalf("could not read the reply: %v", err)
	}
	return resp, string(data)
}

// urlData is a link reply, as the original's tests read it: the insertion and
// expansion routes answer one object, the listing answers an array of them.
type urlData struct {
	Shortlink  string `json:"shortlink"`
	Shorturl   string `json:"shorturl"`
	Longlink   string `json:"longlink"`
	Longurl    string `json:"longurl"`
	Hits       int64  `json:"hits"`
	ExpiryTime int64  `json:"expiry_time"`
	Notes      string `json:"notes"`
	Reason     string `json:"reason"`
}

// name returns the short link of the reply, whichever field holds it.
func (d urlData) name() string {
	if d.Shorturl != "" {
		return d.Shorturl
	}
	return d.Shortlink
}

// long returns the long link of the reply, whichever field holds it.
func (d urlData) long() string {
	if d.Longurl != "" {
		return d.Longurl
	}
	return d.Longlink
}

func parseURLData(t *testing.T, body string) urlData {
	t.Helper()
	var data urlData
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		t.Fatalf("could not parse %q as a link reply: %v", body, err)
	}
	return data
}

// addLink adds a link the way add_link does in the original's tests.
func (h *harness) addLink(shortlink string, expiryDelay int64, notes string) (int, urlData) {
	h.t.Helper()
	payload := fmt.Sprintf(`{"shortlink":%q,"longlink":%q,"expiry_delay":%d,"notes":%q}`,
		shortlink, "https://example-"+shortlink+".com", expiryDelay, notes)
	resp, body := h.do("POST", "/api/new", payload, testAPIKey)
	return resp.StatusCode, parseURLData(h.t, body)
}

// addLinkWithKey adds a link with an arbitrary key.
func (h *harness) addLinkWithKey(key, shortlink string, expiryDelay int64, notes string) (int, urlData) {
	h.t.Helper()
	payload := fmt.Sprintf(`{"shortlink":%q,"longlink":%q,"expiry_delay":%d,"notes":%q}`,
		shortlink, "https://example-"+shortlink+".com", expiryDelay, notes)
	resp, body := h.do("POST", "/api/new", payload, key)
	return resp.StatusCode, parseURLData(h.t, body)
}

// expand asks for the data of a link the way expand does.
func (h *harness) expand(shortlink string) (int, urlData) {
	h.t.Helper()
	resp, body := h.do("POST", "/api/expand", shortlink, testAPIKey)
	return resp.StatusCode, parseURLData(h.t, body)
}

// getall reads the links, with the query the caller asks for.
func (h *harness) getall(query string) []urlData {
	h.t.Helper()
	target := "/api/all"
	if query != "" {
		target += "?" + query
	}
	resp, body := h.do("GET", target, "", testAPIKey)
	if resp.StatusCode/100 != 2 {
		h.t.Fatalf("getall %q answered %d: %s", query, resp.StatusCode, body)
	}
	var out []urlData
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		h.t.Fatalf("could not parse the getall %q reply %q: %v", query, body, err)
	}
	return out
}

// editLink edits a link the way edit_link does in the original's tests.
func (h *harness) editLink(shortlink string, resetHits bool, expiryTime *int64, notes *string) int {
	h.t.Helper()
	payload := fmt.Sprintf(`{"shortlink":%q,"longlink":%q,"reset_hits":%t`,
		shortlink, "https://edited-"+shortlink+".com", resetHits)
	if expiryTime != nil {
		payload += fmt.Sprintf(`,"expiry_time":%d`, *expiryTime)
	}
	if notes != nil {
		payload += fmt.Sprintf(`,"notes":%q`, *notes)
	}
	payload += "}"
	resp, _ := h.do("PUT", "/api/edit", payload, testAPIKey)
	return resp.StatusCode
}

// editLinkWithKey edits a link with an arbitrary key.
func (h *harness) editLinkWithKey(key, shortlink string) int {
	h.t.Helper()
	payload := fmt.Sprintf(`{"shortlink":%q,"longlink":%q,"reset_hits":false}`,
		shortlink, "https://example.com")
	resp, _ := h.do("PUT", "/api/edit", payload, key)
	return resp.StatusCode
}

// redirectOf resolves a short link and reports the status and the location.
func (h *harness) redirectOf(path string) (int, string) {
	h.t.Helper()
	resp, _ := h.do("GET", path, "", "")
	return resp.StatusCode, resp.Header.Get("location")
}

func TestBasicSiteConfig(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	_, body := h.do("GET", "/api/siteurl", "", "")
	if body != "https://mydomain.com" {
		t.Errorf("siteurl answered %q", body)
	}

	_, body = h.do("GET", "/api/whoami", "", "")
	if body != "nobody" {
		t.Errorf("whoami without a key answered %q", body)
	}

	_, body = h.do("GET", "/api/whoami", "", testAPIKey)
	if body != "admin" {
		t.Errorf("whoami with a key answered %q", body)
	}

	_, body = h.do("GET", "/api/version", "", "")
	if !regexp.MustCompile(`^Chhoto URL v7\.5\.0$`).MatchString(body) {
		t.Errorf("version answered %q", body)
	}

	resp, body := h.do("GET", "/api/getconfig", "", testAPIKey)
	if resp.StatusCode/100 != 2 {
		t.Errorf("getconfig answered %d", resp.StatusCode)
	}
	var confReply struct {
		Version    string `json:"version"`
		SlugLength int    `json:"slug_length"`
	}
	if err := json.Unmarshal([]byte(body), &confReply); err != nil {
		t.Fatalf("could not parse the getconfig reply %q: %v", body, err)
	}
	if !strings.HasPrefix(confReply.Version, "7.5.0") {
		t.Errorf("getconfig version answered %q", confReply.Version)
	}
	if confReply.SlugLength != 8 {
		t.Errorf("getconfig slug_length answered %d", confReply.SlugLength)
	}
}

func TestAuthVerification(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	resp, body := h.do("GET", "/api/all", "", "")
	if resp.StatusCode != 401 {
		t.Errorf("/api/all without auth answered %d", resp.StatusCode)
	}
	if body != "Unauthorized" {
		t.Errorf("/api/all without auth answered %q", body)
	}

	if status := h.editLinkWithKey("a", "test2"); status != 401 {
		t.Errorf("an edit with a wrong key answered %d", status)
	}

	status, reply := h.addLinkWithKey("a", "test1", 0, "")
	if status != 401 {
		t.Errorf("an insertion with a wrong key answered %d", status)
	}
	if reply.Reason != "API validation failed." {
		t.Errorf("an insertion with a wrong key answered %q", reply.Reason)
	}

	resp, _ = h.do("DELETE", "/api/del/link", "", "")
	if resp.StatusCode != 401 {
		t.Errorf("a deletion without auth answered %d", resp.StatusCode)
	}

	resp, _ = h.do("GET", "/api/getconfig", "", "")
	if resp.StatusCode != 401 {
		t.Errorf("getconfig without auth answered %d", resp.StatusCode)
	}
}

func TestAddingLinkWithShortlink(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	for _, shortlink := range []string{"test1", "test2", "test3"} {
		status, reply := h.addLink(shortlink, 10, "")
		if status/100 != 2 {
			t.Errorf("adding %s answered %d (%+v)", shortlink, status, reply)
		}
		if reply.name() != "https://mydomain.com/"+shortlink {
			t.Errorf("adding %s answered %q", shortlink, reply.name())
		}
	}

	status, reply := h.addLink("test1", 10, "")
	if status/100 == 2 {
		t.Errorf("adding a duplicate answered %d", status)
	}
	if reply.Reason != "Short URL is already in use!" {
		t.Errorf("adding a duplicate answered %q", reply.Reason)
	}
}

func TestAddingLinkWithShortlinkCapitalLetters(t *testing.T) {
	conf := defaultConfig()
	conf.AllowCapitalLetters = true
	h := startServer(t, conf)

	for _, shortlink := range []string{"Test1", "Test2", "Test3"} {
		status, reply := h.addLink(shortlink, 10, "")
		if status/100 != 2 {
			t.Errorf("adding %s answered %d", shortlink, status)
		}
		if reply.name() != "https://mydomain.com/"+shortlink {
			t.Errorf("adding %s answered %q", shortlink, reply.name())
		}
	}

	status, reply := h.addLink("Test1", 10, "")
	if status/100 == 2 {
		t.Errorf("adding a duplicate answered %d", status)
	}
	if reply.Reason != "Short URL is already in use!" {
		t.Errorf("adding a duplicate answered %q", reply.Reason)
	}
}

func TestAddingLinkWithGeneratedShortlinkWithPairSlug(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	status, reply := h.addLink("", 10, "")
	if status/100 != 2 {
		t.Errorf("generating a pair slug answered %d", status)
	}
	if !regexp.MustCompile(`^https://mydomain.com/[a-z]+-[a-z]+$`).MatchString(reply.name()) {
		t.Errorf("generating a pair slug answered %q", reply.name())
	}
}

func TestAddingLinkWithGeneratedShortlinkWithUidSlug(t *testing.T) {
	conf := defaultConfig()
	conf.SlugStyle = config.UIDSlug
	conf.SlugLength = 12
	h := startServer(t, conf)

	status, reply := h.addLink("", 10, "")
	if status/100 != 2 {
		t.Errorf("generating a uid slug answered %d", status)
	}
	if !regexp.MustCompile(`^https://mydomain.com/[a-z0-9]{12}$`).MatchString(reply.name()) {
		t.Errorf("generating a uid slug answered %q", reply.name())
	}
}

func TestAddingLinkWithGeneratedShortlinkWithUidSlugCapitalLetters(t *testing.T) {
	conf := defaultConfig()
	conf.SlugStyle = config.UIDSlug
	conf.SlugLength = 12
	conf.AllowCapitalLetters = true
	h := startServer(t, conf)

	status, reply := h.addLink("", 10, "")
	if status/100 != 2 {
		t.Errorf("generating a uid slug answered %d", status)
	}
	if !regexp.MustCompile(`^https://mydomain.com/[A-Za-z0-9]{12}$`).MatchString(reply.name()) {
		t.Errorf("generating a uid slug answered %q", reply.name())
	}
}

func TestEmptyInsertion(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	resp, body := h.do("POST", "/api/new", "[]", testAPIKey)
	if resp.StatusCode/100 != 4 {
		t.Errorf("an empty array answered %d", resp.StatusCode)
	}
	if data := parseURLData(t, body); data.Reason != "An empty array of links was provided!" {
		t.Errorf("an empty array answered %q", data.Reason)
	}
}

func TestBadInserts(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	cases := [][3]string{
		{"bad_&1", "https://example.com", "note"},
		{"*bad_)", "https://example.com", "note"},
		{"Bad3", "https://example.com", "note"},
		{"good1", "file:///example.com", "note"},
		{"good1", "ftps://example.com", "note"},
		{"good1", "https://example.com", "note\x00"},
		{"good1", "https://example.com", "note\t"},
	}
	for _, c := range cases {
		payload := fmt.Sprintf(`{"shortlink":%q,"longlink":%q,"notes":%q}`, c[0], c[1], c[2])
		resp, _ := h.do("POST", "/api/new", payload, testAPIKey)
		if resp.StatusCode/100 != 4 {
			t.Errorf("inserting %q, %q, %q answered %d", c[0], c[1], c[2], resp.StatusCode)
		}
	}
}

func TestBadEdits(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test1", 0, "note"); status/100 != 2 {
		t.Fatalf("adding test1 answered %d", status)
	}

	edits := []struct {
		shortlink string
		notes     string
	}{
		{"bad_&1", "note"},
		{"*bad_)", "note"},
		{"Bad3", "note"},
		{"good1", "note"},
		{"good1", "note"},
		{"good1", "note\x00"},
		{"good1", "note\t"},
	}
	for _, e := range edits {
		notes := e.notes
		if status := h.editLink(e.shortlink, false, nil, &notes); status/100 != 4 {
			t.Errorf("editing %q with notes %q answered %d", e.shortlink, e.notes, status)
		}
	}

	resp, _ := h.do("PUT", "/api/edit", `[{"shortlink":"test1","longlink":"ftps://example.com/test1"}`, testAPIKey)
	if resp.StatusCode/100 != 4 {
		t.Errorf("editing with a malformed payload answered %d", resp.StatusCode)
	}
}

func TestBatchInsertion(t *testing.T) {
	conf := defaultConfig()
	conf.SlugStyle = config.UIDSlug
	conf.SlugLength = 12
	h := startServer(t, conf)

	payload := `[
        {"shortlink":"test1","longlink":"https://example.com/test1"},
        {"shortlink":"test2","longlink":"https://example.com/test2"},
        {"longlink":"https://example.com/test2", "expiry_delay": 10},
        {"shortlink":"test1","longlink":"https://example.com/test3"}]`
	resp, body := h.do("POST", "/api/new", payload, testAPIKey)
	if resp.StatusCode/100 != 2 {
		t.Fatalf("a batch insertion answered %d: %s", resp.StatusCode, body)
	}
	var replies []urlData
	if err := json.Unmarshal([]byte(body), &replies); err != nil {
		t.Fatalf("could not parse the batch reply %q: %v", body, err)
	}
	if len(replies) != 4 {
		t.Fatalf("the batch reply held %d entries: %s", len(replies), body)
	}
	if replies[0].name() != "https://mydomain.com/test1" {
		t.Errorf("the first batch entry answered %q", replies[0].name())
	}
	if replies[1].name() != "https://mydomain.com/test2" {
		t.Errorf("the second batch entry answered %q", replies[1].name())
	}
	if replies[2].ExpiryTime <= 0 {
		t.Errorf("the third batch entry answered %+v", replies[2])
	}
	if replies[3].Reason != "Short URL is already in use!" {
		t.Errorf("the fourth batch entry answered %q", replies[3].Reason)
	}
}

func TestAddingLinkWithRetryOnCollision(t *testing.T) {
	conf := defaultConfig()
	conf.SlugStyle = config.UIDSlug
	conf.SlugLength = 1
	conf.TryLongerSlug = true
	h := startServer(t, conf)

	for _, c := range "abcdefghijklmnopqrstuvwxyz0123456789" {
		if status, _ := h.addLink(string(c), 10, ""); status/100 != 2 {
			t.Fatalf("adding %c answered %d", c, status)
		}
	}

	status, reply := h.addLink("", 10, "")
	if status/100 != 2 {
		t.Errorf("generating a longer slug answered %d", status)
	}
	if len(reply.name()) != len("https://mydomain.com/")+5 {
		t.Errorf("generating a longer slug answered %q", reply.name())
	}

	if status, _ := h.addLink("a", 10, ""); status/100 != 4 {
		t.Errorf("adding a colliding shortlink answered %d", status)
	}
}

func TestAddingLinksWithCustomProtocol(t *testing.T) {
	conf := defaultConfig()
	conf.AllowedProtocols = append(conf.AllowedProtocols, "ftps")
	h := startServer(t, conf)

	// The original sends this payload exactly like this, with doubled braces,
	// so the insertion fails on the malformed payload.
	payload := `{{"shortlink":"test","longlink":"ftps://example.com","notes":"note"}}`
	resp, _ := h.do("POST", "/api/new", payload, testAPIKey)
	if resp.StatusCode/100 != 4 {
		t.Errorf("inserting an ftps link answered %d", resp.StatusCode)
	}
}

func TestLinkResolution(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test1", 10, ""); status/100 != 2 {
		t.Fatalf("adding test1 answered %d", status)
	}

	status, location := h.redirectOf("/test1")
	if status/100 != 3 {
		t.Errorf("resolving test1 answered %d", status)
	}
	if location != "https://example-test1.com" {
		t.Errorf("resolving test1 redirected to %q", location)
	}
}

func TestLinkDeletion(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test2", 10, ""); status/100 != 2 {
		t.Fatalf("adding test2 answered %d", status)
	}
	resp, _ := h.do("DELETE", "/api/del/test2", "", testAPIKey)
	if resp.StatusCode/100 != 2 {
		t.Errorf("deleting test2 answered %d", resp.StatusCode)
	}
}

func TestDataFetchingAll(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test1", 10, ""); status/100 != 2 {
		t.Fatalf("adding test1 answered %d", status)
	}
	if status, _ := h.addLink("test3", 10, ""); status/100 != 2 {
		t.Fatalf("adding test3 answered %d", status)
	}
	h.redirectOf("/test1")
	time.Sleep(800 * time.Millisecond)

	reply := h.getall("")
	if len(reply) != 2 {
		t.Fatalf("getall answered %d links: %+v", len(reply), reply)
	}
	if reply[0].Shortlink != "test1" || reply[1].Shortlink != "test3" {
		t.Errorf("getall answered %+v", reply)
	}
	if reply[0].long() != "https://example-test1.com" {
		t.Errorf("getall answered longlink %q", reply[0].long())
	}
	if reply[1].long() != "https://example-test3.com" {
		t.Errorf("getall answered longlink %q", reply[1].long())
	}
	if reply[0].Hits != 1 {
		t.Errorf("getall answered %d hits for test1", reply[0].Hits)
	}
	if reply[1].Hits != 0 {
		t.Errorf("getall answered %d hits for test3", reply[1].Hits)
	}
	if reply[0].ExpiryTime == 0 || reply[1].ExpiryTime == 0 {
		t.Errorf("getall answered expiry times %+v", reply)
	}

	reply = h.getall("page_size=1")
	if len(reply) != 1 || reply[0].Shortlink != "test3" {
		t.Errorf("getall page_size=1 answered %+v", reply)
	}

	reply = h.getall("page_no=2&page_size=1")
	if len(reply) != 1 || reply[0].Shortlink != "test1" {
		t.Errorf("getall page_no=2 answered %+v", reply)
	}

	reply = h.getall("page_after=test3&page_size=1")
	if len(reply) != 1 || reply[0].Shortlink != "test1" {
		t.Errorf("getall page_after=test3 answered %+v", reply)
	}
}

func TestExpandLink(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test4", 10, "test-note"); status/100 != 2 {
		t.Fatalf("adding test4 answered %d", status)
	}

	status, reply := h.expand("test4")
	if status/100 != 2 {
		t.Fatalf("expanding test4 answered %d", status)
	}
	if reply.long() != "https://example-test4.com" {
		t.Errorf("expanding test4 answered %q", reply.long())
	}
	if reply.Notes != "test-note" {
		t.Errorf("expanding test4 answered notes %q", reply.Notes)
	}
}

func TestLinkExpiry(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test1", 1, ""); status/100 != 2 {
		t.Fatalf("adding test1 answered %d", status)
	}
	time.Sleep(1 * time.Second)

	if status, _ := h.redirectOf("/test1"); status/100 != 4 {
		t.Errorf("an expired link answered %d", status)
	}

	if status, _ := h.expand("test1"); status/100 != 4 {
		t.Errorf("expanding an expired link answered %d", status)
	}
	if status, _ := h.addLink("test1", 10, ""); status/100 != 2 {
		t.Errorf("re-adding an expired link answered %d", status)
	}
}

func TestNotesAndFiltering(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test1", 0, "note1"); status/100 != 2 {
		t.Fatalf("adding test1 answered %d", status)
	}
	if status, _ := h.addLink("test2", 10, "note2"); status/100 != 2 {
		t.Fatalf("adding test2 answered %d", status)
	}

	notes := "changed"
	if status := h.editLink("test2", false, nil, &notes); status/100 != 2 {
		t.Fatalf("editing test2 answered %d", status)
	}

	reply := h.getall("filter=chan")
	if len(reply) != 1 || reply[0].Shortlink != "test2" {
		t.Errorf("filtering for chan answered %+v", reply)
	} else if reply[0].Notes != "changed" {
		t.Errorf("filtering for chan answered notes %q", reply[0].Notes)
	}

	reply = h.getall("filter=tes")
	if len(reply) != 2 {
		t.Errorf("filtering for tes answered %+v", reply)
	} else {
		if reply[1].Shortlink != "test2" {
			t.Errorf("filtering for tes answered %+v", reply)
		}
		if reply[0].Notes != "note1" {
			t.Errorf("filtering for tes answered notes %q", reply[0].Notes)
		}
	}
}

func TestEditExpiry(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test1", 10, ""); status/100 != 2 {
		t.Fatalf("adding test1 answered %d", status)
	}

	if status, _ := h.redirectOf("/test1"); status/100 != 3 {
		t.Errorf("resolving test1 answered %d", status)
	}

	if status := h.editLink("test1", false, nil, nil); status/100 != 2 {
		t.Fatalf("editing test1 answered %d", status)
	}

	status, reply := h.expand("test1")
	if status/100 != 2 {
		t.Fatalf("expanding test1 answered %d", status)
	}
	if reply.long() != "https://edited-test1.com" {
		t.Errorf("expanding test1 answered %q", reply.long())
	}

	expiry := time.Now().Unix() + 1
	if status := h.editLink("test1", false, &expiry, nil); status/100 != 2 {
		t.Fatalf("editing the expiry of test1 answered %d", status)
	}

	time.Sleep(1 * time.Second)
	if status := h.editLink("test1", true, nil, nil); status/100 != 4 {
		t.Errorf("editing an expired link answered %d", status)
	}
}

func TestLinkEditing(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if status, _ := h.addLink("test1", 0, ""); status/100 != 2 {
		t.Fatalf("adding test1 answered %d", status)
	}
	if status, _ := h.addLink("test2", 10, ""); status/100 != 2 {
		t.Fatalf("adding test2 answered %d", status)
	}

	if status, _ := h.redirectOf("/test2"); status/100 != 3 {
		t.Errorf("resolving test2 answered %d", status)
	}

	time.Sleep(800 * time.Millisecond)

	expiry := time.Now().Unix() + 1
	if status := h.editLink("test2", false, &expiry, nil); status/100 != 2 {
		t.Fatalf("editing test2 answered %d", status)
	}

	status, reply := h.expand("test2")
	if status/100 != 2 {
		t.Fatalf("expanding test2 answered %d", status)
	}
	if reply.long() != "https://edited-test2.com" {
		t.Errorf("expanding test2 answered %q", reply.long())
	}
	if reply.Hits != 1 {
		t.Errorf("expanding test2 answered %d hits", reply.Hits)
	}
	if reply.ExpiryTime != expiry {
		t.Errorf("expanding test2 answered expiry %d", reply.ExpiryTime)
	}

	if status := h.editLink("test1", true, nil, nil); status/100 != 2 {
		t.Fatalf("editing test1 answered %d", status)
	}

	status, reply = h.expand("test1")
	if status/100 != 2 {
		t.Fatalf("expanding test1 answered %d", status)
	}
	if reply.long() != "https://edited-test1.com" {
		t.Errorf("expanding test1 answered %q", reply.long())
	}
	if reply.Hits != 0 {
		t.Errorf("expanding test1 answered %d hits", reply.Hits)
	}
}

// Regression tests for the behaviours the byte-for-byte rewrite depends on.

func TestUnknownRoutesFallThrough(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	// With the frontend disabled every unmatched route is answered by the
	// default service, whatever the method.
	for _, method := range []string{"GET", "HEAD", "POST", "PUT", "DELETE"} {
		resp, _ := h.do(method, "/nothing/here", "", "")
		if resp.StatusCode != 404 {
			t.Errorf("%s on an unmatched route answered %d", method, resp.StatusCode)
		}
	}
}

func TestServerStartsWithNoDatabase(t *testing.T) {
	conf := defaultConfig()
	h := startServer(t, conf)

	if _, err := os.Stat(filepath.Join(h.dir, "test.sqlite")); err != nil {
		t.Errorf("the database was not created: %v", err)
	}
	if reply := h.getall(""); len(reply) != 0 {
		t.Errorf("a fresh database answered %+v", reply)
	}
}
