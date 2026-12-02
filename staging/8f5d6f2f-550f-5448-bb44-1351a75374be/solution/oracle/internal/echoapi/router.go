// Package echoapi is the Echo 4 port of the RealWorld request surface.
//
// It reproduces the Gin framework contract on purpose at every point an
// idiomatic Echo spelling would diverge: static-before-param precedence, both
// trailing-slash variants served directly, the 404 (not 405) taxonomy on a
// known path and wrong method, the non-fatal bind that yields 422 rather than
// Echo's automatic 400, the 401 login-failure status, and the idempotent delete
// that returns 200 regardless of row existence.
package echoapi

import (
	"encoding/json"
	"strconv"
	"strings"

	"realworld/internal/store"
)

// Response is the observable outcome of one request, identical in shape to the
// Gin leg so the two reconcile field for field.
type Response struct {
	Status  int
	Route   string
	Body    string
	Rows    int
	Deletes int
}

type route struct {
	method  string
	pattern string
	name    string
}

// API is the registered Echo-style router over the shared backend store.
type API struct {
	store  *store.Store
	routes []route
}

func New(st *store.Store) *API {
	api := &API{store: st}
	// Register both the bare and the trailing-slash form, as the migration must,
	// and seat the static feed route ahead of the param route.
	api.add("GET", "/api/articles", "list")
	api.add("GET", "/api/articles/", "list")
	api.add("GET", "/api/articles/feed", "feed")
	api.add("GET", "/api/articles/:slug", "retrieve")
	api.add("POST", "/api/articles", "create")
	api.add("POST", "/api/articles/", "create")
	api.add("DELETE", "/api/articles/:slug", "delete")
	api.add("POST", "/api/articles/:slug/comments", "comment_create")
	api.add("DELETE", "/api/articles/:slug/comments/:id", "comment_delete")
	api.add("POST", "/api/users/login", "login")
	return api
}

func (a *API) add(method, pattern, name string) {
	a.routes = append(a.routes, route{method: method, pattern: pattern, name: name})
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return []string{}
	}
	return strings.Split(trimmed, "/")
}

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

// match resolves a request, preferring the deepest static match so the fixed
// feed segment wins over the param segment, which is the non-obvious branch an
// Echo port has to take to match Gin.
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

// Handle runs one request. The method-not-allowed case is routed to the 404
// taxonomy rather than Echo's default 405.
func (a *API) Handle(method, path, body string) Response {
	r, params, _, found := a.match(method, path)
	if !found {
		return a.respond(404, "noroute", map[string]any{"errors": map[string]any{"route": "not found"}})
	}
	switch r.name {
	case "list":
		return a.respond(200, "list", map[string]any{"articles": a.store.ListSlugs(), "articlesCount": a.store.Rows()})
	case "feed":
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
		if fields["email"] != "known@example.com" || fields["password"] != "secret" {
			return a.respond(401, "login", map[string]any{"errors": map[string]any{"login": "Not Registered email or invalid password"}})
		}
		return a.respond(200, "login", map[string]any{"user": map[string]any{"email": fields["email"]}})
	case "delete":
		slug := params["slug"]
		_, rows := a.store.DeleteArticle(slug)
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
