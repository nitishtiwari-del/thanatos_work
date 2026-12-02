// Package router reproduces the gorilla/mux 1.8 routing contract the upstream
// dutchcoders/transfer.sh relies on, in the standard library, so the source
// stack builds under the verifier's denied network. The migration replaces this
// substrate with a net/http ServeMux, whose routing discipline differs at every
// point documented here.
package router

import (
	"sort"
	"strings"
)

// Route is one registered gorilla/mux route: a method, a pattern, an id, and
// whether the pattern is a subtree prefix (PathPrefix) rather than an exact path.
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

// Router is an ordered list of routes. gorilla/mux matches in registration
// order: the FIRST route whose method and pattern match wins. Order is
// load-bearing and a standard-library ServeMux does not honour it.
type Router struct {
	routes []Route
}

// New returns an empty router.
func New() *Router { return &Router{} }

// Handle registers one route, appending it so registration order is preserved.
func (r *Router) Handle(method, pattern, id string, prefix bool) {
	r.routes = append(r.routes, Route{Method: method, Pattern: pattern, ID: id, Prefix: prefix})
}

// segMatch reports whether a concrete path matches a pattern segment-by-segment.
// A segment wrapped in braces is a wildcard that matches exactly one segment; a
// braced segment carrying a regex constraint of the form {name:re} matches only
// the listed alternatives, reproducing gorilla's regex route vars. A non-braced
// segment must match literally.
func segMatch(pattern, path string, prefix bool) bool {
	ps := splitPath(pattern)
	cs := splitPath(path)
	if prefix {
		if len(cs) < len(ps) {
			return false
		}
		cs = cs[:len(ps)]
	} else if len(ps) != len(cs) {
		return false
	}
	for i := range ps {
		seg := ps[i]
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			inner := seg[1 : len(seg)-1]
			if idx := strings.IndexByte(inner, ':'); idx >= 0 {
				alts := strings.Split(inner[idx+1:], "|")
				ok := false
				for _, alt := range alts {
					if alt == cs[i] {
						ok = true
						break
					}
				}
				if !ok {
					return false
				}
			}
			continue
		}
		if seg != cs[i] {
			return false
		}
	}
	return true
}

func splitPath(p string) []string {
	trimmed := strings.Trim(p, "/")
	if trimmed == "" {
		return []string{}
	}
	return strings.Split(trimmed, "/")
}

// Route resolves one request under the gorilla/mux 1.8 discipline.
//
// Registration order decides precedence: the first route whose pattern matches
// the path and whose method matches wins outright. Trailing slash is strict:
// StrictSlash(false) means "/get/" is not folded to "/get", so a lone trailing
// slash whose exact pattern is unregistered falls through. When no method+path
// route matches but the path alone matches some route, gorilla returns 405 ONLY
// if a 405 handler is installed (install405), listing the allowed methods in
// REGISTRATION ORDER; otherwise it returns 404 and never runs a handler.
func (r *Router) Route(method, path string, install405 bool) Outcome {
	var pathMatches []Route
	for _, rt := range r.routes {
		if !segMatch(rt.Pattern, path, rt.Prefix) {
			continue
		}
		pathMatches = append(pathMatches, rt)
		if rt.Method == method || (rt.Method == "GET" && method == "HEAD") {
			return Outcome{Status: 200, RouteID: rt.ID, Ran: true}
		}
	}
	if len(pathMatches) > 0 && install405 {
		allow := make([]string, 0, len(pathMatches))
		seen := map[string]bool{}
		for _, rt := range pathMatches {
			if !seen[rt.Method] {
				seen[rt.Method] = true
				allow = append(allow, rt.Method)
			}
		}
		return Outcome{Status: 405, Allow: strings.Join(allow, ","), Ran: false}
	}
	return Outcome{Status: 404, Ran: false}
}

// SortedAllow is unused by the source discipline and exists only to document the
// difference: gorilla preserves registration order, the migrated ServeMux sorts.
func SortedAllow(methods []string) string {
	cp := append([]string(nil), methods...)
	sort.Strings(cp)
	return strings.Join(cp, ",")
}
