package app_gin

import (
	"net/http"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/ginhttp"
	"github.com/gin-gonic/gin"
)

// routeMatch is the outcome of routing a request: the handler to run, the
// matched route path, the path parameters and the Allow header value the
// router computed (empty when not applicable).
type routeMatch struct {
	handler     gin.HandlerFunc
	ppath       string
	pnames      []string
	paramValues []string
	allow       string
}

// Find looks up the handler registered for the method and path, parses the
// path parameters and returns the match. Paths are matched exactly as
// requested: no cleaning, no redirect for trailing slashes.
func (r *router) Find(method, path string) routeMatch {
	currentNode := r.tree // Current node as root

	var (
		previousBestMatchNode *node
		matchedRouteMethod    *routeMethod
		// search stores the remaining path to check for a match. By each
		// iteration we move from the start of the path to the end of the path
		// and the search value gets shorter and shorter.
		search      = path
		searchIndex = 0
		paramIndex  int
		paramValues = make([]string, 8)
	)

	// Backtracking is needed when a dead end (leaf node) is reached in the
	// router tree. To backtrack, the current node is changed to the parent
	// node and the next kind for the router logic is returned based on the
	// fromKind or kind of the dead end node (static > param > any).
	backtrackToNextNodeKind := func(fromKind kind) (nextNodeKind kind, valid bool) {
		previous := currentNode
		currentNode = previous.parent
		valid = currentNode != nil

		// Next node type by priority
		if previous.kind == anyKind {
			nextNodeKind = staticKind
		} else {
			nextNodeKind = previous.kind + 1
		}

		if fromKind == staticKind {
			// when backtracking is done from the static kind block we did not change search so nothing to restore
			return
		}

		// restore search to the value it had before we moved into the node we are backtracking from
		if previous.kind == staticKind {
			searchIndex -= len(previous.prefix)
		} else {
			paramIndex--
			// for param/any nodes the prefix value is always `:` so we can not
			// deduce searchIndex from that and must use the param value for
			// that index as it also contains the part of the path we cut off
			// before moving into the node we are backtracking from.
			searchIndex -= len(paramValues[paramIndex])
			paramValues[paramIndex] = ""
		}
		search = path[searchIndex:]
		return
	}

	// The router tree is implemented with a longest common prefix array
	// (https://en.wikipedia.org/wiki/LCP_array). The tree search is
	// implemented as a loop where one iteration is divided into three separate
	// blocks. Each of these blocks checks a specific kind of node
	// (static/param/any); the order of the blocks reflects their priority in
	// routing. Search order/priority is: static > param > any.
	for {
		prefixLen := 0 // Prefix length
		lcpLen := 0    // LCP (longest common prefix) length

		if currentNode.kind == staticKind {
			searchLen := len(search)
			prefixLen = len(currentNode.prefix)

			// LCP - Longest Common Prefix (https://en.wikipedia.org/wiki/LCP_array)
			max := prefixLen
			if searchLen < max {
				max = searchLen
			}
			for ; lcpLen < max && search[lcpLen] == currentNode.prefix[lcpLen]; lcpLen++ {
			}
		}

		if lcpLen != prefixLen {
			// No matching prefix, let's backtrack to the first possible alternative node of the decision path
			nk, ok := backtrackToNextNodeKind(staticKind)
			if !ok {
				return routeMatch{} // No other possibilities on the decision path
			} else if nk == paramKind {
				goto Param
			}
			// NOTE: the case of backtracking from a static node to a previous
			// any node can not happen with the current any matching logic, as
			// any node is the end of the search.
			// Not found
			break
		}

		// The full prefix has matched, remove the prefix from the remaining search
		search = search[lcpLen:]
		searchIndex = searchIndex + lcpLen

		// Finish routing if there is no request path remaining to search
		if search == "" {
			// in case of a node that is a handler we have an exact method type
			// match or something for 405 to use
			if currentNode.isHandler {
				// check if the current node has a handler registered for the
				// http method we are looking for. We store the currentNode as
				// the best matching in case we do not find any more routes
				// matching this path+method.
				if previousBestMatchNode == nil {
					previousBestMatchNode = currentNode
				}
				if h := currentNode.findMethod(method); h != nil {
					matchedRouteMethod = h
					break
				}
			} else if currentNode.notFoundHandler != nil {
				matchedRouteMethod = currentNode.notFoundHandler
				break
			}
		}

		// Static node
		if search != "" {
			if child := currentNode.findStaticChild(search[0]); child != nil {
				currentNode = child
				continue
			}
		}

	Param:
		// Param node
		if child := currentNode.paramChild; search != "" && child != nil {
			currentNode = child
			i := 0
			l := len(search)
			if currentNode.isLeaf {
				// when a param node does not have any children (the path param
				// is the last piece of the route path) then the param node
				// should act similarly to an any node - consider all the
				// remaining search as a match
				i = l
			} else {
				for ; i < l && search[i] != '/'; i++ {
				}
			}

			if paramIndex == len(paramValues) {
				paramValues = append(paramValues, "")
			}
			paramValues[paramIndex] = search[:i]
			paramIndex++
			search = search[i:]
			searchIndex = searchIndex + i
			continue
		}

	Any:
		// Any node
		if child := currentNode.anyChild; child != nil {
			// If an any node is found, use the remaining path for the param values
			currentNode = child
			if currentNode.paramsCount-1 == len(paramValues) {
				paramValues = append(paramValues, "")
			}
			paramValues[currentNode.paramsCount-1] = search

			// update indexes/search in case we need to backtrack when no handler match is found
			paramIndex++
			searchIndex += len(search)
			search = ""

			if h := currentNode.findMethod(method); h != nil {
				matchedRouteMethod = h
				break
			}
			// we store the currentNode as the best matching in case we do not
			// find more routes matching this path. Needed for 405
			if previousBestMatchNode == nil {
				previousBestMatchNode = currentNode
			}
			if currentNode.notFoundHandler != nil {
				matchedRouteMethod = currentNode.notFoundHandler
				break
			}
		}

		// Let's backtrack to the first possible alternative node of the decision path
		nk, ok := backtrackToNextNodeKind(anyKind)
		if !ok {
			break // No other possibilities on the decision path
		} else if nk == paramKind {
			goto Param
		} else if nk == anyKind {
			goto Any
		}
		// Not found
		break
	}

	if currentNode == nil && previousBestMatchNode == nil {
		return routeMatch{} // nothing matched at all
	}

	// matchedRouteMethod could be the method+path handler that we matched or
	// the notFoundHandler of the node with a matching path. A user provided
	// not found (404) handler has priority over the generic method not found
	// (405) handler or the global 404 handler.
	var rPath string
	var rPNames []string
	if matchedRouteMethod != nil {
		rPath = matchedRouteMethod.ppath
		rPNames = matchedRouteMethod.pnames
	} else {
		// use the previous match as basis: although we have no matching handler
		// we have a path match, so we can answer 405 instead of 404
		currentNode = previousBestMatchNode

		rPath = currentNode.originalPath
		rPNames = nil // no params here
		if currentNode.notFoundHandler != nil {
			rPath = currentNode.notFoundHandler.ppath
			rPNames = currentNode.notFoundHandler.pnames
			return routeMatch{
				ppath:       rPath,
				pnames:      rPNames,
				paramValues: paramValues,
				handler:     currentNode.notFoundHandler.handler,
			}
		} else if currentNode.isHandler {
			allow := currentNode.methods.allowHeader
			if method == http.MethodOptions {
				return routeMatch{ppath: rPath, allow: allow, handler: optionsMethodHandler(allow)}
			}
			return routeMatch{ppath: rPath, allow: allow, handler: methodNotAllowedHandler}
		}

		return routeMatch{ppath: rPath}
	}

	return routeMatch{
		handler:     matchedRouteMethod.handler,
		ppath:       rPath,
		pnames:      rPNames,
		paramValues: paramValues,
	}
}

// optionsMethodHandler answers OPTIONS requests for a path that has routes
// but no handler for OPTIONS: it sets the Allow header and answers 204.
func optionsMethodHandler(allowMethods string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Note: the CORS headers are handled by the CORS middleware. 'OPTIONS'
		// method RFC: https://httpwg.org/specs/rfc7231.html#OPTIONS
		// 'Allow' header RFC: https://datatracker.ietf.org/doc/html/rfc7231#section-7.4.1
		c.Writer.Header().Set(ginhttp.HeaderAllow, allowMethods)
		_ = ginhttp.NoContent(c, http.StatusNoContent)
	}
}

// methodNotAllowedHandler answers requests whose path has routes, but none for
// the request method. The Allow header value was computed by the router.
func methodNotAllowedHandler(c *gin.Context) {
	// See RFC 7231 section 7.4.1: an origin server MUST generate an Allow
	// field in a 405 (Method Not Allowed) response.
	if allow := ginhttp.Allow(c); allow != "" {
		if c.Writer.Header().Get(ginhttp.HeaderAllow) == "" {
			c.Writer.Header().Set(ginhttp.HeaderAllow, allow)
		}
	}
	setPendingError(c, ginhttp.ErrMethodNotAllowed)
}
