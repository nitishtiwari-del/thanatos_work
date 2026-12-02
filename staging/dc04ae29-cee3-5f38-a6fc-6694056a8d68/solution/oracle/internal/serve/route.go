// Package serve reproduces the gorilla/mux 1.8 routing contract on top of the
// Go 1.22 net/http ServeMux. ServeMux is used as a path-and-method matcher per
// route; precedence, the 405 taxonomy, the Allow ordering, and the trailing
// slash discipline are resolved here in registration order so the observable
// equals the source rather than ServeMux's own most-specific, order-independent
// behaviour.
package serve

import (
	"net/http"
	"strings"
)

// Route is one registered route carrying its gorilla pattern, its method, its
// id, and whether it is a subtree prefix.
type Route struct {
	Method  string
	Pattern string
	ID      string
	Prefix  bool
}

// Outcome is the observable result of routing one request.
type Outcome struct {
	Status  int
	RouteID string
	Allow   string
	Ran     bool
}

// Router holds the routes in registration order plus a per-route matcher used
// only to decide whether a concrete path matches that one route's pattern.
type Router struct {
	routes []Route
	store  []matcher
}

// New returns an empty router.
func New() *Router { return &Router{} }

// toServeMuxPattern rewrites a gorilla pattern into a ServeMux pattern. A plain
// wildcard ``{name}`` becomes ``{name}``; a regex-constrained ``{name:a|b}``
// becomes a plain wildcard ``{name}`` because ServeMux has no regex vars, and
// the alternation is enforced separately below so the match stays faithful.
func toServeMuxPattern(pattern string, prefix bool) (string, map[int][]string) {
	segs := splitPath(pattern)
	constraints := map[int][]string{}
	out := make([]string, 0, len(segs))
	for i, seg := range segs {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			inner := seg[1 : len(seg)-1]
			if idx := strings.IndexByte(inner, ':'); idx >= 0 {
				name := inner[:idx]
				constraints[i] = strings.Split(inner[idx+1:], "|")
				out = append(out, "{"+name+"}")
				continue
			}
			out = append(out, "{"+inner+"}")
			continue
		}
		out = append(out, seg)
	}
	p := "/" + strings.Join(out, "/")
	if prefix {
		if !strings.HasSuffix(p, "/") {
			p += "/"
		}
	} else if len(out) == 0 {
		p = "/{$}"
	} else {
		p += "/{$}"
	}
	return p, constraints
}

// matcher parallels one route: a single-pattern ServeMux plus the regex-var
// alternation table ServeMux cannot express.
type matcher struct {
	mux         *http.ServeMux
	constraints map[int][]string
}

// Handle registers one route, building a single-pattern ServeMux that matches
// only this route's path shape. The constraint table enforces regex-var
// alternations ServeMux cannot express.
func (r *Router) Handle(method, pattern, id string, prefix bool) {
	sm := http.NewServeMux()
	smPattern, constraints := toServeMuxPattern(pattern, prefix)
	sm.HandleFunc(smPattern, func(http.ResponseWriter, *http.Request) {})
	r.routes = append(r.routes, Route{Method: method, Pattern: pattern, ID: id, Prefix: prefix})
	r.store = append(r.store, matcher{mux: sm, constraints: constraints})
}

// pathMatches reports whether the concrete path matches route i's pattern,
// honouring both the ServeMux path shape and the regex-var alternation.
func (r *Router) pathMatches(i int, path string) bool {
	m := r.store[i]
	req, err := http.NewRequest(http.MethodGet, path, nil)
	if err != nil {
		return false
	}
	_, pat := m.mux.Handler(req)
	if pat == "" {
		return false
	}
	if len(m.constraints) == 0 {
		return true
	}
	segs := splitPath(path)
	for idx, alts := range m.constraints {
		if idx >= len(segs) {
			return false
		}
		ok := false
		for _, alt := range alts {
			if alt == segs[idx] {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// Route resolves one request in REGISTRATION ORDER, reproducing gorilla/mux 1.8.
// The first route whose path and method both match wins. A path-only match set
// yields 405 with the registration-order Allow list when a 405 handler is
// installed, else 404. ServeMux's own precedence, Allow sorting, and subtree
// redirect are all bypassed.
func (r *Router) Route(method, path string, install405 bool) Outcome {
	var pathMatched []int
	for i := range r.routes {
		if !r.pathMatches(i, path) {
			continue
		}
		pathMatched = append(pathMatched, i)
		rt := r.routes[i]
		if rt.Method == method || (rt.Method == "GET" && method == "HEAD") {
			return Outcome{Status: 200, RouteID: rt.ID, Ran: true}
		}
	}
	if len(pathMatched) > 0 && install405 {
		allow := make([]string, 0, len(pathMatched))
		seen := map[string]bool{}
		for _, i := range pathMatched {
			m := r.routes[i].Method
			if !seen[m] {
				seen[m] = true
				allow = append(allow, m)
			}
		}
		return Outcome{Status: 405, Allow: strings.Join(allow, ","), Ran: false}
	}
	return Outcome{Status: 404, Ran: false}
}

func splitPath(p string) []string {
	trimmed := strings.Trim(p, "/")
	if trimmed == "" {
		return []string{}
	}
	return strings.Split(trimmed, "/")
}
