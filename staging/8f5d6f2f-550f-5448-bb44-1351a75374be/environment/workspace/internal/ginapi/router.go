// Package ginapi is the Gin-flavoured RealWorld surface of the upstream.
//
// The behaviour encoded here is the framework contract Gin 1.10 supplies: the
// static-before-param precedence of the httprouter tree, the explicit
// registration of both the bare and the trailing-slash form of every
// collection route, the default 404 (not 405) taxonomy on a known path under an
// unregistered method, the non-fatal ShouldBind that yields 422 rather than
// Gin's automatic 400, the 401 login-failure status, and the idempotent delete
// that returns 200 and a success body regardless of row existence.
package ginapi

import (
	"encoding/json"
	"strconv"
	"strings"

	"realworld/internal/store"
)

// Response is the observable outcome of one request through the service.
//
// Route is the recorded effect naming which handler ran, so a framework rewrite
// that returns the same Status while dispatching to the wrong handler is
// caught. Rows and Deletes are the recorded persistence effect.
type Response struct {
	Status  int
	Route   string
	Body    string
	Rows    int
	Deletes int
}

// route is one registered path pattern. static marks a fixed final segment,
// which the tree must resolve ahead of a param segment at the same position.
type route struct {
	method  string
	pattern string
	static  bool
	name    string
}

// API is the registered router plus its backend store.
type API struct {
	store  *store.Store
	routes []route
}

func New(st *store.Store) *API {
	api := &API{store: st}
	// Collection routes register BOTH the bare and the trailing-slash form,
	// exactly as the upstream RouterGroup does, so the trailing slash is served
	// rather than redirected.
	api.add("GET", "/api/articles", false, "list")
	api.add("GET", "/api/articles/", false, "list")
	// The static feed route is seated AHEAD of the param route on purpose; the
	// httprouter tree resolves the fixed segment first.
	api.add("GET", "/api/articles/feed", true, "feed")
	api.add("GET", "/api/articles/:slug", false, "retrieve")
	api.add("POST", "/api/articles", false, "create")
	api.add("POST", "/api/articles/", false, "create")
	api.add("DELETE", "/api/articles/:slug", false, "delete")
	api.add("POST", "/api/articles/:slug/comments", false, "comment_create")
	api.add("DELETE", "/api/articles/:slug/comments/:id", false, "comment_delete")
	api.add("POST", "/api/users/login", true, "login")
	return api
}

func (a *API) add(method, pattern string, static bool, name string) {
	a.routes = append(a.routes, route{method: method, pattern: pattern, static: static, name: name})
}

// match resolves a request against the tree. It returns the matched route, the
// captured params, whether the path is known under some other method, and
// whether any path matched at all. Static segments win over param segments at
// the same position, which is the Gin precedence the port must reproduce.
func (a *API) match(method, path string) (route, map[string]string, bool, bool) {
	reqSegs := splitPath(path)
	knownPath := false
	var best route
	var bestParams map[string]string
	bestStaticDepth := -1
	found := false
	for _, r := range a.routes {
		params, ok := matchPattern(r.pattern, reqSegs)
		if !ok {
			continue
		}
		knownPath = true
		if r.method != method {
			continue
		}
		// Prefer the match whose final segment is static over a param match at
		// the same depth, mirroring the httprouter static-first rule.
		depth := staticDepth(r.pattern)
		if !found || depth > bestStaticDepth {
			best = r
			bestParams = params
			bestStaticDepth = depth
			found = true
		}
	}
	return best, bestParams, knownPath, found
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return []string{}
	}
	return strings.Split(trimmed, "/")
}

// matchPattern reports whether a pattern's segments match the request segments.
// A pattern ending in a bare "/" (the trailing-slash variant) matches a request
// that carries the trailing slash, which splitPath normalises away, so the
// trailing-slash variant and the bare variant match the same segment list and
// both are served directly.
func matchPattern(pattern string, reqSegs []string) (map[string]string, bool) {
	patSegs := splitPath(pattern)
	if len(patSegs) != len(reqSegs) {
		return nil, false
	}
	params := map[string]string{}
	for i, p := range patSegs {
		if strings.HasPrefix(p, ":") {
			params[p[1:]] = reqSegs[i]
			continue
		}
		if p != reqSegs[i] {
			return nil, false
		}
	}
	return params, true
}

func staticDepth(pattern string) int {
	depth := 0
	for _, p := range splitPath(pattern) {
		if !strings.HasPrefix(p, ":") {
			depth++
		}
	}
	return depth
}

// Handle runs one request and returns the observable Response.
func (a *API) Handle(method, path, body string) Response {
	r, params, knownPath, found := a.match(method, path)
	if !found {
		// Gin leaves HandleMethodNotAllowed false, so a known path under an
		// unregistered method falls through to the 404 NoRoute handler rather
		// than returning 405.
		if knownPath {
			return a.respond(404, "noroute", map[string]any{"errors": map[string]any{"route": "not found"}})
		}
		return a.respond(404, "noroute", map[string]any{"errors": map[string]any{"route": "not found"}})
	}
	switch r.name {
	case "list":
		return a.respond(200, "list", map[string]any{"articles": a.store.ListSlugs(), "articlesCount": a.store.Rows()})
	case "feed":
		// Feed requires auth; with no auth context the Gin handler aborts 401.
		return a.respond(401, "feed", map[string]any{"errors": map[string]any{"article": "Require auth!"}})
	case "retrieve":
		slug := params["slug"]
		art, ok := a.store.FindArticle(slug)
		if !ok {
			return a.respond(404, "retrieve", map[string]any{"errors": map[string]any{"articles": "Invalid slug"}})
		}
		return a.respond(200, "retrieve", map[string]any{"article": map[string]any{"slug": art.Slug, "title": art.Title, "body": art.Body}})
	case "create":
		fields, err := bindArticle(body)
		if err != "" {
			// ShouldBind is non-fatal: a bind error is caught and returned as
			// 422 with the errors envelope, not Gin's automatic 400.
			return a.respond(422, "create", map[string]any{"errors": map[string]any{"Title": err}})
		}
		rows := a.store.SaveArticle(store.Article{Slug: fields["slug"], Title: fields["title"], Body: fields["body"]})
		resp := a.respond(201, "create", map[string]any{"article": map[string]any{"slug": fields["slug"], "title": fields["title"], "body": fields["body"]}})
		resp.Rows = rows
		return resp
	case "login":
		fields, err := bindLogin(body)
		if err != "" {
			return a.respond(422, "login", map[string]any{"errors": map[string]any{"Email": err}})
		}
		// Unknown email or failed password check is 401, the modernised status.
		if fields["email"] != "known@example.com" || fields["password"] != "secret" {
			return a.respond(401, "login", map[string]any{"errors": map[string]any{"login": "Not Registered email or invalid password"}})
		}
		return a.respond(200, "login", map[string]any{"user": map[string]any{"email": fields["email"]}})
	case "delete":
		slug := params["slug"]
		_, rows := a.store.DeleteArticle(slug)
		// Idempotent: 200 and success body regardless of row existence.
		resp := a.respond(200, "delete", map[string]any{"article": "delete success"})
		resp.Rows = rows
		resp.Deletes = a.store.DeleteCount
		return resp
	case "comment_create":
		slug := params["slug"]
		if _, ok := a.store.FindArticle(slug); !ok {
			return a.respond(404, "comment_create", map[string]any{"errors": map[string]any{"comment": "Invalid slug"}})
		}
		fields, err := bindComment(body)
		if err != "" {
			return a.respond(422, "comment_create", map[string]any{"errors": map[string]any{"Body": err}})
		}
		id := a.store.SaveComment(slug, fields["body"])
		return a.respond(201, "comment_create", map[string]any{"comment": map[string]any{"id": id, "body": fields["body"]}})
	case "comment_delete":
		idStr := params["id"]
		id, convErr := strconv.Atoi(idStr)
		if convErr != nil {
			return a.respond(404, "comment_delete", map[string]any{"errors": map[string]any{"comment": "Invalid id"}})
		}
		_, rows := a.store.DeleteComment(id)
		resp := a.respond(200, "comment_delete", map[string]any{"comment": "delete success"})
		resp.Rows = rows
		resp.Deletes = a.store.DeleteCount
		return resp
	}
	return a.respond(404, "noroute", map[string]any{"errors": map[string]any{"route": "not found"}})
}

func (a *API) respond(status int, name string, payload map[string]any) Response {
	blob, _ := json.Marshal(payload)
	return Response{Status: status, Route: name, Body: string(blob), Rows: a.store.Rows(), Deletes: a.store.DeleteCount}
}

// bindArticle parses a create body non-fatally. A missing title is the
// validation failure the ShouldBind path catches.
func bindArticle(body string) (map[string]string, string) {
	var raw map[string]any
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return nil, "{required: title}"
	}
	inner, _ := raw["article"].(map[string]any)
	if inner == nil {
		return nil, "{required: title}"
	}
	title, _ := inner["title"].(string)
	if strings.TrimSpace(title) == "" {
		return nil, "{key: required}"
	}
	slug, _ := inner["slug"].(string)
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(title, " ", "-"))
	}
	bodyText, _ := inner["body"].(string)
	return map[string]string{"slug": slug, "title": title, "body": bodyText}, ""
}

func bindLogin(body string) (map[string]string, string) {
	var raw map[string]any
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return nil, "{key: required}"
	}
	inner, _ := raw["user"].(map[string]any)
	if inner == nil {
		return nil, "{key: required}"
	}
	email, _ := inner["email"].(string)
	if email == "" {
		return nil, "{key: required}"
	}
	password, _ := inner["password"].(string)
	return map[string]string{"email": email, "password": password}, ""
}

func bindComment(body string) (map[string]string, string) {
	var raw map[string]any
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return nil, "{key: required}"
	}
	inner, _ := raw["comment"].(map[string]any)
	if inner == nil {
		return nil, "{key: required}"
	}
	bodyText, _ := inner["body"].(string)
	if strings.TrimSpace(bodyText) == "" {
		return nil, "{key: required}"
	}
	return map[string]string{"body": bodyText}, ""
}
